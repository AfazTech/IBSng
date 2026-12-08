// Package logging provides bounded operational log files. It is not the
// authoritative financial/security audit store.
package logging

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type Set struct {
	App         *slog.Logger
	Access      *slog.Logger
	Diagnostics *Diagnostics
	streams     map[Category]*slog.Logger
	sinks       []*rotator
	async       []*asyncWriter
	dropped     atomic.Uint64
	closeOnce   sync.Once
	closed      chan struct{}
	closeErr    error
}

type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.w.Write(p)
}

type monitoredWriter struct {
	target   io.Writer
	fallback io.Writer
	dropped  *atomic.Uint64
}

func (w monitoredWriter) Write(p []byte) (int, error) {
	n, err := w.target.Write(p)
	if err != nil || n != len(p) {
		w.dropped.Add(1)
		// A fixed diagnostic avoids disclosing paths or request details.
		_, _ = io.WriteString(w.fallback, "{\"event\":\"logging.write_failed\",\"level\":\"ERROR\"}\n")
		if err == nil {
			err = io.ErrShortWrite
		}
	}
	return n, err
}

func Open(dir string, maxBytes int64, backups int, fallback io.Writer) (*Set, error) {
	return OpenConfigured(Options{Directory: dir, MaxBytes: maxBytes, Backups: backups, Level: "INFO"}, fallback)
}

func OpenConfigured(options Options, fallback io.Writer) (*Set, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	if fallback == nil {
		return nil, errors.New("invalid logging fallback")
	}
	dir := options.Directory
	var instance [16]byte
	if _, err := rand.Read(instance[:]); err != nil {
		return nil, errors.New("cannot generate logging instance ID")
	}
	ids := &eventIDs{instance: hex.EncodeToString(instance[:])}
	s := &Set{streams: make(map[Category]*slog.Logger), closed: make(chan struct{})}
	console := &lockedWriter{w: fallback}
	if dir != "" {
		if !filepath.IsAbs(dir) {
			return nil, errors.New("logging directory must be absolute")
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return nil, errors.New("cannot create logging directory")
		}
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
			return nil, errors.New("logging directory must be private and not a symlink")
		}
	}
	for _, category := range categories {
		policy, _ := options.policy(category)
		var dst io.Writer = console
		if dir != "" {
			sink := &rotator{path: filepath.Join(dir, string(category)+".log"), maxBytes: policy.size, backups: policy.backups, maxAge: policy.age, compress: policy.compress, minFree: options.MinFreeBytes, free: availableBytes, dropped: &s.dropped}
			if err := sink.open(); err != nil {
				_ = s.Close()
				return nil, errors.New("cannot open private log stream")
			}
			s.sinks = append(s.sinks, sink)
			dst = sink
		}
		var writer io.Writer = monitoredWriter{target: dst, fallback: console, dropped: &s.dropped}
		if dir != "" && options.Queue > 0 {
			async := newAsync(writer, options.Queue, int(min(policy.size, 64<<10)), &s.dropped)
			s.async = append(s.async, async)
			writer = async
		}
		logger := slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{ReplaceAttr: utcAttr, Level: policy.level})).With("category", string(category))
		s.streams[category] = logger
	}
	for _, category := range categories {
		if category != Error {
			logger := s.streams[category]
			s.streams[category] = slog.New(errorMirror{primary: logger.Handler(), secondary: s.streams[Error].Handler().WithAttrs([]slog.Attr{slog.String("source_category", string(category))})})
		}
	}
	for _, category := range categories {
		s.streams[category] = slog.New(eventHandler{next: s.streams[category].Handler(), ids: ids})
	}
	s.App, s.Access = s.streams[App], s.streams[APIAccess]
	s.Diagnostics = newDiagnostics(s.streams, time.Now)
	if err := s.Diagnostics.Configure(options.Diagnostics); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

func utcAttr(groups []string, a slog.Attr) slog.Attr {
	// Operational facade only permits defined scalar fields; unknown fields,
	// nested groups and arbitrary values are dropped rather than serialized.
	if len(groups) != 0 {
		return slog.Attr{}
	}
	switch a.Key {
	case "status", "duration_us", "packet_code", "packet_id", "statement_id", "job_id", "worker_id":
		switch a.Value.Kind() {
		case slog.KindInt64:
			if a.Value.Int64() < 0 {
				return slog.Attr{}
			}
		case slog.KindUint64:
		default:
			return slog.Attr{}
		}
	case "request_id":
		if a.Value.Kind() != slog.KindString || len(a.Value.String()) != 32 {
			return slog.Attr{}
		}
		var id [16]byte
		if _, err := hex.Decode(id[:], []byte(a.Value.String())); err != nil {
			return slog.Attr{}
		}
	case "address":
		if a.Value.Kind() != slog.KindString || len(a.Value.String()) > 53 {
			return slog.Attr{}
		}
		addr, err := netip.ParseAddrPort(a.Value.String())
		if err != nil || addr.Addr().Zone() != "" {
			return slog.Attr{}
		}
	case "event", "module":
		if a.Value.Kind() != slog.KindString || !validLogName(a.Value.String()) {
			return slog.Attr{}
		}
	case "packet_label":
		if a.Value.Kind() != slog.KindString || !knownPacketLabels[a.Value.String()] {
			return slog.Attr{}
		}
	case slog.TimeKey, slog.LevelKey, slog.MessageKey, "category", "source_category", "instance_id", "event_id":
		if a.Value.Kind() == slog.KindAny || a.Value.Kind() == slog.KindGroup {
			return slog.Attr{}
		}
	default:
		return slog.Attr{}
	}
	if a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
		return slog.String(a.Key, a.Value.Time().UTC().Format(time.RFC3339Nano))
	}
	return a
}

func validLogName(name string) bool {
	if len(name) == 0 || len(name) > 64 || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func (s *Set) Dropped() uint64 {
	return s.dropped.Load()
}

func (s *Set) Close() error {
	return s.CloseContext(context.Background())
}

// CloseContext seals all asynchronous streams immediately and joins a single
// close coordinator. A timeout does not pretend accepted records are durable;
// blocked kernel I/O cannot be forcibly interrupted by a Go context.
func (s *Set) CloseContext(ctx context.Context) error {
	s.closeOnce.Do(func() {
		for _, writer := range s.async {
			writer.seal()
		}
		go func() {
			defer close(s.closed)
			for _, writer := range s.async {
				<-writer.done
			}
			for _, sink := range s.sinks {
				s.closeErr = errors.Join(s.closeErr, sink.close())
			}
		}()
	})
	select {
	case <-s.closed:
		return s.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

type rotator struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	backups  int
	file     *os.File
	reopen   bool
	size     int64
	maxAge   time.Duration
	openedAt time.Time
	compress bool
	minFree  int64
	free     func(string) (uint64, error)
	dropped  *atomic.Uint64
}

func privateFile(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || (runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0) {
		return errors.New("log stream must be a private regular file")
	}
	return nil
}

// A single Netrix process exclusively owns its current streams and archives.
func (r *rotator) open() error {
	if err := privateFile(r.path); err != nil {
		return err
	}
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	size, err := repairTornTail(f, info.Size())
	if err != nil {
		_ = f.Close()
		return err
	}
	if size < info.Size() && r.dropped != nil {
		r.dropped.Add(1)
	}
	r.file, r.size = f, size
	r.reopen = false
	r.openedAt = time.Now()
	if r.size > 0 {
		r.openedAt = info.ModTime()
	}
	return nil
}

// ensureOpen is called under the stream lock. Only a failed rotation reopen
// is retryable. Explicit shutdown and unsafe tail repair stay sealed.
func (r *rotator) ensureOpen() error {
	if r.file != nil {
		return nil
	}
	if r.reopen {
		return r.open()
	}
	return errors.New("log stream closed")
}

func (r *rotator) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.ensureOpen(); err != nil {
		return 0, err
	}
	if int64(len(p)) > r.maxBytes {
		return 0, errors.New("log event exceeds stream size limit")
	}
	if r.size+int64(len(p)) > r.maxBytes || r.size > 0 && r.maxAge > 0 && time.Since(r.openedAt) >= r.maxAge {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}
	if err := r.checkSpace(uint64(len(p))); err != nil {
		return 0, err
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	if n == len(p) {
		return n, err
	}
	return 0, errors.Join(err, io.ErrShortWrite, r.discardPartial(n))
}

// discardPartial removes only the incomplete tail under the stream lock.
// If it cannot be removed, seal the stream so later records stay separate.
func (r *rotator) discardPartial(n int) error {
	if n == 0 {
		return nil
	}
	size := r.size - int64(n)
	if err := truncateVerifiedTail(r.path, r.file, r.size, size); err != nil {
		closeErr := r.file.Close()
		r.file = nil
		return errors.Join(err, closeErr)
	}
	r.size = size
	return nil
}

func (r *rotator) rotate() error {
	// Validate every destination before mutation; never follow symlinks.
	for i := 1; i <= r.backups; i++ {
		if _, err := r.existingArchive(i); err != nil {
			return err
		}
	}
	if err := r.file.Close(); err != nil {
		r.file = nil
		return err
	}
	r.file = nil
	// On a partial rename failure, reopen the current stream if possible.
	// Keep retrying a transient reopen failure on subsequent log writes.
	r.reopen = true
	shiftErr := r.shift()
	openErr := r.open()
	if shiftErr == nil && r.compress {
		// Reserve worst-case temporary gzip overhead. Raw archive is retained on error.
		info, statErr := os.Stat(r.archive(1))
		if statErr != nil {
			shiftErr = statErr
		} else if shiftErr = r.checkSpace(uint64(info.Size()) + uint64(info.Size())/100 + 4096); shiftErr == nil {
			shiftErr = compressArchive(r.archive(1))
		}
	}
	return errors.Join(shiftErr, openErr)
}

func (r *rotator) archive(i int) string {
	return fmt.Sprintf("%s.%d", r.path, i)
}

func (r *rotator) close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reopen = false
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}

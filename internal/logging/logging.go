// Package logging provides bounded operational log files. It is not the
// authoritative financial/security audit store.
package logging

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type Set struct {
	App     *slog.Logger
	Access  *slog.Logger
	streams map[Category]*slog.Logger
	sinks   []*rotator
	dropped atomic.Uint64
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
	if maxBytes < 4096 || maxBytes > 100<<20 || backups < 1 || backups > 10 || fallback == nil {
		return nil, errors.New("invalid logging limits or fallback")
	}
	var instance [16]byte
	if _, err := rand.Read(instance[:]); err != nil {
		return nil, errors.New("cannot generate logging instance ID")
	}
	ids := &eventIDs{instance: hex.EncodeToString(instance[:])}
	s := &Set{streams: make(map[Category]*slog.Logger)}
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
		var dst io.Writer = console
		if dir != "" {
			sink := &rotator{path: filepath.Join(dir, string(category)+".log"), maxBytes: maxBytes, backups: backups}
			if err := sink.open(); err != nil {
				_ = s.Close()
				return nil, errors.New("cannot open private log stream")
			}
			s.sinks = append(s.sinks, sink)
			dst = sink
		}
		writer := monitoredWriter{target: dst, fallback: console, dropped: &s.dropped}
		logger := slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{ReplaceAttr: utcAttr})).With("category", string(category))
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
	return s, nil
}

func utcAttr(groups []string, a slog.Attr) slog.Attr {
	// Operational facade only permits defined scalar fields; unknown fields,
	// nested groups and arbitrary values are dropped rather than serialized.
	if len(groups) != 0 {
		return slog.Attr{}
	}
	switch a.Key {
	case slog.TimeKey, slog.LevelKey, slog.MessageKey, "category", "source_category", "event", "module", "address", "request_id", "instance_id", "event_id", "status", "duration_us":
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

func (s *Set) Dropped() uint64 {
	return s.dropped.Load()
}

func (s *Set) Close() error {
	var result error
	for _, sink := range s.sinks {
		result = errors.Join(result, sink.close())
	}
	return result
}

type rotator struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	backups  int
	file     *os.File
	size     int64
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

// The directory is exclusively controlled by the local service account.
// This is not a defense against a malicious process with the same OS identity.
func (r *rotator) open() error {
	if err := privateFile(r.path); err != nil {
		return err
	}
	f, err := os.OpenFile(r.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	r.file, r.size = f, info.Size()
	return nil
}

func (r *rotator) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return 0, errors.New("log stream closed")
	}
	if int64(len(p)) > r.maxBytes {
		return 0, errors.New("log event exceeds stream size limit")
	}
	if r.size+int64(len(p)) > r.maxBytes {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := r.file.Write(p)
	r.size += int64(n)
	return n, err
}

func (r *rotator) rotate() error {
	// Validate every destination before mutation; never follow symlinks.
	for i := 1; i <= r.backups; i++ {
		if err := privateFile(r.archive(i)); err != nil {
			return err
		}
	}
	if err := r.file.Close(); err != nil {
		r.file = nil
		return err
	}
	r.file = nil
	// On a partial rename failure, reopen the current stream if possible.
	shiftErr := r.shift()
	openErr := r.open()
	return errors.Join(shiftErr, openErr)
}

func (r *rotator) archive(i int) string {
	return fmt.Sprintf("%s.%d", r.path, i)
}

func (r *rotator) shift() error {
	if err := os.Remove(r.archive(r.backups)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for i := r.backups - 1; i >= 1; i-- {
		if err := os.Rename(r.archive(i), r.archive(i+1)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return os.Rename(r.path, r.archive(1))
}

func (r *rotator) close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.file == nil {
		return nil
	}
	err := r.file.Close()
	r.file = nil
	return err
}

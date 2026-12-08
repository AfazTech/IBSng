package logging

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func ptr[T any](v T) *T { return &v }

func TestIndependentPolicyAndCompression(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	o := Options{Directory: dir, MaxBytes: 4096, Backups: 2, Level: "WARN", Queue: 64, Streams: map[Category]StreamOptions{App: {Level: ptr("DEBUG"), MaxAgeSeconds: ptr(1), Compress: ptr(true), Backups: ptr(1)}}}
	s, err := OpenConfigured(o, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s.App.Debug("first", "event", "test.first")
	s.Access.Info("not enabled")
	s.Access.Warn("enabled")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	// An old nonempty file rotates on the next write after restart.
	app := filepath.Join(dir, "app.log")
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(app, old, old); err != nil {
		t.Fatal(err)
	}
	s, err = OpenConfigured(o, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s.App.Debug("second", "event", "test.second")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(app + ".1.gz")
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(gz)
	_ = gz.Close()
	_ = f.Close()
	if err != nil || !bytes.Contains(data, []byte("test.first")) {
		t.Fatal("missing compressed record", err)
	}
	data, err = os.ReadFile(app)
	if err != nil || !bytes.Contains(data, []byte("test.second")) {
		t.Fatal("missing active record", err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "api-access.log"))
	if err != nil || bytes.Contains(data, []byte("not enabled")) || !bytes.Contains(data, []byte("enabled")) || s.Dropped() != 0 {
		t.Fatal("level filtering or drop")
	}
	// Change compression policy; the previous gzip archive remains recognizable.
	o.Streams[App] = StreamOptions{Level: ptr("INFO"), MaxAgeSeconds: ptr(1), Compress: ptr(false), Backups: ptr(1)}
	if err := os.Chtimes(app, old, old); err != nil {
		t.Fatal(err)
	}
	s, err = OpenConfigured(o, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s.App.Info("third")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(app + ".1.gz"); !os.IsNotExist(err) {
		t.Fatal("old archive not rotated")
	}
	if _, err := os.Stat(app + ".1"); err != nil {
		t.Fatal(err)
	}
}

type blockedWriter struct {
	entered, release chan struct{}
	buffer           bytes.Buffer
}

func (w *blockedWriter) Write(p []byte) (int, error) {
	select {
	case <-w.entered:
	default:
		close(w.entered)
	}
	<-w.release
	return w.buffer.Write(p)
}

func TestBoundedAsync(t *testing.T) {
	w := &blockedWriter{entered: make(chan struct{}), release: make(chan struct{})}
	var dropped atomic.Uint64
	a := newAsync(w, 1, 16, &dropped)
	if _, err := a.Write([]byte("first")); err != nil {
		t.Fatal(err)
	}
	<-w.entered
	p := []byte("second")
	if _, err := a.Write(p); err != nil {
		t.Fatal(err)
	}
	p[0] = 'X'
	if _, err := a.Write([]byte("third")); err == nil {
		t.Fatal("queue accepted overflow")
	}
	if _, err := a.Write([]byte(strings.Repeat("x", 17))); err == nil {
		t.Fatal("large record accepted")
	}
	close(w.release)
	a.close()
	a.close()
	if _, err := a.Write([]byte("closed")); err == nil {
		t.Fatal("closed writer")
	}
	if dropped.Load() != 3 || w.buffer.String() != "firstsecond" {
		t.Fatal(dropped.Load(), w.buffer.String())
	}
}

func TestPolicyValidation(t *testing.T) {
	base := Options{MaxBytes: 4096, Backups: 1, Level: "INFO"}
	for _, o := range []Options{{}, {MaxBytes: 4096, Backups: 1, Level: "bad"}, {MaxBytes: 4096, Backups: 1, Level: "INFO", Queue: 257}, {MaxBytes: 4096, Backups: 1, Level: "INFO", Streams: map[Category]StreamOptions{"invalid": {}}}, {MaxBytes: 4096, Backups: 1, Level: "INFO", Streams: map[Category]StreamOptions{App: {Backups: ptr(0)}}}} {
		if o.Validate() == nil {
			t.Fatal("invalid options accepted")
		}
	}
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveConflicts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	r := &rotator{path: path, maxBytes: 4096, backups: 2}
	for _, suffix := range []string{".1", ".1.gz"} {
		if err := os.WriteFile(path+suffix, []byte("existing"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.existingArchive(1); err == nil {
		t.Fatal("ambiguous archive")
	}
	if err := compressArchive(path + ".1"); err == nil {
		t.Fatal("overwrite compressed archive")
	}
	if err := compressArchive(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing source accepted")
	}
	if err := compressArchive(dir); err == nil {
		t.Fatal("directory accepted")
	}
	for _, suffix := range []string{".1", ".1.gz"} {
		data, err := os.ReadFile(path + suffix)
		if err != nil || string(data) != "existing" {
			t.Fatal("existing data modified")
		}
	}
}

func TestAllPolicyOverrides(t *testing.T) {
	o := Options{MaxBytes: 4096, Backups: 1, Level: "INFO", Streams: map[Category]StreamOptions{App: {MaxBytes: ptr(int64(8192)), Backups: ptr(3), Level: ptr("ERROR"), MaxAgeSeconds: ptr(60), Compress: ptr(true)}}}
	p, err := o.policy(App)
	if err != nil || p.size != 8192 || p.backups != 3 || p.level.String() != "ERROR" || p.age != time.Minute || !p.compress {
		t.Fatal(p, err)
	}
	o.MaxAgeSeconds = -1
	if o.Validate() == nil {
		t.Fatal("negative age")
	}
}

type gatedBatchWriter struct {
	entered chan int
	release chan struct{}
	output  bytes.Buffer
}

func (w *gatedBatchWriter) Write(p []byte) (int, error) {
	return w.output.Write(p)
}

func (w *gatedBatchWriter) writeRecords(records [][]byte) {
	w.entered <- len(records)
	<-w.release
	for _, record := range records {
		_, _ = w.output.Write(record)
	}
}

func TestBatchQueueRecoversAfterSaturation(t *testing.T) {
	target := &gatedBatchWriter{entered: make(chan int, 4), release: make(chan struct{})}
	var dropped atomic.Uint64
	stream := newAsync(target, 2, 32, &dropped)
	defer func() {
		close(target.release)
		stream.close()
	}()
	expectBatch := func(want int) {
		t.Helper()
		select {
		case got := <-target.entered:
			if got != want {
				t.Fatalf("batch size %d, want %d", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("batch did not reach sink")
		}
	}
	write := func(record string) {
		t.Helper()
		if _, err := stream.Write([]byte(record)); err != nil {
			t.Fatal(err)
		}
	}
	write("first\n")
	expectBatch(1)
	write("second\n")
	write("third\n")
	if _, err := stream.Write([]byte("dropped\n")); err != errBuffer {
		t.Fatalf("expected queue saturation, got %v", err)
	}
	target.release <- struct{}{}
	expectBatch(2)
	write("recovered\n")
	target.release <- struct{}{}
	expectBatch(1)
	target.release <- struct{}{}
	stream.close()
	if got := dropped.Load(); got != 1 {
		t.Fatalf("dropped %d records, want 1", got)
	}
	if got := target.output.String(); got != "first\nsecond\nthird\nrecovered\n" {
		t.Fatalf("unexpected output %q", got)
	}
}

func TestArchivePublicationRecovery(t *testing.T) {
	r := &rotator{path: filepath.Join(t.TempDir(), "app.log")}
	path := r.archive(1)
	content := bytes.Repeat([]byte("retained record\n"), 300)
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	if err := compressArchive(path); err != nil {
		t.Fatal(err)
	}
	// The raw source survives if the writer dies after gzip publication.
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := r.existingArchive(1); err != nil || got != path+".gz" {
		t.Fatalf("reconcile matching slot: %q, %v", got, err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("raw counterpart still present: %v", err)
	}
	if err := os.WriteFile(path, append([]byte("other\n"), content...), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.existingArchive(1); err == nil {
		t.Fatal("accepted conflicting raw archive")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("conflicting raw file was removed: %v", err)
	}
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	gzipPath := path + ".gz"
	info, err := os.Stat(gzipPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(gzipPath, info.Size()-1); err != nil {
		t.Fatal(err)
	}
	if _, err := r.existingArchive(1); err == nil {
		t.Fatal("accepted a gzip archive with an incomplete trailer")
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, content) {
		t.Fatalf("raw counterpart was not retained: %v", err)
	}

}

func TestRetryTransientRotationReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	r := &rotator{path: path, maxBytes: 4096, backups: 1, reopen: true}
	defer r.close()
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Write([]byte("blocked\n")); err == nil || !r.reopen {
		t.Fatalf("failed reopen must remain retryable: %v", err)
	}
	if n, err := r.writeRecords([][]byte{[]byte("also blocked\n")}); err == nil || n != 0 || !r.reopen {
		t.Fatalf("batch must report failed reopen: %d, %v", n, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if n, err := r.writeRecords([][]byte{[]byte("recovered\n")}); err != nil || n != 1 || r.reopen {
		t.Fatalf("retry failed: %d, %v", n, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "recovered\n" {
		t.Fatalf("unexpected stream contents %q, %v", got, err)
	}
	if err := r.close(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Write([]byte("closed\n")); err == nil {
		t.Fatal("explicit close allowed reopening")
	}
}

func TestArchiveReconciliationRequiresBothFiles(t *testing.T) {
	dir := t.TempDir()
	raw := filepath.Join(dir, "app.log.1")
	compressed := raw + ".gz"
	if err := reconcileArchive(raw, compressed); !os.IsNotExist(err) {
		t.Fatalf("missing source was not reported: %v", err)
	}
	data := []byte("original record\n")
	if err := os.WriteFile(raw, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := reconcileArchive(raw, compressed); !os.IsNotExist(err) {
		t.Fatalf("missing compressed archive was not reported: %v", err)
	}
	if got, err := os.ReadFile(raw); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("raw counterpart was not retained: %q, %v", got, err)
	}
}

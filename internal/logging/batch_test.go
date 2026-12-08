package logging

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBatchRotationAndRecordCount(t *testing.T) {
	dir := t.TempDir()
	r := &rotator{path: filepath.Join(dir, "app.log"), maxBytes: 4096, backups: 2}
	if err := r.open(); err != nil {
		t.Fatal(err)
	}
	defer r.close()
	records := [][]byte{[]byte(strings.Repeat("a", 2000) + "\n"), []byte(strings.Repeat("b", 2000) + "\n"), []byte(strings.Repeat("c", 2000) + "\n")}
	var dropped atomic.Uint64
	var fallback bytes.Buffer
	w := monitoredWriter{target: r, fallback: &fallback, dropped: &dropped}
	w.writeRecords(records)
	a, err := os.ReadFile(r.archive(1))
	if err != nil || !bytes.Equal(a, bytes.Join(records[:2], nil)) {
		t.Fatal("rotation split or lost record", err)
	}
	a, err = os.ReadFile(r.path)
	if err != nil || !bytes.Equal(a, records[2]) {
		t.Fatal("active record", err)
	}
	if dropped.Load() != 0 {
		t.Fatal("unexpected drops")
	}
	r.minFree = 1024
	r.free = func(string) (uint64, error) { return 1024, nil }
	w.writeRecords([][]byte{[]byte("x\n"), []byte("y\n")})
	if dropped.Load() != 2 || !strings.Contains(fallback.String(), "logging.write_failed") {
		t.Fatal("incorrect dropped records", dropped.Load())
	}
	r.minFree = 0
	w.writeRecords([][]byte{[]byte("ok\n")})
	if dropped.Load() != 2 {
		t.Fatal("failed to recover")
	}
	a, err = os.ReadFile(r.path)
	if err != nil || !bytes.HasSuffix(a, []byte("ok\n")) {
		t.Fatal("recovery", err)
	}
}

func TestBatchFallbackAndCloseDeadline(t *testing.T) {
	var dropped atomic.Uint64
	var output bytes.Buffer
	w := monitoredWriter{target: &output, fallback: io.Discard, dropped: &dropped}
	w.writeRecords([][]byte{[]byte("a"), []byte("b")})
	if output.String() != "ab" {
		t.Fatal(output.String())
	}
	target := &blockedWriter{entered: make(chan struct{}), release: make(chan struct{})}
	a := newAsync(target, 2, 64, &dropped)
	s := &Set{async: []*asyncWriter{a}, closed: make(chan struct{})}
	if _, err := a.Write([]byte("one")); err != nil {
		t.Fatal(err)
	}
	<-target.entered
	if _, err := a.Write([]byte("two")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := s.CloseContext(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	if _, err := a.Write([]byte("late")); err == nil {
		t.Fatal("admission after close")
	}
	close(target.release)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if target.buffer.String() != "onetwo" {
		t.Fatal("accepted records lost")
	}
}

func TestPartialTailRepairFailureSealsStream(t *testing.T) {
	path := filepath.Join(t.TempDir(), "partial.log")
	content := []byte("{\"id\":1}\n{")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	r := &rotator{path: filepath.Join(t.TempDir(), "unavailable.log"), file: file, size: int64(len(content)), maxBytes: 4096}
	if err := r.discardPartial(1); err == nil || r.file != nil {
		t.Fatalf("failed repair did not seal stream: %v", err)
	}
	if _, err := r.Write([]byte("{\"id\":3}\n")); err == nil {
		t.Fatal("sealed stream accepted a later record")
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, content) {
		t.Fatalf("sealed stream changed content: %q, err=%v", got, err)
	}
}

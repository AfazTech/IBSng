//go:build linux

package logging

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// /dev/full provides a real kernel ENOSPC without consuming disk space.
func TestDiskFull(t *testing.T) {
	f, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var dropped atomic.Uint64
	var diagnostic bytes.Buffer
	w := monitoredWriter{target: f, fallback: &diagnostic, dropped: &dropped}
	_, err = w.Write([]byte("event"))
	if !errors.Is(err, syscall.ENOSPC) || dropped.Load() != 1 || !strings.Contains(diagnostic.String(), "logging.write_failed") {
		t.Fatalf("disk full not reported: %v", err)
	}
}

// A subprocess confines the kernel file-size limit and signal handling to
// this test. The first write completes one JSON record and cuts the next.
func TestPartialLogWriteRecovery(t *testing.T) {
	if os.Getenv("NETRIX_LOG_LIMIT_TEST") != "1" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPartialLogWriteRecovery$")
		cmd.Env = append(os.Environ(), "NETRIX_LOG_LIMIT_TEST=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated partial log write: %v\n%s", err, out)
		}
		return
	}
	r := &rotator{path: filepath.Join(t.TempDir(), "partial.log"), maxBytes: 4096}
	if err := r.open(); err != nil {
		t.Fatal(err)
	}
	defer r.close()
	var original syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &original); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	first, missing, recovery := []byte("{\"id\":1}\n"), []byte("{\"id\":2}\n"), []byte("{\"id\":3}\n")
	limit := original
	limit.Cur = uint64(len(first) + 2)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	completed, writeErr := r.writeRecords([][]byte{first, missing})
	n, singleErr := r.Write(missing)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &original); err != nil {
		t.Fatal(err)
	}
	if completed != 1 || !errors.Is(writeErr, io.ErrShortWrite) || n != 0 || !errors.Is(singleErr, io.ErrShortWrite) {
		t.Fatalf("short writes: batch=(%d, %v) single=(%d, %v)", completed, writeErr, n, singleErr)
	}
	if _, err := r.Write(recovery); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(r.path)
	if err != nil || !bytes.Equal(got, append(first, recovery...)) {
		t.Fatalf("recovered stream = %q, err=%v", got, err)
	}
}

//go:build linux

package logging

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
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

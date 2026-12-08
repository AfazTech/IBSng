package logging

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestDiskReserve(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	var fallback bytes.Buffer
	s, err := OpenConfigured(Options{Directory: dir, MaxBytes: 4096, Backups: 1, Level: "INFO", MinFreeBytes: 1024}, &fallback)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	r := s.sinks[0]
	r.free = func(string) (uint64, error) { return 1024, nil }
	s.App.Info("blocked")
	if s.Dropped() != 1 {
		t.Fatal("reserve exceeded")
	}
	r.free = func(string) (uint64, error) { return 0, errors.New("query error") }
	s.App.Info("blocked")
	if s.Dropped() != 2 {
		t.Fatal("query failure not blocked")
	}
	r.free = func(string) (uint64, error) { return 1 << 20, nil }
	s.App.Info("allowed")
	if s.Dropped() != 2 {
		t.Fatal("valid write rejected")
	}
	data, err := os.ReadFile(r.path)
	if err != nil || !bytes.Contains(data, []byte("allowed")) || bytes.Contains(data, []byte("blocked")) {
		t.Fatal("unexpected file", err)
	}
	free, err := availableBytes(dir)
	if err != nil || free == 0 {
		t.Fatal("real filesystem check failed", err)
	}
	if _, err := availableBytes(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing filesystem path accepted")
	}
}

func TestRetentionReduction(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	s, err := Open(dir, 4096, 3, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		s.App.Info("rotation pressure")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "app.log")
	if _, err := os.Stat(path + ".3"); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dir, 4096, 1, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		s.App.Info("rotation pressure")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{".2", ".3"} {
		if _, err := os.Stat(path + suffix); !os.IsNotExist(err) {
			t.Fatal("stale archive retained")
		}
	}
}

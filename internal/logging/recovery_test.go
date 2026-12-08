package logging

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecoverTornLogTailBeforeAppending(t *testing.T) {
	const complete = "{\"event\":\"test.previous\"}\n"
	for _, tc := range []struct {
		name     string
		previous string
		torn     string
		dropped  uint64
	}{
		{"complete stream", complete, "", 0},
		{"torn first record", "", `{"event":"test.incomplete`, 1},
		{"torn multi-block tail", complete, `{"msg":"` + strings.Repeat("x", 5000), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "logs")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "app.log")
			if err := os.WriteFile(path, []byte(tc.previous+tc.torn), 0600); err != nil {
				t.Fatal(err)
			}
			s, err := Open(dir, 16<<10, 1, io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			s.App.Info("started", "event", "test.restarted")
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if s.Dropped() != tc.dropped {
				t.Fatalf("dropped = %d, want %d", s.Dropped(), tc.dropped)
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.HasPrefix(data, []byte(tc.previous)) {
				t.Fatalf("committed records changed: %v", err)
			}
			var entry struct {
				Event string `json:"event"`
			}
			if err := json.Unmarshal(data[len(tc.previous):], &entry); err != nil || entry.Event != "test.restarted" {
				t.Fatalf("new record did not follow committed records: %v, event %q", err, entry.Event)
			}
		})
	}
}

func TestRepairTornTailReadFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if size, err := repairTornTail(file, 1); err == nil || size != 1 {
		t.Fatalf("bad read was treated as successful repair: %d, %v", size, err)
	}
}

func TestTailRepairRejectsChangedFileOrSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	replacement := filepath.Join(dir, "replacement.log")
	content := []byte("{\"event\":\"committed\"}\n{")
	for _, name := range []string{path, replacement} {
		if err := os.WriteFile(name, content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	before := int64(len(content))
	if err := truncateVerifiedTail(replacement, file, before, before-1); !errors.Is(err, errStreamChanged) {
		t.Fatalf("replacement file accepted: %v", err)
	}
	if err := truncateVerifiedTail(path, file, before+1, before); !errors.Is(err, errStreamChanged) {
		t.Fatalf("changed size accepted: %v", err)
	}
	for _, name := range []string{path, replacement} {
		data, err := os.ReadFile(name)
		if err != nil || !bytes.Equal(data, content) {
			t.Fatalf("rejected repair modified a file: %v", err)
		}
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	// File.Stat after Close is an invalid-handle error on Windows. The
	// portable contract is failed repair with the file left unchanged.
	if err := truncateVerifiedTail(path, file, before, before-1); err == nil {
		t.Fatalf("closed original handle accepted: %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, content) {
		t.Fatalf("closed-handle repair modified the stream: %v", err)
	}
}

package logging

import (
	"bytes"
	"encoding/json"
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

package logging

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestStreamsAndRotation(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	s, err := Open(dir, 4096, 2, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 80; j++ {
				s.App.Info("startup event", "event", "test.app")
			}
		}()
	}
	wg.Wait()
	s.Access.Info("request", "event", "test.access", "status", 200)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"app.log", "app.log.1", "app.log.2", "api-access.log"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || len(data) == 0 || len(data) > 4096 {
			t.Fatalf("%s: size %d, err %v", name, len(data), err)
		}
		for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
			var event map[string]any
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			want := "app"
			if name == "api-access.log" {
				want = "api-access"
			}
			if event["category"] != want || !strings.HasSuffix(event["time"].(string), "Z") {
				t.Fatalf("unexpected event: %v", event)
			}
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "app.log.3")); !os.IsNotExist(err) || s.Dropped() != 0 {
		t.Fatal("retention or writes failed")
	}
	reopened, err := Open(dir, 4096, 2, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	reopened.Access.Info("restart")
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "api-access.log"))
	if !bytes.Contains(data, []byte("test.access")) || !bytes.Contains(data, []byte("restart")) {
		t.Fatal("restart did not append")
	}
}

func TestDroppedAndConsole(t *testing.T) {
	var out bytes.Buffer
	s, err := Open(filepath.Join(t.TempDir(), "logs"), 4096, 1, &out)
	if err != nil {
		t.Fatal(err)
	}
	s.App.Info(strings.Repeat("x", 5000))
	if s.Dropped() != 1 || !strings.Contains(out.String(), "logging.write_failed") {
		t.Fatal("missing dropped event diagnostic")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s.App.Info("closed")
	if s.Dropped() != 2 {
		t.Fatal("missing closed diagnostic")
	}
	console, err := Open("", 4096, 1, &out)
	if err != nil {
		t.Fatal(err)
	}
	console.Access.Info("console")
	if !strings.Contains(out.String(), "\"category\":\"api-access\"") {
		t.Fatal("missing console event")
	}
}

func TestUnsafePaths(t *testing.T) {
	if _, err := Open("relative", 4096, 1, io.Discard); err == nil {
		t.Fatal("relative directory accepted")
	}
	if _, err := Open("", 1, 0, io.Discard); err == nil {
		t.Fatal("invalid limits accepted")
	}
	dir := t.TempDir()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(dir, 4096, 1, io.Discard); err == nil {
			t.Fatal("public directory accepted")
		}
		if err := os.Chmod(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "app.log"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, 4096, 1, io.Discard); err == nil {
		t.Fatal("non-regular log accepted")
	}
}

func TestArchiveCollisionAndWriteFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	var fallback bytes.Buffer
	s, err := Open(dir, 4096, 1, &fallback)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	archive := filepath.Join(dir, "app.log.1")
	if err := os.Mkdir(archive, 0700); err != nil {
		t.Fatal(err)
	}
	s.App.Info(strings.Repeat("x", 3000))
	s.App.Info(strings.Repeat("y", 3000))
	if s.Dropped() != 1 {
		t.Fatalf("unsafe archive should reject rotation, dropped=%d", s.Dropped())
	}
	if err := os.Remove(archive); err != nil {
		t.Fatal(err)
	}
	s.App.Info(strings.Repeat("z", 3000))
	if s.Dropped() != 1 {
		t.Fatal("rotation did not recover")
	}
	if err := s.sinks[0].file.Close(); err != nil {
		t.Fatal(err)
	}
	s.App.Info("write after file closed")
	if s.Dropped() != 2 || strings.Count(fallback.String(), "logging.write_failed") != 2 {
		t.Fatal("failed write not reported")
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) {
	return len(p) - 1, nil
}

func TestShortWriteAndOpenFailure(t *testing.T) {
	var fallback bytes.Buffer
	var dropped atomic.Uint64
	w := monitoredWriter{target: shortWriter{}, fallback: &fallback, dropped: &dropped}
	n, err := w.Write([]byte("event"))
	if n != 4 || err != io.ErrShortWrite || dropped.Load() != 1 || !strings.Contains(fallback.String(), "logging.write_failed") {
		t.Fatal("short write not reported")
	}
	dir := filepath.Join(t.TempDir(), "logs")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "api-access.log"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, 4096, 1, io.Discard); err == nil {
		t.Fatal("invalid second sink accepted")
	}
	// The first sink must have been closed after failure opening the second.
	if err := os.Remove(filepath.Join(dir, "app.log")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "api-access.log")); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(filepath.Join(dir, "missing"), 4096, 1, nil); err == nil {
		t.Fatal("nil fallback accepted")
	}
	sink := &rotator{path: filepath.Join(dir, "absent", "app.log"), maxBytes: 4096, backups: 1}
	if err := sink.open(); err == nil {
		t.Fatal("missing parent accepted")
	}
}

func TestCategoriesAndErrorMirror(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	s, err := Open(dir, 4096, 1, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range categories {
		logger, ok := s.Logger(category)
		if !ok {
			t.Fatalf("missing category %s", category)
		}
		logger.Info("test event", "event", "test.category", "password", "secret-canary")
	}
	if _, ok := s.Logger(Category("../escape")); ok {
		t.Fatal("unknown category accepted")
	}
	s.App.With("module", "test").Error("test failure", "event", "test.error", "token", "secret-canary")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, category := range categories {
		data, err := os.ReadFile(filepath.Join(dir, string(category)+".log"))
		if err != nil || bytes.Contains(data, []byte("secret-canary")) || !bytes.Contains(data, []byte("test.category")) {
			t.Fatalf("unexpected stream %s: %v", category, err)
		}
		if category == Error && !bytes.Contains(data, []byte("\"source_category\":\"app\"")) {
			t.Fatal("error not mirrored")
		}
	}
}

func TestMirroredEventIdentity(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	s, err := Open(dir, 4096, 1, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s.App.With("instance_id", "untrusted", "category", "untrusted", slog.Group("", "event_id", "untrusted")).
		Error("test failure", "event", "test.failure", "event_id", "untrusted", slog.MessageKey, "untrusted", slog.LevelKey, "untrusted")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	var identity string
	for _, name := range []string{"app.log", "error.log"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte("untrusted")) || bytes.Count(data, []byte(`"event_id":`)) != 1 || bytes.Count(data, []byte(`"instance_id":`)) != 1 {
			t.Fatal("event identity was duplicated or caller-controlled")
		}
		var event map[string]any
		if err := json.Unmarshal(data, &event); err != nil {
			t.Fatal(err)
		}
		id, ok := event["event_id"].(string)
		instance, okInstance := event["instance_id"].(string)
		if !ok || !okInstance || instance == "" || !strings.HasPrefix(id, instance+"-") {
			t.Fatal("missing event identity")
		}
		if identity != "" && identity != id {
			t.Fatal("mirror has different identity")
		}
		identity = id
	}
}

func TestNumericLogFieldsRejectRawValues(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "logs")
	s, err := Open(dir, 4096, 1, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	s.App.With("statement_id", "test-canary", "packet_id", -1).
		Info("test", "event", "test.numeric", "job_id", uint64(42), "duration_us", int64(7), "status", "test-canary")
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "app.log"))
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	if record["job_id"] != float64(42) || record["duration_us"] != float64(7) {
		t.Fatal("typed numeric fields were discarded")
	}
	for _, key := range []string{"statement_id", "packet_id", "status"} {
		if _, ok := record[key]; ok {
			t.Errorf("invalid numeric field %s retained", key)
		}
	}
}

func TestLogAddressAndCorrelationFieldGrammar(t *testing.T) {
	for _, tc := range []struct {
		attr slog.Attr
		keep bool
	}{
		{slog.String("address", "127.0.0.1:8080"), true},
		{slog.String("address", "[::1]:8080"), true},
		{slog.String("address", "[fe80::1%test-canary]:8080"), false},
		{slog.String("address", "test-canary:8080"), false},
		{slog.Int("address", 12), false},
		{slog.String("request_id", "0123456789abcdef0123456789abcdef"), true},
		{slog.String("request_id", "test-canary-00000000000000000000"), false},
		{slog.String("request_id", "ffffffff"), false},
		{slog.Int("request_id", 12), false},
	} {
		got := utcAttr(nil, tc.attr)
		if (got.Key != "") != tc.keep {
			t.Errorf("%s: got %v, keep=%t", tc.attr, got, tc.keep)
		}
	}
}

func TestLogEventNamesAndPacketLabels(t *testing.T) {
	for _, tc := range []struct {
		attr slog.Attr
		keep bool
	}{
		{slog.String("event", "jobs.stale_worker"), true},
		{slog.String("module", "radius-auth"), true},
		{slog.String("event", "raw payload"), false},
		{slog.String("module", "x\r\ny"), false},
		{slog.String("event", strings.Repeat("a", 65)), false},
		{slog.Int("event", 7), false},
		{slog.String("packet_label", "AccessRequest"), true},
		{slog.String("packet_label", "Unknown"), true},
		{slog.String("packet_label", "test-canary"), false},
	} {
		got := utcAttr(nil, tc.attr)
		if (got.Key != "") != tc.keep {
			t.Errorf("%s: got %v, keep=%t", tc.attr, got, tc.keep)
		}
	}
}

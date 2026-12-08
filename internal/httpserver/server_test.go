package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AfazTech/IBSng/internal/background"
	"github.com/AfazTech/IBSng/internal/lifecycle"
	"github.com/AfazTech/IBSng/internal/metrics"
	"github.com/AfazTech/IBSng/internal/workers"
)

func TestParseListen(t *testing.T) {
	for _, value := range []string{"127.0.0.1:8080", "[::1]:8080"} {
		if _, err := ParseListen(value); err != nil {
			t.Errorf("%s: %v", value, err)
		}
	}
	for _, value := range []string{"0.0.0.0:8080", "[::]:8080", "localhost:8080", "127.0.0.1:0", "127.0.0.1:65536", "bad", "192.0.2.1:8080"} {
		if _, err := ParseListen(value); err == nil {
			t.Errorf("accepted %q", value)
		}
	}
}

func TestHandler(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/health/live", 200},
		{"HEAD", "/health/live", 200},
		{"POST", "/health/live", 405},
		{"GET", "/health/ready", 404},
		{"GET", "/unknown-foundation-path", 404},
	} {
		rec := httptest.NewRecorder()
		Handler().ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, rec.Code, tc.want)
		}
		if tc.method == "GET" && tc.want == 200 {
			if rec.Body.String() != "{\"status\":\"alive\"}\n" || rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("invalid health response")
			}
		}
	}
}

func TestServeLifecycle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- Serve(ctx, ln, slog.New(slog.NewJSONHandler(io.Discard, nil)), slog.New(slog.NewJSONHandler(io.Discard, nil)))
	}()
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 2 * time.Second, Transport: transport}
	resp, err := client.Get("http://" + ln.Addr().String() + "/health/live")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	req, err := http.NewRequest(http.MethodGet, "http://"+ln.Addr().String()+"/health/live", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "foundation.invalid"
	blocked, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, blocked.Body); err != nil {
		t.Fatal(err)
	}
	_ = blocked.Body.Close()
	if blocked.StatusCode != http.StatusMisdirectedRequest || blocked.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected response to nonlocal authority: %d", blocked.StatusCode)
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(7 * time.Second):
		t.Fatal("server did not stop")
	}
}

func TestAccessLogRedaction(t *testing.T) {
	var output bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&output, nil))
	h := AccessHandler(Handler(), log)
	req := httptest.NewRequest("GET", "/secret-canary?token=secret-canary", nil)
	req.Header.Set("Authorization", "secret-canary")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 404 || !strings.Contains(output.String(), "\"status\":404") || strings.Contains(output.String(), "secret-canary") {
		t.Fatalf("unexpected access log or status: %d", rec.Code)
	}
}

func TestLoggingHealth(t *testing.T) {
	for _, tc := range []struct {
		dropped func() uint64
		code    int
		text    string
	}{
		{nil, 503, "unavailable"},
		{func() uint64 { return 0 }, 200, "\"dropped\":0"},
		{func() uint64 { return 2 }, 503, "\"dropped\":2"},
	} {
		rec := httptest.NewRecorder()
		handler(tc.dropped).ServeHTTP(rec, httptest.NewRequest("GET", "/health/logging", nil))
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.text) {
			t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
		}
	}
}

func TestRequestIdentity(t *testing.T) {
	var output bytes.Buffer
	h := AccessHandler(Handler(), slog.New(slog.NewJSONHandler(&output, nil)))
	first := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/health/live", nil)
	request.Header.Set("X-Request-ID", "external-secret")
	h.ServeHTTP(first, request)
	id := first.Header().Get("X-Request-ID")
	if len(id) != 32 || !strings.Contains(output.String(), id) || strings.Contains(output.String(), "external-secret") {
		t.Fatal("request correlation failed")
	}
	second := httptest.NewRecorder()
	h.ServeHTTP(second, httptest.NewRequest("GET", "/health/live", nil))
	if second.Header().Get("X-Request-ID") == id {
		t.Fatal("duplicate request identity")
	}
}

func TestFoundationHealth(t *testing.T) {
	c := lifecycle.Create()
	h := handlerWithLifecycle(nil, c)
	check := func(status int, state string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/health/foundation", nil))
		if rec.Code != status || !strings.Contains(rec.Body.String(), "\"state\":\""+state+"\"") {
			t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
		}
	}
	check(503, "new")
	if err := c.Start(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	check(200, "ready")
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	check(503, "draining")
}

func TestPanicRedaction(t *testing.T) {
	var output bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&output, nil))
	h := AccessHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret-canary") }), log)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 500 || strings.Contains(output.String()+rec.Body.String(), "secret-canary") || !strings.Contains(output.String(), "http.handler_panic") {
		t.Fatal("panic leaked or not handled")
	}
	h = AccessHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200); panic("secret-canary") }), log)
	defer func() {
		if recover() != http.ErrAbortHandler {
			t.Fatal("unsafe abort")
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}

func TestServeFailureAndCanceled(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if err := Serve(context.Background(), ln, log, log); err == nil {
		t.Fatal("closed listener accepted")
	}
	ln, err = net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Serve(ctx, ln, log, log); err != context.Canceled {
		t.Fatalf("canceled startup: %v", err)
	}
	if _, err := ln.Accept(); !errors.Is(err, net.ErrClosed) {
		t.Fatalf("canceled startup left listener open: %v", err)
	}
}

func TestBackgroundHealth(t *testing.T) {
	ctx := context.Background()
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	jobs, err := background.Start(ctx, workers.DefaultLimits(), log)
	if err != nil {
		t.Fatal(err)
	}
	h := handlerWithBackground(nil, nil, jobs)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health/background", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"active\":true") || !strings.Contains(rec.Body.String(), "\"completed\":1") {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if err := jobs.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health/background", nil))
	if rec.Code != 503 || !strings.Contains(rec.Body.String(), "\"active\":false") {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func FuzzParseListen(f *testing.F) {
	for _, seed := range []string{"127.0.0.1:8080", "[::1]:8080", "0.0.0.0:80", "localhost:80", "127.0.0.1:0", "bad"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		addr, err := ParseListen(input)
		if err == nil && (!addr.IsValid() || !addr.Addr().IsLoopback() || addr.Port() == 0 || addr.Addr().Zone() != "") {
			t.Fatal("unsafe listener accepted")
		}
	})
}

func TestProcessHealth(t *testing.T) {
	c := lifecycle.Create()
	if err := c.Start(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	h := handlerWithLifecycle(nil, c)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/health/process", nil))
	var s metrics.ProcessSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil || rec.Code != 200 || s.HeapBytes == 0 || s.Goroutines < 1 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(rec.Code, s, err)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/health/process", nil))
	if rec.Code != 405 {
		t.Fatal(rec.Code)
	}
}

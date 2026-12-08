package httpserver

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://" + ln.Addr().String() + "/health/live")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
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

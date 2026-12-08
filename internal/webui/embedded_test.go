//go:build netrix_ui

package webui

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestEmbeddedUI(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Netrix") || rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("missing embedded UI")
	}
	paths := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`).FindAllStringSubmatch(rec.Body.String(), -1)
	if len(paths) < 2 {
		t.Fatal("missing compiled JS/CSS assets")
	}
	for _, match := range paths {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", match[1], nil))
		if rec.Code != 200 || rec.Body.Len() == 0 {
			t.Fatalf("missing asset %s", match[1])
		}
	}
}

func TestNoDirectoryListing(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	for _, path := range []string{"/assets/", "/assets/missing.js", "/unknown"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 404 {
			t.Fatalf("%s: got %d", path, rec.Code)
		}
	}
}

func TestEmbeddedFrontendNotices(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/third-party-notices.txt", nil))
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/plain") || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("notice response status=%d headers=%v", rec.Code, rec.Header())
	}
	for _, expected := range []string{"@vue/reactivity ", "@vue/runtime-core ", "@vue/runtime-dom ", "@vue/shared ", "tailwindcss ", "vite ", "Permission is hereby granted"} {
		if !strings.Contains(rec.Body.String(), expected) {
			t.Errorf("missing notice for %q", expected)
		}
	}
}

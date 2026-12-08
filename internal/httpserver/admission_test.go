package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AfazTech/IBSng/internal/lifecycle"
)

func TestLocalAdmission(t *testing.T) {
	c := lifecycle.Create()
	h := localAdmission(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), c)
	check := func(path string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != want {
			t.Fatal(path, w.Code)
		}
	}
	check("/", 503)
	check("/health/live", 204)
	if err := c.Start(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	check("/", 204)
	if c.Snapshot().InFlight != 0 {
		t.Fatal("lease leaked")
	}
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	check("/", 503)
	check("/health/background", 204)
	if err := c.WaitDrained(context.Background()); err != nil {
		t.Fatal(err)
	}
}

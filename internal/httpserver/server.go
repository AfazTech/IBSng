// Package httpserver provides the initial local HTTP transport.
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// ParseListen deliberately restricts the foundation server to numeric loopback
// addresses. Public listeners require the later authentication/TLS gates.
func ParseListen(value string) (netip.AddrPort, error) {
	addr, err := netip.ParseAddrPort(value)
	if err != nil || !addr.Addr().IsLoopback() || addr.Addr().Zone() != "" || addr.Port() == 0 {
		return netip.AddrPort{}, errors.New("listen must be a numeric loopback IP with a nonzero port")
	}
	return addr, nil
}

// Handler exposes liveness only; it makes no readiness or database claim.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write([]byte("{\"status\":\"alive\"}\n"))
	})
	return mux
}

// Serve owns the HTTP lifecycle until cancellation or a listener failure.
func Serve(ctx context.Context, ln net.Listener, log *slog.Logger) error {
	srv := &http.Server{
		Handler:           Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8192,
	}
	result := make(chan error, 1)
	go func() { result <- srv.Serve(ln) }()
	log.Info("HTTP listener started", "event", "http.started", "address", ln.Addr().String())
	select {
	case err := <-result:
		_ = srv.Close()
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdownCtx)
		if err != nil {
			_ = srv.Close()
		}
		serveErr := <-result
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil
		}
		if err == nil && serveErr == nil {
			log.Info("HTTP listener stopped", "event", "http.stopped")
		}
		return errors.Join(err, serveErr)
	}
}

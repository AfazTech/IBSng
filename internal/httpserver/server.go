// Package httpserver provides the initial local HTTP transport.
package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"github.com/AfazTech/IBSng/internal/background"
	"github.com/AfazTech/IBSng/internal/lifecycle"
	"github.com/AfazTech/IBSng/internal/metrics"
	"github.com/AfazTech/IBSng/internal/webui"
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
	return handler(nil)
}

func handler(dropped func() uint64) http.Handler {
	return handlerWithLifecycle(dropped, nil)
}

func handlerWithLifecycle(dropped func() uint64, life *lifecycle.Controller) http.Handler {
	return handlerWithBackground(dropped, life, nil)
}

func handlerWithBackground(dropped func() uint64, life *lifecycle.Controller, jobs *background.Service) http.Handler {
	mux := http.NewServeMux()
	if jobs != nil {
		mux.HandleFunc("GET /health/background", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			s := jobs.Snapshot()
			if !s.Active {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			_ = json.NewEncoder(w).Encode(s)
		})
	}
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write([]byte("{\"status\":\"alive\"}\n"))
	})
	mux.HandleFunc("GET /health/logging", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if dropped == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("{\"status\":\"unavailable\"}\n"))
			return
		}
		n := dropped()
		status := "ok"
		if n > 0 {
			status = "degraded"
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(struct {
			Status  string `json:"status"`
			Dropped uint64 `json:"dropped"`
		}{status, n})
	})
	if life != nil {
		mux.HandleFunc("GET /health/process", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			_ = json.NewEncoder(w).Encode(metrics.Process(life.Snapshot().UptimeMS))
		})
		mux.HandleFunc("GET /health/foundation", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			snapshot := life.Snapshot()
			if snapshot.State != lifecycle.Ready {
				w.WriteHeader(http.StatusServiceUnavailable)
			}
			_ = json.NewEncoder(w).Encode(snapshot)
		})
	}
	webui.Register(mux)
	if life == nil {
		return mux
	}
	return localAdmission(mux, life)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *statusWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

// AccessHandler records only a fixed event name, status and elapsed time.
// No raw URL, header, client address, body or arbitrary method is logged.
func AccessHandler(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			http.Error(w, "request unavailable", http.StatusServiceUnavailable)
			return
		}
		requestID := hex.EncodeToString(id[:])
		w.Header().Set("X-Request-ID", requestID)
		rec := &statusWriter{ResponseWriter: w}
		defer func() {
			if recover() != nil {
				log.Error("HTTP handler aborted", "event", "http.handler_panic", "module", "http", "request_id", requestID)
				if rec.status != 0 {
					panic(http.ErrAbortHandler)
				}
				http.Error(rec, "internal server error", http.StatusInternalServerError)
			}
			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			log.Info("HTTP request completed", "event", "http.request", "module", "http", "status", rec.status, "request_id", requestID, "duration_us", time.Since(started).Microseconds())
		}()
		next.ServeHTTP(rec, r)
	})
}

// Serve owns the HTTP lifecycle until cancellation or a listener failure.
func Serve(ctx context.Context, ln net.Listener, log, access *slog.Logger) error {
	return ServeWithHealth(ctx, ln, log, access, nil)
}

func ServeWithHealth(ctx context.Context, ln net.Listener, log, access *slog.Logger, dropped func() uint64) error {
	return ServeWithBackground(ctx, ln, log, access, dropped, nil)
}

func ServeWithBackground(ctx context.Context, ln net.Listener, log, access *slog.Logger, dropped func() uint64, jobs *background.Service) error {
	listener := limitConnections(ln, maxLocalConnections)
	defer listener.Close()
	life := lifecycle.Create()
	if err := life.Start(ctx, nil); err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           AccessHandler(loopbackHost(handlerWithBackground(dropped, life, jobs)), access),
		ConnState:         listener.connState,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    8192,
	}
	result := make(chan error, 1)
	go func() { result <- srv.Serve(listener) }()
	log.Info("HTTP listener started", "event", "http.started", "address", ln.Addr().String())
	select {
	case err := <-result:
		_ = life.BeginDrain()
		_ = srv.Close()
		_ = life.Finish(false)
		return err
	case <-ctx.Done():
		_ = life.BeginDrain()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdownCtx)
		if err == nil {
			err = life.WaitDrained(shutdownCtx)
		}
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
		_ = life.Finish(err == nil && serveErr == nil)
		return errors.Join(err, serveErr)
	}
}

// Binding to loopback constrains the network path. Checking the effective
// authority also keeps requests for arbitrary DNS names out of local routes.
func loopbackHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		} else if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			host = host[1 : len(host)-1]
		}
		ip, err := netip.ParseAddr(host)
		if !strings.EqualFold(host, "localhost") && (err != nil || ip.Zone() != "" || !ip.IsLoopback()) {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "misdirected request", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Keep diagnostic routes reachable while ordinary local HTTP requests drain.
func localAdmission(next http.Handler, life *lifecycle.Controller) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health/live", "/health/logging", "/health/foundation", "/health/process", "/health/background":
			next.ServeHTTP(w, r)
			return
		}
		release, err := life.Enter()
		if err != nil {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}
		defer release()
		next.ServeHTTP(w, r)
	})
}

package logging

import (
	"context"
	"encoding/hex"
	"errors"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/AfazTech/IBSng/internal/metrics"
)

var ErrDiagnostic = errors.New("invalid diagnostic policy")

// DiagnosticSettings is an independent, expiring diagnostic policy.
// Zero is disabled. Debug level 4 enables safe worker metadata only.
type DiagnosticSettings struct {
	TTLSeconds     int  `json:"ttl_seconds"`
	DebugLevel     int  `json:"debug_level"`
	RadiusIncoming bool `json:"radius_incoming"`
	RadiusOutgoing bool `json:"radius_outgoing"`
	Server         bool `json:"server"`
	Database       bool `json:"database"`
	Events         bool `json:"events"`
}

func (s DiagnosticSettings) Validate() error {
	if s.TTLSeconds < 0 || s.TTLSeconds > 900 || s.DebugLevel < 0 || s.DebugLevel > 4 {
		return ErrDiagnostic
	}
	if s.TTLSeconds == 0 && (s.DebugLevel != 0 || s.RadiusIncoming || s.RadiusOutgoing || s.Server || s.Database || s.Events) {
		return ErrDiagnostic
	}
	return nil
}

type activePolicy struct {
	settings DiagnosticSettings
	until    time.Time
}

// Diagnostics exposes only typed safe metadata, no raw packets, queries,
// arguments, error strings or credentials. Policy updates are atomic.
// A future authenticated administrator service must authorize and audit them.
type Diagnostics struct {
	streams map[Category]*slog.Logger
	policy  atomic.Pointer[activePolicy]
	now     func() time.Time
}

func newDiagnostics(streams map[Category]*slog.Logger, now func() time.Time) *Diagnostics {
	return &Diagnostics{streams: streams, now: now}
}

func (d *Diagnostics) Configure(settings DiagnosticSettings) error {
	if err := settings.Validate(); err != nil {
		return err
	}
	d.policy.Store(&activePolicy{settings: settings, until: d.now().Add(time.Duration(settings.TTLSeconds) * time.Second)})
	return nil
}

func (d *Diagnostics) Current() DiagnosticSettings {
	p := d.policy.Load()
	if p == nil || !d.now().Before(p.until) {
		return DiagnosticSettings{}
	}
	return p.settings
}

func (d *Diagnostics) emit(ctx context.Context, category Category, event, message string, fields ...any) bool {
	log, ok := d.streams[category]
	if !ok || !log.Enabled(ctx, slog.LevelInfo) {
		return false
	}
	log.InfoContext(ctx, message, append([]any{"event", event, "module", string(category)}, fields...)...)
	return true
}

var knownPacketLabels = func() map[string]bool {
	labels := make(map[string]bool)
	for code := 0; code < 256; code++ {
		labels[metrics.LegacyPacketLabel(uint8(code))] = true
	}
	return labels
}()

type Correlation [16]byte
type Direction uint8

const (
	Incoming Direction = iota
	Outgoing
)

func (d *Diagnostics) Radius(ctx context.Context, category Category, direction Direction, code, id uint8, correlation Correlation) bool {
	p := d.Current()
	if direction > Outgoing || (category != RadiusAuth && category != RadiusAccounting && category != RadiusCoA) {
		return false
	}
	event := "diagnostic.radius_in"
	if direction == Incoming && !p.RadiusIncoming {
		return false
	}
	if direction == Outgoing {
		if !p.RadiusOutgoing {
			return false
		}
		event = "diagnostic.radius_out"
	}
	return d.emit(ctx, category, event, "RADIUS diagnostic", "packet_code", int(code), "packet_label", metrics.LegacyPacketLabel(code), "packet_id", int(id), "request_id", hex.EncodeToString(correlation[:]))
}

func (d *Diagnostics) Server(ctx context.Context, status int, correlation Correlation, duration time.Duration) bool {
	if !d.Current().Server || status < 100 || status > 599 || duration < 0 {
		return false
	}
	return d.emit(ctx, APIAccess, "diagnostic.server", "server diagnostic", "status", status, "request_id", hex.EncodeToString(correlation[:]), "duration_us", duration.Microseconds())
}

// QueryTemplateID is a registered numeric statement identifier, not raw SQL.
type QueryTemplateID uint32

func (d *Diagnostics) Database(ctx context.Context, id QueryTemplateID, duration time.Duration) bool {
	if !d.Current().Database || id == 0 || duration < 0 {
		return false
	}
	return d.emit(ctx, Database, "diagnostic.database", "database diagnostic", "statement_id", uint64(id), "duration_us", duration.Microseconds())
}

func (d *Diagnostics) Event(ctx context.Context, id uint32) bool {
	if !d.Current().Events || id == 0 {
		return false
	}
	return d.emit(ctx, Jobs, "diagnostic.event", "event diagnostic", "job_id", uint64(id))
}

func (d *Diagnostics) Worker(ctx context.Context, id uint32) bool {
	if d.Current().DebugLevel < 4 || id == 0 {
		return false
	}
	return d.emit(ctx, Jobs, "diagnostic.worker", "worker diagnostic", "worker_id", uint64(id))
}

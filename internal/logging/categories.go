package logging

import (
	"context"
	"errors"
	"log/slog"
)

type Category string

const (
	App              Category = "app"
	APIAccess        Category = "api-access"
	Error            Category = "error"
	RadiusAuth       Category = "radius-auth"
	RadiusAccounting Category = "radius-accounting"
	RadiusCoA        Category = "radius-coa"
	Billing          Category = "billing"
	Security         Category = "security"
	Audit            Category = "audit"
	Migration        Category = "migration"
	Jobs             Category = "jobs"
	Database         Category = "database"
)

var categories = [...]Category{App, APIAccess, Error, RadiusAuth, RadiusAccounting, RadiusCoA, Billing, Security, Audit, Migration, Jobs, Database}

// Logger returns only a registered category; no user-controlled path is used.
// Callers must use constant messages and vetted scalar fields. Audit here is
// an operational mirror, never a substitute for transactional audit storage.
func (s *Set) Logger(category Category) (*slog.Logger, bool) {
	logger, ok := s.streams[category]
	return logger, ok
}

type errorMirror struct {
	primary   slog.Handler
	secondary slog.Handler
}

func (h errorMirror) Enabled(ctx context.Context, level slog.Level) bool {
	return h.primary.Enabled(ctx, level) || level >= slog.LevelError && h.secondary.Enabled(ctx, level)
}

func (h errorMirror) Handle(ctx context.Context, r slog.Record) error {
	var result error
	if h.primary.Enabled(ctx, r.Level) {
		result = h.primary.Handle(ctx, r.Clone())
	}
	if r.Level >= slog.LevelError && h.secondary.Enabled(ctx, r.Level) {
		result = errors.Join(result, h.secondary.Handle(ctx, r.Clone()))
	}
	return result
}

func (h errorMirror) WithAttrs(attrs []slog.Attr) slog.Handler {
	return errorMirror{primary: h.primary.WithAttrs(attrs), secondary: h.secondary.WithAttrs(attrs)}
}

func (h errorMirror) WithGroup(name string) slog.Handler {
	return errorMirror{primary: h.primary.WithGroup(name), secondary: h.secondary.WithGroup(name)}
}

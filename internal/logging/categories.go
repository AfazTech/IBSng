package logging

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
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

type eventIDs struct {
	instance string
	sequence atomic.Uint64
}

type eventHandler struct {
	next slog.Handler
	ids  *eventIDs
}

func (h eventHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h eventHandler) Handle(ctx context.Context, r slog.Record) error {
	record := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		record.AddAttrs(eventField(a))
		return true
	})
	record.AddAttrs(slog.String("instance_id", h.ids.instance), slog.String("event_id", fmt.Sprintf("%s-%d", h.ids.instance, h.ids.sequence.Add(1))))
	return h.next.Handle(ctx, record)
}

func (h eventHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	filtered := make([]slog.Attr, 0, len(attrs))
	for _, a := range attrs {
		filtered = append(filtered, eventField(a))
	}
	return eventHandler{next: h.next.WithAttrs(filtered), ids: h.ids}
}

func (h eventHandler) WithGroup(name string) slog.Handler {
	return eventHandler{next: h.next.WithGroup(name), ids: h.ids}
}

func eventField(a slog.Attr) slog.Attr {
	switch a.Key {
	case slog.TimeKey, slog.LevelKey, slog.MessageKey, "category", "source_category", "instance_id", "event_id":
		return slog.Attr{}
	}
	if a.Key == "" {
		a.Value = a.Value.Resolve()
		if a.Value.Kind() == slog.KindGroup {
			children := a.Value.Group()
			filtered := make([]slog.Attr, 0, len(children))
			for _, child := range children {
				filtered = append(filtered, eventField(child))
			}
			a.Value = slog.GroupValue(filtered...)
		}
	}
	return a
}

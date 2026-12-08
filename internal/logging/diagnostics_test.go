package logging

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestDiagnosticPolicy(t *testing.T) {
	for _, p := range []DiagnosticSettings{{TTLSeconds: -1}, {TTLSeconds: 901}, {DebugLevel: 5}, {DebugLevel: -1}, {RadiusIncoming: true}, {RadiusOutgoing: true}, {Server: true}, {Database: true}, {Events: true}, {DebugLevel: 4}} {
		if !errors.Is(p.Validate(), ErrDiagnostic) {
			t.Fatal(p)
		}
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var out bytes.Buffer
	s, err := Open("", 4096, 1, &out)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	d := newDiagnostics(s.streams, func() time.Time { return now })
	ctx := context.Background()
	id := Correlation{1, 2, 3}
	if d.Radius(ctx, RadiusAuth, Incoming, 1, 2, id) || d.Worker(ctx, 1) || d.Server(ctx, 200, id, time.Second) || d.Database(ctx, 1, time.Second) || d.Event(ctx, 1) {
		t.Fatal("enabled by default")
	}
	if err := d.Configure(DiagnosticSettings{TTLSeconds: 5, RadiusIncoming: true}); err != nil {
		t.Fatal(err)
	}
	if !d.Radius(ctx, RadiusAuth, Incoming, 1, 2, id) || d.Radius(ctx, RadiusAuth, Outgoing, 2, 2, id) || d.Radius(ctx, App, Incoming, 1, 2, id) || d.Radius(ctx, RadiusAuth, 9, 1, 2, id) {
		t.Fatal("incoming filter")
	}
	if err := d.Configure(DiagnosticSettings{TTLSeconds: 5, RadiusOutgoing: true, Database: true, Server: true, Events: true, DebugLevel: 4}); err != nil {
		t.Fatal(err)
	}
	if d.Radius(ctx, RadiusAuth, Incoming, 1, 2, id) || !d.Radius(ctx, RadiusAuth, Outgoing, 2, 2, id) || !d.Server(ctx, 200, id, time.Second) || !d.Database(ctx, 5, time.Millisecond) || !d.Event(ctx, 6) || !d.Worker(ctx, 7) {
		t.Fatal("enabled diagnostics")
	}
	if d.Server(ctx, 999, id, time.Second) || d.Server(ctx, 200, id, -1) || d.Database(ctx, 0, time.Second) || d.Database(ctx, 1, -1) || d.Event(ctx, 0) || d.Worker(ctx, 0) {
		t.Fatal("invalid diagnostic")
	}
	if err := d.Configure(DiagnosticSettings{TTLSeconds: 901}); !errors.Is(err, ErrDiagnostic) || !d.Current().Database {
		t.Fatal("invalid update replaced policy")
	}
	now = now.Add(5 * time.Second)
	if d.Current() != (DiagnosticSettings{}) || d.Event(ctx, 6) || d.Radius(ctx, RadiusAuth, Outgoing, 2, 2, id) {
		t.Fatal("expired policy")
	}
	for _, want := range []string{"diagnostic.radius_in", "diagnostic.radius_out", "diagnostic.server", "diagnostic.database", "diagnostic.event", "diagnostic.worker", "AccessRequest", "AccessAccept", "statement_id", "request_id"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal("missing", want)
		}
	}
	if strings.Count(out.String(), "diagnostic.radius_in") != 1 || strings.Count(out.String(), "diagnostic.radius_out") != 1 {
		t.Fatal("unexpected events")
	}
	if err := s.Diagnostics.Configure(DiagnosticSettings{TTLSeconds: 2, Events: true}); err != nil || !s.Diagnostics.Event(ctx, 1) {
		t.Fatal("runtime diagnostics not wired")
	}
}

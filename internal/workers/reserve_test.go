package workers

import (
	"context"
	"errors"
	"testing"
)

func TestTransportReservations(t *testing.T) {
	l := Limits{Global: 4, Main: 4, Event: 4, Server: 4, Radius: 4, Queue: 1, ServerReserve: 1, RadiusReserve: 1}
	p, err := New(l)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	release := make(chan struct{})
	defer func() {
		close(release)
		_ = p.Shutdown(ctx)
	}()
	block := func(context.Context) error { <-release; return nil }
	for _, class := range []Class{Main, Event, Main} {
		if _, err := p.Submit(ctx, class, block); err != nil {
			t.Fatal(err)
		}
	}
	if s := p.Snapshot(); s.Running != 2 || s.Queued != 1 {
		t.Fatal(s)
	}
	if _, err := p.Submit(ctx, Event, block); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	if _, err := p.Submit(ctx, Server, block); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Submit(ctx, Server, block); !errors.Is(err, ErrFull) {
		t.Fatal("server consumed radius reservation", err)
	}
	if _, err := p.Submit(ctx, Radius, block); err != nil {
		t.Fatal("radius reservation inaccessible", err)
	}
	if s := p.Snapshot(); s.Running != 4 || s.Queued != 1 || s.Classes[Server].Running != 1 || s.Classes[Radius].Running != 1 {
		t.Fatal(s)
	}
}

func TestReserveValidation(t *testing.T) {
	for _, pair := range [][2]int{{-1, 0}, {0, -1}, {2, 0}, {0, 2}, {1, 1}} {
		l := small()
		l.ServerReserve, l.RadiusReserve = pair[0], pair[1]
		if !errors.Is(l.Validate(), ErrConfig) {
			t.Fatal(pair)
		}
	}
	l := DefaultLimits()
	if l.ServerReserve != 1 || l.RadiusReserve != 1 || l.Validate() != nil {
		t.Fatal(l)
	}
}

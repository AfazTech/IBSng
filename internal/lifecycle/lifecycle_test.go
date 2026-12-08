package lifecycle

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestStartup(t *testing.T) {
	c := Create()
	if c.Snapshot().State != New || c.Snapshot().StartedAt != nil {
		t.Fatal("invalid initial state")
	}
	var order []string
	hooks := []Hook{
		{ID: "first", Required: true, Run: func(context.Context) error {
			order = append(order, "first")
			if c.Snapshot().State != Starting {
				t.Fatal("not starting")
			}
			return nil
		}},
		{ID: "optional", Run: func(context.Context) error { order = append(order, "optional"); return errors.New("secret-canary") }},
		{ID: "panic", Run: func(context.Context) error { panic("secret-canary") }},
		{ID: "last", Required: true, Run: func(context.Context) error { order = append(order, "last"); return nil }},
	}
	if err := c.Start(context.Background(), hooks); err != nil {
		t.Fatal(err)
	}
	s := c.Snapshot()
	if !reflect.DeepEqual(order, []string{"first", "optional", "last"}) || s.State != Degraded || s.StartedAt == nil || s.ReadyAt == nil || s.ReadyAt.Before(*s.StartedAt) || !reflect.DeepEqual(s.Failures, []Failure{{ID: "optional"}, {ID: "panic", Panic: true}}) {
		t.Fatalf("unexpected snapshot: %+v", s)
	}
	s.Failures[0].ID = "mutated"
	if c.Snapshot().Failures[0].ID != "optional" {
		t.Fatal("mutable snapshot")
	}
	if !errors.Is(c.Start(context.Background(), nil), ErrState) {
		t.Fatal("repeated startup")
	}
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	if err := c.Finish(true); err != nil || c.Snapshot().State != Stopped {
		t.Fatal("stop")
	}
	if !errors.Is(c.BeginDrain(), ErrState) {
		t.Fatal("drain stopped")
	}
}

func TestRequiredFailure(t *testing.T) {
	for _, panicked := range []bool{false, true} {
		c := Create()
		err := c.Start(context.Background(), []Hook{
			{ID: "required", Required: true, Run: func(context.Context) error {
				if panicked {
					panic("secret-canary")
				}
				return errors.New("secret-canary")
			}},
			{ID: "never", Run: func(context.Context) error { t.Fatal("later hook ran"); return nil }},
		})
		if !errors.Is(err, ErrStartup) || c.Snapshot().State != Failed || c.Snapshot().ReadyAt != nil || c.Snapshot().Failures[0].Panic != panicked {
			t.Fatal("required failure accepted")
		}
		if err := c.BeginDrain(); err != nil {
			t.Fatal(err)
		}
		if err := c.Finish(false); err != nil || c.Snapshot().State != Failed {
			t.Fatal("failure lost")
		}
		if err := c.BeginDrain(); !errors.Is(err, ErrState) {
			t.Fatalf("drain reopened after failed shutdown: %v", err)
		}
		if err := c.Finish(true); !errors.Is(err, ErrState) || c.Snapshot().State != Failed {
			t.Fatalf("failed shutdown was overwritten: %v", err)
		}
	}
}

func TestInvalidHooks(t *testing.T) {
	fn := func(context.Context) error { return nil }
	for _, hooks := range [][]Hook{{{ID: "bad space", Run: fn}}, {{ID: "nil"}}, {{ID: "a", Run: fn}, {ID: "a", Run: fn}}, make([]Hook, 129)} {
		c := Create()
		if !errors.Is(c.Start(context.Background(), hooks), ErrHook) || c.Snapshot().State != New {
			t.Fatal("invalid hooks accepted")
		}
		if !errors.Is(c.Finish(true), ErrState) {
			t.Fatal("invalid finish")
		}
	}
}

func TestDrainDuringStartup(t *testing.T) {
	c := Create()
	entered := make(chan struct{})
	release := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		result <- c.Start(context.Background(), []Hook{{ID: "blocked", Required: true, Run: func(ctx context.Context) error { close(entered); <-ctx.Done(); <-release; return ctx.Err() }}})
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("startup blocked")
	}
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	if c.Snapshot().State != Draining || !errors.Is(c.Finish(true), ErrState) {
		t.Fatal("premature finish")
	}
	close(release)
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel failed")
	}
	if err := c.Finish(true); err != nil || c.Snapshot().State != Stopped {
		t.Fatal("drain failed")
	}
}

func TestCanceledAndReady(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := Create()
	if !errors.Is(c.Start(ctx, nil), context.Canceled) || c.Snapshot().State != Failed {
		t.Fatal("canceled start")
	}
	c = Create()
	if err := c.Start(context.Background(), nil); err != nil || c.Snapshot().State != Ready {
		t.Fatal("ready")
	}
}

func TestStartupGoexitCanDrain(t *testing.T) {
	c := Create()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		_ = c.Start(ctx, []Hook{{ID: "exiting", Required: true, Run: func(context.Context) error {
			runtime.Goexit()
			return nil
		}}})
	}()
	select {
	case <-exited:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if state := c.Snapshot().State; state != Failed {
		t.Fatalf("state after exited startup hook: %s", state)
	}
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	if err := c.WaitDrained(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.Finish(false); err != nil {
		t.Fatal(err)
	}
}

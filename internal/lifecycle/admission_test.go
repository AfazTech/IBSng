package lifecycle

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestAdmissionDrain(t *testing.T) {
	c := Create()
	if _, err := c.Enter(); !errors.Is(err, ErrAdmission) {
		t.Fatal(err)
	}
	if err := c.WaitDrained(context.Background()); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	if err := c.Start(context.Background(), []Hook{{ID: "gate", Required: true, Run: func(context.Context) error {
		if _, err := c.Enter(); !errors.Is(err, ErrAdmission) {
			t.Error("startup admitted")
		}
		return nil
	}}}); err != nil {
		t.Fatal(err)
	}
	release, err := c.Enter()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.BeginDrain(); err != nil {
		t.Fatal(err)
	}
	if c.Snapshot().InFlight != 1 || !errors.Is(c.Finish(true), ErrState) {
		t.Fatal("premature finish")
	}
	if _, err := c.Enter(); !errors.Is(err, ErrAdmission) {
		t.Fatal("draining admitted", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.WaitDrained(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); release() }()
	}
	wg.Wait()
	if err := c.WaitDrained(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.Finish(true); err != nil || c.Snapshot().InFlight != 0 || c.Snapshot().State != Stopped {
		t.Fatal(err)
	}
	if _, err := c.Enter(); !errors.Is(err, ErrAdmission) {
		t.Fatal(err)
	}
}

func TestDegradedAdmission(t *testing.T) {
	c := Create()
	if err := c.Start(context.Background(), []Hook{{ID: "optional", Run: func(context.Context) error { return errors.New("fixture") }}}); err != nil {
		t.Fatal(err)
	}
	if c.Snapshot().State != Degraded {
		t.Fatal(c.Snapshot())
	}
	if _, err := c.Enter(); !errors.Is(err, ErrAdmission) {
		t.Fatal(err)
	}
}

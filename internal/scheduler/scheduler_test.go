package scheduler

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AfazTech/IBSng/internal/workers"
)

type fakeClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *fakeClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.at }
func (c *fakeClock) Add(d time.Duration) { c.mu.Lock(); defer c.mu.Unlock(); c.at = c.at.Add(d) }

func setup(t *testing.T) (*Scheduler, *fakeClock, *workers.Pool) {
	t.Helper()
	p, err := workers.New(workers.Limits{Global: 2, Main: 1, Server: 1, Event: 1, Radius: 1, Queue: 1})
	if err != nil {
		t.Fatal(err)
	}
	c := &fakeClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	s, err := New(p, 8, c.Now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		s.Stop()
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		if err := p.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	return s, c, p
}

func settle(t *testing.T, s *Scheduler, p *workers.Pool) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for p.Snapshot().Running != 0 || p.Snapshot().Queued != 0 {
		if time.Now().After(deadline) {
			t.Fatal("worker did not settle")
		}
		time.Sleep(time.Millisecond)
	}
	if err := s.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestStartupAndFixedDelay(t *testing.T) {
	s, c, p := setup(t)
	ctx := context.Background()
	calls := make(chan string, 8)
	for _, mode := range []Startup{Delayed, Async, Sync} {
		id := []string{"delayed", "async", "sync"}[mode]
		if err := s.Register(Spec{ID: id, Interval: time.Minute, Startup: mode, Task: func(context.Context) error { calls <- id; return nil }}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if <-calls != "sync" {
		t.Fatal("sync startup")
	}
	if err := s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	settle(t, s, p)
	if <-calls != "async" || len(calls) != 0 {
		t.Fatal("async startup")
	}
	c.Add(time.Minute)
	if err := s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	// Pool capacity may reject the third simultaneous job; retry after drain.
	settle(t, s, p)
	settle(t, s, p)
	if len(calls) != 3 {
		t.Fatalf("expected 3 due jobs: %d", len(calls))
	}
	for _, v := range s.Snapshot() {
		if v.Running || v.LastSuccess.IsZero() || !v.Next.Equal(c.Now().Add(time.Minute)) {
			t.Fatal(v)
		}
	}
}

func TestValidationFailureAndCancel(t *testing.T) {
	s, c, p := setup(t)
	ctx := context.Background()
	fn := func(context.Context) error { return nil }
	if _, err := New(nil, 1, c.Now); !errors.Is(err, ErrSpec) {
		t.Fatal(err)
	}
	if err := s.Tick(ctx); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	for _, spec := range []Spec{{ID: "bad space", Interval: time.Second, Task: fn}, {ID: "zero", Task: fn}, {ID: "nil", Interval: time.Second}, {ID: "priority", Interval: time.Second, Priority: 100, Task: fn}} {
		if !errors.Is(s.Register(spec), ErrSpec) {
			t.Fatal("invalid spec accepted")
		}
	}
	bad := Spec{ID: "bad", Interval: time.Second, Startup: Sync, Task: func(context.Context) error { return errors.New("secret-canary") }}
	if err := s.Register(bad); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(s.Register(bad), ErrSpec) {
		t.Fatal("duplicate")
	}
	if !errors.Is(s.Start(ctx), ErrStartup) {
		t.Fatal("startup failure not detected")
	}
	if err := s.Register(Spec{ID: "after", Interval: time.Second, Task: fn}); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	s2, err := New(p, 1, c.Now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s2.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s2.Start(ctx); !errors.Is(err, ErrState) {
		t.Fatal(err)
	}
	if err := s2.Register(Spec{ID: "late", Interval: time.Second, Startup: Sync, Task: fn}); err != nil {
		t.Fatal(err)
	}
	if !s2.Snapshot()[0].Next.Equal(c.Now().Add(time.Second)) {
		t.Fatal("late registration")
	}
	if err := s2.Register(Spec{ID: "other", Interval: time.Second, Task: fn}); !errors.Is(err, ErrCapacity) {
		t.Fatal(err)
	}
	if err := s2.Cancel("late"); err != nil {
		t.Fatal(err)
	}
	if err := s2.Cancel("missing"); !errors.Is(err, ErrSpec) {
		t.Fatal(err)
	}
	s2.Stop()
}

func TestDaily(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 3, 28, 5, 0, 0, 0, loc)
	next, err := LowLoad(loc).Next(base)
	if err != nil || next.Day() != 29 || next.Hour() != 4 || next.Minute() != 1 || next.Second() != 5 {
		t.Fatal(next, err)
	}
	gap := Daily{2, 30, 0, loc}
	next, err = gap.Next(base)
	if err != nil || next.Day() != 30 {
		t.Fatal(next, err)
	}
	next, err = Midnight(loc).Next(base)
	if err != nil || next.Day() != 29 || next.Hour() != 0 || next.Minute() != 1 {
		t.Fatal(next, err)
	}
	yes, err := Midnight(loc).CatchUp(base, next)
	if err != nil || !yes {
		t.Fatal(yes, err)
	}
	yes, err = Midnight(loc).CatchUp(next, next.Add(time.Hour))
	if err != nil || yes {
		t.Fatal(yes, err)
	}
	if _, err = (Daily{}).Next(base); !errors.Is(err, ErrDaily) {
		t.Fatal(err)
	}
	if _, err = (Daily{}).CatchUp(base, base); !errors.Is(err, ErrDaily) {
		t.Fatal(err)
	}
}

func TestCancelInFlight(t *testing.T) {
	s, c, p := setup(t)
	ctx := context.Background()
	entered := make(chan struct{})
	release := make(chan struct{})
	task := func(ctx context.Context) error { close(entered); <-ctx.Done(); <-release; return ctx.Err() }
	spec := Spec{ID: "cancel", Interval: time.Second, Startup: Async, Task: task}
	if err := s.Register(spec); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("task did not enter")
	}
	if err := s.Cancel("cancel"); err != nil {
		t.Fatal(err)
	}
	if len(s.Snapshot()) != 0 || !errors.Is(s.Register(spec), ErrSpec) {
		t.Fatal("retired ID reused")
	}
	close(release)
	settle(t, s, p)
	spec.Task = func(context.Context) error { return nil }
	if err := s.Register(spec); err != nil {
		t.Fatal(err)
	}
	c.Add(time.Second)
	if err := s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	settle(t, s, p)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if !errors.Is(s.Tick(canceled), context.Canceled) {
		t.Fatal("canceled tick")
	}
}

func TestRunAndPriority(t *testing.T) {
	s, _, _ := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if !errors.Is(s.Run(ctx, 0), ErrSpec) {
		t.Fatal("invalid tick")
	}
	calls := make(chan string, 3)
	for _, spec := range []Spec{{ID: "low", Interval: time.Hour, Startup: Async, Priority: 1}, {ID: "high", Interval: time.Hour, Startup: Async, Priority: 9}} {
		id := spec.ID
		spec.Task = func(context.Context) error { calls <- id; return nil }
		if err := s.Register(spec); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx, time.Millisecond) }()
	for _, want := range []string{"high", "low"} {
		select {
		case got := <-calls:
			if got != want {
				t.Fatalf("priority %s != %s", got, want)
			}
		case <-time.After(time.Second):
			t.Fatal("run blocked")
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("run did not stop")
	}
	if !errors.Is(s.Run(context.Background(), time.Second), ErrState) {
		t.Fatal("restart accepted")
	}
}

func TestStartupCanceled(t *testing.T) {
	for _, withJob := range []bool{false, true} {
		s, _, _ := setup(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if withJob {
			if err := s.Register(Spec{ID: "delayed", Interval: time.Second, Task: func(context.Context) error { return nil }}); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Start(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled start with job=%t: %v", withJob, err)
		}
		if err := s.Tick(context.Background()); !errors.Is(err, ErrState) {
			t.Fatalf("scheduler accepted tick after canceled start: %v", err)
		}
	}
}

func TestSnapshotReapsAfterStop(t *testing.T) {
	s, _, p := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	entered := make(chan struct{})
	if err := s.Register(Spec{ID: "stopping", Interval: time.Minute, Startup: Async, Task: func(ctx context.Context) error {
		close(entered)
		<-ctx.Done()
		return ctx.Err()
	}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if status := s.Snapshot()[0]; !status.Running {
		t.Fatal(status)
	}
	s.Stop()
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if status := s.Snapshot()[0]; status.Running || status.Failures != 1 {
		t.Fatal(status)
	}
}

func TestStopWakesRunBetweenTicks(t *testing.T) {
	s, _, _ := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	entered := make(chan struct{})
	if err := s.Register(Spec{ID: "hourly", Interval: time.Hour, Startup: Async, Task: func(ctx context.Context) error {
		close(entered)
		<-ctx.Done()
		return ctx.Err()
	}}); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- s.Run(ctx, time.Hour) }()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	s.Stop()
	s.Stop()
	select {
	case err := <-result:
		if !errors.Is(err, ErrState) {
			t.Fatalf("run after Stop: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("Stop left Run waiting for its next tick")
	}
}

func TestStopWakesQueuedSynchronousStartup(t *testing.T) {
	s, _, p := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	release := make(chan struct{})
	if _, err := p.Submit(ctx, workers.Event, func(ctx context.Context) error {
		select {
		case <-release:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}); err != nil {
		t.Fatal(err)
	}
	called := make(chan struct{}, 1)
	if err := s.Register(Spec{ID: "queued", Interval: time.Minute, Startup: Sync, Task: func(context.Context) error {
		called <- struct{}{}
		return nil
	}}); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- s.Start(ctx) }()
	for p.Snapshot().Queued != 1 {
		select {
		case <-ctx.Done():
			t.Fatal("startup job never queued")
		case <-time.After(time.Millisecond):
		}
	}
	s.Stop()
	select {
	case err := <-result:
		if !errors.Is(err, ErrState) {
			t.Fatalf("startup after Stop: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("Stop left Start waiting for a worker slot")
	}
	close(release)
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-called:
		t.Fatal("stopped startup job ran")
	default:
	}
}

func TestSynchronousStartupReturnsCallerCancellation(t *testing.T) {
	s, _, _ := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := s.Register(Spec{ID: "cancel-caller", Interval: time.Minute, Startup: Sync, Task: func(context.Context) error {
		cancel()
		return context.Canceled
	}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("startup reported %v, want caller cancellation", err)
	}
}

func TestDailyReevaluatesOffsetAcrossCivilDays(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		now, want time.Time
	}{
		{time.Date(2024, 3, 9, 12, 0, 0, 0, loc), time.Date(2024, 3, 10, 8, 1, 5, 0, time.UTC)},
		{time.Date(2024, 11, 2, 12, 0, 0, 0, loc), time.Date(2024, 11, 3, 9, 1, 5, 0, time.UTC)},
	} {
		got, err := LowLoad(loc).Next(tc.now)
		if err != nil || !got.Equal(tc.want) {
			t.Fatalf("daily after %v: got %v, %v; want %v", tc.now, got, err, tc.want)
		}
	}
}

package workers

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func wait(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case err := <-ch:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("task timed out")
		return nil
	}
}
func small() Limits { return Limits{Global: 2, Main: 1, Server: 1, Event: 1, Radius: 1, Queue: 2} }
func TestLimitsAndFIFO(t *testing.T) {
	p, err := New(small())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	release := make(chan struct{})
	entered := make(chan int, 4)
	task := func(n int) Task {
		return func(context.Context) error {
			entered <- n
			if n == 1 || n == 2 {
				<-release
			}
			return nil
		}
	}
	submit := func(c Class, n int) <-chan error {
		ch, err := p.Submit(ctx, c, task(n))
		if err != nil {
			t.Fatal(err)
		}
		return ch
	}
	a := submit(Main, 1)
	b := submit(Server, 2)
	c := submit(Main, 3)
	d := submit(Main, 4)
	if _, err := p.Submit(ctx, Main, task(5)); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	s := p.Snapshot()
	if s.Running != 2 || s.Queued != 2 || s.Rejected != 1 || s.OldestWait < 0 {
		t.Fatal(s)
	}
	<-entered
	<-entered
	close(release)
	for _, ch := range []<-chan error{a, b, c, d} {
		if err := wait(t, ch); err != nil {
			t.Fatal(err)
		}
	}
	if <-entered != 3 || <-entered != 4 {
		t.Fatal("class FIFO violated")
	}
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Submit(ctx, Main, task(5)); !errors.Is(err, ErrClosed) {
		t.Fatal(err)
	}
	if s = p.Snapshot(); s.Accepting || s.Completed != 4 || s.Running != 0 || s.Queued != 0 || s.Rejected != 2 {
		t.Fatal(s)
	}
}

func TestFailureAndValidation(t *testing.T) {
	l := DefaultLimits()
	if l.Global != 30 || l.Main != 6 || l.Server != 4 || l.Event != 4 || l.Radius != 5 {
		t.Fatal(l)
	}
	for _, bad := range []Limits{{}, {Global: 1, Main: 2}, {Global: 2, Main: 1, Server: 1, Event: 1, Radius: 1, Queue: -1}} {
		if _, err := New(bad); !errors.Is(err, ErrConfig) {
			t.Fatal(err)
		}
	}
	p, _ := New(small())
	ctx := context.Background()
	for _, tc := range []struct {
		task Task
		want error
	}{
		{func(context.Context) error { return errors.New("secret-canary") }, ErrFailed},
		{func(context.Context) error { panic("secret-canary") }, ErrPanic},
	} {
		ch, err := p.Submit(ctx, Event, tc.task)
		if err != nil || !errors.Is(wait(t, ch), tc.want) {
			t.Fatal("failure handling")
		}
	}
	fn := func(context.Context) error { return nil }
	if _, err := p.Submit(ctx, "invalid", fn); !errors.Is(err, ErrTask) {
		t.Fatal(err)
	}
	if _, err := p.Submit(ctx, Main, nil); !errors.Is(err, ErrTask) {
		t.Fatal(err)
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := p.Submit(c, Main, fn); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if s := p.Snapshot(); s.Failed != 2 || s.Completed != 2 {
		t.Fatal(s)
	}
}

func TestCancelAndDrain(t *testing.T) {
	p, _ := New(small())
	ctx := context.Background()
	ready := make(chan struct{})
	release := make(chan struct{})
	a, _ := p.Submit(ctx, Main, func(c context.Context) error { close(ready); <-c.Done(); <-release; return c.Err() })
	<-ready
	q, cancelQ := context.WithCancel(ctx)
	b, _ := p.Submit(q, Main, func(context.Context) error { t.Error("canceled task ran"); return nil })
	cancelQ()
	c, _ := p.Submit(ctx, Main, func(context.Context) error { t.Error("shutdown task ran"); return nil })
	deadline, cancel := context.WithCancel(ctx)
	cancel()
	if err := p.Shutdown(deadline); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if !errors.Is(wait(t, b), context.Canceled) || !errors.Is(wait(t, c), context.Canceled) {
		t.Fatal("queued cancellation")
	}
	close(release)
	if !errors.Is(wait(t, a), context.Canceled) {
		t.Fatal("running cancellation")
	}
	if err := p.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentAdmission(t *testing.T) {
	p, _ := New(small())
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch, err := p.Submit(context.Background(), Event, func(context.Context) error { return nil })
			if err == nil {
				<-ch
			} else if !errors.Is(err, ErrFull) && !errors.Is(err, ErrClosed) {
				t.Error(err)
			}
		}()
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	s := p.Snapshot()
	if s.Completed+s.Rejected != 100 || s.Running != 0 || s.Queued != 0 {
		t.Fatal(s)
	}
}

func TestDispatchCancelsFullQueue(t *testing.T) {
	limits := small()
	limits.Queue = 65536
	p, err := New(limits)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make([]chan error, limits.Queue)
	p.mu.Lock()
	p.queue = make([]item, limits.Queue)
	for i := range p.queue {
		results[i] = make(chan error, 1)
		p.queue[i] = item{ctx: ctx, class: Main, result: results[i], task: func(context.Context) error {
			return errors.New("canceled task ran")
		}}
	}
	cancel()
	p.dispatch()
	for _, v := range p.queue[:cap(p.queue)] {
		if v.ctx != nil || v.result != nil || v.task != nil {
			t.Error("queue retained a canceled item")
			break
		}
	}
	p.mu.Unlock()

	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	for i, ch := range results {
		if err, ok := <-ch; !ok || !errors.Is(err, context.Canceled) {
			t.Fatalf("item %d: result=%v open=%v", i, err, ok)
		}
		if _, ok := <-ch; ok {
			t.Fatalf("item %d received multiple results", i)
		}
	}
	if s := p.Snapshot(); s.Queued != 0 || s.Completed != uint64(limits.Queue) || s.Failed != s.Completed {
		t.Fatal(s)
	}
}

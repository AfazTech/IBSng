package workers

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestPrewarmReuseAndAge(t *testing.T) {
	l := small()
	l.Initial = 1
	l.MaxReleaseSeconds = 600
	base := time.Now()
	var advance atomic.Int64
	p, err := newPool(l, func() time.Time { return base.Add(time.Duration(advance.Load())) })
	if err != nil {
		t.Fatal(err)
	}
	defer p.Shutdown(context.Background())
	if s := p.Snapshot(); s.Allocated != 1 || s.Idle != 1 || s.Running != 0 {
		t.Fatal(s)
	}
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	fn := func(context.Context) error { <-release; return nil }
	a, err := p.Submit(context.Background(), Main, fn)
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Submit(context.Background(), Server, fn)
	if err != nil {
		t.Fatal(err)
	}
	c, err := p.Submit(context.Background(), Main, func(context.Context) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	advance.Store(int64(601 * time.Second))
	s := p.Snapshot()
	if s.Allocated != 2 || s.Idle != 0 || s.Stale != 2 || s.OldestRun != 601*time.Second || s.Classes[Main].Queued != 1 || s.Classes[Main].Stale != 1 || s.Classes[Main].OldestWaitMS != 601000 {
		t.Fatal(s)
	}
	delete(s.Classes, Main)
	if p.Snapshot().Classes[Main].Running != 1 {
		t.Fatal("mutable snapshot")
	}
	close(release)
	for _, ch := range []<-chan error{a, b, c} {
		if err := wait(t, ch); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 10; i++ {
		ch, err := p.Submit(context.Background(), Event, func(context.Context) error { return nil })
		if err != nil || wait(t, ch) != nil {
			t.Fatal(err)
		}
	}
	if s := p.Snapshot(); s.Allocated != 2 || s.Idle != 2 || s.Running != 0 || s.Stale != 0 {
		t.Fatal(s)
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s := p.Snapshot(); s.Allocated != 0 || s.Idle != 0 || s.Accepting {
		t.Fatal(s)
	}
}

func TestGoexitDoesNotStrandWorker(t *testing.T) {
	l := small()
	l.Initial = 1
	p, err := New(l)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Shutdown(context.Background())
	ch, err := p.Submit(context.Background(), Main, func(context.Context) error { runtime.Goexit(); return nil })
	if err != nil || !errors.Is(wait(t, ch), ErrPanic) {
		t.Fatal(err)
	}
	ch, err = p.Submit(context.Background(), Main, func(context.Context) error { return nil })
	if err != nil || wait(t, ch) != nil {
		t.Fatal(err)
	}
}

// Package background wires the non-durable worker and scheduler foundation
// into the local runtime. It is not the accounting job store.
package background

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/AfazTech/IBSng/internal/scheduler"
	"github.com/AfazTech/IBSng/internal/workers"
)

type Snapshot struct {
	Allocated    int                                   `json:"allocated"`
	Idle         int                                   `json:"idle"`
	Stale        int                                   `json:"stale"`
	OldestRunMS  int64                                 `json:"oldest_run_ms"`
	Classes      map[workers.Class]workers.ClassStatus `json:"classes"`
	Running      int                                   `json:"running"`
	Queued       int                                   `json:"queued"`
	Completed    uint64                                `json:"completed"`
	Failed       uint64                                `json:"failed"`
	Rejected     uint64                                `json:"rejected"`
	OldestWaitMS int64                                 `json:"oldest_wait_ms"`
	Active       bool                                  `json:"active"`
	Maintenance  []scheduler.JobStatus                 `json:"maintenance"`
}

type Service struct {
	pool     *workers.Pool
	schedule *scheduler.Scheduler
	cancel   context.CancelFunc
	done     chan struct{}
	mu       sync.Mutex
	active   bool
}

func Start(ctx context.Context, limits workers.Limits, log *slog.Logger) (*Service, error) {
	return start(ctx, limits, log, 300*time.Second, time.Second)
}

func start(ctx context.Context, limits workers.Limits, log *slog.Logger, interval, tick time.Duration) (*Service, error) {
	if log == nil || interval <= 0 || tick <= 0 {
		return nil, errors.New("invalid background settings")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p, err := workers.New(limits)
	if err != nil {
		return nil, err
	}
	sched, err := scheduler.New(p, 128, time.Now)
	if err != nil {
		_ = p.Shutdown(context.Background())
		return nil, err
	}
	runCtx, cancel := context.WithCancel(ctx)
	b := &Service{pool: p, schedule: sched, cancel: cancel, done: make(chan struct{}), active: true}
	// Legacy backlog checker ran every 300s and warned for waits over 60s.
	// The immediate check also proves the local maintenance path on startup.
	err = sched.Register(scheduler.Spec{ID: "worker-backlog", Interval: interval, Startup: scheduler.Sync, Priority: 10, Task: func(context.Context) error {
		checkBacklog(p.Snapshot(), log)
		return nil
	}})
	if err == nil {
		err = sched.Start(runCtx)
	}
	if err != nil {
		cancel()
		sched.Stop()
		_ = p.Shutdown(context.Background())
		return nil, err
	}
	go b.run(runCtx, tick, log)
	return b, nil
}

func (b *Service) run(ctx context.Context, interval time.Duration, log *slog.Logger) {
	defer close(b.done)
	defer b.schedule.Stop()
	defer func() { b.mu.Lock(); b.active = false; b.mu.Unlock() }()
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := b.schedule.Tick(ctx); err != nil {
				if ctx.Err() == nil {
					log.Error("scheduler stopped", "event", "jobs.scheduler_failed", "module", "jobs")
				}
				return
			}
		}
	}
}

func (b *Service) Snapshot() Snapshot {
	b.mu.Lock()
	active := b.active
	b.mu.Unlock()
	p := b.pool.Snapshot()
	return Snapshot{Allocated: p.Allocated, Idle: p.Idle, Stale: p.Stale, OldestRunMS: p.OldestRun.Milliseconds(), Classes: p.Classes, Running: p.Running, Queued: p.Queued, Completed: p.Completed, Failed: p.Failed, Rejected: p.Rejected, OldestWaitMS: p.OldestWait.Milliseconds(), Active: active && p.Accepting, Maintenance: b.schedule.Snapshot()}
}

// Stop joins the tick loop, then drains/cancels the bounded worker pool.
func (b *Service) Stop(ctx context.Context) error {
	b.cancel()
	select {
	case <-b.done:
	case <-ctx.Done():
		return errors.Join(ctx.Err(), b.pool.Shutdown(ctx))
	}
	return b.pool.Shutdown(ctx)
}

func checkBacklog(s workers.Snapshot, log *slog.Logger) {
	if s.Stale > 0 {
		log.Warn("worker lease delayed", "event", "jobs.stale_worker", "module", "jobs", "duration_us", s.OldestRun.Microseconds(), "status", s.Stale)
	}

	if s.OldestWait > 60*time.Second {
		log.Error("worker queue delayed", "event", "jobs.backlog", "module", "jobs", "duration_us", s.OldestWait.Microseconds())
	}
}

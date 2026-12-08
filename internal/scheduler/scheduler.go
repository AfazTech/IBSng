// Package scheduler runs bounded, non-durable maintenance jobs.
// Financial or accounting jobs require the durable P03/P06 execution path.
package scheduler

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"sync"
	"time"

	"github.com/AfazTech/IBSng/internal/workers"
)

type Startup uint8

const (
	Delayed Startup = iota
	Async
	Sync
)

var (
	ErrSpec     = errors.New("invalid scheduled job")
	ErrState    = errors.New("invalid scheduler state")
	ErrCapacity = errors.New("scheduler capacity exhausted")
	ErrStartup  = errors.New("synchronous startup job failed")
	idPattern   = regexp.MustCompile(`^[a-z][a-z0-9._-]{0,63}$`)
)

type Spec struct {
	ID       string
	Interval time.Duration
	Priority int
	Startup  Startup
	Task     workers.Task
}

type JobStatus struct {
	ID          string
	Next        time.Time
	Running     bool
	LastAttempt time.Time
	LastSuccess time.Time
	Failures    uint64
	Rejected    uint64
}

type job struct {
	spec        Spec
	status      JobStatus
	result      <-chan error
	completedAt time.Time
	cancel      context.CancelFunc
	retired     bool
}

type Scheduler struct {
	mu       sync.Mutex
	pool     *workers.Pool
	now      func() time.Time
	jobs     map[string]*job
	order    []string
	capacity int
	started  bool
	starting bool
	stopped  bool
	done     chan struct{}
}

func New(pool *workers.Pool, capacity int, clock func() time.Time) (*Scheduler, error) {
	if pool == nil || capacity < 1 || capacity > 4096 || clock == nil {
		return nil, ErrSpec
	}
	return &Scheduler{pool: pool, now: clock, jobs: make(map[string]*job), capacity: capacity, done: make(chan struct{})}, nil
}

// Register supports startup registration and late registration. Late jobs
// start after their interval regardless of their startup mode (legacy rule).
func (s *Scheduler) Register(spec Spec) error {
	if !idPattern.MatchString(spec.ID) || spec.Task == nil || spec.Interval <= 0 || spec.Startup > Sync || spec.Priority < 0 || spec.Priority >= 100 {
		return ErrSpec
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || s.starting {
		return ErrState
	}
	if _, exists := s.jobs[spec.ID]; exists {
		return ErrSpec
	}
	if len(s.jobs) >= s.capacity {
		return ErrCapacity
	}
	j := &job{spec: spec, status: JobStatus{ID: spec.ID}}
	if s.started {
		j.status.Next = s.now().Add(spec.Interval)
	}
	s.jobs[spec.ID] = j
	s.order = append(s.order, spec.ID)
	return nil
}

// Start executes synchronous startup jobs in registration order. A failure
// stops startup instead of reporting false readiness. Async startup jobs
// dispatch on the first Tick; no duplicate overlapping executions.
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.started || s.starting || s.stopped {
		s.mu.Unlock()
		return ErrState
	}
	s.starting = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.starting = false
		s.mu.Unlock()
	}()
	for _, id := range s.order {
		s.mu.Lock()
		j := s.jobs[id]
		mode := j.spec.Startup
		now := s.now()
		j.status.Next = now.Add(j.spec.Interval)
		if mode == Async {
			j.status.Next = now
		}
		s.mu.Unlock()
		if ctx.Err() != nil {
			s.Stop()
			return ctx.Err()
		}
		if mode == Sync {
			s.mu.Lock()
			if s.stopped {
				s.mu.Unlock()
				return ErrState
			}
			if err := s.submit(ctx, j); err != nil {
				s.stopLocked()
				s.mu.Unlock()
				if err := ctx.Err(); err != nil {
					return err
				}
				return ErrStartup
			}
			ch := j.result
			s.mu.Unlock()
			select {
			case err := <-ch:
				s.mu.Lock()
				s.reap(j, err)
				stopped := s.stopped
				s.mu.Unlock()
				if err := ctx.Err(); err != nil {
					s.Stop()
					return err
				}
				if stopped {
					return ErrState
				}
				if err != nil {
					s.Stop()
					return ErrStartup
				}
			case <-ctx.Done():
				s.Stop()
				return ctx.Err()
			case <-s.done:
				if err := ctx.Err(); err != nil {
					return err
				}
				return ErrState
			}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return ErrState
	}
	if err := ctx.Err(); err != nil {
		s.stopLocked()
		return err
	}
	s.started = true
	return nil
}

func (s *Scheduler) submit(ctx context.Context, j *job) error {
	child, cancel := context.WithCancel(ctx)
	class := workers.Main
	if j.spec.Priority < 10 {
		class = workers.Event
	}
	ch, err := s.pool.Submit(child, class, func(c context.Context) error {
		defer func() { s.mu.Lock(); j.completedAt = s.now(); s.mu.Unlock() }()
		return j.spec.Task(c)
	})
	if err != nil {
		cancel()
		j.status.Rejected++
		return err
	}
	j.status.LastAttempt = s.now()
	j.status.Running = true
	j.result = ch
	j.cancel = cancel
	return nil
}

func (s *Scheduler) reap(j *job, err error) {
	j.cancel()
	j.cancel = nil
	j.result = nil
	j.status.Running = false
	finished := j.completedAt
	if finished.IsZero() {
		finished = s.now()
	}
	j.completedAt = time.Time{}
	if err == nil {
		j.status.LastSuccess = finished
	} else {
		j.status.Failures++
	}
	j.status.Next = finished.Add(j.spec.Interval)
}

// reapCompleted runs with mu held and outside synchronous startup, which
// waits on job results itself.
func (s *Scheduler) reapCompleted() {
	for id, j := range s.jobs {
		if j.result != nil {
			select {
			case err := <-j.result:
				s.reap(j, err)
			default:
			}
		}
		if j.retired && j.result == nil {
			delete(s.jobs, id)
		}
	}
}

// Tick reaps completed work and dispatches due jobs by due time, priority
// (higher first), then stable ID. A saturated pool retries on the next tick.
func (s *Scheduler) Tick(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.started || s.stopped {
		return ErrState
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	now := s.now()
	s.reapCompleted()
	var due []*job
	for _, j := range s.jobs {
		if !j.retired && j.result == nil && !j.status.Next.After(now) {
			due = append(due, j)
		}
	}
	sort.Slice(due, func(a, b int) bool {
		x, y := due[a], due[b]
		if !x.status.Next.Equal(y.status.Next) {
			return x.status.Next.Before(y.status.Next)
		}
		if x.spec.Priority != y.spec.Priority {
			return x.spec.Priority > y.spec.Priority
		}
		return x.spec.ID < y.spec.ID
	})
	for _, j := range due {
		_ = s.submit(ctx, j)
	}
	return nil
}

// Cancel removes queued scheduling and requests cancellation of in-flight
// work. It does not force interrupt non-cooperative tasks.
func (s *Scheduler) Cancel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.starting {
		return ErrState
	}
	j, ok := s.jobs[id]
	if !ok || j.retired {
		return ErrSpec
	}
	if j.cancel != nil {
		j.cancel()
		j.retired = true
	} else {
		delete(s.jobs, id)
	}
	for i, v := range s.order {
		if v == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	return nil
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
}

func (s *Scheduler) stopLocked() {
	if s.stopped {
		return
	}
	s.stopped = true
	close(s.done)
	for _, j := range s.jobs {
		if j.cancel != nil {
			j.cancel()
		}
	}
}

func (s *Scheduler) Snapshot() []JobStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.starting {
		s.reapCompleted()
	}
	out := make([]JobStatus, 0, len(s.jobs))
	for _, j := range s.jobs {
		if !j.retired {
			out = append(out, j.status)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

func (s *Scheduler) Run(ctx context.Context, tick time.Duration) error {
	if tick <= 0 {
		return ErrSpec
	}
	if err := s.Start(ctx); err != nil {
		return err
	}
	defer s.Stop()
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		if err := s.Tick(ctx); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.done:
			return ErrState
		case <-t.C:
		}
	}
}

// Package workers implements bounded, in-process execution for non-durable
// background work. Durable jobs and synchronous AAA use separate contracts.
package workers

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Class string

const (
	Main   Class = "main"
	Server Class = "server"
	Event  Class = "event"
	Radius Class = "radius"
)

var (
	ErrConfig = errors.New("invalid worker limits")
	ErrClosed = errors.New("worker admission closed")
	ErrFull   = errors.New("worker queue full")
	ErrTask   = errors.New("invalid worker task")
	ErrFailed = errors.New("worker task failed")
	ErrPanic  = errors.New("worker task panicked")
)

type Limits struct {
	Global            int `json:"global"`
	Initial           int `json:"initial"`
	MaxReleaseSeconds int `json:"max_release_seconds"`
	Main              int `json:"main"`
	Server            int `json:"server"`
	Event             int `json:"event"`
	Radius            int `json:"radius"`
	ServerReserve     int `json:"server_reserve"`
	RadiusReserve     int `json:"radius_reserve"`
	Queue             int `json:"queue"`
}

func DefaultLimits() Limits {
	return Limits{Global: 30, Initial: 7, MaxReleaseSeconds: 600, Main: 6, Server: 4, Event: 4, Radius: 5, ServerReserve: 1, RadiusReserve: 1, Queue: 128}
}

func (l Limits) Validate() error {
	if !l.validate() {
		return ErrConfig
	}
	return nil
}

func (l Limits) validate() bool {
	if l.Global < 1 || l.Global > 1024 || l.Queue < 0 || l.Queue > 65536 || l.Initial < 0 || l.Initial > l.Global || l.MaxReleaseSeconds < 0 || l.MaxReleaseSeconds > 86400 {
		return false
	}
	for _, n := range []int{l.Main, l.Server, l.Event, l.Radius} {
		if n < 1 || n > l.Global {
			return false
		}
	}
	return l.ServerReserve >= 0 && l.ServerReserve <= l.Server && l.RadiusReserve >= 0 && l.RadiusReserve <= l.Radius && l.ServerReserve+l.RadiusReserve < l.Global
}

type Task func(context.Context) error

type item struct {
	ctx    context.Context
	task   Task
	result chan error
	queued time.Time
	class  Class
}

type ClassStatus struct {
	Running      int   `json:"running"`
	Queued       int   `json:"queued"`
	OldestWaitMS int64 `json:"oldest_wait_ms"`
	OldestRunMS  int64 `json:"oldest_run_ms"`
	Stale        int   `json:"stale"`
}

type Snapshot struct {
	Allocated  int
	Idle       int
	Stale      int
	OldestRun  time.Duration
	Classes    map[Class]ClassStatus
	Running    int
	Queued     int
	Rejected   uint64
	Completed  uint64
	Failed     uint64
	OldestWait time.Duration
	Accepting  bool
}

type worker struct {
	work    chan item
	started time.Time
	class   Class
}

type Pool struct {
	now       func() time.Time
	idle      []*worker
	active    map[*worker]bool
	allocated int
	mu        sync.Mutex
	limits    Limits
	caps      map[Class]int
	running   map[Class]int
	queue     []item
	ctx       context.Context
	cancel    context.CancelFunc
	done      chan struct{}
	accepting bool
	total     int
	stats     Snapshot
}

func New(l Limits) (*Pool, error) {
	return newPool(l, time.Now)
}

func newPool(l Limits, now func() time.Time) (*Pool, error) {
	if !l.validate() || now == nil {
		return nil, ErrConfig
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &Pool{limits: l, caps: map[Class]int{Main: l.Main, Server: l.Server, Event: l.Event, Radius: l.Radius}, running: make(map[Class]int), ctx: ctx, cancel: cancel, done: make(chan struct{}), accepting: true, now: now, active: make(map[*worker]bool)}
	for i := 0; i < l.Initial; i++ {
		p.idle = append(p.idle, p.createWorker())
	}
	return p, nil
}

// Submit either reserves a running slot, enqueues once, or returns an explicit
// rejection. No goroutine is created for queued tasks. Each accepted task has
// exactly one result, even if canceled or panicked.
func (p *Pool) Submit(ctx context.Context, class Class, task Task) (<-chan error, error) {
	if ctx == nil || task == nil {
		return nil, ErrTask
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.caps[class]; !ok {
		return nil, ErrTask
	}
	if !p.accepting {
		p.stats.Rejected++
		return nil, ErrClosed
	}
	p.dispatch()
	v := item{ctx: ctx, task: task, result: make(chan error, 1), queued: p.now(), class: class}
	if p.canRun(class) {
		p.launch(v)
	} else if len(p.queue) < p.limits.Queue {
		p.queue = append(p.queue, v)
	} else {
		p.stats.Rejected++
		return nil, ErrFull
	}
	return v.result, nil
}

func (p *Pool) canRun(class Class) bool {
	// Keep unused transport reservations available even under background load.
	// Each transport can use shared capacity but not the other\'s reservation.
	reserved := 0
	if class != Server {
		reserved += max(p.limits.ServerReserve-p.running[Server], 0)
	}
	if class != Radius {
		reserved += max(p.limits.RadiusReserve-p.running[Radius], 0)
	}
	return p.total < p.limits.Global-reserved && p.running[class] < p.caps[class] && (len(p.idle) > 0 || p.allocated < p.limits.Global)
}

// dispatch preserves FIFO within a class without head-of-line blocking
// other classes. All callers hold mu.
func (p *Pool) dispatch() {
	for i := 0; i < len(p.queue); {
		v := p.queue[i]
		err := v.ctx.Err()
		if err == nil {
			err = p.ctx.Err()
		}
		if err == nil && !p.canRun(v.class) {
			i++
			continue
		}
		copy(p.queue[i:], p.queue[i+1:])
		p.queue[len(p.queue)-1] = item{}
		p.queue = p.queue[:len(p.queue)-1]
		if err != nil {
			p.complete(v, err)
			continue
		}
		p.launch(v)
	}
}

// createWorker and launch hold mu (or run before publishing the pool).
func (p *Pool) createWorker() *worker {
	w := &worker{work: make(chan item, 1)}
	p.allocated++
	go func() {
		defer func() {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.allocated--
			p.dispatch()
			p.finish()
		}()
		for v := range w.work {
			p.runWorker(w, v)
		}
	}()
	return w
}

func (p *Pool) launch(v item) {
	var w *worker
	if n := len(p.idle); n > 0 {
		w = p.idle[n-1]
		p.idle[n-1] = nil
		p.idle = p.idle[:n-1]
	} else {
		w = p.createWorker()
	}
	w.started = p.now()
	w.class = v.class
	p.active[w] = true
	p.total++
	p.running[v.class]++
	w.work <- v
}

func (p *Pool) runWorker(w *worker, v item) {
	ctx, cancel := context.WithCancel(v.ctx)
	stop := context.AfterFunc(p.ctx, cancel)
	if p.ctx.Err() != nil {
		cancel()
	}
	// A callback invoking runtime.Goexit also unwinds defers. It must not
	// strand an admission slot or leave an accepted task without a result.
	err := ErrPanic
	returned := false
	defer func() {
		stop()
		cancel()
		p.mu.Lock()
		defer p.mu.Unlock()
		p.total--
		p.running[v.class]--
		delete(p.active, w)
		if returned {
			p.idle = append(p.idle, w)
		} else {
			// This worker is exiting; reserve replacement capacity now.
			// Its final defer accounts for the worker itself.
		}
		p.complete(v, err)
		if returned {
			p.dispatch()
			p.finish()
		}
		// If Goexit unwinds the worker, the outer defer dispatches.
	}()
	err = execute(ctx, v.task)
	returned = true
}

func execute(ctx context.Context, task Task) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrPanic
		}
	}()
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = task(ctx); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrFailed
	}
	return nil
}

func (p *Pool) complete(v item, err error) {
	p.stats.Completed++
	if err != nil {
		p.stats.Failed++
	}
	v.result <- err
	close(v.result)
}

func (p *Pool) finish() {
	if !p.accepting && p.total == 0 && len(p.queue) == 0 {
		for _, w := range p.idle {
			close(w.work)
		}
		p.idle = nil
		if p.allocated != 0 {
			return
		}
		select {
		case <-p.done:
		default:
			close(p.done)
			p.cancel()
		}
	}
}

// Shutdown stops admission and drains accepted tasks. If the caller's deadline
// expires, queued tasks are canceled and running tasks receive cancellation.
// Non-cooperative callbacks cannot be forcibly terminated; wait again to join.
func (p *Pool) Shutdown(ctx context.Context) error {
	p.mu.Lock()
	p.accepting = false
	p.dispatch()
	p.finish()
	p.mu.Unlock()
	select {
	case <-p.done:
		return nil
	case <-ctx.Done():
		p.cancel()
		p.mu.Lock()
		p.dispatch()
		p.finish()
		p.mu.Unlock()
		return ctx.Err()
	}
}

func (p *Pool) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.stats
	s.Running = p.total
	s.Queued = len(p.queue)
	s.Accepting = p.accepting
	now := p.now()
	s.Allocated = p.allocated
	s.Idle = len(p.idle)
	s.Classes = make(map[Class]ClassStatus, len(p.caps))
	for c := range p.caps {
		s.Classes[c] = ClassStatus{Running: p.running[c]}
	}
	for _, v := range p.queue {
		age := max(now.Sub(v.queued), 0)
		c := s.Classes[v.class]
		c.Queued++
		c.OldestWaitMS = max(c.OldestWaitMS, age.Milliseconds())
		s.OldestWait = max(s.OldestWait, age)
		s.Classes[v.class] = c
	}
	for w := range p.active {
		age := max(now.Sub(w.started), 0)
		c := s.Classes[w.class]
		c.OldestRunMS = max(c.OldestRunMS, age.Milliseconds())
		s.OldestRun = max(s.OldestRun, age)
		if p.limits.MaxReleaseSeconds > 0 && age > time.Duration(p.limits.MaxReleaseSeconds)*time.Second {
			c.Stale++
			s.Stale++
		}
		s.Classes[w.class] = c
	}
	return s
}

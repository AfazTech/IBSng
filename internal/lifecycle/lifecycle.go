// Package lifecycle tracks local process startup and draining, not domain readiness.
package lifecycle

import (
	"context"
	"errors"
	"regexp"
	"sync"
	"time"
)

type State string

const (
	New      State = "new"
	Starting State = "starting"
	Ready    State = "ready"
	Degraded State = "degraded"
	Draining State = "draining"
	Stopped  State = "stopped"
	Failed   State = "failed"
)

var (
	ErrState     = errors.New("invalid lifecycle transition")
	ErrHook      = errors.New("invalid lifecycle hook")
	ErrStartup   = errors.New("required startup hook failed")
	ErrAdmission = errors.New("lifecycle admission closed")
	idPattern    = regexp.MustCompile(`^[a-z][a-z0-9._-]{0,63}$`)
)

type Hook struct {
	ID       string
	Required bool
	Run      func(context.Context) error
}

type Failure struct {
	ID    string `json:"id"`
	Panic bool   `json:"panic"`
}

type Snapshot struct {
	State     State      `json:"state"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	ReadyAt   *time.Time `json:"ready_at,omitempty"`
	Failures  []Failure  `json:"failures"`
	UptimeMS  int64      `json:"uptime_ms"`
	InFlight  int        `json:"in_flight"`
}

type Controller struct {
	mu       sync.Mutex
	state    State
	started  time.Time
	ready    time.Time
	failures []Failure
	cancel   context.CancelFunc
	active   bool
	finished bool
	inFlight int
	drained  chan struct{}
}

func Create() *Controller {
	return &Controller{state: New, drained: make(chan struct{})}
}

// Start invokes statically supplied hooks in order. Hooks must cooperate with
// cancellation. Mandatory failure prevents readiness; optional failure is
// reported as degraded. Error values and panic payloads are never exported.
func (c *Controller) Start(ctx context.Context, hooks []Hook) error {
	if len(hooks) > 128 {
		return ErrHook
	}
	seen := make(map[string]bool, len(hooks))
	for _, h := range hooks {
		if !idPattern.MatchString(h.ID) || seen[h.ID] || h.Run == nil {
			return ErrHook
		}
		seen[h.ID] = true
	}
	c.mu.Lock()
	if c.state != New {
		c.mu.Unlock()
		return ErrState
	}
	runCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	c.active = true
	c.state = Starting
	c.started = time.Now()
	c.mu.Unlock()
	defer cancel()
	defer func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.active {
			// A hook may exit its goroutine without returning. Release startup
			// ownership so the controller can still drain.
			c.active = false
			c.cancel = nil
			if c.state == Starting {
				c.state = Failed
			}
			c.signalDrained()
		}
	}()

	var result error
	for _, h := range hooks {
		if runCtx.Err() != nil {
			break
		}
		failed, panicked := invoke(runCtx, h.Run)
		if failed {
			c.mu.Lock()
			c.failures = append(c.failures, Failure{ID: h.ID, Panic: panicked})
			c.mu.Unlock()
			if h.Required {
				result = ErrStartup
				break
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.active = false
	c.cancel = nil
	if runCtx.Err() != nil {
		result = runCtx.Err()
	}
	if c.state == Draining {
		c.signalDrained()
		return context.Canceled
	}
	if result != nil {
		c.state = Failed
		return result
	}
	c.ready = time.Now().UTC()
	c.state = Ready
	if len(c.failures) != 0 {
		c.state = Degraded
	}
	return nil
}

func invoke(ctx context.Context, run func(context.Context) error) (failed, panicked bool) {
	defer func() {
		if recover() != nil {
			failed, panicked = true, true
		}
	}()
	return run(ctx) != nil, false
}

// BeginDrain closes local admission before shutdown and cancels active startup.
func (c *Controller) BeginDrain() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.finished {
		return ErrState
	}
	switch c.state {
	case Starting, Ready, Degraded, Failed:
		c.state = Draining
		if c.cancel != nil {
			c.cancel()
		}
		c.signalDrained()
		return nil
	case Draining:
		return nil
	default:
		return ErrState
	}
}

// Finish records the result only after the caller has joined startup and drain.
func (c *Controller) Finish(success bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != Draining || c.active || c.inFlight != 0 {
		return ErrState
	}
	c.finished = true
	c.state = Stopped
	if !success {
		c.state = Failed
	}
	return nil
}

func (c *Controller) Snapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := Snapshot{State: c.state, InFlight: c.inFlight, Failures: append([]Failure{}, c.failures...)}
	if !c.started.IsZero() {
		v := c.started.UTC()
		s.StartedAt = &v
		s.UptimeMS = time.Since(c.started).Milliseconds()
	}
	if !c.ready.IsZero() {
		v := c.ready
		s.ReadyAt = &v
	}
	return s
}

// Enter reserves a local admission lease atomically with the lifecycle state.
// Degraded and failed startup are fail-closed. It does not imply AAA or DB
// readiness. Call release after all admitted work is finished.
func (c *Controller) Enter() (func(), error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state != Ready {
		return nil, ErrAdmission
	}
	c.inFlight++
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.inFlight--
			c.signalDrained()
		})
	}, nil
}

// signalDrained holds mu. It closes the completion signal only when startup
// and all admitted operations have returned. It never forces a callback out.
func (c *Controller) signalDrained() {
	if c.state != Draining || c.active || c.inFlight != 0 {
		return
	}
	select {
	case <-c.drained:
	default:
		close(c.drained)
	}
}

// WaitDrained waits for previously admitted work after BeginDrain. A timeout
// is not a successful shutdown and does not invalidate outstanding leases.
func (c *Controller) WaitDrained(ctx context.Context) error {
	c.mu.Lock()
	if c.state != Draining {
		c.mu.Unlock()
		return ErrState
	}
	done := c.drained
	c.mu.Unlock()
	select {
	case <-done:
		return nil
	default:
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

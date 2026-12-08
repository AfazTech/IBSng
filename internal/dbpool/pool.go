// Package dbpool supplies a bounded database/sql connection lease contract.
// Database engines, migrations and domain transactions are qualified in P03.
package dbpool

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"
)

var (
	ErrPolicy     = errors.New("invalid database pool policy")
	ErrBusy       = errors.New("database pool saturated")
	ErrClosed     = errors.New("database pool admission closed")
	ErrConnection = errors.New("database connection unavailable")
)

type Policy struct {
	Initial       int
	Max           int
	MaxLeaseAge   time.Duration
	CheckInterval time.Duration
}

func DefaultPolicy() Policy {
	return Policy{Initial: 3, Max: 20, MaxLeaseAge: time.Hour, CheckInterval: time.Minute}
}

func (p Policy) Validate() error {
	if p.Initial < 0 || p.Max < 1 || p.Max > 1024 || p.Initial > p.Max || p.MaxLeaseAge <= 0 || p.CheckInterval <= 0 {
		return ErrPolicy
	}
	return nil
}

type Snapshot struct {
	Active      int
	Stale       int
	Oldest      time.Duration
	Accepting   bool
	Connections sql.DBStats
}

type Pool struct {
	mu        sync.Mutex
	db        *sql.DB
	policy    Policy
	now       func() time.Time
	active    map[uint64]time.Time
	next      uint64
	accepting bool
	drained   chan struct{}
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
}

// New takes exclusive ownership of db after validating the policy.
// It prewarms distinct real connections and fails if any initial ping fails.
// The caller must not subsequently use db directly.
func New(ctx context.Context, db *sql.DB, policy Policy) (*Pool, error) {
	return newPool(ctx, db, policy, time.Now)
}

func newPool(ctx context.Context, db *sql.DB, policy Policy, now func() time.Time) (*Pool, error) {
	if db == nil || now == nil || policy.Validate() != nil {
		return nil, ErrPolicy
	}
	db.SetMaxOpenConns(policy.Max)
	db.SetMaxIdleConns(policy.Max)
	var conns []*sql.Conn
	var err error
	for i := 0; i < policy.Initial; i++ {
		var conn *sql.Conn
		conn, err = db.Conn(ctx)
		if err != nil {
			break
		}
		conns = append(conns, conn)
		if err = conn.PingContext(ctx); err != nil {
			break
		}
	}
	for _, conn := range conns {
		err = errors.Join(err, conn.Close())
	}
	if err != nil || ctx.Err() != nil {
		_ = db.Close()
		return nil, connectionError(ctx)
	}
	return &Pool{db: db, policy: policy, now: now, active: make(map[uint64]time.Time), accepting: true, drained: make(chan struct{}), done: make(chan struct{})}, nil
}

// Use reserves a lease without waiting for capacity. The callback must not
// retain the connection or leave transactions/rows open after returning.
// Caller context bounds driver acquisition and database operations.
func (p *Pool) Use(ctx context.Context, fn func(context.Context, *sql.Conn) error) error {
	if fn == nil {
		return ErrPolicy
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	if !p.accepting {
		p.mu.Unlock()
		return ErrClosed
	}
	if len(p.active) >= p.policy.Max || p.next == ^uint64(0) {
		p.mu.Unlock()
		return ErrBusy
	}
	p.next++
	id := p.next
	p.active[id] = p.now()
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.active, id)
		p.finish()
	}()
	conn, err := p.db.Conn(ctx)
	if err != nil {
		return connectionError(ctx)
	}
	defer conn.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn(ctx, conn)
}

func (p *Pool) Snapshot() Snapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := Snapshot{Active: len(p.active), Accepting: p.accepting, Connections: p.db.Stats()}
	now := p.now()
	for _, at := range p.active {
		age := now.Sub(at)
		if age > p.policy.MaxLeaseAge {
			s.Stale++
		}
		if age > s.Oldest {
			s.Oldest = age
		}
	}
	return s
}

// Check reports long-held active leases without forcibly closing them.
// Ping one available connection; saturation is an explicit ErrBusy, not
// proof of a DB outage. The owning module schedules this at CheckInterval.
func (p *Pool) Check(ctx context.Context) (Snapshot, error) {
	err := p.Use(ctx, func(ctx context.Context, conn *sql.Conn) error {
		if conn.PingContext(ctx) != nil {
			return connectionError(ctx)
		}
		return nil
	})
	return p.Snapshot(), err
}

func connectionError(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrConnection
}

func (p *Pool) CheckInterval() time.Duration { return p.policy.CheckInterval }

func (p *Pool) finish() {
	if !p.accepting && len(p.active) == 0 {
		select {
		case <-p.drained:
		default:
			close(p.drained)
		}
	}
}

// Close stops admission, waits for current leases, then closes the DB.
// A deadline never forces a live transaction to close. The owner can wait
// again, or report a blocked shutdown; the coordinator is started only once.
func (p *Pool) Close(ctx context.Context) error {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.accepting = false
		p.finish()
		p.mu.Unlock()
		go func() { defer close(p.done); <-p.drained; p.closeErr = p.db.Close() }()
	})
	select {
	case <-p.done:
		return p.closeErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

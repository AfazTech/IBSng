package dbpool

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"
)

func TestPolicy(t *testing.T) {
	p := DefaultPolicy()
	if p.Initial != 3 || p.Max != 20 || p.MaxLeaseAge != time.Hour || p.CheckInterval != time.Minute || p.Validate() != nil {
		t.Fatal(p)
	}
	for _, v := range []Policy{{}, {Initial: 3, Max: 2, MaxLeaseAge: time.Hour, CheckInterval: time.Minute}, {Initial: -1, Max: 2, MaxLeaseAge: time.Hour, CheckInterval: time.Minute}, {Max: 1025, MaxLeaseAge: time.Hour, CheckInterval: time.Minute}, {Max: 2, MaxLeaseAge: 0, CheckInterval: time.Minute}, {Max: 2, MaxLeaseAge: time.Hour, CheckInterval: 0}} {
		if !errors.Is(v.Validate(), ErrPolicy) {
			t.Fatal(v)
		}
	}
	if _, err := New(context.Background(), nil, p); !errors.Is(err, ErrPolicy) {
		t.Fatal(err)
	}
}

type leaseConnector struct {
	connect func(context.Context) (driver.Conn, error)
}

func (c leaseConnector) Connect(ctx context.Context) (driver.Conn, error) {
	return c.connect(ctx)
}
func (leaseConnector) Driver() driver.Driver { return nil }

type leaseConn struct {
	driver.Conn
	ping func(context.Context) error
}

func (c leaseConn) Ping(ctx context.Context) error { return c.ping(ctx) }
func (leaseConn) Close() error                     { return nil }

func TestCanceledLeaseAndHealthCheck(t *testing.T) {
	for _, stage := range []string{"connect", "ping"} {
		t.Run(stage, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			stop := func(ctx context.Context) error {
				cancel()
				return ctx.Err()
			}
			db := sql.OpenDB(leaseConnector{connect: func(ctx context.Context) (driver.Conn, error) {
				if stage == "connect" {
					return nil, stop(ctx)
				}
				return leaseConn{ping: stop}, nil
			}})
			policy := DefaultPolicy()
			policy.Initial = 0
			p, err := New(ctx, db, policy)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close(context.Background())
			s, err := p.Check(ctx)
			if !errors.Is(err, context.Canceled) || s.Active != 0 || !s.Accepting {
				t.Fatalf("canceled %s: snapshot=%+v error=%v", stage, s, err)
			}
		})
	}
}

func TestCanceledPrewarm(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	db := sql.OpenDB(leaseConnector{connect: func(ctx context.Context) (driver.Conn, error) {
		attempts++
		cancel()
		return nil, context.Canceled
	}})
	p, err := New(ctx, db, DefaultPolicy())
	if p != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled prewarm returned pool=%v error=%v", p, err)
	}
	if err := db.PingContext(context.Background()); err == nil || attempts != 1 {
		t.Fatal("canceled prewarm left its database open")
	}
}

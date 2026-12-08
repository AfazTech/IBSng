package qualification

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/AfazTech/IBSng/internal/dbpool"
)

func TestRealConnectionLeases(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "leases.db"))
	if err != nil {
		t.Fatal(err)
	}
	policy := dbpool.Policy{Initial: 2, Max: 2, MaxLeaseAge: time.Millisecond, CheckInterval: time.Second}
	p, err := dbpool.New(ctx, db, policy)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close(context.Background())
	if s := p.Snapshot(); s.Connections.OpenConnections != 2 || s.Active != 0 || p.CheckInterval() != time.Second {
		t.Fatal(s)
	}
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	done := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			done <- p.Use(ctx, func(ctx context.Context, c *sql.Conn) error {
				entered <- struct{}{}
				<-release
				return c.PingContext(ctx)
			})
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-ctx.Done():
			t.Fatal("lease startup")
		}
	}
	time.Sleep(3 * time.Millisecond)
	if s := p.Snapshot(); s.Active != 2 || s.Stale != 2 || s.Connections.OpenConnections != 2 {
		t.Fatal(s)
	}
	if _, err := p.Check(ctx); !errors.Is(err, dbpool.ErrBusy) {
		t.Fatal("cap not enforced", err)
	}
	stop, stopCancel := context.WithTimeout(ctx, 5*time.Millisecond)
	defer stopCancel()
	if err := p.Close(stop); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("active lease forcibly closed", err)
	}
	if err := p.Use(ctx, func(context.Context, *sql.Conn) error { return nil }); !errors.Is(err, dbpool.ErrClosed) {
		t.Fatal(err)
	}
	close(release)
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if s := p.Snapshot(); s.Active != 0 || s.Accepting || s.Connections.OpenConnections != 0 {
		t.Fatal(s)
	}
}

func TestConnectionStartupAndCheck(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "missing", "leases.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dbpool.New(ctx, db, dbpool.DefaultPolicy()); !errors.Is(err, dbpool.ErrConnection) {
		t.Fatal("startup failure not detected", err)
	}
	db, err = sql.Open("sqlite", filepath.Join(t.TempDir(), "check.db"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := dbpool.New(ctx, db, dbpool.DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close(context.Background())
	if s, err := p.Check(ctx); err != nil || s.Active != 0 || !s.Accepting {
		t.Fatal(s, err)
	}
	if err := p.Use(ctx, func(ctx context.Context, c *sql.Conn) error {
		_, err := c.ExecContext(ctx, "CREATE TABLE test (id INTEGER PRIMARY KEY)")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := p.Use(ctx, nil); !errors.Is(err, dbpool.ErrPolicy) {
		t.Fatal(err)
	}
	expired, stop := context.WithCancel(ctx)
	stop()
	if err := p.Use(expired, func(context.Context, *sql.Conn) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

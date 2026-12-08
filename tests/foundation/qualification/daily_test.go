package qualification

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/AfazTech/IBSng/internal/scheduler"
)

func TestDailyJournalRestartAndRetry(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	path := filepath.Join(t.TempDir(), "daily.db")
	open := func() (*sql.DB, *scheduler.SQLiteDailyJournal) {
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		j, err := scheduler.NewSQLiteDailyJournal(ctx, db)
		if err != nil {
			db.Close()
			t.Fatal(err)
		}
		return db, j
	}
	db, j := open()
	now := time.Date(2026, 1, 1, 2, 0, 0, 0, time.UTC)
	r := scheduler.DailyRunner{Schedule: scheduler.LowLoad(time.UTC), Journal: j, Lease: time.Minute, Retry: time.Second}
	var calls []string
	fail := true
	tasks := []scheduler.DailyTask{
		{ID: "lowload.first", Run: func(_ context.Context, key string) error { calls = append(calls, key); return nil }},
		{ID: "lowload.second", Run: func(_ context.Context, key string) error {
			calls = append(calls, key)
			if fail {
				return errors.New("secret-canary")
			}
			return nil
		}},
		{ID: "lowload.third", Run: func(_ context.Context, key string) error { calls = append(calls, key); return nil }},
	}
	if v, err := r.RunDue(ctx, now, false, tasks); err != nil || v.Attempted != 0 {
		t.Fatal(v, err)
	}
	v, err := r.RunDue(ctx, now, true, tasks)
	if !errors.Is(err, scheduler.ErrDailyTask) || v.Attempted != 3 || v.Succeeded != 2 || v.Failed != 1 {
		t.Fatal(v, err)
	}
	if !reflect.DeepEqual(calls, []string{"lowload.first/2026-01-01", "lowload.second/2026-01-01", "lowload.third/2026-01-01"}) {
		t.Fatal(calls)
	}
	if v, err := r.RunDue(ctx, now, true, tasks); err != nil || v.Skipped != 3 {
		t.Fatal(v, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, j = open()
	defer db.Close()
	r.Journal = j
	fail = false
	v, err = r.RunDue(ctx, now.Add(3*time.Second), true, tasks)
	if err != nil || v.Skipped != 2 || v.Succeeded != 1 || len(calls) != 4 || calls[3] != "lowload.second/2026-01-01" {
		t.Fatal(v, err, calls)
	}
	v, err = r.RunDue(ctx, now.Add(24*time.Hour), true, tasks)
	if err != nil || v.Succeeded != 3 {
		t.Fatal(v, err)
	}
}

func TestDailyJournalFencing(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "fence.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	other, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	j, err := scheduler.NewSQLiteDailyJournal(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	k, err := scheduler.NewSQLiteDailyJournal(ctx, other)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 1, 4, 0, 0, 0, time.UTC)
	a, ok, err := j.Claim(ctx, "daily.fixture", "2026-01-01", now, time.Minute, time.Second)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, ok, err := k.Claim(ctx, "daily.fixture", "2026-01-01", now, time.Minute, time.Second); err != nil || ok {
		t.Fatal(ok, err)
	}
	later := now.Add(time.Minute)
	b, ok, err := k.Claim(ctx, "daily.fixture", "2026-01-01", later, time.Minute, time.Second)
	if err != nil || !ok || a == b {
		t.Fatal(ok, err)
	}
	if err := j.Finish(ctx, "daily.fixture", "2026-01-01", a, later, true); !errors.Is(err, scheduler.ErrDailyLease) {
		t.Fatal(err)
	}
	if err := k.Finish(ctx, "daily.fixture", "2026-01-01", b, later, true); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := j.Claim(ctx, "daily.fixture", "2026-01-01", later.Add(time.Hour), time.Minute, time.Second); err != nil || ok {
		t.Fatal(ok, err)
	}
}

func TestDailyRetryDelayStartsWhenFailureFinishes(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "retry.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	journal, err := scheduler.NewSQLiteDailyJournal(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 7, 1, 4, 0, 0, 0, time.UTC)
	const day = "2024-07-01"
	const lease, retry = time.Minute, 5 * time.Second
	token, claimed, err := journal.Claim(ctx, "maintenance", day, start, lease, retry)
	if err != nil || !claimed {
		t.Fatalf("initial claim: %t, %v", claimed, err)
	}
	failed := start.Add(15 * time.Second)
	if err := journal.Finish(ctx, "maintenance", day, token, failed, false); err != nil {
		t.Fatal(err)
	}
	if _, claimed, err := journal.Claim(ctx, "maintenance", day, failed.Add(retry-time.Millisecond), lease, retry); err != nil || claimed {
		t.Fatalf("claimed before retry delay: %t, %v", claimed, err)
	}
	if _, claimed, err := journal.Claim(ctx, "maintenance", day, failed.Add(retry), lease, retry); err != nil || !claimed {
		t.Fatalf("did not claim at retry boundary: %t, %v", claimed, err)
	}
}

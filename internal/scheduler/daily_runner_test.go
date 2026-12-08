package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"
)

type delayedJournal struct {
	delay    time.Duration
	claimed  time.Time
	finished time.Time
}

func (j *delayedJournal) Claim(_ context.Context, _, _ string, now time.Time, _, _ time.Duration) (string, bool, error) {
	j.claimed = now
	time.Sleep(j.delay)
	return "claim", true, nil
}

func (j *delayedJournal) Finish(_ context.Context, _, _, _ string, now time.Time, _ bool) error {
	j.finished = now
	return nil
}

func TestDailyRunnerClaimLatency(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	t.Run("counts claim latency in completion", func(t *testing.T) {
		journal := &delayedJournal{delay: 20 * time.Millisecond}
		runner := DailyRunner{Schedule: Midnight(time.UTC), Journal: journal, Lease: time.Minute, Retry: time.Second}
		result, err := runner.RunDue(ctx, now, false, []DailyTask{{ID: "task", Run: func(_ context.Context, _ string) error {
			return nil
		}}})
		if err != nil || result.Succeeded != 1 || journal.finished.Sub(journal.claimed) < journal.delay {
			t.Fatalf("result=%+v err=%v elapsed=%v", result, err, journal.finished.Sub(journal.claimed))
		}
	})
	t.Run("expired claim prevents callback", func(t *testing.T) {
		journal := &delayedJournal{delay: time.Second}
		runner := DailyRunner{Schedule: Midnight(time.UTC), Journal: journal, Lease: time.Second, Retry: time.Second}
		called := false
		result, err := runner.RunDue(ctx, now, false, []DailyTask{{ID: "task", Run: func(_ context.Context, _ string) error {
			called = true
			return nil
		}}})
		if !errors.Is(err, ErrDailyJournal) || result.Succeeded != 0 || called || !journal.finished.IsZero() {
			t.Fatalf("result=%+v err=%v ran=%v completion=%v", result, err, called, journal.finished)
		}
	})
	t.Run("expired callback cannot complete claim", func(t *testing.T) {
		journal := &delayedJournal{}
		runner := DailyRunner{Schedule: Midnight(time.UTC), Journal: journal, Lease: time.Second, Retry: time.Second}
		result, err := runner.RunDue(ctx, now, false, []DailyTask{{ID: "task", Run: func(_ context.Context, _ string) error {
			time.Sleep(runner.Lease)
			return nil
		}}})
		if !errors.Is(err, ErrDailyJournal) || result.Succeeded != 0 || !journal.finished.IsZero() {
			t.Fatalf("result=%+v err=%v completion=%v", result, err, journal.finished)
		}
	})
}

package background

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/AfazTech/IBSng/internal/workers"
)

func TestMaintenanceLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	b, err := start(ctx, workers.DefaultLimits(), log, 5*time.Millisecond, time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		stop, c := context.WithTimeout(context.Background(), time.Second)
		defer c()
		if err := b.Stop(stop); err != nil {
			t.Error(err)
		}
	}()
	if s := b.Snapshot(); !s.Active || s.Completed < 1 || len(s.Maintenance) != 1 || s.Maintenance[0].LastSuccess.IsZero() {
		t.Fatal(s)
	}
	deadline := time.Now().Add(time.Second)
	for b.Snapshot().Completed < 2 {
		if time.Now().After(deadline) {
			t.Fatal("maintenance did not recur")
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	stop, c := context.WithTimeout(context.Background(), time.Second)
	defer c()
	if err := b.Stop(stop); err != nil {
		t.Fatal(err)
	}
	if s := b.Snapshot(); s.Active || s.Running != 0 || s.Queued != 0 {
		t.Fatal(s)
	}
}

func TestInvalidStart(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Start(ctx, workers.DefaultLimits(), log); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := Start(context.Background(), workers.Limits{}, log); !errors.Is(err, workers.ErrConfig) {
		t.Fatal(err)
	}
	if _, err := Start(context.Background(), workers.DefaultLimits(), nil); err == nil {
		t.Fatal("nil logger")
	}
}

func TestBacklogDiagnostic(t *testing.T) {
	var out bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&out, nil))
	checkBacklog(workers.Snapshot{OldestWait: 60 * time.Second}, log)
	if out.Len() != 0 {
		t.Fatal("threshold inclusive")
	}
	checkBacklog(workers.Snapshot{OldestWait: 61 * time.Second}, log)
	if !strings.Contains(out.String(), "jobs.backlog") || !strings.Contains(out.String(), "ERROR") {
		t.Fatal("missing backlog diagnostic")
	}
}

func TestPublicStartAndStoppedTick(t *testing.T) {
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	b, err := Start(context.Background(), workers.DefaultLimits(), log)
	if err != nil {
		t.Fatal(err)
	}
	b.schedule.Stop()
	b.cancel()
	if err := b.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if b.Snapshot().Active {
		t.Fatal("still active")
	}
}

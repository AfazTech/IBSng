package metrics

import (
	"errors"
	"math"
	"sync"
	"testing"
	"time"
)

func TestRadiusMetricSemantics(t *testing.T) {
	var r Radius
	if r.Snapshot() != (RadiusSnapshot{}) {
		t.Fatal("not zero")
	}
	for _, d := range []time.Duration{time.Second, 3 * time.Second} {
		if err := r.Handled(Authentication, d); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.Duplicate(Authentication); err != nil {
		t.Fatal(err)
	}
	if err := r.Handled(Accounting, 4*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := r.Duplicate(Accounting); err != nil {
		t.Fatal(err)
	}
	s := r.Snapshot()
	if s.Authentication != (PacketSnapshot{Handled: 2, Duplicates: 1, MeanSeconds: 2, MaxSeconds: 3}) || s.Accounting != (PacketSnapshot{Handled: 1, Duplicates: 1, MeanSeconds: 4, MaxSeconds: 4}) {
		t.Fatal(s)
	}
	if !errors.Is(r.Handled(Authentication, -1), ErrMetric) || !errors.Is(r.Handled(9, 0), ErrMetric) || !errors.Is(r.Duplicate(9), ErrMetric) {
		t.Fatal("invalid metric")
	}
	r.values[Authentication].Handled = math.MaxUint64
	r.values[Authentication].Duplicates = math.MaxUint64
	if !errors.Is(r.Handled(Authentication, time.Second), ErrMetric) || !errors.Is(r.Duplicate(Authentication), ErrMetric) {
		t.Fatal("overflow")
	}
}

func TestConcurrentRadiusMetric(t *testing.T) {
	var r Radius
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if err := r.Handled(Authentication, time.Second); err != nil {
					t.Error(err)
				}
				if err := r.Duplicate(Accounting); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	s := r.Snapshot()
	if s.Authentication.Handled != 2000 || s.Authentication.MeanSeconds != 1 || s.Accounting.Duplicates != 2000 || s.Accounting.Handled != 0 {
		t.Fatal(s)
	}
}

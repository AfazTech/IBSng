package metrics

import (
	"errors"
	"math"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestLegacyStatistics(t *testing.T) {
	var server Requests
	var cache Cache
	var radius Radius
	if err := server.Record(time.Second); err != nil {
		t.Fatal(err)
	}
	if err := server.Record(3 * time.Second); err != nil {
		t.Fatal(err)
	}
	if err := cache.Record(true); err != nil {
		t.Fatal(err)
	}
	if err := cache.Record(false); err != nil {
		t.Fatal(err)
	}
	if err := radius.Handled(Authentication, 2*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := radius.Duplicate(Accounting); err != nil {
		t.Fatal(err)
	}
	s, c, r := server.Snapshot(), cache.Snapshot(), radius.Snapshot()
	rss := uint64(4096)
	load := 1.25
	p := ProcessSnapshot{UptimeMS: 1500, RSSBytes: &rss, Load1: &load}
	want := []LegacyStatistic{
		{"acct_avg_response_time", float64(0), "seconds"},
		{"acct_duplicate_packets", uint64(1), "int"},
		{"acct_max_response_time", float64(0), "seconds"},
		{"acct_packets", uint64(0), "int"},
		{"auth_avg_response_time", float64(2), "seconds"},
		{"auth_duplicate_packets", uint64(0), "int"},
		{"auth_max_response_time", float64(2), "seconds"},
		{"auth_packets", uint64(1), "int"},
		{"load_avg", "1.25", "string"},
		{"memory_usage", uint64(4096), "bytes"},
		{"server_avg_response_time", float64(2), "seconds"},
		{"server_max_response_time", float64(3), "seconds"},
		{"server_total_requests", uint64(2), "int"},
		{"uptime", 1.5, "seconds"},
		{"user_pool_hits", uint64(1), "int"},
		{"user_pool_misses", uint64(1), "int"},
	}
	got := LegacyStatistics(&r, &s, &c, &p)
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
	got[0].Name = "changed"
	rss = 8192
	if !reflect.DeepEqual(LegacyStatistics(&r, &s, &c, &ProcessSnapshot{UptimeMS: 1500, RSSBytes: new(uint64), Load1: &load})[0], want[0]) {
		t.Fatal("mutated snapshot")
	}
	if len(LegacyStatistics(nil, nil, nil, nil)) != 0 {
		t.Fatal("fabricated services")
	}
	if got := LegacyStatistics(nil, nil, nil, &ProcessSnapshot{UptimeMS: -1}); len(got) != 1 || got[0].Value != float64(0) {
		t.Fatal(got)
	}
	for _, v := range []float64{-1, math.NaN(), math.Inf(1)} {
		if got := LegacyStatistics(nil, nil, nil, &ProcessSnapshot{Load1: &v}); len(got) != 1 {
			t.Fatal(got)
		}
	}
}

func TestStatisticsConcurrentAndLimits(t *testing.T) {
	var r Requests
	var c Cache
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if err := r.Record(time.Second); err != nil {
					t.Error(err)
				}
				if err := c.Record(j%2 == 0); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	if r.Snapshot() != (RequestSnapshot{Count: 2000, MeanSeconds: 1, MaxSeconds: 1}) || c.Snapshot() != (CacheSnapshot{Hits: 1000, Misses: 1000}) {
		t.Fatal("counter mismatch")
	}
	if !errors.Is(r.Record(-1), ErrStatistic) {
		t.Fatal("negative duration")
	}
	r.value.Count = math.MaxUint64
	c.value.Hits = math.MaxUint64
	c.value.Misses = math.MaxUint64
	if !errors.Is(r.Record(time.Second), ErrStatistic) || !errors.Is(c.Record(true), ErrStatistic) || !errors.Is(c.Record(false), ErrStatistic) {
		t.Fatal("overflow")
	}
}

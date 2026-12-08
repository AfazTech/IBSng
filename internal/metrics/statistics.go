package metrics

import (
	"errors"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"
)

var ErrStatistic = errors.New("invalid or exhausted statistic")

type RequestSnapshot struct {
	Count       uint64
	MeanSeconds float64
	MaxSeconds  float64
}

type Requests struct {
	mu    sync.Mutex
	value RequestSnapshot
}

// Record tracks a completed legacy RPC handler invocation; the transport
// adapter owns the timing boundary. Local HTTP health is not legacy traffic.
func (r *Requests) Record(duration time.Duration) error {
	if duration < 0 {
		return ErrStatistic
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.value.Count == math.MaxUint64 {
		return ErrStatistic
	}
	r.value.Count++
	v := duration.Seconds()
	r.value.MeanSeconds += (v - r.value.MeanSeconds) / float64(r.value.Count)
	r.value.MaxSeconds = max(r.value.MaxSeconds, v)
	return nil
}

func (r *Requests) Snapshot() RequestSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.value
}

type CacheSnapshot struct{ Hits, Misses uint64 }

type Cache struct {
	mu    sync.Mutex
	value CacheSnapshot
}

// Record counts one actual lookup, not a predicted or fabricated outcome.
func (c *Cache) Record(hit bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := &c.value.Misses
	if hit {
		n = &c.value.Hits
	}
	if *n == math.MaxUint64 {
		return ErrStatistic
	}
	*n++
	return nil
}

func (c *Cache) Snapshot() CacheSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// LegacyStatistic is the source-characterized name/value/type contract.
// Wire encoding, integer range, error semantics and ADMIN/GOD authorization
// belong to the legacy RPC adapter. Do not expose this on a public endpoint.
type LegacyStatistic struct {
	Name  string
	Value any
	Kind  string
}

// LegacyStatistics projects only supplied snapshots; absent services and
// unavailable OS measurements remain absent. No fabricated zero metrics.
func LegacyStatistics(radius *RadiusSnapshot, server *RequestSnapshot, cache *CacheSnapshot, process *ProcessSnapshot) []LegacyStatistic {
	rows := make([]LegacyStatistic, 0, 16)
	add := func(name, kind string, value any) { rows = append(rows, LegacyStatistic{name, value, kind}) }
	packet := func(prefix string, v PacketSnapshot) {
		add(prefix+"_packets", "int", v.Handled)
		add(prefix+"_duplicate_packets", "int", v.Duplicates)
		add(prefix+"_avg_response_time", "seconds", v.MeanSeconds)
		add(prefix+"_max_response_time", "seconds", v.MaxSeconds)
	}
	if radius != nil {
		packet("auth", radius.Authentication)
		packet("acct", radius.Accounting)
	}
	if server != nil {
		add("server_total_requests", "int", server.Count)
		add("server_avg_response_time", "seconds", server.MeanSeconds)
		add("server_max_response_time", "seconds", server.MaxSeconds)
	}
	if cache != nil {
		add("user_pool_hits", "int", cache.Hits)
		add("user_pool_misses", "int", cache.Misses)
	}
	if process != nil {
		add("uptime", "seconds", float64(max(process.UptimeMS, 0))/1000)
		if process.RSSBytes != nil {
			add("memory_usage", "bytes", *process.RSSBytes)
		}
		if process.Load1 != nil && *process.Load1 >= 0 && !math.IsNaN(*process.Load1) && !math.IsInf(*process.Load1, 0) {
			add("load_avg", "string", strconv.FormatFloat(*process.Load1, 'f', 2, 64))
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows
}

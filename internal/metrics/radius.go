// Package metrics defines protocol metric contracts, not fabricated traffic.
package metrics

import (
	"errors"
	"math"
	"sync"
	"time"
)

type Traffic uint8

const (
	Authentication Traffic = iota
	Accounting
)

var ErrMetric = errors.New("invalid or exhausted RADIUS metric")

type PacketSnapshot struct {
	Handled     uint64  `json:"handled"`
	Duplicates  uint64  `json:"duplicates"`
	MeanSeconds float64 `json:"mean_seconds"`
	MaxSeconds  float64 `json:"max_seconds"`
}

type RadiusSnapshot struct {
	Authentication PacketSnapshot `json:"authentication"`
	Accounting     PacketSnapshot `json:"accounting"`
}

type Radius struct {
	mu     sync.Mutex
	values [2]PacketSnapshot
}

// Handled counts completed handler invocations, including reject decisions,
// but never duplicate retransmits. Duration is handler-only, not wire latency.
func (r *Radius) Handled(kind Traffic, duration time.Duration) error {
	if kind > Accounting || duration < 0 {
		return ErrMetric
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	p := &r.values[kind]
	if p.Handled == math.MaxUint64 {
		return ErrMetric
	}
	p.Handled++
	sec := duration.Seconds()
	p.MeanSeconds += (sec - p.MeanSeconds) / float64(p.Handled)
	if sec > p.MaxSeconds {
		p.MaxSeconds = sec
	}
	return nil
}

func (r *Radius) Duplicate(kind Traffic) error {
	if kind > Accounting {
		return ErrMetric
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	p := &r.values[kind]
	if p.Duplicates == math.MaxUint64 {
		return ErrMetric
	}
	p.Duplicates++
	return nil
}

func (r *Radius) Snapshot() RadiusSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return RadiusSnapshot{Authentication: r.values[Authentication], Accounting: r.values[Accounting]}
}

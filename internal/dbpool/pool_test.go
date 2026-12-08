package dbpool

import (
	"context"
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

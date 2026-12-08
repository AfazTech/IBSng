package legacyutil

import (
	"math"
	"testing"
	"time"
)

func TestRelativeDate(t *testing.T) {
	for unit, scale := range map[string]int64{"Seconds": 1, "Minutes": 60, "Hours": 3600, "Days": 86400, "Months": 2592000, "Years": 31536000} {
		got, err := RelativeDateSeconds(2, unit)
		if got != 2*scale || err != nil {
			t.Errorf("%s: got %d, %v", unit, got, err)
		}
	}
	for _, tc := range []struct {
		value int64
		unit  string
	}{{21, "Years"}, {math.MinInt64, "Days"}, {math.MaxInt64, "Hours"}, {1, "hours"}} {
		if _, err := RelativeDateSeconds(tc.value, tc.unit); err != ErrTime {
			t.Errorf("%+v: got %v, want ErrTime", tc, err)
		}
	}
	for _, tc := range []struct {
		seconds, want int64
		unit          string
	}{
		{-1, -1, "Minutes"}, {59, 0, "Minutes"}, {5400, 90, "Minutes"},
		{7200, 2, "Hours"}, {2 * relativeDay, 2, "Days"},
		{60 * relativeDay, 2, "Months"}, {30 * 365 * relativeDay, 30, "Years"},
	} {
		if value, unit := FormatRelativeDate(tc.seconds); value != tc.want || unit != tc.unit {
			t.Errorf("%d: got %d %s, want %d %s", tc.seconds, value, unit, tc.want, tc.unit)
		}
	}
}

func TestRelativeAbsolutePresentation(t *testing.T) {
	local := time.Date(2024, 3, 10, 7, 3, 9, 0, time.UTC)
	for _, tc := range []struct {
		delta time.Duration
		want  string
	}{
		{0, "Today@7:3"},
		{24*time.Hour - time.Nanosecond, "Today@7:3"},
		{24 * time.Hour, "1 Days Ago@7:3"},
		{-24 * time.Hour, "1 Days Later@7:3"},
		{(365 + 60 + 3) * 24 * time.Hour, "3 Days Ago@7:3"},
		{365 * 24 * time.Hour, "1 Years Ago@7:3"},
	} {
		got, err := FormatRelativeAbsoluteDate(local.Add(tc.delta), local)
		if got != tc.want || err != nil {
			t.Errorf("%v: got %q, %v; want %q", tc.delta, got, err, tc.want)
		}
	}
	if _, err := FormatRelativeAbsoluteDate(time.Time{}, local); err != ErrTime {
		t.Fatalf("out-of-range clock: %v", err)
	}
}

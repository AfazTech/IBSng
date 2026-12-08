package legacyutil

import (
	"math"
	"testing"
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

package legacyutil

import (
	"math"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestNextJalaliMonth(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ from, want string }{
		{"2025-01-15", "2025-01-20"},
		{"2025-03-10", "2025-03-21"},
		{"2025-03-21", "2025-04-21"},
		{"2025-11-15", "2025-11-22"},
		{"1600-03-19", "1600-03-20"},
		{"1600-03-20", "1600-04-20"},
	} {
		from, err := time.ParseInLocation(time.DateOnly, tc.from, loc)
		if err != nil {
			t.Fatal(err)
		}
		at, err := NextJalaliMonth(from, loc)
		if err != nil || at.Format(time.DateTime) != tc.want+" 00:00:00" || at.Location() != loc {
			t.Errorf("%s: got %v, %v; want %s at local midnight", tc.from, at, err, tc.want)
		}
	}
	// The same instant is already New Year in Tehran but still Esfand in UTC.
	instant := time.Date(2025, time.March, 20, 21, 0, 0, 0, time.UTC)
	at, err := NextJalaliMonth(instant, loc)
	if err != nil || at.Format(time.DateOnly) != "2025-04-21" {
		t.Fatalf("local date boundary: %v, %v", at, err)
	}
	if _, err := NextJalaliMonth(instant, nil); err != ErrTime {
		t.Fatal("expected explicit timezone validation")
	}
	if _, err := NextJalaliMonth(time.Time{}, loc); err != ErrTime {
		t.Fatal("expected historical year bound")
	}
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	skipped := time.Date(2011, time.December, 30, 0, 0, 0, 0, time.UTC)
	if _, err := localMidnight(skipped, apia); err != ErrClockGap {
		t.Fatal("expected rejection for skipped civil date")
	}
}

func TestDurationSeconds(t *testing.T) {
	for _, tc := range []struct {
		value int64
		unit  string
		want  int64
	}{
		{math.MaxInt64, "seconds", math.MaxInt64},
		{math.MinInt64, "seconds", math.MinInt64},
		{2, "minutes", 120},
		{-1, "hours", -3600},
		{1, "days", 86400},
	} {
		got, err := DurationSeconds(tc.value, tc.unit)
		if err != nil || got != tc.want {
			t.Errorf("%d %s: got %d, %v; want %d", tc.value, tc.unit, got, err, tc.want)
		}
	}
	if _, err := DurationSeconds(2, "fortnights"); err != ErrTime {
		t.Fatal("accepted unknown unit")
	}
	for _, value := range []int64{math.MinInt64, math.MaxInt64} {
		if _, err := DurationSeconds(value, "minutes"); err != ErrTime {
			t.Fatal("accepted overflow")
		}
	}
}

func TestGregorianWallTime(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		month time.Month
		epoch int64
	}{
		{time.January, 1736960400},
		{time.July, 1752595200},
	} {
		got, err := GregorianWallTime(2025, tc.month, 15, 12, 0, 0, loc)
		if err != nil || got.Unix() != tc.epoch {
			t.Errorf("%s offset: %v, %v", tc.month, got, err)
		}
	}
	for _, tc := range []struct {
		month     time.Month
		day, hour int
		want      error
	}{
		{time.March, 9, 2, ErrClockGap},
		{time.November, 2, 1, ErrClockFold},
		{time.February, 30, 12, ErrTime},
	} {
		if _, err := GregorianWallTime(2025, tc.month, tc.day, tc.hour, 30, 0, loc); err != tc.want {
			t.Errorf("%s %d: %v, want %v", tc.month, tc.day, err, tc.want)
		}
	}
	if _, err := GregorianWallTime(2025, time.January, 1, 0, 0, 0, nil); err != ErrTime {
		t.Fatal("expected explicit timezone validation")
	}
}

func TestGregorianBoundaryAndFormattedDuration(t *testing.T) {
	loc := time.FixedZone("test", 3600)
	instant := time.Date(2025, time.December, 31, 22, 30, 0, 0, time.UTC)
	at, err := NextGregorianMonth(instant, loc)
	want := time.Date(2026, time.January, 1, 0, 0, 0, 0, loc)
	if err != nil || !at.Equal(want) || at.Location() != loc {
		t.Fatalf("Gregorian year rollover: %v, %v", at, err)
	}
	for _, tc := range []struct {
		now time.Time
		loc *time.Location
	}{{instant, nil}, {time.Time{}, loc}} {
		if _, err := NextGregorianMonth(tc.now, tc.loc); err != ErrTime {
			t.Fatalf("invalid calendar arguments: %v", err)
		}
	}
	for seconds, want := range map[int64]string{0: "00:00:00", 90061: "25:01:01", -1: "-1:59:59", -3600: "-1:00:00", -3601: "-2:59:59"} {
		if got := FormatDuration(seconds); got != want {
			t.Errorf("%d: got %q; want %q", seconds, got, want)
		}
	}
}

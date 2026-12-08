package legacyutil

import (
	"strings"
	"testing"
	"time"
)

func TestParseGregorianDate(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for input, want := range map[string]string{
		"2024/2-29":          "2024-02-29T00:00:00-05:00",
		" 2024-2-29  7 ":     "2024-02-29T07:00:00-05:00",
		"2024-2-29 7:3":      "2024-02-29T07:03:00-05:00",
		"2024-2-29 7:3:9.55": "2024-02-29T07:03:09-05:00",
	} {
		got, err := ParseGregorianDate(input, loc)
		if err != nil || got.Format(time.RFC3339) != want {
			t.Errorf("%q: got %v, %v; want %s", input, got, err, want)
		}
	}
	for _, input := range []string{"", "2024-1-1 0 extra", "2024-1", "2024-x-1", "2024-2-30", "2024-1-1 1:2:3:4", "2024-1-1 1:", "2501-1-1", strings.Repeat(" ", 257)} {
		if _, err := ParseGregorianDate(input, loc); err != ErrTime {
			t.Errorf("%q: got %v, want ErrTime", input, err)
		}
	}
	for input, want := range map[string]error{"2024-03-10 2:30": ErrClockGap, "2024-11-03 1:30": ErrClockFold} {
		if _, err := ParseGregorianDate(input, loc); err != want {
			t.Errorf("%q: got %v, want %v", input, err, want)
		}
	}
}

func TestParseJalaliDate(t *testing.T) {
	for input, want := range map[string]string{
		"1402/1/1":     "2023-03-21T00:00:00Z",
		"1403/12/30":   "2025-03-20T00:00:00Z",
		"1404/1/1 7:3": "2025-03-21T07:03:00Z",
		"2500/1/1":     "3121-03-21T00:00:00Z",
	} {
		got, err := ParseJalaliDate(input, time.UTC)
		if err != nil || got.Format(time.RFC3339) != want {
			t.Errorf("%q: got %v, %v; want %s", input, got, err, want)
		}
	}
	for _, input := range []string{"1402/12/30", "1403/7/31", "1403/6/32", "1403/13/1", "1403/0/1", "1403/1/0"} {
		if _, err := ParseJalaliDate(input, time.UTC); err != ErrTime {
			t.Errorf("%q: got %v, want ErrTime", input, err)
		}
	}
}

func TestJalaliPresentationRoundTrip(t *testing.T) {
	for gregorian, expected := range map[string]string{
		"2025-03-20": "1403-12-30 00:00",
		"2025-03-21": "1404-01-01 00:00",
		"2023-03-20": "1401-12-29 00:00",
		"2024-09-22": "1403-07-01 00:00",
	} {
		civil, err := time.Parse(time.DateOnly, gregorian)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := FormatJalaliDate(civil); err != nil || got != expected {
			t.Errorf("%s: got %q, %v; want %q", gregorian, got, err, expected)
		}
	}
	// Exercise every civil day in the supported year range, including
	// each leap-cycle boundary and all short months.
	for civil, end := jalaliYearStart(1200), jalaliYearStart(2501); civil.Before(end); civil = civil.AddDate(0, 0, 1) {
		input := civil.Add(7*time.Hour + 9*time.Minute)
		formatted, err := FormatJalaliDate(input)
		if err != nil {
			t.Fatal(input, err)
		}
		actual, err := ParseJalaliDate(formatted, time.UTC)
		if err != nil || !actual.Equal(input) {
			t.Fatalf("%v -> %q -> %v, %v", input, formatted, actual, err)
		}
	}
	for _, outside := range []time.Time{jalaliYearStart(1200).AddDate(0, 0, -1), jalaliYearStart(2501)} {
		if _, err := FormatJalaliDate(outside); err != ErrTime {
			t.Fatalf("out-of-range date %v: got %v", outside, err)
		}
	}
	loc := time.FixedZone("test", 3*3600+30*60)
	instant := time.Date(2025, 3, 20, 21, 0, 59, 0, time.UTC)
	if got, err := FormatJalaliDate(instant.In(loc)); err != nil || got != "1404-01-01 00:30" {
		t.Fatalf("local date presentation: %q, %v", got, err)
	}
}

func TestAbsoluteDateWithUnit(t *testing.T) {
	now := time.Date(2024, 3, 10, 7, 0, 0, 500_000_000, time.UTC)
	for _, tc := range []struct {
		value, unit string
		past        bool
		want        string
	}{
		{"2024-3-10 7:3", "Gregorian", true, "2024-03-10T07:03:00Z"},
		{"1402-1-1", "jalali", false, "2023-03-21T00:00:00Z"},
		{"1.5", "Hours", true, "2024-03-10T05:30:00Z"},
		{"0.025", "minutes", false, "2024-03-10T07:00:02Z"},
		{"-1", "days", true, "2024-03-11T07:00:00Z"},
		{"1", "months", false, "2024-04-09T07:00:00Z"},
		{"1", "years", true, "2023-03-11T07:00:00Z"},
	} {
		got, err := ParseAbsoluteDateWithUnit(tc.value, tc.unit, now, time.UTC, tc.past)
		if err != nil || got.Format(time.RFC3339) != tc.want {
			t.Errorf("%+v: got %v, %v", tc, got, err)
		}
	}
	for _, tc := range []struct{ value, unit string }{{"1", "seconds"}, {"bad", "days"}, {"NaN", "hours"}, {"Inf", "years"}, {"1e200", "years"}, {"0x1p0", "days"}, {"1_0", "days"}} {
		if _, err := ParseAbsoluteDateWithUnit(tc.value, tc.unit, now, time.UTC, false); err != ErrTime {
			t.Errorf("%+v: got %v, want ErrTime", tc, err)
		}
	}
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	fold := time.Date(2024, 11, 3, 4, 30, 0, 0, time.UTC)
	if _, err := ParseAbsoluteDateWithUnit("1", "hours", fold, loc, false); err != ErrClockFold {
		t.Fatalf("ambiguous legacy wall time: %v", err)
	}
}

func TestGregorianDateFromEpochAndPresentation(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		stamp time.Time
		want  string
	}{
		{time.Date(2024, 3, 10, 7, 3, 9, 0, time.UTC), "2024-03-10 03:03"},
		{time.Date(2024, 11, 3, 5, 30, 0, 0, time.UTC), "2024-11-03 01:30"},
		{time.Date(2024, 11, 3, 6, 30, 0, 0, time.UTC), "2024-11-03 01:30"},
	} {
		got, err := GregorianDateFromEpoch(tc.stamp.Unix(), loc)
		if err != nil || got.Unix() != tc.stamp.Unix() || got.Location() != loc {
			t.Fatalf("epoch conversion returned %v, %v", got, err)
		}
		if display, err := FormatGregorianDate(got); err != nil || display != tc.want {
			t.Errorf("%s: got %q, %v; want %q", got, display, err, tc.want)
		}
	}
	if _, err := GregorianDateFromEpoch(0, nil); err != ErrTime {
		t.Fatalf("missing location: %v", err)
	}
	if _, err := GregorianDateFromEpoch(time.Date(1199, 12, 31, 0, 0, 0, 0, time.UTC).Unix(), loc); err != ErrTime {
		t.Fatalf("out-of-range epoch: %v", err)
	}
	if _, err := FormatGregorianDate(time.Time{}); err != ErrTime {
		t.Fatalf("out-of-range display: %v", err)
	}
}

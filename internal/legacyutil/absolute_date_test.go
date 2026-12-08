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

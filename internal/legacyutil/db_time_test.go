package legacyutil

import (
	"strings"
	"testing"
	"time"
)

func TestParseLegacyDBTime(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{
		"2025-01-02 03:04:05",
		"2025-01-02 03:04:05.001-0500",
		"2025-01-02 03:04:05+03:30",
		"2025-01-02 03:04:05.",
		"2025-1- 2\t3:4:5",
	} {
		got, err := ParseLegacyDBTime(input, loc)
		if err != nil || got.Format(time.DateTime) != "2025-01-02 03:04:05" || got.Unix() != 1735805045 || got.Location() != loc {
			t.Errorf("%q: got %v, %v", input, got, err)
		}
	}
	for _, tc := range []struct {
		input string
		want  error
	}{
		{"2025-01-02 03:04:05+03:30.001", ErrTime},
		{"2025-01-02 03:04:05-0500", ErrTime},
		{"2025-01-02 03:04:05Z", ErrTime},
		{"2025-01-02 03:04:05 ", ErrTime},
		{"2025-02-29 03:04:05", ErrTime},
		{"2025-01-02 03:04:60", ErrTime},
		{"0000-01-01 00:00:00", ErrTime},
		{"0001-01-01 00:00:00", ErrTime},
		{"1899-12-31 23:59:59", ErrTime},
		{"2025-03-09 02:30:00", ErrClockGap},
		{"2025-11-02 01:30:00", ErrClockFold},
		{"2025-01-02 03:04:05." + strings.Repeat("0", 256), ErrTime},
	} {
		if _, err := ParseLegacyDBTime(tc.input, loc); err != tc.want {
			t.Errorf("%q: got %v, want %v", tc.input, err, tc.want)
		}
	}
	if _, err := ParseLegacyDBTime("2025-01-02 03:04:05", nil); err != ErrTime {
		t.Errorf("nil location: got %v, want %v", err, ErrTime)
	}
	if got, err := ParseLegacyDBTime("1969-12-31 23:59:59", time.UTC); err != nil || got.Unix() != -1 {
		t.Errorf("negative epoch: got %v, %v", got, err)
	}
}

package legacyutil

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestRangeString(t *testing.T) {
	for _, c := range []struct {
		pattern string
		pad     bool
		want    []string
	}{
		{"x{1-3}", true, []string{"x1", "x2", "x3"}},
		{"{8-10}-{n9-10}", true, []string{"08-9", "08-10", "09-9", "09-10", "10-9", "10-10"}},
		{"{l8-10}", false, []string{"08", "09", "10"}},
		{"{001-003}", true, []string{"1", "2", "3"}},
		{"bad{a-b}", true, []string{"bad{a-b}"}},
		{"", true, []string{""}},
	} {
		r, err := ParseRangeString(c.pattern, c.pad)
		if err != nil || r.Len() != len(c.want) {
			t.Fatal(c, err, r.Len())
		}
		var got []string
		for i := 0; i < r.Len(); i++ {
			v, err := r.At(i)
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, v)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Fatal(got, c.want)
		}
		v, err := r.At(-1)
		if err != nil || v != c.want[len(c.want)-1] {
			t.Fatal(v, err)
		}
		if _, err := r.At(r.Len()); !errors.Is(err, ErrIndex) {
			t.Fatal(err)
		}
	}
	for _, s := range []string{"{1-1}", "{3-1}", "{0-1048576}", "{1-2000}{1-2000}", "{999999999999999999999-9999999999999999999999}"} {
		if _, err := ParseRangeString(s, true); !errors.Is(err, ErrRange) {
			t.Fatal(s, err)
		}
	}
	m, err := ParseMultiString("a,{n8-10},z", true)
	if err != nil || m.Len() != 5 {
		t.Fatal(m, err)
	}
	for i, want := range []string{"a", "8", "9", "10", "z", "z"} {
		got, err := m.At(i)
		if err != nil || got != want {
			t.Fatal(i, got, err)
		}
	}
	if _, err := m.At(-1); !errors.Is(err, ErrIndex) {
		t.Fatal(err)
	}
	if _, err := ParseMultiString("{0-1048575},x", true); !errors.Is(err, ErrRange) {
		t.Fatal(err)
	}
}

func TestLegacyTimeAndIntervals(t *testing.T) {
	for _, c := range []struct {
		in, out   string
		seconds   int
		canonical bool
	}{
		{"12", "12:00:00", 43200, true}, {"12:3", "12:3:00", 43380, true}, {"24bad", "23:59:59", 86399, false}, {"24", "23:59:59", 86399, true}, {"12:60:60", "12:60:60", 46860, false}, {"0", "0:00:00", 0, true},
	} {
		v, err := ParseLegacyTime(c.in)
		if err != nil || v.Formatted != c.out || v.Seconds != c.seconds || (v.ValidateCanonical() == nil) != c.canonical {
			t.Fatal(c, v, err)
		}
	}
	for _, v := range []string{"", "25", "12:61", "abc", "12:1:2:3"} {
		if _, err := ParseLegacyTime(v); !errors.Is(err, ErrTime) {
			t.Fatal(v, err)
		}
	}
	for i, name := range weekdays {
		n, err := WeekdayName(i)
		j, err2 := WeekdayIndex(name)
		if err != nil || err2 != nil || n != name || j != i {
			t.Fatal(i, name)
		}
	}
	if _, err := WeekdayName(7); err == nil {
		t.Fatal("invalid weekday")
	}
	if _, err := NewDays("monday"); err == nil {
		t.Fatal("legacy case mismatch")
	}
	days, _ := NewDays("Monday", "Tuesday")
	start, _ := ParseLegacyTime("12")
	end, _ := ParseLegacyTime("13")
	loc := time.UTC
	a, err := NewInterval(days, start, end, loc)
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 1, 5, 12, 0, 0, 0, loc)
	if !a.Contains(monday) || a.Contains(monday.Add(time.Hour)) || a.Contains(monday.Add(-time.Second)) || a.Contains(monday.Add(48*time.Hour)) {
		t.Fatal("interval boundary")
	}
	later, _ := ParseLegacyTime("14")
	b, _ := NewInterval(days, end, later, loc)
	if a.Overlaps(b) || !a.Overlaps(a) {
		t.Fatal("interval overlap")
	}
	if _, err := NewInterval(days, end, start, loc); err == nil {
		t.Fatal("reversed interval")
	}
}

func TestMultiStringSlice(t *testing.T) {
	m, err := ParseMultiString("a,{n8-10},z", true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		start, end int
		want       []string
	}{
		{2, 20, []string{"9", "10", "z"}},
		{0, 3, []string{"a", "8", "9"}},
		{1, 2, []string{"8"}},
		{3, 2, nil},
		{6, 20, nil},
	} {
		seq, err := m.Slice(tc.start, tc.end)
		if err != nil || !slices.Equal(slices.Collect(seq), tc.want) {
			t.Fatalf("%+v: %v", tc, err)
		}
	}
	seq, err := m.Slice(0, m.Len())
	if err != nil {
		t.Fatal(err)
	}
	var first string
	for value := range seq {
		first = value
		break
	}
	if first != "a" {
		t.Fatal(first)
	}
	for _, tc := range [][2]int{{-1, 3}, {0, -1}} {
		if _, err := m.Slice(tc[0], tc[1]); !errors.Is(err, ErrIndex) {
			t.Fatalf("negative bound %v accepted", tc)
		}
	}
}

func TestOrderedDays(t *testing.T) {
	input := []string{"Sunday", "Monday", "Sunday"}
	days, err := NewOrderedDays(input...)
	if err != nil {
		t.Fatal(err)
	}
	input[0] = "Friday"
	list := days.Names()
	list[1] = "Tuesday"
	if got := days.Names(); !slices.Equal(got, []string{"Sunday", "Monday", "Sunday"}) {
		t.Fatal(got)
	}
	if got := days.Mask(); got != Days(1|1<<6) {
		t.Fatal(got)
	}
	if _, err := NewOrderedDays("monday"); err != ErrTime {
		t.Fatal("invalid weekday accepted", err)
	}
	if names := (OrderedDays{}).Names(); names == nil || len(names) != 0 {
		t.Fatal("empty list should serialize as an array")
	}
}

func TestLegacySecondsFromMorning(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2024, 3, 10, 7, 3, 9, 0, time.UTC)
	for epoch, want := range map[int64]int{
		0:                  3*3600 + 3*60 + 9,
		now.Unix():         3*3600 + 3*60 + 9,
		now.Unix() - 15*60: 1*3600 + 48*60 + 9,
		-1:                 18*3600 + 59*60 + 59,
	} {
		got, err := LegacySecondsFromMorning(epoch, now, loc)
		if got != want || err != nil {
			t.Errorf("%d: got %d, %v; want %d", epoch, got, err, want)
		}
	}
	if _, err := LegacySecondsFromMorning(0, now, nil); err != ErrTime {
		t.Fatalf("missing timezone: %v", err)
	}
}

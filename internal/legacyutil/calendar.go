package legacyutil

import (
	"math"
	"time"
)

// DurationSeconds applies the case-sensitive units used by legacy time_lib.
// Values outside the signed 64-bit seconds contract need import review.
func DurationSeconds(value int64, unit string) (int64, error) {
	var scale int64
	switch unit {
	case "seconds":
		scale = 1
	case "minutes":
		scale = 60
	case "hours":
		scale = 3600
	case "days":
		scale = 86400
	default:
		return 0, ErrTime
	}
	if value > math.MaxInt64/scale || value < math.MinInt64/scale {
		return 0, ErrTime
	}
	return value * scale, nil
}

// NextJalaliMonth returns the local midnight at the first day of the next
// month under the legacy 33-year calendar. A nonexistent local midnight
// requires caller review instead of silently shifting a billing boundary.
func NextJalaliMonth(now time.Time, loc *time.Location) (time.Time, error) {
	if loc == nil {
		return time.Time{}, ErrTime
	}
	year, month, day := now.In(loc).Date()
	if year < 1200 || year > 2500 {
		return time.Time{}, ErrTime
	}
	civil := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	jalaliYear := year - 621
	start := jalaliYearStart(jalaliYear)
	if start.After(civil) {
		jalaliYear--
		start = jalaliYearStart(jalaliYear)
	}
	for month := 1; month <= 11; month++ {
		length := 30
		if month <= 6 {
			length = 31
		}
		start = start.AddDate(0, 0, length)
		if start.After(civil) {
			return localMidnight(start, loc)
		}
	}
	return localMidnight(jalaliYearStart(jalaliYear+1), loc)
}

func jalaliYearStart(year int) time.Time {
	// Year 979 starts on 1600-03-20. Each 33-year cycle has eight leap days.
	offset := year - 979
	cycles, remaining := offset/33, offset%33
	if remaining < 0 {
		cycles--
		remaining += 33
	}
	days := 365*offset + cycles*8 + (remaining+3)/4
	return time.Date(1600, time.March, 20+days, 0, 0, 0, 0, time.UTC)
}

func localMidnight(civil time.Time, loc *time.Location) (time.Time, error) {
	y, m, d := civil.Date()
	at := time.Date(y, m, d, 0, 0, 0, 0, loc)
	ay, am, ad := at.Date()
	if ay != y || am != m || ad != d || at.Hour() != 0 || at.Minute() != 0 || at.Second() != 0 {
		return time.Time{}, ErrTime
	}
	return at, nil
}

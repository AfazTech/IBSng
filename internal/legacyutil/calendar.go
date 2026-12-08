package legacyutil

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var (
	ErrClockGap  = errors.New("nonexistent local civil time")
	ErrClockFold = errors.New("ambiguous local civil time")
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

// FormatDuration preserves elapsed hours beyond 24 and Python 2 floor
// division for negative durations.
func FormatDuration(seconds int64) string {
	hours, remainder := seconds/3600, seconds%3600
	if remainder < 0 {
		hours--
		remainder += 3600
	}
	return fmt.Sprintf("%02d:%02d:%02d", hours, remainder/60, remainder%60)
}

// NextGregorianMonth returns the local midnight at the start of the next
// month, with the same explicit clock gap and fold handling as NextJalaliMonth.
func NextGregorianMonth(now time.Time, loc *time.Location) (time.Time, error) {
	if loc == nil {
		return time.Time{}, ErrTime
	}
	year, month, _ := now.In(loc).Date()
	if year < 1200 || year > 2500 {
		return time.Time{}, ErrTime
	}
	return localMidnight(time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC), loc)
}

// NextJalaliMonth returns the local midnight at the first day of the next
// month under the legacy 33-year calendar. A nonexistent or repeated local
// midnight requires caller review before use as a billing boundary.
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
	return GregorianWallTime(y, m, d, 0, 0, 0, loc)
}

// GregorianWallTime converts an unambiguous civil timestamp in an explicit
// location. For a clock gap or fold, the owner of the persisted value must
// reconcile the timestamp against its original offset or epoch before use.
func GregorianWallTime(year int, month time.Month, day, hour, minute, second int, loc *time.Location) (time.Time, error) {
	if year < 1200 || year > 2501 {
		return time.Time{}, ErrTime
	}
	return resolveGregorianWallTime(year, month, day, hour, minute, second, loc)
}

func resolveGregorianWallTime(year int, month time.Month, day, hour, minute, second int, loc *time.Location) (time.Time, error) {
	if loc == nil {
		return time.Time{}, ErrTime
	}
	wall := time.Date(year, month, day, hour, minute, second, 0, time.UTC)
	y, m, d := wall.Date()
	if y != year || m != month || d != day || wall.Hour() != hour || wall.Minute() != minute || wall.Second() != second {
		return time.Time{}, ErrTime
	}

	// Any IANA offset places the actual instant within 24 hours of wall.
	// Walk zone intervals across that window to handle non-hour transitions
	// and date-line changes as well as ordinary DST.
	end := wall.Add(24 * time.Hour)
	var resolved time.Time
	for probe := wall.Add(-24 * time.Hour); !probe.After(end); {
		local := probe.In(loc)
		_, offset := local.Zone()
		at := wall.Add(-time.Duration(offset) * time.Second).In(loc)
		ay, am, ad := at.Date()
		if ay == year && am == month && ad == day && at.Hour() == hour && at.Minute() == minute && at.Second() == second {
			if !resolved.IsZero() && !resolved.Equal(at) {
				return time.Time{}, ErrClockFold
			}
			resolved = at
		}
		_, next := local.ZoneBounds()
		if !next.After(probe) {
			break
		}
		probe = next
	}
	if resolved.IsZero() {
		return time.Time{}, ErrClockGap
	}
	return resolved, nil
}

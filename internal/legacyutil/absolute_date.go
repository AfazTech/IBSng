package legacyutil

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ParseGregorianDate parses the Gregorian spelling accepted by legacy AbsDate.
// Missing time fields default to zero and fractional seconds are discarded.
// Invalid calendar dates and ambiguous or missing local instants require review.
func ParseGregorianDate(input string, loc *time.Location) (time.Time, error) {
	parts, err := splitAbsoluteDate(input)
	if err != nil {
		return time.Time{}, err
	}
	return GregorianWallTime(parts[0], time.Month(parts[1]), parts[2], parts[3], parts[4], parts[5], loc)
}

// ParseJalaliDate applies the legacy 33-year calendar to the civil date
// components and resolves the resulting Gregorian wall time in loc.
func ParseJalaliDate(input string, loc *time.Location) (time.Time, error) {
	parts, err := splitAbsoluteDate(input)
	if err != nil {
		return time.Time{}, err
	}
	year, month, day := parts[0], parts[1], parts[2]
	start := jalaliYearStart(year)
	if month < 1 || month > 12 || day < 1 {
		return time.Time{}, ErrTime
	}
	offset := min(month-1, 6)*31 + max(month-7, 0)*30
	length := 31
	if month > 6 {
		length = 30
	}
	if month == 12 {
		length = int(jalaliYearStart(year+1).Sub(start)/(24*time.Hour)) - offset
	}
	if day > length {
		return time.Time{}, ErrTime
	}
	y, m, d := start.AddDate(0, 0, offset+day-1).Date()
	return resolveGregorianWallTime(y, m, d, parts[3], parts[4], parts[5], loc)
}

// FormatJalaliDate presents a local Gregorian instant in the legacy Jalali
// calendar. Legacy AbsDate displays minutes and omits seconds.
func FormatJalaliDate(local time.Time) (string, error) {
	y, m, d := local.Date()
	civil := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	if civil.Before(jalaliYearStart(1200)) || !civil.Before(jalaliYearStart(2501)) {
		return "", ErrTime
	}

	year := y - 621
	start := jalaliYearStart(year)
	if civil.Before(start) {
		year--
		start = jalaliYearStart(year)
	}
	days := int(civil.Sub(start) / (24 * time.Hour))
	month, day := days/31+1, days%31+1
	if days >= 6*31 {
		days -= 6 * 31
		month, day = days/30+7, days%30+1
	}
	return fmt.Sprintf("%d-%02d-%02d %02d:%02d", year, month, day, local.Hour(), local.Minute()), nil
}

// ParseAbsoluteDateWithUnit interprets an explicit absolute calendar or an
// elapsed relative offset. Legacy offsets use fixed day counts, not civil
// month/year arithmetic. The clock and location are supplied by the caller.
func ParseAbsoluteDateWithUnit(value, unit string, now time.Time, loc *time.Location, goPast bool) (time.Time, error) {
	if len(value) > 256 || len(unit) > 16 || loc == nil {
		return time.Time{}, ErrTime
	}
	var scale float64
	switch strings.ToLower(unit) {
	case "gregorian":
		return ParseGregorianDate(value, loc)
	case "jalali":
		return ParseJalaliDate(value, loc)
	case "minutes":
		scale = 60
	case "hours":
		scale = 3600
	case "days":
		scale = relativeDay
	case "months":
		scale = 30 * relativeDay
	case "years":
		scale = 365 * relativeDay
	default:
		return time.Time{}, ErrTime
	}
	if strings.ContainsAny(value, "xXpP_") {
		return time.Time{}, ErrTime
	}
	offset, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return time.Time{}, ErrTime
	}
	if goPast {
		scale = -scale
	}
	seconds := math.Floor(float64(now.Unix()) + float64(now.Nanosecond())/1e9 + offset*scale)
	// Test the epoch before narrowing it to int64. Allow one extra civil
	// day at either end for timezone offsets.
	first := float64(time.Date(1199, 12, 31, 0, 0, 0, 0, time.UTC).Unix())
	end := float64(time.Date(2501, 1, 2, 0, 0, 0, 0, time.UTC).Unix())
	if math.IsNaN(seconds) || seconds < first || seconds >= end {
		return time.Time{}, ErrTime
	}
	wall := time.Unix(int64(seconds), 0).In(loc)
	y, m, d := wall.Date()
	if y < 1200 || y > 2500 {
		return time.Time{}, ErrTime
	}
	return GregorianWallTime(y, m, d, wall.Hour(), wall.Minute(), wall.Second(), loc)
}

func splitAbsoluteDate(input string) ([6]int, error) {
	var parts [6]int
	if len(input) > 256 {
		return parts, ErrTime
	}
	fields := strings.Fields(input)
	if len(fields) == 0 || len(fields) > 2 {
		return parts, ErrTime
	}
	date := strings.Split(strings.ReplaceAll(fields[0], "/", "-"), "-")
	if len(date) != 3 {
		return parts, ErrTime
	}
	for i, value := range date {
		n, err := strconv.Atoi(value)
		if err != nil {
			return parts, ErrTime
		}
		parts[i] = n
	}
	if len(fields) == 2 {
		clock := strings.Split(fields[1], ":")
		if len(clock) > 3 {
			return parts, ErrTime
		}
		for i, value := range clock {
			if i == 2 {
				value, _, _ = strings.Cut(value, ".")
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				return parts, ErrTime
			}
			parts[i+3] = n
		}
	}
	if parts[0] < 1200 || parts[0] > 2500 {
		return parts, ErrTime
	}
	return parts, nil
}

// GregorianDateFromEpoch interprets a stored epoch in the caller's explicit
// timezone. The input instant remains authoritative across repeated hours.
func GregorianDateFromEpoch(seconds int64, loc *time.Location) (time.Time, error) {
	if loc == nil {
		return time.Time{}, ErrTime
	}
	local := time.Unix(seconds, 0).In(loc)
	if local.Year() < 1200 || local.Year() > 2500 {
		return time.Time{}, ErrTime
	}
	return local, nil
}

// FormatGregorianDate uses the minute-resolution Gregorian display of AbsDate.
// Callers choose a location by supplying an instant in that location.
func FormatGregorianDate(local time.Time) (string, error) {
	if local.Year() < 1200 || local.Year() > 3122 {
		return "", ErrTime
	}
	return local.Format("2006-01-02 15:04"), nil
}

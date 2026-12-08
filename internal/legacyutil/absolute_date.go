package legacyutil

import (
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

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
	if len(input) > 256 {
		return time.Time{}, ErrTime
	}
	fields := strings.Fields(input)
	if len(fields) == 0 || len(fields) > 2 {
		return time.Time{}, ErrTime
	}
	date := strings.Split(strings.ReplaceAll(fields[0], "/", "-"), "-")
	if len(date) != 3 {
		return time.Time{}, ErrTime
	}
	var parts [6]int
	for i, value := range date {
		n, err := strconv.Atoi(value)
		if err != nil {
			return time.Time{}, ErrTime
		}
		parts[i] = n
	}
	if len(fields) == 2 {
		clock := strings.Split(fields[1], ":")
		if len(clock) > 3 {
			return time.Time{}, ErrTime
		}
		for i, value := range clock {
			if i == 2 {
				value, _, _ = strings.Cut(value, ".")
			}
			n, err := strconv.Atoi(value)
			if err != nil {
				return time.Time{}, ErrTime
			}
			parts[i+3] = n
		}
	}
	if parts[0] > 2500 {
		return time.Time{}, ErrTime
	}
	return GregorianWallTime(parts[0], time.Month(parts[1]), parts[2], parts[3], parts[4], parts[5], loc)
}

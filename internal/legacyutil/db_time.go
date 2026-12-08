package legacyutil

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var legacyDBTimePattern = regexp.MustCompile(`^([0-9]{4})-([0-9]{1,2})-([0-9]{1,2}| [0-9])[ \t\r\n\v\f]+([0-9]{1,2}):([0-9]{1,2}):([0-9]{1,2})$`)

// ParseLegacyDBTime returns the civil components in loc and their resolved
// instant. Legacy timestamps are local wall time. The old parser discards
// everything after the first decimal point, or after the first plus sign
// when there is no decimal point. It does not interpret a timezone suffix.
// Years before 1900, leap seconds, folds and gaps require reconciliation.
func ParseLegacyDBTime(input string, loc *time.Location) (time.Time, error) {
	if len(input) > 256 || loc == nil {
		return time.Time{}, ErrTime
	}
	base, _, hasFraction := strings.Cut(input, ".")
	if !hasFraction {
		base, _, _ = strings.Cut(input, "+")
	}
	match := legacyDBTimePattern.FindStringSubmatch(base)
	if match == nil {
		return time.Time{}, ErrTime
	}
	var parts [6]int
	for i, value := range match[1:] {
		// The expression guarantees at most four ASCII digits.
		parts[i], _ = strconv.Atoi(strings.TrimPrefix(value, " "))
	}
	if parts[0] < 1900 {
		return time.Time{}, ErrTime
	}
	return resolveGregorianWallTime(parts[0], time.Month(parts[1]), parts[2], parts[3], parts[4], parts[5], loc)
}

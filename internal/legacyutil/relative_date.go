package legacyutil

import (
	"fmt"
	"math"
	"time"
)

const relativeDay = 86400

// RelativeDateSeconds applies the case-sensitive legacy RelativeDate units
// and its separate upper-bound check before a value can be stored.
func RelativeDateSeconds(value int64, unit string) (int64, error) {
	var scale int64
	switch unit {
	case "Seconds":
		scale = 1
	case "Minutes":
		scale = 60
	case "Hours":
		scale = 3600
	case "Days":
		scale = relativeDay
	case "Months":
		scale = 30 * relativeDay
	case "Years":
		scale = 365 * relativeDay
	default:
		return 0, ErrTime
	}
	if value < math.MinInt64/scale || value > 20*365*relativeDay/scale {
		return 0, ErrTime
	}
	return value * scale, nil
}

// FormatRelativeDate reproduces the legacy automatic unit choice, including
// the historical 30*365-day cutoff for displaying years.
func FormatRelativeDate(seconds int64) (int64, string) {
	switch {
	case seconds < 3600 || seconds%3600 != 0:
		minutes := seconds / 60
		if seconds%60 < 0 {
			minutes--
		}
		return minutes, "Minutes"
	case seconds < relativeDay || seconds%relativeDay != 0:
		return seconds / 3600, "Hours"
	case seconds < 30*relativeDay || seconds%(30*relativeDay) != 0:
		return seconds / relativeDay, "Days"
	case seconds < 30*365*relativeDay || seconds%(365*relativeDay) != 0:
		return seconds / (30 * relativeDay), "Months"
	default:
		return seconds / (365 * relativeDay), "Years"
	}
}

// FormatRelativeAbsoluteDate reproduces the legacy absolute-date display
// relative to an explicit clock, preserving its last-unit-only result.
// The civil hour and minute come from the supplied local instant.
func FormatRelativeAbsoluteDate(now, local time.Time) (string, error) {
	if now.Year() < 1200 || now.Year() > 3122 || local.Year() < 1200 || local.Year() > 3122 {
		return "", ErrTime
	}
	later, earlier := now, local
	direction := "Ago"
	if local.After(now) {
		later, earlier = local, now
		direction = "Later"
	}
	seconds := later.Unix() - earlier.Unix()
	if later.Nanosecond() < earlier.Nanosecond() {
		seconds--
	}
	days := seconds / relativeDay
	label := "Today"
	if days > 0 {
		// The legacy loop replaces the display when a smaller remainder exists.
		units := [...]struct {
			size int64
			name string
		}{{365, "Years"}, {30, "Months"}, {1, "Days"}}
		for _, unit := range units {
			if days >= unit.size {
				label = fmt.Sprintf("%d %s %s", days/unit.size, unit.name, direction)
				days %= unit.size
			}
		}
	}
	return fmt.Sprintf("%s@%d:%d", label, local.Hour(), local.Minute()), nil
}

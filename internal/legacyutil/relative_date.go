package legacyutil

import "math"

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

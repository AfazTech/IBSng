package legacyutil

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var ErrTime = errors.New("invalid legacy time or weekday")
var timePattern = regexp.MustCompile(`^[0-9]{1,2}(:[0-9]{1,2}){0,2}$`)

// LegacyTime preserves the old parser's normalization and its unusual
// acceptance of minute/second 60 and any prefix starting with "24".
// These values are for migration/compatibility inspection, not authorization
// to activate a malformed tariff. ValidateCanonical is an explicit gate.
type LegacyTime struct {
	Formatted      string
	Seconds        int
	requiresReview bool
}

func ParseLegacyTime(s string) (LegacyTime, error) {
	if strings.HasPrefix(s, "24") {
		return LegacyTime{Formatted: "23:59:59", Seconds: 86399, requiresReview: s != "24" && s != "24:00" && s != "24:00:00"}, nil
	}
	if !timePattern.MatchString(s) {
		return LegacyTime{}, ErrTime
	}
	parts := strings.Split(s, ":")
	for len(parts) < 3 {
		parts = append(parts, "00")
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	sec, _ := strconv.Atoi(parts[2])
	if h > 24 || m > 60 || sec > 60 {
		return LegacyTime{}, ErrTime
	}
	return LegacyTime{Formatted: strings.Join(parts, ":"), Seconds: h*3600 + m*60 + sec}, nil
}

func (t LegacyTime) ValidateCanonical() error {
	if t.requiresReview {
		return ErrTime
	}
	p := strings.Split(t.Formatted, ":")
	if len(p) != 3 {
		return ErrTime
	}
	h, e1 := strconv.Atoi(p[0])
	m, e2 := strconv.Atoi(p[1])
	s, e3 := strconv.Atoi(p[2])
	if e1 != nil || e2 != nil || e3 != nil || h < 0 || h >= 24 || m < 0 || m >= 60 || s < 0 || s >= 60 || t.Seconds != h*3600+m*60+s {
		return ErrTime
	}
	return nil
}

var weekdays = [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

func WeekdayIndex(name string) (int, error) {
	for i, v := range weekdays {
		if v == name {
			return i, nil
		}
	}
	return 0, ErrTime
}
func WeekdayName(index int) (string, error) {
	if index < 0 || index >= len(weekdays) {
		return "", ErrTime
	}
	return weekdays[index], nil
}

type Days uint8

func NewDays(names ...string) (Days, error) {
	var d Days
	for _, name := range names {
		i, err := WeekdayIndex(name)
		if err != nil {
			return 0, err
		}
		d |= 1 << i
	}
	return d, nil
}

// OrderedDays keeps the legacy presentation order and duplicates while
// supplying the existing membership mask for schedule evaluation.
type OrderedDays struct {
	names []string
	mask  Days
}

func NewOrderedDays(names ...string) (OrderedDays, error) {
	mask, err := NewDays(names...)
	if err != nil {
		return OrderedDays{}, err
	}
	return OrderedDays{names: append([]string(nil), names...), mask: mask}, nil
}

func (d OrderedDays) Names() []string { return append([]string{}, d.names...) }
func (d OrderedDays) Mask() Days      { return d.mask }

// LegacySecondsFromMorning returns clock-face seconds. The source treats
// epoch zero as a request to use the current time, supplied explicitly here.
func LegacySecondsFromMorning(epoch int64, now time.Time, loc *time.Location) (int, error) {
	if loc == nil {
		return 0, ErrTime
	}
	at := now
	if epoch != 0 {
		at = time.Unix(epoch, 0)
	}
	return wallSeconds(at.In(loc)), nil
}

func wallSeconds(local time.Time) int {
	return local.Hour()*3600 + local.Minute()*60 + local.Second()
}

type Interval struct {
	Days       Days
	Start, End LegacyTime
	Location   *time.Location
}

// NewInterval accepts canonical same-day half-open intervals only.
// Reversed/zero-length and malformed legacy intervals require import review.
func NewInterval(days Days, start, end LegacyTime, loc *time.Location) (Interval, error) {
	if days == 0 || days > 127 || loc == nil || start.ValidateCanonical() != nil || end.ValidateCanonical() != nil || start.Seconds >= end.Seconds {
		return Interval{}, ErrTime
	}
	return Interval{days, start, end, loc}, nil
}
func (i Interval) Contains(t time.Time) bool {
	local := t.In(i.Location)
	d := (int(local.Weekday()) + 6) % 7
	secs := wallSeconds(local)
	return i.Days&(1<<d) != 0 && secs >= i.Start.Seconds && secs < i.End.Seconds
}
func (i Interval) Overlaps(other Interval) bool {
	return i.Days&other.Days != 0 && i.Start.Seconds < other.End.Seconds && other.Start.Seconds < i.End.Seconds
}

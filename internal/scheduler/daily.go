package scheduler

import (
	"errors"
	"time"
	_ "time/tzdata"
)

var ErrDaily = errors.New("invalid daily schedule")

// Daily is a local wall-clock maintenance schedule. The timezone is explicit.
// Nonexistent local times (DST gaps) are skipped; repeated wall-clock times
// execute at most once per civil day. Persistence of last attempt/success and
// cluster leases belongs to the durable scheduler.
type Daily struct {
	Hour, Minute, Second int
	Location             *time.Location
}

func (d Daily) valid() bool {
	return d.Location != nil && d.Hour >= 0 && d.Hour < 24 && d.Minute >= 0 && d.Minute < 60 && d.Second >= 0 && d.Second < 60
}

func (d Daily) Next(after time.Time) (time.Time, error) {
	if !d.valid() {
		return time.Time{}, ErrDaily
	}
	local := after.In(d.Location)
	y, m, day := local.Date()
	for i := 0; i < 370; i++ {
		// Calendar arithmetic in UTC avoids midnight transitions corrupting dates.
		date := time.Date(y, m, day+i, 12, 0, 0, 0, time.UTC)
		yy, mm, dd := date.Date()
		at := time.Date(yy, mm, dd, d.Hour, d.Minute, d.Second, 0, d.Location)
		ay, am, ad := at.Date()
		if ay != yy || am != mm || ad != dd || at.Hour() != d.Hour || at.Minute() != d.Minute || at.Second() != d.Second {
			continue
		}
		if at.After(after) {
			return at, nil
		}
	}
	return time.Time{}, ErrDaily
}

func (d Daily) CatchUp(lastAttempt, now time.Time) (bool, error) {
	if !d.valid() {
		return false, ErrDaily
	}
	y, m, day := now.In(d.Location).Date()
	ly, lm, ld := lastAttempt.In(d.Location).Date()
	// Compare civil dates, not elapsed 24-hour durations.
	return time.Date(ly, lm, ld, 12, 0, 0, 0, time.UTC).Before(time.Date(y, m, day, 12, 0, 0, 0, time.UTC)), nil
}

func LowLoad(location *time.Location) Daily  { return Daily{4, 1, 5, location} }
func Midnight(location *time.Location) Daily { return Daily{0, 1, 5, location} }

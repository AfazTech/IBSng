package scheduler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

var (
	ErrDailyJournal = errors.New("daily maintenance journal unavailable")
	ErrDailyLease   = errors.New("daily maintenance lease lost")
	ErrDailyTask    = errors.New("daily maintenance task failed")
)

// DailyJournal is the durable maintenance claim boundary. Implementations
// must make Claim atomic across independent processes. A job must use its
// stable civil-day execution key for idempotent side effects: an expired
// lease after a crash can be retried, not exactly-once execution.
type DailyJournal interface {
	Claim(context.Context, string, string, time.Time, time.Duration, time.Duration) (string, bool, error)
	Finish(context.Context, string, string, string, time.Time, bool) error
}

type DailyTask struct {
	ID  string
	Run func(context.Context, string) error
}

type DailyResult struct {
	Attempted int
	Succeeded int
	Failed    int
	Skipped   int
}

// DailyRunner handles one civil day of idempotent maintenance work. Use
// separate stable IDs for low-load and midnight tasks. Financial and
// accounting work must use the transactional outbox, not this runner.
type DailyRunner struct {
	Schedule Daily
	Journal  DailyJournal
	Lease    time.Duration
	Retry    time.Duration
}

func (r DailyRunner) valid() bool {
	return r.Schedule.valid() && r.Journal != nil && r.Lease >= time.Second && r.Lease <= time.Hour && r.Retry >= time.Second && r.Retry <= time.Hour
}

// RunDue catches up today's jobs on startup even before their normal
// schedule, matching legacy daily startup behavior. Normal ticks never
// run a nonexistent DST wall-clock time; successful claims persist across
// restart. Callbacks run in registration order, with failures isolated.
func (r DailyRunner) RunDue(ctx context.Context, now time.Time, startup bool, tasks []DailyTask) (DailyResult, error) {
	var result DailyResult
	if !r.valid() || len(tasks) > 128 || now.IsZero() {
		return result, ErrDaily
	}
	seen := map[string]bool{}
	for _, task := range tasks {
		if !idPattern.MatchString(task.ID) || task.Run == nil || seen[task.ID] {
			return result, ErrDaily
		}
		seen[task.ID] = true
	}
	local := now.In(r.Schedule.Location)
	y, m, d := local.Date()
	at := time.Date(y, m, d, r.Schedule.Hour, r.Schedule.Minute, r.Schedule.Second, 0, r.Schedule.Location)
	ay, am, ad := at.Date()
	if !startup && (ay != y || am != m || ad != d || at.Hour() != r.Schedule.Hour || at.Minute() != r.Schedule.Minute || at.Second() != r.Schedule.Second || now.Before(at)) {
		return result, nil
	}
	day := local.Format("2006-01-02")
	var failures error
	batchStarted := time.Now()
	currentTime := func() time.Time { return now.Add(time.Since(batchStarted)) }
	for _, task := range tasks {
		if err := ctx.Err(); err != nil {
			return result, errors.Join(failures, err)
		}
		claimAt := currentTime()
		if claimAt.In(r.Schedule.Location).Format("2006-01-02") != day {
			break
		}
		token, claimed, err := r.Journal.Claim(ctx, task.ID, day, claimAt, r.Lease, r.Retry)
		if err != nil {
			return result, errors.Join(failures, ErrDailyJournal)
		}
		if !claimed {
			result.Skipped++
			continue
		}
		result.Attempted++
		expires := claimAt.Add(r.Lease)
		remaining := expires.Sub(currentTime())
		if remaining <= 0 {
			return result, errors.Join(failures, ErrDailyJournal)
		}
		// Claim latency consumes the lease too. Leave half the remaining
		// time for completion. Callbacks still need idempotent side effects.
		child, cancel := context.WithTimeout(ctx, remaining/2)
		err = runDailyTask(child, task.Run, task.ID+"/"+day)
		if child.Err() != nil {
			err = ErrDailyTask
		}
		cancel()
		finished := currentTime()
		remaining = expires.Sub(finished)
		if remaining <= 0 {
			return result, errors.Join(failures, ErrDailyJournal)
		}
		done, cancelDone := context.WithTimeout(context.WithoutCancel(ctx), min(remaining, r.Lease/2))
		finishErr := r.Journal.Finish(done, task.ID, day, token, finished, err == nil)
		cancelDone()
		if finishErr != nil {
			return result, errors.Join(failures, ErrDailyJournal)
		}
		if err != nil {
			result.Failed++
			failures = errors.Join(failures, ErrDailyTask)
		} else {
			result.Succeeded++
		}
	}
	return result, failures
}

func runDailyTask(ctx context.Context, fn func(context.Context, string) error, key string) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrDailyTask
		}
	}()
	if ctx.Err() != nil || fn(ctx, key) != nil {
		return ErrDailyTask
	}
	return nil
}

// SQLiteDailyJournal is the candidate SQLite implementation. P03 owns
// production migrations, SQL dialect qualification and integration.
type SQLiteDailyJournal struct{ db *sql.DB }

// NewSQLiteDailyJournal creates only the isolated daily maintenance table.
// The caller owns the database. Do not initialize a legacy source DB.
func NewSQLiteDailyJournal(ctx context.Context, db *sql.DB) (*SQLiteDailyJournal, error) {
	if db == nil {
		return nil, ErrDailyJournal
	}
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS netrix_daily_maintenance (job TEXT NOT NULL, day TEXT NOT NULL, token TEXT NOT NULL, state TEXT NOT NULL CHECK(state IN ('running','failed','succeeded')), last_attempt INTEGER NOT NULL, last_success INTEGER, expires INTEGER NOT NULL, PRIMARY KEY(job,day))")
	if err != nil {
		return nil, ErrDailyJournal
	}
	return &SQLiteDailyJournal{db: db}, nil
}

func (j *SQLiteDailyJournal) Claim(ctx context.Context, job, day string, now time.Time, lease, retry time.Duration) (string, bool, error) {
	if !idPattern.MatchString(job) || !validDay(day) || now.IsZero() || lease < time.Second || lease > time.Hour || retry < time.Second || retry > time.Hour {
		return "", false, ErrDaily
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", false, ErrDailyJournal
	}
	token := hex.EncodeToString(random[:])
	at := now.UnixMilli()
	result, err := j.db.ExecContext(ctx,
		"INSERT INTO netrix_daily_maintenance(job,day,token,state,last_attempt,expires) VALUES(?,?,?,'running',?,?) ON CONFLICT(job,day) DO UPDATE SET token=excluded.token,state='running',last_attempt=excluded.last_attempt,expires=excluded.expires WHERE (state='running' AND expires<=?) OR (state='failed' AND last_attempt<=?)",
		job, day, token, at, now.Add(lease).UnixMilli(), at, now.Add(-retry).UnixMilli())
	if err != nil {
		return "", false, ErrDailyJournal
	}
	n, err := result.RowsAffected()
	if err != nil || n < 0 || n > 1 {
		return "", false, ErrDailyJournal
	}
	if n == 0 {
		return "", false, nil
	}
	return token, true, nil
}

func (j *SQLiteDailyJournal) Finish(ctx context.Context, job, day, token string, now time.Time, success bool) error {
	if !idPattern.MatchString(job) || !validDay(day) || len(token) != 32 || now.IsZero() {
		return ErrDaily
	}
	if _, err := hex.DecodeString(token); err != nil {
		return ErrDaily
	}
	state := "failed"
	var lastSuccess any
	if success {
		state = "succeeded"
		lastSuccess = now.UnixMilli()
	}
	res, err := j.db.ExecContext(ctx, "UPDATE netrix_daily_maintenance SET state=?,last_success=?,expires=? WHERE job=? AND day=? AND token=? AND state='running' AND expires>? AND last_attempt<=?", state, lastSuccess, now.UnixMilli(), job, day, token, now.UnixMilli(), now.UnixMilli())
	if err != nil {
		return ErrDailyJournal
	}
	n, err := res.RowsAffected()
	if err != nil {
		return ErrDailyJournal
	}
	if n != 1 {
		return ErrDailyLease
	}
	return nil
}

func validDay(day string) bool {
	parsed, err := time.Parse("2006-01-02", day)
	return err == nil && parsed.Format("2006-01-02") == day
}

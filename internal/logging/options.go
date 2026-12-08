package logging

import (
	"errors"
	"log/slog"
	"path/filepath"
	"time"
)

const maxStreamBytes = 100 << 20

// Options are startup settings. Pointer fields in a stream override inherit
// defaults when omitted; null is rejected by the configuration loader.
type Options struct {
	Directory     string                     `json:"directory"`
	MaxBytes      int64                      `json:"max_bytes"`
	Backups       int                        `json:"backups"`
	Level         string                     `json:"level"`
	Queue         int                        `json:"queue"`
	MinFreeBytes  int64                      `json:"min_free_bytes"`
	MaxAgeSeconds int                        `json:"max_age_seconds"`
	Compress      bool                       `json:"compress"`
	Streams       map[Category]StreamOptions `json:"streams"`
	Diagnostics   DiagnosticSettings         `json:"diagnostics"`
}

type StreamOptions struct {
	MaxBytes      *int64  `json:"max_bytes"`
	Backups       *int    `json:"backups"`
	Level         *string `json:"level"`
	MaxAgeSeconds *int    `json:"max_age_seconds"`
	Compress      *bool   `json:"compress"`
}

type policy struct {
	size     int64
	backups  int
	level    slog.Level
	age      time.Duration
	compress bool
}

func IsCategory(c Category) bool {
	for _, v := range categories {
		if v == c {
			return true
		}
	}
	return false
}

func (o Options) policy(c Category) (policy, error) {
	size, backups, level, age, compress := o.MaxBytes, o.Backups, o.Level, o.MaxAgeSeconds, o.Compress
	if v, ok := o.Streams[c]; ok {
		if v.MaxBytes != nil {
			size = *v.MaxBytes
		}
		if v.Backups != nil {
			backups = *v.Backups
		}
		if v.Level != nil {
			level = *v.Level
		}
		if v.MaxAgeSeconds != nil {
			age = *v.MaxAgeSeconds
		}
		if v.Compress != nil {
			compress = *v.Compress
		}
	}
	var lv slog.Level
	switch level {
	case "DEBUG":
		lv = slog.LevelDebug
	case "INFO":
		lv = slog.LevelInfo
	case "WARN":
		lv = slog.LevelWarn
	case "ERROR":
		lv = slog.LevelError
	default:
		return policy{}, errors.New("invalid logging level")
	}
	if size < 4096 || size > maxStreamBytes || backups < 1 || backups > 10 || age < 0 || age > 30*86400 {
		return policy{}, errors.New("invalid stream rotation limits")
	}
	return policy{size: size, backups: backups, level: lv, age: time.Duration(age) * time.Second, compress: compress}, nil
}

func (o Options) Validate() error {
	if err := o.Diagnostics.Validate(); err != nil {
		return err
	}
	if o.MinFreeBytes < 0 || o.MinFreeBytes > 1<<40 || o.Queue < 0 || o.Queue > 256 || o.Directory != "" && !filepath.IsAbs(o.Directory) {
		return errors.New("invalid logging directory or queue limit")
	}
	if _, err := o.policy(""); err != nil {
		return err
	}
	for c := range o.Streams {
		if !IsCategory(c) {
			return errors.New("unknown log stream")
		}
		if _, err := o.policy(c); err != nil {
			return err
		}
	}
	return nil
}

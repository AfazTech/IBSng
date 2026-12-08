// Package config loads the bounded, strict foundation configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/AfazTech/IBSng/internal/logging"
	"github.com/AfazTech/IBSng/internal/workers"
)

const maxConfigBytes = 64 << 10

type Config struct {
	Version int             `json:"version"`
	Listen  string          `json:"listen"`
	Logging logging.Options `json:"logging"`
	Workers workers.Limits  `json:"workers"`
}

func Default() Config {
	return Config{Version: 1, Listen: "127.0.0.1:8080", Logging: logging.Options{MaxBytes: 10 << 20, Backups: 5, Level: "INFO", Queue: 64, MinFreeBytes: 64 << 20}, Workers: workers.DefaultLimits()}
}

// Load reads one regular file; a blank path uses defaults. No secret values
// or raw parser errors are returned to callers.
func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	// Reject non-regular paths before open (including FIFOs and symlinks).
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return Config{}, errors.New("configuration must be a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return Config{}, errors.New("cannot open configuration")
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return Config{}, errors.New("configuration must be a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if err != nil || len(data) > maxConfigBytes {
		return Config{}, errors.New("cannot read configuration or size limit exceeded")
	}
	return decode(data)
}

func decode(data []byte) (Config, error) {
	cfg := Default()
	if len(data) > maxConfigBytes {
		return Config{}, errors.New("configuration size limit exceeded")
	}
	if err := checkObject(json.NewDecoder(bytes.NewReader(data)), ""); err != nil {
		return Config{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	// Require an object rather than allowing JSON null to retain defaults.
	if len(bytes.TrimSpace(data)) == 0 || bytes.TrimSpace(data)[0] != '{' {
		return Config{}, errors.New("configuration must be a JSON object")
	}
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, errors.New("invalid configuration fields")
	}
	if dec.Decode(new(any)) != io.EOF {
		return Config{}, errors.New("configuration must contain one JSON object")
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Version != 1 {
		return errors.New("unsupported configuration version")
	}
	if c.Listen == "" {
		return errors.New("listen is required")
	}
	if err := c.Workers.Validate(); err != nil {
		return err
	}
	return c.Logging.Validate()
}

// checkObject rejects unknown/duplicate/case-variant keys and nulls before
// encoding/json decodes typed scalars. Only four known object levels exist.
func checkObject(dec *json.Decoder, path string) error {
	invalid := errors.New("invalid or duplicate configuration field")
	first, err := dec.Token()
	if err != nil || first != json.Delim('{') {
		return invalid
	}
	seen := map[string]bool{}
	for dec.More() {
		token, err := dec.Token()
		key, ok := token.(string)
		if err != nil || !ok || seen[key] {
			return invalid
		}
		seen[key] = true
		child := ""
		valid := false
		switch path {
		case "":
			valid = key == "version" || key == "listen"
			if key == "logging" {
				child = "logging"
			}
			if key == "workers" {
				child = "workers"
			}
		case "workers":
			valid = key == "global" || key == "main" || key == "server" || key == "event" || key == "radius" || key == "queue" || key == "initial" || key == "max_release_seconds" || key == "server_reserve" || key == "radius_reserve"
		case "logging":
			valid = key == "directory" || key == "max_bytes" || key == "backups" || key == "level" || key == "queue" || key == "min_free_bytes" || key == "max_age_seconds" || key == "compress"
			if key == "streams" {
				child = "streams"
			}
			if key == "diagnostics" {
				child = "diagnostics"
			}
		case "diagnostics":
			valid = key == "ttl_seconds" || key == "debug_level" || key == "radius_incoming" || key == "radius_outgoing" || key == "server" || key == "database" || key == "events"
		case "streams":
			if logging.IsCategory(logging.Category(key)) {
				child = "stream"
			}
		case "stream":
			valid = key == "max_bytes" || key == "backups" || key == "level" || key == "max_age_seconds" || key == "compress"
		}
		if child != "" {
			if err := checkObject(dec, child); err != nil {
				return err
			}
			continue
		}
		if !valid {
			return invalid
		}
		value, err := dec.Token()
		if err != nil || value == nil {
			return invalid
		}
		if _, ok := value.(json.Delim); ok {
			return invalid
		}
	}
	last, err := dec.Token()
	if err != nil || last != json.Delim('}') {
		return invalid
	}
	return nil
}

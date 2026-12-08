// Package config loads the bounded, strict foundation configuration.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

const maxConfigBytes = 64 << 10

type Config struct {
	Version int     `json:"version"`
	Listen  string  `json:"listen"`
	Logging Logging `json:"logging"`
}

type Logging struct {
	Directory string `json:"directory"`
	MaxBytes  int64  `json:"max_bytes"`
	Backups   int    `json:"backups"`
}

func Default() Config {
	return Config{Version: 1, Listen: "127.0.0.1:8080", Logging: Logging{MaxBytes: 10 << 20, Backups: 5}}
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
	if err := checkObject(json.NewDecoder(bytes.NewReader(data)), 0); err != nil {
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
	if c.Logging.Directory != "" && !filepath.IsAbs(c.Logging.Directory) {
		return errors.New("logging directory must be absolute")
	}
	if c.Logging.MaxBytes < 4096 || c.Logging.MaxBytes > 100<<20 {
		return errors.New("logging max_bytes must be between 4096 and 104857600")
	}
	if c.Logging.Backups < 1 || c.Logging.Backups > 10 {
		return errors.New("logging backups must be between 1 and 10")
	}
	return nil
}

// checkObject rejects duplicate, case-variant and null settings before
// encoding/json can silently accept them. The schema has two object levels.
func checkObject(dec *json.Decoder, depth int) error {
	invalid := errors.New("invalid or duplicate configuration field")
	first, err := dec.Token()
	if err != nil || first != json.Delim('{') || depth > 1 {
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
		if depth == 0 && key == "logging" {
			if err := checkObject(dec, depth+1); err != nil {
				return err
			}
			continue
		}
		if depth == 0 && key != "version" && key != "listen" || depth == 1 && key != "directory" && key != "max_bytes" && key != "backups" {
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

// Package legacyconfig describes and validates normalized legacy setting data.
// Historical defaults are migration evidence, never runtime activation settings.
// No Python code, expressions, SQL fragments or executable commands are evaluated.
package legacyconfig

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"sort"
	"strings"
	"unicode/utf8"
)

//go:embed catalog.json
var catalogJSON []byte

type Definition struct {
	Key                    string          `json:"key"`
	Kind                   string          `json:"kind"`
	LegacyDefault          json.RawMessage `json:"legacy_default"`
	RequiresExplicitSecret bool            `json:"requires_explicit_secret"`
	Owner                  string          `json:"owner"`
}

var ErrInvalid = errors.New("invalid normalized legacy settings")

func Catalog() []Definition {
	var result []Definition
	if err := json.Unmarshal(catalogJSON, &result); err != nil {
		panic("invalid embedded legacy catalog")
	}
	return result
}

// Snapshot retains normalized values without exposing a mutable map.
// Secrets are deliberately excluded from this non-secret migration stage.
type Snapshot struct{ values map[string]json.RawMessage }

func (s Snapshot) Get(key string) (json.RawMessage, bool) {
	v, ok := s.values[key]
	return bytes.Clone(v), ok
}

func (s Snapshot) Keys() []string {
	keys := make([]string, 0, len(s.values))
	for k := range s.values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Decode consumes a bounded JSON object of already normalized values. A
// separate P03 importer must parse the old stored Python-literal syntax
// without executing it. Unknown, duplicate, malformed and secret keys fail
// closed. Defaults are optional; no values are applied to the live process.
func Decode(data []byte, defaults bool) (Snapshot, error) {
	if len(data) > 64<<10 || !utf8.Valid(data) {
		return Snapshot{}, ErrInvalid
	}
	defs := map[string]Definition{}
	values := map[string]json.RawMessage{}
	for _, d := range Catalog() {
		defs[d.Key] = d
		if defaults && !d.RequiresExplicitSecret {
			values[d.Key] = bytes.Clone(d.LegacyDefault)
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	first, err := dec.Token()
	if err != nil || first != json.Delim('{') {
		return Snapshot{}, ErrInvalid
	}
	seen := map[string]bool{}
	for dec.More() {
		key, err := dec.Token()
		k, ok := key.(string)
		d, known := defs[k]
		if err != nil || !ok || !known || seen[k] || d.RequiresExplicitSecret {
			return Snapshot{}, ErrInvalid
		}
		seen[k] = true
		var raw json.RawMessage
		if dec.Decode(&raw) != nil || !valid(d.Kind, raw) {
			return Snapshot{}, fmt.Errorf("%w: %s", ErrInvalid, k)
		}
		var compact bytes.Buffer
		if json.Compact(&compact, raw) != nil {
			return Snapshot{}, ErrInvalid
		}
		values[k] = compact.Bytes()
	}
	last, err := dec.Token()
	if err != nil || last != json.Delim('}') || dec.Decode(new(any)) != io.EOF {
		return Snapshot{}, ErrInvalid
	}
	s := Snapshot{values: values}
	if err := s.checkRelations(); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

func valid(kind string, v json.RawMessage) bool {
	if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
		return false
	}
	switch kind {
	case "boolean":
		var b bool
		return json.Unmarshal(v, &b) == nil
	case "integer", "seconds", "port", "flag":
		var n int64
		if json.Unmarshal(v, &n) != nil || n < 0 {
			return false
		}
		switch kind {
		case "port":
			return n > 0 && n <= 65535
		case "flag":
			return n <= 1
		case "seconds":
			return n > 0 && n <= 365*86400
		default:
			return n <= 2147483647
		}
	case "text", "ip":
		var s string
		if json.Unmarshal(v, &s) != nil || len(s) > 4096 || strings.ContainsAny(s, "\x00\r\n") {
			return false
		}
		if kind == "ip" {
			a, err := netip.ParseAddr(s)
			return err == nil && a.Zone() == ""
		}
		return true
	case "ips":
		var a []string
		if json.Unmarshal(v, &a) != nil || len(a) > 256 {
			return false
		}
		return validIPList(a)
	default:
		return false
	}
}

func validIPList(addresses []string) bool {
	for _, address := range addresses {
		ip, err := netip.ParseAddr(address)
		if err != nil || ip.Zone() != "" {
			return false
		}
	}
	return true
}

func (s Snapshot) checkRelations() error {
	integer := func(k string) (int64, bool) {
		v, ok := s.values[k]
		var n int64
		if !ok || json.Unmarshal(v, &n) != nil {
			return 0, false
		}
		return n, true
	}
	for _, pair := range [][2]string{{"DB_POOL_DEFAULT_CONNECTIONS", "DB_POOL_MAX_CONNECTIONS"}, {"THREAD_POOL_DEFAULT_SIZE", "THREAD_POOL_MAX_SIZE"}, {"MAX_SERVER_THREADS", "THREAD_POOL_MAX_SIZE"}, {"MAX_EVENT_THREADS", "THREAD_POOL_MAX_SIZE"}, {"MAX_OTHER_THREADS", "THREAD_POOL_MAX_SIZE"}, {"MAX_RADIUS_THREADS", "THREAD_POOL_MAX_SIZE"}} {
		a, aok := integer(pair[0])
		b, bok := integer(pair[1])
		if aok && bok && (b == 0 || a > b) {
			return ErrInvalid
		}
	}
	if v, ok := integer("DEBUG_LEVEL"); ok && v > 4 {
		return ErrInvalid
	}
	return nil
}

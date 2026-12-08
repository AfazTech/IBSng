package legacyconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCatalogAndDefaults(t *testing.T) {
	defs := Catalog()
	if len(defs) != 52 {
		t.Fatal(len(defs))
	}
	seen := map[string]bool{}
	for _, d := range defs {
		if seen[d.Key] || d.Owner == "" {
			t.Fatal("invalid catalog", d.Key)
		}
		seen[d.Key] = true
		if d.RequiresExplicitSecret {
			if d.Key != "WEB_ANALYZER_PASSWORD" || string(d.LegacyDefault) != "null" {
				t.Fatal("secret catalog")
			}
		} else if !valid(d.Kind, d.LegacyDefault) {
			t.Fatal("invalid default", d.Key)
		}
	}
	s, err := Decode([]byte("{}"), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Keys()) != 51 {
		t.Fatal(s.Keys())
	}
	for k, want := range map[string]string{"DB_POOL_DEFAULT_CONNECTIONS": "3", "DB_POOL_MAX_CONNECTIONS": "20", "DB_POOL_MAX_RELEASE_TIME": "3600", "DB_POOL_CHECK_INTERVAL": "60", "THREAD_POOL_MAX_RELEASE_TIME": "600", "RADIUS_SERVER_CLEANUP_TIME": "20", "FASTDIAL_PREFIX": "\"\""} {
		v, ok := s.Get(k)
		if !ok || string(v) != want {
			t.Fatal(k, string(v))
		}
		v[0] = 'X'
		v, _ = s.Get(k)
		if string(v) != want {
			t.Fatal("mutable snapshot")
		}
	}
	if _, ok := s.Get("WEB_ANALYZER_PASSWORD"); ok {
		t.Fatal("secret included")
	}
	defs[0].LegacyDefault[0] = 'X'
	if bytes.Equal(defs[0].LegacyDefault, Catalog()[0].LegacyDefault) {
		t.Fatal("mutable catalog")
	}
}

func TestDecode(t *testing.T) {
	s, err := Decode([]byte(`{"DB_POOL_DEFAULT_CONNECTIONS":5,"DB_POOL_MAX_CONNECTIONS":10,"LOG_EVENTS":true,"RADIUS_SERVER_BIND_IP":["::1"],"FASTDIAL_PREFIX":"*"}`), false)
	if err != nil || len(s.Keys()) != 5 {
		t.Fatal(err, s.Keys())
	}
	for _, input := range []string{"", "null", "[]", "{}{}", `{"UNKNOWN":1}`, `{"LOG_EVENTS":null}`, `{"LOG_EVENTS":1}`, `{"LOG_EVENTS":true,"LOG_EVENTS":false}`, `{"DB_POOL_DEFAULT_CONNECTIONS":21}`, `{"DB_POOL_MAX_CONNECTIONS":0}`, `{"DEBUG_LEVEL":5}`, `{"RADIUS_SERVER_AUTH_PORT":65536}`, `{"RADIUS_SERVER_ENABLED":2}`, `{"RADIUS_SERVER_CLEANUP_TIME":0}`, `{"IBS_SERVER_IP":"host"}`, `{"TRUSTED_CLIENTS":["bad"]}`, `{"FASTDIAL_PREFIX":"\n"}`, `{"WEB_ANALYZER_PASSWORD":"secret-canary"}`, `{"DB_POOL_DEFAULT_CONNECTIONS":"3"}`, strings.Repeat(" ", 65537)} {
		_, err := Decode([]byte(input), true)
		if !errors.Is(err, ErrInvalid) || strings.Contains(err.Error(), "secret-canary") {
			t.Fatalf("invalid accepted or leaked: %v", err)
		}
	}
}

func TestEachSettingImportContract(t *testing.T) {
	defaults, err := Decode([]byte("{}"), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, def := range Catalog() {
		t.Run(def.Key, func(t *testing.T) {
			got, exists := defaults.Get(def.Key)
			value := def.LegacyDefault
			if def.RequiresExplicitSecret {
				if exists {
					t.Fatal("secret present in defaults")
				}
				value = []byte(`"secret-canary"`)
			} else if !exists || !bytes.Equal(got, value) {
				t.Fatal("default differs from catalog")
			}
			input := []byte(`{"` + def.Key + `":` + string(value) + `}`)
			decoded, err := Decode(input, false)
			if def.RequiresExplicitSecret {
				if !errors.Is(err, ErrInvalid) || strings.Contains(err.Error(), "secret-canary") {
					t.Fatal("secret was accepted or disclosed")
				}
				return
			}
			var want bytes.Buffer
			if err := json.Compact(&want, value); err != nil {
				t.Fatal(err)
			}
			got, exists = decoded.Get(def.Key)
			if err != nil || !exists || !bytes.Equal(got, want.Bytes()) {
				t.Fatal("explicit normalized value did not round-trip", err)
			}
			if _, err := Decode([]byte(`{"`+def.Key+`":null}`), false); !errors.Is(err, ErrInvalid) {
				t.Fatal("accepted explicit null override")
			}
		})
	}
}

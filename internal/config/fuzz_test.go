package config

import "testing"

func FuzzDecode(f *testing.F) {
	for _, seed := range []string{"{}", "null", "{\"workers\":{\"main\":2}}", "{\"logging\":{\"streams\":{\"app\":{\"level\":\"WARN\"}}}}", "{\"version\":1,\"version\":2}", "{\"logging\":{\"queue\":99999}}", "[]"} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		cfg, err := decode(data)
		if err == nil && (len(data) > maxConfigBytes || cfg.Validate() != nil) {
			t.Fatal("invalid configuration accepted")
		}
	})
}

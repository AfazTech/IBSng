package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	cfg, err := Load("")
	if err != nil || !reflect.DeepEqual(cfg, Default()) {
		t.Fatalf("defaults: %v %v", cfg, err)
	}
	for _, tc := range []struct {
		name, input string
		ok          bool
	}{
		{"defaults", "{}", true},
		{"diagnostics", "{\"logging\":{\"diagnostics\":{\"ttl_seconds\":300,\"radius_incoming\":true,\"debug_level\":4}}}", true},
		{"expired-diagnostics", "{\"logging\":{\"diagnostics\":{\"events\":true}}}", false},
		{"invalid-diagnostics", "{\"logging\":{\"diagnostics\":{\"ttl_seconds\":901}}}", false},
		{"diagnostic-duplicate", "{\"logging\":{\"diagnostics\":{\"ttl_seconds\":60,\"ttl_seconds\":120}}}", false},
		{"workers", "{\"workers\":{\"global\":8,\"main\":3,\"queue\":32}}", true},
		{"transport-reserve", "{\"workers\":{\"server_reserve\":2,\"radius_reserve\":3}}", true},
		{"invalid-reserve", "{\"workers\":{\"radius_reserve\":6}}", false},
		{"invalid-workers", "{\"workers\":{\"global\":2}}", false},
		{"duplicate-worker", "{\"workers\":{\"main\":2,\"main\":3}}", false},
		{"stream-policy", "{\"logging\":{\"level\":\"WARN\",\"queue\":8,\"compress\":true,\"streams\":{\"app\":{\"level\":\"DEBUG\",\"max_age_seconds\":60,\"backups\":3}}}}", true},
		{"bad-stream", "{\"logging\":{\"streams\":{\"../escape\":{}}}}", false},
		{"bad-level", "{\"logging\":{\"level\":\"TRACE\"}}", false},
		{"free-space", "{\"logging\":{\"min_free_bytes\":1048576}}", true},
		{"negative-free", "{\"logging\":{\"min_free_bytes\":-1}}", false},
		{"bad-queue", "{\"logging\":{\"queue\":257}}", false},
		{"bad-retention", "{\"logging\":{\"streams\":{\"app\":{\"backups\":0}}}}", false},
		{"nested-duplicate", "{\"logging\":{\"streams\":{\"app\":{\"level\":\"INFO\",\"level\":\"WARN\"}}}}", false},
		{"nested-null", "{\"logging\":{\"streams\":{\"app\":{\"level\":null}}}}", false},
		{"overrides", "{\"listen\":\"127.0.0.1:9000\",\"logging\":{\"max_bytes\":4096,\"backups\":2}}", true},
		{"unknown", "{\"password\":\"secret-canary\"}", false},
		{"nested", "{\"logging\":{\"other\":true}}", false},
		{"trailing", "{} {}", false},
		{"null", "null", false},
		{"duplicate", "{\"listen\":\"a\",\"listen\":\"b\"}", false},
		{"duplicate-nested", "{\"logging\":{\"backups\":2,\"backups\":3}}", false},
		{"null-scalar", "{\"version\":null}", false},
		{"null-object", "{\"logging\":null}", false},
		{"case-variant", "{\"Listen\":\"127.0.0.1:8080\"}", false},
		{"array", "{\"listen\":[]}", false},
		{"empty", "", false},
		{"wrong-version", "{\"version\":2}", false},
		{"listen", "{\"listen\":\"\"}", false},
		{"relative", "{\"logging\":{\"directory\":\"logs\"}}", false},
		{"size", "{\"logging\":{\"max_bytes\":10}}", false},
		{"backups", "{\"logging\":{\"backups\":0}}", false},
		{"large", strings.Repeat(" ", 65537), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(p, []byte(tc.input), 0600); err != nil {
				t.Fatal(err)
			}
			got, err := Load(p)
			if (err == nil) != tc.ok {
				t.Fatalf("got %v, error %v", got, err)
			}
			if err != nil && strings.Contains(err.Error(), "secret-canary") {
				t.Fatal("secret leaked")
			}
			if tc.name == "overrides" && (got.Listen != "127.0.0.1:9000" || got.Logging.Backups != 2 || got.Logging.MaxBytes != 4096) {
				t.Fatalf("incorrect overrides: %+v", got)
			}
		})
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing file accepted")
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("directory accepted")
	}
}

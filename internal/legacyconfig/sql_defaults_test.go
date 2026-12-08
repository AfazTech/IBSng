package legacyconfig

import (
	"encoding/json"
	"os"
	"testing"
)

// Fixture extracted from the two pinned legacy SQL files, excluding the
// password row. The DB transport escape layer has already been decoded.
func TestPinnedSQLDefaults(t *testing.T) {
	data, err := os.ReadFile("testdata/sql-defaults.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures map[string][]StoredRow
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for path, count := range map[string]int{"db/defs.sql": 22, "core/defs_lib/def_defaults.sql": 24} {
		rows := fixtures[path]
		if len(rows) != count {
			t.Fatal(path, len(rows))
		}
		s, err := DecodeStoredRows(rows, false)
		if err != nil || len(s.Keys()) != count {
			t.Fatal(path, err)
		}
		for _, d := range Catalog() {
			if got, ok := s.Get(d.Key); ok && string(got) != string(d.LegacyDefault) {
				t.Fatal(path, d.Key, "default mismatch")
			}
		}
		for _, key := range []string{"FASTDIAL_PREFIX", "RADIUS_SERVER_CLEANUP_TIME"} {
			_, ok := s.Get(key)
			if ok != (count == 24) {
				t.Fatal(path, key, "missing-key behavior")
			}
		}
	}
}

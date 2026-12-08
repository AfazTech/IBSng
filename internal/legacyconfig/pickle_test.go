package legacyconfig

import (
	"errors"
	"strings"
	"testing"
)

func TestStoredRows(t *testing.T) {
	rows := []StoredRow{
		{"BW_IPTABLES_COMMAND", "S'iptables'\np0\n."},
		{"FASTDIAL_PREFIX", "S''\np0\n."},
		{"RADIUS_SERVER_BIND_IP", "(lp0\nS'0.0.0.0'\np1\naS'::1'\np2\nag1\na."},
		{"DB_POOL_MAX_CONNECTIONS", "I20\n."},
		{"LOG_EVENTS", "I01\n."},
		{"IAS_ENABLED", "I00\n."},
		{"THREAD_POOL_MAX_SIZE", "L30L\n."},
	}
	s, err := DecodeStoredRows(rows, true)
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"BW_IPTABLES_COMMAND": "\"iptables\"", "FASTDIAL_PREFIX": "\"\"",
		"RADIUS_SERVER_BIND_IP":   "[\"0.0.0.0\",\"::1\",\"0.0.0.0\"]",
		"DB_POOL_MAX_CONNECTIONS": "20", "LOG_EVENTS": "true", "IAS_ENABLED": "0", "THREAD_POOL_MAX_SIZE": "30",
	} {
		got, ok := s.Get(k)
		if !ok || string(got) != want {
			t.Fatal(k, string(got))
		}
	}
	for _, r := range [][]StoredRow{
		{{"UNKNOWN", "I1\n."}},
		{{"WEB_ANALYZER_PASSWORD", "S'secret-canary'\np0\n."}},
		{{"LOG_EVENTS", "I1\n."}, {"LOG_EVENTS", "I0\n."}},
		{{"LOG_EVENTS", "I2\n."}},
		{{"DB_POOL_MAX_CONNECTIONS", "I2\n."}},
		{{"FASTDIAL_PREFIX", "S'\\xff'\np0\n."}},
		{{"FASTDIAL_PREFIX", "S'\\n'\np0\n."}},
		{{"FASTDIAL_PREFIX", strings.Repeat("x", 16385)}},
	} {
		if _, err := DecodeStoredRows(r, true); !errors.Is(err, ErrInvalid) || strings.Contains(err.Error(), "secret-canary") {
			t.Fatal("invalid import accepted", err)
		}
	}
	for _, v := range []string{"", "cfixture\nfactory\n.", "S'x'\np0\n..", "(lp0\ng0\na.", "(lp0\nI1\na.", "(lp0\nS'x'\np0\na.", "(lS'x'\na", "S'x", "I1", "L3\n.", "S'a'b'\n.", "S'\\q'\n.", "S'\\x0'\n.", "S'\\777'\n.", "g0\n.", "(lS'x'\np1025\na.", "(lS'x'\na" + strings.Repeat("S'y'\na", 256) + "."} {
		if _, err := decodePrimitive(v); !errors.Is(err, ErrInvalid) {
			t.Fatal("accepted invalid primitive")
		}
	}
}

func TestStoredListRejectsInvalidMemoizedAddress(t *testing.T) {
	value := "(lS'" + strings.Repeat("x", 12<<10) + "'\np1\na" + strings.Repeat("g1\na", 255) + "."
	for _, key := range []string{"RADIUS_SERVER_BIND_IP", "FASTDIAL_PREFIX"} {
		snapshot, err := DecodeStoredRows([]StoredRow{{Key: key, Value: value}}, true)
		if !errors.Is(err, ErrInvalid) || len(snapshot.Keys()) != 0 {
			t.Fatalf("%s: expected atomic rejection, got %v", key, err)
		}
	}
}

func TestPythonString(t *testing.T) {
	for _, c := range []struct{ in, out string }{
		{"'a\\'b'", "a'b"}, {"\"a'b\"", "a'b"}, {"'\\\\'", "\\"}, {"'\\x41\\101'", "AA"}, {"'\\xD8\\xA7'", "ا"}, {"'\\t\\r\\n'", "\t\r\n"},
	} {
		v, err := pythonString(c.in)
		if err != nil || v != c.out {
			t.Fatal(c, err)
		}
	}
}

func FuzzStoredPrimitive(f *testing.F) {
	for _, s := range []string{"I1\n.", "S'a'\np0\n.", "(lp0\nS'127.0.0.1'\np1\na.", "cfixture\nfactory\n."} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { _, _ = decodePrimitive(s) })
}

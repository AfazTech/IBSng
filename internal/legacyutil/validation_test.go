package legacyutil

import (
	"strconv"
	"testing"
)

func TestLegacyValidationFixtures(t *testing.T) {
	for _, v := range []string{"aa:BB:01:02:03:04", "aa:bb:01:02:03:04\n"} {
		if !LegacyMAC(v) {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"aa-bb-01-02-03-04", "a:b:1:2:3:4", "aa:bb:01:02:03:04\n", "aa:bb:01:02:03:04\r\n"} {
		if ValidMAC(v) {
			t.Fatal(v)
		}
	}
	if LegacyMAC("aa-bb-01-02-03-04") || LegacyMAC("a:b:1:2:3:4") {
		t.Fatal("invalid legacy MAC")
	}
	if !ValidMAC("AA:BB:01:02:03:04") || !ValidLegacyName("a_B-2") || ValidLegacyName("") || ValidLegacyName("نام") {
		t.Fatal("name or MAC")
	}
	for s, n := range map[string]int64{" 12.9": 12, "-3.1": -3, "1e3": 0, "abc": 0, "12.": 12, "+08": 8, "": 0} {
		if LegacyInteger(s) != n {
			t.Fatal(s)
		}
	}
	for _, c := range []struct {
		a, b int64
		ok   bool
	}{{0, 0, true}, {0, 3000, true}, {0, 3001, false}, {52428800, 52428800, true}, {52428800, 52428801, false}, {-1, 1, false}, {3, 2, false}} {
		if (ValidateReportPage(c.a, c.b) == nil) != c.ok {
			t.Fatal(c)
		}
	}
	for _, n := range []int{0, 1, 10, 11, 12} {
		m := map[string]int{}
		for i := 0; i < n; i++ {
			m[strconv.Itoa(i)] = i
		}
		a, ok := LegacyXMLRPCList(m)
		if ok != (n <= 10) || ok && len(a) != n {
			t.Fatal(n)
		}
		for i, v := range a {
			if i != v {
				t.Fatal(a)
			}
		}
	}
	if _, ok := LegacyXMLRPCList(map[string]int{"01": 1}); ok {
		t.Fatal("noncanonical key")
	}
	a, b, e := LegacyEmail(" a.b+tag@example.test ")
	if e == nil || a != "" || b != "" {
		t.Fatal("legacy email plus")
	}
	a, b, e = LegacyEmail(" A.b@example.test ")
	if e != nil || a != "A.b" || b != "example.test" {
		t.Fatal(a, b, e)
	}
	if a, b, e := LegacyEmail(" "); e != nil || a != "" || b != "" {
		t.Fatal(a, b, e)
	}
	if !ValidDBBool("t") || !ValidDBBool("f") || ValidDBBool("true") {
		t.Fatal("db bool")
	}
	for _, op := range []string{"=", "<", ">", "<=", ">="} {
		if !ValidComparison(op) {
			t.Fatal(op)
		}
	}
	if ValidComparison("!=") || FilterASCIIAlnum("abc-12_ا!") != "abc12" {
		t.Fatal("filters")
	}
}

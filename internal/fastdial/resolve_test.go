package fastdial

import (
	"errors"
	"testing"
)

func TestResolve(t *testing.T) {
	entries := [10]string{"100", "200", "", "400", "500", "600", "700", "800", "900", "999"}
	for _, c := range []struct {
		prefix, called, want string
		index                int
		matched, bad         bool
	}{
		{"", "*1", "", 0, false, false}, {"*", "123", "", 0, false, false}, {"*", "*0", "100", 0, true, false}, {"*", "*+1", "200", 1, true, false}, {"*", "* 2 ", "", 2, true, false}, {"*", "*-1", "999", -1, true, false}, {"*", "*-10", "100", -10, true, false}, {"*", "*-11", "", 0, true, true}, {"*", "*10", "", 0, true, true}, {"*", "*a", "", 0, true, true}, {"*", "*", "", 0, true, true}, {"*", "*99999999999999999999", "", 0, true, true},
	} {
		got, idx, matched, err := Resolve(c.prefix, c.called, entries)
		if got != c.want || idx != c.index || matched != c.matched || errors.Is(err, ErrIndex) != c.bad {
			t.Fatal(c, got, idx, matched, err)
		}
	}
}

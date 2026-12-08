package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		text string
	}{
		{nil, 0, "Usage:"},
		{[]string{"help"}, 0, "Usage:"},
		{[]string{"version"}, 0, "Netrix development"},
		{[]string{"version", "extra"}, 2, "unexpected arguments"},
		{[]string{"serve", "--listen", "0.0.0.0:8080"}, 2, "loopback"},
		{[]string{"serve", "extra"}, 2, "unexpected arguments"},
		{[]string{"unknown"}, 2, "Usage:"},
	} {
		var out, errOut bytes.Buffer
		if got := run(context.Background(), tc.args, &out, &errOut); got != tc.code {
			t.Errorf("%v: exit %d, want %d", tc.args, got, tc.code)
		}
		if !strings.Contains(out.String()+errOut.String(), tc.text) {
			t.Errorf("%v: missing %q", tc.args, tc.text)
		}
	}
}

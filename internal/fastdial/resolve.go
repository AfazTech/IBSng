// Package fastdial preserves the legacy index conversion independent of AAA.
package fastdial

import (
	"errors"
	"strconv"
	"strings"
)

var ErrIndex = errors.New("invalid fast dial index")

// Resolve returns matched=false when fast dial is disabled or the prefix is
// absent. Legacy Python int accepts signs/whitespace and negative list
// indices. Preserve the ten-entry lookup, including valid negative indices.
// Caller owns subscriber lookup, attributes, and RAS redirect authorization.
func Resolve(prefix, called string, entries [10]string) (destination string, index int, matched bool, err error) {
	if prefix == "" || !strings.HasPrefix(called, prefix) {
		return "", 0, false, nil
	}
	suffix := strings.TrimSpace(strings.TrimPrefix(called, prefix))
	n, e := strconv.ParseInt(suffix, 10, 64)
	if e != nil || n < -10 || n > 9 {
		return "", 0, true, ErrIndex
	}
	idx := int(n)
	if idx < 0 {
		idx += len(entries)
	}
	return entries[idx], int(n), true, nil
}

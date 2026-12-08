package logging

import (
	"errors"
	"path/filepath"
)

var errSpace = errors.New("minimum log disk reserve unavailable")

// Best-effort free space guard, not a reservation against other processes or
// concurrent streams. All OS errors fail closed for operational file writes.
func (r *rotator) checkSpace(additional uint64) error {
	if r.minFree == 0 {
		return nil
	}
	if r.free == nil {
		return errSpace
	}
	free, err := r.free(filepath.Dir(r.path))
	if err != nil || free < uint64(r.minFree) || additional > free-uint64(r.minFree) {
		return errSpace
	}
	return nil
}

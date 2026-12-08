//go:build !linux && !darwin && !windows

package logging

import "errors"

func availableBytes(string) (uint64, error) {
	return 0, errors.New("unsupported free-space query")
}

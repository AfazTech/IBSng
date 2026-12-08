//go:build linux || darwin

package logging

import (
	"errors"
	"syscall"
)

func availableBytes(path string) (uint64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(path, &s); err != nil {
		return 0, err
	}
	if s.Bsize <= 0 {
		return 0, errors.New("invalid filesystem block size")
	}
	return uint64(s.Bavail) * uint64(s.Bsize), nil
}

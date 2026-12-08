package logging

import (
	"bytes"
	"errors"
	"os"
)

// The newline commits a JSONL record. Preserve every complete record and
// remove only the uncommitted suffix before appending after restart.
func repairTornTail(file *os.File, size int64) (int64, error) {
	if size == 0 {
		return 0, nil
	}
	var buffer [4096]byte
	// An interrupted record cannot exceed the maximum permitted stream size,
	// including when an operator has since lowered the configured limit.
	lower := max(0, size-maxStreamBytes)
	end := size
	for end > lower {
		start := max(lower, end-int64(len(buffer)))
		chunk := buffer[:end-start]
		if _, err := file.ReadAt(chunk, start); err != nil {
			return size, err
		}
		if i := bytes.LastIndexByte(chunk, '\n'); i >= 0 {
			complete := start + int64(i) + 1
			if complete == size {
				return size, nil
			}
			return complete, truncateVerifiedTail(file.Name(), file, size, complete)
		}
		end = start
	}
	if lower > 0 {
		return size, errors.New("log tail exceeds recovery limit")
	}
	return 0, truncateVerifiedTail(file.Name(), file, size, 0)
}

var errStreamChanged = errors.New("log stream changed before tail repair")

// Windows append-only handles lack truncate permission. Use a short-lived
// write handle and verify it refers to the same file and observed length.
func truncateVerifiedTail(path string, stream *os.File, before, after int64) error {
	info, err := stream.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != before {
		return errStreamChanged
	}
	entry, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !entry.Mode().IsRegular() || !os.SameFile(info, entry) {
		return errStreamChanged
	}
	file, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	target, err := file.Stat()
	if err == nil {
		if !os.SameFile(info, target) || target.Size() != before {
			err = errStreamChanged
		} else {
			err = file.Truncate(after)
		}
	}
	return errors.Join(err, file.Close())
}

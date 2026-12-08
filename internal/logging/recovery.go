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
			return complete, file.Truncate(complete)
		}
		end = start
	}
	if lower > 0 {
		return size, errors.New("log tail exceeds recovery limit")
	}
	return 0, file.Truncate(0)
}

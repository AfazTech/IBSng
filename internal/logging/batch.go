package logging

import (
	"errors"
	"io"
	"time"
)

// writeRecords batches complete operational records. Count failures in
// records, not writes. Preserve complete records and discard an incomplete
// tail before later writes can append to the stream.
func (w monitoredWriter) writeRecords(records [][]byte) {
	r, ok := w.target.(*rotator)
	if !ok {
		for _, p := range records {
			_, _ = w.Write(p)
		}
		return
	}
	completed, err := r.writeRecords(records)
	if err != nil || completed < len(records) {
		w.dropped.Add(uint64(len(records) - completed))
		_, _ = io.WriteString(w.fallback, "{\"event\":\"logging.write_failed\",\"level\":\"ERROR\"}\n")
	}
}

func (r *rotator) writeRecords(records [][]byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	done := 0
	for done < len(records) {
		if r.file == nil {
			return done, errors.New("log stream closed")
		}
		first := int64(len(records[done]))
		if first > r.maxBytes {
			return done, errors.New("log event exceeds stream size limit")
		}
		if r.size+first > r.maxBytes || r.size > 0 && r.maxAge > 0 && time.Since(r.openedAt) >= r.maxAge {
			if err := r.rotate(); err != nil {
				return done, err
			}
		}
		// Limit each contiguous write to 64 KiB, without splitting any record.
		limit := min(r.maxBytes-r.size, 64<<10)
		if first > limit {
			limit = first
		}
		end := done
		var size int64
		for end < len(records) && size+int64(len(records[end])) <= limit {
			size += int64(len(records[end]))
			end++
		}
		if err := r.checkSpace(uint64(size)); err != nil {
			return done, err
		}
		data := make([]byte, 0, int(size))
		for _, record := range records[done:end] {
			data = append(data, record...)
		}
		n, err := r.file.Write(data)
		r.size += int64(n)
		for done < end && n >= len(records[done]) {
			n -= len(records[done])
			done++
		}
		if done != end {
			return done, errors.Join(err, io.ErrShortWrite, r.discardPartial(n))
		}
		if err != nil {
			return done, err
		}
	}
	return done, nil
}

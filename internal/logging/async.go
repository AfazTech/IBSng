package logging

import (
	"errors"
	"io"
	"sync"
	"sync/atomic"
)

var errBuffer = errors.New("operational log buffer unavailable")

// asyncWriter has a fixed number of fixed-size-bounded pending records.
// Disk failures are counted by the downstream monitored writer. Admission
// failures are counted here. No synchronous fallback on queue saturation.
type asyncWriter struct {
	mu      sync.Mutex
	queue   chan []byte
	done    chan struct{}
	closed  bool
	limit   int
	dropped *atomic.Uint64
}

func newAsync(target io.Writer, capacity, limit int, dropped *atomic.Uint64) *asyncWriter {
	w := &asyncWriter{queue: make(chan []byte, capacity), done: make(chan struct{}), limit: limit, dropped: dropped}
	go func() {
		defer close(w.done)
		batch, batches := target.(interface{ writeRecords([][]byte) })
		if !batches {
			for record := range w.queue {
				_, _ = target.Write(record)
			}
			return
		}
		var buffer [32][]byte
		for record := range w.queue {
			records := append(buffer[:0], record)
		drain:
			for len(records) < cap(records) {
				select {
				case v, open := <-w.queue:
					if !open {
						break drain
					}
					records = append(records, v)
				default:
					break drain
				}
			}
			batch.writeRecords(records)
			clear(records)
		}
	}()
	return w
}

func (w *asyncWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || len(p) > w.limit || len(w.queue) == cap(w.queue) {
		w.dropped.Add(1)
		return 0, errBuffer
	}
	w.queue <- append([]byte(nil), p...)
	return len(p), nil
}

func (w *asyncWriter) seal() {
	w.mu.Lock()
	if !w.closed {
		w.closed = true
		close(w.queue)
	}
	w.mu.Unlock()
}

func (w *asyncWriter) close() {
	w.seal()
	<-w.done
}

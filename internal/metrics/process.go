package metrics

import (
	"bufio"
	"io"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// ProcessSnapshot distinguishes Go heap bytes from resident memory. Legacy
// Linux RSS and one-minute load are optional measurements, not fake zeros.
type ProcessSnapshot struct {
	UptimeMS     int64    `json:"uptime_ms"`
	HeapBytes    uint64   `json:"heap_bytes"`
	RuntimeBytes uint64   `json:"runtime_bytes"`
	Goroutines   int      `json:"goroutines"`
	RSSBytes     *uint64  `json:"rss_bytes"`
	Load1        *float64 `json:"load_1m"`
}

// Process samples actual local process statistics. No external commands,
// environment variables, arguments or process metadata are exposed.
func Process(uptimeMS int64) ProcessSnapshot {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	s := ProcessSnapshot{
		UptimeMS: max(uptimeMS, 0), HeapBytes: m.HeapAlloc,
		RuntimeBytes: m.Sys, Goroutines: runtime.NumGoroutine(),
	}
	if runtime.GOOS == "linux" {
		s.RSSBytes, s.Load1 = linuxProcess(openMetric)
	}
	return s
}

type opener func(string) (io.ReadCloser, error)

func openMetric(path string) (io.ReadCloser, error) {
	return os.Open(path)
}

func linuxProcess(open opener) (*uint64, *float64) {
	var rss *uint64
	var load *float64
	if f, err := open("/proc/self/status"); err == nil {
		rss = parseRSS(f)
		_ = f.Close()
	}
	if f, err := open("/proc/loadavg"); err == nil {
		load = parseLoad(f)
		_ = f.Close()
	}
	return rss, load
}

func parseRSS(r io.Reader) *uint64 {
	s := bufio.NewScanner(io.LimitReader(r, 64<<10))
	for s.Scan() {
		v, ok := strings.CutPrefix(s.Text(), "VmRSS:")
		if !ok {
			continue
		}
		fields := strings.Fields(v)
		if len(fields) != 2 || fields[1] != "kB" {
			return nil
		}
		n, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil || n > math.MaxUint64/1024 {
			return nil
		}
		n *= 1024
		return &n
	}
	return nil
}

func parseLoad(r io.Reader) *float64 {
	data, err := io.ReadAll(io.LimitReader(r, 1025))
	if err != nil || len(data) > 1024 {
		return nil
	}
	f := strings.Fields(string(data))
	if len(f) != 5 {
		return nil
	}
	n, err := strconv.ParseFloat(f[0], 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n < 0 {
		return nil
	}
	return &n
}

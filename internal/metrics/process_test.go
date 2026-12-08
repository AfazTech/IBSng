package metrics

import (
	"errors"
	"io"
	"runtime"
	"strings"
	"testing"
)

func TestProcessMetrics(t *testing.T) {
	s := Process(-1)
	if s.UptimeMS != 0 || s.HeapBytes == 0 || s.RuntimeBytes < s.HeapBytes || s.Goroutines < 1 {
		t.Fatal(s)
	}
	s = Process(1234)
	if s.UptimeMS != 1234 {
		t.Fatal(s)
	}
	if runtime.GOOS != "linux" && (s.RSSBytes != nil || s.Load1 != nil) {
		t.Fatal("unavailable metrics fabricated")
	}
}

func TestLinuxMetricFixtures(t *testing.T) {
	open := func(path string) (io.ReadCloser, error) {
		switch path {
		case "/proc/self/status":
			return io.NopCloser(strings.NewReader("Name:\tfixture\nVmRSS:\t4096 kB\n")), nil
		case "/proc/loadavg":
			return io.NopCloser(strings.NewReader("1.25 0.80 0.60 1/100 12\n")), nil
		default:
			return nil, errors.New("unexpected path")
		}
	}
	rss, load := linuxProcess(open)
	if rss == nil || *rss != 4194304 || load == nil || *load != 1.25 {
		t.Fatal("incorrect units")
	}
	rss, load = linuxProcess(func(string) (io.ReadCloser, error) { return nil, errors.New("unavailable") })
	if rss != nil || load != nil {
		t.Fatal("fake values")
	}
	for _, s := range []string{"", "VmRSS: 4 MB", "VmRSS: nope kB", "VmRSS: 18446744073709551615 kB", "VmRSS: -1 kB", strings.Repeat("x", 70000)} {
		if parseRSS(strings.NewReader(s)) != nil {
			t.Fatal("accepted invalid RSS")
		}
	}
	for _, s := range []string{"", "1.2", "NaN 1 1 1/2 4", "+Inf 1 1 1/2 4", "-1 1 1 1/2 4", "foo 1 1 1/2 4", strings.Repeat("x", 1025)} {
		if parseLoad(strings.NewReader(s)) != nil {
			t.Fatal("accepted invalid load")
		}
	}
	if parseLoad(errorReader{}) != nil {
		t.Fatal("accepted read error")
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("read error") }

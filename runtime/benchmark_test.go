package runtimekit

import (
	"context"
	"testing"
	"time"
)

func TestParseMetrics(t *testing.T) {
	s, e := parseMetrics("4096 0.01 0.02\n", 5*time.Millisecond)
	if e != nil || s.PeakRSSKiB != 4096 || s.UserSeconds != 0.01 || s.SystemSeconds != 0.02 || s.WallMilliseconds != 5 {
		t.Fatal(s, e)
	}
	for _, bad := range []string{"", "0 0 0", "-1 0 0", "12 NaN 0", "12 0 +Inf", "12 0 -1", "12 0 0 extra"} {
		if _, e := parseMetrics(bad, time.Second); e == nil {
			t.Fatal(bad)
		}
	}
}
func TestBenchmarkMedian(t *testing.T) {
	r := summarize("python", []Sample{{PeakRSSKiB: 9, WallMilliseconds: 2}, {PeakRSSKiB: 1, WallMilliseconds: 3}, {PeakRSSKiB: 5, WallMilliseconds: 1}})
	if r.MedianRSSKiB != 5 || r.MedianWallMilliseconds != 2 || r.Samples[0].PeakRSSKiB != 9 {
		t.Fatal(r)
	}
}
func TestBenchmarkUnknown(t *testing.T) {
	if r := Benchmark(context.Background(), "unknown"); r.Status != "ERROR" || len(r.Samples) != 0 {
		t.Fatal(r)
	}
}

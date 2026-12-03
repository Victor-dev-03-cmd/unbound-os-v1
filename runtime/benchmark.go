package runtimekit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Sample measures a single trusted fixture. Peak RSS is not aggregate tree RAM.
type Sample struct {
	PeakRSSKiB       int64   `json:"peak_rss_kib"`
	UserSeconds      float64 `json:"user_seconds"`
	SystemSeconds    float64 `json:"system_seconds"`
	WallMilliseconds float64 `json:"wall_ms_including_time_wrapper"`
}

type BenchmarkResult struct {
	ID                     string   `json:"id"`
	Status                 string   `json:"status"`
	Samples                []Sample `json:"samples,omitempty"`
	MedianRSSKiB           int64    `json:"median_peak_rss_kib,omitempty"`
	MedianWallMilliseconds float64  `json:"median_wall_ms,omitempty"`
	Error                  string   `json:"error,omitempty"`
}

const timeTool = "/usr/bin/time"

func parseMetrics(data string, elapsed time.Duration) (Sample, error) {
	fields := strings.Fields(data)
	if len(fields) != 3 {
		return Sample{}, errors.New("invalid GNU time metrics")
	}
	rss, e1 := strconv.ParseInt(fields[0], 10, 64)
	user, e2 := strconv.ParseFloat(fields[1], 64)
	sys, e3 := strconv.ParseFloat(fields[2], 64)
	if e1 != nil || e2 != nil || e3 != nil || rss <= 0 || !(user >= 0 && user <= 60) || !(sys >= 0 && sys <= 60) || elapsed < 0 {
		return Sample{}, errors.New("invalid measurement values")
	}
	return Sample{rss, user, sys, float64(elapsed) / float64(time.Millisecond)}, nil
}

func summarize(id string, samples []Sample) BenchmarkResult {
	r := BenchmarkResult{ID: id, Status: "PASS", Samples: samples}
	rss := make([]int64, len(samples))
	wall := make([]float64, len(samples))
	for i, s := range samples {
		rss[i] = s.PeakRSSKiB
		wall[i] = s.WallMilliseconds
	}
	sort.Slice(rss, func(i, j int) bool { return rss[i] < rss[j] })
	sort.Float64s(wall)
	r.MedianRSSKiB = rss[len(rss)/2]
	r.MedianWallMilliseconds = wall[len(wall)/2]
	return r
}

// Benchmark runs three sequential fixed fixtures with a new working directory
// each time. Trusted tools only: this is not a sandbox or process tree limit.
func Benchmark(ctx context.Context, id string) BenchmarkResult {
	r := BenchmarkResult{ID: id, Status: "ERROR"}
	if _, ok := fixedFixture(id); !ok {
		r.Error = "unknown probe"
		return r
	}
	if info, err := os.Stat(timeTool); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		r.Error = "GNU time required at /usr/bin/time"
		return r
	}
	dir, err := os.MkdirTemp("", "unbound-metrics-")
	if err != nil {
		r.Error = err.Error()
		return r
	}
	defer os.RemoveAll(dir)
	var samples []Sample
	for i := 0; i < 3; i++ {
		path := filepath.Join(dir, fmt.Sprintf("sample-%d", i))
		start := time.Now()
		_, err := runFixture(ctx, id, path)
		elapsed := time.Since(start)
		if err != nil {
			if errors.Is(err, ErrMissing) {
				r.Status = "NOT FOUND"
			}
			r.Error = err.Error()
			return r
		}
		data, err := os.ReadFile(path)
		if err != nil || len(data) > 256 {
			r.Error = "measurement unavailable"
			return r
		}
		s, err := parseMetrics(string(data), elapsed)
		if err != nil {
			r.Error = err.Error()
			return r
		}
		samples = append(samples, s)
	}
	return summarize(id, samples)
}

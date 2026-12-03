package main

import (
	"context"
	"encoding/json"
	"os"
	"runtime"
	kit "unbound.local/runtime"
)

func main() {
	report := struct {
		OS          string                `json:"os"`
		Arch        string                `json:"arch"`
		LogicalCPUs int                   `json:"logical_cpus"`
		Results     []kit.BenchmarkResult `json:"results"`
	}{OS: runtime.GOOS, Arch: runtime.GOARCH, LogicalCPUs: runtime.NumCPU()}
	failed := false
	for _, id := range []string{"python", "quickjs", "tcc", "esbuild"} {
		r := kit.Benchmark(context.Background(), id)
		report.Results = append(report.Results, r)
		if r.Status != "PASS" {
			failed = true
		}
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if enc.Encode(report) != nil || failed {
		os.Exit(1)
	}
}

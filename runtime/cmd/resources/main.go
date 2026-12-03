package main

import (
	"encoding/json"
	"flag"
	"os"
	"runtime"
	kit "unbound.local/runtime"
)

func main() {
	budget := flag.Uint64("budget-mib", 128, "hypothetical trusted job budget, 1–512 MiB")
	flag.Parse()
	if flag.NArg() != 0 || *budget == 0 || *budget > kit.MaxJobKiB/1024 {
		os.Exit(2)
	}
	m, err := kit.ReadHostMemory()
	if err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	r := struct {
		OS          string         `json:"os"`
		Arch        string         `json:"arch"`
		LogicalCPUs int            `json:"logical_cpus"`
		Memory      kit.HostMemory `json:"host_memory"`
		ReserveKiB  uint64         `json:"reserve_kib"`
		BudgetKiB   uint64         `json:"requested_budget_kib"`
		Status      string         `json:"advisory_status"`
		Reason      string         `json:"reason,omitempty"`
	}{runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), m, kit.ReserveKiB, *budget * 1024, "ALLOW", ""}
	var a kit.Admission
	release, err := a.Acquire(r.BudgetKiB, func() (kit.HostMemory, error) { return m, nil })
	if err != nil {
		r.Status = "DENY"
		r.Reason = err.Error()
	} else {
		defer release()
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if enc.Encode(r) != nil || err != nil {
		os.Exit(1)
	}
}

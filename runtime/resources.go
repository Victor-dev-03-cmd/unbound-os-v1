package runtimekit

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
)

// HostMemory describes Linux /proc/meminfo, not a container's cgroup allowance.
type HostMemory struct {
	TotalKiB     uint64 `json:"total_kib"`
	AvailableKiB uint64 `json:"available_kib"`
	SwapTotalKiB uint64 `json:"swap_total_kib"`
	SwapFreeKiB  uint64 `json:"swap_free_kib"`
}

func parseHostMemory(r io.Reader) (HostMemory, error) {
	var m HostMemory
	fields := map[string]*uint64{"MemTotal:": &m.TotalKiB, "MemAvailable:": &m.AvailableKiB, "SwapTotal:": &m.SwapTotalKiB, "SwapFree:": &m.SwapFreeKiB}
	seen := map[string]bool{}
	s := bufio.NewScanner(io.LimitReader(r, 64*1024+1))
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) == 0 {
			continue
		}
		v, ok := fields[f[0]]
		if !ok {
			continue
		}
		if seen[f[0]] || len(f) != 3 || f[2] != "kB" {
			return HostMemory{}, errors.New("invalid memory field")
		}
		n, err := strconv.ParseUint(f[1], 10, 64)
		if err != nil {
			return HostMemory{}, errors.New("invalid memory value")
		}
		*v = n
		seen[f[0]] = true
	}
	if err := s.Err(); err != nil {
		return HostMemory{}, err
	}
	if len(seen) != len(fields) || !m.valid() {
		return HostMemory{}, errors.New("incomplete or inconsistent memory inventory")
	}
	return m, nil
}

func (m HostMemory) valid() bool {
	return m.TotalKiB > 0 && m.AvailableKiB <= m.TotalKiB && m.SwapFreeKiB <= m.SwapTotalKiB
}

func ReadHostMemory() (HostMemory, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return HostMemory{}, err
	}
	defer f.Close()
	return parseHostMemory(f)
}

const ReserveKiB uint64 = 512 * 1024
const MaxJobKiB uint64 = 512 * 1024

var ErrBusy = errors.New("another job is admitted")
var ErrBudget = errors.New("job budget outside policy")
var ErrHeadroom = errors.New("insufficient available host memory")

// Admission is a process-local, advisory gate. It does not enforce memory,
// reserve RAM, check cgroups, or make it safe to execute untrusted code.
// Only trusted callers may choose the requested budget. The zero value is usable.
type Admission struct {
	mu   sync.Mutex
	busy bool
}

// Acquire checks a fresh inventory while serialized with other admissions.
// A successful caller must defer release. Release is idempotent.
func (a *Admission) Acquire(budgetKiB uint64, read func() (HostMemory, error)) (release func(), err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if budgetKiB == 0 || budgetKiB > MaxJobKiB {
		return nil, ErrBudget
	}
	if a.busy {
		return nil, ErrBusy
	}
	if read == nil {
		return nil, errors.New("memory reader required")
	}
	m, err := read()
	if err != nil {
		return nil, err
	}
	if !m.valid() {
		return nil, errors.New("invalid memory inventory")
	}
	if m.AvailableKiB < ReserveKiB || budgetKiB > m.AvailableKiB-ReserveKiB {
		return nil, ErrHeadroom
	}
	a.busy = true
	var once sync.Once
	return func() { once.Do(func() { a.mu.Lock(); a.busy = false; a.mu.Unlock() }) }, nil
}

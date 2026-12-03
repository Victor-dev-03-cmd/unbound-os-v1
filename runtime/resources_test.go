package runtimekit

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const inventory = "MemTotal: 2097152 kB\nMemAvailable: 1048576 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB\n"

func TestHostMemory(t *testing.T) {
	m, err := parseHostMemory(strings.NewReader(inventory))
	if err != nil || m.TotalKiB != 2097152 || m.AvailableKiB != 1048576 {
		t.Fatal(m, err)
	}
	for _, bad := range []string{"", inventory + "MemTotal: 1 kB\n", strings.Replace(inventory, "1048576 kB", "9999999 kB", 1), strings.Replace(inventory, "1048576 kB", "1 MB", 1), strings.Replace(inventory, "SwapFree: 0 kB", "SwapFree: 1 kB", 1), strings.Replace(inventory, "1048576 kB", "-1 kB", 1)} {
		if _, err := parseHostMemory(strings.NewReader(bad)); err == nil {
			t.Fatal("invalid inventory accepted", bad)
		}
	}
}

func TestAdmissionPolicy(t *testing.T) {
	var a Admission
	read := func() (HostMemory, error) { return parseHostMemory(strings.NewReader(inventory)) }
	for _, b := range []uint64{0, MaxJobKiB + 1, ^uint64(0)} {
		if _, err := a.Acquire(b, read); !errors.Is(err, ErrBudget) {
			t.Fatal(err)
		}
	}
	low := func() (HostMemory, error) { return HostMemory{TotalKiB: 2097152, AvailableKiB: ReserveKiB}, nil }
	if _, err := a.Acquire(1, low); !errors.Is(err, ErrHeadroom) {
		t.Fatal(err)
	}
	fail := func() (HostMemory, error) { return HostMemory{}, errors.New("unavailable") }
	if _, err := a.Acquire(1, fail); err == nil {
		t.Fatal("missing inventory allowed")
	}
	release, err := a.Acquire(MaxJobKiB, read)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.Acquire(1, read); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	release()
	second, err := a.Acquire(1, read)
	if err != nil {
		t.Fatal(err)
	}
	release() // stale release must not release second admission
	if _, err = a.Acquire(1, read); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	second()
}

func TestAdmissionConcurrent(t *testing.T) {
	var a Admission
	var wg sync.WaitGroup
	var allowed atomic.Int32
	read := func() (HostMemory, error) { return parseHostMemory(strings.NewReader(inventory)) }
	releases := make(chan func(), 32)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := a.Acquire(1, read)
			if err == nil {
				allowed.Add(1)
				releases <- r
			} else if !errors.Is(err, ErrBusy) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	close(releases)
	if allowed.Load() != 1 {
		t.Fatal(allowed.Load())
	}
	for r := range releases {
		r()
	}
}

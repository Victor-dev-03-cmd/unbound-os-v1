package auth

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Engine, *time.Time) {
	t.Helper()
	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	e.now = func() time.Time { return now }
	return e, &now
}
func issue(t *testing.T, e *Engine) (string, string) {
	t.Helper()
	id, code, err := e.Issue()
	if err != nil {
		t.Fatal(err)
	}
	return id, code
}
func TestSingleUse(t *testing.T) {
	e, _ := fixture(t)
	id, code := issue(t, e)
	if len(id) != 32 || len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		t.Fatal("bad format")
	}
	if err := e.Verify(id, code); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(e.Verify(id, code), ErrInvalid) {
		t.Fatal("replay accepted")
	}
}
func TestExpiry(t *testing.T) {
	e, now := fixture(t)
	id, code := issue(t, e)
	*now = now.Add(lifetime)
	if !errors.Is(e.Verify(id, code), ErrInvalid) {
		t.Fatal("expired accepted")
	}
}
func TestAttemptLimit(t *testing.T) {
	e, _ := fixture(t)
	id, code := issue(t, e)
	for i := 0; i < maxAttempts; i++ {
		if !errors.Is(e.Verify(id, "invalid"), ErrInvalid) {
			t.Fatal("bad code accepted")
		}
	}
	if !errors.Is(e.Verify(id, code), ErrInvalid) {
		t.Fatal("locked challenge accepted")
	}
}
func TestCapacity(t *testing.T) {
	e, now := fixture(t)
	for i := 0; i < capacity; i++ {
		issue(t, e)
	}
	if _, _, err := e.Issue(); !errors.Is(err, ErrCapacity) {
		t.Fatal(err)
	}
	*now = now.Add(lifetime)
	issue(t, e)
}
func TestConcurrentReplay(t *testing.T) {
	e, _ := fixture(t)
	id, code := issue(t, e)
	var wg sync.WaitGroup
	var successes atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if e.Verify(id, code) == nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatal(successes.Load())
	}
}
func TestRestartAndUnknown(t *testing.T) {
	e, _ := fixture(t)
	id, code := issue(t, e)
	other, _ := fixture(t)
	if !errors.Is(other.Verify(id, code), ErrInvalid) || !errors.Is(e.Verify("unknown", code), ErrInvalid) {
		t.Fatal("unknown challenge accepted")
	}
}

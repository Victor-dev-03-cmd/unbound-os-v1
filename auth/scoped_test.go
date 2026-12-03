package auth

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func scopedFixture(t *testing.T) (*ScopedEngine, *time.Time) {
	t.Helper()
	e, err := NewScoped()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(100, 0)
	e.core.now = func() time.Time { return now }
	return e, &now
}
func TestScopeBinding(t *testing.T) {
	e, _ := scopedFixture(t)
	s := Scope{"user1", "session1", "login"}
	id, code, err := e.Issue(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, wrong := range []Scope{{"user2", "session1", "login"}, {"user1", "session2", "login"}, {"user1", "session1", "reset"}} {
		if !errors.Is(e.Verify(wrong, id, code), ErrInvalid) {
			t.Fatal("wrong scope accepted")
		}
	}
	if e.Verify(s, id, code) != nil || !errors.Is(e.Verify(s, id, code), ErrInvalid) {
		t.Fatal("single-use failure")
	}
}
func TestPrincipalLimit(t *testing.T) {
	e, now := scopedFixture(t)
	for i := 0; i < principalLimit; i++ {
		s := Scope{"user1", fmt.Sprintf("s%d", i), "login"}
		id, code, err := e.Issue(s)
		if err != nil || e.Verify(s, id, code) != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := e.Issue(Scope{"user1", "new", "reset"}); !errors.Is(err, ErrRateLimit) {
		t.Fatal(err)
	}
	if _, _, err := e.Issue(Scope{"user2", "new", "reset"}); err != nil {
		t.Fatal(err)
	}
	*now = now.Add(lifetime)
	if _, _, err := e.Issue(Scope{"user1", "new", "reset"}); err != nil {
		t.Fatal(err)
	}
}
func TestGlobalLimit(t *testing.T) {
	e, now := scopedFixture(t)
	for i := 0; i < globalLimit; i++ {
		if _, _, err := e.Issue(Scope{fmt.Sprintf("u%d", i), "s", "login"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := e.Issue(Scope{"extra", "s", "login"}); !errors.Is(err, ErrRateLimit) {
		t.Fatal(err)
	}
	*now = now.Add(lifetime)
	if _, _, err := e.Issue(Scope{"extra", "s", "login"}); err != nil {
		t.Fatal(err)
	}
	if len(e.records) != 1 {
		t.Fatal("expired records retained")
	}
}
func TestInvalidScope(t *testing.T) {
	e, _ := scopedFixture(t)
	for _, s := range []Scope{{"", "s", "login"}, {"u", "s", "unknown"}, {"u@x", "s", "login"}, {"u", "", "login"}} {
		if _, _, err := e.Issue(s); !errors.Is(err, ErrScope) {
			t.Fatal(err)
		}
	}
}
func TestScopedConcurrentIssue(t *testing.T) {
	e, _ := scopedFixture(t)
	var wg sync.WaitGroup
	var success atomic.Int32
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := e.Issue(Scope{"u", "s", "login"}); err == nil {
				success.Add(1)
			}
		}()
	}
	wg.Wait()
	if success.Load() != principalLimit {
		t.Fatal(success.Load())
	}
}
func TestScopedExpiryAndAttempts(t *testing.T) {
	e, now := scopedFixture(t)
	s := Scope{"u", "s", "login"}
	id, code, err := e.Issue(s)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxAttempts; i++ {
		if !errors.Is(e.Verify(s, id, "bad"), ErrInvalid) {
			t.Fatal("invalid accepted")
		}
	}
	if !errors.Is(e.Verify(s, id, code), ErrInvalid) {
		t.Fatal("locked accepted")
	}
	id, code, err = e.Issue(s)
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(lifetime)
	if !errors.Is(e.Verify(s, id, code), ErrInvalid) {
		t.Fatal("expired accepted")
	}
}

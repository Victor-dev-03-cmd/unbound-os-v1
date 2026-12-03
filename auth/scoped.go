package auth

import (
	"errors"
	"sync"
	"time"
)

const principalLimit = 3
const globalLimit = 24

var ErrRateLimit = errors.New("challenge issuance limit reached")
var ErrScope = errors.New("invalid challenge scope")

// Scope must be constructed from trusted application state, not raw request fields.
// IDs are opaque, canonical ASCII identifiers, not email addresses or passwords.
type Scope struct {
	Principal string
	Session   string
	Purpose   string
}

type issued struct {
	scope Scope
	until time.Time
}

// ScopedEngine is the recommended development integration surface. Its zero
// value is not usable. All state and issuance limits reset on process restart.
type ScopedEngine struct {
	mu      sync.Mutex
	core    *Engine
	records map[string]issued
}

func NewScoped() (*ScopedEngine, error) {
	core, err := New()
	if err != nil {
		return nil, err
	}
	return &ScopedEngine{core: core, records: make(map[string]issued)}, nil
}

func validID(v string) bool {
	if len(v) < 1 || len(v) > 64 {
		return false
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}
func validScope(s Scope) bool {
	return validID(s.Principal) && validID(s.Session) && (s.Purpose == "registration" || s.Purpose == "login" || s.Purpose == "reset")
}

// Issue permits at most three issues per principal and 24 overall in a rolling
// five-minute window. Consumed challenges still count against both budgets.
func (e *ScopedEngine) Issue(s Scope) (string, string, error) {
	if !validScope(s) {
		return "", "", ErrScope
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	now := e.core.now()
	count := 0
	for id, r := range e.records {
		if !now.Before(r.until) {
			delete(e.records, id)
			continue
		}
		if r.scope.Principal == s.Principal {
			count++
		}
	}
	if count >= principalLimit || len(e.records) >= globalLimit {
		return "", "", ErrRateLimit
	}
	id, code, err := e.core.Issue()
	if err != nil {
		return "", "", err
	}
	e.records[id] = issued{scope: s, until: e.core.now().Add(lifetime)}
	return id, code, nil
}

// Verify requires the exact original scope and delegates attempt and replay
// protection to the private engine. Wrong scope never consumes a valid attempt.
func (e *ScopedEngine) Verify(s Scope, id, code string) error {
	if !validScope(s) || len(id) != 32 {
		return ErrInvalid
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	r, ok := e.records[id]
	if !ok || r.scope != s || !e.core.now().Before(r.until) {
		return ErrInvalid
	}
	return e.core.Verify(id, code)
}

package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

const lifetime = 5 * time.Minute
const maxAttempts = 5
const capacity = 128

var ErrCapacity = errors.New("OTP capacity reached")
var ErrInvalid = errors.New("invalid or expired challenge")

type challenge struct {
	digest   [32]byte
	expires  time.Time
	attempts int
}

// Engine is process-local and intended only for synthetic development challenges.
// The zero value is not usable; initialize with New.
type Engine struct {
	mu      sync.Mutex
	key     [32]byte
	pending map[string]challenge
	now     func() time.Time
}

func New() (*Engine, error) {
	e := &Engine{pending: make(map[string]challenge), now: time.Now}
	if _, err := rand.Read(e.key[:]); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Engine) digest(id, code string) [32]byte {
	h := hmac.New(sha256.New, e.key[:])
	h.Write([]byte(id + ":" + code))
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}

// Issue returns a random challenge ID and a code for a trusted test delivery channel.
// The caller must bind the ID to its own user, session and purpose before integration.
func (e *Engine) Issue() (id, code string, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := e.now()
	for id, c := range e.pending {
		if !now.Before(c.expires) {
			delete(e.pending, id)
		}
	}
	if len(e.pending) >= capacity {
		return "", "", ErrCapacity
	}
	var raw [16]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", "", err
	}
	id = hex.EncodeToString(raw[:])
	if _, exists := e.pending[id]; exists {
		return "", "", errors.New("challenge ID collision")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", "", err
	}
	code = fmt.Sprintf("%06d", n.Int64())
	e.pending[id] = challenge{digest: e.digest(id, code), expires: now.Add(lifetime)}
	return id, code, nil
}

// Verify consumes successful challenges and locks out after five failed attempts.
func (e *Engine) Verify(id, code string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	c, ok := e.pending[id]
	if !ok {
		return ErrInvalid
	}
	if !e.now().Before(c.expires) || c.attempts >= maxAttempts {
		return ErrInvalid
	}
	valid := len(code) == 6
	for i := 0; valid && i < len(code); i++ {
		valid = code[i] >= '0' && code[i] <= '9'
	}
	if valid {
		d := e.digest(id, code)
		if hmac.Equal(c.digest[:], d[:]) {
			c.attempts = maxAttempts
			e.pending[id] = c
			return nil
		}
	}
	c.attempts++
	e.pending[id] = c
	return ErrInvalid
}

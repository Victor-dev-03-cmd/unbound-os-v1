package main

import (
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTokenFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "token")
	tok := strings.Repeat("ab", 32)
	if err := os.WriteFile(p, []byte(tok), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := loadToken(p); err != nil || got != tok {
		t.Fatal("valid token rejected", err)
	}
	if err := os.Chmod(p, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadToken(p); err == nil {
		t.Fatal("public token accepted")
	}
	if err := os.Chmod(p, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(p, link); err != nil {
		t.Fatal(err)
	}
	if _, err := loadToken(link); err == nil {
		t.Fatal("symlink accepted")
	}
	for _, bad := range []string{tok + "\n", strings.Repeat("z", 64), ""} {
		if err := os.WriteFile(p, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadToken(p); err == nil {
			t.Fatal("invalid token accepted")
		}
	}
}
func TestAccessAndClear(t *testing.T) {
	b := &inbox{}
	b.add(message{Data: "test"})
	h := api(b, "127.0.0.1:7072", "test-token")
	for _, v := range []struct {
		method, token, confirm string
		status, count          int
	}{
		{"GET", "", "", 401, 1}, {"GET", "wrong", "", 401, 1}, {"GET", "test-token", "", 200, 1},
		{"DELETE", "", "clear-all", 401, 1}, {"DELETE", "test-token", "", 400, 1}, {"DELETE", "test-token", "clear-all", 204, 0},
	} {
		r := httptest.NewRequest(v.method, "http://127.0.0.1:7072/api/v1/inbox", nil)
		r.Header.Set("Authorization", "Bearer "+v.token)
		r.Header.Set("X-Unbound-Confirm", v.confirm)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != v.status || len(b.snapshot()) != v.count {
			t.Fatal(v, w.Code, len(b.snapshot()))
		}
	}
}
func TestPersistentClear(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mail")
	b, closeStore, err := openPersistent(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !b.add(message{Data: "test"}) {
		closeStore()
		t.Fatal("insert failed")
	}
	if err = b.clear(); err != nil {
		closeStore()
		t.Fatal(err)
	}
	closeStore()
	b, closeStore, err = openPersistent(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer closeStore()
	if len(b.snapshot()) != 0 || !b.add(message{Data: "new"}) {
		t.Fatal("clear not persisted")
	}
}
func TestClearFailure(t *testing.T) {
	b := &inbox{erase: func() error { return errors.New("disk error") }}
	b.add(message{Data: "test"})
	if err := b.clear(); err == nil || len(b.snapshot()) != 1 {
		t.Fatal("failed erase lost memory data")
	}
}

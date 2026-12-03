package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPersistence(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "base")
	var out bytes.Buffer
	call := func(args ...string) error { return run(append([]string{"--data-dir", dir}, args...), &out) }
	if err := call("init"); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Science Lab", "தமிழ்", "x'); DROP TABLE projects;--"} {
		if err := call("add", n); err != nil {
			t.Fatal(err)
		}
	}
	if err := call("add", "Science Lab"); err == nil {
		t.Fatal("duplicate accepted")
	}
	for _, n := range []string{"", " padded", "bad\x00name", strings.Repeat("a", 101)} {
		if err := call("add", n); err == nil {
			t.Fatal("invalid name accepted")
		}
	}
	out.Reset()
	if err := call("list"); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"Science Lab", "தமிழ்", "DROP TABLE projects"} {
		if !strings.Contains(out.String(), n) {
			t.Fatal(out.String())
		}
	}
	for path, mode := range map[string]os.FileMode{dir: 0700, filepath.Join(dir, "base.db"): 0600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Fatal(info.Mode())
		}
	}
}
func TestRejectUnsafePaths(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "base")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := openStore(dir); err == nil {
		t.Fatal("accepted public directory")
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "outside"), filepath.Join(dir, "base.db")); err != nil {
		t.Fatal(err)
	}
	if _, err := openStore(dir); err == nil {
		t.Fatal("accepted symlink")
	}
}
func TestRejectFutureSchema(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "base")
	s, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.exec("PRAGMA user_version=99;"); err != nil {
		t.Fatal(err)
	}
	s.close()
	if _, err := openStore(dir); err == nil {
		t.Fatal("accepted future schema")
	}
}

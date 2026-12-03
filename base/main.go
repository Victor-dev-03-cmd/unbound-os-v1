package main

/*
#cgo pkg-config: sqlite3
#include <sqlite3.h>
#include <stdlib.h>
static int bind_text(sqlite3_stmt *s, int i, const char *v) {
    return sqlite3_bind_text(s, i, v, -1, SQLITE_TRANSIENT);
}
*/
import "C"

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

type store struct{ db *C.sqlite3 }

type project struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func privatePath(dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", errors.New("data directory must be absolute")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode().Perm() != 0700 {
		return "", errors.New("data directory must be a real directory with mode 0700")
	}
	path := filepath.Join(dir, "base.db")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		if err = f.Close(); err != nil {
			return "", err
		}
	} else if !os.IsExist(err) {
		return "", err
	}
	info, err = os.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0600 {
		return "", errors.New("database must be a regular file with mode 0600")
	}
	return path, nil
}

func (s *store) close()     { C.sqlite3_close(s.db) }
func (s *store) err() error { return errors.New(C.GoString(C.sqlite3_errmsg(s.db))) }
func (s *store) exec(sql string) error {
	q := C.CString(sql)
	defer C.free(unsafe.Pointer(q))
	if C.sqlite3_exec(s.db, q, nil, nil, nil) != C.SQLITE_OK {
		return s.err()
	}
	return nil
}
func (s *store) prepare(sql string) (*C.sqlite3_stmt, error) {
	q := C.CString(sql)
	defer C.free(unsafe.Pointer(q))
	var stmt *C.sqlite3_stmt
	if C.sqlite3_prepare_v2(s.db, q, -1, &stmt, nil) != C.SQLITE_OK {
		return nil, s.err()
	}
	return stmt, nil
}
func openStore(dir string) (*store, error) {
	path, err := privatePath(dir)
	if err != nil {
		return nil, err
	}
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	s := &store{}
	if C.sqlite3_open_v2(p, &s.db, C.SQLITE_OPEN_READWRITE|C.SQLITE_OPEN_NOFOLLOW, nil) != C.SQLITE_OK {
		err := s.err()
		s.close()
		return nil, err
	}
	if err := s.migrate(); err != nil {
		s.close()
		return nil, err
	}
	return s, nil
}
func (s *store) migrate() error {
	if err := s.exec("PRAGMA busy_timeout=2000; PRAGMA trusted_schema=OFF; BEGIN IMMEDIATE;"); err != nil {
		return err
	}
	defer s.exec("ROLLBACK;")
	stmt, err := s.prepare("PRAGMA user_version;")
	if err != nil {
		return err
	}
	if C.sqlite3_step(stmt) != C.SQLITE_ROW {
		C.sqlite3_finalize(stmt)
		return s.err()
	}
	version := int(C.sqlite3_column_int(stmt, 0))
	C.sqlite3_finalize(stmt)
	switch version {
	case 0:
		if err := s.exec("CREATE TABLE projects (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE CHECK(length(name) BETWEEN 1 AND 100)); PRAGMA user_version=1;"); err != nil {
			return err
		}
	case 1:
	default:
		return fmt.Errorf("unsupported database schema version %d", version)
	}
	return s.exec("COMMIT;")
}
func (s *store) add(name string) error {
	if !utf8.ValidString(name) || strings.TrimSpace(name) != name || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return errors.New("name must be 1–100 characters without surrounding whitespace or control characters")
	}
	stmt, err := s.prepare("INSERT INTO projects(name) VALUES (?1);")
	if err != nil {
		return err
	}
	defer C.sqlite3_finalize(stmt)
	v := C.CString(name)
	defer C.free(unsafe.Pointer(v))
	if C.bind_text(stmt, 1, v) != C.SQLITE_OK {
		return s.err()
	}
	if C.sqlite3_step(stmt) != C.SQLITE_DONE {
		return s.err()
	}
	return nil
}
func (s *store) list() ([]project, error) {
	stmt, err := s.prepare("SELECT id, name FROM projects ORDER BY id;")
	if err != nil {
		return nil, err
	}
	defer C.sqlite3_finalize(stmt)
	rows := make([]project, 0)
	for {
		switch C.sqlite3_step(stmt) {
		case C.SQLITE_ROW:
			rows = append(rows, project{int64(C.sqlite3_column_int64(stmt, 0)), C.GoString((*C.char)(unsafe.Pointer(C.sqlite3_column_text(stmt, 1))))})
		case C.SQLITE_DONE:
			return rows, nil
		default:
			return nil, s.err()
		}
	}
}
func defaultDir() (string, error) {
	if p := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(p) {
		return filepath.Join(p, "unbound", "base"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "unbound", "base"), nil
}
func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("unbound-base", flag.ContinueOnError)
	fs.SetOutput(out)
	dir := fs.String("data-dir", "", "absolute private data directory (default: XDG data directory)")
	fs.Usage = func() {
		fmt.Fprintln(out, "Usage: unbound-base [--data-dir PATH] init | add NAME | list")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	a := fs.Args()
	if len(a) == 0 || (a[0] == "add" && len(a) != 2) || ((a[0] == "init" || a[0] == "list") && len(a) != 1) || (a[0] != "init" && a[0] != "add" && a[0] != "list") {
		fs.Usage()
		return errors.New("invalid command")
	}
	if *dir == "" {
		d, err := defaultDir()
		if err != nil {
			return err
		}
		*dir = d
	}
	s, err := openStore(*dir)
	if err != nil {
		return err
	}
	defer s.close()
	switch a[0] {
	case "init":
		_, err = fmt.Fprintln(out, "UNBOUND Base schema 1 ready")
	case "add":
		if err = s.add(a[1]); err == nil {
			_, err = fmt.Fprintln(out, "Project saved")
		}
	case "list":
		var rows []project
		rows, err = s.list()
		if err == nil {
			err = json.NewEncoder(out).Encode(rows)
		}
	}
	return err
}
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "UNBOUND Base:", err)
		os.Exit(1)
	}
}

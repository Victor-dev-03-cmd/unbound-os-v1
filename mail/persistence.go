//go:build linux && cgo

package main

/*
#cgo pkg-config: sqlite3
#include <sqlite3.h>
#include <stdlib.h>
static int bind_bytes(sqlite3_stmt *s, int i, const char *p, int n) {
    return sqlite3_bind_blob(s, i, p, n, SQLITE_TRANSIENT);
}
*/
import "C"

import (
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "syscall"
 "unsafe"
)

type storage struct {
 db *C.sqlite3
 file *os.File
}
func (s *storage) close() {
 if s.db != nil { C.sqlite3_close(s.db) }
 s.file.Close()
}
func (s *storage) err() error { return errors.New(C.GoString(C.sqlite3_errmsg(s.db))) }
func (s *storage) exec(sql string) error {
 q:=C.CString(sql); defer C.free(unsafe.Pointer(q))
 if C.sqlite3_exec(s.db,q,nil,nil,nil)!=C.SQLITE_OK { return s.err() }; return nil
}
func (s *storage) prepare(sql string) (*C.sqlite3_stmt,error) {
 q:=C.CString(sql); defer C.free(unsafe.Pointer(q))
 var stmt *C.sqlite3_stmt
 if C.sqlite3_prepare_v2(s.db,q,-1,&stmt,nil)!=C.SQLITE_OK { return nil,s.err() }; return stmt,nil
}
func (s *storage) insert(m message) error {
 stmt,e:=s.prepare("INSERT INTO messages(sender,recipient,body) VALUES (?1,?2,?3)"); if e!=nil { return e }; defer C.sqlite3_finalize(stmt)
 for i,v:=range []string{m.From,m.To,m.Data} {
  p:=C.CString(v)
  rc:=C.bind_bytes(stmt,C.int(i+1),p,C.int(len(v)))
  C.free(unsafe.Pointer(p))
  if rc!=C.SQLITE_OK { return s.err() }
 }
 if C.sqlite3_step(stmt)!=C.SQLITE_DONE { return s.err() }; return nil
}
func (s *storage) load() ([]message,error) {
 stmt,e:=s.prepare("SELECT sender,recipient,body FROM messages ORDER BY id LIMIT 17"); if e!=nil { return nil,e }; defer C.sqlite3_finalize(stmt)
 rows:=make([]message,0)
 for {
  switch C.sqlite3_step(stmt) {
  case C.SQLITE_DONE: return rows,nil
  case C.SQLITE_ROW:
   if len(rows)>=maxInbox { return nil,errors.New("stored inbox exceeds capacity") }
   var values [3]string
   for i,limit:=range []int{254,254,maxMessage} {
    n:=C.sqlite3_column_bytes(stmt,C.int(i)); if n<0 || int(n)>limit { return nil,errors.New("stored message exceeds limit") }
    values[i]=string(C.GoBytes(C.sqlite3_column_blob(stmt,C.int(i)),n))
   }
   rows=append(rows,message{values[0],values[1],values[2]})
  default: return nil,s.err()
  }
 }
}
func openPersistent(dir string) (*inbox,func(),error) {
 if !filepath.IsAbs(dir) { return nil,nil,errors.New("data directory must be absolute") }
 if e:=os.MkdirAll(dir,0700); e!=nil { return nil,nil,e }
 info,e:=os.Lstat(dir); if e!=nil { return nil,nil,e }
 if !info.IsDir() || info.Mode().Perm()!=0700 { return nil,nil,errors.New("data directory must have mode 0700 and not be a symlink") }
 path:=filepath.Join(dir,"inbox.db")
 f,e:=os.OpenFile(path,os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0600); if e!=nil { return nil,nil,e }
 s:=&storage{file:f}
 fail:=func(e error)(*inbox,func(),error){s.close(); return nil,nil,e}
 info,e=f.Stat(); if e!=nil { return fail(e) }
 if !info.Mode().IsRegular() || info.Mode().Perm()!=0600 { return fail(errors.New("database must be a regular file with mode 0600")) }
 if e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB); e!=nil { return fail(fmt.Errorf("inbox already in use or locking unavailable: %w",e)) }
 p:=C.CString(path); defer C.free(unsafe.Pointer(p))
 if C.sqlite3_open_v2(p,&s.db,C.SQLITE_OPEN_READWRITE|C.SQLITE_OPEN_NOFOLLOW,nil)!=C.SQLITE_OK { return fail(errors.New("cannot open inbox database")) }
 if e=s.exec("PRAGMA busy_timeout=2000; PRAGMA trusted_schema=OFF; PRAGMA synchronous=FULL; BEGIN IMMEDIATE;"); e!=nil { return fail(e) }
 stmt,e:=s.prepare("PRAGMA user_version"); if e!=nil { return fail(e) }
 if C.sqlite3_step(stmt)!=C.SQLITE_ROW { C.sqlite3_finalize(stmt); return fail(s.err()) }
 v:=C.sqlite3_column_int(stmt,0); C.sqlite3_finalize(stmt)
 switch v {
 case 0:
  if e=s.exec("CREATE TABLE messages (id INTEGER PRIMARY KEY, sender BLOB NOT NULL CHECK(length(sender)<=254), recipient BLOB NOT NULL CHECK(length(recipient)<=254), body BLOB NOT NULL CHECK(length(body)<=65536)); PRAGMA user_version=1;"); e!=nil { return fail(e) }
 case 1:
 default: return fail(fmt.Errorf("unsupported inbox schema %d",v))
 }
 if e=s.exec("COMMIT;"); e!=nil { return fail(e) }
 rows,e:=s.load(); if e!=nil { return fail(e) }
 return &inbox{messages:rows,persist:s.insert,erase:func() error { return s.exec("DELETE FROM messages;") }},s.close,nil
}

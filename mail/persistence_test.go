package main

import (
 "errors"
 "os"
 "path/filepath"
 "testing"
)

func TestPersistentRestart(t *testing.T) {
 dir:=filepath.Join(t.TempDir(),"mail")
 b,closeStore,e:=openPersistent(dir); if e!=nil {t.Fatal(e)}
 if _,_,e:=openPersistent(dir); e==nil {t.Fatal("second writer accepted")}
 m:=message{"dev@local.test","student@local.test","Subject: test\r\n\r\nதமிழ்\r\n"}
 if !b.add(m) {t.Fatal("insert failed")}; closeStore()
 b,closeStore,e=openPersistent(dir); if e!=nil {t.Fatal(e)}; defer closeStore()
 rows:=b.snapshot(); if len(rows)!=1 || rows[0]!=m {t.Fatal(rows)}
 for i:=1;i<maxInbox;i++ {if !b.add(m) {t.Fatal("early capacity")}}
 if b.add(m) {t.Fatal("overflow")}
 info,e:=os.Stat(filepath.Join(dir,"inbox.db")); if e!=nil || info.Mode().Perm()!=0600 {t.Fatal("unsafe DB permissions",e)}
}
func TestStorageFailure(t *testing.T) {
 b:=&inbox{persist:func(message)error{return errors.New("disk error")}}
 if b.add(message{}) || len(b.snapshot())!=0 {t.Fatal("failed write acknowledged")}
}
func TestUnsafeInboxPath(t *testing.T) {
 dir:=filepath.Join(t.TempDir(),"mail")
 if e:=os.Mkdir(dir,0755); e!=nil {t.Fatal(e)}
 if _,_,e:=openPersistent(dir); e==nil {t.Fatal("accepted public directory")}
 if e:=os.Chmod(dir,0700); e!=nil {t.Fatal(e)}
 if e:=os.Symlink(filepath.Join(dir,"missing"),filepath.Join(dir,"inbox.db")); e!=nil {t.Fatal(e)}
 if _,_,e:=openPersistent(dir); e==nil {t.Fatal("accepted symlink")}
}

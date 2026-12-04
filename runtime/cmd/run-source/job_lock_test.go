package main

import (
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
)

func TestJobLock(t *testing.T) {
 if dir:=os.Getenv("UNBOUND_LOCK_TEST_CHILD");dir!="" {
  release,err:=lockInDirectory(dir,uint32(os.Geteuid()))
  if err==nil {release();t.Fatal("child acquired held lock")}
  if !strings.Contains(err.Error(),"another UNBOUND") {t.Fatal(err)}
  return
 }
 dir:=t.TempDir()
 if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 release,err:=lockInDirectory(dir,uint32(os.Geteuid()))
 if err!=nil {t.Fatal(err)}
 cmd:=exec.Command(os.Args[0],"-test.run=^TestJobLock$")
 cmd.Env=append(os.Environ(),"UNBOUND_LOCK_TEST_CHILD="+dir)
 out,err:=cmd.CombinedOutput()
 release()
 if err!=nil {t.Fatalf("child contention: %v %s",err,out)}
 again,err:=lockInDirectory(dir,uint32(os.Geteuid()))
 if err!=nil{t.Fatal(err)}
 again()
 if _,err:=os.Stat(filepath.Join(dir,"unbound-source.lock"));err!=nil{t.Fatal(err)}
}
func TestJobLockRejectsUnsafePaths(t *testing.T) {
 dir:=t.TempDir(); uid:=uint32(os.Geteuid())
 if err:=os.Chmod(dir,0755);err!=nil{t.Fatal(err)}
 if release,err:=lockInDirectory(dir,uid);err==nil{release();t.Fatal("public directory accepted")}
 if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 target:=filepath.Join(dir,"sentinel")
 if err:=os.WriteFile(target,[]byte("unchanged"),0600);err!=nil{t.Fatal(err)}
 lock:=filepath.Join(dir,"unbound-source.lock")
 if err:=os.Symlink(target,lock);err!=nil{t.Fatal(err)}
 if release,err:=lockInDirectory(dir,uid);err==nil{release();t.Fatal("symlink accepted")}
 b,err:=os.ReadFile(target);if err!=nil||string(b)!="unchanged"{t.Fatal("sentinel modified")}
 if err:=os.Remove(lock);err!=nil{t.Fatal(err)}
 if err:=os.Link(target,lock);err!=nil{t.Fatal(err)}
 if release,err:=lockInDirectory(dir,uid);err==nil{release();t.Fatal("hardlink accepted")}
}

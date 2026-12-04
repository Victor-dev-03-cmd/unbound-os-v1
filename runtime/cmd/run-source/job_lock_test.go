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

func TestPendingJobRecord(t *testing.T) {
 const unit="unbound-source-0123456789abcdef0123456789abcdef.service"
 if dir:=os.Getenv("UNBOUND_PENDING_TEST_CHILD");dir!="" {
  lease,err:=openJobLease(dir,uint32(os.Geteuid()));if err!=nil{t.Fatal(err)}
  if err=lease.mark(unit);err!=nil{t.Fatal(err)}
  os.Exit(0) // Simulate supervisor exit without cleanup or deferred close.
 }
 dir:=t.TempDir();uid:=uint32(os.Geteuid())
 if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 cmd:=exec.Command(os.Args[0],"-test.run=^TestPendingJobRecord$")
 cmd.Env=append(os.Environ(),"UNBOUND_PENDING_TEST_CHILD="+dir)
 if out,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("child: %v %s",err,out)}
 if lease,err:=openJobLease(dir,uid);err==nil{lease.close();t.Fatal("unresolved job admitted")}else if !strings.Contains(err.Error(),"unresolved pending record"){t.Fatal(err)}
 b,err:=os.ReadFile(filepath.Join(dir,"unbound-source.lock"));if err!=nil||string(b)!=unit+"\n"{t.Fatal(string(b),err)}
}
func TestPendingJobClear(t *testing.T) {
 dir:=t.TempDir();uid:=uint32(os.Geteuid())
 if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 lease,err:=openJobLease(dir,uid);if err!=nil{t.Fatal(err)}
 defer lease.close()
 if err=lease.mark("invalid");err==nil{t.Fatal("invalid unit accepted")}
 if err=lease.mark("unbound-source-0123456789abcdef0123456789abcdef.service");err!=nil{t.Fatal(err)}
 if err=lease.mark("unbound-source-0123456789abcdef0123456789abcdef.service");err==nil{t.Fatal("pending record overwritten")}
 if err=lease.clear();err!=nil{t.Fatal(err)}
 lease.close()
 next,err:=openJobLease(dir,uid);if err!=nil{t.Fatal(err)};next.close()
}

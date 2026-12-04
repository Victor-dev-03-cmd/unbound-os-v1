package main

import (
 "errors"
 "os"
 "path/filepath"
 "slices"
 "testing"
)

func TestPendingInspectClear(t *testing.T) {
 dir:=t.TempDir();if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 uid:=uint32(os.Geteuid())
 query:=func(...string)(string,error){t.Fatal("unexpected query");return "",nil}
 if r:=inspectPending(dir,uid,query);r.Status!="CLEAR"{t.Fatal(r)}
 if _,err:=os.Stat(filepath.Join(dir,"unbound-source.lock"));!os.IsNotExist(err){t.Fatal("inspection created file",err)}
 lease,err:=openJobLease(dir,uid);if err!=nil{t.Fatal(err)}
 if r:=inspectPending(dir,uid,query);r.Status!="BLOCKED"{t.Fatal(r)}
 lease.close()
 if r:=inspectPending(dir,uid,query);r.Status!="CLEAR"{t.Fatal(r)}
}
func TestPendingInspectRetainsRecord(t *testing.T) {
 dir:=t.TempDir();if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 uid:=uint32(os.Geteuid());unit:="unbound-source-0123456789abcdef0123456789abcdef.service"
 lease,err:=openJobLease(dir,uid);if err!=nil{t.Fatal(err)}
 if err=lease.mark(unit);err!=nil{t.Fatal(err)};lease.close()
 for _,tc:=range []struct{state string;err error;inactive bool}{
  {"LoadState=loaded\nActiveState=active\nMainPID=12\nControlPID=0\n",nil,false},
  {"LoadState=loaded\nActiveState=inactive\nMainPID=0\nControlPID=0\n",nil,true},
  {"LoadState=not-found\nActiveState=inactive\nMainPID=0\nControlPID=0\n",errors.New("query failed"),false},
 }{
  r:=inspectPending(dir,uid,func(args ...string)(string,error){
   if !slices.Equal(args,[]string{"show","--property=LoadState","--property=ActiveState","--property=MainPID","--property=ControlPID",unit}){t.Fatal(args)}
   return tc.state,tc.err
  })
  if r.Status!="PENDING"||r.Unit!=unit||r.ServiceInactive!=tc.inactive{t.Fatal(r)}
  if next,err:=openJobLease(dir,uid);err==nil{next.close();t.Fatal("inspection unlocked pending job")}
 }
 b,err:=os.ReadFile(filepath.Join(dir,"unbound-source.lock"));if err!=nil||string(b)!=unit+"\n"{t.Fatal(string(b),err)}
}
func TestPendingInspectRejectsMalformed(t *testing.T) {
 dir:=t.TempDir();if err:=os.Chmod(dir,0700);err!=nil{t.Fatal(err)}
 uid:=uint32(os.Geteuid());path:=filepath.Join(dir,"unbound-source.lock")
 for _,bad:=range []string{"--help\n", "unbound-source-0123456789abcdef0123456789abcdef.serviceX"} {
  if err:=os.WriteFile(path,[]byte(bad),0600);err!=nil{t.Fatal(err)}
  r:=inspectPending(dir,uid,func(...string)(string,error){t.Fatal("malformed record queried");return "",nil})
  if r.Status!="BLOCKED"{t.Fatal(r)}
  b,err:=os.ReadFile(path);if err!=nil||string(b)!=bad{t.Fatal("record changed",err)}
 }
}

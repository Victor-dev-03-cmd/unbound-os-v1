package main

import (
 "os"
 "path/filepath"
 "slices"
 "strings"
 "testing"
)

func TestLifecycleArgs(t *testing.T) {
 ids:=[]string{"a","b","c","d","e","f"}
 cpu:=lifecycleArgs("/tmp/sentinel",ids,"")
 if !slices.Contains(cpu,"--property=CPUQuota=25%") || !strings.Contains(cpu[slices.Index(cpu,"-c")+1],"nr_throttled") {t.Fatal(cpu)}
 timeout:=lifecycleArgs("/tmp/sentinel",ids,"unbound-test.service")
 for _,v:=range []string{"--unit=unbound-test.service","--property=RuntimeMaxSec=3s","--property=TimeoutStopSec=1s","--property=KillMode=control-group","--unshare-net"}{if !slices.Contains(timeout,v){t.Fatal(v)}}
 if slices.Contains(timeout,"--collect") || !strings.Contains(timeout[slices.Index(timeout,"-c")+1],"TIMEOUT_READY") {t.Fatal(timeout)}
}
func TestCleanupVerification(t *testing.T) {
 unit:="unbound-test.service"
 if p,ok:=cleanupPath("TIMEOUT_READY /user.slice/test/"+unit,unit);!ok||p!="/sys/fs/cgroup/user.slice/test/"+unit+"/cgroup.events" {t.Fatal(p,ok)}
 for _,s:=range []string{"", "TIMEOUT_READY /system.slice/"+unit,"TIMEOUT_READY /user.slice/../"+unit,"TIMEOUT_READY /user.slice/other.service"}{if _,ok:=cleanupPath(s,unit);ok{t.Fatal(s)}}
 p:=filepath.Join(t.TempDir(),"cgroup.events");if !emptyGroup(p){t.Fatal("absent group")};if err:=os.WriteFile(p,[]byte("populated 1\n"),0600);err!=nil{t.Fatal(err)};if emptyGroup(p){t.Fatal("populated group accepted")};if err:=os.WriteFile(p,[]byte("populated 0\n"),0600);err!=nil{t.Fatal(err)};if !emptyGroup(p){t.Fatal("empty group rejected")}
 if r:=lifecycleChecks(nil);len(r)!=2||r[0].Status!="BLOCKED"||r[1].Status!="BLOCKED"{t.Fatal(r)}
}

package main

import (
 "slices"
 "strings"
 "testing"
 "time"
)

func TestGoAdapter(t *testing.T) {
 if goBudgetKiB()!=512*1024 || goTimeout()!=52*time.Second {t.Fatal("budget")}
 a:=[]string{"--property=MemoryMax=128M","--property=RuntimeMaxSec=5s","--property=LimitFSIZE=8M","8388608","--unshare-net","--property=TasksMax=32"}
 goLimits(a)
 for _,v:=range []string{"--property=MemoryMax=512M","--property=RuntimeMaxSec=45s","--property=LimitFSIZE=32M","134217728","--unshare-net","--property=TasksMax=32"}{if !slices.Contains(a,v){t.Fatal(v)}}
 for _,v:=range []string{"GOENV='off'","GOTOOLCHAIN='local'","GOPROXY='off'","CGO_ENABLED='0'","GOMAXPROCS='1'","GOTELEMETRY='off'","'-p=1'","if result.returncode != 0: sys.exit(1)","os.execv('/tmp/program'"}{if !strings.Contains(goVerifier,v){t.Fatal(v)}}
 if tool:=goTool();tool!="/usr/local/go/bin/go"&&tool!="/usr/bin/go"&&brewGoRoot(tool)==""{t.Fatal(tool)}
}

func TestBrewGoMount(t *testing.T) {
 root:="/home/linuxbrew/.linuxbrew/Cellar/go/1.27.1/libexec"
 tool:=root+"/bin/go"
 args:=[]string{"--unshare-net","--remount-ro","/","--clearenv"}
 got,guest:=goGuestArgs(slices.Clone(args),tool)
 want:=[]string{"--unshare-net","--ro-bind",root,"/opt/unbound-go","--remount-ro","/","--clearenv"}
 if guest!="/opt/unbound-go/bin/go" || !slices.Equal(got,want) {t.Fatal(got,guest)}
 for _,bad:=range []string{"/home/user/go/bin/go",brewGoBin,root+"/../libexec/bin/go","/home/linuxbrew/.linuxbrew/Cellar/go/evil/libexec/bin/go",root+"/bin/go/other"} {
  if brewGoRoot(bad)!="" {t.Fatal(bad)}
  if got,guest:=goGuestArgs(slices.Clone(args),bad);guest!="" || !slices.Equal(got,args) {t.Fatal(got,guest)}
 }
 if got,guest:=goGuestArgs(slices.Clone(args),"/usr/bin/go");guest!="/usr/bin/go" || !slices.Equal(got,args) {t.Fatal(got,guest)}
 if _,guest:=goGuestArgs(nil,tool);guest!="" {t.Fatal("missing remount anchor accepted")}
}

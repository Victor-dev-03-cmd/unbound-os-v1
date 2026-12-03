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
 if tool:=goTool();tool!="/usr/local/go/bin/go"&&tool!="/usr/bin/go"{t.Fatal(tool)}
}

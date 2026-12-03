package main

import (
 "slices"
 "strings"
 "testing"
 "time"
)

func TestJavaAdapter(t *testing.T) {
 if javaBudgetKiB()!=256*1024 || javaTimeout()!=22*time.Second {t.Fatal("budget")}
 args:=[]string{"--property=MemoryMax=128M","--property=RuntimeMaxSec=5s","8388608","--property=TasksMax=32","--unshare-net","--remount-ro","/"}
 javaLimits(args)
 for _,v:=range []string{"--property=MemoryMax=256M","--property=RuntimeMaxSec=15s","33554432","--property=TasksMax=32","--unshare-net"}{if !slices.Contains(args,v){t.Fatal(v)}}
 for _,tool:=range []string{java21,java17} {
  cfg:=javaConfig(tool)
  got,guest:=javaGuestArgs(slices.Clone(args),tool)
  i:=slices.Index(got,"--remount-ro")
  if guest!=tool || i<3 || !slices.Equal(got[i-3:i],[]string{"--ro-bind",cfg,cfg}) {t.Fatal(got,guest)}
 }
 for _,bad:=range []string{"/usr/bin/javac","/home/user/javac",java21+"/../javac"} {
  got,guest:=javaGuestArgs(slices.Clone(args),bad)
  if guest!="" || !slices.Equal(got,args) {t.Fatal(got,guest)}
 }
 if _,guest:=javaGuestArgs(nil,java21);guest!="" {t.Fatal("missing anchor")}
 if tool:=javaTool();tool!=java21&&tool!=java17{t.Fatal(tool)}
 for _,v:=range []string{"-Xmx96m","-XX:ActiveProcessorCount=1","-XX:+UseSerialGC","-XX:+DisableAttachMechanism","'-proc:none'","'/source/Main.java'","if result.returncode != 0: sys.exit(1)","os.execv(java"}{if !strings.Contains(javaVerifier,v){t.Fatal(v)}}
}

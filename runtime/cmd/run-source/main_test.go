package main

import (
 "context"
 "slices"
 "strings"
 "testing"
)
func TestSourceLimit(t *testing.T){for _,s:=range []string{"", "\x00", "\xff",strings.Repeat("x",sourceLimit+1)}{if _,e:=readSource(strings.NewReader(s));e==nil{t.Fatal("invalid source accepted")}};if b,e:=readSource(strings.NewReader(strings.Repeat("x",sourceLimit)));e!=nil||len(b)!=sourceLimit{t.Fatal(e)}}
func TestRunnerArguments(t *testing.T){a:=arguments("test.service","/tmp/private","quickjs",[]string{"1","2","3","4","5","6"});for _,v:=range []string{"--disable-userns","--unshare-net","--remount-ro","--clearenv","--expand-environment=no","--property=MemoryMax=128M","--property=MemorySwapMax=0","--property=TasksMax=32","--property=RuntimeMaxSec=5s","--property=KillMode=control-group","8388608"}{if !slices.Contains(a,v){t.Fatal(v)}};for _,v:=range []string{"--share-net","/sys/fs/cgroup","/run/user","--bind"}{if slices.Contains(a,v){t.Fatal(v)}};if !slices.Equal(a[len(a)-2:],[]string{"quickjs","fixed"}){t.Fatal(a)}}
func TestBoundedOutput(t *testing.T){ctx,cancel:=context.WithCancel(context.Background());defer cancel();c:=capture{cancel:cancel};n,e:=c.Write(make([]byte,outputLimit+1));if e!=nil||n!=outputLimit+1||!c.overflow||len(c.text())!=outputLimit||ctx.Err()==nil{t.Fatal(n,e)}}
func TestInactiveState(t *testing.T){base:="LoadState=not-found\nActiveState=inactive\nMainPID=0\nControlPID=0\n";if !inactive(base)||inactive(strings.Replace(base,"MainPID=0","MainPID=1",1))||inactive(""){t.Fatal("inactive verification")}}

func TestCompilerAdapters(t *testing.T) {
 for _, a:=range []struct{ id,tool,file,command string }{
  {"tcc","/usr/bin/tcc","main.c","['tcc','-run','/source/main.c']"},
  {"esbuild","/usr/bin/esbuild","main","['esbuild','--loader=ts','--format=esm','--color=false']"},
 } {
  if adapterTool(a.id)!=a.tool || sourceName(a.id)!=a.file || !strings.Contains(verify,a.command) {t.Fatal(a)}
  args:=arguments("test.service","/tmp/private",a.id,[]string{"1","2","3","4","5","6"})
  if !slices.Equal(args[len(args)-2:],[]string{a.id,"fixed"}) || !slices.Contains(args,"--unshare-net") || !slices.Contains(args,"--property=MemoryMax=128M") {t.Fatal(args)}
 }
 if adapterTool("sh")!="" || adapterTool("../../bin/sh")!="" {t.Fatal("unlisted adapter accepted")}
 if !strings.Contains(verify,"os.dup2(f.fileno(),0)") {t.Fatal("transform input not connected")}
}

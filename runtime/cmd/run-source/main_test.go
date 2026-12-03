package main

import (
 "context"
 "slices"
 "strings"
 "testing"
 "time"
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

func TestTypeScriptPipeline(t *testing.T) {
 if adapterTool("typescript")!="/usr/bin/esbuild" || sourceName("typescript")!="main" {t.Fatal("incorrect adapter mapping")}
 branch,ok:=strings.CutPrefix(strings.Split(verify,"elif sys.argv[7] == 'typescript':")[1],"\n")
 if !ok {t.Fatal("missing pipeline")}
 transform:=strings.Index(branch,"subprocess.run(['/usr/bin/esbuild','--loader=ts','--format=esm','--color=false'], stdin=src, stdout=js, check=False)")
 run:=strings.Index(branch,"os.execv('/usr/bin/qjs', ['qjs','-m','/tmp/transpiled.mjs'])")
 if transform<0 || run<=transform || !strings.Contains(branch,"if result.returncode != 0: sys.exit(1)") || !strings.Contains(branch,"open('/tmp/transpiled.mjs','xb')") {t.Fatal("pipeline order or failure gate")}
 args:=arguments("test.service","/tmp/private","typescript",[]string{"1","2","3","4","5","6"})
 if !slices.Equal(args[len(args)-2:],[]string{"typescript","fixed"}) || !slices.Contains(args,"--property=RuntimeMaxSec=5s") || !slices.Contains(args,"--property=LimitFSIZE=8M") {t.Fatal(args)}
}

func TestSQLAdapter(t *testing.T) {
 if adapterTool("sql")!="/usr/bin/sqlite3" || sourceName("sql")!="main" {t.Fatal("incorrect SQL adapter mapping")}
 if !strings.Contains(verify,"['sqlite3','-batch','-bail','-safe','-init','/dev/null',':memory:']") {t.Fatal("missing in-memory safe mode")}
 args:=arguments("test.service","/tmp/private","sql",[]string{"1","2","3","4","5","6"})
 if !slices.Equal(args[len(args)-2:],[]string{"sql","fixed"}) || !slices.Contains(args,"--unshare-net") || !slices.Contains(args,"--property=MemoryMax=128M") {t.Fatal(args)}
}

func TestCPPAdapter(t *testing.T) {
 if adapterTool("cpp")!="/usr/bin/g++" || sourceName("cpp")!="main.cpp" {t.Fatal("incorrect C++ adapter mapping")}
 branch,ok:=strings.CutPrefix(strings.Split(verify,"elif sys.argv[7] == 'cpp':")[1],"\n")
 if !ok {t.Fatal("missing pipeline")}
 compile:=strings.Index(branch,"subprocess.run(['/usr/bin/g++','-std=c++17','-O0','-fdiagnostics-color=never','/source/main.cpp','-o','/tmp/program'], check=False)")
 gate:=strings.Index(branch,"if result.returncode != 0: sys.exit(1)")
 run:=strings.Index(branch,"os.execv('/tmp/program', ['program'])")
 if compile<0 || gate<=compile || run<=gate {t.Fatal("compiler failure gate missing")}
 args:=arguments("test.service","/tmp/private","cpp",[]string{"1","2","3","4","5","6"})
 if !slices.Equal(args[len(args)-2:],[]string{"cpp","fixed"}) || !slices.Contains(args,"--property=RuntimeMaxSec=5s") || !slices.Contains(args,"--property=MemoryMax=128M") {t.Fatal(args)}
}

func TestRustAdapter(t *testing.T) {
 if adapterTool("rust")!="/usr/bin/rustc" || sourceName("rust")!="main.rs" {t.Fatal("incorrect Rust mapping")}
 if budgetKiB("rust")!=512*1024 || wrapperTimeout("rust")!=22*time.Second {t.Fatal("Rust budget")}
 branch:=strings.SplitN(verify,"elif sys.argv[7] == 'rust':",2)
 if len(branch)!=2 {t.Fatal("missing Rust branch")}
 compile:=strings.Index(branch[1],"subprocess.run(['/usr/bin/rustc','--edition=2021','--color=never','-C','opt-level=0','-C','debuginfo=0','-C','codegen-units=1','-C','linker=/usr/bin/gcc','/source/main.rs','-o','/tmp/program'], check=False)")
 gate:=strings.Index(branch[1],"if result.returncode != 0: sys.exit(1)")
 run:=strings.Index(branch[1],"os.execv('/tmp/program', ['program'])")
 if compile<0 || gate<=compile || run<=gate {t.Fatal("compile failure gate missing")}
 a:=arguments("test.service","/tmp/private","rust",[]string{"1","2","3","4","5","6"})
 for _,v:=range []string{"--property=MemoryMax=512M","--property=RuntimeMaxSec=15s","--property=LimitFSIZE=16M","33554432","--property=TasksMax=32","--property=MemorySwapMax=0","--unshare-net"}{if !slices.Contains(a,v){t.Fatal(v)}}
 for _,id:=range []string{"python","quickjs","tcc","esbuild","typescript","sql","cpp"} {
  if budgetKiB(id)!=128*1024 || wrapperTimeout(id)!=12*time.Second {t.Fatal(id)}
  a:=arguments("test.service","/tmp/private",id,nil)
  for _,v:=range []string{"--property=MemoryMax=128M","--property=RuntimeMaxSec=5s","--property=LimitFSIZE=8M","8388608"}{if !slices.Contains(a,v){t.Fatal(id,v)}}
 }
}

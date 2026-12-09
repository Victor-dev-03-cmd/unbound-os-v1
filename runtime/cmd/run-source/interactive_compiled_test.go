package main

import (
 "os"
 "slices"
 "strconv"
 "syscall"
 "testing"
 "unbound.local/runtime/projectbundle"
)

func TestInteractiveCompiledModes(t *testing.T){
 for _,x:=range []struct{entry,mode,tool string}{{"main.c","c-interactive","/usr/bin/gcc"},{"main.cpp","cpp-interactive","/usr/bin/g++"}}{
  if interactiveMode(x.entry)!=x.mode||!isInteractive(x.mode)||adapterTool(x.mode)!=x.tool||wrapperTimeout(x.mode)!=interactiveTimeout||budgetKiB(x.mode)!=128*1024{t.Fatal(x)}
  args:=arguments("test.service","/tmp/private",x.mode,nil)
  for _,v:=range []string{interactiveRuntime,"--pipe","--unshare-net","--disable-userns","--property=MemoryMax=128M","--property=TasksMax=32","--property=MemorySwapMax=0","--remount-ro"}{if !slices.Contains(args,v){t.Fatal(v)}}
  if slices.Contains(args,"--property=RuntimeMaxSec=5s")||slices.Contains(args,"--pty"){t.Fatal(args)}
  b:=projectbundle.Bundle{Entry:x.entry,Files:[]projectbundle.File{{Name:x.entry,Source:"int main(void){return 0;}"},{Name:"helper.h",Source:"int value(void);"}}}
  raw,err:=projectbundle.Encode(b);if err!=nil{t.Fatal(err)}
  f,err:=os.CreateTemp(t.TempDir(),"bundle");if err!=nil{t.Fatal(err)}
  if err=os.Remove(f.Name());err!=nil{t.Fatal(err)}
  if _,err=f.Write(raw);err!=nil{t.Fatal(err)}
  fd,err:=syscall.Dup(int(f.Fd()));if err!=nil{t.Fatal(err)}
  got,err:=readInteractiveBundle(strconv.Itoa(fd));f.Close()
  if err!=nil||got.Entry!=b.Entry||len(got.Files)!=2{t.Fatal(got,err)}
 }
 for _,v:=range []string{"c-project","cpp-project","python-project","sh",""}{if isInteractive(v){t.Fatal(v)}}
 if interactiveMode("helper.h")!=""||interactiveMode("../main.c")!=""{t.Fatal("invalid entry")}
}

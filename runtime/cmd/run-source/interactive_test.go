package main

import (
 "bytes"
 "context"
 "io"
 "os"
 "os/exec"
 "slices"
 "strconv"
 "strings"
 "syscall"
 "testing"
 "time"
 "unbound.local/runtime/projectbundle"
)

func TestInteractiveBundle(t *testing.T){
 b:=projectbundle.Bundle{Entry:"main.py",Files:[]projectbundle.File{{Name:"main.py",Source:"print(input())"}}}
 for _,input:=range []string{"","not empty"}{
  b.Input=input;raw,err:=projectbundle.Encode(b);if err!=nil{t.Fatal(err)}
  f,err:=os.CreateTemp(t.TempDir(),"bundle");if err!=nil{t.Fatal(err)}
  if err=os.Remove(f.Name());err!=nil{t.Fatal(err)}
  if _,err=f.Write(raw);err!=nil{t.Fatal(err)}
  fd,err:=syscall.Dup(int(f.Fd()));if err!=nil{t.Fatal(err)}
  got,err:=readInteractiveBundle(strconv.Itoa(fd));f.Close()
  if input==""&&(err!=nil||got.Entry!=b.Entry){t.Fatal(got,err)}
  if input!=""&&err==nil{t.Fatal("staged input accepted")}
 }
 if _,err:=readInteractiveBundle("0");err==nil{t.Fatal("stdin accepted as manifest")}
}
func TestInteractiveOutput(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 c:=&capture{cancel:cancel};var dst bytes.Buffer;s:=terminalCapture{capture:c,dst:&dst}
 raw:=[]byte("தமிழ்\x1b[31m\r\n\u202e")
 for _,v:=range raw{if _,e:=s.Write([]byte{v});e!=nil{t.Fatal(e)}}
 if e:=s.flush();e!=nil{t.Fatal(e)}
 if dst.String()!="தமிழ்\\x1b[31m\\r\n\\u202e"{t.Fatalf("%q",dst.String())}
 if _,e:=s.Write(bytes.Repeat([]byte("a"),outputLimit));e!=nil{t.Fatal(e)}
 if ctx.Err()==nil||!c.overflow||len(c.text())!=outputLimit{t.Fatal("output limit not enforced")}
}
func TestInteractiveInputLimit(t *testing.T){
 src,err:=os.CreateTemp(t.TempDir(),"input");if err!=nil{t.Fatal(err)};defer src.Close()
 if _,err=src.Write(bytes.Repeat([]byte("x"),projectbundle.MaxInput+10));err!=nil{t.Fatal(err)};src.Seek(0,0)
 r,w,err:=os.Pipe();if err!=nil{t.Fatal(err)};defer r.Close()
 go relayInput(context.Background(),src,w)
 data,err:=io.ReadAll(r);if err!=nil||len(data)!=projectbundle.MaxInput{t.Fatal(len(data),err)}
}
type promptWriter struct{ bytes.Buffer; prompt chan struct{} }
func(w *promptWriter)Write(p []byte)(int,error){n,e:=w.Buffer.Write(p);if strings.Contains(w.String(),"Number? "){select{case <-w.prompt:default:close(w.prompt)}};return n,e}
func(w *promptWriter)WriteString(p string)(int,error){return w.Write([]byte(p))}
func TestInteractivePromptBeforeInput(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 input,feed,err:=os.Pipe();if err!=nil{t.Fatal(err)};defer input.Close();defer feed.Close()
 out,errout:=&capture{cancel:cancel},&capture{cancel:cancel};dst:=&promptWriter{prompt:make(chan struct{})};var stderr bytes.Buffer
 cmd:=exec.CommandContext(ctx,"/usr/bin/python3","-u","-c","print('Number? ',end='',flush=True); print(48+int(input()))")
 done:=make(chan error,1);go func(){done<-runInteractiveCommand(ctx,cmd,input,dst,&stderr,out,errout)}()
 select{case <-dst.prompt:case <-ctx.Done():t.Fatal("prompt not streamed")}
 if _,err=feed.WriteString("7\n");err!=nil{t.Fatal(err)};feed.Close()
 if err=<-done;err!=nil||dst.String()!="Number? 55\n"||stderr.Len()!=0{t.Fatal(err,dst.String(),stderr.String())}
}
func TestInteractiveArgumentPolicy(t *testing.T){
 if adapterTool(interactiveAdapter)!="/usr/bin/python3"||wrapperTimeout(interactiveAdapter)!=interactiveTimeout||budgetKiB(interactiveAdapter)!=128*1024{t.Fatal("interactive policy")}
 args:=arguments("test.service","/tmp/private",interactiveAdapter,nil)
 for _,v:=range []string{interactiveRuntime,"--pipe","--unshare-net","--disable-userns","--property=MemoryMax=128M","--property=TasksMax=32","--property=MemorySwapMax=0","--remount-ro"}{if !slices.Contains(args,v){t.Fatal(v)}}
 if slices.Contains(args,"--property=RuntimeMaxSec=5s")||slices.Contains(args,"--pty"){t.Fatal(args)}
}
func TestInteractiveEOFAndCancellation(t *testing.T){
 for _,cancelJob:=range []bool{false,true}{
  ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
  input,feed,err:=os.Pipe();if err!=nil{cancel();t.Fatal(err)}
  out,errout:=&capture{cancel:cancel},&capture{cancel:cancel};var stdout,stderr bytes.Buffer
  script:="input('Number? ')";if cancelJob{script="import time; time.sleep(30)"}else{feed.Close()}
  cmd:=exec.CommandContext(ctx,"/usr/bin/python3","-u","-c",script)
  if cancelJob{go func(){time.Sleep(100*time.Millisecond);cancel()}()}
  err=runInteractiveCommand(ctx,cmd,input,&stdout,&stderr,out,errout)
  if err==nil{t.Fatal("unexpected successful exit")}
  if cancelJob&&ctx.Err()==nil{t.Fatal("cancellation missing")}
  if !cancelJob&&(stdout.String()!="Number? "||!strings.Contains(stderr.String(),"EOFError")){t.Fatal(stdout.String(),stderr.String())}
  cancel();input.Close();feed.Close()
 }
}

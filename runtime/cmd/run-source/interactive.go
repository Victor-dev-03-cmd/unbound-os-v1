package main

import (
 "context"
 "errors"
 "fmt"
 "io"
 "os"
 "os/exec"
 "os/signal"
 "strconv"
 "strings"
 "syscall"
 "time"
 "unicode"
 "unicode/utf8"
 "unbound.local/runtime/projectbundle"
)

const interactiveAdapter = "python-interactive"
const interactiveRuntime = "--property=RuntimeMaxSec=60s"
const interactiveTimeout = 67*time.Second

func interactiveMode(entry string)string{
 switch projectbundle.Adapter(entry){
 case "python-project":return interactiveAdapter
 case "c-project":return "c-interactive"
 case "cpp-project":return "cpp-interactive"
 };return ""
}
func isInteractive(lang string)bool{return lang==interactiveAdapter||lang=="c-interactive"||lang=="cpp-interactive"}

// The CLI passes an anonymous private regular file, not the user's input stream.
// Close this descriptor before any child process is started.
func readInteractiveBundle(arg string)(projectbundle.Bundle,error){
 var empty projectbundle.Bundle
 fd,err:=strconv.Atoi(arg)
 if err!=nil||fd<3||fd>1<<20||strconv.Itoa(fd)!=arg{return empty,errors.New("invalid interactive bundle descriptor")}
 var st syscall.Stat_t
 if syscall.Fstat(fd,&st)!=nil||st.Mode&syscall.S_IFMT!=syscall.S_IFREG||st.Mode&0777!=0600||st.Uid!=uint32(os.Geteuid())||st.Nlink!=0||st.Size<1||st.Size>projectbundle.MaxPayload{return empty,errors.New("expected an anonymous private bundle file")}
 f:=os.NewFile(uintptr(fd),"interactive-bundle");defer f.Close()
 if _,err=f.Seek(0,io.SeekStart);err!=nil{return empty,err}
 b,err:=projectbundle.Decode(f);if err!=nil{return empty,err}
 if interactiveMode(b.Entry)==""||b.Input!=""{return empty,errors.New("interactive mode requires a supported project without staged input")}
 return b,nil
}

// Preserve UTF-8 across writes. Escape terminal control/format characters and
// invalid bytes; raw guest escape sequences must never reach the terminal.
type terminalCapture struct{
 capture *capture
 dst io.Writer
 tail []byte
}
func (s *terminalCapture) emit(p []byte,final bool)error{
 data:=append(s.tail,p...);s.tail=nil
 var b strings.Builder
 for len(data)>0{
  if !final&&!utf8.FullRune(data){s.tail=append([]byte(nil),data...);break}
  r,n:=utf8.DecodeRune(data)
  if r==utf8.RuneError&&n==1{fmt.Fprintf(&b,"\\x%02x",data[0])}else if r!='\n'&&r!='\t'&&unicode.Is(unicode.C,r){q:=strconv.QuoteRuneToASCII(r);b.WriteString(q[1:len(q)-1])}else{b.WriteRune(r)}
  data=data[n:]
 }
 if b.Len()==0{return nil}
 n,err:=io.WriteString(s.dst,b.String());if err==nil&&n!=b.Len(){err=io.ErrShortWrite}
 if err!=nil{s.capture.cancel()};return err
}
func(s *terminalCapture)Write(p []byte)(int,error){
 remaining:=outputLimit-len(s.capture.text());n,err:=s.capture.Write(p);if err!=nil{return n,err}
 if len(p)>remaining{p=p[:remaining]}
 return n,s.emit(p,false)
}
func(s *terminalCapture)flush()error{return s.emit(nil,true)}

// Poll stdin so the relay can stop without waiting for another keystroke.
// The guest gets only a pipe, never the host terminal descriptor.
func relayInput(ctx context.Context,src,dst *os.File){
 defer dst.Close()
 fd:=int(src.Fd());var set syscall.FdSet
 word:=strconv.IntSize
 if fd<0||fd>=len(set.Bits)*word{return}
 buf:=make([]byte,4096);remaining:=projectbundle.MaxInput
 for remaining>0&&ctx.Err()==nil{
  set=syscall.FdSet{};set.Bits[fd/word]|=1<<uint(fd%word)
  tv:=syscall.Timeval{Usec:100000}
  ready,err:=syscall.Select(fd+1,&set,nil,nil,&tv)
  if err==syscall.EINTR{continue};if err!=nil{return};if ready==0{continue}
  if ctx.Err()!=nil{return}
  n,err:=src.Read(buf[:min(remaining,len(buf))]);if n>0{
   written,werr:=dst.Write(buf[:n]);remaining-=written;if werr!=nil||written!=n{return}
  };if err!=nil||n==0{return}
 }
}

func runInteractiveCommand(ctx context.Context,cmd *exec.Cmd,input *os.File,stdout,stderr io.Writer,out,errout *capture)error{
 reader,writer,err:=os.Pipe();if err!=nil{return err};defer reader.Close();defer writer.Close()
 cmd.Stdin=reader
 // Keep terminal signals directed at the supervisor, not the systemd launcher.
 cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true}
 a,b:=&terminalCapture{capture:out,dst:stdout},&terminalCapture{capture:errout,dst:stderr}
 cmd.Stdout=a;cmd.Stderr=b
 if err=cmd.Start();err!=nil{return err};_ = reader.Close()
 relayCtx,stop:=context.WithCancel(ctx);done:=make(chan struct{})
 go func(){defer close(done);relayInput(relayCtx,input,writer)}()
 err=cmd.Wait();stop();_ = writer.Close()
 // The polling relay normally exits promptly. Do not let a stalled input
 // source prevent the existing unit cleanup from running.
 select{case <-done:case <-time.After(200*time.Millisecond):}
 e1,e2:=a.flush(),b.flush();return errors.Join(err,e1,e2)
}

func interactiveMain(fd string)int{
 b,err:=readInteractiveBundle(fd);if err!=nil{fmt.Fprintln(os.Stderr,"CHECK:",err);return 2}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM,syscall.SIGHUP);defer stop()
 r:=executeStagedContext(ctx,interactiveMode(b.Entry),func(dir string)error{return stageProject(dir,b)},true)
 fmt.Fprintf(os.Stderr,"\n[UNBOUND] %s | service inactive verified: %t\n",r.Status,r.StopVerified)
 if r.Detail!=""{fmt.Fprintln(os.Stderr,r.Detail)}
 if r.Status=="PASS"&&r.StopVerified{return 0};return 1
}

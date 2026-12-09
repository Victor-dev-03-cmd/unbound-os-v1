package main

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "time"
 "unicode/utf8"
 kit "unbound.local/runtime"
 "unbound.local/runtime/projectbundle"
)

const sourceLimit = 64 * 1024
const outputLimit = 16 * 1024

// This pilot accepts only source explicitly trusted by the local operator.
// It is not a security boundary for hostile student code.
const verify = `import os, socket, sys
assert len(sys.argv) == 9
for name, old in zip(('mnt','pid','net','ipc','user','uts'), sys.argv[1:7]):
    assert os.readlink('/proc/self/ns/' + name) != old
status = dict(line.split(':',1) for line in open('/proc/self/status') if ':' in line)
assert int(status['CapEff'],16) == 0 and status['NoNewPrivs'].strip() == '1'
assert all(name == 'lo' for _,name in socket.if_nameindex())
assert not os.path.exists('/sys/fs/cgroup') and not os.path.exists('/run/user')
assert os.statvfs('/usr').f_flag & os.ST_RDONLY
assert os.statvfs('/source').f_flag & os.ST_RDONLY
assert os.statvfs('/').f_flag & os.ST_RDONLY
assert os.statvfs('/tmp').f_blocks * os.statvfs('/tmp').f_frsize <= (128 if sys.argv[7] == 'go' else 32 if sys.argv[7] in ('rust','java') else 8)*1024*1024
if sys.argv[7] == 'python': os.execv('/usr/bin/python3', ['python3','-I','-S','-B','/source/main'])
elif sys.argv[7] == 'quickjs': os.execv('/usr/bin/qjs', ['qjs','/source/main'])
elif sys.argv[7] == 'tcc': os.execv('/usr/bin/tcc', ['tcc','-run','/source/main.c'])
elif sys.argv[7] == 'esbuild':
    with open('/source/main','rb') as f: os.dup2(f.fileno(),0)
    os.execv('/usr/bin/esbuild', ['esbuild','--loader=ts','--format=esm','--color=false'])
elif sys.argv[7] == 'typescript':
    import subprocess
    with open('/source/main','rb') as src, open('/tmp/transpiled.mjs','xb') as js:
        result = subprocess.run(['/usr/bin/esbuild','--loader=ts','--format=esm','--color=false'], stdin=src, stdout=js, check=False)
        if result.returncode != 0: sys.exit(1)
    os.execv('/usr/bin/qjs', ['qjs','-m','/tmp/transpiled.mjs'])
elif sys.argv[7] == 'sql':
    with open('/source/main','rb') as f: os.dup2(f.fileno(),0)
    os.execv('/usr/bin/sqlite3', ['sqlite3','-batch','-bail','-safe','-init','/dev/null',':memory:'])
elif sys.argv[7] == 'cpp':
    import subprocess
    result = subprocess.run(['/usr/bin/g++','-std=c++17','-O0','-fdiagnostics-color=never','/source/main.cpp','-o','/tmp/program'], check=False)
    if result.returncode != 0: sys.exit(1)
    os.execv('/tmp/program', ['program'])
elif sys.argv[7] == 'rust':
    import subprocess
    result = subprocess.run(['/usr/bin/rustc','--edition=2021','--color=never','-C','opt-level=0','-C','debuginfo=0','-C','codegen-units=1','-C','linker=/usr/bin/gcc','/source/main.rs','-o','/tmp/program'], check=False)
    if result.returncode != 0: sys.exit(1)
    os.execv('/tmp/program', ['program'])
` + goVerifier + javaVerifier + phpVerifier + pythonProjectVerifier + compiledProjectVerifier + `else: raise RuntimeError('unknown adapter')`

func readSource(r io.Reader) ([]byte,error) {
 b,e:=io.ReadAll(io.LimitReader(r,sourceLimit+1))
 if e!=nil{return nil,e};if len(b)==0||len(b)>sourceLimit||!utf8.Valid(b)||bytes.IndexByte(b,0)>=0{return nil,errors.New("source must be nonempty UTF-8, at most 64 KiB, without NUL")};return b,nil
}
// Resource estimates are provisional. The Rust compiler gets a larger bounded
// budget; all other adapters retain their existing limits.
func budgetKiB(lang string) uint64 { if lang=="java" {return javaBudgetKiB()};if lang=="go" {return goBudgetKiB()};if lang=="rust" {return 512*1024};return 128*1024 }
func wrapperTimeout(lang string) time.Duration { if isInteractive(lang){return interactiveTimeout}; if lang=="java" {return javaTimeout()};if lang=="go" {return goTimeout()};if lang=="rust" {return 22*time.Second};return 12*time.Second }
func arguments(unit,dir,lang string, ids []string) []string {
 return argumentsForTool(unit,dir,lang,ids,adapterTool(lang))
}
func argumentsForTool(unit,dir,lang string, ids []string, tool string) []string {
 a:=[]string{"--user","--wait","--pipe","--quiet","--service-type=exec","--expand-environment=no","--unit="+unit,"--property=MemoryMax=128M","--property=MemorySwapMax=0","--property=TasksMax=32","--property=CPUQuota=100%","--property=RuntimeMaxSec=5s","--property=TimeoutStopSec=1s","--property=KillMode=control-group","--property=LimitCORE=0","--property=LimitFSIZE=8M","--","/usr/bin/bwrap","--unshare-user","--disable-userns","--unshare-pid","--unshare-net","--unshare-ipc","--unshare-uts","--die-with-parent","--new-session","--cap-drop","ALL","--ro-bind","/usr","/usr","--ro-bind","/lib","/lib","--ro-bind-try","/lib64","/lib64","--proc","/proc","--dev","/dev","--size","8388608","--tmpfs","/tmp","--dir","/home","--ro-bind",dir,"/source","--remount-ro","/","--chdir","/tmp","--clearenv","--setenv","PATH","/usr/bin","--setenv","HOME","/tmp","--setenv","TMPDIR","/tmp","--","/usr/bin/python3","-I","-S","-c",verify}
 if isInteractive(lang){for i,v:=range a{if v=="--property=RuntimeMaxSec=5s"{a[i]=interactiveRuntime}}}
 if lang=="rust" {
  for i,v:=range a {switch v {
   case "--property=MemoryMax=128M": a[i]="--property=MemoryMax=512M"
   case "--property=RuntimeMaxSec=5s": a[i]="--property=RuntimeMaxSec=15s"
   case "--property=LimitFSIZE=8M": a[i]="--property=LimitFSIZE=16M"
   case "8388608": a[i]="33554432"
  }}
 }
 if lang=="php" {a=append(a,ids...);return append(a,lang,tool)}
 if lang=="java" {javaLimits(a);a,guest:=javaGuestArgs(a,tool);a=append(a,ids...);return append(a,lang,guest)}
 if lang=="go" {goLimits(a);a,guest:=goGuestArgs(a,tool);a=append(a,ids...);return append(a,lang,guest)}
 a=append(a,ids...);return append(a,lang,"fixed")
}
type capture struct { mu sync.Mutex; b bytes.Buffer; cancel context.CancelFunc; overflow bool }
func (c *capture) Write(p []byte)(int,error){c.mu.Lock();defer c.mu.Unlock();n:=len(p);if n>outputLimit-c.b.Len(){c.overflow=true;p=p[:outputLimit-c.b.Len()];c.cancel()};_,_=c.b.Write(p);return n,nil}
func (c *capture) text()string{return c.b.String()}

type report struct { Status string `json:"status"`; Stdout string `json:"stdout"`; Stderr string `json:"stderr"`; Detail string `json:"detail,omitempty"`; StopVerified bool `json:"service_inactive"` }
func blocked(detail string) report { return report{Status:"BLOCKED",Detail:detail} }
func installed(path string)bool{info,e:=os.Stat(path);return e==nil&&info.Mode().IsRegular()&&info.Mode().Perm()&0111!=0}
func control(args ...string)(string,error){ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();cmd:=exec.CommandContext(ctx,"/usr/bin/systemctl",append([]string{"--user"},args...)...);cmd.WaitDelay=time.Second;out:=capture{cancel:cancel};cmd.Stdout=&out;cmd.Stderr=io.Discard;e:=cmd.Run();if out.overflow{return "",errors.New("control output exceeded limit")};return out.text(),e}
func inactive(s string)bool{fields:=map[string]string{};for _,line:=range strings.Split(s,"\n"){k,v,ok:=strings.Cut(line,"=");if ok{fields[k]=v}};return fields["ActiveState"]=="inactive"&&fields["MainPID"]=="0"&&fields["ControlPID"]=="0"&&(fields["LoadState"]=="not-found"||fields["LoadState"]=="loaded")}
func adapterTool(lang string) string {
 if lang=="c-project"||lang=="c-interactive"{return "/usr/bin/gcc"}
 if lang=="cpp-project"||lang=="cpp-interactive"{return "/usr/bin/g++"}
 if lang=="python-project"||lang==interactiveAdapter{return "/usr/bin/python3"}
 if lang=="php" {return phpTool()}
 if lang=="java" {return javaTool()}
 if lang=="go" {return goTool()}
 return map[string]string{"python":"/usr/bin/python3","quickjs":"/usr/bin/qjs","tcc":"/usr/bin/tcc","esbuild":"/usr/bin/esbuild","typescript":"/usr/bin/esbuild","sql":"/usr/bin/sqlite3","cpp":"/usr/bin/g++","rust":"/usr/bin/rustc"}[lang]
}
func sourceName(lang string) string { if lang=="tcc" {return "main.c"};if lang=="cpp" {return "main.cpp"};if lang=="rust" {return "main.rs"};if lang=="go" {return "main.go"};if lang=="java" {return "Main.java"};if lang=="php" {return "main.php"};return "main" }
func execute(lang string,src []byte) report {
 return executeStaged(lang,func(dir string)error{return os.WriteFile(filepath.Join(dir,sourceName(lang)),src,0600)})
}
func executeStaged(lang string,stage func(string)error) report {
 return executeStagedContext(context.Background(),lang,stage,false)
}
func executeStagedContext(parent context.Context,lang string,stage func(string)error,interactive bool) report {
 if interactive!=(isInteractive(lang)){return blocked("interactive adapter requires interactive mode")}
 if os.Geteuid()==0{return blocked("run as a normal desktop user, never root")}
 tool:=adapterTool(lang)
 if lang=="java" && !javaReady(tool){return blocked("required OpenJDK 21 or 17 compiler, runtime or configuration missing")}
 if tool==""{return blocked("unknown adapter")};for _,p:=range []string{tool,"/usr/bin/python3","/usr/bin/bwrap","/usr/bin/systemd-run","/usr/bin/systemctl"}{if !installed(p){return blocked("required executable missing: "+filepath.Base(p))}}
 if lang=="typescript" && !installed("/usr/bin/qjs"){return blocked("required executable missing: qjs")}
 if lang=="rust" && !installed("/usr/bin/gcc"){return blocked("required executable missing: gcc (Rust linker driver)")}
 lease,e:=acquireJobLock();if e!=nil{return blocked(e.Error())};defer lease.close()
 var gate kit.Admission;release,e:=gate.Acquire(budgetKiB(lang),kit.ReadHostMemory);if e!=nil{return blocked(e.Error())};defer release()
 dir,e:=os.MkdirTemp("/tmp","unbound-source-");if e!=nil{return blocked("cannot create staging")};defer os.RemoveAll(dir)
 if e=stage(dir);e!=nil{return blocked("cannot stage source")}
 ids:=[]string{};for _,name:=range []string{"mnt","pid","net","ipc","user","uts"}{v,e:=os.Readlink("/proc/self/ns/"+name);if e!=nil{return blocked("namespace inventory unavailable")};ids=append(ids,v)}
 var random [16]byte;if _,e=rand.Read(random[:]);e!=nil{return blocked("unit name unavailable")};unit:="unbound-source-"+hex.EncodeToString(random[:])+".service"
 if parent.Err()!=nil{return blocked("interrupted before launch")}
 if e=lease.mark(unit);e!=nil{return blocked("cannot record pending job; inspect before retrying")}
 ctx,cancel:=context.WithTimeout(parent,wrapperTimeout(lang));defer cancel()
 cmd:=exec.CommandContext(ctx,"/usr/bin/systemd-run",argumentsForTool(unit,dir,lang,ids,tool)...);cmd.WaitDelay=time.Second;cmd.Dir="/tmp"
 out,stderr:=capture{cancel:cancel},capture{cancel:cancel};cmd.Stdout=&out;cmd.Stderr=&stderr;
 if interactive{e=runInteractiveCommand(ctx,cmd,os.Stdin,os.Stdout,os.Stderr,&out,&stderr)}else{e=cmd.Run()}
 r:=report{Status:"PASS",Stdout:out.text(),Stderr:stderr.text()}
 if out.overflow||stderr.overflow{r.Status="ERROR";r.Detail="output limit exceeded"}else if e!=nil{r.Status="ERROR";r.Detail="execution or isolation setup failed"}
 // Stop only the randomly named disposable unit. No claim of hostile-job cleanup.
 _,_=control("stop",unit);_,_=control("reset-failed",unit)
 state,_:=control("show","--property=LoadState","--property=ActiveState","--property=MainPID","--property=ControlPID",unit)
 r.StopVerified=inactive(state);if !r.StopVerified{r.Status="ERROR";r.Detail="service inactive state not confirmed; pending record retained";return r}
 if ctx.Err()!=nil {r.Status="ERROR";r.Detail="supervision interrupted; pending record retained";return r}
 if e=lease.clear();e!=nil{r.Status="ERROR";r.Detail="cannot clear pending record; inspect before retrying"};return r
}
func main(){
 if len(os.Args)==3&&os.Args[1]=="--trusted-interactive-fd"{os.Exit(interactiveMain(os.Args[2]))}
 if len(os.Args)==2 && os.Args[1]=="--inspect-pending" {
  r:=inspectLocalPending();enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ")
  if enc.Encode(r)!=nil || r.Status!="CLEAR"{os.Exit(1)};return
 }
 if len(os.Args)!=3||os.Args[1]!="--trusted"||isInteractive(os.Args[2])||adapterTool(os.Args[2])==""{fmt.Fprintln(os.Stderr,"Usage: run-source --inspect-pending OR run-source --trusted python|quickjs|tcc|esbuild|typescript|sql|cpp|rust|go|java|php < trusted-source-file OR --trusted python-project|c-project|cpp-project < project.json; interactive mode via unbound_terminal.py interactive");os.Exit(2)}
 var r report
 if os.Args[2]=="python-project"||os.Args[2]=="c-project"||os.Args[2]=="cpp-project"{
  bundle,e:=projectbundle.Decode(os.Stdin);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(2)}
  if projectbundle.Adapter(bundle.Entry)!=os.Args[2]{fmt.Fprintln(os.Stderr,"project entry does not match adapter");os.Exit(2)}
  r=executeStaged(os.Args[2],func(dir string)error{return stageProject(dir,bundle)})
 }else{src,e:=readSource(os.Stdin);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(2)};r=execute(os.Args[2],src)};enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");if enc.Encode(r)!=nil||r.Status!="PASS"{os.Exit(1)}
}

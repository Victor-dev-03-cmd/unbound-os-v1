package main

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "errors"
 "os"
 "os/exec"
 "path/filepath"
 "slices"
 "strings"
 "time"
 kit "unbound.local/runtime"
)

const cpuFixture = `
import time
before = int(dict(line.split() for line in (p / 'cpu.stat').read_text().splitlines())['nr_throttled'])
end = time.monotonic() + 1.5
while time.monotonic() < end: pass
assert int(dict(line.split() for line in (p / 'cpu.stat').read_text().splitlines())['nr_throttled']) > before
print('CPU_ENFORCED')`

const timeoutFixture = `
import time
child = os.fork()
if child == 0:
    time.sleep(20)
    os._exit(0)
print('TIMEOUT_READY ' + paths[0], flush=True)
time.sleep(20)
raise RuntimeError('timeout not enforced')`

func lifecycleArgs(sentinel string, ids []string, unit string) []string {
 args := combinedArgs(sentinel, ids)
 i := slices.Index(args, "-c")
 if unit == "" {
  args[slices.Index(args, "--property=CPUQuota=100%")] = "--property=CPUQuota=25%"
  args[i+1] = strings.Replace(args[i+1], "quota == period", "quota * 4 == period", 1)
  args[i+1] = strings.Replace(args[i+1], "print('COMBINED_OK')", cpuFixture, 1)
  return args
 }
 args[i+1] = strings.Replace(args[i+1], "print('COMBINED_OK')", timeoutFixture, 1)
 args[slices.Index(args, "--property=RuntimeMaxSec=8s")] = "--property=RuntimeMaxSec=3s"
 args[slices.Index(args, "--property=TimeoutStopSec=2s")] = "--property=TimeoutStopSec=1s"
 args = slices.Delete(args, slices.Index(args, "--collect"), slices.Index(args, "--collect")+1)
 return append([]string{"--unit="+unit}, args...)
}

func boundedCommand(tool string, args ...string) (string, error) {
 ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
 defer cancel()
 cmd := exec.CommandContext(ctx, tool, args...)
 cmd.Dir = "/tmp"
 cmd.WaitDelay = time.Second
 var out, stderr capture
 cmd.Stdout, cmd.Stderr = &out, &stderr
 err := cmd.Run()
 if ctx.Err()!=nil || out.overflow || stderr.overflow { return "", errors.New("diagnostic capture unavailable") }
 return strings.TrimSpace(out.b.String()), err
}

func cleanupPath(output, unit string) (string, bool) {
 path, ok := strings.CutPrefix(output, "TIMEOUT_READY ")
 if !ok || !strings.HasPrefix(path, "/user.slice/") || filepath.Clean(path)!=path || filepath.Base(path)!=unit || strings.ContainsAny(path, "\n\r\x00") { return "", false }
 return filepath.Join("/sys/fs/cgroup", path, "cgroup.events"), true
}

func emptyGroup(path string) bool {
 data, err := os.ReadFile(path)
 if errors.Is(err, os.ErrNotExist) { return true }
 if err!=nil || len(data)>4096 { return false }
 for _, line := range strings.Split(string(data), "\n") { if line=="populated 0" { return true } }
 return false
}

func timeoutCheck(args []string, unit string) result {
 blocked := result{"timeout_cleanup", "BLOCKED", "timeout or cleanup not established"}
 // Only touch this randomly named disposable unit; never stop other services.
 defer func(){ _,_ = boundedCommand("/usr/bin/systemctl", "--user", "stop", unit); _,_ = boundedCommand("/usr/bin/systemctl", "--user", "reset-failed", unit) }()
 output, err := boundedCommand("/usr/bin/systemd-run", args...)
 var exit *exec.ExitError
 if !errors.As(err,&exit) { return blocked }
 path, ok := cleanupPath(output, unit)
 if !ok { return blocked }
 state, err := boundedCommand("/usr/bin/systemctl", "--user", "show", "--property=Result", "--property=MainPID", "--property=ControlPID", unit)
 if err!=nil { return blocked }
 fields := strings.Split(state,"\n")
 if !slices.Contains(fields,"Result=timeout") || !slices.Contains(fields,"MainPID=0") || !slices.Contains(fields,"ControlPID=0") { return blocked }
 for i:=0;i<10;i++ { if emptyGroup(path) { return result{"timeout_cleanup","PASS","timeout result and empty or removed test cgroup verified"} }; time.Sleep(100*time.Millisecond) }
 return blocked
}

func lifecycleChecks(prior []result) []result {
 blocked := []result{{"cpu_enforcement","BLOCKED","preflight or resource admission failed"},{"timeout_cleanup","BLOCKED","prerequisite failed"}}
 if len(prior)!=3 { return blocked }; for _,r:=range prior { if r.Status!="PASS" { return blocked } }
 var admission kit.Admission
 release, err := admission.Acquire(128*1024,kit.ReadHostMemory)
 if err!=nil { return blocked }; defer release()
 f,err:=os.CreateTemp("/tmp","unbound-lifecycle-*")
 if err!=nil { return blocked }; defer os.Remove(f.Name()); if f.Close()!=nil { return blocked }
 ids:=[]string{}; for _,n:=range []string{"mnt","pid","net","ipc","user","uts"} { id,e:=os.Readlink("/proc/self/ns/"+n); if e!=nil{return blocked}; ids=append(ids,id) }
 cpu:=run("cpu_enforcement","/usr/bin/systemd-run","CPU_ENFORCED",lifecycleArgs(f.Name(),ids,""))
 if cpu.Status!="PASS" { return []result{cpu,blocked[1]} }
 var raw [16]byte; if _,err:=rand.Read(raw[:]);err!=nil { return []result{cpu,blocked[1]} }
 unit:="unbound-timeout-"+hex.EncodeToString(raw[:])+".service"
 return []result{cpu,timeoutCheck(lifecycleArgs(f.Name(),ids,unit),unit)}
}

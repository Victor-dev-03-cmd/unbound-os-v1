package main

import (
 "bytes"
 "context"
 "encoding/json"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
)

type result struct {
 Name string `json:"name"`
 Status string `json:"status"`
 Detail string `json:"detail,omitempty"`
}

// Only fixed, trusted diagnostics. No student input or project paths.
const namespaceScript = `import os, socket, sys
names = ('mnt', 'pid', 'net', 'ipc', 'user', 'uts')
assert all(os.readlink('/proc/self/ns/' + n) != old for n, old in zip(names, sys.argv[2:]))
assert len(sys.argv) == 8
assert not os.path.exists(sys.argv[1])
assert os.statvfs('/usr').f_flag & os.ST_RDONLY
assert all(name == 'lo' for _, name in socket.if_nameindex())
with open('/tmp/unbound-fixture', 'w') as f: f.write('42')
print('NAMESPACE_OK')`
const cgroupScript = `import pathlib
entries = pathlib.Path('/proc/self/cgroup').read_text().splitlines()
paths = [s[3:] for s in entries if s.startswith('0::/')]
assert len(paths) == 1
root = pathlib.Path('/sys/fs/cgroup').resolve()
p = (root / paths[0].lstrip('/')).resolve()
assert root in p.parents
assert (p / 'memory.max').read_text().strip() == '134217728'
assert (p / 'memory.swap.max').read_text().strip() == '0'
assert (p / 'pids.max').read_text().strip() == '32'
quota, period = map(int, (p / 'cpu.max').read_text().split())
assert quota == period and period > 0
print('CGROUP_OK')`

// Bounded capture for trusted diagnostics, not an untrusted-code sandbox.
type capture struct { b bytes.Buffer; overflow bool }
func (b *capture) Write(p []byte) (int, error) {
 n := len(p)
 if n > 4096-b.b.Len() { b.overflow = true; p = p[:4096-b.b.Len()] }
 _, _ = b.b.Write(p)
 return n, nil
}
func verdict(name, marker, output string, overflow bool, err error) result {
 if err != nil || overflow || strings.TrimSpace(output) != marker {
  return result{name, "BLOCKED", "fixed diagnostic failed or did not return the expected marker"}
 }
 return result{name, "PASS", "fixed diagnostic passed; not a sandbox certification"}
}
func run(name, tool, marker string, args []string) result {
 if info, err := os.Stat(tool); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
  return result{name, "MISSING", filepath.Base(tool)+" not available"}
 }
 ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
 defer cancel()
 cmd := exec.CommandContext(ctx, tool, args...)
 cmd.Dir = "/tmp"
 cmd.WaitDelay = time.Second
 var out, stderr capture
 cmd.Stdout, cmd.Stderr = &out, &stderr
 err := cmd.Run()
 return verdict(name, marker, out.b.String(), out.overflow || stderr.overflow, err)
}
func namespaceArgs(sentinel string, ids []string) []string {
 args := []string{"--unshare-user", "--unshare-pid", "--unshare-net", "--unshare-ipc", "--unshare-uts", "--die-with-parent", "--new-session", "--cap-drop", "ALL", "--ro-bind", "/usr", "/usr", "--ro-bind", "/lib", "/lib", "--ro-bind-try", "/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp", "--dir", "/home", "--chdir", "/tmp", "--clearenv", "--setenv", "PATH", "/usr/bin", "--setenv", "HOME", "/tmp", "--", "/usr/bin/python3", "-I", "-S", "-c", namespaceScript, sentinel}
 return append(args, ids...)
}
func namespaceCheck() result {
 f, err := os.CreateTemp("/tmp", "unbound-isolation-*")
 if err != nil { return result{"namespaces", "BLOCKED", "cannot create disposable sentinel"} }
 defer os.Remove(f.Name())
 if err := f.Close(); err != nil { return result{"namespaces", "BLOCKED", "cannot close sentinel"} }
 ids := []string{}
 for _, n := range []string{"mnt", "pid", "net", "ipc", "user", "uts"} {
  id, err := os.Readlink("/proc/self/ns/"+n)
  if err != nil { return result{"namespaces", "BLOCKED", "namespace inventory unavailable"} }
  ids = append(ids, id)
 }
 return run("namespaces", "/usr/bin/bwrap", "NAMESPACE_OK", namespaceArgs(f.Name(), ids))
}
func cgroupArgs() []string {
 return []string{"--user", "--wait", "--pipe", "--collect", "--quiet", "--service-type=exec", "--property=MemoryMax=128M", "--property=MemorySwapMax=0", "--property=TasksMax=32", "--property=CPUQuota=100%", "--property=RuntimeMaxSec=8s", "--property=TimeoutStopSec=2s", "--property=KillMode=control-group", "--", "/usr/bin/python3", "-I", "-S", "-c", cgroupScript}
}
func main() {
 stress := len(os.Args) == 2 && os.Args[1] == "--enforcement"
 lifecycle := len(os.Args) == 2 && os.Args[1] == "--lifecycle"
 if len(os.Args) != 1 && !stress && !lifecycle { os.Exit(2) }
 results := []result{namespaceCheck(), run("cgroup_limits", "/usr/bin/systemd-run", "CGROUP_OK", cgroupArgs())}
 if results[0].Status == "PASS" && results[1].Status == "PASS" {
  results = append(results, combinedCheck())
 } else {
  results = append(results, result{"combined", "BLOCKED", "independent preflight did not pass"})
 }
 if stress { results = append(results, enforcementChecks(results)... ) }
 if lifecycle { results = append(results, lifecycleChecks(results)... ) }
 report := struct { Results []result `json:"results"`; StudentExecution string `json:"student_execution"` }{results, "DISABLED"}
 enc := json.NewEncoder(os.Stdout)
 enc.SetIndent("", "  ")
 if enc.Encode(report) != nil { os.Exit(1) }
 for _, r := range results { if r.Status != "PASS" { os.Exit(1) } }
}

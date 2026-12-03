package main

import (
 "os"
 "strings"
)

// Diagnostic only: the cgroup filesystem is exposed read-only to a trusted
// fixture so it can inspect its own limits. Do not reuse this mount for student code.
func combinedArgs(sentinel string, ids []string) []string {
 ns := namespaceArgs(sentinel, ids)
 for i, v := range ns {
  if v == "--" {
   ns = append(append(append([]string{}, ns[:i]...), "--ro-bind", "/sys/fs/cgroup", "/sys/fs/cgroup"), ns[i:]...)
   break
  }
 }
 for i, v := range ns {
  if v == "-c" {
   ns[i+1] = strings.Replace(namespaceScript, "print('NAMESPACE_OK')", "", 1) + "\n" + strings.Replace(cgroupScript, "print('CGROUP_OK')", "assert os.statvfs('/sys/fs/cgroup').f_flag & os.ST_RDONLY\nassert int(open('/proc/self/status').read().split('CapEff:')[1].split()[0], 16) == 0\nprint('COMBINED_OK')", 1)
   break
  }
 }
 cg := cgroupArgs()
 for i, v := range cg {
  if v == "--" {
   return append(append(append([]string{}, cg[:i+1]...), "/usr/bin/bwrap"), ns...)
  }
 }
 return nil
}

func combinedCheck() result {
 f, err := os.CreateTemp("/tmp", "unbound-combined-*")
 if err != nil { return result{"combined", "BLOCKED", "cannot create disposable sentinel"} }
 defer os.Remove(f.Name())
 if err := f.Close(); err != nil { return result{"combined", "BLOCKED", "cannot close sentinel"} }
 ids := []string{}
 for _, n := range []string{"mnt", "pid", "net", "ipc", "user", "uts"} {
  id, err := os.Readlink("/proc/self/ns/"+n)
  if err != nil { return result{"combined", "BLOCKED", "namespace inventory unavailable"} }
  ids = append(ids, id)
 }
 return run("combined", "/usr/bin/systemd-run", "COMBINED_OK", combinedArgs(f.Name(), ids))
}

package main

import (
 "errors"
 "slices"
 "testing"
)

func TestVerdict(t *testing.T) {
 if verdict("x", "OK", "OK\n", false, nil).Status != "PASS" { t.Fatal("expected marker rejected") }
 for _, r := range []result{verdict("x", "OK", "not OK", false, nil), verdict("x", "OK", "OK", true, nil), verdict("x", "OK", "OK", false, errors.New("failed"))} {
  if r.Status != "BLOCKED" { t.Fatal(r) }
 }
 var b capture
 p := make([]byte, 4100)
 n, err := b.Write(p)
 if n != len(p) || err != nil || !b.overflow || b.b.Len() != 4096 { t.Fatal(n, err) }
}
func TestRequiredOptions(t *testing.T) {
 args := namespaceArgs("/tmp/sentinel", []string{"mnt", "pid", "net", "ipc", "user", "uts"})
 for _, opt := range []string{"--unshare-user", "--unshare-pid", "--unshare-net", "--unshare-ipc", "--unshare-uts", "--clearenv", "--die-with-parent", "--cap-drop", "ALL"} { if !slices.Contains(args, opt) { t.Fatal(opt) } }
 if slices.Contains(args, "--share-net") || slices.Contains(args, "--unshare-user-try") { t.Fatal("unsafe fallback") }
 for _, opt := range []string{"--user", "--property=MemoryMax=128M", "--property=MemorySwapMax=0", "--property=TasksMax=32", "--property=CPUQuota=100%", "--property=RuntimeMaxSec=8s", "--property=KillMode=control-group"} { if !slices.Contains(cgroupArgs(), opt) { t.Fatal(opt) } }
}

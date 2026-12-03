package main

import (
 "slices"
 "strings"
 "testing"
)

func TestCombinedArgs(t *testing.T) {
 args := combinedArgs("/tmp/sentinel", []string{"a", "b", "c", "d", "e", "f"})
 outer := slices.Index(args, "--")
 if outer < 0 || args[outer+1] != "/usr/bin/bwrap" { t.Fatal(args) }
 for _, v := range []string{"--property=MemoryMax=128M", "--property=TasksMax=32", "--property=MemorySwapMax=0", "--property=CPUQuota=100%"} {
  if !slices.Contains(args[:outer], v) { t.Fatal(v) }
 }
 inner := args[outer+2:]
 end := slices.Index(inner, "--")
 if end < 0 || inner[end+1] != "/usr/bin/python3" { t.Fatal(inner) }
 if !slices.Contains(inner[:end], "--unshare-net") || !slices.Contains(inner[:end], "--cap-drop") { t.Fatal(inner) }
 if !strings.Contains(strings.Join(inner[:end], " "), "--ro-bind /sys/fs/cgroup /sys/fs/cgroup") { t.Fatal(inner) }
 script := inner[end+5]
 for _, v := range []string{"COMBINED_OK", "memory.max", "CapEff:", "socket.if_nameindex", "os.ST_RDONLY"} {
  if !strings.Contains(script, v) { t.Fatal(v) }
 }
 if strings.Contains(script, "print('NAMESPACE_OK')") || strings.Contains(script, "print('CGROUP_OK')") { t.Fatal("unexpected standalone marker") }
}

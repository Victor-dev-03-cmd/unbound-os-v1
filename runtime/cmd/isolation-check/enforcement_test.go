package main

import (
 "slices"
 "strings"
 "testing"
)

func TestEnforcementArgs(t *testing.T) {
 for _, fixture := range []string{memoryFixture, tasksFixture} {
  args := enforcementArgs("/tmp/sentinel", []string{"a", "b", "c", "d", "e", "f"}, fixture)
  for _, arg := range []string{"--property=OOMPolicy=continue", "--property=MemoryMax=128M", "--property=TasksMax=32", "--property=RuntimeMaxSec=8s", "--unshare-net"} {
   if !slices.Contains(args, arg) { t.Fatal(arg) }
  }
  script := args[slices.Index(args, "-c")+1]
  if !strings.Contains(script, fixture) || !strings.Contains(script, "memory.max") || strings.Contains(script, "print('COMBINED_OK')") { t.Fatal("wrong fixture") }
 }
}
func TestEnforcementBlocked(t *testing.T) {
 for _, prior := range [][]result{nil, {{"combined", "BLOCKED", "failed"}}} {
  results := enforcementChecks(prior)
  if len(results) != 2 || results[0].Status != "BLOCKED" || results[1].Status != "BLOCKED" { t.Fatal(results) }
 }
}

package main

import (
 "os"
 "slices"
 "strings"
 kit "unbound.local/runtime"
)

// Fixed, bounded test only. No user source is accepted. A child is expected
// to hit the service's cgroup memory limit and be killed by the kernel.
const memoryFixture = `
import signal
assert (p / 'memory.oom.group').read_text().strip() == '0'
def count(name, key):
    return int(dict(line.split() for line in (p / name).read_text().splitlines())[key])
# Refuse if an ancestor already has less than the test's budget available.
for ancestor in p.parents:
    if ancestor == root: break
    limit = (ancestor / 'memory.max').read_text().strip()
    if limit != 'max':
        assert int(limit) - int((ancestor / 'memory.current').read_text()) >= 134217728
before = count('memory.events.local', 'oom_kill')
child = os.fork()
if child == 0:
    try:
        with open('/proc/self/oom_score_adj', 'w') as f: f.write('500')
        # Commit at most 160 MiB, touching every page; no retry loop.
        data = bytearray(160 * 1024 * 1024)
        for i in range(0, len(data), 4096): data[i] = 1
    except BaseException:
        os._exit(2)
    os._exit(3)
_, status = os.waitpid(child, 0)
assert os.WIFSIGNALED(status) and os.WTERMSIG(status) == signal.SIGKILL
assert count('memory.events.local', 'oom_kill') > before
print('MEMORY_ENFORCED')`

const tasksFixture = `
import errno, signal, time
before = int(dict(line.split() for line in (p / 'pids.events').read_text().splitlines())['max'])
children = []
blocked = False
try:
    # The hard limit is 32 tasks, including the sandbox supervisor.
    for _ in range(32):
        try: child = os.fork()
        except OSError as e:
            assert e.errno == errno.EAGAIN
            blocked = True
            break
        if child == 0:
            time.sleep(5)
            os._exit(0)
        children.append(child)
    assert blocked and children
    assert int(dict(line.split() for line in (p / 'pids.events').read_text().splitlines())['max']) > before
finally:
    for child in children:
        try: os.kill(child, signal.SIGTERM)
        except ProcessLookupError: pass
    for child in children: os.waitpid(child, 0)
assert all(not os.path.exists('/proc/' + str(child)) for child in children)
print('TASKS_ENFORCED')`

func enforcementArgs(sentinel string, ids []string, fixture string) []string {
 args := combinedArgs(sentinel, ids)
 i := slices.Index(args, "-c")
 if i < 0 || i+1 >= len(args) { return nil }
 args[i+1] = strings.Replace(args[i+1], "print('COMBINED_OK')", fixture, 1)
 return append([]string{"--property=OOMPolicy=continue"}, args...)
}

func enforcementCheck(name, marker, fixture string) result {
 var admission kit.Admission
 release, err := admission.Acquire(128*1024, kit.ReadHostMemory)
 if err != nil { return result{name, "BLOCKED", "insufficient advisory headroom or inventory unavailable"} }
 defer release()
 f, err := os.CreateTemp("/tmp", "unbound-enforcement-*")
 if err != nil { return result{name, "BLOCKED", "cannot create disposable sentinel"} }
 defer os.Remove(f.Name())
 if err := f.Close(); err != nil { return result{name, "BLOCKED", "cannot close sentinel"} }
 ids := []string{}
 for _, n := range []string{"mnt", "pid", "net", "ipc", "user", "uts"} {
  id, err := os.Readlink("/proc/self/ns/"+n)
  if err != nil { return result{name, "BLOCKED", "namespace inventory unavailable"} }
  ids = append(ids, id)
 }
 args := enforcementArgs(f.Name(), ids, fixture)
 if len(args) == 0 { return result{name, "BLOCKED", "invalid diagnostic arguments"} }
 return run(name, "/usr/bin/systemd-run", marker, args)
}

func enforcementChecks(prior []result) []result {
 for _, r := range prior {
  if r.Status != "PASS" { return []result{{"memory_enforcement", "BLOCKED", "preflight failed"}, {"task_enforcement", "BLOCKED", "preflight failed"}} }
 }
 if len(prior) != 3 { return []result{{"memory_enforcement", "BLOCKED", "preflight incomplete"}, {"task_enforcement", "BLOCKED", "preflight incomplete"}} }
 memory := enforcementCheck("memory_enforcement", "MEMORY_ENFORCED", memoryFixture)
 if memory.Status != "PASS" { return []result{memory, {"task_enforcement", "BLOCKED", "memory enforcement did not pass"}} }
 return []result{memory, enforcementCheck("task_enforcement", "TASKS_ENFORCED", tasksFixture)}
}

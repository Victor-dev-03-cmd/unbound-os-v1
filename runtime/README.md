# UNBOUND Runtime — first lightweight adapter slice

19 lightweight profiles (metadata), four fixed diagnostic adapters. The existing /kits page now displays lightweight candidates first for the 12 previously registered languages, with older APT plans labeled optional compatibility. No Node.js requirement. No tool installs or automatic execution.

From workspace/:

    (cd ../runtime && GOPROXY=off GOTOOLCHAIN=local go test -v ./... && GOPROXY=off GOTOOLCHAIN=local go run ./cmd/probe python)

Expected PASS: python and 42. Replace python with quickjs, tcc or esbuild to manually probe a trusted already-installed tool; NOT FOUND means missing. These probes use fixed trusted source, not project files. Only run with a trusted PATH and trusted installed executables. No shell, fixed arguments, temporary working directory, capped captured output and five-second command timeout; these are not OS isolation or full process-tree resource enforcement. esbuild check is a basic transpilation smoke test, not a type check. No browser Run endpoint yet. Arbitrary student source must wait for isolated runner. No claim of 2 GiB performance yet.

Linux Go 1.23.2: runtime four tests PASS (0.004s), race PASS (1.035s), vet pass, actual Python fixed fixture returns 42; QuickJS/TCC/esbuild not found and untested. Workspace 22 tests PASS (0.060s), vet and build pass against existing source. Owner retest pending. Additional language profiles are not working compiler adapters.

## Trusted runtime benchmark v0

Linux only. Requires existing GNU time at /usr/bin/time and trusted installed executables on PATH. From runtime/:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go build -o /tmp/unbound-benchmark ./cmd/benchmark
    /tmp/unbound-benchmark

Use a different output path if /tmp/unbound-benchmark already exists. The report includes three sequential fixed-fixture samples per adapter, GNU time peak RSS (KiB), user/system CPU seconds, and elapsed milliseconds including fixture setup, GNU time wrapper, validation and cleanup. The medians are not cold-cache measurements. Peak RSS is not aggregate process-tree RAM; CPU seconds have coarse precision. TCC combines compilation and execution, esbuild transpiles without running JS; these are not interchangeable workloads. No arbitrary code, no browser execution, no automatic installs. Process-group cancellation on command timeout is a best-effort control, not sandboxing. Missing or failed tools are explicit and the CLI exits nonzero when any fails.

Owner confirmed all four original fixed fixtures PASS on Ubuntu 24.04 amd64, installing quickjs 2021.03.27-1, tcc 0.9.27+git20200814.62c30a4a-1, esbuild 0.20.1-1ubuntu0.3: 7193 kB download, 25.2 MB additional disk, no new dependencies or other upgrades/removals. These package versions are diagnostic only. Container Go 1.23.2: seven runtime tests PASS (0.003s), race PASS (1.042s), vet/build pass; real Python three-run median RSS 4992 KiB and elapsed 7.850749 ms. Other tools not installed in container, explicitly NOT FOUND. Owner benchmark pending. No physical 2 GiB or full project benchmark yet.

## Resource inventory and advisory admission (UNB-04)

From runtime/ run:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go run ./cmd/resources --budget-mib 128

Reads Linux /proc/meminfo once; reports host total/available RAM and swap, OS/architecture/logical CPUs. Initial policy uses 512 MiB minimum estimated host headroom after a requested job budget, max 512 MiB hypothetical job budget, and one active lease per shared Admission instance. No runtime launched, no RAM reserved, no kernel settings changed. ALLOW is advisory only. A 128 MiB default is a provisional diagnostic choice, not measured maximum. The gate is not wired into probes or Workspace yet. No cgroup awareness, continuous monitoring, disk/CPU enforcement, cross-process admission, or sandbox. Do not expose student execution based on this check. Memory availability can change immediately. Fail closed on invalid or unavailable inventory; DENY is an expected possible result.

Container Go 1.23.2: full runtime 10 tests PASS (0.002s), race PASS (1.013s), vet/build pass; live host inventory and 128 MiB advisory ALLOW. Concurrent admission test allowed one of 32 requests. Owner test pending. Owner benchmark samples preserved under runtime/benchmarks/; no actual 2 GiB certification.

## Isolation capability preflight (trusted diagnostics only)

From runtime/ in the normal unprivileged desktop session:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go run ./cmd/isolation-check

Checks two independent candidate mechanisms. The fixed Python namespace fixture uses distro /usr/bin/bwrap, checks distinct mount/PID/network/IPC/user/UTS namespace IDs, hidden disposable /tmp sentinel, read-only /usr, loopback-only interfaces and writable private /tmp. The fixed systemd user transient service fixture reads its own cgroup-v2 memory.max (128 MiB), memory.swap.max (0), pids.max (32), and CPU quota (one CPU equivalent). The service requests an 8-second runtime limit and control-group cleanup; cleanup, limit enforcement under stress and combined sandbox operation have not been validated. No student code accepted, no project mounts, no sudo, no persistent policy changes. The 15-second diagnostic wrapper timeout is not an untrusted process-tree sandbox. PASS for both is only a prerequisite; student_execution remains DISABLED even then. MISSING/BLOCKED and nonzero exit are expected on unsupported environments. If bwrap is missing, inspect the distro package candidate before installation. Do not disable AppArmor or other global security controls. Ubuntu 24.04 user-namespace restrictions may block the probe.

Container: existing ten tests and two new diagnostic-policy tests pass, vet/build pass; actual namespace probe MISSING (bwrap absent), cgroup probe BLOCKED (no user manager bus). No successful live isolation test in container. Owner preflight pending. Owner previous resource tests 10/10 PASS (0.003s), host total 3924888 KiB, available 1445176 KiB, swap total 12582904 KiB, swap free 10171244 KiB; advisory 128 MiB ALLOW. These are snapshot values, not reservations. Next: actual combined isolated execution and cleanup tests before any browser Run endpoint.

## Combined isolation diagnostic

Owner reactivated Ubuntu's packaged bwrap-userns-restrict profile after rollback and confirmed both independent preflight checks PASS, with kernel.apparmor_restrict_unprivileged_userns=1. No further host policy change needed for this test. The same isolation-check command now attempts a third combined fixed Python diagnostic only when both independent checks pass. It runs bubblewrap within a systemd user transient service, verifies namespace separation, hidden sentinel, read-only /usr, private /tmp, loopback-only interfaces, cgroup settings and zero effective capabilities in the same fixture. Read-only /sys/fs/cgroup mount is diagnostic-only, not a student runtime mount. 13 tests, vet and build pass in Linux Go 1.23.2. Container independent probes MISSING/BLOCKED, combined correctly BLOCKED, exit 1; owner combined live test pending. No stress enforcement or cleanup validation, no student code, no new packages or security changes. Student execution remains DISABLED even if all three pass.

## Opt-in actual limit enforcement diagnostics

Owner confirms all 13 tests pass and all three combined preflight checks PASS on Ubuntu 24.04. AppArmor profile remains loaded. Student execution remains disabled.

From runtime/, run after saving other work:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go run ./cmd/isolation-check --enforcement

The optional flag runs two additional trusted fixed fixtures only after all three preflights PASS and fresh advisory host-memory admission succeeds. Memory fixture verifies 128 MiB cgroup limit, refuses low finite ancestor memory headroom, then attempts a bounded 160 MiB allocation in one disposable child with raised OOM score. Expected: kernel SIGKILL of that child and increased memory.events.local oom_kill, with OOMPolicy=continue. This intentionally causes a test-local OOM event and may add a kernel log entry; no student code or actual project data. If it fails, task fixture is blocked. Task fixture attempts at most 32 forks under TasksMax=32, verifies EAGAIN and pids.events max increment, terminates and reaps its own children, verifies their PID paths absent. Each runs in a separate transient unit with existing 8s runtime and 128 MiB memory limits. These are finite diagnostics, not production sandboxing; advisory headroom and ancestor checks are not guarantees against concurrent host pressure. No changes to host security policy or package installation. No arbitrary student code. Full CPU throttling, timeout/cgroup-wide cleanup and production isolation remain pending. The original command without the flag stays non-stress.

Container Go 1.23.2: 15 tests pass (runtime 0.002s, isolation-check 0.002s), race PASS (1.042s and 1.008s), vet/build PASS. Container bwrap absent and systemd user bus unavailable; --enforcement exits 1 with both new probes BLOCKED and student_execution DISABLED. Actual enforcement pending owner validation.

## CPU and timeout lifecycle diagnostics

Owner confirms 15/15 automated tests PASS and all five isolation/enforcement results PASS (namespaces, cgroup_limits, combined, memory_enforcement, task_enforcement) for commit 1e0fc3dbfaa2d0876372eb0f0efd8fde2059a048. Student execution remains disabled.

From runtime/:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go run ./cmd/isolation-check --lifecycle

This opt-in flag reruns the three non-stress preflight checks but does not repeat the intentional OOM/task stress tests. A 128 MiB advisory admission is required. A 1.5-second fixed Python busy loop under 25% of one CPU equivalent must observe increased cpu.stat nr_throttled. If that passes, a fixed parent and one child sleep under a separate randomly named transient service with RuntimeMaxSec=3s and TimeoutStopSec=1s, retaining 128 MiB RAM and 32-task limits. Success requires the expected fixture marker, nonzero systemd-run exit, Result=timeout, MainPID=0, ControlPID=0 and the identified cgroup empty or removed. Failed unit is retained for inspection, then stop/reset-failed attempted only for that exact disposable name; administrative reset is best-effort, not a verified outcome. No project mounts or user source. No persistent policy changes. A timeout or failure is not silently accepted as a passing test.

Linux Go 1.23.2: 17 automated tests PASS (both packages 0.002s), race PASS (1.052s and 1.010s), vet/build PASS. Live container preflight MISSING/BLOCKED (bwrap absent, user manager unavailable), both lifecycle probes correctly BLOCKED, exit 1. Owner live lifecycle tests pending. No arbitrary code execution, sandbox certification, storage or output enforcement under untrusted workloads; continue toward a restricted source runner only after validation. Reference: https://www.freedesktop.org/software/systemd/man/256/systemd-run.html and https://docs.kernel.org/6.7/admin-guide/cgroup-v2.html .

## Trusted source runner pilot (Python and QuickJS)

Owner confirms 17 automated tests PASS, all five --lifecycle results PASS (including CPU enforcement and timeout cleanup) at beafde0a373d237ca7674f3d7a9ed82634713c94. Earlier five memory/task checks PASS. Fixed diagnostics are not sandbox certification.

New cmd/run-source accepts explicit --trusted python|quickjs and a single source file via stdin, max 64 KiB UTF-8. No root, no automatic installation or Studio endpoint. From runtime/ as the regular desktop user:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    printf 'print(sum(range(1, 11)))\n' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted python
    printf 'console.log(Array.from({length:10}, (_, i) => i + 1).reduce((a,b) => a+b, 0));\n' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted quickjs

Expected stdout 55 for each; JSON PASS only when execution and service inactive-state check succeed. Pilot stages a read-only private copy, verifies namespaces, no effective caps/no-new-privileges, readonly root/source/usr, bounded 8 MiB private tmpfs, no cgroup or user session mount, then execs selected fixed distro binary. Requests 128 MiB memory, no swap, 32 tasks, 100% CPU, 5s runtime, 1s stop grace, 8 MiB file limit, no core dumps, 16 KiB capture per stream. Stops unique service and checks inactive and zero main/control PIDs; not direct proof of empty cgroup per run. Output overflow cancels wrapper and requests service stop. No fallback to unsandboxed host execution. Advisory gate is process-local, not shared across CLI invocations. Run sequentially. Runtime limits are provisional, not universal. Read-only /usr includes host installed content; no dedicated minimal rootfs, seccomp syscall policy or hostile-job security certification. No project tree, real student code, third-party code, imports beyond available runtime, interactive input, or publication. Use only the supplied trusted examples for current acceptance. User may report errors without changing AppArmor or other settings.

Container Linux Go 1.23.2: 21 tests PASS, race/vet/build PASS. Source pilot live isolation not tested (container lacks bwrap and usable user manager; root refused). Owner live smoke pending. No new packages or OS changes. References: https://manpages.ubuntu.com/manpages/noble/man1/systemd-run.1.html and https://manpages.debian.org/bookworm/bubblewrap/bwrap.1.en.html .

## Trusted compiler adapter pilots: TCC and esbuild

Owner confirms 21/21 automated tests PASS at 8c2f88e7d08466dd13928d5b927f24d0b0bdfbac. Python and QuickJS source pilots both PASS with stdout "55\n", empty stderr and service_inactive=true. This is a trusted-source acceptance result only.

The same manual runner now accepts tcc (compile and run a single staged main.c) and esbuild (TypeScript transform only, no type checking, bundling or JS execution). Both use the existing read-only source and resource/isolation policy. esbuild reads staged source through stdin, writes transformed JS to stdout, and does not read the user's project configuration. Fixed absolute tool paths and allowlisted adapter IDs; no arbitrary commands. No new packages. Prior distro tool versions already documented. From runtime/:

    printf '%s\n' '#include <stdio.h>' 'int main(void) { int sum=0; for(int i=1;i<=10;i++) sum+=i; printf("%d\n",sum); return 0; }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted tcc
    printf '%s\n' 'const answer: number = 55; console.log(answer);' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted esbuild

Expected TCC stdout 55 newline; esbuild stdout contains JavaScript with answer = 55 and console.log, no type annotation. Both should report PASS and service_inactive=true. TCC header/linker availability and live esbuild transform under isolation remain owner test requirements. Existing Python/QuickJS unchanged. Linux Go 1.23.2: 22 tests PASS, race/vet/build PASS, embedded Python verifier syntax compile PASS. No live new adapter run in container. Same provisional 128 MiB/32 tasks/5s limits, 16 KiB per stream, 8 MiB tmpfs. Only the supplied trusted examples, sequentially; not an untrusted-code boundary or Studio Run endpoint. No host policy changes. Reference: https://bellard.org/tcc/tcc-doc.html and https://esbuild.github.io/content-types/.

## TypeScript trusted execution pipeline

Owner confirms 22/22 tests PASS at 87ddfd94d1ce6aad48326d29ab115724bfb019f2. TCC compile-and-run stdout "55\n"; esbuild transform stdout "const answer = 55;\nconsole.log(answer);\n"; both empty stderr and service_inactive=true. Together with prior Python/QuickJS acceptance, all four trusted adapter modes are PC-verified (TypeScript transform only at that commit).

New explicit typescript mode checks both distro binaries, transforms staged source with esbuild into an exclusive private tmpfs .mjs file, then executes that file as a QuickJS ES module only if the transform succeeded. Both stages share one transient service and unchanged resource/isolation limits. Existing esbuild transform-only mode unchanged. No shell or host-side intermediate artifact. From runtime/, sequentially as the normal desktop user:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    printf '%s\n' 'const values: number[] = [10, 20, 25];' 'console.log(values.reduce((a,b) => a+b, 0));' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted typescript
    printf '%s\n' 'const broken: number = ;' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted typescript

Expected first PASS stdout 55 newline and service_inactive=true; second ERROR with parser diagnostic and nonzero exit, no JavaScript execution, service_inactive=true. No type checking, bundling, package resolution, Node/browser compatibility or general TS language-version certification. Pilot only for supplied trusted examples; no arbitrary student code or Studio endpoint. Old QuickJS package compatibility and security limitations remain. No installation or policy changes.

Linux Go 1.23.2: 23 tests PASS (runtime 0.008s, isolation-check 0.006s, run-source 0.006s), race PASS (1.013s, 1.011s, 1.051s), vet/build PASS. Embedded Python verifier syntax compiled; separate mocked Python branch check confirms dispatch after successful transform and no dispatch on CalledProcessError. Mock test is not real compiler execution. Container lacks esbuild, qjs, bwrap; live pipeline pending owner. Resource budget remains provisional 128 MiB/32 tasks/5 seconds shared by both stages. Reference: https://esbuild.github.io/content-types/ and https://bellard.org/quickjs/quickjs.html .

## SQLite trusted SQL pilot and TypeScript diagnostic cleanup

Owner confirms 23/23 automated tests PASS at 4f9c2a596667ed1ba01acc692032015a520f6921. TypeScript pipeline returns 55 newline, empty stderr, service_inactive=true. Invalid TypeScript returns ERROR, empty stdout, esbuild Unexpected ";" diagnostic, exit 1 and service_inactive=true. Python CalledProcessError traceback was redundant. Now the wrapper checks compiler returncode and exits 1 directly on nonzero, retaining compiler stderr and preventing QuickJS dispatch.

New sql mode uses fixed /usr/bin/sqlite3, staged stdin, -batch -bail -safe -init /dev/null :memory:. This is a disposable database, not UNBOUND Base or a persistent project database. SQLite CLI safe mode restricts certain file/shell/extension operations; it is not a complete sandbox or untrusted-code security certification. Existing resource and isolation parameters unchanged. From runtime/ as regular user:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    printf '%s\n' 'CREATE TABLE scores(value INTEGER);' 'INSERT INTO scores VALUES (10),(20),(25);' 'SELECT SUM(value) FROM scores;' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted sql
    printf '%s\n' 'SELECT SUM(value) FROM scores;' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted sql
    printf '%s\n' 'const broken: number = ;' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted typescript

Expected SQL first PASS stdout 55 newline; second ERROR no such table (fresh database). Third expected ERROR with esbuild syntax diagnostic but no Python CalledProcessError traceback. Each should verify service inactive. Use only supplied trusted samples sequentially; no third-party/student code. Missing sqlite3 means BLOCKED, not an installation request. No OS changes.

Linux Go 1.23.2: 24 automated tests PASS (runtime 0.002s, isolation-check 0.005s, run-source 0.002s), race PASS (1.013s, 1.021s, 1.013s), vet/build PASS. Embedded verifier syntax and mocked TypeScript success/failure dispatch checks PASS. Container lacks sqlite3 CLI and live isolation capability; SQL live tests and clean compiler diagnostic pending owner. Same provisional 128 MiB, 32 tasks, 5-second limits. Reference: https://www.sqlite.org/cli.html .

## Trusted C++ adapter pilot

Owner confirms 24/24 automated tests PASS at 63d5c178d6f2813ba15ef970af548eb6bdf87b53; SQL stdout 55 newline; fresh SQL job reports no such table: scores; invalid TypeScript yields clean esbuild diagnostic without Python traceback. All three verify service_inactive=true. Negative tests exit 1 as intended.

New cpp mode stages main.cpp read-only, invokes fixed /usr/bin/g++ with -std=c++17 -O0 -fdiagnostics-color=never and writes executable to private /tmp/program. Executes only on compiler success; compiler failure exits 1 without wrapper traceback. Both stages share existing resource and isolation settings. From runtime/, as regular desktop user, sequentially:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    printf '%s\n' '#include <iostream>' 'int main() { int sum=0; for(int i=1;i<=10;i++) sum+=i; std::cout << sum << "\n"; }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted cpp
    printf '%s\n' 'int main() { return ; }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted cpp

Expected positive stdout 55 newline, negative compiler diagnostic with empty stdout, both service_inactive=true; missing g++ is BLOCKED. C++17 and -O0 selected for initial learning fixtures, not general C++ compatibility or optimization policy. Existing 128 MiB memory, 32 tasks, 5-second runtime, 8 MiB private tmpfs, 16 KiB output per stream unchanged. Larger C++ builds may exceed budget. No installation, host settings change, project mounts, multi-file builds, or untrusted student code.

Container: 25 automated tests PASS (0.002s/0.003s/0.002s), race PASS (1.009s/1.013s/1.009s), vet/build PASS, Python verifier syntax PASS. Real G++ positive and negative branch tested on trusted samples with only source/output paths redirected to disposable host-container directory; not an isolated run. Positive 55 newline; GNU time maximum RSS 51580 KiB and elapsed 0.34s for this single host-container invocation, not aggregate process-tree memory or owner measurement. Negative exit 1 with compiler error and no traceback. Live isolated C++ acceptance pending owner; container bwrap unavailable. No security certification.

## Trusted Rust compiler adapter pilot

Owner confirms 25/25 automated tests PASS at 5479cc03498802bd548438c1e221edf084680950; C++ compile-and-run stdout 55 newline, invalid C++ compiler diagnostic, empty stdout, both service_inactive=true. Six language pilots now owner-verified.

New rust mode invokes fixed distro /usr/bin/rustc on staged read-only main.rs, edition 2021, opt-level=0, debuginfo=0, codegen-units=1, no Cargo or dependency downloads, executable in private /tmp. Compile failure exits 1 without wrapper traceback; native executable is dispatched only after successful compilation. Single codegen unit limits codegen parallelism but does not guarantee low memory. Rust-specific provisional limits: 512 MiB MemoryMax and matching advisory admission budget, 15s RuntimeMaxSec, 22s wrapper deadline, 32 MiB private tmpfs, 16 MiB per-file limit; same one CPU equivalent, 32 tasks, no swap, 16 KiB per-stream capture. All prior adapter settings unchanged (regression test). 512 MiB system headroom policy remains, so Rust admission requires at least 1024 MiB available host RAM; DENY/BLOCKED under low memory is correct. These limits are not measured Rust memory consumption. No fallback to rustup home directories or host execution.

From runtime/, regular user, sequentially:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    /usr/bin/rustc --version
    printf '%s\n' 'fn main() { let sum: i32 = (1..=10).sum(); println!("{}", sum); }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted rust
    printf '%s\n' 'fn main() { let n: i32 = "bad"; }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted rust

Expected positive 55 newline, negative compiler type diagnostic, both service_inactive=true. Missing distro rustc, insufficient RAM, toolchain incompatibility or compiler resource failure must be reported; do not silently install or enlarge budgets. No security changes, packages or new runtime exposure. Only supplied trusted examples. No arbitrary student code or Studio integration.

Linux container Go 1.23.2: 26 tests PASS (runtime 0.002s, isolation-check 0.008s, run-source 0.003s), race PASS (1.016s/1.025s/1.058s), vet/build PASS, embedded Python syntax and mocked Rust success/failure dispatch PASS. Container rustc absent; no actual Rust compilation or live isolation tested here. Owner positive/negative acceptance and actual resource feasibility pending. Reference: https://doc.rust-lang.org/rustc/codegen-options/index.html .

## Rust native compiler installation and linker correction

Owner installed distro rustc 1.75.0+dfsg0ubuntu1-0ubuntu7.4 plus libstd-rust-1.75 and libstd-rust-dev: 64.3 MB download, 272 MB additional disk, zero upgrades/removals. Rustup 1.96.0 retained. Positive isolated Rust fixture failed with "linker cc not found"; negative fixture correctly returned E0308 mismatched types. Both service_inactive=true. Likely cause: Ubuntu cc alternatives symlink resolves via /etc/alternatives, which the current sandbox deliberately does not mount; exact host symlink not yet inspected. Fix sets rustc -C linker=/usr/bin/gcc explicitly, adds host GCC executable dependency preflight, updates Rust command regression assertion. No host symlink changes, /etc mounts, package installation, resource budget changes, or isolation relaxation. GCC and linker availability inside the sandbox still require owner acceptance. Full Go suite and actual Rust link retest pending; current assistant container cannot access repository network or run rustc. Do not claim new full-suite PASS. Reference: https://doc.rust-lang.org/rustc/codegen-options/index.html#linker .

From runtime/, verify /usr/bin/gcc --version, git pull --ff-only origin main, GOPROXY=off GOTOOLCHAIN=local go test -v ./..., then repeat existing trusted positive Rust fixture and negative E0308 fixture. Missing GCC is BLOCKED rather than a request to install additional packages. Student execution remains disabled.

## Owner Rust link PASS; trusted Go adapter pilot

Owner confirms 26/26 automated tests PASS after fedea7d180c3c1e5b9a12d562436b89fad4c2878. GCC 13.3.0 available; valid Rust source now PASS stdout 55 newline, empty stderr, service_inactive=true. Prior negative E0308 check passed before linker correction. Seven trusted language pilots owner-verified.

New Go mode chooses fixed /usr/local/go/bin/go or /usr/bin/go, using only existing read-only /usr mount. No home mount or auto-download. Single staged main.go; GOENV=off, GOTOOLCHAIN=local, GOPROXY=off, GOSUMDB=off, GO111MODULE=off, CGO_ENABLED=0, GOMAXPROCS=1, GOTELEMETRY=off, private cache and work directory, go build -p=1 -trimpath -buildvcs=false -ldflags=-s -w; exec only on successful build. Go-specific provisional memory/admission 512 MiB, 45s service/52s wrapper, 128 MiB tmpfs and 32 MiB file limit; one CPU equivalent, 32 tasks, no swap, 16 KiB per output stream unchanged. Other adapter limits unchanged. At least 1024 MiB estimated available host RAM required. No module downloads, cgo, shared cache, full Go project support, arbitrary student code or Studio endpoint. No new package or OS changes.

Container Go 1.23.2, fresh private cache fmt sample: output 55, GNU time peak RSS 235304 KiB, 7.93s elapsed, cache 30 MiB after build. Not process-tree aggregate, peak storage, or isolated/owner measurement. Exact new helper/test files tested standalone with reproduced installed() dependency: 1 test PASS (0.002s), vet PASS. Embedded Go dispatch syntax and real Go compiler positive/negative branch tests PASS with disposable redirected paths, outside sandbox. Full repository integration tests, live isolation, and owner performance not verified here. From runtime/ as normal user, sequentially:

    git pull --ff-only origin main
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    command -v go
    go version
    printf '%s\n' 'package main' 'import "fmt"' 'func main(){s:=0;for i:=1;i<=10;i++{s+=i};fmt.Println(s)}' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted go
    printf '%s\n' 'package main' 'func main(){var n int = "bad"; _ = n}' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted go

Expected positive stdout 55 newline; negative compiler diagnostic with empty stdout, exit 1; both service_inactive=true. Report missing toolchain or low RAM instead of modifying host policy. Reference: https://pkg.go.dev/cmd/go and https://go.dev/doc/toolchain .

## Linuxbrew Go toolchain compatibility pilot

Owner reports Go 1.27.1 Linux amd64, canonical Linuxbrew Cellar/go/1.27.1/libexec root (282 MiB rounded du -sh), Go command not a dynamic executable, available memory 1.5 GiB rounded (snapshot). Earlier full 27 tests PASS, both Go fixtures BLOCKED due to unsupported installation path. Existing Go installation reused rather than duplicating it. Fixed conventional /usr/local/go/bin/go and /usr/bin/go remain preferred; if absent resolve only /home/linuxbrew/.linuxbrew/bin/go and accept the canonical versioned numeric Cellar/go/<version>/libexec/bin/go layout (optional numeric brew revision), validate root, src directory and linux_amd64 compile/link executables. Bind only that libexec tree read-only to /opt/unbound-go before remounting root read-only. Guest verifies the read-only mount and absence of /home/linuxbrew, sets GOROOT=/opt/unbound-go and uses fixed guest executable. Resolved host tool selected once for launch. No PATH-based arbitrary mount, no whole Linuxbrew prefix or home directory, no shared cache, no downloads or security policy changes. This is still a trusted operator-installed toolchain pilot, not a provenance check or hostile-code boundary; subtool dynamic dependencies and relocation compatibility unverified. Go limits unchanged (512 MiB, 45s, 128 MiB tmpfs). Additional disk copy not needed. New exact helper and helper test files pass two standalone tests (0.002s), vet and embedded Python branch syntax compile in Go 1.23.2 container; existing installed() reproduced for harness. Full integration tests and actual relocated Linuxbrew compile NOT tested in container; owner acceptance pending. Use same trusted positive and negative Go fixtures from previous section after git pull and go test. No new packages.

## Owner Linuxbrew Go acceptance; trusted Java adapter pilot

Owner positive Go fixture PASS stdout 55 newline, empty stderr and service_inactive=true; invalid Go fixture ERROR with type diagnostic, empty stdout, exit 1 and service_inactive=true, after Linuxbrew compatibility change. Latest full suite output at 8d87101 not supplied; previous 27 tests at 644a20c verified. Eight trusted language pilots accepted on owner PC.

New java mode selects fixed Ubuntu/Debian amd64 OpenJDK 21 or 17 javac and matching java executable, checks canonical JDK-specific /etc/java-<version>-openjdk directory and java.security presence. The distro JDK uses symlinks to this config directory, so bind only that matching directory read-only at its original path (not whole /etc or home); guest verifies read-only config. No certificate store or additional host mounts. Single staged Main.java, no package declaration, class Main with static main, compile to private /tmp/classes with annotation processing disabled, empty sourcepath and private classpath; execution only after javac succeeds. Compiler and JVM flags Xms16m/Xmx96m, ActiveProcessorCount=1, SerialGC, disabled perfdata/attach, headless, private tmp. Java provisional 256 MiB job/admission, 15s service/22s wrapper, 32 MiB tmpfs, 8 MiB per file, same 32 tasks/one CPU/no swap/16 KiB output per stream. Other adapters unchanged. No Maven/Gradle, downloads, GUI, external JARs, untrusted source or Studio endpoint. Config mount is a deliberate narrow exposure of operator-installed JDK configuration, not a hostile-code certification. Non-distro JDKs unsupported.

Container exact helper and test hashes checked; standalone helper test PASS (0.001s) and vet PASS with reproduced installed() dependency; embedded Python branch syntax compiled. Actual OpenJDK 21 branch positive stdout 55 newline, peak RSS 95244 KiB and elapsed 1.12s for single compile-and-run invocation with redirected disposable paths, read-only assertion replaced by directory existence for container test. Negative fixture compiler incompatible types, exit 1; no execution. These are unsandboxed tests, not aggregate process-tree RSS or owner measurements. Full integration and live isolated JDK config mount unverified. From runtime/ normal user:

    git pull --ff-only origin main
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    printf '%s\n' 'public class Main { public static void main(String[] args) { int sum=0; for(int i=1;i<=10;i++) sum+=i; System.out.println(sum); } }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted java
    printf '%s\n' 'public class Main { public static void main(String[] args) { int n="bad"; } }' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted java

Expect positive PASS 55 newline; negative ERROR type diagnostic; both service_inactive=true. If BLOCKED do not install packages yet. References: https://docs.oracle.com/en/java/javase/21/docs/specs/man/java.html and https://docs.oracle.com/en/java/javase/21/docs/specs/man/javac.html .

## Owner Java acceptance; trusted PHP CLI pilot

Owner confirms 29/29 automated tests PASS at 4ee58b0ec10f0f957e1c5f325d62bb48ce1a6b13, including Linuxbrew Go mount and Java helper tests. Valid Java returns 55 newline, empty stderr; invalid Java gives incompatible types diagnostic, empty stdout and exit 1. Both service_inactive=true. Nine primary language pilots owner-verified.

New php mode selects fixed versioned /usr/bin/php8.3, php8.4, php8.2, php8.5 (in that order, Ubuntu 24.04 first); missing CLI returns BLOCKED. Uses staged main.php, -n to ignore INI configuration, initial memory_limit=32M, display_errors=stderr, log_errors=0, html_errors=0, fixed -f invocation. No added mounts or host config. PHP's own memory setting is not a hard security limit; existing cgroup job budget 128 MiB, 5s service/12s wrapper, 8 MiB tmpfs/file, 32 tasks, one CPU, zero swap, 16 KiB per-stream capture remain unchanged. No Composer, PHP-FPM, web server, loaded INI extensions or full PHP web application support. Built-in modules depend on the distro build. Only trusted samples; no arbitrary student code or Studio endpoint.

Container: exact new helper and helper test files PASS standalone (0.002s), vet PASS with reproduced installed() dependency. Embedded Python dispatch syntax PASS. PHP 8.4.24 CLI actual positive and negative branch tests with only source path redirected to private disposable container directory, outside sandbox. Positive exit 0 stdout 55 newline, no PHP stderr; GNU time peak RSS 8960 KiB, elapsed 0.01s; negative exit 255, empty stdout, parse error, peak RSS 8832 KiB, elapsed 0.01s. Not aggregate process-tree memory, isolated run or owner performance. Full repository integration and live owner PHP availability/execution pending. No packages installed or global security changes. From runtime/ normal user, sequentially:

    git pull --ff-only origin main
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    printf '%s\n' '<?php echo array_sum(range(1,10)), "\n";' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted php
    printf '%s\n' '<?php $broken = ;' | GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --trusted php

Expect positive PASS stdout 55 newline, negative ERROR parse diagnostic and empty stdout, both service_inactive=true. If BLOCKED report output and do not install automatically. References: https://www.php.net/manual/en/features.commandline.options.php and https://www.php.net/manual/en/errorfunc.configuration.php .

## Primary trusted language acceptance milestone and regression suite

Owner confirms PHP 8.3.6 CLI (Ubuntu package 8.3.6-0ubuntu0.24.04.14) installed with four dependencies, 3,080 kB download and 16.7 MB additional disk, zero upgrades/removals. Installer created phpsessionclean.timer enablement symlink; no web server or FPM installed. At 0f0dc373070cb66f6b9782ca8f9c33fe93764b83 all 30 Go tests PASS, PHP positive stdout 55 newline and empty stderr, negative parse error with empty stdout, both service_inactive=true. All ten primary trusted single-file language pilots accepted individually on owner PC. This is not OS completion, hostile-code certification, or all language/project support.

New runtime/acceptance.py builds existing runner once in private temporary directory using local Go and offline dependency settings, then sequentially invokes 10 fixed trusted positive fixtures and 10 negative fixtures. Checks exit code, JSON schema, exact positive stdout, empty positive stderr, negative diagnostic substring, empty negative stdout and service_inactive=true. SQL negative checks a fresh in-memory DB. Stops on first FAIL/BLOCKED or interrupted invocation. No additional dependencies or package installs, resource/isolation changes, arbitrary source input or browser endpoint. Diagnostic strings can differ across compiler versions/locales; a mismatch needs investigation, not automatic security relaxation. Service inactive check is not proof of hostile-code cleanup. Test from runtime/ as normal desktop user:

    python3 -B -m unittest -v test_acceptance
    python3 -B acceptance.py

Container six Python unit tests PASS (0.002s), py_compile PASS; mock runner verifies 20 sequential cases and immediate stop on failure/block. Mock output is not live acceptance. Actual combined suite pending owner. Existing runner source unchanged. Individual language pilot acceptance already documented. Extended profiles and Studio integration remain planned.

## Unified live acceptance PASS; cooperative cross-process admission

Owner confirms at 8c72f9f9d56ac3b1f268c4628b1f85a7bb295cc2 all six Python acceptance unit tests PASS (0.003s) and the actual sequential 20/20 positive/negative fixture checks PASS across ten primary languages. Mock FAIL/BLOCKED messages during unit tests were expected, not live failures. This completes primary trusted single-file runtime acceptance, not OS completion or hostile-source certification.

New cooperative Linux per-UID flock gate for run-source. Before advisory RAM admission and staging, open the fixed /run/user/<uid> directory with O_NOFOLLOW and require operator ownership and mode 0700. Open relative unbound-source.lock with openat, O_NOFOLLOW/O_CLOEXEC/O_NONBLOCK, require regular file, owner, mode 0600 and single hardlink; acquire exclusive nonblocking flock. Contention returns BLOCKED before service creation. Hold until supervising execute() returns after existing stop/inactive verification. Persistent empty lock file is intentionally not unlinked; no changes to resource budgets or namespace configuration. Not a machine-wide or adversarial gate: cooperating same-UID processes only, lock releases if supervisor dies even if service has not yet stopped; failed cleanup also releases lock. Existing transient service deadlines remain. Not yet safe to expose arbitrary student source through Studio. Other versions/processes can bypass this cooperative gate. Normal desktop /run/user/<uid> required, no permissive fallback.

Container Go 1.23.2 exact helper/test files: two tests PASS (0.011s), race PASS (2.024s), vet PASS. Real separate-process flock contention, subsequent reacquisition, unsafe directory/symlink/hardlink rejection tested. Full repository integration and live regression after gate pending owner; runner integration is two statements before existing memory admission. From runtime/ normal desktop user:

    git pull --ff-only origin main
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    python3 -B acceptance.py

Expected 32 Go tests and 20/20 live acceptance checks. Do not chmod/delete lock or runtime directory to bypass a BLOCKED result. No new packages, global security settings, or Studio endpoint changes.

## Owner cooperative lock PASS; session-persistent pending job record

Owner confirms at 1e8ba0fc115832235e4baaf4f51529ea5d0cafe8 all 32 Go tests PASS (run-source 0.007s), including real cross-process lock and unsafe path tests, and all 20 live runtime acceptance checks PASS. No language regression detected.

New pending-job record uses the existing validated locked inode in /run/user/<uid>/unbound-source.lock. After staging and before launching systemd-run, write the randomly generated validated unit name and sync. Any nonempty record (even malformed) blocks subsequent cooperating invocations after supervisor exit; never overwrite it. Clear the record only after normal supervision (no cancelled/deadline context) and existing service-inactive verification. On interrupted supervision or failed inactive verification retain record and ERROR. Existing resource budgets and isolation unchanged. Empty lock inode retained. This deliberately favors fail-closed admission over automatic availability. No automatic recovery or real service reconciliation yet; do not delete or truncate the file to bypass a block. Runtime directory survives process exit within a session, not necessarily logout/reboot. Same-UID malicious modification and older clients remain outside guarantee; existing inactive check is not proof of complete cgroup cleanup. Pending record may persist even if service already stopped, or on output-cap cancellation. No browser execution enabled.

Container Go 1.23.2 exact job_lock.go and job_lock_test.go: four tests PASS (0.007s), race PASS (3.068s), vet PASS. Separate child writes a pending record and exits without cleanup; next opener rejects it. Tests also verify normal clear/reacquire, invalid unit names and no overwrite. This is actual file/lock testing, not a crashed live service test. Full runner integration and owner regression pending. From runtime/ as normal desktop user:

    git pull --ff-only origin main
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    python3 -B acceptance.py

Expected 34 Go tests and 20 live acceptance checks. If unresolved pending record, stop and report; do not alter permissions or lock contents. No packages or host policy changes.

## Owner pending-job regression PASS; read-only pending inspection

Owner confirms all 34 Go tests PASS at ce234ec70ac04e9f1795e8999b5c706d624026ab (run-source 0.013s), with 20/20 live acceptance checks. No regressions observed. New run-source --inspect-pending mode uses the same private-directory and inode checks and nonblocking exclusive lock, opens read-only without creating files, reads a bounded exact unit record, and queries only the recorded unit using systemctl show. CLEAR means absent/empty record at inspection time; PENDING means valid unresolved record retained (including inactive unit); BLOCKED means lock unavailable, malformed record or other preflight failure. Exit 0 only on CLEAR; otherwise exit 1. service_inactive=false in CLEAR means no service was queried, not a running service. No stopping or clearing operations. A snapshot cannot rule out a delayed launch by an orphaned systemd-run process; no automatic recovery implemented. No arbitrary student execution or Studio endpoint. No package, job budget or namespace changes.

Container exact job_lock.go, pending_inspect.go, pending_inspect_test.go tested alongside existing lock tests with reproduced inactive() and unused control() stub. Seven helper tests PASS (0.009s), race PASS (3.039s), vet PASS. Real lock/file tests; injected systemd state responses, no real systemd inspection in container. Full runner integration pending owner. From runtime/ normal desktop user:

    git pull --ff-only origin main
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --inspect-pending
    python3 -B acceptance.py
    GOPROXY=off GOTOOLCHAIN=local go run ./cmd/run-source --inspect-pending

Expected 37 Go tests, CLEAR before and after 20/20 live acceptance. If PENDING/BLOCKED, report without starting acceptance or modifying the file. Live service crash recovery remains unresolved.

## Owner full batch PASS; trusted Python project and bounded input batch

Owner confirms full combined batch at 27b5ffee0aa6276ca5e1a93cd48bd608da9ea5cf: fresh runtime and Workspace Go suites PASS, six acceptance harness unit tests PASS (0.002s), CLEAR before and after all 20 live language checks PASS. Final banner truncated in pasted output, but all stages completed. This also confirms updated automated single-use confirmation/storage integration tests in full Workspace suite; live duplicate browser POST remains not separately observed.

New coherent implementation batch: shared runtime/projectbundle validates flat ASCII identifier-named .py files, selected entry, max 16 files, 64 KiB/file, 256 KiB total source, 8 KiB UTF-8 input, 2 MiB JSON transport, no NUL, duplicate filenames or traversal. Revision hashes canonical sorted file contents and selected entry, excludes stdin. New CLI --trusted python-project accepts bounded JSON and stages only validated copies in private /tmp staging directory with 0700 directories/0600 files; existing read-only /source bind, namespace checks, job lock, pending record and 128 MiB/5s lightweight limits retained. Fixed Python -I -S -B -u -X utf8 bootstrap inserts /source/project into import path and runs chosen entry via runpy; stdin redirected from staged file, no host input, no TTY. Local modules can shadow standard library as ordinary Python import behavior. No third-party packages, nested directories, live input, host project mounts or artifacts. Data is not intended for secrets; staged copies removed on normal supervisor return.

Studio adds /trusted-project only under existing --enable-trusted-run opt-in, separate from single-file run, editor link for saved identifier-named .py. All saved lowercase .py files are included and displayed, non-Python files excluded; invalid .py names or exceeded quota reject bundle. Entry chosen by opening a saved Python file. Existing private read and project slot used to copy snapshot; manifest revision rechecked on POST; exact Host/Origin/CSRF/form checks, per-mode single-use review confirmation, same diagnostic execution slot and bounded runner result. Input supplied before execution, CRLF normalized, max 8 KiB, not part of code revision. No authentication guarantee or untrusted/shared/public deployment. Existing single-file adapters and other execution flags retained.

Container Go 1.23.2 exact six new bundle/staging/HTTP helper files: three runtime tests (2 bundle + 1 staging) and one Workspace HTTP test PASS under race, vet PASS; existing run_confirmation.go used, runtimeCheckResult reproduced and storage/runner callbacks injected. Real Python bootstrap subprocess with disposable redirected paths: local import/input output 55, invalid module SyntaxError, empty input EOFError. Not isolated hardware acceptance. Exact six tested blob hashes matched. Production wiring, actual storage test, new Python harness dispatch test and whole repo not executed here (GitHub DNS unavailable). Acceptance.py now runs original 20 plus four fixed Python project checks (two positives and two negatives), harness unit tests expected 7, runtime Go expected 40, Workspace expected 32. Full batch run required.

From repository root, normal desktop user, Workspace stopped:
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --full &&
    RUNTIME_CHECK_DIR=$(mktemp -d) &&
    (cd runtime && GOPROXY=off GOTOOLCHAIN=local go build -o "$RUNTIME_CHECK_DIR/run-source" ./cmd/run-source) &&
    chmod 700 "$RUNTIME_CHECK_DIR/run-source" &&
    cd workspace &&
    GOPROXY=off GOTOOLCHAIN=local go run . --base-bin "$(dirname "$NEW_BASE")/unbound-base" --base-dir "$NEW_BASE" --mail-token-file "$TOKEN_FILE" --enable-projects --runtime-check-bin "$RUNTIME_CHECK_DIR/run-source" --enable-trusted-run

Expected 24/24 live checks. New disposable project with main.py: from helper import x; print(x + int(input())); helper.py: x=48. Open main.py, Review and run Python project, input 7, confirm, expect 55 and inactive true. Do not overwrite existing project. Batch further input/output and local Terminal work after results; no arbitrary host shell HTTP exposure, no untrusted execution or automatic pending recovery. No new dependencies or OS policy changes. Preserve all other ecosystem commitments.

## Owner Python multi-file browser PASS; native Terminal command-interface batch

Owner screenshots confirm selected helper.py with no stdout exits PASS; selected main.py with input(7) and absent input emits prompt 7 and EOFError; corrected main.py using from helper import x and print(x + int(input())), helper.py x=48, supplied input 7 produces PASS, stdout 55, empty stderr, service inactive verified true. Live multi-file import, selected entry, pre-supplied input and EOF diagnostic accepted. Full batch output at cb08e7a was not supplied. Previous full batch at 27b5ffe passed.

New tools/unbound_terminal.py local native command interface: languages, status, run --trusted FILE, project --trusted ENTRY with --input or --input-file. Explicit operator-selected absolute existing runner via --runner or UNBOUND_RUNNER; regular executable, no group/other write; normal desktop user only. Python standard library, no extra packages. Single-file adapter chosen by extension; Python project copies all flat identifier-named .py files beside entry, validates 16-file/64 KiB file/256 KiB total/8 KiB input limits, rejects nonregular files and final symlinks; original project directory not mounted. Invokes existing runner with fixed argv, no shell, no arbitrary command execution over HTTP. Formats output after process exit, escapes control characters (except newline/tab), propagates nonzero status, 90-second outer timeout. Existing runner isolation, resource limits and pending job behavior unchanged. Operator must trust the selected runner and all source files; CLI file selection is not a security boundary against concurrent same-UID modification. Output buffering relies on trusted runner's existing bounded streams, not an independent hard cap on the runner process. Not a PTY, streaming terminal, interactive stdin or shell emulator. No host shell HTTP endpoint.

Studio Python project review adds explicit current-entry marker, links to select another file as entry (new review/revision), and clear input() guidance. Existing review tokens and execution semantics unchanged. Tests updated to assert HTML links/labels. Batch quick/full now includes seven Terminal CLI unit tests. Full acceptance builds runner once, original 24 language/project checks, then four native Terminal checks (status CLEAR, single-file 42, project input-file 55, missing input EOFError with inactive true), then existing final pending inspection. All sequential. Private disposable CLI test files only; no original project modifications.

Container: seven Terminal unit tests PASS (0.015s), actual fake runner subprocess validates fixed invocation and JSON rendering; full CLI acceptance harness 4/4 PASS with a fake runner run as non-root. Exact three tested script hashes matched GitHub blobs. No actual isolated runner execution in container; repo clone blocked by DNS. Modified Workspace HTML assertion, acceptance main wiring and full combined integration not executed locally. Owner full batch remains pending. Expected 24/24 runtime checks, 4/4 Terminal checks, seven harness tests, seven CLI tests, runtime and Workspace Go suites and final CLEAR. Production runtime binary unchanged. No packages or OS security policy changes. Controlled recovery, untrusted execution, real interactive terminal/PTY and compiled multi-file projects remain open. Continue coherent batches, not individual manual screenshots.

From current foreground Workspace, Ctrl+C, then:
    cd "$(git rev-parse --show-toplevel)" &&
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --full

Existing private runner is unchanged; optional local usage from root:
    export UNBOUND_RUNNER="$RUNTIME_CHECK_DIR/run-source"
    python3 -B tools/unbound_terminal.py languages
    python3 -B tools/unbound_terminal.py status
    python3 -B tools/unbound_terminal.py run --trusted /path/to/file.py
    python3 -B tools/unbound_terminal.py project --trusted /path/to/main.py --input 7

Use actual paths only; examples are placeholders. Workspace restart as before with existing private Base/token/runner variables. Do not print token, recreate database or weaken permissions.

## Owner batch preflight memory block; bounded acceptance retry

Owner reports b2274fe full batch: runtime Go, Workspace Go, seven harness and seven Terminal unit tests PASS. Initial pending inspection CLEAR. First 15 of 24 actual runtime checks PASS, then Go negative BLOCKED with exact detail insufficient available host memory; remaining eight runtime checks, four Terminal live checks and final pending inspection did not run. This is advisory pre-launch admission, not a compiler failure. Go requires 512 MiB job budget plus 512 MiB reserve (1 GiB MemAvailable); no actual memory snapshot supplied for blocked instant.

Acceptance harness now retries only an exact exit-1 BLOCKED JSON result with this memory detail, empty wrapper/guest stderr and stdout and service_inactive=false. Same fixture, at most six retries with five seconds between attempts (30 seconds total sleep per affected fixture), then original fail-stop behavior. All other blocks, execution errors, cleanup failures, invalid responses and timeouts stop immediately. Every retry passes existing fresh memory and lock checks; no limits reduced, no automatic cache dropping, swap changes, forced process termination or pending recovery. Terminal acceptance remains fail-stop. Four standalone memory retry tests PASS in container with mocked invocation/sleep; exact helper/test hashes verified. Added one harness integration test and updated batch command; full combined suite and actual pressure recovery not yet tested. Repo clone unavailable due to DNS. No production runner or Studio changes, no rebuild or packages required. Close unused apps normally, inspect free -h and rerun full batch as normal user with Workspace stopped; if still blocked, report output and memory snapshot. Expected 12 combined harness/retry unit tests, seven CLI unit tests, 24/24 runtime and 4/4 Terminal live checks, final CLEAR.

## Owner managed service startup PASS; C/C++ compiled multi-file batch

Owner confirms d9dd8ae quick batch PASS: runtime/Workspace suites, 12 acceptance/retry tests, seven native Terminal tests, eight manager tests. Actual systemd user Core, Mail and Workspace startup reports READY and all three active on their expected ports. Existing storage readiness passed. Stop/restart and terminal-close persistence have not yet been separately verified.

New trusted c-project and cpp-project adapters use existing bounded projectbundle transport and private copied staging. Selected identifier-named .c/.cpp file chooses compiler; all matching translation units are compiled and linked in sorted order, with .h (C) or .h/.hpp (C++) headers included. Exactly one main() is required; selection does not change the compiled entry function. No mixed C/C++ link, nested directories, build scripts, custom compiler flags, external dependencies, persistent artifacts or host project mount. Fixed /usr/bin/gcc C11 or /usr/bin/g++ C++17, -O0, colorless diagnostics, compile success required before running /tmp/program, staged stdin supplied only to program. Existing 16-file/64 KiB each/256 KiB total/8 KiB input/2 MiB JSON bounds and 128 MiB memory, 5s service, 8 MiB tmpfs, one CPU, 32 tasks and zero swap unchanged. Larger projects may fail within these pilot limits. Existing Python project mode and ten single-file adapters retained; explicit CLI adapter must match bundle entry. Shared bundle revision covers all included sources and headers. Studio reuses opt-in /trusted-project review, per-review token, CSRF, revision and shared slot; now displays compiled-mode semantics and multi-file link. Native Terminal project command chooses mode by extension. No arbitrary host shell over HTTP or untrusted student/shared/public execution. Real interactive stdin/PTY remains deferred; these modes provide pre-supplied input only.

Actual container: exact projectbundle/bundle.go, compiled.go, compiled_test.go, existing bundle_test.go, cmd/run-source/python_project.go, compiled_project.go and compiled_project_test.go hashes verified; four Go tests PASS with race and vet in isolated partial module (no full runner). Actual fixed compiled verifier branch executed outside sandbox with disposable paths: C and C++ positive local-header/helper/input fixtures each output 55, negative missing identifier rejected, four checks PASS. Full main runner, Workspace route/storage regression, CLI dispatch and acceptance harness integration not executed here; GitHub clone failed DNS. New full batch includes 28 runtime live fixtures (24 prior + four C/C++ project checks), four existing Terminal live checks, 13 harness/retry tests, eight CLI unit tests and eight manager tests. Added actual-storage/HTTP route regression using fake runner, verifies header revision change and replay rejection, C/C++ filtering and header-only entry rejection. No packages or OS policy changes.

Owner: save files, close Studio tabs, ensure no runner job active, then from repository root:
    python3 -B tools/service_manager.py stop &&
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --full &&
    python3 -B tools/service_manager.py start &&
    python3 -B tools/service_manager.py status

Manager start rebuilds runtime and Workspace privately; no manual binary build needed. Expected Acceptance: 28/28 PASS, Terminal acceptance: 4/4 PASS, final CLEAR, full PASS, all three services READY/active. If any failure, stop and inspect; do not bypass pending record or delete databases. Prior startup verified, actual stop/rebuild/start pending. Continue grouped implementation, real interactive terminal and controlled recovery remain unresolved. Preserve all wider ecosystem commitments.

## Owner full compiled batch PASS; native interactive Python line-I/O pilot

Owner confirms full acceptance at f68d8702ea07d33d189f4c0ee24656f0093120a4: Python syntax 11 files PASS; runtime and Workspace Go suites PASS; 13 acceptance/retry, eight Terminal, eight Service Manager unit tests PASS; 28/28 actual language/project live checks (including C/C++ positive and negative) and 4/4 Terminal live checks PASS; initial/final pending inspection CLEAR; all three managed services READY/active after the prior verified managed stop. No actual memory retry needed. Existing compiled project HTTP regression passed as part of Workspace suite; no separate compiled browser screenshot required.

New native CLI interactive --trusted ENTRY (Python flat project only). Existing project snapshot validation is reused; source manifest is written into an anonymous 0600 temporary regular file and passed through an inherited descriptor by execv (replaces CLI, no shell). Runner validates descriptor number, owner, type, mode, unlinked inode, bounded size, Python adapter and empty staged input, reads validated manifest and closes descriptor before child execution. Internal --trusted-interactive-fd is separate from existing --trusted batch modes; python-interactive cannot be selected through the ordinary batch mode or Workspace. Same private read-only source staging and local import bootstrap; unbuffered Python with live stdin instead of staged file. Guest receives only a new pipe, not the host terminal FD. Poll-based input relay bounded at 8 KiB total bytes, closes on EOF or cap; real-time stdout/stderr each limited to 16 KiB raw with UTF-8 sequence preservation, terminal control/format characters and invalid bytes escaped. Output delivered to the local console, not a browser endpoint; console/pipe consumer must drain output normally. No raw terminal control protocol, PTY, host shell, browser interactive endpoint or untrusted execution. Selected new interactive-only limit: 60-second service lifetime and 67-second wrapper timeout; same 128 MiB memory, 8 MiB tmpfs, 32 tasks, CPU, namespace, reserve, lock and pending-record checks. Existing noninteractive time limits and JSON outputs retained. SIGINT/SIGTERM/SIGHUP cancel the interactive supervisor; existing fail-closed behavior retains pending record if supervision interrupted, even if later inactive. Prefer natural completion or Ctrl+D EOF; do not delete a pending record. Controlled recovery still unresolved. No packages, global OS settings, data paths or service-manager changes.

Container tests: reconstructed exact changed runner main and all production run-source dependencies plus resources/projectbundle (GitHub clone DNS unavailable). Go 1.23.2 runner build, vet, ten available Go tests under race PASS (six new interactive tests, existing compiled staging and three bundle tests); these test anonymous manifest, UTF-8/control escaping and output cap, 8 KiB input cap, actual subprocess prompt-before-input 55, fixed argument policy, EOF and cancellation. Actual fixed Python verifier branch with disposable redirected paths: staged-input regression PASS and interactive prompt-before-input 55 PASS outside sandbox. Native CLI nine unit tests PASS (0.013s), changed Python syntax PASS, exact changed tested file hashes matched GitHub blobs. Actual non-root Python CLI exec to new Go runner validates descriptor transport and correctly BLOCKED because bubblewrap absent; internal interactive adapter refused in ordinary batch mode. Six terminal acceptance checks PASS using fake runner with real process I/O, including prompt-before-input and EOF. Full repository tests and real isolated systemd/bwrap interactive execution not run in container. Acceptance main timeout only adjusted from 420 to 720 seconds to cover two additional sequential checks; full batch now 28 runtime and six terminal checks, expected nine CLI tests, existing 13 harness and eight manager tests. No separate owner screenshots needed.

Owner: save files, close Studio tabs, ensure no runner job active, then from repository root:
    python3 -B tools/service_manager.py stop &&
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --full &&
    python3 -B tools/service_manager.py start &&
    python3 -B tools/service_manager.py status

Expected Acceptance: 28/28 PASS, Terminal acceptance: 6/6 PASS, final CLEAR, batch PASS, all three services READY/active. Then local interactive usage:
    export UNBOUND_RUNNER="$HOME/.local/share/unbound/service-manager/run-source"
    python3 -B tools/unbound_terminal.py interactive --trusted /actual/project/main.py

Use actual source path, explicitly trusted Python files only. When program prompts, enter values; finish normally or Ctrl+D for EOF. No separate manual test necessary if batch passes. Actual interactive Ctrl+C/timeout cleanup and real PTY are not verified. Continue coherent implementation batches, preserve all wider ecosystem commitments.

## Owner interactive Python full PASS; native C/C++ interactive expansion

Owner confirms 1f2f9b8 full batch PASS: Python syntax 11 files, runtime and Workspace Go suites, 13 harness/retry tests, nine CLI tests, eight manager tests, 28/28 runtime and 6/6 Terminal actual live checks including prompt-before-input and EOF, initial/final pending CLEAR. Managed stop/rebuild/start completed and Core/Mail/Workspace all READY/active. No actual live retry needed.

Native interactive command now supports flat Python, C11 and C++17 projects. Existing anonymous private manifest descriptor transport and validated source staging reused. Internal interactiveMode selects one fixed adapter based on validated entry extension; c-interactive and cpp-interactive cannot be invoked via ordinary --trusted batch mode. Same compiled verifier compiles/links selected-language translation units and headers, with compiler stdin DEVNULL; only the successful executable inherits the bounded interactive input pipe. Existing noninteractive compiled modes continue reading staged stdin. C/C++ programs must flush their prompt (fflush(stdout), std::flush) when using pipes; no claim of TTY buffering semantics. Interactive 60-second service limit (includes compilation), 67-second wrapper, 128 MiB memory, 8 KiB input, 16 KiB each output stream, existing lock/pending policy and isolation unchanged. Still no full PTY, browser interactive endpoint, host shell, external dependencies or untrusted execution.

Container: verified prior exact file hashes and modified a copy of reconstructed production runner. Go 1.23.2 build, vet and 11 available Go tests under race PASS; ten CLI unit tests PASS (0.015s); changed Python syntax PASS. Ten Terminal acceptance checks PASS using fake runner for old cases and actual compiled verifier branch with redirected disposable paths and real gcc/g++ subprocesses for new four cases (C and C++ prompt-before-input 55, EOF marker/error). Cleanup status in this fake-runner harness is simulated; no actual isolated systemd/bwrap verification. All seven changed file hashes match tested GitHub blobs. Full repo clone remains blocked by DNS; complete repository regression and isolated new modes pending owner. No new packages or OS policy changes. Full batch now 28 runtime checks plus ten Terminal checks, 13 harness/retry and ten CLI unit tests, eight manager tests. Save/close Studio and finish jobs, then managed stop/pull/full/start/status. No separate screenshot needed. Ctrl+C interruption may retain pending record; controlled recovery unresolved, prefer normal completion or EOF.

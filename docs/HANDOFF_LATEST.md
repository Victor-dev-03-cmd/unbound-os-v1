# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-04 — toolchain package planning

Original genesis commit verified on GitHub main; remote founding tag still unverified. GitHub is a mirror, not a runtime dependency.

Owner PC: Ubuntu 24.04 LTS / amd64 / approximately 4 GiB RAM / reported Go 1.27.1. Core startup and health JSON verified on 7071. Base: SQLite 3.45.1, three tests pass (0.058s), vet/build and init/add/list pass, two test records, DB 12 KiB mode 0600, executable disk usage 3.8M. Owner additionally reported successful real Python SMTP submission to 2525 and matching JSON inbox response on 7072 with original volatile Mail implementation. No private paths or identifiers retained.

Mail now supports optional persistent native SQLite inbox via --data-dir. Existing volatile default unchanged; old RAM-only messages not imported. Tested exact sources in Linux amd64 / Go 1.23.2 / SQLite 3.46.1: six tests, vet/build, live SMTP and process restart with identical HTTP JSON. DB 8192 bytes mode 0600, binary 7673040 bytes. Owner reported persistent email returned via inbox API after stopping and restarting Mail on 2026-12-04 (Asia/Colombo); persistence smoke test passes. Owner did not provide the new Mail automated-test output. See mail/README.md.

Auth: standalone development OTP library added; six tests, race test, vet and build pass in Go 1.23.2 Linux amd64 container. Owner confirmed six Auth tests PASS (0.004s), race PASS (1.024s), vet/build without reported errors. No listener or Mail integration.

Mail security update: required private bearer-token file for HTTP inbox access, explicit-confirmation clear-all with persistent SQLite deletion, write-failure protection. Existing schema compatible; old commands require --token-file now. Container Go 1.23.2 / SQLite 3.46.1: 10 tests, race, vet/build and live SMTP/HTTP authorization/clear/restart pass. Owner reports HTTP 401 without token, authorized GET 200, SMTP capture, DELETE 204, GET 200 [] and empty inbox after restart. Physical smoke test passes; owner full automated Mail test log not supplied. Old processes are not modified until restarted. SMTP remains unauthenticated; token does not isolate same-user processes.

Scoped Auth: six new tests for user/session/purpose binding and bounded issuance, local race/vet pass using equivalent reconstructed underlying primitive. Exact new source hashes verified. Owner confirmed full exact Auth suite 12/12 PASS (0.006s), race PASS (1.027s), vet without reported errors. Legacy unscoped API retained for compatibility, not for request handlers. Per-engine limits reset at restart; trusted canonical scope and a single long-lived engine required.

Workspace: standalone local diagnostic dashboard on port 7074. Core health, Base test project count, protected Mail count and optional synthetic scoped OTP roundtrip/replay rejection. Container tests (3), race, vet/build and live four-module integration PASS. Snapshot only; no IDE, account system or live monitoring. Owner terminal and screenshot confirm all four PASS cards at 2026-12-04 00:44:19 Asia/Colombo, including end-to-end synthetic OTP and replay rejection. See workspace/README.md.

Workspace now has opt-in --enable-projects, GET/POST /projects, same-origin/CSRF protection, names only, 128-entry UI cap. Exact updated source hashes matched container test files; six tests, race, vet/build pass. HTTP create/list and restart persistence against actual Base binary passed before final same-origin Referrer-Policy adjustment; final automated suite passed. Browser click test blocked by container administrator policy. Owner screenshot confirms browser project creation and two saved records (Science Lab, My First Website). Owner registry restart test not explicitly reported. No existing data deleted; no real accounts or code execution.

Pending: automatic retention, HTTP concurrency limits, stronger local authentication boundary, real account/session identity, real OTP delivery integration, persistent/distributed rate limiting, interactive developer dashboard, Base quotas/recovery, HTTP concurrency hardening, threat model, license and namespace review, sync, localization, physical RSS/2 GiB benchmarks and ISO. No real student data or public exposure. No paid dependencies or mandatory cloud.

Studio: opt-in project manager now links to an editor for one index.html per numeric project ID, stored under the chosen Base directory. First save creates private directories/file. Source size limited to 64 KiB; stale-save conflict protection, no HTML execution, no compiler. Nine Workspace tests, race, vet/build and actual Base-backed HTTP save/restart passed in Linux Go 1.23.2. Exact updated source hashes verified. Owner screenshot shows saved index.html and Saved on disk; owner reports unchanged source after browser refresh. Browser save/reload passes; owner editor process restart not explicitly demonstrated.

Preview: restricted static HTML and inline CSS, reconstructed allowlist, sandboxed iframe and restrictive CSP, no active links/forms/scripts/remote assets. 12 Workspace tests, race, vet/build and actual Base-backed HTTP wrapper/content 200 with original source unchanged pass in Linux Go 1.23.2. Exact updated hashes checked. Chromium timed out in container; owner screenshot confirms visible headings, paragraphs and saved-source rendering. Owner added two buttons, which rendered as plain text because button was excluded. Browser sandbox policy enforcement has not been independently verified. Not a full HTML5 renderer or production security boundary.

Preview correction: buttons now rendered as disabled type=button visual controls; no event or form attributes accepted. 13 Workspace tests PASS (0.011s), race PASS (1.071s), vet/build pass in Linux Go 1.23.2. Owner confirms buttons now display correctly. No source changes on owner PC.

Migration: new Python standard-library copy tool for stopped schema-1 Base/Studio workspace to unique private home data directory. Original retained, database backup integrity/rows and source bytes verified, unsafe paths/sidecars/unknown files rejected. Five tests and real Base executable smoke test passed in container Python 3.13.5. Owner reports migration, projects, code and preview all successful after browser refresh; no reboot test supplied. Language adapter design contract documented; no executable adapters or plugin loading implemented. Multi-file preview: opt-in existing Workspace now offers All source files; flat portable filenames, UTF-8 contents, 64 files/project, 64 KiB/file. Existing index.html preview preserved. 16 tests/race/vet/build and live actual Base-backed HTTP create/list/restart/preview passed in container. Owner screenshot shows index.html, main.py and main.rs; owner reports both new files saved on disk. Owner file contents not independently inspected. Old one-time migration tool rejects multiple files and is not a backup tool. No folders or execution yet. Adapter catalog: 12 built-in metadata entries, case-insensitive extension detection, PATH candidate discovery without execution. 19 Workspace tests, race, vet/build and actual Base-backed HTTP catalog and detection pass on Linux Go 1.23.2. Core/Mail intentionally absent from focused test. Exact updated file hashes verified. Owner screenshot verifies Python detection and saved source; owner catalog/toolchain discovery not yet shown. Nested folders deferred to prioritize adapter metadata; no executable adapters, plugin loading or verified toolchain compatibility. Next: nested folders and backup, documented isolation design and execution runner before enabling language execution.


UNB-04: read-only /kits maps 12 registered languages to Ubuntu 24.04 candidate package plans (10 with package sets). No APT invocation; simulation commands displayed for manual review. 22 Workspace tests pass (0.067s), race pass (1.105s), vet/build pass in Linux Go 1.23.2. Exact updated source hashes checked. Owner screenshots verify Language Kits display: JS, Python, C/C++, Rust, Go, Java and SQL candidate tools found; TypeScript and PHP missing one or more. HTML/CSS no package plan. No toolchain provisioning, host OS detection, offline bundles, package compatibility checks or isolated execution yet. Next: package inventory, dependency plan verification and signed offline distribution, plus filesystem/backup and isolated runner foundations.

Resource policy: owner prioritizes lightweight runtimes and compilers for 2–4 GiB hardware; docs/RESOURCE_AWARE_TOOLCHAINS.md records proposed dual-profile approach, SEO without mandatory Next.js, actual initial container RSS measurements and next steps. Documentation only, no runtime changes or new installs. QuickJS/TCC not yet measured or integrated. Next: host resource inventory, benchmark harness, profile metadata, isolation before execution.

Founder clarifies hardware inclusion and freedom from compulsory framework/vendor ecosystems beyond SEO, including AI/scientific development. Proposed ADR-005 docs/HARDWARE_INCLUSIVE_TOOLCHAINS.md preserves expanded candidate matrix and qualifications, maintained security, open standards, measurement and isolation acceptance gates. Documentation only; no runtime changes, new benchmarks or installation. Next: read-only resource inventory and trusted benchmark harness.

Founder directive accepted: ADR-006 docs/SOVEREIGN_ECOSYSTEM.md makes four pillars mandatory (Mail/Auth; SQLite/PocketBase; native Git + Forgejo/Gitea; Store/PWA/signed APK + Kiwix) and Zero-Gatekeeper policy explicit. Architecture, roadmap and ADR-005 cross-reference revised. Core capability availability is mandatory, daemons on demand. Existing tested modules preserved; no new service installation, sync, public hosting or execution implementation. Next practical slice: native Git and multi-file backup/restore on disposable data, alongside resource inventory and threat model. Platform constraints, public infrastructure costs and privacy gates retained.

Founder corrected implementation priority: resume UNB-04 lightweight compiler/runtime adapters now, preserve all ecosystem pillars. Added runtime module: 19 profiles, four fixed diagnostics, 4 tests/race/vet pass, actual Python fixture returns 42, QuickJS/TCC/esbuild unavailable. Workspace 22 tests/vet/build pass. /kits displays lightweight first and compatibility plans separately for existing 12 rows. No packages installed or student-code execution. Next: test lightweight tools and isolated runner. Owner retest pending.

Owner confirms all four lightweight fixed diagnostics PASS (Python/QuickJS/TCC return 42; esbuild transpiles fixed TypeScript). APT installed three tools only, 25.2 MB disk, 7193 kB download. New trusted benchmark CLI measures three runs per tool via GNU time; seven tests/race/vet/build pass in Go 1.23.2 Linux, real Python median RSS 4992 KiB / wall 7.850749 ms; other tools missing in container. Owner measurements pending. No aggregate process-tree RAM or arbitrary project execution claim. Next: measured runtime profiles, resource admission and isolated execution; no direction change.

Owner supplied four-tool benchmark: 12 samples, all PASS. Median peak RSS KiB/wall ms: Python 8588/18.046838; QuickJS 2860/3.514885; TCC 2692/6.420161; esbuild 11260/26.384847. Raw numeric samples and limitations under runtime/benchmarks/. New resource inventory and advisory Admission gate: host /proc/meminfo, one lease per instance, provisional 512 MiB reserve and max 512 MiB hypothetical job; no actual reservation or enforcement. Full exact runtime 10 tests PASS (0.002s), race PASS (1.013s), vet/build and live host inventory pass. Owner retest pending. No cgroup awareness, execution integration or sandbox yet. Next: inspect isolation capability and implement fail-closed isolated execution before Studio Run; continue compiler/runtime path.

Owner confirms resource tests 10/10 PASS (0.003s), live host memory total 3924888 KiB, available 1445176 KiB, swap total 12582904 KiB/free 10171244 KiB, advisory 128 MiB ALLOW. New manual isolation-check CLI: fixed trusted bwrap namespace and systemd user cgroup configuration probes, student execution always DISABLED. Exact new code hashes checked, total 12 tests/vet/build pass in Linux Go 1.23.2. Container bwrap MISSING, cgroup BLOCKED (no user manager bus); no positive live isolation result. Owner test pending; keep global security controls intact. No new packages installed or Workspace Run endpoint; combined enforcement and cleanup tests remain pending.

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

## Owner pending inspection PASS; opt-in Studio fixed runtime diagnostic

Owner confirms 37/37 runtime Go tests PASS at 8ef82c3e0d4d7249b9374c8dbd0c0fe98d379ef5, CLEAR before and after 20/20 live language acceptance checks. CLEAR service_inactive=false means no queried service, not evidence of an active job. Recovery of unresolved records remains deliberately unavailable because a delayed orphan launch cannot yet be excluded.

Workspace adds opt-in --runtime-check-bin ABSOLUTE_TRUSTED_RUN_SOURCE with --enable-projects. The selected operator-trusted executable is resolved at startup, must be regular/executable and not group/other writable; no binary provenance or protection against same-UID replacement. A Studio link opens /runtime-check. GET only displays the built-in Python fixture; POST accepts exactly CSRF field, exact Host/Origin, form MIME, 1024-byte cap, no query, no request-defined source/adapter/arguments/path. One diagnostic request at a time, existing runner's cooperative lock and pending-record behavior unchanged. Fixed stdin print(sum(range(1, 11))) and fixed --trusted python invocation. 35s outer timeout, 40s Workspace write timeout only when enabled (server-wide in opt-in mode), output capture capped at 256 KiB per wrapper stream and parsed guest streams at 16 KiB. Browser disconnect does not cancel supervision. HTML template escapes outputs; no source file or DB writes by the diagnostic. PASS requires exit 0, report PASS, exact 55 newline, empty stderr and service_inactive=true. This is a fixed diagnostic bridge, not editor source execution, arbitrary language selection, safe untrusted-code execution or automated recovery. A wrapper deadline can still leave a pending record; inspect before retrying.

Container exact runtime_check.go and runtime_check_test.go helper tests 3/3 PASS (0.012s), race PASS (1.027s), vet PASS. Real HTTP handler tests and a disposable fake runner subprocess validate arguments/stdin and result handling, not live isolated Python. Output buffer uses a named bytes.Buffer field to prevent promoted ReadFrom bypass of the cap; io.Copy regression tested. Full Workspace integration and actual browser/runner test pending owner. Existing runtime source unchanged. No new packages. From runtime/ with previous Workspace stopped and original private Base/token shell variables available:

    git pull --ff-only origin main
    RUNTIME_CHECK_DIR=$(mktemp -d)
    GOPROXY=off GOTOOLCHAIN=local go build -o "$RUNTIME_CHECK_DIR/run-source" ./cmd/run-source
    cd ../workspace
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go run . --base-bin "$(dirname "$NEW_BASE")/unbound-base" --base-dir "$NEW_BASE" --mail-token-file "$TOKEN_FILE" --enable-projects --runtime-check-bin "$RUNTIME_CHECK_DIR/run-source"

Open http://127.0.0.1:7074/runtime-check in local browser; click Run fixed diagnostic, expect PASS, stdout 55, empty stderr, service inactive verified true. Keep existing private workspace directory; do not print token. If CHECK/BLOCKED, report without bypass. Remove temporary diagnostic binary directory only after stopping Workspace, if desired. Extended languages, project execution and controlled recovery remain open.

## Owner browser Python PASS; ten-language fixed diagnostic selector

Owner reports 25/25 Workspace tests PASS (0.117s) at 1b45d7c9b40a95ab78474205f3f3805f12ff7e1a. Initial startup refused executable permissions; following permission correction instructions, owner screenshot shows /runtime-check PASS, fixed Python output 55, empty stderr, service inactive verified true at 07:17 Dec 4, 2026 (desktop clock). Exact pre/post file modes not supplied. First live browser-to-runtime fixed diagnostic accepted.

New runtime_samples.go holds ten fixed positive fixtures matching the previously live-accepted runtime/acceptance.py cases: Python, QuickJS, TCC, C++, TypeScript, SQL, Rust, Go, Java, PHP. The local opt-in /runtime-check page accepts only the exact CSRF and allowlisted language fields. Server selects adapter ID and source from compiled registry, displays selected source and output; no project source, request-defined executable/args/path, arbitrary adapters or browser scripts. Existing Host/Origin checks, single diagnostic slot, output limits, runner lock/pending record, and resource limits unchanged. Wrapper timeout 75s and opt-in server-wide write timeout 80s to accommodate Go's existing 52s wrapper plus control operations (up to 15s). Browser disconnect still does not cancel supervision. No new packages or runtime binary changes. Built-in registry duplicates acceptance.py positive fixtures; future edits need synchronized maintenance.

Container Go 1.23.2, exact modified runtime_check.go/runtime_check_test.go and new runtime_samples.go tested standalone: four tests PASS (0.059s), race PASS (1.089s), vet PASS. Real fake-runner subprocess verifies exact fixed argument and input bytes for each of ten samples, not actual language execution. Full Workspace integration and real browser ten-language validation pending. From workspace/ after stopping the foreground Workspace with Ctrl+C:

    git pull --ff-only origin main &&
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...

Expected 26 Workspace tests. Existing runner is unchanged; reuse the same private executable and existing Base/token paths:

    GOPROXY=off GOTOOLCHAIN=local go run . --base-bin "$(dirname "$NEW_BASE")/unbound-base" --base-dir "$NEW_BASE" --mail-token-file "$TOKEN_FILE" --enable-projects --runtime-check-bin "$RUNTIME_CHECK_DIR/run-source"

Refresh http://127.0.0.1:7074/runtime-check, select each language and run one at a time. Expect PASS, stdout 55, empty stderr, service inactive verified true. Stop on CHECK/BLOCKED and report. Controlled recovery, hostile-code hardening and actual project execution remain open; no security policy changes.

## Owner ten-language browser acceptance; opt-in trusted saved-file run

Owner submits PASS for Python, JavaScript, C, C++, TypeScript, SQL, Rust, Go, Java and PHP on Studio browser diagnostics at 0ef2762ab1bf076ca11ee859f6ca9f9e870c16d4. This is owner-reported 10/10 browser acceptance of fixed fixtures, not independently observed logs. Latest 26-test Workspace output not supplied; prior 25-test Workspace output verified.

New --enable-trusted-run is separate from --runtime-check-bin and --enable-projects, default off. Only for trusted single-user local operator, never school/shared/public service. The saved file editor links to /trusted-run for supported extensions (.py,.js,.c,.cpp,.ts,.sql,.rs,.go,.java,.php); GET reviews saved source and revision, POST requires exact Host/Origin/CSRF, revision and explicit trust confirmation, fixed query fields and bounded form. Project existence and private file checks via existing loader, SHA-256 revision checked against current snapshot, immutable source copied to existing runner stdin, adapter selected by extension. Unsaved/empty/invalid source, stale revision, extra fields and unsupported files rejected. Existing diagnostic slot shared; existing runner lock, pending record, resource bounds and isolation unchanged. Saved source is not modified. Result supports arbitrary program stdout and stderr, not restricted to 55; fixed diagnostic still checks 55. No project directory mount, dependencies, arguments, stdin beyond source, persistent artifacts, authenticated users or untrusted execution. Java still requires Main class. Confirmation is not an authentication/security boundary: local same-UID processes can make requests; POST refresh may repeat execution. Do not enable for student/untrusted code. Recovery and hostile-code isolation remain unresolved.

Container Go 1.23.2: exact runtime_check.go, trusted_run.go, trusted_run_test.go and prior sample/diagnostic tests, with reproduced validFilename/sourceLimit and injected snapshot callback: six tests PASS (0.065s), race PASS (1.101s), vet PASS. Fake runner confirms non-55 output and source/argument dispatch. Full Workspace integration, real project loader wiring and actual saved-file execution not tested in container; repo clone failed due to unavailable DNS. From workspace/ after Ctrl+C:

    git pull --ff-only origin main &&
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...

Expected 28 Workspace tests. Restart with same private runner and existing Base/token paths:

    GOPROXY=off GOTOOLCHAIN=local go run . --base-bin "$(dirname "$NEW_BASE")/unbound-base" --base-dir "$NEW_BASE" --mail-token-file "$TOKEN_FILE" --enable-projects --runtime-check-bin "$RUNTIME_CHECK_DIR/run-source" --enable-trusted-run

Open Project Manager, use a new test file trial.py (do not overwrite existing files), save print("UNBOUND Studio", 6 * 7), review trusted saved file, confirm and run. Expected stdout UNBOUND Studio 42 newline, empty stderr, PASS and service inactive verified true. Then test a saved invalid Python revision print(, expect ERROR and syntax diagnostic, with inactive true. Stop on CHECK/BLOCKED, do not bypass pending record. No new dependencies, package or security policy changes.

## Owner first live saved-source execution PASS; storage/route integration regression

Owner screenshot at Dec 4, 2026 18:35 local desktop clock shows /trusted-run with a saved Python file and SHA-256 revision, source print("UNBOUND Studio", 6 * 7), PASS, stdout UNBOUND Studio 42, empty stderr and service inactive verified true. First trusted local editor-to-runtime positive acceptance confirmed. No screenshot or private project paths stored in repository. Full 28-test output and live negative saved-source acceptance not supplied.

Added TestTrustedRunSavedFileIntegration using the production projectRoutes, files handler, private source persistence, loadTrustedSnapshot and trusted-run handler. Checks disabled route/link, enabled editor link, review without execution, stale SHA-256 revision rejection after actual saved-file edit, shared diagnostic slot, execution receives exactly current source, no source mutation, missing file/project and symlink rejection. Uses in-memory project inventory and injected execution callback, not real Base CLI or isolated language process. Test authored from exact repository sources; container access failed with TransportError, so test has NOT been executed by assistant. Production code unchanged. Full Workspace suite (expected 29 tests) pending owner.

From workspace/ after stopping foreground Workspace with Ctrl+C:

    git pull --ff-only origin main &&
    GOPROXY=off GOTOOLCHAIN=local go test -count=1 -v ./...

Restart using same private runner, Base and token variables and --enable-trusted-run as before. For live negative validation use a NEW disposable Python file with source print(, save/review/confirm/run; expect ERROR, SyntaxError, empty stdout and service inactive verified true. Preserve previously working source. Trusted owner-only execution remains default-off; no student/shared/public deployment, no authentication guarantee, no automatic recovery, no multi-file execution. No package or OS policy changes.

## Owner live saved-source negative PASS; single-use review confirmation

Owner screenshot Dec 4 2026 18:41 local shows invalid Python saved source print(, ERROR, empty stdout, SyntaxError: '(' was never closed, service inactive verified true. Positive and negative saved Python source acceptance now confirmed. Screenshot shows the previously working main.py was edited; restore its good contents if desired. Full 29-test Workspace output not supplied.

New trusted-run confirmation token: random 256-bit, in-memory latest-review-only, scoped to project ID, filename and saved revision, expires after 10 minutes. GET review issues token; valid POST consumes it under mutex before invoking runner. POST result has a review-again link instead of another run form. Replayed or expired token rejected 409, fresh review required; a new review invalidates earlier review tabs. No authentication guarantee; local trusted operator only. Existing CSRF, revision, slot and runner checks unchanged. Fixed diagnostic page unchanged. No additional dependencies or persistent token storage. Container exact new run_confirmation.go and run_confirmation_test.go standalone: TestRunConfirmation PASS, race PASS, vet PASS; 16 concurrent consumes exactly one accepted. Full HTTP changes and modified integration tests not executed in container. Expected 30 Workspace tests. From workspace/ stop server, pull and run go test -count=1 -v ./..., restart with previous flags. Review and run a trusted file, then refresh/resubmit original POST if browser prompts; expect HTTP 409 and no repeat execution. Reopen review for a deliberate rerun. No runtime rebuild, packages or OS policy changes. Controlled recovery, multi-file execution and untrusted execution remain unresolved.

## Founder directive 2026-12-04: batch implementation and combined acceptance

Owner requests faster development by grouping related implementations and running combined tests instead of a separate pull/restart/manual check for every small change. Prioritize completing a useful Studio + Runtime + Terminal local development environment before returning to other ecosystem components. Continue actual implementation, not another roadmap. Run available local tests before publishing. One consolidated owner acceptance per coherent batch, with only essential manual checks; stop on actual security, isolation or data-integrity failures. Batch does NOT mean parallel live compiler jobs on 2–4 GiB hardware. Maintain all earlier ecosystem commitments and honest verification distinctions.

Current baseline: production commit 5bf9e925c0618569d77fce7a978e5b677614315d. Owner positive screenshot after single-use confirmation shows restored Python source, stdout UNBOUND Studio 42, empty stderr, inactive verified true, and fresh-review link. Actual duplicate POST rejection and latest 30 Workspace test results remain unverified. Previous runtime 37 tests, six acceptance tests, 20/20 live language checks, 10/10 fixed browser diagnostics and positive/negative saved Python execution verified as recorded above.

New tools/test_studio_batch.sh: --quick runs fresh runtime Go tests, six acceptance harness unit tests and Workspace Go tests. Default --full adds pending inspection before/after sequential 20-fixture live acceptance. Normal desktop user only, offline Go dependency settings, stops on any nonzero exit, no package install, git pull, server startup or record recovery. Bash syntax PASS; non-root mock-command checks for quick/full sequencing and fail-stop on pending inspection PASS; exact script hash checked. Real combined owner run pending. Does not automate real browser checks. No production runtime/Workspace changes.

Next implementation batch: bounded validated multi-file snapshots for trusted Python local imports, review binding to complete included-file manifest, private read-only staging (not a host project mount); preserve existing limits, locking, stale revision checks. Group with useful bounded input/output handling where compatible, then local Terminal integration with explicit scope and safe job lifecycle; do not expose an arbitrary host shell over HTTP. No student/shared/public execution until appropriate authentication and isolation boundary; controlled recovery remains required. Automate reproducible HTTP checks with disposable test projects rather than repeatedly requesting screenshots. Extended languages, local backend/auth/mail, Git/publishing, library/store, AI/science/engineering and humanitarian goals remain in scope. Do not detour to a new roadmap or replace existing plans.

From the existing shell, after stopping foreground Workspace with Ctrl+C:
    cd "$(git rev-parse --show-toplevel)" &&
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --full

Use --quick for interim development. Preserve NEW_BASE, TOKEN_FILE and RUNTIME_CHECK_DIR variables; do not expose token or recreate database. Rebuild the private runner (chmod 700) only when runtime changes. Existing browser replay verification can be combined with next owner UI acceptance. No new packages or OS policy changes.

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

## Owner full batch 28/28 PASS; native Service Manager

Owner confirms at 09ce93bd9e111a12a137ff1fae61691217a590dc fresh runtime and Workspace Go suites PASS, 12 acceptance/retry tests PASS (0.008s), seven Terminal tests PASS (0.015s), 24/24 runtime live checks and 4/4 Terminal live checks PASS, initial/final pending inspection CLEAR, full batch PASS. Memory snapshot before tests 3.7 GiB total, 1.5 GiB available. Mock WAIT/FAIL/BLOCKED lines expected; no actual live retry was needed. Owner also confirmed Dec 9 manual server restart Core/Base/Mail PASS, three project records, one captured message, Auth SKIP by choice, Workspace listening 7074. Prior path error was running root-relative script from workspace/.

New tools/service_manager.py manages three named transient systemd --user services, Core (7071), Mail (2526/7073), Workspace (7074), with start/stop/restart/status/logs. Base and Source Runner remain on-demand binaries. Discovers exactly one existing private Base DB and protected Mail token/inbox, validates owner/modes and bounded token format; refuses missing/ambiguous data, no database initialization or token generation. Sequential offline Go builds into private home service-manager directory, chmod 0700, replace binaries only when managed units absent. Fixed unit names and transient/description checks; cooperative per-manager flock; refuses occupied ports rather than killing unmanaged processes. Starts Core then Mail then Workspace, verifies local health, protected Mail HTTP 401 plus SMTP port occupancy, and Workspace startup Core/Base/Mail PASS. No synthetic OTP on startup. Stop checks pending record before stopping Workspace, then Mail and Core; this is a snapshot, not atomic exclusion of new browser requests. Save files, stop all jobs and close Studio tabs before stop/restart; do not run concurrent manager commands or runner jobs. Failure leaves partial units for explicit inspection, no blind rollback. Status is unit state/port occupancy, not continuous health or ownership proof against same-UID tampering. Services may survive closing terminal while desktop user manager lives; no boot/login autostart, linger or global service changes. No new packages, runtime or Workspace production changes, no browser host shell.

Container Python 3.13.5: exact service_manager.py and test_service_manager.py eight unit tests PASS (0.010s), syntax compile PASS; actual loopback socket conflict and temporary private file tests, mocked systemd operations/readiness. Exact tested blob hashes match. Actual systemd lifecycle not exercised here. Batch quick/full includes eight new manager unit tests. Owner should first save and close Studio, then Ctrl+C in each existing manual Workspace, Mail and Core terminal (only those services). From repository root:
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --quick &&
    python3 -B tools/service_manager.py start &&
    python3 -B tools/service_manager.py status
Expected READY for core/mail/workspace, three active units. For future use python3 -B tools/service_manager.py restart (rebuilds), stop, status or logs. Existing Base, Mail token and project files retained. Native CLI can use export UNBOUND_RUNNER="$HOME/.local/share/unbound/service-manager/run-source" after successful build. Full 28 live checks were already owner-verified at prior commit; no runtime changes in this batch. Actual managed-service startup/restart/stop and terminal-close persistence pending owner. Continue Studio/Terminal functional batches, including true interactive input, compiled multi-file support and safe lifecycle; untrusted student execution and controlled recovery remain unresolved.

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

## Owner compiled batch interrupted by CLI syntax error; hotfix

Owner reports dd373ca managed stop succeeded, Runtime Go suites and 13 acceptance/retry unit tests PASS. Native Terminal tests could not import unbound_terminal.py because PROJECT_MODES lacked the closing dictionary brace. Workspace suite, live compiled fixtures and managed startup were not reached. No evidence of actual compiler failure. Fixed missing brace and formatted mapping across multiple lines. Exact corrected CLI blob 5174da2c056a358c332d40da9442350aa84b1a1b and existing test blob ca1977c6046fb11b6bc813f66a6689f356484afd were reconstructed in container Python 3.13.5; all eight Terminal unit tests PASS (0.013s) including compiled dispatch; actual languages command PASS. Added early compile-only syntax preflight for top-level Python files under runtime/ and tools/ (no imports/execution or pycache writes); exact preflight snippet tested with valid sources and malformed fixture, correctly fails malformed source. Full repository clone still unavailable due to DNS; full Workspace and isolated C/C++ live acceptance remain pending. No new feature, policy, package or database changes.

Owner services were stopped before failed batch, so from repository root:
    git pull --ff-only origin main &&
    bash tools/test_studio_batch.sh --full &&
    python3 -B tools/service_manager.py start &&
    python3 -B tools/service_manager.py status

Expected 28 runtime and four Terminal live checks PASS, final CLEAR, all three services READY. Do not bypass failing checks. Future Python edits must pass syntax and relevant unit tests before publishing; avoid unchecked generated edits. Owner managed stop now verified, restart after compiled batch pending.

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

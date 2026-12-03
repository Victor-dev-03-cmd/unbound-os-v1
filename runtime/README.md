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

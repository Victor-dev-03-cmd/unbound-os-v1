# UNBOUND Runtime — first lightweight adapter slice

19 lightweight profiles (metadata), four fixed diagnostic adapters. The existing /kits page now displays lightweight candidates first for the 12 previously registered languages, with older APT plans labeled optional compatibility. No Node.js requirement. No tool installs or automatic execution.

From workspace/:

    (cd ../runtime && GOPROXY=off GOTOOLCHAIN=local go test -v ./... && GOPROXY=off GOTOOLCHAIN=local go run ./cmd/probe python)

Expected PASS: python and 42. Replace python with quickjs, tcc or esbuild to manually probe a trusted already-installed tool; NOT FOUND means missing. These probes use fixed trusted source, not project files. Only run with a trusted PATH and trusted installed executables. No shell, fixed arguments, temporary working directory, capped captured output and five-second command timeout; these are not OS isolation or full process-tree resource enforcement. esbuild check is a basic transpilation smoke test, not a type check. No browser Run endpoint yet. Arbitrary student source must wait for isolated runner. No claim of 2 GiB performance yet.

Linux Go 1.23.2: runtime four tests PASS (0.004s), race PASS (1.035s), vet pass, actual Python fixed fixture returns 42; QuickJS/TCC/esbuild not found and untested. Workspace 22 tests PASS (0.060s), vet and build pass against existing source. Owner retest pending. Additional language profiles are not working compiler adapters.

# UNBOUND Workspace — integrated diagnostic dashboard

First local integration slice. Read-only startup snapshot, not a complete IDE or live monitoring dashboard. It checks Core health, runs the trusted local Base executable to count disposable test projects, reads the protected Mail inbox count, and optionally exercises Auth end-to-end once at startup. The synthetic OTP is sent via local SMTP and retrieved via the protected inbox, then verified against a fixed server-side scope; replay must fail. The code and token are not shown in the dashboard. The synthetic message remains in the test inbox. Do not use real data.

Requirements: running Core (7071), protected disposable Mail (SMTP 2526, HTTP 7073), its private token file, Go and existing Base/SQLite build dependencies. No external Go modules; local replace points to ../auth. Do not stop other services. From repository root:

    WORK_DIR=$(mktemp -d)
    (cd base && GOPROXY=off GOTOOLCHAIN=local go build -o "$WORK_DIR/unbound-base" .)
    "$WORK_DIR/unbound-base" --data-dir "$WORK_DIR/base" init
    "$WORK_DIR/unbound-base" --data-dir "$WORK_DIR/base" add "Science Lab"
    cd workspace
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    go vet ./...
    GOPROXY=off GOTOOLCHAIN=local go run . --base-bin "$WORK_DIR/unbound-base" --base-dir "$WORK_DIR/base" --mail-token-file "$TOKEN_FILE" --demo-otp

TOKEN_FILE must refer to the existing protected disposable Mail server's private token, not its contents. If missing, identify the server launch arguments or use the token path from the Mail setup terminal. Do not print the token. Open http://127.0.0.1:7074 or read /api/v1/status. Expected four PASS cards if dependencies are reachable. All ports configurable; must be distinct. Omit --demo-otp to avoid sending a message; Auth reports SKIP. Each demo uses one inbox slot, restart repeats the demo if flag is present. Do not clear valuable mail.

Bounded HTTP client responses, no proxy/redirect, exact loopback Host checks, GET/HEAD only, CSP, private token ownership/mode and no symlink final component, bounded Base output and timeout. Startup snapshot reports CHECK rather than inventing success. No sensitive content rendered, but any local process can read status/counts. Trusted single-user test setup; SMTP is still unauthenticated; no account management, browser session, multi-user isolation, real email ownership, live polling, encrypted storage or full audit. No LAN/Internet exposure.

Container Linux amd64 / Go 1.23.2: three workspace tests, race test, vet/build passed. Live integration with previously built Core/Base/protected Mail binaries and exact OTP/scoped source hashes returned four PASS cards and HTML HTTP 200. Owner validation pending.

## Opt-in Project Manager

With the same disposable Base directory and trusted executable, stop only the existing Workspace process with Ctrl+C and rerun its launch command with --enable-projects (omit --demo-otp to avoid sending additional synthetic emails). Navigate to http://127.0.0.1:7074/projects; create a synthetic name and confirm it appears on reload. Restart with identical Base directory and the flag to check persistence. Existing dashboard remains a startup snapshot. Auth SKIP is expected when demo is omitted.

The new feature is off by default. Names only, 1–100 Unicode characters, duplicate rejection, max 128 records in this Workspace UI, one operation at a time, bounded form and command output, fixed executable arguments without a shell, HTML escaping, exact Host/Origin and process-local CSRF token. The quota is not global to Base; other CLI processes can bypass it. No file editing, code execution, project deletion or account authentication. Any local process can access the test UI and obtain the form token; this is browser cross-origin protection, not multi-user isolation. No real data, no external exposure.

Linux Go 1.23.2 container: 6 tests passed, race passed, vet/build passed. HTTP form create/list and restart persistence using actual Base binary passed before final Referrer-Policy adjustment to same-origin; final code automated suite passed. Chromium navigation blocked by container administrator policy, so actual browser click verification remains pending on owner PC.

## Studio source editor

Restart Workspace with the same --enable-projects command and same disposable Base directory. On /projects, click Open editor next to a saved project. A starter index.html is shown; edit and click Save source. First successful save creates <base-dir>/studio/<numeric-project-id>/index.html with private directory/file modes 0700/0600. Source is a real file, separate from SQLite. Refresh and restart with the same Base directory to check persistence.

One UTF-8 HTML file per existing project, 64 KiB maximum. Fixed filename and numeric ID paths, final-component symlink/hardlink rejection on reads, atomic rename, SHA-256 revision check to reject stale editor submissions, same-origin and CSRF checks. No rendering or execution of user source, no arbitrary file access or file deletion. No syntax highlighting, compiler, preview or publishing yet. Trusted single-user Linux filesystem only; not a sandbox against a malicious same-user process or concurrent external file changes. No power-loss durability guarantee for directory metadata; keep backups. Test directories are disposable and may disappear after OS reboot.

Linux amd64 Go 1.23.2: nine tests PASS (0.015s), race PASS (1.023s), vet/build pass. Live HTTP link, save, actual Base-backed file content and process restart persistence pass. Owner browser click validation pending.

## Restricted saved-source preview

Restart only Workspace with the same --enable-projects launch parameters and the same Base directory. Open a saved editor and select Open saved preview. Preview uses the last saved index.html, not unsaved text. Save again to update; reload the preview. No new port or dependency.

GET /preview wraps GET /preview-content in an iframe with an empty sandbox attribute. The server reconstructs a restricted static HTML subset with an allowlist, escapes text/attributes, and sends a separate restrictive CSP with sandbox, default-src none and inline styles only. Links, forms, scripts, embedded media, images, document head and style blocks are not rendered as active elements. Inline CSS is allowed; CSP is intended to block its network fetches. The tokenizer is XML-based, not a full HTML5 parser: malformed or unsupported source may produce 422 or a partial preview. Source files remain unchanged. Not a general-purpose website runner, browser engine, security sandbox against same-user processes or full production audit. Synthetic data and loopback only.

Linux amd64 Go 1.23.2: 12 Workspace tests pass (0.017s), race pass (1.033s), vet/build pass. Actual Base-backed HTTP source save, preview wrapper/content 200, restricted markup and unchanged original source verified. Chromium headless navigation timed out in the container; actual browser rendering and browser enforcement of CSP/sandbox are pending owner verification.

Static preview also displays button elements as disabled visual controls, forcing type=button and discarding submit/event attributes. This corrects the owner's observed plain-text button labels without enabling interaction. Full Workspace suite: 13 tests PASS (0.011s), race PASS (1.071s), vet/build pass in Go 1.23.2 Linux amd64. Updated browser rendering verification pending. No source file migration or modification.

## Universal source files preview (UNB-03)

Use the migrated permanent Base directory and the same --enable-projects launch parameters. In an existing project editor, click All source files. Enter a filename, click Open, type text and Save source. Saved file list is rebuilt from the actual project directory. Existing index.html and static preview are unchanged. UTF-8 text in any language is editable, with flat portable ASCII filenames (1–80 chars, letters/digits/underscore/hyphen/dot, no leading/trailing dot or consecutive dots); max 64 files/project, 64 KiB/file. Revision conflicts, unsafe paths, oversized files, cross-origin submissions rejected. The limits apply to this UI, not arbitrary same-user filesystem operations. No folders, rename/delete, compiler, plugin loading, CSS/JS integration or execution yet. Original migration script intentionally rejects multiple files; it is a one-time migration for old single-file workspaces, not a backup tool for the new format. Do not delete the old copy. Use trusted filesystem, no external exposure or real student data.

Linux Go 1.23.2: 16 Workspace tests PASS (0.062s), race PASS (1.103s), vet/build pass; live HTTP creation of index.html, main.py and main.rs using actual Base binary, listing and source retrieval after process restart, and existing static HTML preview pass. Owner browser verification pending.

## Language adapter catalog (UNB-03)

Restart Workspace with the same permanent directory and --enable-projects parameters. Visit /languages, or follow Language adapters from the source files screen. Open main.py or main.rs to see detected language. Catalog contains 12 built-in metadata entries and planned output types; extension matching is case-insensitive and unknown files remain editable. Tool discovery uses Go exec.LookPath and accepts absolute results, never runs a command, installs a package or exposes the executable path. Found is only a PATH candidate, not a verified compatible or trusted toolchain. HTML restricted preview remains the only implemented output. CSS and JS integration, nested folders, plugin loading, compiler/interpreter execution, isolated job runner and output routing remain pending. Use trusted single-user localhost synthetic data only.

Linux amd64 Go 1.23.2: 19 Workspace tests PASS (0.213s), race PASS (1.170s), vet/build pass. Actual Base-backed HTTP catalog and language detection for main.py, main.rs, index.html and unknown extension pass; Core/Mail were intentionally not running in this focused test (CHECK expected), Auth demo omitted (SKIP). Owner retest pending.

## Language Kits package planning (UNB-04)

Restart the same Workspace with --enable-projects and the same permanent Base directory. Open /kits or the Language Kits link on /languages. Read-only candidate APT package plans target Ubuntu 24.04 only; no host distribution detection or APT invocation. There are 12 catalog rows, 10 with candidate package sets; HTML/CSS have no package plan. PATH candidates do not verify package installation, versions, libraries or compatibility. For example, the distribution Go may be older than the Workspace build requirement; do not replace a working custom toolchain. A displayed apt-get -s command is a manual simulation, not an installation. Local package indexes and configured repositories affect the result. No network requests, downloads, privileged operations, automatic package install or untrusted code execution in this feature.

Linux Go 1.23.2: 22 Workspace tests pass (0.067s), race pass (1.105s), vet/build pass. Handler routes tested in-process; no actual APT simulation or package installation tested. Owner browser retest pending. Next: distribution/architecture detection, package inventory and dependency plan verification, signed offline distribution and isolated execution. Do not automatically install all kits.

## Lightweight runtime profiles

Language Kits now displays lightweight candidates first and optional compatibility plans. See ../runtime/README.md for manual fixed-fixture probes. No browser execution or automatic installation.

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

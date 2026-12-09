# Persistent workspace migration (UNB-03)

Stop Workspace only, and ensure no Base commands or other writers are active on the source directory. This Python 3.9+ standard-library tool copies the existing schema-1 SQLite registry and current single-index.html Studio layout into a fresh private directory. Source remains unchanged. SQLite backup API and integrity/row checks; copy and compare UTF-8 source bytes; reject sidecars, unknown files, unsafe modes, symlinks/hardlinks and excessive size. No network, no new Go dependency. The destination is a new workspace each invocation, never merged with an existing one.

From workspace/ in the same terminal with WORK_DIR and TOKEN_FILE defined:

    python3 -B -m unittest discover -s ../tools -p 'test_migrate_workspace.py' -v
    NEW_BASE=$(python3 -B ../tools/migrate_workspace.py "$WORK_DIR/base") &&
    printf '%s\n' "$NEW_BASE" &&
    (cd ../base && GOPROXY=off GOTOOLCHAIN=local go build -o "$(dirname "$NEW_BASE")/unbound-base" .) &&
    "$(dirname "$NEW_BASE")/unbound-base" --data-dir "$NEW_BASE" list

Then run Workspace with --base-bin "$(dirname "$NEW_BASE")/unbound-base" --base-dir "$NEW_BASE" --mail-token-file "$TOKEN_FILE" --enable-projects. Retain the original WORK_DIR and record the new directory path privately for future sessions. Do not delete old files. Default destination: ~/.local/share/unbound/workspaces/workspace-*/base. Mail storage/token are not migrated. No automatic backups, multi-file support, concurrent writer protection, or guarantee against power loss. Trusted local filesystem and stopped source only; not an arbitrary workspace import tool. No real student data.

Tested Python 3.13.5 Linux: five unittest cases PASS (0.032s); real existing Base executable init/add -> migration -> list and byte comparison pass; directory 0700 and file 0600 confirmed. Owner Python 3.12 retest pending.

## Studio/runtime combined acceptance

Run as normal desktop user from repository root, with Workspace stopped and no other runner job active:
    bash tools/test_studio_batch.sh --quick
    bash tools/test_studio_batch.sh --full

Quick runs fresh Go unit/integration suites in runtime and workspace plus Python acceptance unit tests. Full additionally checks pending records and runs 20 sequential live language fixtures. Stops on first failure; no automatic pending-record recovery, package installation, or browser automation. Wrapper syntax and mocked command sequencing verified; actual combined run pending owner. On low-memory hardware use sequential live jobs.


Python project batch: full mode now includes the original 20 language checks plus four Python local-import/input checks (24 total). Quick mode also runs the expanded acceptance harness unit suite. Actual combined hardware run pending.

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

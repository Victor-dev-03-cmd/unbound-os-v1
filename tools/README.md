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

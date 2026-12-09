#!/usr/bin/env bash
# Sequential batch acceptance; no live jobs in parallel on low-memory PCs.
set -euo pipefail
mode=${1:---full}
if [[ $# -gt 1 || ( "$mode" != --full && "$mode" != --quick ) ]]; then
  echo 'Usage: bash tools/test_studio_batch.sh [--quick|--full]' >&2
  exit 2
fi
if [[ $EUID -eq 0 ]]; then
  echo 'Run as a normal desktop user, not root.' >&2
  exit 1
fi
root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
export GOPROXY=off GOTOOLCHAIN=local GOSUMDB=off
step() { printf '\n=== %s ===\n' "$1"; }
step 'Python syntax preflight'
python3 -B - "$root" <<'PY'
from pathlib import Path
import sys
root = Path(sys.argv[1])
paths = sorted(p for directory in ('runtime', 'tools') for p in (root / directory).glob('*.py'))
for path in paths:
    compile(path.read_bytes(), str(path.relative_to(root)), 'exec')
print(f'Python syntax: {len(paths)} files PASS')
PY
step 'Runtime Go tests'
(cd "$root/runtime" && go test -count=1 ./...)
step 'Acceptance harness unit tests'
(cd "$root/runtime" && python3 -B -m unittest test_acceptance test_memory_retry)
step 'Native Terminal unit tests'
(cd "$root/tools" && python3 -B -m unittest test_unbound_terminal)
step 'Service Manager unit tests'
(cd "$root/tools" && python3 -B -m unittest test_service_manager)
step 'Workspace Go tests'
(cd "$root/workspace" && go test -count=1 ./...)
if [[ "$mode" == --full ]]; then
  step 'Initial pending-job inspection'
  (cd "$root/runtime" && go run ./cmd/run-source --inspect-pending)
  step 'Live language and Terminal acceptance (sequential)'
  (cd "$root/runtime" && python3 -B acceptance.py)
  step 'Final pending-job inspection'
  (cd "$root/runtime" && go run ./cmd/run-source --inspect-pending)
fi
printf '\nStudio/runtime batch %s: PASS\n' "$mode"

# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-01 — Core and Base persistence preview

The original genesis commit 9d76b177568fb4accf91bf5654cc11d5ce80b000 is verified on GitHub main. Founding tag remote verification remains pending. GitHub is a mirror, not a runtime dependency.

Owner terminal output confirms commit 4cf51c428b229509c5718fbfdd45008170d8e248 pulled, three top-level Core tests pass (0.004s), startup succeeds on IPv4 loopback port 7071. Live browser/HTTP response on owner's PC not yet reported. Owner test host: Ubuntu 24.04 LTS, Linux amd64, four CPU cores, approximately 4 GiB RAM, Go 1.27.1 (reported). No personal paths or network identifiers recorded. Physical RSS and full OS benchmark pending. Keep other projects untouched.

UNBOUND Base preview is a separate Go/cgo CLI with system SQLite, schema v1 and project-name init/add/list. Tested matching code on Linux amd64 Go 1.23.2 / SQLite 3.46.1: 3 test functions, vet/build, independent process init/add/list all passed. Executable 2,722,912 bytes; one-record DB 12,288 bytes. See base/README.md. Owner retest pending; no daemon or HTTP integration added.

Pending: physical 2–4 GiB benchmarks, licensing and namespace review, threat model, Base pagination/quotas and recovery, SMTP capture, OTP, sync, localization and ISO. Do not expose personal PC services or collect child data. No paid dependencies or mandatory cloud.

Next: test Base on owner PC, establish Core-to-Base interface and threat model, then bounded local SMTP capture.

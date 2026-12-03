# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-01 — first executable slice

The original genesis commit 9d76b177568fb4accf91bf5654cc11d5ce80b000 is verified on GitHub main. Founding tag remote verification remains pending. GitHub is a mirror, not a runtime dependency.

Core preview: Go standard library, embedded HTML, loopback port 7070, GET/HEAD health API and six route/security test cases. See core/README.md for local commands. No public deployment. Verify test and build results before claiming completion.

Pending: owner's PC hardware/OS/toolchain inventory, physical 2–4 GiB benchmarks, licensing and namespace review, threat model, SQLite, SMTP capture, OTP, sync, localization and ISO. Do not expose personal PC services or collect child data. No paid dependencies or mandatory cloud.

Next: execute the core on the owner's PC, record non-sensitive test results and hardware information; implement SQLite and local SMTP capture after threat modelling.

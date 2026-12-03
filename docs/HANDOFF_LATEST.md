# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-01 — first executable slice

The original genesis commit 9d76b177568fb4accf91bf5654cc11d5ce80b000 is verified on GitHub main. Founding tag remote verification remains pending. GitHub is a mirror, not a runtime dependency.

Core preview: Go standard library, embedded HTML, loopback port 7070 by default (configurable with --port), GET/HEAD health API, route, port-validation and Host tests. See core/README.md for local commands. No public deployment. Owner reported six original route tests passing on Linux amd64 (Go 1.27.1, package test time 0.004s) but startup failed because 7070 was occupied. The configurable-port fix passed go test, go vet and go build with offline dependency resolution on Linux amd64 / Go 1.23.2; live alternate-port dashboard and health returned 200, invalid Host returned 403, occupied-port startup failed with actionable guidance. Owner retest pending.

Pending: owner's PC hardware/OS/toolchain inventory, physical 2–4 GiB benchmarks, licensing and namespace review, threat model, SQLite, SMTP capture, OTP, sync, localization and ISO. Do not expose personal PC services or collect child data. No paid dependencies or mandatory cloud.

Next: execute the core on the owner's PC, record non-sensitive test results and hardware information; implement SQLite and local SMTP capture after threat modelling.

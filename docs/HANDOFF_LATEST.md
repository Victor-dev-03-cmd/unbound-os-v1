# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-01 — Core, Base and Mail capture preview

Original genesis commit verified on GitHub main; remote founding tag still unverified. GitHub is a mirror, not a runtime dependency.

Owner PC: Ubuntu 24.04 LTS / amd64 / approximately 4 GiB RAM / reported Go 1.27.1. Owner confirmed Core startup on loopback 7071 and health JSON status ok, version 0.0.1-alpha. Base commit b599ba64e849fab935e95e2e7741f45716d1016a pulled; SQLite 3.45.1; three Base tests pass (0.058s); vet/build and separate init/add/list succeeded, two test records, DB 12 KiB mode 0600; executable disk usage 3.8M reported by du. No private paths or identifiers retained.

Mail preview: independent standard-library Go module, SMTP 2525 and inbox HTTP 7072 by default, loopback only, .test recipients only, bounded volatile storage, no outbound mail. Container Go 1.23.2 tests/vet/build and live SMTP/HTTP passed. Owner retest pending. See mail/README.md.

Pending: persistent mail storage, dashboard integration, OTP, Base quotas/recovery, HTTP concurrency hardening, threat model, licensing and namespace review, sync, localization, physical RSS/2 GiB benchmarks, ISO. Do not collect child data or expose personal PC services. No paid dependencies or mandatory cloud.

Next: validate Mail on owner PC; design persistent inbox and local authentication boundary before OTP and dashboard integration.

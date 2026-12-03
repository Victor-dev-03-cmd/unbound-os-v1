# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-01 — protected inbox and OTP library

Original genesis commit verified on GitHub main; remote founding tag still unverified. GitHub is a mirror, not a runtime dependency.

Owner PC: Ubuntu 24.04 LTS / amd64 / approximately 4 GiB RAM / reported Go 1.27.1. Core startup and health JSON verified on 7071. Base: SQLite 3.45.1, three tests pass (0.058s), vet/build and init/add/list pass, two test records, DB 12 KiB mode 0600, executable disk usage 3.8M. Owner additionally reported successful real Python SMTP submission to 2525 and matching JSON inbox response on 7072 with original volatile Mail implementation. No private paths or identifiers retained.

Mail now supports optional persistent native SQLite inbox via --data-dir. Existing volatile default unchanged; old RAM-only messages not imported. Tested exact sources in Linux amd64 / Go 1.23.2 / SQLite 3.46.1: six tests, vet/build, live SMTP and process restart with identical HTTP JSON. DB 8192 bytes mode 0600, binary 7673040 bytes. Owner reported persistent email returned via inbox API after stopping and restarting Mail on 2026-12-04 (Asia/Colombo); persistence smoke test passes. Owner did not provide the new Mail automated-test output. See mail/README.md.

Auth: standalone development OTP library added; six tests, race test, vet and build pass in Go 1.23.2 Linux amd64 container. Owner confirmed six Auth tests PASS (0.004s), race PASS (1.024s), vet/build without reported errors. No listener or Mail integration.

Mail security update: required private bearer-token file for HTTP inbox access, explicit-confirmation clear-all with persistent SQLite deletion, write-failure protection. Existing schema compatible; old commands require --token-file now. Container Go 1.23.2 / SQLite 3.46.1: 10 tests, race, vet/build and live SMTP/HTTP authorization/clear/restart pass. Owner retest pending. Old processes are not modified until restarted. SMTP remains unauthenticated; token does not isolate same-user processes.

Pending: automatic retention, HTTP concurrency limits, stronger local authentication boundary, OTP delivery and user/session/purpose binding, issuance rate limiting, dashboard integration, Base quotas/recovery, HTTP concurrency hardening, threat model, license and namespace review, sync, localization, physical RSS/2 GiB benchmarks and ISO. No real student data or public exposure. No paid dependencies or mandatory cloud.

Next: owner tests protected Mail on separate ports and disposable data; implement user/session/purpose binding and rate limiting for OTP before delivery integration.

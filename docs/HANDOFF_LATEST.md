# Latest handoff

Project: UNBOUND OS
Founding date: 2026-12-03 (Asia/Colombo)
Milestone: UNB-02 — restricted saved-source preview

Original genesis commit verified on GitHub main; remote founding tag still unverified. GitHub is a mirror, not a runtime dependency.

Owner PC: Ubuntu 24.04 LTS / amd64 / approximately 4 GiB RAM / reported Go 1.27.1. Core startup and health JSON verified on 7071. Base: SQLite 3.45.1, three tests pass (0.058s), vet/build and init/add/list pass, two test records, DB 12 KiB mode 0600, executable disk usage 3.8M. Owner additionally reported successful real Python SMTP submission to 2525 and matching JSON inbox response on 7072 with original volatile Mail implementation. No private paths or identifiers retained.

Mail now supports optional persistent native SQLite inbox via --data-dir. Existing volatile default unchanged; old RAM-only messages not imported. Tested exact sources in Linux amd64 / Go 1.23.2 / SQLite 3.46.1: six tests, vet/build, live SMTP and process restart with identical HTTP JSON. DB 8192 bytes mode 0600, binary 7673040 bytes. Owner reported persistent email returned via inbox API after stopping and restarting Mail on 2026-12-04 (Asia/Colombo); persistence smoke test passes. Owner did not provide the new Mail automated-test output. See mail/README.md.

Auth: standalone development OTP library added; six tests, race test, vet and build pass in Go 1.23.2 Linux amd64 container. Owner confirmed six Auth tests PASS (0.004s), race PASS (1.024s), vet/build without reported errors. No listener or Mail integration.

Mail security update: required private bearer-token file for HTTP inbox access, explicit-confirmation clear-all with persistent SQLite deletion, write-failure protection. Existing schema compatible; old commands require --token-file now. Container Go 1.23.2 / SQLite 3.46.1: 10 tests, race, vet/build and live SMTP/HTTP authorization/clear/restart pass. Owner reports HTTP 401 without token, authorized GET 200, SMTP capture, DELETE 204, GET 200 [] and empty inbox after restart. Physical smoke test passes; owner full automated Mail test log not supplied. Old processes are not modified until restarted. SMTP remains unauthenticated; token does not isolate same-user processes.

Scoped Auth: six new tests for user/session/purpose binding and bounded issuance, local race/vet pass using equivalent reconstructed underlying primitive. Exact new source hashes verified. Owner confirmed full exact Auth suite 12/12 PASS (0.006s), race PASS (1.027s), vet without reported errors. Legacy unscoped API retained for compatibility, not for request handlers. Per-engine limits reset at restart; trusted canonical scope and a single long-lived engine required.

Workspace: standalone local diagnostic dashboard on port 7074. Core health, Base test project count, protected Mail count and optional synthetic scoped OTP roundtrip/replay rejection. Container tests (3), race, vet/build and live four-module integration PASS. Snapshot only; no IDE, account system or live monitoring. Owner terminal and screenshot confirm all four PASS cards at 2026-12-04 00:44:19 Asia/Colombo, including end-to-end synthetic OTP and replay rejection. See workspace/README.md.

Workspace now has opt-in --enable-projects, GET/POST /projects, same-origin/CSRF protection, names only, 128-entry UI cap. Exact updated source hashes matched container test files; six tests, race, vet/build pass. HTTP create/list and restart persistence against actual Base binary passed before final same-origin Referrer-Policy adjustment; final automated suite passed. Browser click test blocked by container administrator policy. Owner screenshot confirms browser project creation and two saved records (Science Lab, My First Website). Owner registry restart test not explicitly reported. No existing data deleted; no real accounts or code execution.

Pending: automatic retention, HTTP concurrency limits, stronger local authentication boundary, real account/session identity, real OTP delivery integration, persistent/distributed rate limiting, interactive developer dashboard, Base quotas/recovery, HTTP concurrency hardening, threat model, license and namespace review, sync, localization, physical RSS/2 GiB benchmarks and ISO. No real student data or public exposure. No paid dependencies or mandatory cloud.

Studio: opt-in project manager now links to an editor for one index.html per numeric project ID, stored under the chosen Base directory. First save creates private directories/file. Source size limited to 64 KiB; stale-save conflict protection, no HTML execution, no compiler. Nine Workspace tests, race, vet/build and actual Base-backed HTTP save/restart passed in Linux Go 1.23.2. Exact updated source hashes verified. Owner screenshot shows saved index.html and Saved on disk; owner reports unchanged source after browser refresh. Browser save/reload passes; owner editor process restart not explicitly demonstrated.

Preview: restricted static HTML and inline CSS, reconstructed allowlist, sandboxed iframe and restrictive CSP, no active links/forms/scripts/remote assets. 12 Workspace tests, race, vet/build and actual Base-backed HTTP wrapper/content 200 with original source unchanged pass in Linux Go 1.23.2. Exact updated hashes checked. Chromium timed out in container; owner screenshot confirms visible headings, paragraphs and saved-source rendering. Owner added two buttons, which rendered as plain text because button was excluded. Browser sandbox policy enforcement has not been independently verified. Not a full HTML5 renderer or production security boundary.

Preview correction: buttons now rendered as disabled type=button visual controls; no event or form attributes accepted. 13 Workspace tests PASS (0.011s), race PASS (1.071s), vet/build pass in Linux Go 1.23.2. Owner retest pending. No source changes on owner PC.

Next: verify visual buttons; prioritize functional foundations and durable workspace storage, multi-file editing, controlled execution, and publishing before professional editor UI design. Dedicated lightweight browser using an established maintained engine remains planned, not implemented.


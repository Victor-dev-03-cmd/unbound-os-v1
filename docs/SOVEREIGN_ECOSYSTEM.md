# ADR-006 — Zero-Gatekeeper and Sovereign Local-First Ecosystem

Date: 2026-12-04 (Asia/Colombo)
Status: Accepted architectural requirements by founder directive; implementation pending except explicitly verified existing modules.
Supersedes the scope and execution priority of ADR-005 where inconsistent; retains ADR-004/005 measurement, portability, security and hardware acceptance requirements and FOUNDING.md.

## Non-negotiable requirements

UNBOUND is a self-contained learning, development and distribution ecosystem, not merely an editor. Student-side basic development, local testing, version history, knowledge access and local publication must not depend on paid accounts, domains, API subscriptions, commercial app stores, always-online origin servers or mandatory heavyweight frameworks. Economic and vendor barriers must not be reintroduced through defaults. No corporate affiliation or advocacy is required. Lightweight feature scope is intentional: Tree-sitter syntax parsing and esbuild transpilation are primary candidates; full semantic LSP and type checks are optional on-demand capabilities, not default background requirements. Do not mislabel capabilities or imply that security updates are optional. Preserve user choice of compatible tools. No claim about undisclosed corporate motives is necessary.

Zero-Gatekeeper removes financial and vendor prerequisites, not security, consent, child safeguarding, licensing, platform rules, or honest disclosure of physical infrastructure costs.

## Four mandatory ecosystem pillars

### A. Local Mail and Auth
Retain existing native Go Mail SMTP capture, SQLite inbox and scoped development OTP. Current default SMTP 127.0.0.1:2525; protected disposable test instance 2526/7073; never expose unauthenticated SMTP externally. Current synthetic OTP roundtrip tested; no real identity/email ownership or outbound Internet delivery. Auth is a library, not a separate daemon yet. Target: on-demand per-project isolated service, authenticated queue, durable outbox with stable IDs, expiry, retry/backoff, quotas and explicit consent. Delay-tolerant synchronization to origin or community node when connected; do not synchronize plaintext OTPs, private test mail or credentials by default. Expired challenges never become valid because of reconnect. Separate external email delivery from local capture; external delivery requires reachable infrastructure, DNS, abuse controls and deliverability review.

### B. Base and local-first backend
Retain existing Base schema-1 SQLite project registry. Integrate PocketBase as a built-in available on-demand backend option with project-specific database, file storage, auth and REST API; independent from Base's registry schema. Candidate default 127.0.0.1:8090, configurable, per-project access controls and private directories. Pin compatible versions, test backup/restore and migrations. PocketBase upstream warns against production-critical use without migration maintenance; no public production claim yet. Native Go + SQLite remains the fallback and data portability path. Target origin gateway: student-free subdomain namespace on a shared legitimately controlled domain, local names/LAN access offline. Public DNS, HTTPS, ISP reachability, CGNAT, power and server capacity must be addressed. No per-student domain purchase; no promise of free global DNS delegation or perpetual zero-cost public hosting.

### C. Offline Git and code safety
Native Git per project, local commits, history, diff and restore without GitHub/account/network. Git bundle/export to independent removable backup, tested restore. Forgejo (preferred evaluation candidate) or Gitea for on-demand local/community forge, candidate 127.0.0.1:3000, configurable. No mandatory always-on per-student server. Private repos default, authenticated remotes, no automatic public pushes, no untrusted CI execution. Sync Git refs with explicit conflict handling; never silently force-push or overwrite. Git is version history, not a complete backup by itself.

### D. App distribution and offline knowledge
UNBOUND Store: local catalog, PWA/web and signed Android APK artifacts, source/export and Linux packages where feasible; offline USB/LAN distribution, signed manifests, checksums, provenance, licenses, versioned updates, revocation, explicit installation and publication consent. Keep private/student-identifying content out of public catalogs by default. No commercial store membership required for UNBOUND-native routes. Android developer verification and OS installation rules still apply, including evolving regional enforcement; iOS native alternative distribution is region- and platform-rule-dependent. PWA capabilities/secure-context requirements differ by browser; no promise of unrestricted installation on every device. Do not bypass platform safeguards.
UNBOUND Knowledge: Kiwix/ZIM packs, on-demand reader or kiwix-serve candidate 127.0.0.1:8081, configurable; licensed redistributable offline documentation, mathematics, science, electronics, robotics, medicine education and safe aerospace/orbital mechanics. Curated age-appropriate content, source/version/language metadata, storage-selectable packs, checksums, no mandatory Internet. No unsafe weapons construction or medical diagnosis claims.

## Node topology and synchronization
Student node remains fully useful offline. Optional community/school nodes serve shared read-only package/knowledge caches and private authorized Git/artifact exchange. Origin initially founder-owned PC but never a single indispensable runtime dependency. Keep public gateway isolated from personal workstation; no public exposure until threat model, firewall, TLS, access controls, backups and recovery tests pass. Durable signed event/artifact manifests, bounded queues, stable IDs, idempotent retry, acknowledgment after durable commit, conflict reporting, explicit opt-in sharing, revocation and offline USB transfer. Separate private data from public artifacts. No automatic synchronization of student personal data, secrets or whole database files. All services available as core ecosystem capabilities, activated on demand to protect 2–4 GiB RAM budget. Measure aggregate usage and enforce limits; no blanket zero-lag promise.

## Revised execution order and acceptance gates
0. Preserve current verified modules and permanent workspaces; maintain benchmark/resource inventory and documented threat model as cross-cutting prerequisites.
1. Offline native Git and recoverable multi-file backups; test commit/history/bundle/restore on disposable projects.
2. Local service lifecycle and isolation boundary; per-project Mail/Auth and PocketBase integration with synthetic fixtures, resource budgets, account/session rules and retention.
3. Signed offline toolchain and knowledge packs (Kiwix), verified import/export and storage quotas.
4. Isolated lightweight compiler/runtime adapters and output routing; fail closed if OS isolation unavailable. Trusted benchmark harness before untrusted execution.
5. Local Store and PWA/static export, signed artifact catalog; APK build/distribution where verified hardware and platform support permit.
6. Community/origin store-and-forward sync, local namespace, conflict and outage recovery; public hosting/email only after secure deployment acceptance.
7. Professional Studio/Browser UI, OS image integration, actual 2/4 GiB hardware tests and child-safe pilot. Browser/runtime work may proceed in parallel when prerequisites permit.

No mandatory always-on service, paid cloud or paid vendor account. Existing GitHub mirror is optional; preserve independent copies. Release acceptance requires actual test logs, offline functional tests, provenance/license checks, data recovery, resource measurements, security review and explicit limitations. This ADR does not install any package or implement new services.

## Upstream references
- https://pocketbase.io/docs/
- https://pocketbase.io/docs/going-to-production/
- https://forgejo.org/
- https://get.kiwix.org/en/faq/
- https://developer.android.com/developer-verification
- https://developer.apple.com/documentation/technologyoverviews/distribution

## Founder clarification — implementation continuity (2026-12-04)

ADR-006's four ecosystem pillars remain mandatory, but its proposed sequencing is corrected: resume the existing UNB-04 compiler/runtime work first. Do not divert to Git or other pillars before the current runtime adapter slice. Preserve all prior requirements. First lightweight profile module and fixed diagnostics now implemented; continue verified toolchain provisioning and OS isolation before arbitrary project execution. Other ecosystem work remains on the roadmap.

# Architecture — initial decisions

- Origin node: project owner's PC; not a prerequisite for student-side operation.
- Student node: Debian Minimal + Openbox (proposed), Go core, SQLite, native Git, local SMTP/OTP testing, embedded HTML/CSS/Vanilla JS dashboard.
- Services bind to loopback by default; optional services start on demand.
- School/community nodes: optional LAN replicas; durable store-and-forward synchronization, signed manifests, USB transfer and conflict handling.
- Public hosting/email: conditional on internet connectivity, reachable infrastructure, DNS, deliverability and secure isolation. No open mail relays. Do not expose personal PC services before a threat model and network audit.
- Privacy: collect minimum data; student content private by default; controlled sharing and age-appropriate safeguards.
- Targets: 2–4 GiB RAM, CPU-only; 200–300 MiB idle OS target to validate, not a measured result.
- Toolchain, browser, science, AI and hardware labs will use maintained open-source components where feasible; advanced workloads may need additional resources.

## Mandatory ecosystem amendment — ADR-006

See [Zero-Gatekeeper and Sovereign Local-First Ecosystem](SOVEREIGN_ECOSYSTEM.md) for the accepted founder requirements and revised execution order. Core capabilities: native Go local Mail/Auth, Base SQLite and on-demand PocketBase, native Git with Forgejo/Gitea, local Store with PWA/signed APK and Kiwix knowledge packs. Optional origin/community synchronization and student-free shared subdomains subject to secure infrastructure feasibility. Core availability does not mean always-on daemons. No mandatory vendor or paid account; retain safety, privacy, provenance and platform constraints. No new implementation claimed.

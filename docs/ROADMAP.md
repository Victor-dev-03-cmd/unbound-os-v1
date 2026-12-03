# Roadmap — revised by ADR-006 (2026-12-04)

This execution order supersedes the initial milestone sequence; existing commit identifiers UNB-00 through UNB-04 remain historical.

1. Preserve verified Core/Base/Mail/Auth/Workspace, multi-file source and permanent storage. Resource inventory, trusted benchmarks and threat model are cross-cutting prerequisites.
2. Offline native Git, nested filesystem, backup and tested restore; evaluate on-demand Forgejo/Gitea.
3. Local service lifecycle/isolation, protected per-project Mail/Auth and PocketBase backend integration.
4. Signed offline toolchain and Kiwix knowledge packs; storage-aware distribution.
5. Isolated lightweight compiler/runtime adapters, resource admission and output routing.
6. Local Store, PWA/static export, signed artifacts and APK distribution where supported.
7. Community/origin delay-tolerant synchronization, shared namespace and secure public hosting/email acceptance.
8. Professional editor/browser UI, bootable OS, science/AI/electronics/medicine/engineering labs, accessibility, physical 2/4 GiB benchmarks and safeguarded pilot.

See [ADR-006](SOVEREIGN_ECOSYSTEM.md) for prerequisites, limitations and acceptance gates. No additional implementation is claimed by this roadmap revision.

## Founder clarification — implementation continuity (2026-12-04)

ADR-006's four ecosystem pillars remain mandatory, but its proposed sequencing is corrected: resume the existing UNB-04 compiler/runtime work first. Do not divert to Git or other pillars before the current runtime adapter slice. Preserve all prior requirements. First lightweight profile module and fixed diagnostics now implemented; continue verified toolchain provisioning and OS isolation before arbitrary project execution. Other ecosystem work remains on the roadmap.

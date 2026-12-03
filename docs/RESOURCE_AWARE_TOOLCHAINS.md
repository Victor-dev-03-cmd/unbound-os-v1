# ADR-004 — resource-aware toolchains, lightweight by default

Date: 2026-12-04 (Asia/Colombo). Status: proposed engineering direction, reflecting owner feedback. No runtime or package installation changes in this decision.

## Requirements

Students on 2–4 GiB machines should be able to learn and build useful software without mandatory paid services, Node.js, Electron, always-on language servers, containers or heavyweight frameworks. Installing a toolchain is not the same as running it. Offer lightweight defaults and optional compatibility kits rather than excluding students from industry-standard ecosystems. No guarantee of running arbitrary workloads or every language without lag. Publish measured capability limits.

## Candidate profiles

- Lightweight learning: QuickJS for suitable ECMAScript exercises, minimal isolated CPython for general Python, MicroPython for embedded/subset exercises, TCC for supported C, SQLite for local SQL, on-demand gcc/g++/rustc/Go/PHP CLI. Native static HTML/CSS and a maintained browser rendering engine. No mandatory background analyzers. These are candidates, not implemented adapters. Duktape has limited modern ECMAScript support. TCC is not a C++ compiler. QuickJS does not implement the Node.js/npm ecosystem. Bun uses JavaScriptCore, not V8. MicroPython is not CPython-compatible for all libraries.
- Compatibility: separately installed, explicitly selected Node.js/npm, Cargo, full GCC/Clang, full CPython and scientific libraries, JVM and other toolchains where supported. Detect versions and capabilities; do not silently substitute an incompatible runtime. Use the same source formats, clear diagnostics and portable project metadata.
- Large builds: queue one job at a time; build incrementally; limit parallelism; optional explicitly authorized LAN build worker on a more capable machine, offline transfer where practical. Never require paid remote compute or upload private source automatically. If no hardware can complete the workload, explain the actual limitation.

## Proposed resource controller

Measure total host available memory, swap activity, process-tree peak memory, CPU time, disk usage and UI latency. Distinguish idle OS, Studio, browser, compiler/build and runtime footprints. Set a provisional low-RAM policy of one build/run job at a time and reserve at least 512 MiB of available memory before admitting a job (subject to real hardware tuning). A target of 200–300 MiB idle OS remains unverified and excludes browser/build loads. Avoid continuous polling and background compilation on low-memory profile. Prefer on-demand services, bounded caches and reusable build artifacts. Use OS-enforced memory/CPU/PID limits, network isolation, filesystem isolation and process-tree cleanup; heap limits alone are not sufficient. Fail closed when isolation is unavailable; never run arbitrary student source directly from the browser on the host. Do not disable safety limits to improve benchmarks. Resource limits cannot guarantee zero lag; builds may be slow or fail.

## Web development and SEO

Next.js is optional, not a Google ranking prerequisite. Provide crawlable semantic HTML, titles, descriptive metadata, canonical URLs where appropriate, accessible links, sitemap and correct HTTP status codes. Proposed native static export and Go server-side templates can support useful sites without Node.js. The existing restricted preview is not yet a production exporter. Next.js static export is possible for supported features, but still needs its build toolchain and cannot support all server features.

References: https://developers.google.com/search/docs/crawling-indexing/javascript/javascript-seo-basics ; https://nextjs.org/docs/app/guides/memory-usage ; https://nextjs.org/docs/app/guides/static-exports ; https://bellard.org/quickjs/quickjs.html ; https://duktape.org/ ; https://bun.com/docs/runtime/nodejs-compat ; https://bellard.org/tcc/ ; https://docs.micropython.org/en/latest/genrst/ ; https://nodejs.org/api/cli.html

## Initial measurements (not a physical PC benchmark)

Debian 13.3 Linux amd64 container, about 5947 MiB total RAM, no swap. GNU time peak RSS (%M), three invocations of trivial print-42 programs, median reported in KiB:
- Node v22.16.0: 23796
- System CPython 3.13.5 with -I -S: 4992
- Preconfigured virtual-environment CPython 3.13.5 default startup: 95260; with -I -S: 5120
- PHP CLI 8.4.24: 10744
- GCC 14.2.0 tiny C compile -O0: 11520
- Go 1.23.2 build -p=1, offline module resolution: first 52316, subsequent 12692 and 12552 (cache effects)
- Tiny compiled C program: 384 (single sample); tiny compiled Go program: 1692 (single sample).

The tests used trusted fixed snippets only, not student code. These are short-lived process peak-RSS observations, not aggregate process-tree peaks, not a full web project benchmark, not proof of isolation. Python -I -S omits normal site startup and may exclude dependencies; it is not a security sandbox. QuickJS/TCC/rustc were not available in this container and were not measured. No new packages installed. Large-project and actual 2/4 GiB tests are still required.

## Next implementation sequence

1. Read-only host resource inventory and explicit lightweight/compatibility profile metadata.
2. Reproducible benchmark harness with fixed trusted fixtures and documented measurements, then test owner PC and a 2 GiB target.
3. Durable backup, nested filesystem and toolchain provenance/version checks.
4. Isolated job runner and resource admission controls before exposing Run.
5. First lightweight executable adapters with actual tests (Python, QuickJS, TCC candidates), optional compatibility adapters and output routing.
6. Verified offline package bundles, static export and publishing, optional LAN worker, professional editor UI later.

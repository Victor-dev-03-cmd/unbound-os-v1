# ADR-005 — open standards and hardware-inclusive language kits

Date: 2026-12-04 (Asia/Colombo). Status: candidate implementation policy; scope and execution order amended by accepted ADR-006 (SOVEREIGN_ECOSYSTEM.md). This is a candidate matrix, not a supported-runtime release or a benchmark report. Read with ADR-004 (RESOURCE_AWARE_TOOLCHAINS.md).

## Mission and acceptance rules

UNBOUND should make software, web, AI and scientific development accessible on existing affordable hardware. No mandatory proprietary service, framework, heavyweight runtime or hardware upgrade for the basic development workflow. Users may still choose compatible industry toolchains. Modernity is assessed by capability, maintained security, interoperability and measured resource cost, not by vendor adoption alone. Do not infer corporate motives from performance recommendations. Preserve open formats, source portability and user control. Keep security updates; support older hardware with maintained software, not indefinitely vulnerable versions.

## Candidate matrix supplied by founder, with engineering qualifications

| Area | Lightweight candidate | Compatibility/qualification |
|---|---|---|
| HTML/CSS | WebKitGTK + JavaScriptCore; Lexbor/LiteHTML for limited rendering/parsing tasks | Measure full browser process tree; no fixed 50–80 MB promise. Lexbor/LiteHTML are not drop-in full interactive browser replacements. Stylo is a CSS subsystem, not a complete browser. |
| JavaScript | QuickJS, native browser JS | Node/Bun optional; QuickJS lacks full Node APIs/npm compatibility; no fixed 2 MB promise. |
| TypeScript | Native esbuild executable | Transpilation/bundling, not full type checking; tsc on demand when needed. Sucrase needs a JS runtime. |
| Python | Minimal CPython, optional uv | Offline cached packages and pinned dependencies; uv does not lower application runtime RAM automatically. Preserve CPython library compatibility. |
| C | TCC for supported learning exercises | GCC/Clang for standards, optimization and wider compatibility; GDB on demand. |
| C++ | On-demand g++/Clang | Compiler memory varies with templates, headers and optimization. |
| Rust | rustc; Cargo with low parallelism | rust-analyzer optional, not always-on. |
| Go | Official Go toolchain | Limit build parallelism; cache bounded; gopls optional. |
| Java | OpenJDK headless; jlink for application runtime images | jlink is not a substitute for development JDK; disk image size is not RAM. Liberica Lite is another candidate subject to redistribution review. |
| Kotlin | kotlinc with JDK | Kotlin/Native optional, not necessarily cheaper to build; Gradle optional when project permits. |
| PHP | PHP CLI, local development server | Not public production server. |
| Ruby | CRuby minimal; mruby for subset/embedded | mruby not full Ruby/gem substitute. |
| Lua | Lua, LuaJIT | LuaJIT compatibility is version-dependent, not all newer Lua features. |
| Fortran | gfortran | Workload-dependent memory; scientific libraries optional. |
| Assembly | NASM and GNU ld | Target architecture-specific; execution isolation mandatory. |
| SQL | SQLite; optional DuckDB | Analytics memory and disk spill require limits, no arbitrary SQL execution on host. |
| R | R CLI | Radian optional; package/data sizes vary. |
| Julia | Julia CLI, optional prebuilt sysimages | Sysimages may reduce startup/compilation latency, but build cost and RAM are workload dependent; version/architecture compatibility required. |
| Extension | Tree-sitter and versioned declarative JSON adapter metadata | Tree-sitter handles syntax, not full semantic completion/type checking; LSP optional. Treat manifests as untrusted data; never execute arbitrary commands directly from manifests. |

All numerical RAM, binary size and speed estimates in the suggested matrix are hypotheses until independently measured on target hardware. No unconditional 2–4 GiB compatibility or zero-lag claim.

## Native development without compulsory frameworks

Plain HTML, CSS and ECMAScript, HTTP, Go templates or other suitable open backends, SQLite and portable data formats can serve useful websites and applications. Node.js/Next.js not compulsory for this path. Lighthouse legacy-JavaScript insight identifies avoidable transforms/polyfills targeting older browsers; it does not require frameworks or forbid vanilla JavaScript. Maintain browser compatibility deliberately (progressive enhancement and feature detection). Do not equate updated security with forced adoption of heavy dependencies.

For AI distinguish building an application, running inference, fine-tuning and training large models. A small native app and classical ML can be candidates for low-memory offline education; model weights, tensors, context, data and compute determine feasibility. Quantized small-model inference and optional authorized LAN workers can be evaluated later. No promise that arbitrary large models can run or train on 2 GiB.

## Acceptance gates before advertising any kit as supported

Record architecture, versions, licenses and source provenance, dependency sizes, offline availability, startup latency, peak aggregate memory, elapsed build/run time, cache/disk cost, responsiveness while Studio is open, functional compatibility and failed/aborted cases. Test on real 2 and 4 GiB machines or clearly labeled constrained test environments. One foreground job initially; no automatic downloads, no silent runtime substitution, no always-on heavy analyzers. Isolate untrusted compilation/execution with OS-enforced resource, network, filesystem and process limits. Fail closed. Preserve data and allow job cancellation. Offer a lighter alternative, reduced workload or optional local worker when measured capability is insufficient.

Next implementation: follow ADR-006 revised execution order; resource inventory and trusted benchmarks remain cross-cutting prerequisites. Lightweight feature scope is intentional; full semantic LSP/type checking remains optional on demand. Keep professional UI design later. No packages or runtimes are installed by this ADR.

## Primary references

- https://developer.chrome.com/docs/performance/insights/legacy-javascript
- https://www.webkitgtk.org/security.html
- https://bellard.org/quickjs/quickjs.html
- https://esbuild.github.io/content-types/
- https://docs.astral.sh/uv/concepts/cache/
- https://docs.oracle.com/en/java/javase/26/docs/specs/man/jlink.html
- https://tree-sitter.github.io/tree-sitter/3-syntax-highlighting
- https://duckdb.org/docs/current/guides/performance/environment
- https://julialang.github.io/PackageCompiler.jl/stable/sysimages.html

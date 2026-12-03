# Universal language adapters — proposed v0 contract

Status: design specification, not implemented runtime. Owner direction: functional workflow first, professional interface later. Enable low-resource students to work in any language for which a maintained toolchain and compatible adapter exist, without mandatory paid services.

A language adapter describes stable ID, manifest version, supported file extensions, toolchain requirements, available actions (check/build/run/test/debug), input/output types, and offline package requirements. Core owns validation, toolchain discovery, project paths, resource limits, job lifecycle and output routing. Adapters do not receive unrestricted host paths or shell execution permissions. No automatic execution or installation from a project manifest. Start with built-in reviewed adapters, later consider separately installed versioned plugins and provenance checks.

Output categories: static web preview; isolated browser/JS execution; terminal stdout/stderr/exit status; GUI output through isolated display mechanism; build artifact and structured diagnostics. Compiler and interpreter execution must be isolated before exposing Run in the browser. A timeout alone is not a sandbox. Separate untrusted execution UID/filesystem/network and resource controls, bounded output, process-tree cleanup and explicit permissions required. No real student data while threat model incomplete.

Candidate first adapters: HTML/CSS static preview; Python interpreter; C/C++ compiler; Go; Rust/Cargo; JavaScript runtime and browser. Each requires individual tests and offline toolchain packaging; no claim of current support for these languages beyond existing restricted HTML preview.

Sequence: durable workspace copy -> multi-file filesystem -> adapter manifest validation/discovery -> isolation and job runner -> first executable language adapter -> output routing -> further adapters -> export/Git/publishing -> professional editor design. Preserve existing user files. Measure on 2–4 GiB hardware. Dedicated browser uses a maintained engine, not a new renderer written from scratch.

## Implemented metadata slice

Workspace now includes a built-in registry for HTML, CSS, JavaScript, TypeScript, Python, C, C++, Rust, Go, Java, PHP and SQL. It validates duplicate IDs/extensions, detects by extension, displays planned output, and locates candidate executables using PATH without executing them. No dynamic plugin manifests or actual language execution implemented. An executable candidate is not a verified compatible or trusted toolchain. Unknown files remain editable.

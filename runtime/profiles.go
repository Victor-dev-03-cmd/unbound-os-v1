package runtimekit

// Profile describes the lightweight candidate, not a guarantee of compatibility.
type Profile struct {
	ID, Lightweight, Compatibility, Probe string
}

func Profiles() []Profile {
	return []Profile{
		{"html", "WebKitGTK / existing restricted preview", "Full browser", ""},
		{"css", "Native browser CSS", "Full browser", ""},
		{"javascript", "QuickJS (qjs)", "Node.js / Bun", "quickjs"},
		{"typescript", "esbuild native executable", "tsc on demand", "esbuild"},
		{"python", "Minimal CPython", "Full CPython / optional uv", "python"},
		{"c", "TCC", "GCC / Clang", "tcc"},
		{"cpp", "On-demand g++", "Clang / full build tools", ""},
		{"rust", "On-demand rustc / Cargo", "Optional rust-analyzer", ""},
		{"go", "Go with bounded build parallelism", "Optional gopls", ""},
		{"java", "OpenJDK headless", "Optional jlink runtime image", ""},
		{"kotlin", "kotlinc + JDK", "Gradle / Kotlin Native", ""},
		{"php", "PHP CLI", "Full PHP stack", ""},
		{"ruby", "Minimal CRuby / mruby subset", "Full Ruby gems", ""},
		{"lua", "Lua / LuaJIT", "Version-specific Lua libraries", ""},
		{"fortran", "gfortran", "Scientific libraries", ""},
		{"assembly", "NASM + GNU ld", "Target-specific assembler", ""},
		{"sql", "SQLite", "Optional DuckDB / server DB", ""},
		{"r", "R CLI", "Optional R packages", ""},
		{"julia", "Julia CLI", "Optional prebuilt sysimage", ""},
	}
}

func Lookup(id string) (Profile, bool) {
	for _, p := range Profiles() {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

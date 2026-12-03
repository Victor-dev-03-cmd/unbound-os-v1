# UNBOUND Base — local persistence preview

This separate, on-demand command stores project names in a native SQLite database. It does not start a daemon or listen on any port. The existing Core Engine remains independent and unchanged.

## Build (Ubuntu/Debian Linux)
Requires a supported Go toolchain, a C compiler, pkg-config, and maintained system SQLite development headers/library. Check:
    
    command -v gcc pkg-config
    pkg-config --modversion sqlite3

If missing, install the free distribution packages (requires package repository access once):
    
    sudo apt install gcc pkg-config libsqlite3-dev

From the repository root:
    
    cd base
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    go vet ./...
    go build -o /tmp/unbound-base .

Smoke test with disposable private storage:
    
    DATA_DIR=$(mktemp -d)/base
    /tmp/unbound-base --data-dir "$DATA_DIR" init
    /tmp/unbound-base --data-dir "$DATA_DIR" add "Science Lab"
    /tmp/unbound-base --data-dir "$DATA_DIR" list

Expected list: [{"id":1,"name":"Science Lab"}]

Omit --data-dir to use $XDG_DATA_HOME/unbound/base or ~/.local/share/unbound/base. Use a trusted local Linux filesystem; do not put the database inside the public Git repo. Use only invented project names for this preview.

## Limits and security
Schema version 1, transactional initialization, prepared statements, private directory/file modes, final-component symlink rejection, 2-second busy timeout. This is a trusted single-user CLI prototype, not a multi-user security boundary. Does not yet implement pagination, database size quotas, backup/recovery, authentication, encryption, sync, REST integration or SMTP/OTP. Do not use real student records or expose to a network. SQLite is an existing open-source engine, not a newly written database engine. No third-party Go modules; system SQLite and C toolchain are required for this separate module. No paid dependencies.

## Verified in Linux amd64 container
Go 1.23.2, system SQLite 3.46.1: three test functions pass, go vet and go build pass. Offline module resolution. Separate-process init/add/list success; database file 12,288 bytes, executable 2,722,912 bytes. These are not physical hardware benchmarks. Owner retest pending.

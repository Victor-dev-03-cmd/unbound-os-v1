# UNBOUND Workspace — integrated diagnostic dashboard

First local integration slice. Read-only startup snapshot, not a complete IDE or live monitoring dashboard. It checks Core health, runs the trusted local Base executable to count disposable test projects, reads the protected Mail inbox count, and optionally exercises Auth end-to-end once at startup. The synthetic OTP is sent via local SMTP and retrieved via the protected inbox, then verified against a fixed server-side scope; replay must fail. The code and token are not shown in the dashboard. The synthetic message remains in the test inbox. Do not use real data.

Requirements: running Core (7071), protected disposable Mail (SMTP 2526, HTTP 7073), its private token file, Go and existing Base/SQLite build dependencies. No external Go modules; local replace points to ../auth. Do not stop other services. From repository root:

    WORK_DIR=$(mktemp -d)
    (cd base && GOPROXY=off GOTOOLCHAIN=local go build -o "$WORK_DIR/unbound-base" .)
    "$WORK_DIR/unbound-base" --data-dir "$WORK_DIR/base" init
    "$WORK_DIR/unbound-base" --data-dir "$WORK_DIR/base" add "Science Lab"
    cd workspace
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    go vet ./...
    GOPROXY=off GOTOOLCHAIN=local go run . --base-bin "$WORK_DIR/unbound-base" --base-dir "$WORK_DIR/base" --mail-token-file "$TOKEN_FILE" --demo-otp

TOKEN_FILE must refer to the existing protected disposable Mail server's private token, not its contents. If missing, identify the server launch arguments or use the token path from the Mail setup terminal. Do not print the token. Open http://127.0.0.1:7074 or read /api/v1/status. Expected four PASS cards if dependencies are reachable. All ports configurable; must be distinct. Omit --demo-otp to avoid sending a message; Auth reports SKIP. Each demo uses one inbox slot, restart repeats the demo if flag is present. Do not clear valuable mail.

Bounded HTTP client responses, no proxy/redirect, exact loopback Host checks, GET/HEAD only, CSP, private token ownership/mode and no symlink final component, bounded Base output and timeout. Startup snapshot reports CHECK rather than inventing success. No sensitive content rendered, but any local process can read status/counts. Trusted single-user test setup; SMTP is still unauthenticated; no account management, browser session, multi-user isolation, real email ownership, live polling, encrypted storage or full audit. No LAN/Internet exposure.

Container Linux amd64 / Go 1.23.2: three workspace tests, race test, vet/build passed. Live integration with previously built Core/Base/protected Mail binaries and exact OTP/scoped source hashes returned four PASS cards and HTML HTTP 200. Owner validation pending.

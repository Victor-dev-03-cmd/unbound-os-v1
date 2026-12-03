# UNBOUND Core — first executable slice

Development preview 0.0.1-alpha. A Go standard-library-only, loopback-only HTTP daemon with an embedded HTML dashboard and read-only health API. No dependencies to download at build time once Go is installed. Use a currently security-supported Go toolchain compatible with the minimum module version (1.23).

From the repository root:

    cd core
    go test -v ./...
    go vet ./...
    go run .

Open http://127.0.0.1:7070/ and http://127.0.0.1:7070/api/v1/health in a local browser. Stop with Ctrl+C. If port 7070 is already in use, leave other projects running and choose a free local port: `go run . --port 7071`. Open http://127.0.0.1:7071/ instead. The port is configurable, but the listener remains IPv4 loopback-only; Host validation follows the chosen port. Do not expose the port to LAN or Internet.

Security: IPv4 loopback binding, exact Host check, GET/HEAD only, CSP and no external assets, HTTP timeouts. Not an authentication boundary for other local processes. No private student data, SMTP, OTP, SQLite, sync or production hosting implemented yet.

Next: durable local SQLite storage and bounded SMTP capture, then development OTP. License and namespace clearance remain pending. No release or OS ISO yet.

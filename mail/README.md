# UNBOUND Mail — protected development inbox preview

Local SMTP capture, not production mail. No outbound relay, DNS dependency, TLS or verified identity. Only .test recipients, one per message. SMTP and HTTP bind IPv4 loopback only. SMTP is still unauthenticated; any local process may inject mail. The inbox HTTP API now requires a bearer token, but this is not isolation from malicious processes running as the same OS user. Use synthetic content only; no real credentials, OTPs or student data.

Build requires Linux, CGO, Go, gcc, pkg-config and system SQLite development headers. No third-party Go modules. From mail/:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    go vet ./...
    go build -o /tmp/unbound-mail .

Keep existing Mail and Core processes running. Use a new disposable directory and distinct free ports to avoid modifying the existing inbox:

    TEST_DIR=$(mktemp -d "$HOME/unbound-mail-sec.XXXXXX")
    python3 - "$TEST_DIR/token" <<'PY'
    import os, secrets, sys
    fd = os.open(sys.argv[1], os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, "w") as f:
        f.write(secrets.token_hex(32))
    PY
    printf '%s\n' "$TEST_DIR"
    /tmp/unbound-mail --smtp-port 2526 --http-port 7073 --data-dir "$TEST_DIR/db" --token-file "$TEST_DIR/token"

Token file must be absolute, owned by the current user, mode 0600, regular, not a symlink, exactly 64 hex characters with no newline. Store it in a private trusted directory. Never print or commit the token. The token is loaded at startup; restart to rotate it. Old launch commands without --token-file now fail intentionally. Omit --data-dir for volatile mode, still requiring the token.

In another terminal, substitute the test directory path printed above (not the token):

    TEST_DIR=/absolute/path/to/new/test/directory
    python3 - "$TEST_DIR/token" <<'PY'
    import pathlib, smtplib, sys, urllib.request, urllib.error
    token = pathlib.Path(sys.argv[1]).read_text()
    url = "http://127.0.0.1:7073/api/v1/inbox"
    def call(method="GET", auth=True, confirm=False):
        headers = {}
        if auth:
            headers["Authorization"] = "Bearer " + token
        if confirm:
            headers["X-Unbound-Confirm"] = "clear-all"
        try:
            with urllib.request.urlopen(urllib.request.Request(url, headers=headers, method=method), timeout=5) as r:
                print(method, r.status, r.read().decode())
        except urllib.error.HTTPError as e:
            print(method, e.code)
    with smtplib.SMTP("127.0.0.1", 2526, timeout=5) as s:
        s.sendmail("dev@local.test", ["student@local.test"], "Subject: Security test\r\n\r\nSynthetic message")
    call(auth=False)   # 401
    call()            # 200
    call("DELETE")    # 400, no explicit confirmation
    call("DELETE", auth=False, confirm=True) # 401
    call("DELETE", confirm=True) # 204; intentionally clears only this disposable inbox
    call()            # 200 []
    PY

Do not use this clear test on an inbox containing data you want to retain. Stop only the new test server with Ctrl+C. Restart with identical parameters and use an authorized GET to confirm the empty inbox persists. Clear is logical deletion, NOT forensic secure erasure; backups, disk pages or snapshots may retain data. Existing persistent databases remain schema 1 compatible. SQLite write precedes SMTP acknowledgment; failed clear leaves in-memory data intact.

Limits: 16 messages, 64 KiB/message, four SMTP sessions, 30-second deadline, 4096-byte line buffer and 100 commands/session. Private storage, exact Host check, no CORS, no rendered HTML. HTTP connection concurrency, automatic retention, user/session identity, encrypted transport/storage, backup/recovery, graceful shutdown and full security audit remain pending. Never expose these development listeners to LAN or Internet.

Verified Linux amd64 container, Go 1.23.2, SQLite 3.46.1: 10 tests (0.041s), race test (1.047s), vet/build and live SMTP + unauthorized/authorized GET and DELETE + restart all pass. Binary 7683616 bytes. Owner retest pending.

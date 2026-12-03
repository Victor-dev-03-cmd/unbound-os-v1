# UNBOUND Mail — persistent development inbox preview

Local SMTP capture, not production mail. No outbound relay, no DNS dependency, no TLS/authentication or identity verification. Only .test recipients, one per message. Both listeners are IPv4 loopback. Any local process can read the inbox: synthetic content only, no real passwords, OTPs or student data.

Build requires Linux, CGO, Go and system SQLite development headers (gcc, pkg-config, libsqlite3-dev), already present on the owner's test PC. No third-party Go modules. From mail/:

    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    go vet ./...
    go build -o /tmp/unbound-mail .

Stop only the old UNBOUND Mail process using Ctrl+C in its terminal. For a persistent test directory, choose an absolute path on a trusted local Linux filesystem:

    MAIL_DIR=$(mktemp -d "$HOME/unbound-mail-test.XXXXXX")
    printf '%s\n' "$MAIL_DIR"
    /tmp/unbound-mail --smtp-port 2525 --http-port 7072 --data-dir "$MAIL_DIR"

In another terminal:

    python3 - <<'PY'
    import smtplib
    with smtplib.SMTP("127.0.0.1", 2525, timeout=5) as s:
        s.sendmail("dev@local.test", ["student@local.test"], "Subject: Persistent test\r\n\r\nHello")
    PY
    curl http://127.0.0.1:7072/api/v1/inbox

Stop only Mail, then restart with the identical data directory and ports, and read the API again without sending another email. Message must remain. Omit --data-dir to retain volatile mode; old RAM messages are not migrated. Database mode 0600, directory mode 0700; SQLite schema 1, prepared inserts and synchronous FULL, cooperative exclusive process lock. Storage commits before SMTP 250; failure returns 452. No guarantee against every power-loss/filesystem scenario. Use a trusted single-user directory, not the Git repo. Do not edit the DB while Mail is running.

Limits: 16 messages, 64 KiB per message, four SMTP sessions, 30-second deadline, 4096-byte line buffer, 100 commands/session. Persistent full inbox remains full after restart; deletion/retention UI pending. JSON read-only API, no rendered HTML, exact Host checks. Local authentication, HTTP connection limits, encryption, graceful shutdown, backup/recovery and production audit pending. No public network exposure.

Verified Linux amd64 container / Go 1.23.2 / SQLite 3.46.1: six tests, vet/build pass, actual Python SMTP + process termination/restart + identical JSON read pass; DB 8192 bytes mode 0600, executable 7673040 bytes. Owner retest pending.

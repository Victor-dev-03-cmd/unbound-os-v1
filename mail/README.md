# UNBOUND Mail — development capture preview

Separate on-demand Go standard-library module, not a production email server. No outbound delivery, no DNS dependency, no real identity verification. Both listeners are IPv4 loopback only. Only .test recipients, one recipient per message; no TLS, authentication or full SMTP extensions. Use invented addresses and content only. Any local process can access the inbox; no real passwords, OTPs or student data. Messages are volatile; restart clears them. No database or Core integration yet.

From repository root:

    cd mail
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    go vet ./...
    go run . --smtp-port 2525 --http-port 7072

In another terminal, use Python standard library:

    python3 - <<'PY'
    import smtplib
    with smtplib.SMTP("127.0.0.1", 2525, timeout=5) as s:
        s.sendmail("dev@local.test", ["student@local.test"], "Subject: UNBOUND test\r\n\r\nHello")
    PY
    curl http://127.0.0.1:7072/api/v1/inbox

If occupied, choose distinct free ports and change client addresses accordingly. Stop with Ctrl+C; do not expose listeners to LAN or Internet.

Limits: 16 captured messages, 64 KiB per message, 4 SMTP sessions concurrently, 30-second SMTP session deadline, 4096-byte input line buffer, 100 commands/session. Inbox is read-only JSON, exact Host validation, no rendered HTML. HTTP connection concurrency and broader local resource abuse still need hardening. No complete threat model or production audit yet.

Verified Linux amd64 container / Go 1.23.2: three test functions, vet/build, real Python SMTP submission and HTTP 200 inbox read. Binary 7,809,330 bytes; one RSS sample 6,512 KiB. Not a physical PC benchmark. Owner retest pending.

# UNBOUND Auth — development OTP engine

A process-local Go library, not an authentication server. Uses only the Go standard library. No listeners, no background daemon, no network or external providers.

Features: six-digit cryptographically random codes, 128-bit challenge IDs, per-engine random HMAC-SHA256 key, constant-time digest comparison, five-minute expiry, five failed attempts per challenge, single-use verification, mutex-protected state and a 128-entry bound. Expired entries are removed on issuance; used and locked entries occupy capacity until expiry. Restart invalidates all challenges. The raw code is returned to the trusted caller for synthetic delivery; it must not be logged or disclosed through a verification endpoint.

From repository root:

    cd auth
    GOPROXY=off GOTOOLCHAIN=local go test -v ./...
    GOPROXY=off GOTOOLCHAIN=local go vet ./...
    GOPROXY=off GOTOOLCHAIN=local go build ./...
    GOPROXY=off GOTOOLCHAIN=local go test -race ./...

Verified in Linux amd64 Go 1.23.2 container: six tests PASS (0.005s), race run PASS (1.017s), vet and build pass. No module downloads. Race test requires supported race toolchain and C compiler.

This is a synthetic challenge primitive, NOT proof of identity, email ownership or phone ownership. No Mail/Core integration yet. Before integration, enforce user/session/purpose binding, per-user and global issuance rate limits, local authentication/access control, safe delivery, and retention. Current Mail inbox is readable by local processes; do not send real credentials or OTPs through it. No student data or production use. Library has no executable or measured RAM footprint.

## Scoped challenge integration preview

Use a single NewScoped() engine for all application requests. Construct Scope from trusted, canonical principal and session identifiers and an allowed purpose (registration, login, reset). Issue(scope) and Verify(scope, id, code) enforce exact binding, three issuances per principal and 24 per engine in a rolling five-minute window, including consumed/locked challenges. The original New()/Issue()/Verify() primitive remains for existing tests and compatibility only: it does not enforce these limits, and must not be exposed in a request handler. Restart or a second engine resets quotas. Do not trust client-supplied scope, create one engine per request, or treat this as an account/session implementation. Global quota exhaustion can deny service. No identity verification, Mail integration or new listener. Only synthetic data.

Six new scoped tests, race detector and vet passed in Linux Go 1.23.2 with a locally reconstructed equivalent underlying OTP implementation. Exact new source hashes checked before commit. The full original-plus-new suite must be run on the owner PC; no claim that the exact full repository was tested in the container.

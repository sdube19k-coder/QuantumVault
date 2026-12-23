# Milestone 2 — deterministic ledger core and persistent administration

## Implemented and tested
- `backend/ledger` has an explicit, domain-separated, deterministic transaction signing preimage (big-endian, length-prefixed fields).
- Account state transition rejects wrong chain, bad nonce, duplicate transaction, expired transaction, overflow, insufficient balance, missing key, invalid signature and absent verifier.
- Signing verifier is an injected interface. **No production ML-DSA implementation is supplied or silently substituted**. The test-only verifier in `ledger_test.go` must never be wired into the API.
- Local admin configuration, pairing records and audit events can persist to an atomically replaced, owner-only JSON file with `QV_STATE_FILE`. Transfer enabling is forcibly reset to false on load.
- API now has explicit request/header/idle timeouts. Existing admin controls and UI remain compatible.
- `go test -race ./...` passes.

## Important boundaries
- This is NOT yet a networked blockchain, a production wallet, a mobile binary, or an audited cryptographic integration. The transaction API remains HTTP 501 intentionally.
- State is a deterministic in-memory transition engine, **not consensus**; it does not handle block commitment, validator sets, persistent ledger journaling or multi-node Byzantine safety.
- The persistence file is for local development, **not** a transactional, encrypted, multi-instance admin database. It does not replace MFA, RBAC, tamper-evident audit logging or backups.
- The signing byte format is a v1 proposal and needs formal protocol review before freezing.
- The UI is a prototype and the Flutter SDK is unavailable in this build environment; Android/iOS compilation and navigation behavior remain unverified.

## Critical next engineering milestones
1. Integrate and pin a standards-conformant ML-DSA-65 implementation with official test vectors; add mobile signing through platform-native audited bindings, never via a fake verifier.
2. Define account creation, public-key binding, key rotation, recovery package format and secure device key wrapping.
3. Create a signed, origin-bound QR pairing handshake with anti-replay and independent mobile transaction display.
4. Persist ledger with deterministic block execution and integrate an established consensus implementation, then test crash recovery and partitions.
5. Replace admin bearer token with identity-based MFA, RBAC, durable database, signed audits and independently deployed admin frontend.
6. Add Flutter platform runners, Android/iOS CI, accessibility and device-matrix tests; validate system back navigation, iOS gestures, biometric lifecycle, and reduced-motion support.
7. Run independent security review before deploying real-value assets.

## Developer commands
```bash
cd backend
go test -race ./...
export QV_ADMIN_TOKEN="$(openssl rand -hex 32)"
export QV_STATE_FILE=./data/dev-state.json
go run .
```

# QuantumVault • Local testnet

The Android app and web companion can sign and submit test QVT to a four-validator local QuantumChain. See [network setup](docs/QUANTUMCHAIN.md) and [device setup](docs/COMPANION.md). The legacy admin and static web preview below still have submission disabled. Use the companion endpoint for test transfers.

This development build has no monetary value and is unsuitable for production. Keep the Android app installed to retain its test key. The relay and devnet directories contain local credentials and must remain private.

## Resume this devnet

Connect the Samsung with USB debugging and run the following command from the repository root in PowerShell 7. Existing genesis, validator keys, relay credentials, Go and ANDROID_HOME are required. The launcher reuses the configured network. It does not create new keys.

~~~powershell
./start-devnet.ps1
~~~

Open [the companion](http://127.0.0.1:4173/pair.html). On the phone, use Security to verify the existing key and Activity to refresh the receipt. See [Android recovery and test report](docs/ANDROID_RELEASE.md).

## Earlier milestones

**Milestone 3 update:** Added `backend/recovery` with an authenticated AES-256-GCM backup envelope, random 256-bit recovery keys, versioned metadata, negative tests and a fuzz target. This is a library component, not a complete wallet recovery workflow. See `docs/IMPLEMENTATION_MILESTONE_3.md`.

**Milestone 2 update:** Added a deterministic account-based ledger transition engine with strict replay/overflow/nonce checks and a verifier interface; local durable admin/pairing/audit JSON persistence; HTTP server timeouts; Go race-detector tests. See `docs/IMPLEMENTATION_MILESTONE_2.md`. **Live transfers remain disabled.**

## Project structure

- `backend/` — Go 1.25+ API, admin authorization, pairing-session management, audit events and safety interlocks.
- `web/` — responsive wallet and separate admin route (`#admin`) in the same developer web shell; production deployment must isolate the admin origin/app.
- `mobile/` — Flutter 3.24+ Dart app UI with Android back-navigation handling and iOS-compatible navigation components. Flutter SDK is required to generate Android/iOS platform runners.
- `docs/` — product, security and delivery specifications.

## Run backend

```bash
cd backend
export QV_ADMIN_TOKEN="$(openssl rand -hex 32)"
export QV_ALLOWED_ORIGIN=http://127.0.0.1:4173
go test ./...
go run .
```

Windows PowerShell: `$env:QV_ADMIN_TOKEN = '<random 32+ character secret>'`; `$env:QV_ALLOWED_ORIGIN = 'http://127.0.0.1:4173'`; `go run .`.

## Run web

```bash
cd web
python -m http.server 4173 --bind 127.0.0.1
```

Open `http://127.0.0.1:4173` and admin at `http://127.0.0.1:4173/#admin`. Enter the admin token from the backend environment. The admin can change maintenance, pairing availability, announcements and policy placeholder fields; revoke pairing sessions and export audits. These are real API operations but optionally persisted in local JSON and not suitable for production authorization.

## Run mobile

See [implementation plan](docs/IMPLEMENTATION_PLAN.md) for native ARM64 build instructions and device limitations. Android and iOS runners are included. Only Android has a native library build script.

## Security and production blockers

1. Independently review the pinned CIRCL implementation and test device interoperability.
2. Specify canonical transaction encoding, account identity, key rotation, nonce, fees, state machine, ledger and BFT consensus.
3. Implement mobile secure key lifecycle, encrypted recovery and independent transaction rendering; no private key should reach the web server.
4. Build authenticated, origin-bound QR pairing and signed approvals. Legacy /api/pairings is **not authenticated**, returns only pending status and must never be used to authorize transfers.
5. Use PostgreSQL for durable admin records, individual administrator accounts, MFA, scoped RBAC, signed append-only audit records and server-side rate limiting.
6. Separate admin and wallet frontends into independent origins/builds with CSP, CSRF protection, TLS, secure cookies and hardened session management.
7. Deploy and test validators, consensus, crash recovery, observability, disaster recovery, key rotation, external penetration testing and independent cryptographic security review.

The local Go wallet signs ML-DSA-65 transfers. The API verifies public signatures only. The admin client is pinned to the loopback API.





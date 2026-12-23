# Milestone 3 — authenticated backup envelope (implemented)

Added `backend/recovery` with a versioned, AES-256-GCM authenticated encrypted backup envelope for ML-DSA-65 *key material supplied by a caller*. It uses a fresh random 256-bit recovery key and 96-bit nonce; authenticated associated data binds format and scheme. Tests cover round-trip, wrong key, tampering, unsupported schemes, and invalid inputs. A fuzz target exercises the decoder.

**Important:** This is a cryptographic building block, **not a complete mobile recovery flow**. No actual ML-DSA keypair generation, signing, platform keystore integration, QR authenticated pairing, validator consensus, or wallet transfers have been implemented. The raw recovery key must be displayed and saved through a secure, user-verified UX. Never log or send it to the backend. A backup encrypted with a random key cannot be recovered from a password unless an independently specified key wrapping method is implemented.

## Architecture blockers for production

- Select an independently reviewed, standards-conformant FIPS 204 ML-DSA implementation for Go and iOS/Android, pin versions and run ACVP/KAT-style vectors and negative tests. No substitute algorithm is accepted.
- Build an actual device-local wallet with Android Keystore/iOS Keychain wrapping, biometric authorization, secure backup UX, device compromise handling, and real platform compilation/testing.
- Implement end-to-end authenticated web/mobile pairing with origin binding, session binding, expiry, nonce, one-time approval and independent transaction rendering. Current pairing endpoints are *not* signing authorization.
- Choose and qualify an existing BFT consensus engine; test persistence, finality, network partitions and crash recovery before enabling transfer submission.
- Separate hardened admin origin with individual identities, MFA, scoped RBAC and immutable audit retention; existing bearer token admin is development-only.
- Conduct external security assessment, mobile penetration testing, incident recovery drills, reproducible builds, monitoring and operational SLO testing.

This project must not be deployed to hold real-value assets at this stage.

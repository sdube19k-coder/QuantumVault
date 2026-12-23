# QuantumVault implementation and release plan

## Applications
- Wallet web: overview, account, transfer preparation, activity, paired-device controls, recovery education.
- Mobile Android/iOS: key generation, hardware-backed wrapping when available, local signing, transaction review, QR pairing, encrypted backups, security center.
- Admin: individual accounts and MFA; role separation (support, security, operations, super-admin), maintenance, policy limits, network health, validator management, audit trails, session revocation, emergency stop. **Admin must never be able to read or regenerate users' private keys or unilaterally seize assets.**
- Blockchain explorer: indexed blocks, verified state and transaction proofs.
- Go services: account/transaction API, durable admin control plane, notifications, indexer and validator node.

## Critical architecture decisions
- Mobile companion is the primary signer; browser never holds signing keys.
- Native account IDs separate from signing keys; authorization registry supports rotation.
- ML-DSA-65 is the planned signature scheme; ML-KEM-768 for future authenticated encrypted communication, not transaction signing.
- Canonical deterministic binary transaction encoding; sign protocol version, chain ID, sender, recipient, amount, nonce, fee, expiry, key ID.
- Consensus is selected from maintained BFT engines only after evaluation; no custom consensus for monetary value.
- Mobile uses a dedicated platform cryptographic module and hardware-protected wrapping where supported. Do not claim ML-DSA hardware nonexportability without device proof.
- Backups are authenticated-encrypted, versioned and locally recoverable with a high-entropy secret.

## Milestones
M1: cryptographic implementation decision, protocol and threat model signed off.
M2: interoperable Go + mobile ML-DSA SDK, official test vectors, fuzzing.
M3: ledger and BFT devnet, deterministic replay-safe transfers.
M4: authenticated pairing, mobile signing, full end-to-end test.
M5: persistent admin API, RBAC, MFA, hardened separate web apps.
M6: encrypted backup/recovery, Android/iOS device testing and accessibility.
M7: load/chaos testing, external audit, incident response and staged public testnet.

## Release gates
No real-value deployment before independent security review, full test coverage of authorization and accounting invariants, chain finality verification, mobile device testing, and documented operational recovery.

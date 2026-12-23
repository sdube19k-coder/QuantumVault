# QuantumVault implementation plan

## Baseline inspection, 15 December 2026
The supplied tree has no Git metadata. Go 1.26.7 ran ledger and AES-GCM recovery tests successfully. TestStatePersistence failed on Windows because POSIX mode bits cannot establish ACL privacy. Node parsed the static client. Flutter contains a single screen shell with tabs and PopScope, no runners, platform storage, tests or network client.

* Go HTTP serves health, configuration, pending pairing records, revocation and capped audit history. JSON persistence is optional despite README claims. A shared bearer token lacks MFA and roles. Raw tokens pass without the scheme. PATCH can partially apply invalid changes. Failed writes can leave memory ahead of disk. Origin is caller-supplied and pairing records grow without bounds.
* Ledger V1 encodes fields deterministically and checks amounts, nonce and expiry in memory. Tests inject booleans. No real verifier, authorization registration, durable state, blocks, validators, consensus or indexer. Unknown recipients can strand funds. Fees leave balances without a treasury. Submission returns 501.
* Recovery encrypts arbitrary bytes without validating a wallet identity. No key custody, rotation or restore UX. Web is static JS and CSS with shared hash-route admin, session storage credentials and a mutable API destination even for privileged calls. Network figures are static unavailable indicators. No live funds or signing.
* No deployment, CI, monitoring or incident tooling. Preserve Go, Flutter and static UI during protocol work. A Next.js migration would require two new builds and routing, auth and component tests. Isolate admin before adding privileges.

## Ordered gates
1. Pin CIRCL, retain V1, test encrypted seed recovery, field binding, independent verification, malformed input and replay through the ledger. Keep private operations client-only.
2. Bind local signing to native user authentication and test cancellation, backgrounding and restore on both devices. Require authenticated origin and device proofs before accepting requests.
3. Define genesis authorization, rotation, fees and recipient registration. Integrate transactional state and a maintained BFT engine. Require four-validator partition, crash, restart and consistency tests before enabling submission. Index finalized data in PostgreSQL.
4. Connect review, revocation, history and explorer to verified state. Separate admin with MFA, scoped roles, transactional audit and rate limits. Exercise accessibility, CSRF and lifecycle tests.
5. Evaluate authenticated ML-KEM channels separately. Ship reproducible containers, Kubernetes, CI scans, SBOM, telemetry, restore drills and incident runbooks. Require external review before real value.

## Implemented slice and protocol
Go 1.25+ with CIRCL v1.6.5. From backend run go test ./..., go vet ./..., go build ./... and go test -v github.com/cloudflare/circl/sign/mldsa/mldsa65. Use Node 24.19 for the independent OpenSSL test. CI should require Node and a CGO race build.

V1 begins with ASCII QUANTUMVAULT/TX/V1 and a zero byte. Chain ID, sender, recipient, key ID and scheme follow in order, each preceded by a two-byte big-endian byte count. Identifiers are 1–128 ASCII letters, digits or . _ : - only. This narrows the previous development format. Key ID is lowercase hex SHA-256 of the 1952-byte public key. Amount, fee, nonce and exclusive expiry height are unsigned 64-bit big-endian integers. Pure ML-DSA-65 uses empty context, randomized signing and 3309-byte signatures. V1 domain separation is inside the signed bytes. The verifier interface still accepts test doubles. Production state must enforce the key ID mapping at registration and use the concrete verifier exclusively.

POST /api/transactions/verify accepts publicKey and transfer in JSON with standard padded base64 bytes. Use lossless uint64 parsing. A valid signature proves only a match to the supplied key. There is no trusted registration, balance lookup, broadcast or finality. POST /api/transactions remains disabled. Never send a device record, backup or unlock secret to either route.

Recovery V1 plaintext for this wallet is exactly the 32-byte key generation seed. Keep the AES-GCM envelope and random recovery key separate for portable backups. Verify the restored public ID against a trusted independent record. No migration or on-chain rotation yet. Go clears seed buffers but runtime copies, expanded keys and Dart strings can survive until GC. A compromised process can steal unlocked keys.

## Device build and validation
From mobile run flutter pub get, pwsh -NoProfile -File ./build-android.ps1 then flutter build apk --debug --target-platform android-arm64. Requires ANDROID_HOME and NDK 28.2.13676358 on Windows. Rebuild native code after every Go change. Android API 28+ only. No release signing. Test with flutter analyze and flutter test.

The device record combines ciphertext and its random key inside platform secure storage. It is as sensitive as the seed. Never export this record. Android requests authenticated Keystore wrapping, disables automatic reset and app backup. Hardware level and StrongBox availability are unverified. iOS requests passcode protection, user presence and Secure Enclave via the plugin. The iOS runner still needs a linked Go archive with exported C symbols, entitlements and device tests. Neither platform assumes hardware ML-DSA support. Review [Android Keystore](https://developer.android.com/privacy-and-security/keystore), [Apple key protection](https://developer.apple.com/documentation/security/protecting-keys-with-the-secure-enclave) and [FIPS 204](https://csrc.nist.gov/pubs/fips/204/final).

## Companion gate
Existing pending pairing IDs grant no authority. Before enabling requests, require a reviewed authenticated channel, an independently trusted wallet origin and a device-bound account credential. Bind confirmation to both ephemeral endpoints, origin, chain, account, challenge and expiry. Compare a transcript-derived code on independent displays. Require explicit consent on both devices. Each request must bind its session, single-use sequence and canonical transfer digest. Check revocation, trusted chain state and expiry before review and again before release. Cancel on background or disconnect. A released V1 signature remains usable until chain expiry or nonce consumption even after session revocation. A formal wire protocol and adversarial tests remain outstanding.

## Local validation record, 15 December 2026
Windows Go build, vet, module verification and all four package suites passed. CIRCL ACVP key generation, signing and verification passed. Ledger and recovery fuzz targets ran three seconds each. Node verified V1 independently and the web credential-routing regression passed. Local race testing was blocked by missing Windows CGO compiler. The Linux CI workflow has not run. Windows persistence uses a protected current-user ACL on a fresh temporary file. Run under a private directory. Existing state is not migrated until saved.

Flutter 3.47.2 analysis, one navigation widget test and ARM64 debug APK build passed. Installed on Samsung SM-S938B. Cold launch, all four tabs, Back to Home, local ML-DSA creation and public ID verification worked. The same ID was recovered after force-stop and after a second creation attempt was rejected. The test key remains in app storage. Repeated reads within a process can return without fresh authentication. No proof of per-operation authentication, cancellation, hardware security level or StrongBox. Do not authorize transfers with this device prototype. No iOS, full recovery, companion, BFT, admin isolation, load or production acceptance results.

Debug APK SHA-256 313B929A969F2CCB5C642C7C5C178F82708D54393769AA431DD53DAE45FEDD1D.

## Android companion update
See [USB signing preview](COMPANION.md) for the implemented isolated pairing flow, threat model, device results and remaining production gates. This supersedes the initial Android signing status above. The main API still refuses live submission.

## QuantumChain and Android update • 17 December 2026
See [network setup and verification](QUANTUMCHAIN.md). The local four-node devnet and relay support test-token signing, submission, finality checks, committed account histories and restarts. Android adds direct sends, a receive QR, balance privacy and transaction details. Remaining gates include independently verified state proofs, external validator operators, secure backup UX, key rotation, iOS, admin isolation and production review.

# Android local testnet • 18 December 2026

## What was verified

Installed the ARM64 debug APK in place on the Samsung SM-S938B. SHA-256 4CE99D535D34A008EBD9DB36F5E3CA4674C22963BD776C1225358BE973ECE9F1. The phone initiated a transfer of 12 test QVT to community-pool in the preceding clock-corrected build. The current build adds the recovery screen and refreshes account state on Done.

On qv-test-4afca00dfa4ec498 the biometric-approved payment finalized at block 1142. Transaction 83e485b62403322a8f958a3e5e510386b0fb355195736df61c78db98add2b67b. The 1 QVT fee also went to the pool. All four validators recovered 9,987 QVT, nonce 1, and one transfer after restart. The app showed the receipt in Activity. Test QVT carry no monetary value.

The phone was about nine seconds behind the relay. At issuance it rejected a new five-minute request as too far in the future. Only the phone now tolerates up to 30 seconds of issuance skew. The relay still rejects requests after 300 seconds and the phone still rejects locally expired requests.

## Recovery

Security → Backup and recovery → Back up this wallet requires a strong biometric. Keep the code offline and separate from the encrypted JSON file. Re-enter the full code before saving. Never send the code to support, include it in a screenshot, or store it alongside the file. Use Verify or restore a backup to open the saved file, enter the code and compare the resulting public key ID with your trusted wallet ID. Restore only on an empty installation. Do not uninstall a working wallet to test recovery.

The backup contains a 32-byte ML-DSA seed protected by AES-256-GCM with a newly generated independent 32-byte key. Restore reseals the seed under a different device secret. The Android recovery page requests screenshot blocking and clears unfinished entry on backgrounding. Managed-runtime strings can remain in memory. The app cannot recover a lost code.

Go recovery tests and the Android native round-trip test passed. The latter runs from mobile/native_test/run.ps1 using an ephemeral key, the native library and Android NDK. It does not use app storage. The recovery screen opened on the phone. Full document-provider export and a second-device restore with the user’s actual wallet have not been tested.

## Scope

The local network and the Android app are development builds. They depend on a trusted USB host and local validators. The relay is not a light client. Consensus signatures remain Ed25519. There is no production rollout, independent security audit, iOS device verification, complete key rotation, ML-KEM messaging or production admin authentication. Keep these builds isolated from real assets.

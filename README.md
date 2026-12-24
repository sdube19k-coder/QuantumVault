# QuantumVault

QuantumVault is an Android wallet for experimenting with post-quantum transaction signatures. You can send test tokens from your phone, review a payment requested by a paired browser, and look up the finalized receipt on **QuantumChain**, a local network of four validators.

**Testnet only.** QVT has no monetary value. The wallet and network are development builds for use with a trusted computer.

## Inside the Android app

| Wallet | Security | Approvals |
| --- | --- | --- |
| ![Wallet showing 9,987 QVT and the latest transfer](docs/screenshots/01-Wallet.png) | ![Security screen with test key verification and backup options](docs/screenshots/02-Security.png) | ![Approvals screen for pairing with a computer](docs/screenshots/03-Approvals.png) |
| Check the balance, connected chain and recent activity. | Create or verify a local ML-DSA-65 key and manage encrypted backups. | Pair a browser over USB to review requests on the phone. |

## Following a transfer from entry to receipt

On a Samsung SM-S938B, the test wallet started with 10,000 QVT. Sending 12 QVT to the community pool cost another 1 QVT in fees. That leaves **9,987 QVT**, the balance shown above.

| 1. Send | 2. Review | 3. Check the receipt |
| --- | --- | --- |
| ![Send form filled with community-pool and 12 QVT](docs/screenshots/04-Send.png) | ![Review showing a total debit of 13 QVT including the fee](docs/screenshots/05-Review.png) | ![Activity showing the finalized payment at block 1142](docs/screenshots/06-Activity.png) |
| Enter a wallet ID or choose the community pool. | Check the recipient, total, nonce and expiry before biometric approval. | Activity shows the payment finalized in block 1,142. |

The receipt records the **12 QVT payment**. The balance reflects the **13 QVT total debit**. All four validators reported the same balance and transfer history after restart. See the [Android test report](docs/ANDROID_RELEASE.md) for the transaction ID and test coverage.

## How signing works

1. **Prepare a request.** Start on Android or pair the web companion by scanning a QR code or entering an eight-digit code. Compare the numbers on both screens before confirming the pairing.
2. **Approve on the phone.** Android requires a strong biometric to use a separate Keystore approval key. The native Go library verifies that approval before signing the transfer with ML-DSA-65 using Cloudflare CIRCL. The wallet seed stays on the phone during signing.
3. **Submit and validate.** The Go relay checks the approval and wallet signature. QuantumChain checks the signed transaction, including the sender, balance, nonce and expiry. The nonce prevents a previously accepted payment from being applied again.
4. **Finalize and persist.** CometBFT orders transactions into blocks. Each validator stores its own ledger in bbolt. The phone reads balances and receipts through the relay.

The post-quantum component is the **wallet signature**. Validators use Ed25519 for consensus. All four run on one host, and the phone trusts the relay for chain state. The ML-DSA seed is accessible to wallet software after unlock. The project has received no independent security audit.

## Run a local testnet

For a first installation, use Windows, PowerShell 7, Go 1.26.7, Flutter, the Android SDK and NDK, and an ARM64 Android phone with a strong biometric enrolled.

1. Follow the [Android build and USB guide](docs/COMPANION.md) to generate the local relay certificate, build the app with its certificate pin and install it. Create a test key under **Security** and copy its public key ID. Stop the preview relay if running.
2. Follow the [QuantumChain setup guide](docs/QUANTUMCHAIN.md) to initialize a fresh network with that ID, start four validators and launch the relay with `QV_CHAIN_ID` set. Without that variable the relay only previews signatures.
3. Open [the companion](http://127.0.0.1:4173/pair.html) on the host or use **Send** on the phone. Check **Activity** after approval.

To resume an initialized network with the same keys and certificate, connect the phone with USB debugging enabled and run from the repository root in PowerShell 7.

~~~powershell
./start-devnet.ps1
~~~

Keep validator directories, relay keys and recovery material private. Save the encrypted wallet backup and recovery code separately before uninstalling. A full restore on a second device remains unverified.

## Explore the code

| Directory | Contents |
| --- | --- |
| [mobile](mobile/) | Flutter screens, Android biometric approval and native build scripts |
| [backend](backend/) | Go wallet, signing, recovery, relay and ledger validation |
| [chain](chain/) | CometBFT application, validator initialization and persistence |
| [web](web/) | Browser companion and legacy admin preview |
| [docs](docs/) | Setup instructions, design notes and test reports |

## Run the tests

~~~powershell
node --test web/app.test.cjs
Push-Location backend
go test ./...
Pop-Location
Push-Location chain
go test ./...
Pop-Location
Push-Location mobile
flutter pub get
flutter analyze
flutter test
Pop-Location
~~~

The [GitHub Actions workflow](.github/workflows/checks.yml) also runs race checks, fuzz tests and a four-validator integration test.

<details>
<summary>Legacy admin and static web preview</summary>

These tools run separately from the companion. The admin API cannot submit payments or control consensus. Stop the companion before using port 4173 for the static preview.

### Run backend

```bash
cd backend
export QV_ADMIN_TOKEN="$(openssl rand -hex 32)"
export QV_ALLOWED_ORIGIN=http://127.0.0.1:4173
go test ./...
go run .
```

Windows PowerShell: `$env:QV_ADMIN_TOKEN = '<random 32+ character secret>'`; `$env:QV_ALLOWED_ORIGIN = 'http://127.0.0.1:4173'`; `go run .`.

### Run web

```bash
cd web
python -m http.server 4173 --bind 127.0.0.1
```

Open `http://127.0.0.1:4173` and admin at `http://127.0.0.1:4173/#admin`. Enter the admin token from the backend environment. The admin can change maintenance, pairing availability, announcements and policy placeholder fields; revoke pairing sessions and export audits. These are real API operations but optionally persisted in local JSON and not suitable for production authorization.

</details>

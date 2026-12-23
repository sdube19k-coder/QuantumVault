# QuantumChain local test network

Four equal-power CometBFT v0.38.27 processes run on the same Windows computer. Each has a separate P2P identity, validator signing key, block store and bbolt database. Wallet transfers use ML-DSA-65. CometBFT validator signatures use Ed25519. This is a single-host test environment with no monetary value.

## Start or resume

1. Use Go 1.26.7 and PowerShell 7. In chain run go build -o quantumchain.exe .
2. Only for a new network, put the 64-character lowercase public key ID from Security in genesis-account.local and run ./quantumchain.exe init once. This allocates the entire 10,000 test QVT genesis supply to that ID. The existing network is already initialized. Protect devnet and never copy validator keys to a second active node.
3. From chain run ./quantumchain.exe 0, ./quantumchain.exe 1, ./quantumchain.exe 2 and ./quantumchain.exe 3 in separate terminals. All P2P and read/write endpoints bind loopback. Wait until three or more nodes agree. From the project root run ./check-devnet.ps1.
4. Use the installed phone build or follow [the Android build steps](COMPANION.md). Keep the existing relay certificate and key. From backend run the following commands.

~~~powershell
& "$env:ANDROID_HOME/platform-tools/adb.exe" reverse tcp:8443 tcp:8443
$env:QV_CHAIN_ID=(Get-Content ../chain/devnet/0/config/genesis.json -Raw | ConvertFrom-Json).chain_id
go run ./cmd/companion
~~~

Use Unlock balance, Send, Receive and Activity in the Android app. For browser requests use [the companion](http://127.0.0.1:4173/pair.html). Without QV_CHAIN_ID the relay runs in signature preview mode. The older admin API has no authority over consensus and keeps its own submission route disabled.

Stop the relay and each node with Ctrl+C, then run adb reverse --remove tcp:8443. Preserve each complete validator directory including its signing state. Never roll signing state back. Empty blocks continue to consume disk while running.

## Validation and trust

The 64-digit SHA-256 wallet public key ID is the address. The sender must supply its matching public key. Recipients are other public key IDs or the reserved community-pool. The pool collects the flat 1 QVT fee and voluntary contributions. It has no spending path. Check the destination carefully. Unknown syntactically valid addresses can be credited even when nobody controls them.

Signing uses the V1 binary format. The outer network encoding is exact Go JSON for devnet.Signed with a 10,000-byte limit. The transaction ID is SHA-256 of those bytes. Proposals apply transfers sequentially and peers recheck signatures, network, nonce, fee, balance and expiry. The bbolt transaction commits the height, block hash, balances and complete history together. The state hash covers that snapshot.

The local relay compares three identical committed account views before reporting finality. The phone trusts the pinned relay and does not independently verify a light-client proof. A pending submission may still finalize after disconnection. Check Activity before retrying. Restart and verify the committed history using check-devnet.ps1.

Run go test ./... and go vet ./... in both chain and backend. The current implementation rewrites the complete devnet snapshot per block and returns full account history. It needs pagination, efficient state commitments, independent validator operators, authenticated RPC, monitoring, recovery drills and security review before use outside this small development network.

## Verification record • 17 December 2026

Run the isolated transfer test from chain with the following PowerShell commands. It starts four real processes using temporary validator keys, test wallets and separate ports 28100–28103 and 28200–28203. The temporary directory is removed at completion.

~~~powershell
$env:QV_INTEGRATION='1'
go test -count=1 -v -run TestFourValidators .
~~~

The isolated test finalized a 12 QVT transfer at block 2, verified 9,987 sender QVT, 12 recipient QVT and 1 pool QVT, stopped and restarted all four processes, then checked history and replay rejection at block 3. Transaction f42ccd2526c78f69c93ae467d37be9c28765d1a47256e637ed279e23ad1507aa belongs to that temporary network only.

The persistent devnet recovered across sessions. A separate manual failure test showed continued progress with one node offline, no height change at block 12 with two offline, and all four agreeing after restart at height 15. The test simulated process loss. A real network partition, malicious validator behavior and multi-host recovery remain unverified.

The Android ARM64 debug build was installed over the previous version on SM-S938B. SHA-256 63D6AAC5C20E6197E9A9CC62AE73EC6460C4390E0ED74480AA4C46E361F5281E. Device testing requires local authentication. Never automate or bypass that prompt.

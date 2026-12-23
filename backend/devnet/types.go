// Package devnet defines the local QuantumChain wire and read models.
package devnet

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"quantumvault/backend/ledger"
	"regexp"
)

const Pool = "community-pool"

var Address = regexp.MustCompile("^[a-f0-9]{64}$")
var Network = regexp.MustCompile("^qv-test-[a-f0-9]{16}$")

type Signed struct {
	Transfer ledger.Transfer
	Public   []byte
}

func (s Signed) Bytes() []byte { b, _ := json.Marshal(s); return b }
func Digest(b []byte) string   { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

type Entry struct {
	ID, Block, Sender, Recipient string
	Amount, Fee, Nonce, Height   uint64
}
type View struct {
	Chain, Address, Root   string
	Balance, Nonce, Height uint64
	History                []Entry
}

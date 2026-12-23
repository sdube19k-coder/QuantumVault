// Package ledger defines deterministic state transitions for QuantumChain.
// It deliberately does not implement consensus or cryptographic signing.
package ledger

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math"
	"sync"
)

const Domain = "QUANTUMVAULT/TX/V1\x00"
const MaxSignatureBytes = 4096
const MaxPublicKeyBytes = 4096

// Transfer uses integer base units. All fields are signed except Signature.
type Transfer struct {
	ChainID         string `json:"chainId"`
	Sender          string `json:"sender"`
	Recipient       string `json:"recipient"`
	Amount          uint64 `json:"amount"`
	Fee             uint64 `json:"fee"`
	Nonce           uint64 `json:"nonce"`
	ExpiryHeight    uint64 `json:"expiryHeight"`
	KeyID           string `json:"keyId"`
	SignatureScheme string `json:"signatureScheme"`
	Signature       []byte `json:"signature"`
}
type Account struct {
	Balance   uint64 `json:"balance"`
	Nonce     uint64 `json:"nonce"`
	KeyID     string `json:"keyId"`
	PublicKey []byte `json:"publicKey"`
}
type Verifier interface {
	Verify(publicKey, message, signature []byte) bool
}
type State struct {
	mu       sync.Mutex
	ChainID  string
	Height   uint64
	Accounts map[string]Account
	Applied  map[[32]byte]bool
}

func New(chainID string) *State {
	return &State{ChainID: chainID, Accounts: make(map[string]Account), Applied: make(map[[32]byte]bool)}
}
func writeStr(b *[]byte, s string) error {
	if len(s) > 65535 {
		return errors.New("field too large")
	}
	var x [2]byte
	binary.BigEndian.PutUint16(x[:], uint16(len(s)))
	*b = append(*b, x[:]...)
	*b = append(*b, s...)
	return nil
}
func writeU64(b *[]byte, n uint64) {
	var x [8]byte
	binary.BigEndian.PutUint64(x[:], n)
	*b = append(*b, x[:]...)
}

// SigningBytes has one unambiguous, versioned binary representation.
func SigningBytes(t Transfer) ([]byte, error) {
	if t.ChainID == "" || t.Sender == "" || t.Recipient == "" || t.KeyID == "" || t.SignatureScheme != Scheme {
		return nil, errors.New("invalid transaction identity or scheme")
	}
	if len(t.ChainID) > 128 || len(t.Sender) > 128 || len(t.Recipient) > 128 || len(t.KeyID) > 128 {
		return nil, errors.New("identity too long")
	}
	b := []byte(Domain)
	for _, s := range []string{t.ChainID, t.Sender, t.Recipient, t.KeyID, t.SignatureScheme} {
		for _, c := range s {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == ':') {
				return nil, errors.New("invalid identity character")
			}
		}
		if err := writeStr(&b, s); err != nil {
			return nil, err
		}
	}
	for _, n := range []uint64{t.Amount, t.Fee, t.Nonce, t.ExpiryHeight} {
		writeU64(&b, n)
	}
	return b, nil
}
func (s *State) Apply(t Transfer, v Verifier) ([32]byte, error) {
	var zero [32]byte
	if v == nil {
		return zero, errors.New("cryptographic verifier unavailable")
	}
	if t.ChainID != s.ChainID || t.Amount == 0 || t.Sender == t.Recipient || len(t.Signature) == 0 || len(t.Signature) > MaxSignatureBytes {
		return zero, errors.New("invalid transfer")
	}
	b, err := SigningBytes(t)
	if err != nil {
		return zero, err
	}
	txid := sha256.Sum256(append(append([]byte{}, b...), t.Signature...))
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Height >= t.ExpiryHeight || t.ExpiryHeight == 0 {
		return zero, errors.New("expired transaction")
	}
	if s.Applied[txid] {
		return zero, errors.New("duplicate transaction")
	}
	from, ok := s.Accounts[t.Sender]
	if !ok || from.KeyID != t.KeyID || len(from.PublicKey) == 0 || len(from.PublicKey) > MaxPublicKeyBytes {
		return zero, errors.New("sender key unavailable")
	}
	if from.Nonce == math.MaxUint64 || t.Nonce != from.Nonce+1 {
		return zero, errors.New("invalid nonce")
	}
	if t.Amount > math.MaxUint64-t.Fee {
		return zero, errors.New("amount overflow")
	}
	total := t.Amount + t.Fee
	if from.Balance < total {
		return zero, errors.New("insufficient balance")
	}
	to := s.Accounts[t.Recipient]
	if to.Balance > math.MaxUint64-t.Amount {
		return zero, errors.New("recipient overflow")
	}
	if !v.Verify(from.PublicKey, b, t.Signature) {
		return zero, errors.New("invalid signature")
	}
	from.Balance -= total
	from.Nonce++
	to.Balance += t.Amount
	s.Accounts[t.Sender] = from
	s.Accounts[t.Recipient] = to
	s.Applied[txid] = true
	return txid, nil
}

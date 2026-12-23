package ledger

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

const Scheme = "ML-DSA-65"

// KeyID identifies a key, independently of its owner's stable account name.
func KeyID(public []byte) string {
	h := sha256.Sum256(public)
	return hex.EncodeToString(h[:])
}

type MLDSA65 struct{}

func (MLDSA65) Verify(public, message, signature []byte) bool {
	if len(public) != mldsa65.PublicKeySize || len(signature) != mldsa65.SignatureSize || !bytes.HasPrefix(message, []byte(Domain)) {
		return false
	}
	var pk mldsa65.PublicKey
	return pk.UnmarshalBinary(public) == nil && mldsa65.Verify(&pk, message, nil, signature)
}

// VerifyTransfer checks possession only. Authorization requires a trusted account record.
func VerifyTransfer(public []byte, t Transfer) bool {
	msg, err := SigningBytes(t)
	return err == nil && t.KeyID == KeyID(public) && (MLDSA65{}).Verify(public, msg, t.Signature)
}

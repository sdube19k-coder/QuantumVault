// Package companion describes single-use, isolated signing previews.
package companion

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"quantumvault/backend/devnet"
	"quantumvault/backend/ledger"
	"regexp"
	"strconv"
)

const Origin = "http://127.0.0.1:4173"

var recipient = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,39}$")
var keyID = regexp.MustCompile("^[0-9a-f]{64}$")
var identifier = regexp.MustCompile("^[0-9a-f]{32}$")

type Request struct {
	Session             string
	Challenge           string
	Expires             int64
	Recipient           string
	Amount              uint64
	KeyID               string
	Chain               string
	Nonce, ExpiryHeight uint64
}

func (r Request) Transfer() ledger.Transfer {
	chain, nonce, height := "qv-preview-"+r.Session, uint64(1), uint64(100)
	if r.Chain != "" {
		chain, nonce, height = r.Chain, r.Nonce, r.ExpiryHeight
	}
	return ledger.Transfer{ChainID: chain, Sender: r.KeyID, Recipient: r.Recipient, Amount: r.Amount, Fee: 1, Nonce: nonce, ExpiryHeight: height, KeyID: r.KeyID, SignatureScheme: ledger.Scheme}
}
func (r Request) Valid(now int64) bool { return r.validate(now, 300) }

// ValidOnDevice tolerates a slow phone clock at issuance only. A request
// already expired locally always fails. The relay still enforces 300 seconds.
func (r Request) ValidOnDevice(now int64) bool { return r.validate(now, 330) }

func (r Request) validate(now, limit int64) bool {
	validTarget := recipient.MatchString(r.Recipient) && r.Nonce == 0 && r.ExpiryHeight == 0
	if r.Chain != "" {
		validTarget = devnet.Network.MatchString(r.Chain) && r.Nonce > 0 && r.ExpiryHeight > 0 && r.Recipient != r.KeyID && (r.Recipient == devnet.Pool || devnet.Address.MatchString(r.Recipient))
	}
	return identifier.MatchString(r.Session) && identifier.MatchString(r.Challenge) && keyID.MatchString(r.KeyID) && r.Expires > now && r.Expires <= now+limit && validTarget && r.Amount > 0 && r.Amount <= 1000000
}
func (r Request) Message() []byte {
	b, _ := ledger.SigningBytes(r.Transfer())
	h := sha256.Sum256(b)
	return []byte("QUANTUMVAULT/APPROVE/V1\x00" + Origin + "\x00" + r.Session + r.Challenge + strconv.FormatInt(r.Expires, 10) + ":" + hex.EncodeToString(h[:]))
}
func Device(der []byte) *ecdsa.PublicKey {
	k, e := x509.ParsePKIXPublicKey(der)
	pk, ok := k.(*ecdsa.PublicKey)
	if e != nil || !ok || pk.Curve != elliptic.P256() {
		return nil
	}
	return pk
}
func (r Request) VerifyDevice(der, proof []byte) bool {
	pk := Device(der)
	h := sha256.Sum256(r.Message())
	return pk != nil && ecdsa.VerifyASN1(pk, h[:], proof)
}

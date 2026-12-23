// Package wallet is a local signer. Never import it from an HTTP handler.
package wallet

import (
	"crypto/rand"
	"errors"
	"math"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"quantumvault/backend/ledger"
	"quantumvault/backend/recovery"
)

// Create returns public bytes, an encrypted seed and a separate recovery secret.
func Create() (public, backup, secret []byte, err error) {
	var seed [mldsa65.SeedSize]byte
	defer clear(seed[:])
	if _, err = rand.Read(seed[:]); err != nil {
		return nil, nil, nil, err
	}
	backup, secret, err = recovery.Create(seed[:], ledger.Scheme)
	if err != nil {
		return nil, nil, nil, err
	}
	pk, _ := mldsa65.NewKeyFromSeed(&seed)
	return pk.Bytes(), backup, secret, nil
}

func unlock(backup, secret []byte) ([]byte, *mldsa65.PrivateKey, error) {
	seed, err := recovery.Open(backup, secret)
	if err != nil {
		return nil, nil, err
	}
	defer clear(seed)
	if len(seed) != mldsa65.SeedSize {
		return nil, nil, errors.New("invalid ML-DSA seed length")
	}
	pk, sk := mldsa65.NewKeyFromSeed((*[mldsa65.SeedSize]byte)(seed))
	return pk.Bytes(), sk, nil
}

func Restore(backup, secret []byte) ([]byte, error) {
	pk, _, err := unlock(backup, secret)
	return pk, err
}

// Sign accepts only a reviewed, unsigned transfer. The caller owns and must
// erase secret. Chain state and session authentication are separate checks.
func Sign(backup, secret []byte, t ledger.Transfer) (ledger.Transfer, error) {
	var zero ledger.Transfer
	if len(t.Signature) != 0 || t.Amount == 0 || t.Amount > math.MaxUint64-t.Fee || t.Sender == t.Recipient || t.Nonce == 0 || t.ExpiryHeight == 0 {
		return zero, errors.New("invalid unsigned transfer")
	}
	msg, err := ledger.SigningBytes(t)
	if err != nil {
		return zero, err
	}
	pk, sk, err := unlock(backup, secret)
	if err != nil {
		return zero, err
	}
	if ledger.KeyID(pk) != t.KeyID {
		return zero, errors.New("wrong signing key")
	}
	t.Signature = make([]byte, mldsa65.SignatureSize)
	if err = mldsa65.SignTo(sk, msg, nil, true, t.Signature); err != nil {
		return zero, err
	}
	if !ledger.VerifyTransfer(pk, t) {
		return zero, errors.New("signature self-check failed")
	}
	return t, nil
}

// Rewrap authenticates a local wallet and reseals its seed under an independent
// random secret. Use in both directions so a backup key never unlocks storage.
func Rewrap(backup, secret []byte) (public, envelope, key []byte, err error) {
	seed, err := recovery.Open(backup, secret)
	if err != nil {
		return nil, nil, nil, err
	}
	defer clear(seed)
	if len(seed) != mldsa65.SeedSize {
		return nil, nil, nil, errors.New("invalid seed")
	}
	pk, _ := mldsa65.NewKeyFromSeed((*[mldsa65.SeedSize]byte)(seed))
	envelope, key, err = recovery.Create(seed, ledger.Scheme)
	if err != nil {
		return nil, nil, nil, err
	}
	return pk.Bytes(), envelope, key, nil
}

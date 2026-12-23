// Package recovery implements a portable, authenticated wallet backup envelope.
// It does not generate or validate ML-DSA keys and must not be confused with a
// complete wallet. The caller is responsible for secure key material handling.
package recovery

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const Version = 1
const maxPlaintext = 64 * 1024
const domain = "QUANTUMVAULT/RECOVERY/V1"

type Envelope struct {
	Version    int    `json:"version"`
	Algorithm  string `json:"algorithm"`
	KeyScheme  string `json:"keyScheme"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}

// Create returns an encrypted JSON envelope and a randomly generated 32-byte
// recovery key. The recovery key MUST be stored separately from the envelope.
// It is not a password, mnemonic, or server-recoverable credential.
func Create(plaintext []byte, scheme string) ([]byte, []byte, error) {
	if len(plaintext) == 0 || len(plaintext) > maxPlaintext {
		return nil, nil, errors.New("invalid secret length")
	}
	if scheme != "ML-DSA-65" {
		return nil, nil, errors.New("unsupported key scheme")
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, nil, err
	}
	out, err := Seal(plaintext, key, scheme)
	if err != nil {
		clear(key)
		return nil, nil, err
	}
	return out, key, nil
}

func associatedData(scheme string) []byte { return []byte(domain + "\x00" + scheme) }

func Seal(plaintext, key []byte, scheme string) ([]byte, error) {
	if len(key) != 32 {
		return nil, errors.New("recovery key must be 32 bytes")
	}
	if len(plaintext) == 0 || len(plaintext) > maxPlaintext {
		return nil, errors.New("invalid secret length")
	}
	if scheme != "ML-DSA-65" {
		return nil, errors.New("unsupported key scheme")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ct := aead.Seal(nil, nonce, plaintext, associatedData(scheme))
	return json.Marshal(Envelope{Version, "AES-256-GCM", scheme, base64.RawStdEncoding.EncodeToString(nonce), base64.RawStdEncoding.EncodeToString(ct)})
}

func Open(data, key []byte) ([]byte, error) {
	if len(key) != 32 {
		return nil, errors.New("recovery key must be 32 bytes")
	}
	if len(data) > 128*1024 {
		return nil, errors.New("backup too large")
	}
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, errors.New("invalid backup")
	}
	if e.Version != Version || e.Algorithm != "AES-256-GCM" || e.KeyScheme != "ML-DSA-65" {
		return nil, errors.New("unsupported backup format")
	}
	nonce, err := base64.RawStdEncoding.DecodeString(e.Nonce)
	if err != nil {
		return nil, errors.New("invalid nonce")
	}
	ct, err := base64.RawStdEncoding.DecodeString(e.Ciphertext)
	if err != nil {
		return nil, errors.New("invalid ciphertext")
	}
	if len(ct) > maxPlaintext+16 {
		return nil, errors.New("ciphertext too large")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(nonce) != aead.NonceSize() {
		return nil, errors.New("invalid nonce length")
	}
	pt, err := aead.Open(nil, nonce, ct, associatedData(e.KeyScheme))
	if err != nil {
		return nil, errors.New("backup authentication failed")
	}
	if len(pt) == 0 {
		return nil, errors.New("empty backup")
	}
	return pt, nil
}

func Fingerprint(plaintext []byte) string {
	h := sha256.Sum256(plaintext)
	return fmt.Sprintf("%x", h[:8])
}
func clear(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

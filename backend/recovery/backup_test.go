package recovery

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	data := []byte("test-only-private-key-material")
	envelope, key, err := Create(data, "ML-DSA-65")
	if err != nil {
		t.Fatal(err)
	}
	result, err := Open(envelope, key)
	if err != nil || !bytes.Equal(result, data) {
		t.Fatalf("restore failed: %v", err)
	}
	wrong := bytes.Repeat([]byte{1}, 32)
	if _, err := Open(envelope, wrong); err == nil {
		t.Fatal("wrong key accepted")
	}
	var env Envelope
	if err := json.Unmarshal(envelope, &env); err != nil {
		t.Fatal(err)
	}
	env.KeyScheme = "OTHER"
	changed, _ := json.Marshal(env)
	if _, err := Open(changed, key); err == nil {
		t.Fatal("tampered scheme accepted")
	}
	env.KeyScheme = "ML-DSA-65"
	env.Ciphertext = "AAAA"
	changed, _ = json.Marshal(env)
	if _, err := Open(changed, key); err == nil {
		t.Fatal("tampered ciphertext accepted")
	}
}
func TestRejectBadInputs(t *testing.T) {
	if _, _, err := Create(nil, "ML-DSA-65"); err == nil {
		t.Fatal("empty key accepted")
	}
	if _, _, err := Create([]byte("x"), "ECDSA"); err == nil {
		t.Fatal("wrong scheme accepted")
	}
	if _, err := Seal([]byte("x"), []byte("short"), "ML-DSA-65"); err == nil {
		t.Fatal("short recovery key accepted")
	}
}
func FuzzOpen(f *testing.F) {
	f.Add([]byte(`{"version":1}`))
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = Open(data, bytes.Repeat([]byte{1}, 32)) })
}

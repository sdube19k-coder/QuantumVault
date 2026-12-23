package wallet_test

import (
	"bytes"
	"encoding/hex"
	"os/exec"
	"quantumvault/backend/ledger"
	"quantumvault/backend/recovery"
	"quantumvault/backend/wallet"
	"testing"
)

func fixture(t *testing.T) ([]byte, []byte, []byte, ledger.Transfer) {
	t.Helper()
	pk, b, k, e := wallet.Create()
	if e != nil {
		t.Fatal(e)
	}
	return pk, b, k, ledger.Transfer{ChainID: "dev", Sender: "alice", Recipient: "bob", Amount: 25, Fee: 2, Nonce: 1, ExpiryHeight: 50, KeyID: ledger.KeyID(pk), SignatureScheme: ledger.Scheme}
}

func TestRecoveredTransfer(t *testing.T) {
	pk, b, k, tx := fixture(t)
	defer clear(k)
	restored, e := wallet.Restore(b, k)
	if e != nil || !bytes.Equal(restored, pk) {
		t.Fatal("restore")
	}
	signed, e := wallet.Sign(b, k, tx)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 9; i++ {
		x := signed
		switch i {
		case 0:
			x.ChainID += "x"
		case 1:
			x.Sender += "x"
		case 2:
			x.Recipient += "x"
		case 3:
			x.Amount++
		case 4:
			x.Fee++
		case 5:
			x.Nonce++
		case 6:
			x.ExpiryHeight++
		case 7:
			x.KeyID += "x"
		case 8:
			x.SignatureScheme += "x"
		}
		if ledger.VerifyTransfer(pk, x) {
			t.Fatalf("unsigned field %d", i)
		}
	}
	s := ledger.New("dev")
	s.Accounts["alice"] = ledger.Account{Balance: 100, KeyID: tx.KeyID, PublicKey: pk}
	bad := signed
	bad.Signature = bytes.Clone(signed.Signature)
	bad.Signature[0] ^= 1
	if _, e = s.Apply(bad, ledger.MLDSA65{}); e == nil || s.Accounts["alice"].Balance != 100 {
		t.Fatal("forgery")
	}
	if _, e = s.Apply(signed, ledger.MLDSA65{}); e != nil || s.Accounts["alice"].Balance != 73 || s.Accounts["bob"].Balance != 25 {
		t.Fatal("apply", e)
	}
	again, e := wallet.Sign(b, k, tx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Apply(again, ledger.MLDSA65{}); e == nil {
		t.Fatal("nonce reuse")
	}
}

func TestReject(t *testing.T) {
	pk, b, k, tx := fixture(t)
	defer clear(k)
	other, _, wrong, _ := fixture(t)
	defer clear(wrong)
	if _, e := wallet.Restore(b, wrong); e == nil {
		t.Fatal("wrong secret")
	}
	malformed, _ := recovery.Seal([]byte("short"), k, ledger.Scheme)
	if _, e := wallet.Restore(malformed, k); e == nil {
		t.Fatal("short seed")
	}
	signed, e := wallet.Sign(b, k, tx)
	if e != nil {
		t.Fatal(e)
	}
	msg, _ := ledger.SigningBytes(tx)
	v := ledger.MLDSA65{}
	for _, p := range [][]byte{nil, other, pk[1:], append(bytes.Clone(pk), 0)} {
		if v.Verify(p, msg, signed.Signature) {
			t.Fatal("key")
		}
	}
	for _, s := range [][]byte{nil, signed.Signature[1:], append(signed.Signature, 0), bytes.Repeat([]byte{255}, 3309)} {
		if v.Verify(pk, msg, s) {
			t.Fatal("signature")
		}
	}
	tx.KeyID = ledger.KeyID(other)
	if _, e = wallet.Sign(b, k, tx); e == nil {
		t.Fatal("key substitution")
	}
}

func TestNodeInterop(t *testing.T) {
	if _, e := exec.LookPath("node"); e != nil {
		t.Skip("requires Node 24.8+")
	}
	pk, b, k, tx := fixture(t)
	defer clear(k)
	signed, e := wallet.Sign(b, k, tx)
	if e != nil {
		t.Fatal(e)
	}
	// Independent V1 encoding and OpenSSL verification. Only public data leaves Go.
	out, e := exec.Command("node", "verify.cjs", hex.EncodeToString(pk), hex.EncodeToString(signed.Signature)).CombinedOutput()
	if e != nil {
		t.Fatalf("%v %s", e, out)
	}
}

func TestIndependentRecovery(t *testing.T) {
	pk, b, k, tx := fixture(t)
	defer clear(k)
	exported, file, code, e := wallet.Rewrap(b, k)
	if e != nil || !bytes.Equal(pk, exported) || bytes.Equal(k, code) {
		t.Fatal("export")
	}
	defer clear(code)
	if _, e = wallet.Restore(b, code); e == nil {
		t.Fatal("backup key opened device")
	}
	if _, e = wallet.Restore(file, k); e == nil {
		t.Fatal("device key opened backup")
	}
	restored, b2, k2, e := wallet.Rewrap(file, code)
	if e != nil || !bytes.Equal(pk, restored) || bytes.Equal(k2, code) {
		t.Fatal("import")
	}
	defer clear(k2)
	signed, e := wallet.Sign(b2, k2, tx)
	if e != nil || !ledger.VerifyTransfer(pk, signed) {
		t.Fatal("restored signature")
	}
	file[len(file)/2] ^= 1
	if _, _, _, e = wallet.Rewrap(file, code); e == nil {
		t.Fatal("corrupt backup")
	}
}

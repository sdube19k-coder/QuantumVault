package ledger

import "testing"

type verifier bool

func (v verifier) Verify(_, _, _ []byte) bool { return bool(v) }
func fixture() (*State, Transfer) {
	s := New("qv-test-1")
	s.Height = 10
	s.Accounts["alice"] = Account{Balance: 100, KeyID: "key1", PublicKey: []byte("test-key")}
	return s, Transfer{ChainID: "qv-test-1", Sender: "alice", Recipient: "bob", Amount: 25, Fee: 2, Nonce: 1, ExpiryHeight: 20, KeyID: "key1", SignatureScheme: "ML-DSA-65", Signature: []byte("illustrative-signature")}
}
func TestDeterministicBytes(t *testing.T) {
	_, tx := fixture()
	a, e := SigningBytes(tx)
	if e != nil {
		t.Fatal(e)
	}
	b, _ := SigningBytes(tx)
	if string(a) != string(b) {
		t.Fatal("non deterministic")
	}
	tx.Amount++
	c, _ := SigningBytes(tx)
	if string(a) == string(c) {
		t.Fatal("amount not signed")
	}
}
func TestRejectWithoutVerifier(t *testing.T) {
	s, tx := fixture()
	if _, e := s.Apply(tx, nil); e == nil {
		t.Fatal("accepted unsigned transfer")
	}
}
func TestRejectBadSignature(t *testing.T) {
	s, tx := fixture()
	if _, e := s.Apply(tx, verifier(false)); e == nil {
		t.Fatal("accepted bad signature")
	}
	if s.Accounts["alice"].Balance != 100 {
		t.Fatal("mutated state")
	}
}
func TestTransitionsAndReplay(t *testing.T) {
	s, tx := fixture()
	if _, e := s.Apply(tx, verifier(true)); e != nil {
		t.Fatal(e)
	}
	if s.Accounts["alice"].Balance != 73 || s.Accounts["bob"].Balance != 25 {
		t.Fatal("wrong balance")
	}
	if _, e := s.Apply(tx, verifier(true)); e == nil {
		t.Fatal("replay accepted")
	}
}
func TestWrongChainAndNonce(t *testing.T) {
	s, tx := fixture()
	tx.ChainID = "evil"
	if _, e := s.Apply(tx, verifier(true)); e == nil {
		t.Fatal("wrong chain")
	}
	tx.ChainID = "qv-test-1"
	tx.Nonce = 3
	if _, e := s.Apply(tx, verifier(true)); e == nil {
		t.Fatal("bad nonce")
	}
}
func TestInsufficientBalance(t *testing.T) {
	s, tx := fixture()
	tx.Amount = 100
	if _, e := s.Apply(tx, verifier(true)); e == nil {
		t.Fatal("overspend")
	}
}
func FuzzSigningBytes(f *testing.F) {
	f.Add("alice", "bob", uint64(1))
	f.Fuzz(func(t *testing.T, a, b string, n uint64) {
		tx := Transfer{ChainID: "qv-test-1", Sender: a, Recipient: b, KeyID: "k", SignatureScheme: "ML-DSA-65", Amount: n}
		_, _ = SigningBytes(tx)
	})
}

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"net/http/httptest"
	"quantumvault/backend/companion"
	"quantumvault/backend/ledger"
	"quantumvault/backend/wallet"
	"strings"
	"testing"
)

func TestFlow(t *testing.T) {
	h := relay{sessions: map[string]*session{}}
	pk, b, k, e := wallet.Create()
	if e != nil {
		t.Fatal(e)
	}
	defer clear(k)
	d, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	der, _ := x509.MarshalPKIXPublicKey(&d.PublicKey)
	for _, end := range []string{"approve", "reject", "revoke", "expire"} {
		w := h.action(false, input{Action: "start"}, 100)
		web := w["Token"].(string)
		join := input{Action: "join", Code: w["Code"].(string), Device: der, KeyID: ledger.KeyID(pk)}
		p := h.action(true, join, 101)
		phone := p["Token"].(string)
		req := input{Action: "request", Token: web, Amount: 12, Recipient: "bob"}
		if h.action(true, join, 101) != nil || h.action(false, req, 101) != nil || h.action(true, input{Token: web, Action: "status"}, 101) != nil {
			t.Fatal("session confusion")
		}
		if h.action(true, input{Action: "confirm", Token: phone}, 102) == nil {
			t.Fatal("confirm")
		}
		r := h.action(false, req, 103)["Request"].(companion.Request)
		if h.action(false, req, 104) != nil {
			t.Fatal("replaced request")
		}
		tx, e := wallet.Sign(b, k, r.Transfer())
		if e != nil {
			t.Fatal(e)
		}
		hash := sha256.Sum256(r.Message())
		proof, _ := ecdsa.SignASN1(rand.Reader, d, hash[:])
		response := input{Token: phone, Action: "approve", Signature: tx.Signature, Public: pk, Proof: proof}
		bad := response
		bad.Proof = nil
		if h.action(true, bad, 105) != nil {
			t.Fatal("missing biometric proof")
		}
		bad = response
		bad.Signature = nil
		if h.action(true, bad, 105) != nil {
			t.Fatal("missing wallet proof")
		}
		changed := r
		changed.Amount++
		if changed.VerifyDevice(der, proof) {
			t.Fatal("changed amount")
		}
		switch end {
		case "expire":
			h.action(true, response, 401)
		case "revoke":
			h.action(false, input{Action: "revoke", Token: web}, 106)
		case "reject":
			h.action(true, input{Action: "reject", Token: phone}, 106)
		case "approve":
			if h.action(true, response, 106)["State"] != "verified" {
				t.Fatal("verification")
			}
		}
		if h.action(true, response, 107) != nil {
			t.Fatal("replay", end)
		}
	}
}
func TestOrigin(t *testing.T) {
	h := relay{sessions: map[string]*session{}}
	for _, origin := range []string{"", "https://other.example", companion.Origin} {
		r := httptest.NewRequest("POST", companion.Origin+"/companion", strings.NewReader(`{"Action":"start"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.handler(false)(w, r)
		if (w.Code == 200) != (origin == companion.Origin) {
			t.Fatal(origin, w.Code)
		}
	}
}

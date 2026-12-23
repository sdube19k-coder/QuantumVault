package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"quantumvault/backend/ledger"
	"quantumvault/backend/wallet"
	"strings"
	"testing"
)

func TestAdminRejectsMissingToken(t *testing.T) {
	adminToken = "this-is-a-long-dev-test-token-12345"
	h := requireAdmin(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 401 {
		t.Fatalf("expected 401 got %d", w.Code)
	}
}
func TestAdminAcceptsCorrectToken(t *testing.T) {
	adminToken = "this-is-a-long-dev-test-token-12345"
	h := requireAdmin(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+adminToken)
	h(w, r)
	if w.Code != 200 {
		t.Fatalf("expected 200 got %d", w.Code)
	}
}

func TestAdminBoundaries(t *testing.T) {
	adminToken = "this-is-a-long-dev-test-token-12345"
	h := routes()
	before := store.Config
	for _, tc := range []struct {
		token, body string
		code        int
	}{
		{adminToken, "{}", 401},
		{"Bearer " + adminToken, `{"maintenance":true,"feeBasisPoints":-1}`, 400},
		{"Bearer " + adminToken, `{} {}`, 400},
	} {
		r := httptest.NewRequest("PATCH", "/api/admin/config", strings.NewReader(tc.body))
		r.Header.Set("Authorization", tc.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code || store.Config != before {
			t.Fatalf("status %d or partial mutation", w.Code)
		}
	}
}

func TestVerifyOnly(t *testing.T) {
	pk, b, k, e := wallet.Create()
	if e != nil {
		t.Fatal(e)
	}
	defer clear(k)
	tx, e := wallet.Sign(b, k, ledger.Transfer{ChainID: "test", Sender: "a", Recipient: "b", Amount: 1, Nonce: 1, ExpiryHeight: 2, SignatureScheme: ledger.Scheme, KeyID: ledger.KeyID(pk)})
	if e != nil {
		t.Fatal(e)
	}
	h := routes()
	for _, valid := range []bool{true, false} {
		data, _ := json.Marshal(map[string]any{"transfer": tx, "publicKey": pk})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/transactions/verify", bytes.NewReader(data)))
		if w.Code != 200 || !strings.Contains(w.Body.String(), fmt.Sprintf(`"signatureValid":%t`, valid)) {
			t.Fatal(w.Body)
		}
		tx.Amount++
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/transactions", nil))
	if w.Code != 501 {
		t.Fatal("submission enabled")
	}
}

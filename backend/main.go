package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"quantumvault/backend/ledger"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Maintenance      bool   `json:"maintenance"`
	TransfersEnabled bool   `json:"transfersEnabled"`
	PairingEnabled   bool   `json:"pairingEnabled"`
	Network          string `json:"network"`
	FeeBasisPoints   int    `json:"feeBasisPoints"`
	MaxTransfer      int64  `json:"maxTransfer"`
	Announcement     string `json:"announcement"`
}
type Pairing struct {
	ID      string    `json:"id"`
	Account string    `json:"account"`
	Origin  string    `json:"origin"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
	Expires time.Time `json:"expires"`
}
type Audit struct {
	Time   time.Time `json:"time"`
	Action string    `json:"action"`
	Detail string    `json:"detail"`
}
type Store struct {
	sync.Mutex
	Config   Config             `json:"config"`
	Pairings map[string]Pairing `json:"pairings"`
	Audits   []Audit            `json:"audits"`
}

var store = Store{Config: Config{Network: "quantumchain-devnet", PairingEnabled: true, TransfersEnabled: false, FeeBasisPoints: 10, MaxTransfer: 1000000, Announcement: "Welcome to QuantumVault Devnet"}, Pairings: map[string]Pairing{}}
var adminToken string

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func errResp(w http.ResponseWriter, code int, msg string) {
	respond(w, code, map[string]string{"error": msg})
}
func decode(r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 64*1024)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(target); e != nil {
		return e
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("unexpected trailing data")
	}
	return nil
}
func audit(action, detail string) {
	store.Audits = append(store.Audits, Audit{time.Now().UTC(), action, detail})
	if len(store.Audits) > 500 {
		store.Audits = store.Audits[len(store.Audits)-500:]
	}
}
func requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || len(adminToken) < 24 || len(token) != len(adminToken) || subtle.ConstantTimeCompare([]byte(token), []byte(adminToken)) != 1 {
			errResp(w, 401, "administrator authentication required")
			return
		}
		next(w, r)
	}
}
func allowOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := os.Getenv("QV_ALLOWED_ORIGIN")
		if allowed != "" && origin == allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func id() string { b := make([]byte, 16); _, _ = rand.Read(b); return hex.EncodeToString(b) }
func main() {
	adminToken = os.Getenv("QV_ADMIN_TOKEN")
	if len(adminToken) < 24 || strings.HasPrefix(adminToken, "REPLACE_WITH_") {
		log.Fatal("set QV_ADMIN_TOKEN to at least 24 random characters")
	}
	if err := loadState(); err != nil {
		log.Fatalf("failed to load persistent state: %v", err)
	}
	addr := os.Getenv("QV_LISTEN")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	log.Printf("QuantumVault API listening on %s", addr)
	srv := &http.Server{Addr: addr, Handler: routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 * 1024}
	log.Fatal(srv.ListenAndServe())
}

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]any{"status": "ok", "service": "quantumvault-api", "securityStage": "verification-only"})
	})
	mux.HandleFunc("GET /api/public/config", func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		c := store.Config
		store.Unlock()
		respond(w, 200, c)
	})
	mux.HandleFunc("GET /api/public/network", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, map[string]any{"height": 0, "validators": 0, "finality": "not-implemented", "transactionSigning": "disabled", "assets": []any{}, "message": "No blockchain has been deployed. This API does not fabricate balances or finalized transactions."})
	})
	mux.HandleFunc("POST /api/pairings", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Account string `json:"account"`
			Origin  string `json:"origin"`
		}
		if e := decode(r, &req); e != nil {
			errResp(w, 400, "invalid request")
			return
		}
		if len(req.Account) > 128 || len(req.Origin) > 256 || req.Account == "" || req.Origin == "" {
			errResp(w, 400, "invalid pairing fields")
			return
		}
		store.Lock()
		defer store.Unlock()
		if !store.Config.PairingEnabled || store.Config.Maintenance {
			errResp(w, 423, "pairing unavailable")
			return
		}
		p := Pairing{ID: id(), Account: req.Account, Origin: req.Origin, Status: "pending", Created: time.Now().UTC(), Expires: time.Now().UTC().Add(60 * time.Second)}
		store.Pairings[p.ID] = p
		audit("pairing.created", p.ID)
		if err := saveLocked(); err != nil {
			errResp(w, 500, "failed to persist pairing")
			return
		}
		respond(w, 201, p)
	})
	mux.HandleFunc("GET /api/pairings/{id}", func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		defer store.Unlock()
		p, ok := store.Pairings[r.PathValue("id")]
		if !ok {
			errResp(w, 404, "pairing not found")
			return
		}
		if time.Now().After(p.Expires) {
			p.Status = "expired"
			store.Pairings[p.ID] = p
		}
		respond(w, 200, map[string]any{"id": p.ID, "status": p.Status, "expires": p.Expires})
	})
	mux.HandleFunc("POST /api/transactions/verify", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			PublicKey []byte          `json:"publicKey"`
			Transfer  ledger.Transfer `json:"transfer"`
		}
		if decode(r, &req) != nil {
			errResp(w, 400, "invalid verification request")
			return
		}
		respond(w, 200, map[string]any{"signatureValid": ledger.VerifyTransfer(req.PublicKey, req.Transfer), "scope": "signature-only"})
	})
	mux.HandleFunc("POST /api/transactions", func(w http.ResponseWriter, r *http.Request) {
		errResp(w, 501, "transaction submission intentionally disabled until audited ML-DSA verification, consensus and replay protection are implemented")
	})
	mux.HandleFunc("GET /api/admin/overview", requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		defer store.Unlock()
		pending := 0
		for _, p := range store.Pairings {
			if p.Status == "pending" && time.Now().Before(p.Expires) {
				pending++
			}
		}
		respond(w, 200, map[string]any{"config": store.Config, "pairingCount": len(store.Pairings), "pendingPairings": pending, "auditCount": len(store.Audits), "ledgerReady": false, "cryptoReady": false, "signatureVerification": ledger.Scheme})
	}))
	mux.HandleFunc("GET /api/admin/audit", requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		defer store.Unlock()
		respond(w, 200, store.Audits)
	}))
	mux.HandleFunc("GET /api/admin/pairings", requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		defer store.Unlock()
		list := []Pairing{}
		for _, p := range store.Pairings {
			list = append(list, p)
		}
		respond(w, 200, list)
	}))
	mux.HandleFunc("PATCH /api/admin/config", requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Maintenance    *bool   `json:"maintenance"`
			PairingEnabled *bool   `json:"pairingEnabled"`
			Announcement   *string `json:"announcement"`
			FeeBasisPoints *int    `json:"feeBasisPoints"`
			MaxTransfer    *int64  `json:"maxTransfer"`
		}
		if e := decode(r, &req); e != nil {
			errResp(w, 400, "invalid request")
			return
		}
		store.Lock()
		defer store.Unlock()
		next := store.Config
		if req.Maintenance != nil {
			next.Maintenance = *req.Maintenance
		}
		if req.PairingEnabled != nil {
			next.PairingEnabled = *req.PairingEnabled
		}
		if req.Announcement != nil {
			if len(*req.Announcement) > 240 {
				errResp(w, 400, "announcement too long")
				return
			}
			next.Announcement = *req.Announcement
		}
		if req.FeeBasisPoints != nil {
			if *req.FeeBasisPoints < 0 || *req.FeeBasisPoints > 10000 {
				errResp(w, 400, "invalid fee")
				return
			}
			next.FeeBasisPoints = *req.FeeBasisPoints
		}
		if req.MaxTransfer != nil {
			if *req.MaxTransfer < 0 {
				errResp(w, 400, "invalid limit")
				return
			}
			next.MaxTransfer = *req.MaxTransfer
		}
		previous := store.Config
		oldAudits := store.Audits
		store.Config = next
		audit("admin.config.updated", r.RemoteAddr)
		if err := saveLocked(); err != nil {
			store.Config = previous
			store.Audits = oldAudits
			errResp(w, 500, "failed to persist settings")
			return
		}
		respond(w, 200, store.Config)
	}))
	mux.HandleFunc("POST /api/admin/pairings/{id}/revoke", requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		defer store.Unlock()
		p, ok := store.Pairings[r.PathValue("id")]
		if !ok {
			errResp(w, 404, "pairing not found")
			return
		}
		p.Status = "revoked"
		store.Pairings[p.ID] = p
		audit("admin.pairing.revoked", p.ID)
		if err := saveLocked(); err != nil {
			errResp(w, 500, "failed to persist revocation")
			return
		}
		respond(w, 200, p)
	}))
	mux.HandleFunc("GET /api/admin/export", requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		defer store.Unlock()
		respond(w, 200, map[string]any{"config": store.Config, "audits": store.Audits})
	}))
	return allowOrigin(mux)
}

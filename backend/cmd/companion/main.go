package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/skip2/go-qrcode"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"quantumvault/backend/companion"
	"quantumvault/backend/devnet"
	"quantumvault/backend/ledger"
	"sync"
	"time"
)

type session struct {
	web, phone, code, match, state string
	device                         []byte
	req                            companion.Request
	txID                           string
}
type relay struct {
	sync.Mutex
	chain    string
	sessions map[string]*session
	window   int64
	attempts int
}
type input struct {
	Action, Token, Code, KeyID, Recipient string
	Amount                                uint64
	Device, Proof, Public, Signature      []byte
}

func token() string          { return hex.EncodeToString(randBytes(16)) }
func randBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func digits() string {
	n, e := rand.Int(rand.Reader, big.NewInt(100000000))
	if e != nil {
		panic(e)
	}
	return fmt.Sprintf("%08d", n)
}

func (h *relay) action(phone bool, x input, now int64) map[string]any {
	if x.Action == "account" && phone {
		if v := h.read(x.KeyID); v != nil {
			return map[string]any{"Account": v}
		}
		return nil
	}
	h.Lock()
	defer h.Unlock()
	for k, s := range h.sessions {
		if s.req.Expires <= now {
			delete(h.sessions, k)
		}
	}
	if phone && x.Action == "prepare" && h.chain != "" && len(h.sessions) < 32 && companion.Device(x.Device) != nil {
		v := h.read(x.KeyID)
		if v == nil || v.Balance <= x.Amount {
			return nil
		}
		r := companion.Request{Session: token(), Challenge: token(), Expires: now + 300, Recipient: x.Recipient, Amount: x.Amount, KeyID: x.KeyID, Chain: h.chain, Nonce: v.Nonce + 1, ExpiryHeight: v.Height + 150}
		if !r.Valid(now) {
			return nil
		}
		s := &session{web: token(), phone: token(), device: x.Device, state: "review", req: r}
		h.sessions[s.web] = s
		return map[string]any{"Token": s.phone, "Session": r.Session, "Expires": r.Expires, "Request": r, "Account": v}
	}
	if !phone && x.Action == "start" && len(h.sessions) < 32 {
		s := &session{web: token(), code: digits(), match: digits(), state: "waiting", req: companion.Request{Session: token(), Expires: now + 300}}
		for _, other := range h.sessions {
			if other.code == s.code {
				return nil
			}
		}
		png, e := qrcode.Encode("qv1:"+s.code, qrcode.Medium, 256)
		if e != nil {
			return nil
		}
		h.sessions[s.web] = s
		return map[string]any{"Token": s.web, "Code": s.code, "Chain": h.chain, "Image": base64.StdEncoding.EncodeToString(png)}
	}
	if phone && x.Action == "join" {
		if now/60 != h.window {
			h.window = now / 60
			h.attempts = 0
		}
		h.attempts++
		if h.attempts > 10 || companion.Device(x.Device) == nil {
			return nil
		}
		for _, s := range h.sessions {
			if s.code == x.Code && s.state == "waiting" {
				probe := s.req
				probe.KeyID = x.KeyID
				probe.Challenge = token()
				probe.Amount = 1
				probe.Recipient = "test"
				if !probe.Valid(now) {
					return nil
				}
				s.req.KeyID = x.KeyID
				s.phone = token()
				s.device = x.Device
				s.state = "compare"
				return map[string]any{"Token": s.phone, "Match": s.match, "Session": s.req.Session, "Expires": s.req.Expires}
			}
		}
		return nil
	}
	if x.Token == "" {
		return nil
	}
	for _, s := range h.sessions {
		if phone && s.phone != x.Token || !phone && s.web != x.Token {
			continue
		}
		switch {
		case x.Action == "revoke":
			delete(h.sessions, s.web)
			return map[string]any{"State": "revoked"}
		case x.Action == "status":
		case phone && x.Action == "confirm" && s.state == "compare":
			s.state = "confirmed"
		case !phone && x.Action == "request" && s.state == "confirmed":
			r := s.req
			r.Amount = x.Amount
			r.Recipient = x.Recipient
			r.Challenge = token()
			if h.chain != "" {
				v := h.read(r.KeyID)
				if v == nil || v.Balance <= r.Amount {
					return nil
				}
				r.Chain = h.chain
				r.Nonce = v.Nonce + 1
				r.ExpiryHeight = v.Height + 150
			}
			if !r.Valid(now) {
				return nil
			}
			s.req = r
			s.state = "review"
		case phone && x.Action == "reject" && s.state == "review":
			s.state = "rejected"
		case phone && x.Action == "approve" && s.state == "review":
			tx := s.req.Transfer()
			tx.Signature = x.Signature
			if !s.req.Valid(now) || !s.req.VerifyDevice(s.device, x.Proof) || !ledger.VerifyTransfer(x.Public, tx) {
				return nil
			}
			if h.chain == "" {
				s.state = "verified"
			} else {
				raw := (devnet.Signed{Transfer: tx, Public: x.Public}).Bytes()
				s.txID = devnet.Digest(raw)
				s.state = "pending"
				// A transport error may happen after acceptance. Never resubmit with a new nonce.
				if !submit(raw) {
					s.state = "unknown"
				}
			}
		default:
			return nil
		}
		out := map[string]any{"State": s.state, "Match": s.match, "Request": s.req, "ID": s.txID, "Chain": h.chain}
		if h.chain != "" && s.state != "compare" {
			if v := h.read(s.req.KeyID); v != nil {
				out["Account"] = v
				if s.txID != "" {
					for _, entry := range v.History {
						if entry.ID == s.txID {
							s.state = "finalized"
							out["State"] = s.state
							break
						}
					}
				}
			}
		}
		return out
	}
	return nil
}

func (h *relay) handler(phone bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		origin := r.Header.Get("Origin")
		if r.Method != "POST" || r.URL.Path != "/companion" || r.Header.Get("Content-Type") != "application/json" || (!phone && (origin != companion.Origin || r.Host != "127.0.0.1:4173")) || (phone && origin != "") {
			http.Error(w, "{}", 403)
			return
		}
		var x input
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		d.DisallowUnknownFields()
		if d.Decode(&x) != nil || d.Decode(new(any)) != io.EOF {
			http.Error(w, "{}", 400)
			return
		}
		result := h.action(phone, x, time.Now().Unix())
		if result == nil {
			http.Error(w, "{}", 409)
			return
		}
		json.NewEncoder(w).Encode(result)
	}
}
func main() {
	chain := os.Getenv("QV_CHAIN_ID")
	if chain != "" && !devnet.Network.MatchString(chain) {
		log.Fatal("invalid QV_CHAIN_ID")
	}
	h := &relay{chain: chain, sessions: make(map[string]*session)}
	mux := http.NewServeMux()
	mux.HandleFunc("/companion", h.handler(false))
	for _, file := range []string{"pair.html", "pair.js", "styles.css"} {
		mux.HandleFunc("GET /"+file, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			http.ServeFile(w, r, "../web/"+file)
		})
	}
	server := func(addr string, handler http.Handler) *http.Server {
		return &http.Server{Addr: "127.0.0.1:" + addr, Handler: handler, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
	}
	go func() { log.Fatal(server("8443", h.handler(true)).ListenAndServeTLS("relay.pem", "relay.key")) }()
	log.Fatal(server("4173", mux).ListenAndServe())
}

package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	cfg "github.com/cometbft/cometbft/config"
	cmtlog "github.com/cometbft/cometbft/libs/log"
	"github.com/cometbft/cometbft/node"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"
	"github.com/cometbft/cometbft/proxy"
	"github.com/cometbft/cometbft/rpc/client/local"
	"github.com/cometbft/cometbft/types"
	"quantumvault/backend/devnet"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

var peerBase, apiBase = 27100, 27200

func config(i int) *cfg.Config {
	c := cfg.DefaultConfig().SetRoot(filepath.Join("devnet", strconv.Itoa(i)))
	c.Moniker = fmt.Sprintf("quantum-%d", i)
	c.RPC.ListenAddress = ""
	c.P2P.ListenAddress = fmt.Sprintf("tcp://127.0.0.1:%d", peerBase+i)
	c.P2P.AllowDuplicateIP = true
	c.P2P.AddrBookStrict = false
	c.P2P.PexReactor = false
	c.P2P.PersistentPeersMaxDialPeriod = 3 * time.Second
	c.Consensus.TimeoutCommit = 2 * time.Second
	c.Consensus.TimeoutPropose = 2 * time.Second
	c.TxIndex.Indexer = "null"
	return c
}
func initNet() {
	b, e := os.ReadFile("genesis-account.local")
	must(e)
	owner := strings.TrimSpace(string(b))
	if !devnet.Address.MatchString(owner) {
		log.Fatal("expected wallet public key ID")
	}
	must(os.Mkdir("devnet", 0700))
	var salt [8]byte
	rand.Read(salt[:])
	g := types.GenesisDoc{ChainID: "qv-test-" + hex.EncodeToString(salt[:]), GenesisTime: time.Now().UTC(), InitialHeight: 1, ConsensusParams: types.DefaultConsensusParams()}
	g.ConsensusParams.Block.MaxBytes = 1048576
	g.ConsensusParams.Evidence.MaxBytes = 65536
	g.AppState, _ = json.Marshal(owner)
	for i := 0; i < 4; i++ {
		c := config(i)
		for _, d := range []string{"config", "data"} {
			must(os.MkdirAll(filepath.Join(c.RootDir, d), 0700))
		}
		pv := privval.GenFilePV(c.PrivValidatorKeyFile(), c.PrivValidatorStateFile())
		pv.Save()
		pk, e := pv.GetPubKey()
		must(e)
		g.Validators = append(g.Validators, types.GenesisValidator{Address: pk.Address(), PubKey: pk, Power: 1, Name: c.Moniker})
		_, e = p2p.LoadOrGenNodeKey(c.NodeKeyFile())
		must(e)
	}
	must(g.ValidateAndComplete())
	for i := 0; i < 4; i++ {
		must(g.SaveAs(config(i).GenesisFile()))
	}
	fmt.Println(g.ChainID)
}
func main() {
	if len(os.Args) != 2 {
		log.Fatal("use init or a validator number 0..3")
	}
	if os.Args[1] == "init" {
		initNet()
		return
	}
	i, e := strconv.Atoi(os.Args[1])
	must(e)
	if i < 0 || i > 3 {
		log.Fatal("invalid validator")
	}
	c := config(i)
	var peers []string
	for j := 0; j < 4; j++ {
		if j != i {
			k, e := p2p.LoadNodeKey(config(j).NodeKeyFile())
			must(e)
			peers = append(peers, fmt.Sprintf("%s@127.0.0.1:%d", k.ID(), peerBase+j))
		}
	}
	c.P2P.PersistentPeers = strings.Join(peers, ",")
	g, e := types.GenesisDocFromFile(c.GenesisFile())
	must(e)
	var owner string
	must(json.Unmarshal(g.AppState, &owner))
	a, e := openApp(filepath.Join(c.RootDir, "data", "ledger.db"), g.ChainID, owner)
	must(e)
	defer a.db.Close()
	key, e := p2p.LoadNodeKey(c.NodeKeyFile())
	must(e)
	pv := privval.LoadFilePV(c.PrivValidatorKeyFile(), c.PrivValidatorStateFile())
	logger := cmtlog.NewFilter(cmtlog.NewTMLogger(cmtlog.NewSyncWriter(os.Stderr)), cmtlog.AllowError())
	n, e := node.NewNode(c, pv, key, proxy.NewLocalClientCreator(a), node.DefaultGenesisDocProviderFunc(c), cfg.DefaultDBProvider, node.DefaultMetricsProvider(c.Instrumentation), logger)
	must(e)
	must(n.Start())
	rpc := local.New(n)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /account/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if !devnet.Address.MatchString(id) && id != devnet.Pool {
			http.Error(w, "invalid account", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(a.view(id))
	})
	mux.HandleFunc("POST /submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "invalid source", 403)
			return
		}
		raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 10000))
		if e != nil {
			http.Error(w, "invalid size", 400)
			return
		}
		result, e := rpc.BroadcastTxSync(r.Context(), raw)
		if e != nil || result.Code != 0 {
			http.Error(w, "rejected", 409)
			return
		}
		w.WriteHeader(202)
		json.NewEncoder(w).Encode(devnet.Digest(raw))
	})
	srv := http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", apiBase+i), Handler: mux, ReadTimeout: 5 * time.Second, WriteTimeout: 6 * time.Second}
	must(srv.ListenAndServe())
}

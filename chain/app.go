package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	abci "github.com/cometbft/cometbft/abci/types"
	bolt "go.etcd.io/bbolt"
	"quantumvault/backend/devnet"
	"quantumvault/backend/ledger"
	"sync"
)

type account struct{ Balance, Nonce uint64 }
type state struct {
	Chain, Genesis, Block string
	Height                uint64
	Accounts              map[string]account
	History               []devnet.Entry
}

func (s state) encode() []byte {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return b
}
func (s state) hash() []byte { h := sha256.Sum256(s.encode()); return h[:] }
func (s state) clone() state {
	var c state
	if err := json.Unmarshal(s.encode(), &c); err != nil {
		panic(err)
	}
	return c
}
func (s *state) apply(raw []byte) bool {
	var signed devnet.Signed
	if len(raw) > 10000 || json.Unmarshal(raw, &signed) != nil || !bytes.Equal(raw, signed.Bytes()) {
		return false
	}
	t := signed.Transfer
	if t.Sender != t.KeyID || t.KeyID != ledger.KeyID(signed.Public) || t.Fee != 1 || t.ExpiryHeight > s.Height+300 || (!devnet.Address.MatchString(t.Recipient) && t.Recipient != devnet.Pool) {
		return false
	}
	// Only committed balances are spendable. Public key hashes are account addresses.
	a, b := s.Accounts[t.Sender], s.Accounts[t.Recipient]
	l := ledger.New(s.Chain)
	l.Height = s.Height
	l.Accounts[t.Sender] = ledger.Account{Balance: a.Balance, Nonce: a.Nonce, KeyID: t.KeyID, PublicKey: signed.Public}
	l.Accounts[t.Recipient] = ledger.Account{Balance: b.Balance, Nonce: b.Nonce}
	if _, err := l.Apply(t, ledger.MLDSA65{}); err != nil {
		return false
	}
	for id, item := range l.Accounts {
		s.Accounts[id] = account{item.Balance, item.Nonce}
	}
	pool := s.Accounts[devnet.Pool]
	pool.Balance += t.Fee
	s.Accounts[devnet.Pool] = pool
	s.History = append(s.History, devnet.Entry{ID: devnet.Digest(raw), Block: s.Block, Height: s.Height, Sender: t.Sender, Recipient: t.Recipient, Amount: t.Amount, Fee: t.Fee, Nonce: t.Nonce})
	return true
}

type app struct {
	abci.BaseApplication
	mu      sync.RWMutex
	db      *bolt.DB
	current state
	pending *state
}

var bucket = []byte("quantumchain-v1")
var head = []byte("head")

func openApp(path, chainID, genesis string) (*app, error) {
	if !devnet.Address.MatchString(genesis) || !devnet.Network.MatchString(chainID) {
		return nil, errors.New("invalid genesis")
	}
	db, e := bolt.Open(path, 0600, nil)
	if e != nil {
		return nil, e
	}
	a := &app{db: db}
	e = db.Update(func(tx *bolt.Tx) error {
		b, e := tx.CreateBucketIfNotExists(bucket)
		if e != nil {
			return e
		}
		data := b.Get(head)
		if data == nil {
			a.current = state{Chain: chainID, Genesis: genesis, Accounts: map[string]account{genesis: {Balance: 10000}}}
			return b.Put(head, a.current.encode())
		}
		if json.Unmarshal(data, &a.current) != nil || a.current.Chain != chainID || a.current.Genesis != genesis {
			return errors.New("genesis mismatch or invalid state")
		}
		return nil
	})
	if e != nil {
		db.Close()
		return nil, e
	}
	return a, nil
}
func (a *app) snapshot() state { a.mu.RLock(); defer a.mu.RUnlock(); return a.current.clone() }
func (a *app) Info(context.Context, *abci.RequestInfo) (*abci.ResponseInfo, error) {
	s := a.snapshot()
	return &abci.ResponseInfo{LastBlockHeight: int64(s.Height), LastBlockAppHash: s.hash()}, nil
}
func (a *app) InitChain(_ context.Context, r *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
	s := a.snapshot()
	if r.ChainId != s.Chain {
		return nil, errors.New("chain mismatch")
	}
	return &abci.ResponseInitChain{AppHash: s.hash()}, nil
}
func (a *app) CheckTx(_ context.Context, r *abci.RequestCheckTx) (*abci.ResponseCheckTx, error) {
	s := a.snapshot()
	s.Height++
	if !s.apply(r.Tx) {
		return &abci.ResponseCheckTx{Code: 1, Log: "invalid transfer"}, nil
	}
	return &abci.ResponseCheckTx{}, nil
}
func (a *app) PrepareProposal(_ context.Context, r *abci.RequestPrepareProposal) (*abci.ResponsePrepareProposal, error) {
	s := a.snapshot()
	s.Height = uint64(r.Height)
	out := &abci.ResponsePrepareProposal{}
	var size int64
	for _, tx := range r.Txs {
		if size+int64(len(tx)) <= r.MaxTxBytes && s.apply(tx) {
			out.Txs = append(out.Txs, tx)
			size += int64(len(tx))
		}
	}
	return out, nil
}
func (a *app) ProcessProposal(_ context.Context, r *abci.RequestProcessProposal) (*abci.ResponseProcessProposal, error) {
	s := a.snapshot()
	s.Height = uint64(r.Height)
	for _, tx := range r.Txs {
		if !s.apply(tx) {
			return &abci.ResponseProcessProposal{Status: abci.ResponseProcessProposal_REJECT}, nil
		}
	}
	return &abci.ResponseProcessProposal{Status: abci.ResponseProcessProposal_ACCEPT}, nil
}
func (a *app) FinalizeBlock(_ context.Context, r *abci.RequestFinalizeBlock) (*abci.ResponseFinalizeBlock, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.current.clone()
	if uint64(r.Height) != s.Height+1 {
		return nil, errors.New("non-sequential block")
	}
	s.Height++
	s.Block = hex.EncodeToString(r.Hash)
	out := &abci.ResponseFinalizeBlock{}
	for _, tx := range r.Txs {
		if !s.apply(tx) {
			return nil, errors.New("invalid committed transfer")
		}
		out.TxResults = append(out.TxResults, &abci.ExecTxResult{})
	}
	out.AppHash = s.hash()
	a.pending = &s
	return out, nil
}
func (a *app) Commit(context.Context, *abci.RequestCommit) (*abci.ResponseCommit, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.pending == nil {
		return nil, errors.New("missing finalized block")
	}
	if err := a.db.Update(func(tx *bolt.Tx) error { return tx.Bucket(bucket).Put(head, a.pending.encode()) }); err != nil {
		return nil, err
	}
	a.current = *a.pending
	a.pending = nil
	return &abci.ResponseCommit{}, nil
}
func (a *app) view(id string) devnet.View {
	s := a.snapshot()
	acct := s.Accounts[id]
	v := devnet.View{Chain: s.Chain, Address: id, Root: hex.EncodeToString(s.hash()), Height: s.Height, Balance: acct.Balance, Nonce: acct.Nonce, History: []devnet.Entry{}}
	for i := len(s.History) - 1; i >= 0; i-- {
		x := s.History[i]
		if x.Sender == id || x.Recipient == id || id == devnet.Pool {
			v.History = append(v.History, x)
		}
	}
	return v
}

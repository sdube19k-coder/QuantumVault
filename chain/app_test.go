package main

import (
	"context"
	abci "github.com/cometbft/cometbft/abci/types"
	"path/filepath"
	"quantumvault/backend/devnet"
	"quantumvault/backend/ledger"
	"quantumvault/backend/wallet"
	"strings"
	"testing"
)

func TestDurableConsensus(t *testing.T) {
	pk, b, k, e := wallet.Create()
	if e != nil {
		t.Fatal(e)
	}
	defer clear(k)
	id := ledger.KeyID(pk)
	chain := "qv-test-1234567890abcdef"
	path := filepath.Join(t.TempDir(), "state")
	a, e := openApp(path, chain, id)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	makeTx := func(amount uint64, nonce uint64, expiry uint64, network string) []byte {
		tx, e := wallet.Sign(b, k, ledger.Transfer{Sender: id, KeyID: id, Recipient: strings.Repeat("a", 64), Amount: amount, Nonce: nonce, ExpiryHeight: expiry, Fee: 1, ChainID: network, SignatureScheme: ledger.Scheme})
		if e != nil {
			t.Fatal(e)
		}
		return (devnet.Signed{Transfer: tx, Public: pk}).Bytes()
	}
	good := makeTx(12, 1, 50, chain)
	for _, raw := range [][]byte{makeTx(10000, 1, 50, chain), makeTx(10, 2, 50, chain), makeTx(10, 1, 1, chain), makeTx(10, 1, 50, "other"), append([]byte(" "), good...), good[:100]} {
		r, _ := a.CheckTx(ctx, &abci.RequestCheckTx{Tx: raw})
		if r.Code == 0 {
			t.Fatal("invalid tx")
		}
	}
	both := [][]byte{good, makeTx(15, 1, 50, chain)}
	proposal, _ := a.PrepareProposal(ctx, &abci.RequestPrepareProposal{Txs: both, MaxTxBytes: 100000, Height: 1})
	if len(proposal.Txs) != 1 {
		t.Fatal("double spend proposed")
	}
	vote, _ := a.ProcessProposal(ctx, &abci.RequestProcessProposal{Txs: both, Height: 1})
	if vote.Status != abci.ResponseProcessProposal_REJECT {
		t.Fatal("double spend accepted")
	}
	result, e := a.FinalizeBlock(ctx, &abci.RequestFinalizeBlock{Height: 1, Txs: proposal.Txs, Hash: []byte("block")})
	if e != nil || a.view(id).Height != 0 {
		t.Fatal("published early", e)
	}
	if _, e = a.Commit(ctx, &abci.RequestCommit{}); e != nil {
		t.Fatal(e)
	}
	if e = a.db.Close(); e != nil {
		t.Fatal(e)
	}
	a, e = openApp(path, chain, id)
	if e != nil {
		t.Fatal(e)
	}
	defer a.db.Close()
	v := a.view(id)
	if v.Balance != 9987 || v.Nonce != 1 || len(v.History) != 1 || v.History[0].ID != devnet.Digest(good) || a.view(devnet.Pool).Balance != 1 || a.view(strings.Repeat("a", 64)).Balance != 12 || string(a.snapshot().hash()) != string(result.AppHash) {
		t.Fatal("restore mismatch")
	}
	replay, _ := a.CheckTx(ctx, &abci.RequestCheckTx{Tx: good})
	if replay.Code == 0 {
		t.Fatal("replay after restart")
	}
}

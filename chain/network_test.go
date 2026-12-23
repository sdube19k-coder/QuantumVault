package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"quantumvault/backend/devnet"
	"quantumvault/backend/ledger"
	"quantumvault/backend/wallet"
	"testing"
	"time"
)

// Spawn the same validator with an isolated data directory and test ports.
func TestValidatorProcess(t *testing.T) {
	i := os.Getenv("QV_TEST_NODE")
	if i == "" {
		t.Skip("child process only")
	}
	peerBase, apiBase = 28100, 28200
	os.Args = []string{"validator", i}
	main()
}
func TestFourValidators(t *testing.T) {
	if os.Getenv("QV_INTEGRATION") != "1" {
		t.Skip("set QV_INTEGRATION=1")
	}
	exe, e := os.Executable()
	mustTest(t, e)
	t.Chdir(t.TempDir())
	pk, b, k, e := wallet.Create()
	mustTest(t, e)
	defer clear(k)
	id := ledger.KeyID(pk)
	mustTest(t, os.WriteFile("genesis-account.local", []byte(id), 0600))
	initNet()
	var nodes [4]*exec.Cmd
	start := func(i int) {
		cmd := exec.Command(exe, "-test.run=^TestValidatorProcess$")
		cmd.Env = append(os.Environ(), fmt.Sprintf("QV_TEST_NODE=%d", i))
		logfile, e := os.Create(filepath.Join("devnet", fmt.Sprint(i), "test.log"))
		mustTest(t, e)
		cmd.Stdout = logfile
		cmd.Stderr = logfile
		mustTest(t, cmd.Start())
		logfile.Close()
		nodes[i] = cmd
	}
	stop := func(i int) {
		if nodes[i] != nil {
			nodes[i].Process.Kill()
			nodes[i].Wait()
			nodes[i] = nil
		}
	}
	t.Cleanup(func() {
		for i := range nodes {
			stop(i)
		}
	})
	for i := range nodes {
		start(i)
	}
	client := http.Client{Timeout: 2 * time.Second}
	read := func(i int, addr string) (v devnet.View) {
		res, e := client.Get(fmt.Sprintf("http://127.0.0.1:%d/account/%s", 28200+i, addr))
		if e != nil {
			return
		}
		defer res.Body.Close()
		json.NewDecoder(res.Body).Decode(&v)
		return
	}
	agree := func(height, nonce uint64) devnet.View {
		deadline := time.Now().Add(55 * time.Second)
		for time.Now().Before(deadline) {
			v := read(0, id)
			if v.Height >= height && v.Nonce == nonce {
				matched := true
				for i := 1; i < 4; i++ {
					if read(i, id).Root != v.Root {
						matched = false
					}
				}
				if matched {
					return v
				}
			}
			time.Sleep(300 * time.Millisecond)
		}
		for i := range nodes {
			v := read(i, id)
			t.Log(i, v.Height, v.Nonce)
		}
		t.Fatal("validators failed to agree")
		return devnet.View{}
	}
	before := agree(1, 0)
	other, _, secret, e := wallet.Create()
	mustTest(t, e)
	defer clear(secret)
	to := ledger.KeyID(other)
	tx, e := wallet.Sign(b, k, ledger.Transfer{ChainID: before.Chain, Sender: id, Recipient: to, Amount: 12, Fee: 1, Nonce: 1, ExpiryHeight: before.Height + 150, KeyID: id, SignatureScheme: ledger.Scheme})
	mustTest(t, e)
	raw := (devnet.Signed{Transfer: tx, Public: pk}).Bytes()
	submit := func() int {
		res, e := client.Post("http://127.0.0.1:28200/submit", "application/json", bytes.NewReader(raw))
		mustTest(t, e)
		defer res.Body.Close()
		return res.StatusCode
	}
	if code := submit(); code != 202 {
		t.Fatalf("submit returned %d", code)
	}
	after := agree(before.Height+1, 1)
	if after.Balance != 9987 || len(after.History) != 1 || after.History[0].ID != devnet.Digest(raw) || read(1, to).Balance != 12 || read(2, devnet.Pool).Balance != 1 {
		t.Fatal("accounting")
	}
	t.Log("finalized", after.Height, after.History[0].ID)
	for i := range nodes {
		stop(i)
	}
	for i := range nodes {
		start(i)
	}
	restored := agree(after.Height+1, 1)
	if restored.Balance != 9987 || len(restored.History) != 1 || restored.History[0] != after.History[0] || submit() != 409 {
		t.Fatal("restart or replay")
	}
	t.Log("restored and rejected replay", restored.Height)
}
func mustTest(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

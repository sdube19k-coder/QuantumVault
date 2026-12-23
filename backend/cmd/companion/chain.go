package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"quantumvault/backend/devnet"
	"time"
)

var client = &http.Client{Timeout: 1200 * time.Millisecond, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func endpoint(i int) string { return fmt.Sprintf("http://127.0.0.1:%d", 27200+i) }

// Require three independently committed views at exactly the same height.
func (h *relay) read(id string) *devnet.View {
	if h.chain == "" || !devnet.Address.MatchString(id) && id != devnet.Pool {
		return nil
	}
	replies := make(chan *devnet.View, 4)
	for i := 0; i < 4; i++ {
		go func() {
			var v devnet.View
			res, e := client.Get(endpoint(i) + "/account/" + id)
			if e == nil {
				defer res.Body.Close()
				if res.StatusCode == 200 && json.NewDecoder(res.Body).Decode(&v) == nil && v.Address == id && v.Chain == h.chain && v.Height > 0 {
					replies <- &v
					return
				}
			}
			replies <- nil
		}()
	}
	counts := map[string]int{}
	for i := 0; i < 4; i++ {
		v := <-replies
		if v != nil {
			b, _ := json.Marshal(v)
			key := devnet.Digest(b)
			counts[key]++
			if counts[key] >= 3 {
				return v
			}
		}
	}
	return nil
}

func submit(raw []byte) bool {
	for i := 0; i < 4; i++ {
		res, e := client.Post(endpoint(i)+"/submit", "application/json", bytes.NewReader(raw))
		if e != nil {
			continue
		}
		res.Body.Close()
		if res.StatusCode == 202 {
			return true
		}
	}
	return false
}

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type persisted struct {
	Config   Config             `json:"config"`
	Pairings map[string]Pairing `json:"pairings"`
	Audits   []Audit            `json:"audits"`
}

// saveLocked must be called while holding store.Mutex. Filesystem durability is
// for local development only; production needs a transactional database.
func saveLocked() error {
	path := os.Getenv("QV_STATE_FILE")
	if path == "" {
		return nil
	}
	data, err := json.MarshalIndent(persisted{store.Config, store.Pairings, store.Audits}, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = protectState(f); err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func loadState() error {
	path := os.Getenv("QV_STATE_FILE")
	if path == "" {
		return nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var p persisted
	if err = json.Unmarshal(b, &p); err != nil {
		return err
	}
	if p.Config.Network == "" {
		return errors.New("invalid persisted network")
	}
	store.Lock()
	defer store.Unlock()
	store.Config = p.Config
	store.Pairings = p.Pairings
	store.Audits = p.Audits
	if store.Pairings == nil {
		store.Pairings = make(map[string]Pairing)
	}
	// Transfer readiness is a build-time security gate, never admin configurable.
	store.Config.TransfersEnabled = false
	for k, v := range store.Pairings {
		if v.Status == "pending" && time.Now().After(v.Expires) {
			v.Status = "expired"
			store.Pairings[k] = v
		}
	}
	return nil
}

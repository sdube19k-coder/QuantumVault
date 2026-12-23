package main

import (
	"path/filepath"
	"testing"
)

func TestStatePersistence(t *testing.T) {
	p := filepath.Join(t.TempDir(), "state.json")
	t.Setenv("QV_STATE_FILE", p)
	store.Lock()
	before := store.Config
	store.Config.Announcement = "persisted"
	if err := saveLocked(); err != nil {
		t.Fatal(err)
	}
	store.Config.Announcement = "modified"
	store.Unlock()
	if err := loadState(); err != nil {
		t.Fatal(err)
	}
	store.Lock()
	if store.Config.Announcement != "persisted" {
		t.Error("state not restored")
	}
	store.Config = before
	store.Unlock()
	if !privateState(p) {
		t.Error("insecure state file permissions")
	}
}

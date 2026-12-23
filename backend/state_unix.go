//go:build !windows

package main

import "os"

func protectState(f *os.File) error { return f.Chmod(0600) }
func privateState(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().Perm() == 0600
}

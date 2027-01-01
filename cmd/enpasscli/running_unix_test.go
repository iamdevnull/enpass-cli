//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppRunningFollowsPgrep(t *testing.T) {
	for status, want := range map[string]bool{"0": true, "1": false} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "pgrep"), []byte("#!/bin/sh\nexit "+status+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir)

		running, err := appRunning()
		if err != nil || running != want {
			t.Errorf("pgrep exit %s: got %v, %v", status, running, err)
		}
	}

	t.Setenv("PATH", t.TempDir())
	if _, err := appRunning(); err == nil {
		t.Error("want an error when the check cannot run")
	}
}

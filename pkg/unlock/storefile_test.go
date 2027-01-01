//go:build !windows

package unlock

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreFileDoesNotFollowLinks(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	link := filepath.Join(dir, "store")
	if err := os.WriteFile(victim, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, link); err != nil {
		t.Fatal(err)
	}

	if _, err := openStoreFile(link); err == nil {
		t.Error("opened a symlink")
	}
	if err := writeStoreFile(link, []byte("key")); err == nil {
		t.Error("wrote through a symlink")
	}
	if got, _ := os.ReadFile(victim); string(got) != "keep" {
		t.Errorf("link target changed to %q", got)
	}
}

func TestStoreFileRefusesAFileOthersCanAccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o666); err != nil {
		t.Fatal(err)
	}

	if _, err := openStoreFile(path); err == nil {
		t.Error("opened a world-writable store file")
	}
}

func TestStoreFileIsReusedByTheNextRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store")
	for _, content := range []string{"first", "second"} {
		if err := writeStoreFile(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
		got, err := readStoreFile(path)
		if err != nil || string(got) != content {
			t.Fatalf("got %q, %v", got, err)
		}
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("store file is not private: %v %v", info, err)
	}
}

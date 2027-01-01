package enpass

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/sirupsen/logrus"
)

func openTestVault(t *testing.T) (*Vault, string) {
	t.Helper()
	dir := copyTestVault(t)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	vault, err := NewVault(dir, logrus.ErrorLevel)
	if err != nil {
		t.Fatalf("vault initialization failed: %v", err)
	}
	t.Cleanup(vault.Close)
	if err := vault.Open(&VaultCredentials{Password: testPassword}); err != nil {
		t.Fatalf("could not open vault: %v", err)
	}
	return vault, dir
}

func backupsIn(t *testing.T, dir string) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestBackupHoldsTheStateBeforeTheWrite(t *testing.T) {
	vault, dir := openTestVault(t)
	before, err := os.ReadFile(filepath.Join(dir, vaultFileName))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := vault.CreateEntry(&EntryData{Title: "Invented"}); err != nil {
		t.Fatalf("CreateEntry failed: %v", err)
	}

	backups := backupsIn(t, filepath.Join(dir, backupDirName))
	if len(backups) != 1 {
		t.Fatalf("want one backup, got %v", backups)
	}
	for _, name := range []string{vaultFileName, vaultInfoFileName} {
		stat, err := os.Stat(filepath.Join(backups[0], name))
		if err != nil || stat.Mode().Perm() != 0o600 {
			t.Fatalf("backup of %s missing or not private: %v %v", name, stat, err)
		}
	}
	copied, err := os.ReadFile(filepath.Join(backups[0], vaultFileName))
	if err != nil || !bytes.Equal(copied, before) {
		t.Fatalf("backup differs from the vault before the write: %v", err)
	}
}

func TestBackupKeepsOnlyTheNewest(t *testing.T) {
	vault, _ := openTestVault(t)
	vault.BackupDir = t.TempDir()
	for range backupsKept + 2 {
		if _, err := vault.CreateEntry(&EntryData{Title: "Invented"}); err != nil {
			t.Fatalf("CreateEntry failed: %v", err)
		}
	}

	if backups := backupsIn(t, vault.BackupDir); len(backups) != backupsKept {
		t.Fatalf("want %d backups, got %v", backupsKept, backups)
	}
}

func TestWriteIsRefusedWithoutBackup(t *testing.T) {
	vault, dir := openTestVault(t)
	vault.BackupDir = filepath.Join(dir, vaultInfoFileName) // a file, not a folder
	card, err := vault.GetEntry("password", []string{"Whatever"}, true)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(dir, vaultFileName))

	_, createErr := vault.CreateEntry(&EntryData{Title: "Invented"})
	for name, err := range map[string]error{
		"create":  createErr,
		"update":  vault.UpdateEntry(card.UUID, &EntryData{Title: "Changed"}),
		"trash":   vault.TrashEntry(card.UUID),
		"restore": vault.RestoreEntry(card.UUID),
		"delete":  vault.DeleteEntry(card.UUID),
	} {
		if err == nil {
			t.Errorf("%s wrote without a backup", name)
		}
	}
	after, _ := os.ReadFile(filepath.Join(dir, vaultFileName))
	if !bytes.Equal(before, after) {
		t.Error("vault changed although every write was refused")
	}
}

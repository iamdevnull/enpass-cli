package enpass

import (
	"testing"
)

func count(t *testing.T, vault *Vault, query string, args ...interface{}) (n int) {
	t.Helper()
	if err := vault.db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDeleteLeavesATombstone(t *testing.T) {
	vault, _ := openTestVault(t)
	id, err := vault.CreateEntry(&EntryData{Title: "Invented", Password: "invented"})
	if err != nil {
		t.Fatal(err)
	}

	if err := vault.DeleteEntry(id); err != nil {
		t.Fatalf("DeleteEntry failed: %v", err)
	}

	if count(t, vault, "SELECT count(*) FROM item WHERE uuid = ? AND deleted = 1 AND key IS NULL", id) != 1 {
		t.Error("item is not kept as deleted without its key")
	}
	if n := count(t, vault, "SELECT count(*) FROM itemfield WHERE item_uuid = ? AND (deleted = 0 OR value != '' OR hash != '')", id); n != 0 {
		t.Errorf("%d fields still hold data", n)
	}
	if err := vault.TrashEntry(id); err == nil {
		t.Error("a deleted entry can still be trashed")
	}
}

func TestWriteDropsTheDirtyPreference(t *testing.T) {
	vault, _ := openTestVault(t)
	for _, statement := range []string{
		"CREATE TABLE IF NOT EXISTS preferences(id INTEGER PRIMARY KEY, vault TEXT, key TEXT, value BLOB)",
		"INSERT INTO preferences(vault, key, value) VALUES('primary', 'dirty', x'00')",
		"INSERT INTO preferences(vault, key, value) VALUES('primary', 'other', x'00')",
	} {
		if _, err := vault.db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := vault.CreateEntry(&EntryData{Title: "Invented"}); err != nil {
		t.Fatal(err)
	}

	if count(t, vault, "SELECT count(*) FROM preferences WHERE key = 'dirty'") != 0 ||
		count(t, vault, "SELECT count(*) FROM preferences WHERE key = 'other'") != 1 {
		t.Error("want only the dirty preference removed")
	}
}

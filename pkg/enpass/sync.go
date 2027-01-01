package enpass

import (
	"os"
	"path/filepath"
	"time"

	"github.com/pkg/errors"
)

const attachmentSuffix = ".enpassattach"

// markForSync makes the app upload this write the next time it is unlocked.
// It keeps an encrypted "dirty" preference this tool cannot write; without the
// row it syncs, then stores the row again.
func markForSync(q sqlExecutor) error {
	columns, err := tableColumns(q, "preferences")
	if err != nil || !columns["key"] {
		return err
	}
	_, err = q.Exec("DELETE FROM preferences WHERE CAST(key AS TEXT) = 'dirty'")

	return errors.Wrap(err, "could not mark the vault for sync")
}

// setTrashed moves an entry into or out of the trash, stamping the same
// columns as the app.
func (v *Vault) setTrashed(entryUUID string, trashed int) error {
	tx, err := v.db.Begin()
	if err != nil {
		return errors.Wrap(err, "could not begin transaction")
	}
	defer tx.Rollback()

	now := time.Now().Unix()
	result, err := tx.Exec("UPDATE item SET trashed = ?, meta_updated_at = ?, updated_at = ? WHERE uuid = ? AND deleted = 0",
		trashed, now, now, entryUUID)
	if err != nil {
		return err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return errors.New("entry not found")
	}
	if err := markForSync(tx); err != nil {
		return err
	}

	return tx.Commit()
}

// tombstoneEntry empties an entry the way the app deletes it: the rows stay,
// marked deleted, so that a sync passes the deletion on instead of bringing
// the entry back.
func tombstoneEntry(q sqlExecutor, entryUUID string, now int64) error {
	itemColumns, err := tableColumns(q, "item")
	if err != nil {
		return err
	}
	rows, err := updateRow(q, "item", itemColumns, map[string]interface{}{
		"deleted": 1, "trashed": 1, "icon": "", "key": nil,
		"meta_updated_at": now, "field_updated_at": now, "updated_at": now,
	}, "uuid = ? AND deleted = 0", entryUUID)
	if err != nil {
		return errors.Wrap(err, "could not delete item")
	}
	if rows == 0 {
		return errors.New("entry not found")
	}

	fieldColumns, err := tableColumns(q, "itemfield")
	if err != nil {
		return err
	}
	_, err = updateRow(q, "itemfield", fieldColumns, map[string]interface{}{
		"deleted": 1, "value": "", "history": "", "initial": "", "hash": "",
		"strength": -1, "expiry": -1, "pwned_check_time": 0,
		"updated_at": now, "value_updated_at": now,
	}, "item_uuid = ?", entryUUID)
	if err != nil {
		return errors.Wrap(err, "could not delete item fields")
	}

	// A cache of password hashes the app drops for deleted entries.
	columns, err := tableColumns(q, "identical_passwords")
	if err != nil || !columns["item_uuid"] {
		return err
	}
	_, err = q.Exec("DELETE FROM identical_passwords WHERE item_uuid = ?", entryUUID)

	return err
}

// attachmentFiles lists the files beside the vault that hold attachments of
// the entry; small attachments live in the database and have none.
func (v *Vault) attachmentFiles(entryUUID string) ([]string, error) {
	columns, err := tableColumns(v.db, "attachment")
	if err != nil || !columns["item_uuid"] {
		return nil, err
	}
	rows, err := v.db.Query("SELECT uuid FROM attachment WHERE item_uuid = ?", entryUUID)
	if err != nil {
		return nil, errors.Wrap(err, "could not read attachments")
	}
	defer rows.Close()

	files := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Wrap(err, "could not read attachment")
		}
		path := filepath.Join(filepath.Dir(v.databaseFilename), filepath.Base(id)+attachmentSuffix)
		if _, err := os.Stat(path); err == nil {
			files = append(files, path)
		}
	}

	return files, rows.Err()
}

func tombstoneAttachments(q sqlExecutor, entryUUID string, now int64) error {
	columns, err := tableColumns(q, "attachment")
	if err != nil || !columns["item_uuid"] {
		return err
	}
	_, err = q.Exec("UPDATE attachment SET deleted = 1, password = x'', data = x'', updated_at = ? WHERE item_uuid = ?",
		now, entryUUID)

	return errors.Wrap(err, "could not delete attachments")
}

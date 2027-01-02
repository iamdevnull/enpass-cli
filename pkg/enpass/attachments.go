package enpass

import "github.com/pkg/errors"

// EntriesWithAttachments names, by item UUID, the entries that hold a file.
func (v *Vault) EntriesWithAttachments() (map[string]bool, error) {
	owners := map[string]bool{}
	columns, err := tableColumns(v.db, "attachment")
	if err != nil || !columns["item_uuid"] {
		return owners, err
	}
	rows, err := v.db.Query("SELECT DISTINCT item_uuid FROM attachment WHERE deleted = 0")
	if err != nil {
		return nil, errors.Wrap(err, "could not query attachments")
	}
	defer rows.Close()

	for rows.Next() {
		var itemUUID string
		if err := rows.Scan(&itemUUID); err != nil {
			return nil, errors.Wrap(err, "could not read attachment owner")
		}
		owners[itemUUID] = true
	}

	return owners, rows.Err()
}

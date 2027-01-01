package enpass

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/pkg/errors"
)

const (
	backupDirName = "enpass-cli-backup"
	backupsKept   = 5
	backupStamp   = "20060102T150405.000000000Z"
	walSuffix     = "-wal"
)

// backup copies the vault files into a new private folder before a write.
// It holds SQLite's write lock meanwhile, so no other process can commit into
// the files being read. They are closed only after the lock is released:
// closing any descriptor of a file drops the process's POSIX locks on it.
func (v *Vault) backup(extra ...string) error {
	var sources []*os.File
	defer func() {
		for _, source := range sources {
			_ = source.Close()
		}
	}()

	ctx := context.Background()
	conn, err := v.db.Conn(ctx)
	if err != nil {
		return errors.Wrap(err, "could not connect to the vault")
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return errors.Wrap(err, "could not lock the vault")
	}
	defer func() { _, _ = conn.ExecContext(ctx, "ROLLBACK") }()

	paths := append([]string{v.databaseFilename, v.databaseFilename + walSuffix, v.vaultInfoFilename}, extra...)
	for _, path := range paths {
		source, err := os.Open(path)
		if os.IsNotExist(err) && strings.HasSuffix(path, walSuffix) {
			continue
		}
		if err != nil {
			return errors.Wrap(err, "could not read the vault")
		}
		sources = append(sources, source)
	}

	return v.storeBackup(sources)
}

// storeBackup writes sources to a folder that gets its final name only once
// complete, then drops the oldest backups of this vault.
func (v *Vault) storeBackup(sources []*os.File) error {
	vaultDir, err := filepath.Abs(filepath.Dir(v.databaseFilename))
	if err != nil {
		return errors.Wrap(err, "could not resolve the vault folder")
	}
	dir := v.BackupDir
	if dir == "" {
		dir = filepath.Join(vaultDir, backupDirName)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return errors.Wrap(err, "could not create the backup folder")
	}

	partial, err := os.MkdirTemp(dir, ".partial-*")
	if err != nil {
		return errors.Wrap(err, "could not create a backup")
	}
	// The prefix keeps vaults sharing one backup folder apart.
	sum := sha256.Sum256([]byte(vaultDir))
	prefix := hex.EncodeToString(sum[:4]) + "-"
	target := filepath.Join(dir, prefix+time.Now().UTC().Format(backupStamp))

	if err := fillBackup(partial, target, sources); err != nil {
		v.removeBackup(partial)
		return err
	}
	v.logger.WithField("path", target).Debug("backed up vault")
	v.pruneBackups(dir, prefix, filepath.Base(target))

	return nil
}

func fillBackup(partial, target string, sources []*os.File) error {
	for _, source := range sources {
		if err := copyPrivate(source, filepath.Join(partial, filepath.Base(source.Name()))); err != nil {
			return errors.Wrap(err, "could not copy the vault")
		}
	}

	return errors.Wrap(os.Rename(partial, target), "could not finish the backup")
}

func copyPrivate(source io.Reader, path string) error {
	copied, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer copied.Close()

	if _, err := io.Copy(copied, source); err != nil {
		return err
	}
	if err := copied.Sync(); err != nil {
		return err
	}

	return copied.Close()
}

// pruneBackups keeps the newest backups of this vault. A failure only warns:
// the backup the pending write needs already exists.
func (v *Vault) pruneBackups(dir, prefix, current string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		v.logger.WithError(err).Warn("could not list old backups")
		return
	}

	var older []string
	for _, entry := range entries {
		stamp, found := strings.CutPrefix(entry.Name(), prefix)
		if _, err := time.Parse(backupStamp, stamp); found && err == nil && entry.Name() != current {
			older = append(older, entry.Name())
		}
	}
	sort.Strings(older)

	for len(older) >= backupsKept {
		v.removeBackup(filepath.Join(dir, older[0]))
		older = older[1:]
	}
}

// removeBackup deletes only the files a backup is made of, never a tree.
func (v *Vault) removeBackup(path string) {
	names := []string{vaultFileName, vaultFileName + walSuffix, vaultInfoFileName}
	entries, err := os.ReadDir(path)
	if err != nil {
		v.logger.WithError(err).Warn("could not list old backup")
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), attachmentSuffix) {
			names = append(names, entry.Name())
		}
	}
	for _, name := range names {
		if err := os.Remove(filepath.Join(path, name)); err != nil && !os.IsNotExist(err) {
			v.logger.WithError(err).Warn("could not remove old backup file")
		}
	}
	if err := os.Remove(path); err != nil {
		v.logger.WithError(err).Warn("could not remove old backup folder")
	}
}

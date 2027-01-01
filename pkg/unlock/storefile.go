package unlock

import (
	"io"
	"os"

	"github.com/pkg/errors"
)

// openStoreFile creates the store file, or opens the one left by an earlier
// run if it is a regular file of this user that nobody else can access. The
// candidate folders are shared, so another user may have planted the name.
func openStoreFile(path string) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE|os.O_EXCL|noFollow, fileMode)
	if !os.IsExist(err) {
		return file, err
	}

	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || !isPrivate(info) {
		return nil, errors.New("refusing a store file that is a link or accessible to others: " + path)
	}
	return os.OpenFile(path, os.O_RDONLY|noFollow, fileMode)
}

func readStoreFile(path string) ([]byte, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|noFollow, fileMode)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

func writeStoreFile(path string, data []byte) error {
	// recreates a removed file and rejects a planted one
	checked, err := openStoreFile(path)
	if err != nil {
		return err
	}
	_ = checked.Close()

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC|noFollow, fileMode)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Write(data); err != nil {
		return err
	}
	return file.Close()
}

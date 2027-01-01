//go:build !windows

package unlock

import (
	"os"
	"syscall"
)

const noFollow = syscall.O_NOFOLLOW

func isPrivate(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(stat.Uid) == os.Getuid() && info.Mode().Perm()&0o077 == 0
}

package unlock

import "os"

// Windows has no O_NOFOLLOW and its temp folder is private to the user.
const noFollow = 0

func isPrivate(os.FileInfo) bool {
	return true
}

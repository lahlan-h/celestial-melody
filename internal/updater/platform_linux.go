package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// SyncFilesystem flushes the filesystem that holds path, so that every file of a new release is on
// the card before a name points at it.
func SyncFilesystem(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()

	if _, _, errno := syscall.Syscall(syscall.SYS_SYNCFS, directory.Fd(), 0, 0); errno != 0 {
		return fmt.Errorf("syncfs %s: %w", path, errno)
	}
	return nil
}

// FreeSpace returns the bytes root can still write to the filesystem that holds path. Root may use
// the blocks ext4 reserves, which is why they are reserved.
func FreeSpace(path string) (uint64, error) {
	var filesystem syscall.Statfs_t
	if err := syscall.Statfs(path, &filesystem); err != nil {
		return 0, fmt.Errorf("statfs %s: %w", path, err)
	}
	return filesystem.Bfree * uint64(filesystem.Bsize), nil
}

// IsMounted reports whether a filesystem is mounted at path. A path that cannot be looked at counts as
// mounted: what is not known to be lost must not be offered for erasing.
func IsMounted(path string) bool {
	var directory, parent syscall.Stat_t
	if syscall.Stat(path, &directory) != nil || syscall.Stat(filepath.Dir(path), &parent) != nil {
		return true
	}
	return directory.Dev != parent.Dev
}

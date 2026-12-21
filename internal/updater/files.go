package updater

import (
	"fmt"
	"io"
	"os"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

// files is every way the updater changes the data filesystem. It is an interface so that a test can
// stop the updater after any one of these steps, the way a power cut would.
type files interface {
	RemoveAll(path string) error
	MakeDirectory(path string) error
	// CreateNew creates a file that must not exist yet, with exactly the given permissions.
	CreateNew(path string, permissions os.FileMode) (io.WriteCloser, error)
	WriteAtomic(path string, content []byte) error
	// SyncFilesystem flushes the whole filesystem that holds path.
	SyncFilesystem(path string) error
	Rename(from, to string) error
	SyncDirectory(path string) error
}

type diskFiles struct {
	syncFilesystem func(path string) error
}

func (diskFiles) RemoveAll(path string) error { return os.RemoveAll(path) }

func (diskFiles) MakeDirectory(path string) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	// The app runs from here as another user, whatever umask this process was started with
	return os.Chmod(path, 0o755)
}

func (diskFiles) CreateNew(path string, permissions os.FileMode) (io.WriteCloser, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, permissions)
	if err != nil {
		return nil, err
	}
	if err := file.Chmod(permissions); err != nil {
		file.Close()
		return nil, fmt.Errorf("set permissions of %s: %w", path, err)
	}
	return file, nil
}

func (diskFiles) WriteAtomic(path string, content []byte) error {
	return atomicfile.Write(path, content, 0o644)
}

func (disk diskFiles) SyncFilesystem(path string) error { return disk.syncFilesystem(path) }

func (diskFiles) Rename(from, to string) error { return os.Rename(from, to) }

func (diskFiles) SyncDirectory(path string) error { return atomicfile.SyncDirectory(path) }

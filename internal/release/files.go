package release

import (
	"fmt"
	"os"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

// files is every operation that changes the disk. The verbs go through it so that the tests can cut
// the power between any two operations.
type files interface {
	MakeDirectories(path string) error
	// WriteAtomically replaces a file so that a reader sees the old content or the new, never a part.
	WriteAtomically(path string, content []byte) error
	// CreateFlushed leaves an empty file at path that has reached the disk.
	CreateFlushed(path string) error
	Symlink(target, link string) error
	Rename(from, to string) error
	Remove(path string) error
}

type diskFiles struct{}

func (diskFiles) MakeDirectories(path string) error {
	return os.MkdirAll(path, 0o755)
}

func (diskFiles) WriteAtomically(path string, content []byte) error {
	return atomicfile.Write(path, content, 0o644)
}

func (diskFiles) CreateFlushed(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return fmt.Errorf("flush %s: %w", path, err)
	}
	return file.Close()
}

func (diskFiles) Symlink(target, link string) error {
	return os.Symlink(target, link)
}

func (diskFiles) Rename(from, to string) error {
	return os.Rename(from, to)
}

func (diskFiles) Remove(path string) error {
	return os.Remove(path)
}

package library

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	indexName       = "index.json"
	photosDirectory = "photos"

	// A photo's files are its id followed by these.
	frameSuffix     = ".frame"
	thumbnailSuffix = ".thumb.jpg"
	imageSuffix     = ".jpg"

	// A full library's index is about 3 MB. The limit keeps a file that damage has made enormous from being
	// read into the little memory the device has.
	maximumIndexBytes = 16 << 20

	recoveredAlbumName = "Recovered photos"
)

var photoSuffixes = []string{frameSuffix, thumbnailSuffix, imageSuffix}

// fileWriter is every change the library makes to the card, so that a test can cut the power between any
// two of them.
type fileWriter interface {
	// write creates or replaces a file: afterwards it holds all of the content, or is as it was.
	write(path string, content []byte) error
	rename(from, to string) error
	remove(path string) error
}

type card struct{}

func (card) write(path string, content []byte) error { return atomicfile.Write(path, content, 0o644) }
func (card) rename(from, to string) error            { return os.Rename(from, to) }
func (card) remove(path string) error                { return os.Remove(path) }

func (library *Library) indexPath() string {
	return filepath.Join(library.directory, indexName)
}

func (library *Library) photosPath() string {
	return filepath.Join(library.directory, photosDirectory)
}

// photoFile is the only place a photo's path is made. The id is one the library made, or has passed isID.
func (library *Library) photoFile(photoID, suffix string) string {
	return filepath.Join(library.photosPath(), photoID+suffix)
}

func (library *Library) askFilesystem() (uint64, error) {
	var filesystem syscall.Statfs_t
	if err := syscall.Statfs(library.directory, &filesystem); err != nil {
		return 0, fmt.Errorf("statfs %s: %w", library.directory, err)
	}
	// Bavail, not Bfree: the blocks reserved for root are of no use to the app
	return filesystem.Bavail * uint64(filesystem.Frsize), nil
}

func (library *Library) writeIndex(next *index) error {
	content, err := json.Marshal(next)
	if err != nil {
		return err
	}
	return library.files.write(library.indexPath(), content)
}

// deletePhotoFiles deletes what there is of a photo that the index does not name. A file that cannot be
// deleted harms nothing, and the next start tries again.
func (library *Library) deletePhotoFiles(photoID string) {
	for _, suffix := range photoSuffixes {
		library.files.remove(library.photoFile(photoID, suffix))
	}
}

func (library *Library) warn(format string, arguments ...any) {
	library.warnings = append(library.warnings, fmt.Sprintf(format, arguments...))
}

// load brings the index and the photo files into agreement and makes the result current.
func (library *Library) load() {
	if err := library.makeDirectories(); err != nil {
		library.unusable = err
		library.warn("photos cannot be saved: %v", err)
	}
	stored, known := library.readIndex()

	onCard, err := library.listPhotoFiles()
	if err != nil {
		// Without the list, a photo that is there and one that is missing look the same. Nothing may be
		// changed, or the next start would clear away photos that this one could not see.
		library.unusable = err
		library.warn("the photos cannot be listed: %v", err)
		library.current.Store(stored)
		return
	}

	damaged := library.dropUnusableEntries(stored, onCard) || (!known && len(onCard.photos) > 0)
	if damaged {
		library.recoverPhotos(stored, onCard)
	}
	library.current.Store(stored)

	if library.unusable != nil {
		return
	}
	if damaged {
		if err := library.writeIndex(stored); err != nil {
			library.warn("the repaired list of albums could not be saved: %v", err)
			return
		}
	}
	library.sweep(stored, onCard)
}

// makeDirectories makes them survive a power cut too: the index in them is worth nothing without them.
func (library *Library) makeDirectories() error {
	if _, err := os.Stat(library.photosPath()); err == nil {
		return nil
	}
	if err := os.MkdirAll(library.photosPath(), 0o755); err != nil {
		return err
	}
	return errors.Join(
		atomicfile.SyncDirectory(library.directory),
		atomicfile.SyncDirectory(filepath.Dir(library.directory)),
	)
}

// readIndex returns the stored index. When there is none that this version can use it returns an empty one
// and false, having set aside what it found.
func (library *Library) readIndex() (*index, bool) {
	stored, err := readIndexFile(library.indexPath())
	if err == nil {
		return stored, true
	}
	if !errors.Is(err, fs.ErrNotExist) {
		library.warn("%s is unusable: %v", library.indexPath(), err)
		library.setIndexAside()
	}
	return &index{Version: indexVersion}, false
}

func readIndexFile(path string) (*index, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maximumIndexBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maximumIndexBytes {
		return nil, fmt.Errorf("it is larger than %d bytes", maximumIndexBytes)
	}

	// The version alone first: the rest of another version's index may not fit this one's fields
	var header struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(content, &header); err != nil {
		return nil, err
	}
	if header.Version != indexVersion {
		return nil, fmt.Errorf("it is version %d, and this app reads version %d", header.Version, indexVersion)
	}
	stored := new(index)
	if err := json.Unmarshal(content, stored); err != nil {
		return nil, err
	}
	return stored, nil
}

// setIndexAside renames an unusable index to index.json.unusable-<n>, so that nothing overwrites it.
func (library *Library) setIndexAside() {
	for number := 1; ; number++ {
		aside := fmt.Sprintf("%s.unusable-%d", library.indexPath(), number)
		_, err := os.Lstat(aside)
		if err == nil {
			continue
		}
		if errors.Is(err, fs.ErrNotExist) {
			err = library.files.rename(library.indexPath(), aside)
		}
		if err != nil {
			library.warn("%s could not be set aside: %v", library.indexPath(), err)
		}
		return
	}
}

// photoFiles is what the photos directory holds.
type photoFiles struct {
	// photos has the suffixes found for each photo id.
	photos map[string][]string
	// unfinished are files whose writing was cut short.
	unfinished []string
}

func (files photoFiles) complete(photoID string) bool {
	return len(files.photos[photoID]) == len(photoSuffixes)
}

// listPhotoFiles leaves out names it does not recognise, which a newer version may have written.
func (library *Library) listPhotoFiles() (photoFiles, error) {
	found := photoFiles{photos: map[string][]string{}}
	entries, err := os.ReadDir(library.photosPath())
	if err != nil {
		return found, err
	}
	for _, entry := range entries {
		if isUnfinished(entry.Name()) {
			found.unfinished = append(found.unfinished, filepath.Join(library.photosPath(), entry.Name()))
			continue
		}
		photoID, extension, _ := strings.Cut(entry.Name(), ".")
		if suffix := "." + extension; isID(photoID) && slices.Contains(photoSuffixes, suffix) {
			found.photos[photoID] = append(found.photos[photoID], suffix)
		}
	}
	return found, nil
}

// isUnfinished recognises the temporary files of atomicfile.
func isUnfinished(name string) bool {
	return strings.HasPrefix(name, ".") && strings.Contains(name, ".tmp-")
}

// dropUnusableEntries takes out of the index what cannot be shown: photos without their files, and
// entries whose ids are not ids or appear twice. It reports whether there were any. No power cut leaves
// such an entry, so one is a sign that the card has damaged something.
func (library *Library) dropUnusableEntries(stored *index, onCard photoFiles) bool {
	dropped := 0
	seen := map[string]bool{}
	unusable := func(id string) bool {
		if !isID(id) || seen[id] {
			dropped++
			return true
		}
		seen[id] = true
		return false
	}
	stored.Albums = slices.DeleteFunc(stored.Albums, func(album storedAlbum) bool { return unusable(album.ID) })
	for position := range stored.Albums {
		album := &stored.Albums[position]
		album.Photos = slices.DeleteFunc(album.Photos, func(photo storedPhoto) bool {
			if !onCard.complete(photo.ID) {
				dropped++
				return true
			}
			return unusable(photo.ID)
		})
	}
	if dropped > 0 {
		library.warn("%d entries of %s were damaged or had lost their files", dropped, library.indexPath())
	}
	return dropped > 0
}

// recoverPhotos puts every whole photo that no album holds into albums of their own, oldest first. They
// are in rotation: a display that has lost its list of albums should still show its photos.
func (library *Library) recoverPhotos(stored *index, onCard photoFiles) {
	held := stored.photoIDs()
	var recovered []storedPhoto
	for photoID := range onCard.photos {
		if held[photoID] || !onCard.complete(photoID) {
			continue
		}
		photo, err := library.examine(photoID)
		if err != nil {
			library.warn("photo %s could not be recovered: %v", photoID, err)
			continue
		}
		recovered = append(recovered, photo)
	}
	if len(recovered) == 0 {
		return
	}
	slices.SortFunc(recovered, func(a, b storedPhoto) int {
		if order := a.AddedAt.Compare(b.AddedAt); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})

	number := 1
	for photos := range slices.Chunk(recovered, MaximumPhotosPerAlbum) {
		name := recoveredAlbumName
		if number > 1 {
			name = fmt.Sprintf("%s %d", recoveredAlbumName, number)
		}
		number++
		stored.Albums = append(stored.Albums, storedAlbum{ID: newID(), Name: name, InRotation: true, Photos: photos})
	}
	library.warn("%d photos were recovered without their album", len(recovered))
}

// examine makes a photo's index entry from its files.
func (library *Library) examine(photoID string) (storedPhoto, error) {
	photo := storedPhoto{ID: photoID}
	for _, suffix := range photoSuffixes {
		info, err := os.Stat(library.photoFile(photoID, suffix))
		if err != nil {
			return photo, err
		}
		if info.Size() == 0 || (suffix == frameSuffix && info.Size() != int64(len(frame.Frame{}.Pix))) {
			return photo, fmt.Errorf("%s has %d bytes", info.Name(), info.Size())
		}
		photo.Bytes += info.Size()
		photo.AddedAt = info.ModTime().UTC().Truncate(time.Second)
	}
	return photo, nil
}

// sweep deletes what a power cut left behind: unfinished files, and photos that the index does not name.
func (library *Library) sweep(stored *index, onCard photoFiles) {
	unfinished := onCard.unfinished
	// The pattern is a constant, so Glob cannot fail
	unfinishedIndexes, _ := filepath.Glob(filepath.Join(library.directory, "."+indexName+".tmp-*"))
	for _, path := range append(unfinished, unfinishedIndexes...) {
		library.files.remove(path)
	}

	held := stored.photoIDs()
	for photoID, suffixes := range onCard.photos {
		if held[photoID] {
			continue
		}
		for _, suffix := range suffixes {
			library.files.remove(library.photoFile(photoID, suffix))
		}
	}
}

func (index *index) photoIDs() map[string]bool {
	photoIDs := map[string]bool{}
	for _, album := range index.Albums {
		for _, photo := range album.Photos {
			photoIDs[photo.ID] = true
		}
	}
	return photoIDs
}

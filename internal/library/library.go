// Package library keeps the owner's albums and photos on the card.
//
// Everything is under library/ in the app's data directory: index.json says which albums there are and
// which photos each holds, and photos/ has three files for each photo (see picture.go). A photo's files are
// written before the index names them and deleted after it has stopped naming them, so a power cut leaves
// at worst files that nothing refers to. Open clears those away.
package library

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// MaximumAlbums is how many albums there can be.
	MaximumAlbums = 50
	// MaximumPhotosPerAlbum is how many photos one album can hold.
	MaximumPhotosPerAlbum = 500
	// MaximumUploadBytes is the largest image AddPhoto takes.
	MaximumUploadBytes = 4 << 20

	maximumNameCharacters = 40

	// reservedBytes stay free, so that photos can never crowd out settings or the next update.
	reservedBytes = 200_000_000
)

// Why the library refused. Each text is a sentence for the owner. Test with errors.Is and show the
// matching error's own text: what is returned may carry a technical cause after it, for the log.
var (
	ErrAlbumNotFound = errors.New("This album no longer exists.")
	ErrPhotoNotFound = errors.New("This photo no longer exists.")
	ErrName          = errors.New("An album's name needs 1 to 40 characters.")
	ErrTooManyAlbums = errors.New("There are already 50 albums, which is the most the display keeps.")
	ErrAlbumFull     = errors.New("This album is full: it already has 500 photos.")
	ErrOrder         = errors.New("The photos in this album have changed. Open it again, then reorder them.")

	ErrNotAPhoto     = errors.New("Only JPEG and PNG photos can be added.")
	ErrDamagedPhoto  = errors.New("This photo is damaged, or saved in a way the display can't read.")
	ErrTooManyPixels = errors.New("This photo is too large: the most is 1024 pixels on a side.")
	ErrTooManyBytes  = errors.New("This photo is too large: the most is 4 MB.")

	ErrStorageFull = errors.New("The display's storage is almost full. Remove some photos to make room.")
	ErrCannotSave  = errors.New("The display couldn't save this to its storage.")
)

// Album is an album without its photos.
type Album struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	InRotation bool   `json:"in_rotation"`
	PhotoCount int    `json:"photo_count"`
	// CoverPhotoID is the first photo, nil in an empty album.
	CoverPhotoID *string `json:"cover_photo_id"`
}

// AlbumWithPhotos is an album and its photos in the owner's order.
type AlbumWithPhotos struct {
	Album
	Photos []Photo `json:"photos"`
}

// Photo is one photo of an album.
type Photo struct {
	ID      string    `json:"id"`
	AddedAt time.Time `json:"added_at"`
}

// AlbumChange is what UpdateAlbum changes. A nil field stays as it is.
type AlbumChange struct {
	Name       *string
	InRotation *bool
}

// Usage is what the photos take up on the card.
type Usage struct {
	Bytes      int64
	PhotoCount int
}

// Library is the albums and photos. Any number of goroutines may use it. Reading the albums never waits
// for a change that is being made.
type Library struct {
	directory string
	files     fileWriter
	freeBytes func() (uint64, error)
	warnings  []string
	// unusable is why nothing may be changed, nil when changes are possible.
	unusable error

	// current is what the card holds. What it points at is never modified.
	current atomic.Pointer[index]
	// changing is held while the card is written to.
	changing sync.Mutex
	// decoding lets one photo at a time be unpacked: the device has no memory for several.
	decoding sync.Mutex

	playlistChanged chan struct{}
}

// Open reads the library in the app's data directory. It always succeeds: what is damaged is set aside,
// what can be recovered is kept, and Warnings says what happened. freeBytes says how much room the app
// has left on the card; nil asks the filesystem.
func Open(dataDirectory string, freeBytes func() (uint64, error)) *Library {
	return open(dataDirectory, freeBytes, card{})
}

func open(dataDirectory string, freeBytes func() (uint64, error), files fileWriter) *Library {
	library := &Library{
		directory:       filepath.Join(dataDirectory, "library"),
		files:           files,
		freeBytes:       freeBytes,
		playlistChanged: make(chan struct{}, 1),
	}
	if freeBytes == nil {
		library.freeBytes = library.askFilesystem
	}
	library.load()
	return library
}

// Warnings lists what Open had to put right or could not do, for the log.
func (library *Library) Warnings() []string {
	return library.warnings
}

// Usage returns how many photos there are and what their files take up.
func (library *Library) Usage() Usage {
	var usage Usage
	for _, album := range library.current.Load().Albums {
		usage.PhotoCount += len(album.Photos)
		for _, photo := range album.Photos {
			usage.Bytes += photo.Bytes
		}
	}
	return usage
}

// Albums returns every album in the owner's order.
func (library *Library) Albums() []Album {
	stored := library.current.Load().Albums
	albums := make([]Album, len(stored))
	for position, album := range stored {
		albums[position] = album.summary()
	}
	return albums
}

// Album returns one album and its photos.
func (library *Library) Album(albumID string) (AlbumWithPhotos, error) {
	current := library.current.Load()
	position := current.find(albumID)
	if position < 0 {
		return AlbumWithPhotos{}, ErrAlbumNotFound
	}
	album := current.Albums[position]

	photos := make([]Photo, len(album.Photos))
	for position, photo := range album.Photos {
		photos[position] = Photo{ID: photo.ID, AddedAt: photo.AddedAt}
	}
	return AlbumWithPhotos{Album: album.summary(), Photos: photos}, nil
}

// AlbumOf returns the album that holds a photo.
func (library *Library) AlbumOf(photoID string) (Album, error) {
	for _, album := range library.current.Load().Albums {
		if album.find(photoID) >= 0 {
			return album.summary(), nil
		}
	}
	return Album{}, ErrPhotoNotFound
}

// CreateAlbum adds an empty album, in rotation, after the others.
func (library *Library) CreateAlbum(name string) (Album, error) {
	name, err := cleanName(name)
	if err != nil {
		return Album{}, err
	}

	library.changing.Lock()
	defer library.changing.Unlock()

	next := library.current.Load().clone()
	if len(next.Albums) >= MaximumAlbums {
		return Album{}, ErrTooManyAlbums
	}
	album := storedAlbum{ID: newID(), Name: name, InRotation: true}
	next.Albums = append(next.Albums, album)
	if err := library.save(next); err != nil {
		return Album{}, err
	}
	return album.summary(), nil
}

// UpdateAlbum renames an album, or takes it in or out of rotation.
func (library *Library) UpdateAlbum(albumID string, change AlbumChange) (Album, error) {
	var name string
	if change.Name != nil {
		var err error
		if name, err = cleanName(*change.Name); err != nil {
			return Album{}, err
		}
	}

	library.changing.Lock()
	defer library.changing.Unlock()

	next := library.current.Load().clone()
	position := next.find(albumID)
	if position < 0 {
		return Album{}, ErrAlbumNotFound
	}
	album := &next.Albums[position]
	if change.Name != nil {
		album.Name = name
	}
	if change.InRotation != nil {
		album.InRotation = *change.InRotation
	}
	if err := library.save(next); err != nil {
		return Album{}, err
	}
	return album.summary(), nil
}

// DeleteAlbum deletes an album and its photos.
func (library *Library) DeleteAlbum(albumID string) error {
	library.changing.Lock()
	defer library.changing.Unlock()

	next := library.current.Load().clone()
	position := next.find(albumID)
	if position < 0 {
		return ErrAlbumNotFound
	}
	photos := next.Albums[position].Photos
	next.Albums = slices.Delete(next.Albums, position, position+1)
	if err := library.save(next); err != nil {
		return err
	}
	for _, photo := range photos {
		library.deletePhotoFiles(photo.ID)
	}
	return nil
}

// AddPhoto puts a JPEG or PNG at the end of an album. It takes as long as decoding does, and photos sent
// at the same time wait for each other.
func (library *Library) AddPhoto(albumID string, content []byte) (Photo, error) {
	return library.AddPhotoContext(context.Background(), albumID, content)
}

// AddPhotoContext is AddPhoto for a photo whose sender may leave. If the context ends before the photo is
// decoded, nothing is added and the error is the context's.
func (library *Library) AddPhotoContext(ctx context.Context, albumID string, content []byte) (Photo, error) {
	// Asked again once the photo is ready, because by then the album may have been deleted or filled
	if err := library.current.Load().roomIn(albumID); err != nil {
		return Photo{}, err
	}
	if len(content) > MaximumUploadBytes {
		return Photo{}, ErrTooManyBytes
	}
	free, err := library.freeBytes()
	if err != nil {
		return Photo{}, cannotSave(err)
	}
	if free < reservedBytes {
		return Photo{}, ErrStorageFull
	}
	pictures, err := library.decode(ctx, content)
	if err != nil {
		return Photo{}, err
	}

	library.changing.Lock()
	defer library.changing.Unlock()

	next := library.current.Load().clone()
	if err := next.roomIn(albumID); err != nil {
		return Photo{}, err
	}
	if library.unusable != nil {
		return Photo{}, cannotSave(library.unusable)
	}
	photo := storedPhoto{ID: newID(), AddedAt: time.Now().UTC().Truncate(time.Second)}
	for _, file := range pictures.files() {
		if err := library.files.write(library.photoFile(photo.ID, file.suffix), file.content); err != nil {
			library.deletePhotoFiles(photo.ID)
			return Photo{}, cannotSave(err)
		}
		photo.Bytes += int64(len(file.content))
	}
	album := &next.Albums[next.find(albumID)]
	album.Photos = append(slices.Clip(album.Photos), photo)
	if err := library.save(next); err != nil {
		library.deletePhotoFiles(photo.ID)
		return Photo{}, err
	}
	return Photo{ID: photo.ID, AddedAt: photo.AddedAt}, nil
}

// RemovePhoto deletes one photo.
func (library *Library) RemovePhoto(albumID, photoID string) error {
	library.changing.Lock()
	defer library.changing.Unlock()

	next := library.current.Load().clone()
	position := next.find(albumID)
	if position < 0 {
		return ErrAlbumNotFound
	}
	album := &next.Albums[position]
	photo := album.find(photoID)
	if photo < 0 {
		return ErrPhotoNotFound
	}
	album.Photos = slices.Delete(slices.Clone(album.Photos), photo, photo+1)
	if err := library.save(next); err != nil {
		return err
	}
	library.deletePhotoFiles(photoID)
	return nil
}

// ReorderPhotos puts an album's photos in the given order, which has to name each of them once.
func (library *Library) ReorderPhotos(albumID string, photoIDs []string) (Album, error) {
	library.changing.Lock()
	defer library.changing.Unlock()

	next := library.current.Load().clone()
	position := next.find(albumID)
	if position < 0 {
		return Album{}, ErrAlbumNotFound
	}
	album := &next.Albums[position]

	remaining := make(map[string]storedPhoto, len(album.Photos))
	for _, photo := range album.Photos {
		remaining[photo.ID] = photo
	}
	if len(photoIDs) != len(remaining) {
		return Album{}, ErrOrder
	}
	album.Photos = make([]storedPhoto, len(photoIDs))
	for position, photoID := range photoIDs {
		photo, present := remaining[photoID]
		if !present {
			return Album{}, ErrOrder
		}
		delete(remaining, photoID)
		album.Photos[position] = photo
	}
	if err := library.save(next); err != nil {
		return Album{}, err
	}
	return album.summary(), nil
}

// Playlist returns the photos of every album in rotation: in album order, then photo order. The slice is
// the caller's own.
func (library *Library) Playlist() []string {
	return library.current.Load().playlist()
}

// PlaylistChanged receives after Playlist has started to answer differently. Changes that nobody has
// received yet count as one, so it serves a single receiver.
func (library *Library) PlaylistChanged() <-chan struct{} {
	return library.playlistChanged
}

// Frame reads a photo as the panel shows it. It reads from the card, so the render loop must not call it.
func (library *Library) Frame(photoID string) (*frame.Frame, error) {
	file, err := library.openPhotoFile(photoID, frameSuffix)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	picture := new(frame.Frame)
	if _, err := io.ReadFull(file, picture.Pix[:]); err != nil {
		return nil, fmt.Errorf("read %s: %w", file.Name(), err)
	}
	return picture, nil
}

// OpenImage opens a photo's JPEG of at most 512 pixels on its long side. The caller closes it.
func (library *Library) OpenImage(photoID string) (*os.File, error) {
	return library.openPhotoFile(photoID, imageSuffix)
}

// OpenThumbnail opens a photo's square JPEG thumbnail. The caller closes it.
func (library *Library) OpenThumbnail(photoID string) (*os.File, error) {
	return library.openPhotoFile(photoID, thumbnailSuffix)
}

func (library *Library) openPhotoFile(photoID, suffix string) (*os.File, error) {
	// The id may be a client's text, and this is what keeps such text out of a path
	if !isID(photoID) {
		return nil, ErrPhotoNotFound
	}
	file, err := os.Open(library.photoFile(photoID, suffix))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrPhotoNotFound
	}
	return file, err
}

func (library *Library) decode(ctx context.Context, content []byte) (pictures, error) {
	library.decoding.Lock()
	defer library.decoding.Unlock()

	limited, cancel := context.WithTimeout(ctx, decodingLimit)
	defer cancel()
	made, err := makePictures(limited, content)
	// Of a photo that was given up on, nobody knows whether it is damaged
	if err != nil && ctx.Err() != nil {
		return pictures{}, ctx.Err()
	}
	return made, err
}

// save writes the index and makes it current. The caller holds changing.
func (library *Library) save(next *index) error {
	if library.unusable != nil {
		return cannotSave(library.unusable)
	}
	if err := library.writeIndex(next); err != nil {
		return cannotSave(err)
	}
	previous := library.current.Swap(next)
	if !slices.Equal(previous.playlist(), next.playlist()) {
		select {
		case library.playlistChanged <- struct{}{}:
		default:
		}
	}
	return nil
}

func cannotSave(cause error) error {
	if errors.Is(cause, syscall.ENOSPC) || errors.Is(cause, syscall.EDQUOT) {
		return fmt.Errorf("%w (%w)", ErrStorageFull, cause)
	}
	return fmt.Errorf("%w (%w)", ErrCannotSave, cause)
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || name == "" || utf8.RuneCountInString(name) > maximumNameCharacters {
		return "", ErrName
	}
	return name, nil
}

const idBytes = 8

func newID() string {
	var random [idBytes]byte
	rand.Read(random[:])
	return hex.EncodeToString(random[:])
}

func isID(text string) bool {
	if len(text) != 2*idBytes {
		return false
	}
	for _, character := range []byte(text) {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

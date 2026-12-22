package library

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

func plentyFree() (uint64, error) { return 10_000_000_000, nil }

func openQuietly(t testing.TB, directory string) *Library {
	t.Helper()
	library := open(directory, plentyFree, card{})
	if warnings := library.Warnings(); len(warnings) != 0 {
		t.Fatalf("Open warned: %v", warnings)
	}
	return library
}

func mustCreate(t testing.TB, library *Library, name string) Album {
	t.Helper()
	album, err := library.CreateAlbum(name)
	if err != nil {
		t.Fatal(err)
	}
	return album
}

func mustAdd(t testing.TB, library *Library, albumID string) string {
	t.Helper()
	photo, err := library.AddPhoto(albumID, asPNG(t, halves(8, 8)))
	if err != nil {
		t.Fatal(err)
	}
	return photo.ID
}

func photoIDsOf(t testing.TB, library *Library, albumID string) []string {
	t.Helper()
	album, err := library.Album(albumID)
	if err != nil {
		t.Fatal(err)
	}
	photoIDs := []string{}
	for _, photo := range album.Photos {
		photoIDs = append(photoIDs, photo.ID)
	}
	return photoIDs
}

// checkConsistent verifies that the card holds exactly the files of the library's photos, and that
// each can be shown.
func checkConsistent(t testing.TB, library *Library) {
	t.Helper()
	expected := []string{}
	for _, album := range library.Albums() {
		for _, photoID := range photoIDsOf(t, library, album.ID) {
			for _, suffix := range photoSuffixes {
				expected = append(expected, photoID+suffix)
			}
			if _, err := library.Frame(photoID); err != nil {
				t.Errorf("a photo of the library cannot be shown: %v", err)
			}
		}
	}
	entries, err := os.ReadDir(library.photosPath())
	if err != nil {
		t.Fatal(err)
	}
	present, bytes := []string{}, int64(0)
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		present = append(present, entry.Name())
		bytes += info.Size()
	}
	slices.Sort(expected)
	slices.Sort(present)
	if !slices.Equal(expected, present) {
		t.Errorf("the card holds %v, want exactly %v", present, expected)
	}
	want := Usage{Bytes: bytes, PhotoCount: len(expected) / len(photoSuffixes)}
	if got := library.Usage(); got != want {
		t.Errorf("usage = %+v, want %+v", got, want)
	}
	if left, _ := filepath.Glob(filepath.Join(library.directory, ".*")); len(left) != 0 {
		t.Errorf("unfinished files were left: %v", left)
	}
}

// contents is everything a reader can see, for comparing two libraries.
func contents(t testing.TB, library *Library) string {
	t.Helper()
	albums := []AlbumWithPhotos{}
	for _, summary := range library.Albums() {
		album, err := library.Album(summary.ID)
		if err != nil {
			t.Fatal(err)
		}
		albums = append(albums, album)
	}
	text, err := json.Marshal(albums)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func TestANewLibraryIsEmpty(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	if len(library.Albums()) != 0 || len(library.Playlist()) != 0 || library.Usage() != (Usage{}) {
		t.Fatalf("a new library holds %s", contents(t, library))
	}
}

func TestEverythingIsThereAfterARestart(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	summer, winter := mustCreate(t, library, "  Summer "), mustCreate(t, library, "Winter")
	first, second := mustAdd(t, library, summer.ID), mustAdd(t, library, summer.ID)
	mustAdd(t, library, winter.ID)
	if _, err := library.ReorderPhotos(summer.ID, []string{second, first}); err != nil {
		t.Fatal(err)
	}
	name, inRotation := "Snow", false
	if _, err := library.UpdateAlbum(winter.ID, AlbumChange{Name: &name, InRotation: &inRotation}); err != nil {
		t.Fatal(err)
	}

	reopened := openQuietly(t, directory)

	if got, want := contents(t, reopened), contents(t, library); got != want {
		t.Fatalf("after a restart the library is\n%s\nwant\n%s", got, want)
	}
	albums := reopened.Albums()
	want := []Album{
		{ID: summer.ID, Name: "Summer", InRotation: true, PhotoCount: 2, CoverPhotoID: &second},
		{ID: winter.ID, Name: "Snow", PhotoCount: 1, CoverPhotoID: albums[1].CoverPhotoID},
	}
	if !reflect.DeepEqual(albums, want) {
		t.Fatalf("albums = %+v, want %+v", albums, want)
	}
	if got := reopened.Playlist(); !slices.Equal(got, []string{second, first}) {
		t.Fatalf("playlist = %v, want the album in rotation in its new order", got)
	}
	checkConsistent(t, reopened)
}

func TestAlbumsAnswerInTheShapeOfTheAPI(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	album := mustCreate(t, library, "Summer")

	want := fmt.Sprintf(`[{"id":%q,"name":"Summer","in_rotation":true,"photo_count":0,"cover_photo_id":null,"photos":[]}]`, album.ID)
	if got := contents(t, library); got != want {
		t.Fatalf("an empty album is\n%s\nwant\n%s", got, want)
	}
	photoID := mustAdd(t, library, album.ID)
	withPhoto, _ := library.Album(album.ID)
	want = fmt.Sprintf(`[{"id":%q,"name":"Summer","in_rotation":true,"photo_count":1,"cover_photo_id":%q,"photos":[{"id":%q,"added_at":%q}]}]`,
		album.ID, photoID, photoID, withPhoto.Photos[0].AddedAt.Format(time.RFC3339))
	if got := contents(t, library); got != want {
		t.Fatalf("an album is\n%s\nwant\n%s", got, want)
	}
}

func TestAnAlbumsNameHasOneToFortyCharacters(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	album := mustCreate(t, library, "Summer")

	for _, name := range []string{"", "   ", strings.Repeat("a", 41), "bad \xff text"} {
		if _, err := library.CreateAlbum(name); !errors.Is(err, ErrName) {
			t.Errorf("creating %q: error = %v, want ErrName", name, err)
		}
		if _, err := library.UpdateAlbum(album.ID, AlbumChange{Name: &name}); !errors.Is(err, ErrName) {
			t.Errorf("renaming to %q: error = %v, want ErrName", name, err)
		}
	}
	for _, name := range []string{"a", strings.Repeat("é", 40), " " + strings.Repeat("a", 40) + " "} {
		if _, err := library.CreateAlbum(name); err != nil {
			t.Errorf("creating %q: %v", name, err)
		}
	}
}

func TestThereAreAtMostFiftyAlbums(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	for number := range MaximumAlbums {
		mustCreate(t, library, fmt.Sprint(number))
	}
	if _, err := library.CreateAlbum("one more"); !errors.Is(err, ErrTooManyAlbums) {
		t.Fatalf("error = %v, want ErrTooManyAlbums", err)
	}
}

func TestAnAlbumHoldsAtMostFiveHundredPhotos(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	album := mustCreate(t, library, "Summer")
	mustAdd(t, library, album.ID)

	// The rest only have to be counted
	filled := library.current.Load().clone()
	for len(filled.Albums[0].Photos) < MaximumPhotosPerAlbum-1 {
		filled.Albums[0].Photos = append(filled.Albums[0].Photos, storedPhoto{ID: newID()})
	}
	library.current.Store(filled)

	mustAdd(t, library, album.ID)
	if _, err := library.AddPhoto(album.ID, asPNG(t, halves(8, 8))); !errors.Is(err, ErrAlbumFull) {
		t.Fatalf("error = %v, want ErrAlbumFull", err)
	}
}

func TestARefusedPhotoLeavesNothingBehind(t *testing.T) {
	valid := asPNG(t, halves(8, 8))
	directory := t.TempDir()
	library := openQuietly(t, directory)
	album := mustCreate(t, library, "Summer")
	mustAdd(t, library, album.ID)
	before := contents(t, library)

	free := uint64(reservedBytes)
	var freeError error
	library.freeBytes = func() (uint64, error) { return free, freeError }

	for name, test := range map[string]struct {
		albumID   string
		content   []byte
		free      uint64
		freeError error
		want      error
	}{
		"no such album":        {newID(), valid, reservedBytes, nil, ErrAlbumNotFound},
		"not a photo":          {album.ID, []byte("hello"), reservedBytes, nil, ErrNotAPhoto},
		"over 4 MB":            {album.ID, make([]byte, MaximumUploadBytes+1), reservedBytes, nil, ErrTooManyBytes},
		"a card nearly full":   {album.ID, valid, reservedBytes - 1, nil, ErrStorageFull},
		"a card that is lost":  {album.ID, valid, 0, errors.New("I/O error"), ErrCannotSave},
		"more than 1024 sides": {album.ID, asPNG(t, image.NewGray(image.Rect(0, 0, 1025, 1))), reservedBytes, nil, ErrTooManyPixels},
	} {
		t.Run(name, func(t *testing.T) {
			free, freeError = test.free, test.freeError
			if _, err := library.AddPhoto(test.albumID, test.content); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if got := contents(t, library); got != before {
				t.Fatalf("the library changed to %s", got)
			}
			checkConsistent(t, library)
		})
	}

	free, freeError = reservedBytes, nil
	if _, err := library.AddPhoto(album.ID, valid); err != nil {
		t.Fatalf("with exactly the reserve free: %v", err)
	}
}

// withFormat makes the library accept one more kind of photo until the test ends.
func withFormat(t *testing.T, added format) {
	known := formats
	formats = append(slices.Clone(known), added)
	t.Cleanup(func() { formats = known })
}

func TestAPhotoThatTakesTooLongToUnpackIsGivenUp(t *testing.T) {
	const signature = "SLOW"
	withFormat(t, format{
		signature:  signature,
		readConfig: func(io.Reader) (image.Config, error) { return image.Config{Width: 8, Height: 8}, nil },
		decode: func(source io.Reader) (image.Image, error) {
			for {
				time.Sleep(time.Second)
				if _, err := source.Read(make([]byte, 1)); err == io.EOF {
					return halves(8, 8), nil
				} else if err != nil {
					return nil, err
				}
			}
		},
		countScans: func([]byte) int { return 1 },
	})
	slow := []byte(signature + strings.Repeat(".", 120))

	synctest.Test(t, func(t *testing.T) {
		library := openQuietly(t, t.TempDir())
		album := mustCreate(t, library, "Summer")

		started := time.Now()
		if _, err := library.AddPhoto(album.ID, slow); !errors.Is(err, ErrDamagedPhoto) {
			t.Errorf("error = %v, want %v", err, ErrDamagedPhoto)
		}
		if took := time.Since(started); took > decodingLimit+time.Second {
			t.Errorf("the photo was given up after %v, want %v", took, decodingLimit)
		}

		// The sender leaves after three seconds
		ctx, leave := context.WithTimeout(t.Context(), 3*time.Second)
		defer leave()
		started = time.Now()
		if _, err := library.AddPhotoContext(ctx, album.ID, slow); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want the context's", err)
		}
		if took := time.Since(started); took > 4*time.Second {
			t.Errorf("the photo of a sender that left was unpacked for %v", took)
		}
		if got := library.Usage().PhotoCount; got != 0 {
			t.Errorf("%d photos were added", got)
		}
		mustAdd(t, library, album.ID)
	})
}

func TestTheFilesystemSaysHowMuchIsFree(t *testing.T) {
	library := Open(t.TempDir(), nil)
	free, err := library.freeBytes()
	if err != nil || free == 0 {
		t.Fatalf("free = %d, %v", free, err)
	}
}

func TestUnknownAlbumsAndPhotosAreNotFound(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	album, other := mustCreate(t, library, "Summer"), mustCreate(t, library, "Winter")
	photoID := mustAdd(t, library, album.ID)

	// A file that a path made from one of the names below would reach
	if err := os.WriteFile(filepath.Join(library.directory, "secret.jpg"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{
		"", newID(), "../secret", "..%2fsecret", "/etc/passwd", strings.ToUpper(photoID) + "x", photoID[:15],
		photoID + "0", "ABCDEF0123456789", photoID[:15] + "/", photoID[:15] + "\x00", "................",
	} {
		_, albumError := library.Album(id)
		_, updateError := library.UpdateAlbum(id, AlbumChange{})
		_, addError := library.AddPhoto(id, asPNG(t, halves(8, 8)))
		_, reorderError := library.ReorderPhotos(id, nil)
		for _, err := range []error{albumError, updateError, addError, reorderError, library.DeleteAlbum(id)} {
			if !errors.Is(err, ErrAlbumNotFound) {
				t.Errorf("album %q: error = %v, want ErrAlbumNotFound", id, err)
			}
		}
		_, frameError := library.Frame(id)
		_, imageError := library.OpenImage(id)
		_, thumbnailError := library.OpenThumbnail(id)
		_, albumOfError := library.AlbumOf(id)
		for _, err := range []error{
			frameError, imageError, thumbnailError, albumOfError, library.RemovePhoto(album.ID, id),
		} {
			if !errors.Is(err, ErrPhotoNotFound) {
				t.Errorf("photo %q: error = %v, want ErrPhotoNotFound", id, err)
			}
		}
	}
	if err := library.RemovePhoto(other.ID, photoID); !errors.Is(err, ErrPhotoNotFound) {
		t.Errorf("removing a photo from an album that does not hold it: error = %v", err)
	}
}

func TestDeletingTakesTheFilesToo(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	summer, winter := mustCreate(t, library, "Summer"), mustCreate(t, library, "Winter")
	removed, kept := mustAdd(t, library, summer.ID), mustAdd(t, library, summer.ID)
	mustAdd(t, library, winter.ID)

	if err := library.RemovePhoto(summer.ID, removed); err != nil {
		t.Fatal(err)
	}
	if err := library.DeleteAlbum(winter.ID); err != nil {
		t.Fatal(err)
	}
	if got := library.Playlist(); !slices.Equal(got, []string{kept}) {
		t.Fatalf("playlist = %v, want only %s", got, kept)
	}
	if _, err := library.Frame(removed); !errors.Is(err, ErrPhotoNotFound) {
		t.Fatalf("the frame of a removed photo: error = %v", err)
	}
	checkConsistent(t, library)
}

func TestAnOrderNamesEachPhotoOnce(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	album := mustCreate(t, library, "Summer")
	a, b, c := mustAdd(t, library, album.ID), mustAdd(t, library, album.ID), mustAdd(t, library, album.ID)

	for name, order := range map[string][]string{
		"one missing":  {a, b},
		"one twice":    {a, b, b},
		"one unknown":  {a, b, newID()},
		"one too many": {a, b, c, c},
		"nothing":      nil,
		"not an id":    {a, b, "../c"},
		"one more":     {a, b, c, newID()},
	} {
		if _, err := library.ReorderPhotos(album.ID, order); !errors.Is(err, ErrOrder) {
			t.Errorf("%s: error = %v, want ErrOrder", name, err)
		}
	}
	if got := photoIDsOf(t, library, album.ID); !slices.Equal(got, []string{a, b, c}) {
		t.Fatalf("a refused order changed the album to %v", got)
	}
	if _, err := library.ReorderPhotos(album.ID, []string{c, a, b}); err != nil {
		t.Fatal(err)
	}
	if got := photoIDsOf(t, library, album.ID); !slices.Equal(got, []string{c, a, b}) {
		t.Fatalf("order = %v, want c a b", got)
	}
}

func TestAPhotoKnowsItsAlbum(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	mustCreate(t, library, "Summer")
	winter := mustCreate(t, library, "Winter")
	photoID := mustAdd(t, library, winter.ID)

	album, err := library.AlbumOf(photoID)
	if err != nil || album.ID != winter.ID || album.Name != "Winter" {
		t.Fatalf("album = %+v, %v; want Winter", album, err)
	}
}

func TestThePlaylistSaysWhenItChanges(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	changed := func() bool {
		select {
		case <-library.PlaylistChanged():
			return true
		default:
			return false
		}
	}
	expect := func(what string, want bool) {
		t.Helper()
		if got := changed(); got != want {
			t.Errorf("%s: told of a change = %v, want %v", what, got, want)
		}
	}
	setRotation := func(albumID string, inRotation bool) {
		t.Helper()
		if _, err := library.UpdateAlbum(albumID, AlbumChange{InRotation: &inRotation}); err != nil {
			t.Fatal(err)
		}
	}

	album := mustCreate(t, library, "Summer")
	expect("an empty album", false)
	first := mustAdd(t, library, album.ID)
	expect("a photo in rotation", true)
	second := mustAdd(t, library, album.ID)
	snapshot := library.Playlist()
	if _, err := library.ReorderPhotos(album.ID, []string{second, first}); err != nil {
		t.Fatal(err)
	}
	expect("two changes", true)
	expect("nothing since", false)
	if !slices.Equal(snapshot, []string{first, second}) {
		t.Errorf("a playlist handed out earlier changed to %v", snapshot)
	}

	name := "Winter"
	if _, err := library.UpdateAlbum(album.ID, AlbumChange{Name: &name}); err != nil {
		t.Fatal(err)
	}
	expect("a new name", false)
	setRotation(album.ID, false)
	expect("out of rotation", true)
	mustAdd(t, library, album.ID)
	expect("a photo out of rotation", false)
	setRotation(album.ID, true)
	expect("back in rotation", true)
	if err := library.DeleteAlbum(album.ID); err != nil {
		t.Fatal(err)
	}
	expect("the album deleted", true)
}

// failing is a card on which the write number failAt fails.
type failing struct {
	card
	writes, failAt int
	cause          error
}

func (files *failing) write(path string, content []byte) error {
	files.writes++
	if files.writes == files.failAt {
		return fmt.Errorf("write %s: %w", path, files.cause)
	}
	return files.card.write(path, content)
}

func TestAFailedWriteChangesNothing(t *testing.T) {
	for _, test := range []struct{ cause, want error }{
		{syscall.ENOSPC, ErrStorageFull},
		{syscall.EDQUOT, ErrStorageFull},
		{syscall.EROFS, ErrCannotSave},
		{syscall.EIO, ErrCannotSave},
	} {
		library := openQuietly(t, t.TempDir())
		album := mustCreate(t, library, "Summer")
		photoID := mustAdd(t, library, album.ID)
		before := contents(t, library)

		expectUnchanged := func(what string, err error) {
			t.Helper()
			if !errors.Is(err, test.want) || !errors.Is(err, test.cause) {
				t.Errorf("%s: error = %v, want %v because of %v", what, err, test.want, test.cause)
			}
			if got := contents(t, library); got != before {
				t.Errorf("%s: the library changed to %s", what, got)
			}
			checkConsistent(t, library)
		}

		for failAt := 1; failAt <= 4; failAt++ {
			library.files = &failing{failAt: failAt, cause: test.cause}
			_, err := library.AddPhoto(album.ID, asPNG(t, halves(8, 8)))
			expectUnchanged(fmt.Sprintf("adding a photo, write %d", failAt), err)
		}
		failNext := func() { library.files = &failing{failAt: 1, cause: test.cause} }
		failNext()
		_, err := library.CreateAlbum("Winter")
		expectUnchanged("creating an album", err)
		failNext()
		_, err = library.UpdateAlbum(album.ID, AlbumChange{InRotation: new(bool)})
		expectUnchanged("updating an album", err)
		failNext()
		expectUnchanged("removing a photo", library.RemovePhoto(album.ID, photoID))
		failNext()
		expectUnchanged("deleting an album", library.DeleteAlbum(album.ID))
	}
}

func TestWithoutADataDirectoryTheLibraryIsEmptyAndSavesNothing(t *testing.T) {
	// A file where the directory should be: unlike permissions, that stops root as well
	directory := filepath.Join(t.TempDir(), "data")
	if err := os.WriteFile(directory, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	library := Open(directory, nil)

	if len(library.Warnings()) == 0 {
		t.Error("Open did not warn")
	}
	if len(library.Albums()) != 0 {
		t.Error("the library is not empty")
	}
	if _, err := library.CreateAlbum("Summer"); !errors.Is(err, ErrCannotSave) {
		t.Errorf("error = %v, want ErrCannotSave", err)
	}
}

func TestSeveralPhonesAtOnce(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	shared := mustCreate(t, library, "Shared")

	var phones, readers sync.WaitGroup
	finished := make(chan struct{})
	for range 3 {
		readers.Go(func() {
			for {
				select {
				case <-finished:
					return
				default:
				}
				for _, album := range library.Albums() {
					// The album may be gone by now, but what is there has to agree with itself
					details, err := library.Album(album.ID)
					if err == nil && details.PhotoCount != len(details.Photos) {
						t.Errorf("an album counts %d photos and lists %d", details.PhotoCount, len(details.Photos))
					}
				}
				for _, photoID := range library.Playlist() {
					if _, err := library.Frame(photoID); err != nil && !errors.Is(err, ErrPhotoNotFound) {
						t.Error(err)
					}
				}
				library.Usage()
			}
		})
	}
	content := asPNG(t, halves(8, 8))
	for number := range 6 {
		phones.Go(func() {
			own, err := library.CreateAlbum(fmt.Sprint(number))
			if err != nil {
				t.Error(err)
				return
			}
			for range 10 {
				if _, err := library.AddPhoto(shared.ID, content); err != nil {
					t.Error(err)
				}
				photo, err := library.AddPhoto(own.ID, content)
				if err != nil {
					t.Error(err)
				}
				if err := library.RemovePhoto(own.ID, photo.ID); err != nil {
					t.Error(err)
				}
			}
			if number%2 == 0 {
				if err := library.DeleteAlbum(own.ID); err != nil {
					t.Error(err)
				}
			}
		})
	}
	phones.Wait()
	close(finished)
	readers.Wait()

	if got := library.Usage().PhotoCount; got != 60 {
		t.Errorf("%d photos, want the 60 that were added to the shared album", got)
	}
	if got := len(library.Albums()); got != 4 {
		t.Errorf("%d albums, want 4", got)
	}
	checkConsistent(t, library)
	if got, want := contents(t, openQuietly(t, directory)), contents(t, library); got != want {
		t.Errorf("after a restart the library is\n%s\nwant\n%s", got, want)
	}
}

func TestReadingDoesNotWaitForAnUpload(t *testing.T) {
	library := openQuietly(t, t.TempDir())
	album := mustCreate(t, library, "Summer")
	photoID := mustAdd(t, library, album.ID)

	// As if one upload were being decoded and another written
	library.decoding.Lock()
	library.changing.Lock()
	read := make(chan struct{})
	go func() {
		defer close(read)
		library.Albums()
		library.Album(album.ID)
		library.AlbumOf(photoID)
		library.Playlist()
		library.Usage()
		library.Frame(photoID)
	}()
	select {
	case <-read:
	case <-time.After(10 * time.Second):
		t.Fatal("reading waited for a change")
	}
}

func BenchmarkAddPhoto(b *testing.B) {
	content := asJPEG(b, realistic(512, 384))
	library := openQuietly(b, b.TempDir())
	album := mustCreate(b, library, "Summer")
	b.ReportAllocs()
	for b.Loop() {
		photo, err := library.AddPhoto(album.ID, content)
		if err != nil {
			b.Fatal(err)
		}
		if err := library.RemovePhoto(album.ID, photo.ID); err != nil {
			b.Fatal(err)
		}
	}
}

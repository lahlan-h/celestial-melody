package library

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// realistic has soft shapes and fine grain, so that it compresses about as a photo does.
func realistic(width, height int) *image.NRGBA {
	return painted(width, height, func(x, y int) color.Color {
		grain := float64((x*7919+y*104729)%23) - 11
		level := func(phase float64) uint8 {
			wave := math.Sin(float64(x)/37+phase) + math.Cos(float64(y)/29-phase)
			return uint8(min(max(128+50*wave+grain, 0), 255))
		}
		return color.NRGBA{level(0), level(1), level(2), 255}
	})
}

// powerCut is what the file operations of a crash test panic with, so that a change stops dead between
// two operations exactly as it would when the power goes.
type powerCut struct{}

// cutCard carries out the first `completed` operations and cuts the power in place of the next. With torn
// set, a cut that falls on a write leaves what a cut in the middle of one leaves: half the content in a
// temporary file beside the old one.
type cutCard struct {
	card
	completed  int
	torn       bool
	carriedOut int
}

func (files *cutCard) step(path string, content []byte) {
	if files.carriedOut < files.completed {
		files.carriedOut++
		return
	}
	if files.torn && content != nil {
		half := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp-123456")
		if err := os.WriteFile(half, content[:len(content)/2], 0o600); err != nil {
			panic(err)
		}
	}
	panic(powerCut{})
}

func (files *cutCard) write(path string, content []byte) error {
	files.step(path, content)
	return files.card.write(path, content)
}

func (files *cutCard) rename(from, to string) error {
	files.step(from, nil)
	return files.card.rename(from, to)
}

func (files *cutCard) remove(path string) error {
	files.step(path, nil)
	return files.card.remove(path)
}

// survivesPowerCuts runs a change again and again, each time with the power cut one operation later,
// until it completes. check looks at the library that the next start opens.
func survivesPowerCuts(
	t *testing.T, prepare func(directory string), change func(directory string, files fileWriter),
	check func(t *testing.T, library *Library),
) {
	t.Helper()
	for _, torn := range []bool{false, true} {
		for completed := 0; ; completed++ {
			directory := t.TempDir()
			prepare(directory)
			cut := func() (cut bool) {
				defer func() {
					if recovered := recover(); recovered != nil {
						if _, isCut := recovered.(powerCut); !isCut {
							panic(recovered)
						}
						cut = true
					}
				}()
				change(directory, &cutCard{completed: completed, torn: torn})
				return false
			}()

			t.Run(fmt.Sprintf("after %d operations, torn %v", completed, torn), func(t *testing.T) {
				check(t, open(directory, plentyFree, card{}))
				again := openQuietly(t, directory)
				checkConsistent(t, again)
				check(t, again)
			})
			if !cut {
				if completed == 0 {
					t.Fatal("the change touched no file")
				}
				break
			}
		}
	}
}

func TestAPowerCutLeavesTheLibraryBeforeOrAfterAChange(t *testing.T) {
	content := asPNG(t, halves(8, 8))
	// Two albums, "Summer" with two photos and "Winter" with one
	template := t.TempDir()
	original := openQuietly(t, template)
	summer, winter := mustCreate(t, original, "Summer"), mustCreate(t, original, "Winter")
	first, second := mustAdd(t, original, summer.ID), mustAdd(t, original, summer.ID)
	mustAdd(t, original, winter.ID)
	name := "Snow"

	for _, test := range []struct {
		name   string
		change func(library *Library) error
		// after recognises the library in which the change has been made
		after func(library *Library) bool
	}{
		{
			"create an album",
			func(library *Library) error { _, err := library.CreateAlbum("New"); return err },
			func(library *Library) bool { return len(library.Albums()) == 3 },
		},
		{
			"rename an album",
			func(library *Library) error {
				_, err := library.UpdateAlbum(winter.ID, AlbumChange{Name: &name})
				return err
			},
			func(library *Library) bool { return library.Albums()[1].Name == name },
		},
		{
			"delete an album",
			func(library *Library) error { return library.DeleteAlbum(summer.ID) },
			func(library *Library) bool { return len(library.Albums()) == 1 && library.Usage().PhotoCount == 1 },
		},
		{
			"add a photo",
			func(library *Library) error { _, err := library.AddPhoto(summer.ID, content); return err },
			func(library *Library) bool { return library.Albums()[0].PhotoCount == 3 },
		},
		{
			"remove a photo",
			func(library *Library) error { return library.RemovePhoto(summer.ID, first) },
			func(library *Library) bool { return *library.Albums()[0].CoverPhotoID == second },
		},
		{
			"reorder photos",
			func(library *Library) error {
				_, err := library.ReorderPhotos(summer.ID, []string{second, first})
				return err
			},
			func(library *Library) bool { return *library.Albums()[0].CoverPhotoID == second },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := contents(t, original)
			survivesPowerCuts(t,
				func(directory string) {
					if err := os.CopyFS(directory, os.DirFS(template)); err != nil {
						t.Fatal(err)
					}
				},
				func(directory string, files fileWriter) {
					if err := test.change(open(directory, plentyFree, files)); err != nil {
						t.Fatal(err)
					}
				},
				func(t *testing.T, library *Library) {
					if len(library.Warnings()) != 0 {
						t.Errorf("a power cut looked like damage: %v", library.Warnings())
					}
					if contents(t, library) != before && !test.after(library) {
						t.Errorf("the library is neither as before nor as after: %s", contents(t, library))
					}
				})
		})
	}
}

func TestAPowerCutDuringARecoveryLosesNoPhoto(t *testing.T) {
	template := t.TempDir()
	original := openQuietly(t, template)
	album := mustCreate(t, original, "Summer")
	photoIDs := []string{mustAdd(t, original, album.ID), mustAdd(t, original, album.ID)}
	slices.Sort(photoIDs)

	survivesPowerCuts(t,
		func(directory string) {
			if err := os.CopyFS(directory, os.DirFS(template)); err != nil {
				t.Fatal(err)
			}
			writeIndexFile(t, directory, []byte(`{"version":1,"albums":[{`))
			leftOver := filepath.Join(directory, "library", photosDirectory, newID()+imageSuffix)
			if err := os.WriteFile(leftOver, []byte("half a photo"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		func(directory string, files fileWriter) { open(directory, plentyFree, files) },
		func(t *testing.T, library *Library) {
			if got := slices.Sorted(slices.Values(library.Playlist())); !slices.Equal(got, photoIDs) {
				t.Errorf("photos = %v, want %v", got, photoIDs)
			}
		})
}

func writeIndexFile(t testing.TB, directory string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, "library", indexName), content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readIndexText(t testing.TB, directory string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(directory, "library", indexName))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestAnUnusableIndexIsSetAsideAndThePhotosAreRecovered(t *testing.T) {
	for name, content := range map[string]string{
		"empty":                    "",
		"cut short":                `{"version":1,"albums":[{"id":"0123`,
		"not an object":            `[1,2,3]`,
		"zeros":                    strings.Repeat("\x00", 4096),
		"wrong kinds of value":     `{"version":1,"albums":"none"}`,
		"without a version":        `{"albums":[]}`,
		"written by a newer app":   `{"version":2,"albums":{"by_name":{}}}`,
		"larger than it ever gets": strings.Repeat(" ", maximumIndexBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			library := openQuietly(t, directory)
			album := mustCreate(t, library, "Summer")
			mustAdd(t, library, album.ID)
			mustAdd(t, library, album.ID)
			usage := library.Usage()
			writeIndexFile(t, directory, []byte(content))

			recovered := open(directory, plentyFree, card{})

			if len(recovered.Warnings()) == 0 {
				t.Error("Open did not warn")
			}
			albums := recovered.Albums()
			if len(albums) != 1 || albums[0].Name != recoveredAlbumName || !albums[0].InRotation {
				t.Fatalf("albums = %+v, want one of recovered photos, in rotation", albums)
			}
			if recovered.Usage() != usage {
				t.Errorf("usage = %+v, want %+v", recovered.Usage(), usage)
			}
			aside, err := os.ReadFile(filepath.Join(directory, "library", indexName+".unusable-1"))
			if err != nil || string(aside) != content {
				t.Errorf("the unusable index was not kept as it was: %v", err)
			}
			mustAdd(t, recovered, albums[0].ID)
			if got, want := contents(t, openQuietly(t, directory)), contents(t, recovered); got != want {
				t.Errorf("after a restart the library is\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestAMissingIndexIsMadeAgainFromThePhotos(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	photoID := mustAdd(t, library, mustCreate(t, library, "Summer").ID)
	if err := os.Remove(library.indexPath()); err != nil {
		t.Fatal(err)
	}

	recovered := open(directory, plentyFree, card{})
	if got := recovered.Playlist(); !slices.Equal(got, []string{photoID}) {
		t.Fatalf("playlist = %v, want %s", got, photoID)
	}
	checkConsistent(t, recovered)
}

func TestManyRecoveredPhotosFillSeveralAlbums(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	made := mustMake(t, asPNG(t, halves(8, 8)))
	for range MaximumPhotosPerAlbum + 1 {
		photoID := newID()
		for _, file := range made.files() {
			if err := os.WriteFile(library.photoFile(photoID, file.suffix), file.content, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	albums := open(directory, plentyFree, card{}).Albums()
	if len(albums) != 2 || albums[0].PhotoCount != 500 || albums[1].PhotoCount != 1 ||
		albums[1].Name != "Recovered photos 2" {
		t.Fatalf("albums = %+v, want one of 500 and one of 1", albums)
	}
}

func TestDamagedEntriesAreDroppedAndTheRestIsKept(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	summer, winter := mustCreate(t, library, "Summer"), mustCreate(t, library, "Winter")
	kept, misnamed, lost := mustAdd(t, library, summer.ID), mustAdd(t, library, summer.ID), mustAdd(t, library, summer.ID)
	inWinter := mustAdd(t, library, winter.ID)

	// One id is no id any more, one photo has lost a file, and one album repeats a photo of the other
	text := strings.Replace(readIndexText(t, directory), misnamed, "../../etc/passwd", 1)
	text = strings.Replace(text, inWinter, kept, 1)
	writeIndexFile(t, directory, []byte(text))
	if err := os.Remove(library.photoFile(lost, frameSuffix)); err != nil {
		t.Fatal(err)
	}

	repaired := open(directory, plentyFree, card{})

	albums := repaired.Albums()
	if len(albums) != 3 || albums[0].Name != "Summer" || albums[1].Name != "Winter" {
		t.Fatalf("albums = %+v, want Summer, Winter and the recovered photos", albums)
	}
	if got := photoIDsOf(t, repaired, summer.ID); !slices.Equal(got, []string{kept}) {
		t.Errorf("Summer holds %v, want %s", got, kept)
	}
	recovered := map[string]bool{}
	for _, photoID := range photoIDsOf(t, repaired, albums[2].ID) {
		recovered[photoID] = true
	}
	if want := map[string]bool{misnamed: true, inWinter: true}; !maps.Equal(recovered, want) {
		t.Errorf("recovered %v, want %v", recovered, want)
	}
	checkConsistent(t, repaired)
	openQuietly(t, directory)
}

func TestWhatANewerVersionAddedIsKept(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	album := mustCreate(t, library, "Summer")
	photoID := mustAdd(t, library, album.ID)

	text := readIndexText(t, directory)
	text = strings.Replace(text, `{"version"`, `{"sorted_by":"date","version"`, 1)
	text = strings.Replace(text, `{"id":"`+album.ID, `{"colour":{"r":1},"id":"`+album.ID, 1)
	text = strings.Replace(text, `{"id":"`+photoID, `{"caption":"The beach","id":"`+photoID, 1)
	writeIndexFile(t, directory, []byte(text))
	unknownFile := filepath.Join(library.photosPath(), photoID+".caption.png")
	if err := os.WriteFile(unknownFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	mustAdd(t, openQuietly(t, directory), album.ID)

	var saved struct {
		SortedBy string `json:"sorted_by"`
		Albums   []struct {
			Colour map[string]int `json:"colour"`
			Photos []struct {
				Caption string `json:"caption"`
			} `json:"photos"`
		} `json:"albums"`
	}
	if err := json.Unmarshal([]byte(readIndexText(t, directory)), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.SortedBy != "date" || saved.Albums[0].Colour["r"] != 1 || saved.Albums[0].Photos[0].Caption != "The beach" {
		t.Errorf("the unknown fields were lost: %+v", saved)
	}
	if _, err := os.Stat(unknownFile); err != nil {
		t.Errorf("the unknown file was deleted: %v", err)
	}
}

func TestNothingIsDeletedWhenThePhotosCannotBeListed(t *testing.T) {
	directory := t.TempDir()
	library := openQuietly(t, directory)
	mustCreate(t, library, "Summer")
	index := readIndexText(t, directory)

	// A file in place of the directory cannot be listed, whoever asks
	if err := os.Remove(library.photosPath()); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(library.photosPath(), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	reopened := open(directory, plentyFree, card{})

	if _, err := reopened.CreateAlbum("Winter"); err == nil {
		t.Error("a change was accepted")
	}
	if len(reopened.Albums()) != 1 || readIndexText(t, directory) != index {
		t.Error("the albums were not left as they were")
	}
}

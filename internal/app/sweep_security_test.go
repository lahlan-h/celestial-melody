package app

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/books"
)

// The settings are not written again when nothing about them changes, for that would only wear the SD card.
func TestAChangeThatChangesNothingDoesNotWriteTheBooksAgain(t *testing.T) {
	directory := t.TempDir()
	r := startAppIn(t, directory, false, clockIsSet)
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	book := r.addBook(`{"title":"Emma","author":"Jane Austen","first_published":1815,"state":"planned"}`)
	r.change(http.MethodPut, "/api/books/target", `{"target":24}`)
	for _, same := range [][3]string{
		{http.MethodPatch, "/api/books/" + book.ID, `{}`},
		{http.MethodPatch, "/api/books/" + book.ID, `{"details":{"title":"Emma","author":"Jane Austen","first_published":1815}}`},
		{http.MethodPut, "/api/books/target", `{"target":24}`},
	} {
		before, _ := os.Stat(filepath.Join(directory, books.FileName))
		if code, body := r.change(same[0], same[1], same[2]); code != http.StatusOK {
			t.Fatalf("%s %s answered %d: %v", same[0], same[1], code, body)
		}
		if after, _ := os.Stat(filepath.Join(directory, books.FileName)); !os.SameFile(before, after) {
			t.Errorf("%s %s with %s wrote the whole file again", same[0], same[1], same[2])
		}
	}
}

// A body that forgets the target is a mistake, and not the wish for none, which is written as null.
func TestATargetThatIsNotNamedIsNotTakenAway(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	r.change(http.MethodPut, "/api/books/target", `{"target":24}`)
	code, _ := r.change(http.MethodPut, "/api/books/target", `{}`)
	if view := r.books(); view.Target == nil {
		t.Errorf("an empty request answered %d and took the target away", code)
	}
}

// An image on any website can send a GET to the display from a browser at home.
func TestAnotherWebsiteCannotMakeTheDisplaySearchNorManyPhonesAtOnce(t *testing.T) {
	var now, most, asked atomic.Int32
	r := startConfigured(t, Config{DataDirectory: t.TempDir(), Transport: roundTripper(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host != "openlibrary.org" {
			return noInternet(request)
		}
		asked.Add(1)
		if at := now.Add(1); at > most.Load() {
			most.Store(at)
		}
		defer now.Add(-1)
		select {
		case <-time.After(300 * time.Millisecond):
		case <-request.Context().Done():
			return nil, request.Context().Err()
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"docs":[]}`))}, nil
	})}, nil)

	foreign := httptest.NewRequest(http.MethodGet, "/api/books/search?q=anything", nil)
	foreign.Header.Set("Sec-Fetch-Site", "cross-site")
	foreign.Header.Set("Sec-Fetch-Dest", "image")
	r.ask(foreign)
	if asked.Load() != 0 {
		t.Error("an image on another website made the display ask Open Library")
	}

	var phones sync.WaitGroup
	for range 60 {
		phones.Go(func() { r.ask(httptest.NewRequest(http.MethodGet, "/api/books/search?q=anything", nil)) })
	}
	phones.Wait()
	if most.Load() > 8 {
		t.Errorf("%d searches were under way at Open Library at once", most.Load())
	}

	// A phone that hangs up ends its search
	ctx, hangUp := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer hangUp()
	began := time.Now()
	r.ask(httptest.NewRequest(http.MethodGet, "/api/books/search?q=anything", nil).WithContext(ctx))
	if time.Since(began) > 200*time.Millisecond {
		t.Error("a search went on without its phone")
	}
}

// Every way a title can come near the log: a card that takes nothing, a damaged file, an entry of another shape.
func TestNoFailureOfTheBooksPutsATitleIntoTheLog(t *testing.T) {
	const title = "Zq Secret Longings"
	for what, content := range map[string]string{
		"a file that breaks off":  `{"books":[{"id":"a","title":"` + title,
		"books that are a text":   `{"books":"` + title + `"}`,
		"a bad escape":            `{"books":[{"id":"a","title":"` + title + `\q"}]}`,
		"entries of other shapes": `{"books":["` + title + `",{"id":"` + title + `","title":7},{"id":"a","title":"` + title + `","state":"` + title + `"},{"id":"b","title":"` + title + `","state":"read","finished_on":"` + title + `"}],"targets":{"` + title + `":"` + title + `"}}`,
	} {
		directory := t.TempDir()
		os.WriteFile(filepath.Join(directory, books.FileName), []byte(content), 0o600)
		r := startAppIn(t, directory, false, nil)
		if !strings.Contains(r.log.String(), "book") {
			t.Errorf("%s: the log says nothing", what)
		}
		// The place of the file is taken by a directory, so that nothing can be saved
		os.RemoveAll(filepath.Join(directory, books.FileName))
		os.MkdirAll(filepath.Join(directory, books.FileName, "in the way"), 0o755)
		if code, _ := r.post("/api/books", `{"title":"`+title+`","author":"`+title+`","state":"planned"}`); code != http.StatusInsufficientStorage {
			t.Errorf("%s: a card that takes nothing answered %d", what, code)
		}
		if got := r.books(); len(got.Planned) != 0 && what != "entries of other shapes" {
			t.Errorf("%s: a book that was not saved is shown", what)
		}
		r.ask(httptest.NewRequest(http.MethodGet, "/api/books/search?q=Zq+Secret+Longings", nil))
		r.post("/api/books", `{"`+title+`":1}`)
		if log := r.log.String(); bytes.Contains([]byte(log), []byte("Secret")) {
			t.Errorf("%s: the log says what somebody reads:\n%s", what, log)
		}
		if left, _ := filepath.Glob(filepath.Join(directory, ".books.json.tmp-*")); len(left) != 0 {
			t.Errorf("%s: a refused change leaves %v", what, left)
		}
	}
}

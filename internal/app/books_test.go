package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/books"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/httpguard"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// pretendingItIs sets the display's clock, which then runs on from there.
func pretendingItIs(moment time.Time) func(a *App) {
	return func(a *App) {
		a.isClockSet = func() bool { return true }
		a.display.clockAhead.Store(int64(time.Until(moment)))
	}
}

// searchFor is the question that the dashboard has for the book search.
func searchFor(query string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/api/books/search?q="+url.QueryEscape(query), nil)
	request.Header.Set(httpguard.HeaderName, "1")
	return request
}

func (r *running) books() booksView {
	r.t.Helper()
	return decode[booksView](r.t, r.ask(httptest.NewRequest(http.MethodGet, "/api/books", nil)), http.StatusOK)
}

func (r *running) addBook(body string) books.Book {
	r.t.Helper()
	return decode[books.Book](r.t, r.jsonFrom(http.MethodPost, "/api/books", body, nil), http.StatusCreated)
}

// showsBooks waits until the panel has been handed a year of reading like that.
func (r *running) showsBooks(read, reading, target int) {
	r.t.Helper()
	deadline := time.Now().Add(patience)
	for {
		shown := r.app.director.InputsNow(time.Now(), true).Books
		if shown != nil && shown.Read == read && shown.Reading == reading && shown.Target == target {
			return
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("the panel has %+v, want %d read, %d being read and a target of %d", shown, read, reading, target)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestBooksAreAddedMovedAndRemovedAndTheGardenFollowsWithNoInternet(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	r.showsBooks(0, 0, 0)
	thisYear, today := r.app.display.now().Year(), r.app.today()

	if view := r.books(); *view.Year != thisYear || view.Target != nil || len(view.Read)+len(view.Reading)+len(view.Planned) != 0 {
		t.Errorf("a new display has %+v", view)
	}
	if code, body := r.change(http.MethodPut, "/api/books/target", `{"target":24}`); code != http.StatusOK {
		t.Fatalf("setting a target answered %d: %v", code, body)
	}
	emma := r.addBook(`{"title":"Emma","author":"Jane Austen","first_published":1815,"state":"planned","finished_on":null}`)
	r.addBook(`{"title":"Walden","author":"","first_published":null,"state":"reading"}`)
	r.showsBooks(0, 1, 24)

	moved := decode[books.Book](t, r.jsonFrom(http.MethodPatch, "/api/books/"+emma.ID, `{"state":"read"}`, nil), http.StatusOK)
	if *moved.FinishedOn != today {
		t.Errorf("a book that was just read was finished on %v, want %v", moved.FinishedOn, today)
	}
	r.showsBooks(1, 1, 24)
	lastYear := fmt.Sprintf("%d-12-31", thisYear-1)
	r.jsonFrom(http.MethodPatch, "/api/books/"+emma.ID, `{"finished_on":"`+lastYear+`"}`, nil)
	r.showsBooks(0, 1, 24)
	if view := r.books(); len(view.Years) != 1 || view.Years[0].Year != thisYear-1 || view.Years[0].Read != 1 {
		t.Errorf("the years before are %+v", view.Years)
	}
	year := decode[books.Year](t, r.ask(httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/books/years/%d", thisYear-1), nil)),
		http.StatusOK)
	if len(year.Books) != 1 || year.Books[0].Title != "Emma" {
		t.Errorf("last year is %+v", year)
	}

	if code, _ := r.change(http.MethodDelete, "/api/books/"+emma.ID, ""); code != http.StatusNoContent {
		t.Errorf("removing a book answered %d", code)
	}
	if view := r.books(); len(view.Years) != 0 || len(view.Reading) != 1 {
		t.Errorf("after removing the only book of last year there is %+v", view)
	}
	if strings.Contains(r.log.String(), "Emma") || strings.Contains(r.log.String(), "Austen") {
		t.Error("the log says what somebody reads")
	}
}

func TestABookOrATargetThatCannotBeIsRefusedWithASentence(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	known := r.addBook(`{"title":"Emma","author":"","first_published":null,"state":"planned"}`)
	before := r.books()
	for _, refused := range []struct {
		method, path, body string
		code               int
	}{
		{http.MethodPost, "", `{"title":"","state":"planned"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"` + strings.Repeat("a", 201) + `","state":"planned"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"` + strings.Repeat("a", maxRequestBody) + `","state":"planned"}`, http.StatusRequestEntityTooLarge},
		{http.MethodPost, "", `{"title":"A","state":"planned","cover":"http://elsewhere.test/a.jpg"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"A","state":"planned","id":"mine"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"A","state":"lost"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"A","state":"read","finished_on":"2026-02-30"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"A","state":"read","finished_on":"9999-01-01"}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":"A","state":"planned","first_published":18.13}`, http.StatusBadRequest},
		{http.MethodPost, "", `{"title":["A"],"state":"planned"}`, http.StatusBadRequest},
		{http.MethodPost, "", `not JSON`, http.StatusBadRequest},
		{http.MethodPatch, "/" + known.ID, `{"finished_on":"2020-01-01"}`, http.StatusBadRequest},
		{http.MethodPatch, "/" + known.ID, `{"details":{"title":" "}}`, http.StatusBadRequest},
		{http.MethodPatch, "/nowhere", `{"state":"read"}`, http.StatusNotFound},
		{http.MethodDelete, "/nowhere", ``, http.StatusNotFound},
		{http.MethodPut, "/target", `{"target":0}`, http.StatusBadRequest},
		{http.MethodPut, "/target", `{"target":501}`, http.StatusBadRequest},
		{http.MethodPut, "/target", `{"target":"many"}`, http.StatusBadRequest},
	} {
		answer := decode[map[string]string](t, r.jsonFrom(refused.method, "/api/books"+refused.path, refused.body, nil), refused.code)
		if !strings.HasSuffix(answer["error"], ".") {
			t.Errorf("%s %s is refused with %q", refused.method, refused.path, answer["error"])
		}
	}
	if after := r.books(); !reflect.DeepEqual(after, before) {
		t.Errorf("a refused request changed the books to %+v", after)
	}
}

// The garden of a new year begins by itself at midnight, and the one before is kept.
func TestAtMidnightTheGardenOfTheNewYearBegins(t *testing.T) {
	r := startApp(t, false, pretendingItIs(time.Date(2026, time.December, 31, 23, 59, 56, 0, time.Local)))
	r.change(http.MethodPut, "/api/books/target", `{"target":12}`)
	r.addBook(`{"title":"Emma","state":"read"}`)
	r.addBook(`{"title":"Walden","state":"reading"}`)
	r.showsBooks(1, 1, 12)
	r.showsBooks(0, 1, 0)

	view := r.books()
	if *view.Year != 2027 || view.Target != nil || len(view.Read) != 0 || len(view.Reading) != 1 {
		t.Errorf("the new year begins with %+v", view)
	}
	if len(view.Years) != 1 || view.Years[0].Year != 2026 || view.Years[0].Read != 1 || *view.Years[0].Target != 12 {
		t.Errorf("the old year is kept as %+v", view.Years)
	}
}

// Until the clock has been set nobody knows which year it is. The garden that was there last stays, rather than an
// empty one that says that nothing was read.
func TestUntilTheClockIsSetTheLastGardenStays(t *testing.T) {
	directory := t.TempDir()
	finished, target := books.DateOf(time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)), 24
	store := books.Open(directory)
	if _, err := store.Add(books.Book{Details: books.Details{Title: "Emma"}, State: books.Read, FinishedOn: &finished}, finished); err != nil {
		t.Fatal(err)
	}
	if err := store.SetTarget(2026, &target); err != nil {
		t.Fatal(err)
	}

	r := startAppIn(t, directory, false, func(a *App) { a.isClockSet = func() bool { return false } })
	r.showsBooks(1, 0, 24)
	if view := r.books(); *view.Year != 2026 || len(view.Read) != 1 {
		t.Errorf("the page has %+v", view)
	}
	for path, body := range map[string]string{"/api/books": `{"title":"Walden","state":"read"}`, "/api/books/target": `{"target":5}`} {
		method := http.MethodPost
		if path == "/api/books/target" {
			method = http.MethodPut
		}
		if code, answer := r.change(method, path, body); code != http.StatusConflict {
			t.Errorf("%s answered %d: %v", path, code, answer)
		}
	}
	r.addBook(`{"title":"Walden","state":"read","finished_on":"2026-04-01"}`)
	r.showsBooks(2, 0, 24)
}

func TestTheBookSearchGoesThroughTheDisplayAndItsFailuresAreSentences(t *testing.T) {
	answer := func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
			Body: io.NopCloser(strings.NewReader(`{"docs":[{"title":"Emma","author_name":["Jane Austen"],"first_publish_year":1815}]}`))}, nil
	}
	var asked []string
	r := startConfigured(t, Config{DataDirectory: t.TempDir(), Transport: roundTripper(func(request *http.Request) (*http.Response, error) {
		if request.URL.Host != "openlibrary.org" {
			return noInternet(request)
		}
		asked = append(asked, request.URL.String())
		return answer(request)
	})}, nil)

	r.addBook(`{"title":"Walden","state":"planned"}`)
	if len(asked) != 0 {
		t.Fatalf("without a search %v was asked", asked)
	}
	found := decode[[]books.Details](t, r.ask(searchFor("emma")), http.StatusOK)
	if len(found) != 1 || found[0].Title != "Emma" || len(asked) != 1 || !strings.HasPrefix(asked[0], "https://openlibrary.org/search.json?") {
		t.Errorf("found %+v by asking %v", found, asked)
	}

	answer = noInternet
	for range missesBeforeOffline + 1 {
		failed := decode[map[string]string](t, r.ask(searchFor("emma")), http.StatusBadGateway)
		if failed["error"] != "Couldn't reach the book search." {
			t.Errorf("without a connection the search says %q", failed["error"])
		}
	}
	// A book can be typed in all the same
	r.addBook(`{"title":"Emma","author":"Jane Austen","first_published":1815,"state":"reading"}`)
}

func TestABookSearchThatFailsDoesNotPutTheDisplayOffline(t *testing.T) {
	r := startApp(t, false, nil)
	r.app.internet.misses.Store(0)
	for range missesBeforeOffline {
		r.ask(searchFor("emma"))
	}
	if !r.app.internet.isReachable() {
		t.Error("a library that does not answer passes for a home without a connection")
	}
}

func TestTheBooksAreBehindThePINAndOnlyForThisPage(t *testing.T) {
	r := startApp(t, false, nil)
	r.jsonFrom(http.MethodPut, "/api/pin", `{"new":"2468"}`, nil)
	for _, route := range [][2]string{
		{http.MethodGet, "/api/books"}, {http.MethodGet, "/api/books/search?q=emma"}, {http.MethodGet, "/api/books/years/2026"},
		{http.MethodGet, "/api/art/gardens/2026"}, {http.MethodPost, "/api/books"}, {http.MethodPatch, "/api/books/a"},
		{http.MethodDelete, "/api/books/a"}, {http.MethodPut, "/api/books/target"},
	} {
		if answer := r.jsonFrom(route[0], route[1], `{}`, nil); answer.Code != http.StatusUnauthorized {
			t.Errorf("%s %s answered %d without the PIN", route[0], route[1], answer.Code)
		}
		if route[0] == http.MethodGet {
			continue
		}
		request := changing(t, route[0], "http://"+r.address+route[1], `{}`)
		request.Header.Del("X-Celestial")
		if code, _ := r.send(request); code != http.StatusForbidden {
			t.Errorf("%s %s from another website answered %d", route[0], route[1], code)
		}
	}
}

// The widgets are told of the books whatever is on show: this display has never shown its garden.
func TestTheWidgetsRoundTheGalaxyCountTheBooksWithoutTheGarden(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	r.set(`{"planets":{"view":"galaxy","book_corners":["books-read","books-target","books-left","none"]}}`)
	r.showsBooks(0, 0, 0)
	r.jsonFrom(http.MethodPut, "/api/books/target", `{"target":24}`, nil)
	r.addBook(`{"title":"Emma","state":"read"}`)
	r.showsBooks(1, 0, 24)

	want := scene.PlanetsLook{Galaxy: true, Orbits: true, Corners: [4]scene.Widget{scene.WidgetBooksRead,
		scene.WidgetBooksTarget, scene.WidgetBooksLeft, scene.WidgetMoon}}
	if got := r.app.director.InputsNow(time.Now(), true).Planets; got != want {
		t.Errorf("the scene is given %+v, want %+v", got, want)
	}
}

func TestAPastGardenIsDrawnAsItStoodOnItsLastNight(t *testing.T) {
	r := startApp(t, false, pretendingItIs(time.Date(2027, time.May, 1, 12, 0, 0, 0, time.Local)))
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	r.addBook(`{"title":"Emma","state":"read","finished_on":"2026-04-01"}`)
	r.addBook(`{"title":"Walden","state":"reading"}`)
	r.showsBooks(0, 1, 0)

	inputs := r.app.director.InputsNow(time.Date(2026, time.December, 31, 21, 0, 0, 0, time.Local), true)
	inputs.Books = scene.NewBooks(1, 0, 0)
	var want frame.Frame
	scene.DrawGarden(&want, &inputs)
	wantPicture(t, "the garden of 2026", r.art("gardens/2026", 64, 64), &want, darkLED)
	if reflect.DeepEqual(r.art("gardens/2026", 64, 64), r.art("gardens/2027", 64, 64)) {
		t.Error("this year's garden is last year's")
	}
	r.hasNoArt("gardens/now", "gardens/", "gardens/2026.png")
}

func TestANewPreviewHasBooksOnEveryList(t *testing.T) {
	r := startConfigured(t, Config{Dev: true, DataDirectory: t.TempDir()}, nil)
	view := r.books()
	if view.Target == nil || len(view.Read) < 5 || len(view.Reading) == 0 || len(view.Planned) == 0 || len(view.Years) == 0 {
		content, _ := json.Marshal(view)
		t.Errorf("a new preview has %s", content)
	}
	if strings.Contains(r.log.String(), "demo book") {
		t.Errorf("the log says %s", r.log)
	}
}

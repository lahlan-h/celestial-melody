package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/books"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

var bookRefusals = []struct {
	err  error
	code int
}{
	{books.ErrNotFound, http.StatusNotFound},
	{books.ErrTitle, http.StatusBadRequest},
	{books.ErrAuthor, http.StatusBadRequest},
	{books.ErrPublished, http.StatusBadRequest},
	{books.ErrState, http.StatusBadRequest},
	{books.ErrFinished, http.StatusBadRequest},
	{books.ErrFinishedAhead, http.StatusBadRequest},
	{books.ErrNotFinished, http.StatusBadRequest},
	{books.ErrTarget, http.StatusBadRequest},
	{books.ErrDayUnknown, http.StatusConflict},
	{books.ErrTooMany, http.StatusConflict},
	{books.ErrYearFull, http.StatusConflict},
	{books.ErrCannotSave, http.StatusInsufficientStorage},
}

const (
	// yearUnknown refuses what belongs to this year while the display does not know which one it is.
	yearUnknown = "The display's clock isn't set yet, so it doesn't know which year this is."

	busyWithBooks = "The display is busy with other requests for the books. Try again in a moment."
)

// booksView is the page of the books.
type booksView struct {
	// Year is this year, or the last one with anything in it while the clock is not set, or null for none.
	Year   *int `json:"year"`
	Target *int `json:"target"`
	// Read are the books finished in that year.
	Read    []books.Book `json:"read"`
	Reading []books.Book `json:"reading"`
	Planned []books.Book `json:"planned"`
	// Years are the others, the latest first.
	Years []books.YearSummary `json:"years"`
}

// today is the day by the display's calendar, and zero until its clock has been set.
func (a *App) today() books.Date {
	if !a.display.clockSynced.Load() {
		return books.Date{}
	}
	return books.DateOf(a.display.now())
}

// readingYear is the year whose garden grows. Until the clock has been set it is the last one that has anything in it,
// which at a start is nearly always this one, or 0 when there is none.
func (a *App) readingYear() int {
	if today := a.today(); !today.IsZero() {
		return today.Year()
	}
	if years := a.books.Years(); len(years) > 0 {
		return years[0].Year
	}
	return 0
}

// handOverBooks gives the panel the garden of this year when something about it has changed. The housekeeping does it
// once a second, so a book that was just finished opens its flower at once, and the year turns at midnight by itself.
func (a *App) handOverBooks() {
	read, reading, target := a.books.Counts(a.readingYear())
	if shown := a.shownBooks; shown != nil && shown.Read == read && shown.Reading == reading && shown.Target == target {
		return
	}
	a.shownBooks = scene.NewBooks(read, reading, target)
	a.director.SetBooks(a.shownBooks)
}

func (a *App) serveBooks(response http.ResponseWriter, _ *http.Request) {
	view := booksView{Read: []books.Book{}, Reading: a.books.Reading(), Planned: a.books.Planned(),
		Years: []books.YearSummary{}}
	current := a.readingYear()
	if current != 0 {
		year := a.books.Year(current)
		view.Year, view.Target, view.Read = &year.Year, year.Target, year.Books
	}
	for _, year := range a.books.Years() {
		if year.Year != current {
			view.Years = append(view.Years, year)
		}
	}
	writeJSON(response, http.StatusOK, view)
}

func (a *App) serveYearOfBooks(response http.ResponseWriter, request *http.Request) {
	year, err := strconv.Atoi(request.PathValue("year"))
	if err != nil {
		writeError(response, http.StatusNotFound, "There is no such year.")
		return
	}
	writeJSON(response, http.StatusOK, a.books.Year(year))
}

// serveGardenOfYear draws the garden of a year as it stands tonight, or stood on the last night of a year that is over.
func (a *App) serveGardenOfYear(response http.ResponseWriter, request *http.Request) {
	year, err := strconv.Atoi(request.PathValue("year"))
	if err != nil {
		writeError(response, http.StatusNotFound, noSuchPicture)
		return
	}
	inputs := a.director.InputsNow(a.display.now(), a.display.clockSynced.Load())
	read, reading, target := a.books.Counts(year)
	if year != a.readingYear() {
		// What is being read now is no bud of another year's garden
		reading = 0
		inputs.Now, inputs.ClockSynced = time.Date(year, time.December, 31, 21, 0, 0, 0, inputs.Now.Location()), true
	}
	// The panel's own is up to a second behind the book that was just finished
	inputs.Books = scene.NewBooks(read, reading, target)
	var picture frame.Frame
	scene.DrawGarden(&picture, &inputs)
	writePNG(response, "no-store", &picture, frame.Width, frame.Height, darkLED)
}

func (a *App) addBook(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		books.Details
		State      books.State `json:"state"`
		FinishedOn *books.Date `json:"finished_on"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	book, err := a.books.Add(books.Book{Details: wanted.Details, State: wanted.State, FinishedOn: wanted.FinishedOn},
		a.today())
	a.answerBook(response, http.StatusCreated, book, err)
}

func (a *App) changeBook(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		// Details are replaced whole, so that an author or a year can be taken away again
		Details    *books.Details `json:"details"`
		State      *books.State   `json:"state"`
		FinishedOn *books.Date    `json:"finished_on"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	book, err := a.books.Update(request.PathValue("book"), books.Change(wanted), a.today())
	a.answerBook(response, http.StatusOK, book, err)
}

func (a *App) removeBook(response http.ResponseWriter, request *http.Request) {
	if err := a.books.Remove(request.PathValue("book")); err != nil {
		a.refuseBook(response, err)
		return
	}
	response.WriteHeader(http.StatusNoContent)
}

// setReadingTarget sets how many books the owner means to finish this year. A year that is over keeps its own.
func (a *App) setReadingTarget(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		// As it was written, to tell the null of no target from a request that forgot to name one
		Target json.RawMessage `json:"target"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	var target *int
	if wanted.Target == nil || json.Unmarshal(wanted.Target, &target) != nil {
		a.refuseBook(response, books.ErrTarget)
		return
	}
	today := a.today()
	if today.IsZero() {
		writeError(response, http.StatusConflict, yearUnknown)
		return
	}
	if err := a.books.SetTarget(today.Year(), target); err != nil {
		a.refuseBook(response, err)
		return
	}
	writeJSON(response, http.StatusOK, nothing{})
}

func (a *App) searchBooks(response http.ResponseWriter, request *http.Request) {
	found, err := a.bookSearch.Search(request.Context(), request.URL.Query().Get("q"))
	if err != nil {
		writeError(response, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(response, http.StatusOK, found)
}

func (a *App) answerBook(response http.ResponseWriter, code int, book books.Book, err error) {
	if err != nil {
		a.refuseBook(response, err)
		return
	}
	writeJSON(response, code, book)
}

// refuseBook answers with the sentence for the owner, and logs what kept the card from taking a change.
func (a *App) refuseBook(response http.ResponseWriter, err error) {
	for _, known := range bookRefusals {
		if errors.Is(err, known.err) {
			if known.err == books.ErrCannotSave {
				a.config.Log.Printf("books: %v", err)
				a.noteUnsaved(err)
			}
			writeError(response, known.code, known.err.Error())
			return
		}
	}
	a.config.Log.Printf("books: %v", err)
	writeError(response, http.StatusInternalServerError, "The display couldn't change its books.")
}

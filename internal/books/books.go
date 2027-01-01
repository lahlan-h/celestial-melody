// Package books keeps what the owner has read, is reading and plans to read, and how many books they mean to finish
// in each year.
//
// Everything is in books.json in the app's data directory. What somebody reads is personal, so nothing here may put
// a title or an author into an error or a warning, which both reach the log.
package books

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaximumBooks is how many books the display keeps, of every year together.
	MaximumBooks = 5000
	// MaximumBooksPerYear is how many books can be finished in one year. The panel writes their number in three figures.
	MaximumBooksPerYear = 999
	// MaximumTarget is the most books that somebody can mean to finish in a year.
	MaximumTarget = 500

	maximumTitleCharacters  = 200
	maximumAuthorCharacters = 120

	// The oldest writing that is still read as a book is younger than this, and the year after next is further ahead
	// than any publisher announces.
	earliestPublished, latestPublished = -3000, 2200
	// A living reader has finished a book in no other years, whatever a clock that is not set yet lets through.
	earliestFinished = 1900
	latestFinished   = 2200
)

// Why a book or a target was refused. Each text is a sentence for the owner.
var (
	ErrNotFound      = errors.New("This book is no longer on the display.")
	ErrTitle         = fmt.Errorf("A book's title needs 1 to %d characters.", maximumTitleCharacters)
	ErrAuthor        = fmt.Errorf("An author's name can have at most %d characters.", maximumAuthorCharacters)
	ErrPublished     = errors.New("The year a book came out must be a year, such as 1813.")
	ErrState         = errors.New("A book is read, being read or planned.")
	ErrFinished      = errors.New("The day you finished a book must be a date such as 2001-02-28.")
	ErrFinishedAhead = errors.New("The day you finished a book can't be in the future.")
	ErrNotFinished   = errors.New("Only a book that you have read has a day you finished it.")
	ErrDayUnknown    = errors.New("The display's clock isn't set yet. Choose the day you finished this book.")
	ErrTooMany       = fmt.Errorf("There are already %d books, which is the most the display keeps.", MaximumBooks)
	ErrYearFull      = fmt.Errorf("That year already has %d books, which is the most the display keeps.", MaximumBooksPerYear)
	ErrTarget        = fmt.Errorf("A target must be a whole number from 1 to %d.", MaximumTarget)
	ErrCannotSave    = errors.New("The display couldn't save this to its storage.")
)

// State is how far the owner is with a book.
type State string

const (
	Read    State = "read"
	Reading State = "reading"
	Planned State = "planned"
)

// Date is a day of the calendar, at midnight UTC. In JSON it is written like "2006-01-02".
type Date struct{ time.Time }

// DateOf is the day of a moment in the zone it carries.
func DateOf(moment time.Time) Date {
	year, month, day := moment.Date()
	return Date{time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func (date Date) MarshalJSON() ([]byte, error) { return json.Marshal(date.Format(time.DateOnly)) }

func (date *Date) UnmarshalJSON(raw []byte) error {
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return ErrFinished
	}
	day, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return ErrFinished
	}
	date.Time = day
	return nil
}

// Details is what a book is, as it is typed in or found by the search.
type Details struct {
	Title string `json:"title"`
	// Author is empty when nobody knows it or several names would not fit.
	Author string `json:"author"`
	// FirstPublished is the year the book came out, nil when it is not known.
	FirstPublished *int `json:"first_published"`
}

// Book is a book on one of the owner's three lists.
type Book struct {
	ID string `json:"id"`
	Details
	State State `json:"state"`
	// FinishedOn is the day the owner finished it, which decides the year it counts for. Only a book that is Read
	// has one.
	FinishedOn *Date     `json:"finished_on"`
	AddedAt    time.Time `json:"added_at"`
}

// Change is what Update changes. A nil field stays as it is.
type Change struct {
	Details    *Details
	State      *State
	FinishedOn *Date
}

// Year is a year of reading.
type Year struct {
	Year int `json:"year"`
	// Target is how many books the owner means to finish in it, nil for no target.
	Target *int `json:"target"`
	// Books are those finished in it, the latest first.
	Books []Book `json:"books"`
}

// YearSummary is a year without its books.
type YearSummary struct {
	Year   int  `json:"year"`
	Target *int `json:"target"`
	Read   int  `json:"read"`
}

// cleaned returns the details as they are kept, or why they cannot be.
func (details Details) cleaned() (Details, error) {
	details.Title, details.Author = cleanText(details.Title), cleanText(details.Author)
	published := details.FirstPublished
	switch {
	case details.Title == "" || utf8.RuneCountInString(details.Title) > maximumTitleCharacters:
		return details, ErrTitle
	case utf8.RuneCountInString(details.Author) > maximumAuthorCharacters:
		return details, ErrAuthor
	case published != nil && (*published < earliestPublished || *published > latestPublished || *published == 0):
		return details, ErrPublished
	}
	return details, nil
}

// cleanText makes one line of a text that came from outside: without control characters, without the invisible ones
// that turn the direction of what follows them, and with single spaces.
func cleanText(text string) string {
	visible := strings.Map(func(character rune) rune {
		switch {
		case unicode.IsSpace(character):
			return ' '
		case character == utf8.RuneError || !unicode.IsGraphic(character):
			return -1
		}
		return character
	}, text)
	return strings.Join(strings.Fields(visible), " ")
}

// settled returns the book with the day it was finished in order with its state, or why that cannot be. today is
// zero while the display does not know it.
func (book Book) settled(today Date) (Book, error) {
	switch {
	case book.State != Read && book.State != Reading && book.State != Planned:
		return book, ErrState
	case book.State != Read && book.FinishedOn != nil:
		return book, ErrNotFinished
	case book.State == Read && book.FinishedOn == nil && today.IsZero():
		return book, ErrDayUnknown
	case book.State == Read && book.FinishedOn == nil:
		book.FinishedOn = &today
	case book.State == Read && (book.FinishedOn.Year() < earliestFinished || book.FinishedOn.Year() > latestFinished):
		return book, ErrFinished
	}
	return book, nil
}

// isAhead reports whether a day that is being given for a book lies after today, which nobody can tell while the
// display does not know today. A day that a book has already is not asked about again: today goes back by one when
// the display is moved to the west, and the book's title is still to be put right then.
func isAhead(given *Date, today Date) bool {
	return given != nil && !today.IsZero() && given.After(today.Time)
}

// latestFirst orders books by the day they were finished, and those of one day or of none by when they were added.
func latestFirst(one, other Book) int {
	if one.FinishedOn != nil && other.FinishedOn != nil {
		if order := other.FinishedOn.Compare(one.FinishedOn.Time); order != 0 {
			return order
		}
	}
	return cmp.Or(other.AddedAt.Compare(one.AddedAt), cmp.Compare(one.ID, other.ID))
}

// shelf is every book and every target. It is never changed once it is current.
type shelf struct {
	books   []Book
	targets map[int]int
}

// in returns the books of a state, the latest first.
func (s *shelf) in(state State) []Book {
	found := []Book{}
	for _, book := range s.books {
		if book.State == state {
			found = append(found, book)
		}
	}
	slices.SortFunc(found, latestFirst)
	return found
}

func (s *shelf) targetOf(year int) *int {
	if target, isSet := s.targets[year]; isSet {
		return &target
	}
	return nil
}

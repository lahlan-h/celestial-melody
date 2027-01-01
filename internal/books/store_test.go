package books

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func day(year int, month time.Month, of int) Date {
	return Date{time.Date(year, month, of, 0, 0, 0, 0, time.UTC)}
}

var today = day(2026, time.December, 22)

func titled(title string) Details { return Details{Title: title} }

func add(t *testing.T, store *Store, book Book) Book {
	t.Helper()
	added, err := store.Add(book, today)
	if err != nil {
		t.Fatal(err)
	}
	return added
}

func readOn(title string, finished Date) Book {
	return Book{Details: titled(title), State: Read, FinishedOn: &finished}
}

func titles(all []Book) []string {
	var found []string
	for _, book := range all {
		found = append(found, book.Title)
	}
	return found
}

func TestABookIsFoundAgainAfterARestart(t *testing.T) {
	directory, published, target := t.TempDir(), 1813, 24
	store := Open(directory)
	added := add(t, store, Book{Details: Details{"Pride and Prejudice", "Jane Austen", &published}, State: Read})
	add(t, store, Book{Details: titled("Emma"), State: Reading})
	add(t, store, Book{Details: titled("Walden"), State: Planned})
	if err := store.SetTarget(2026, &target); err != nil {
		t.Fatal(err)
	}

	again := Open(directory)
	year := again.Year(2026)
	if len(again.Warnings()) > 0 || len(year.Books) != 1 || *year.Target != 24 {
		t.Fatalf("after a restart the year is %+v, with warnings %v", year, again.Warnings())
	}
	if got := year.Books[0]; got.ID != added.ID || got.Author != "Jane Austen" || *got.FirstPublished != 1813 ||
		*got.FinishedOn != today || !got.AddedAt.Equal(added.AddedAt) {
		t.Errorf("the book came back as %+v", got)
	}
	if read, reading, target := again.Counts(2026); read != 1 || reading != 1 || target != 24 {
		t.Errorf("the year counts %d read, %d being read and a target of %d", read, reading, target)
	}
	if !slices.Equal(titles(again.Reading()), []string{"Emma"}) || !slices.Equal(titles(again.Planned()), []string{"Walden"}) {
		t.Error("the books that are not read yet are on other lists")
	}
}

func TestABookMovesBetweenTheListsAndTheDayItWasFinishedGoesWithIt(t *testing.T) {
	store := Open(t.TempDir())
	book := add(t, store, Book{Details: titled("Emma"), State: Planned})
	move := func(change Change, now Date) Book {
		t.Helper()
		moved, err := store.Update(book.ID, change, now)
		if err != nil {
			t.Fatal(err)
		}
		return moved
	}
	reading, read, earlier := Reading, Read, day(2025, time.December, 31)
	if moved := move(Change{State: &reading}, today); moved.State != Reading || moved.FinishedOn != nil {
		t.Errorf("a book that is being read is %+v", moved)
	}
	if moved := move(Change{State: &read}, today); *moved.FinishedOn != today {
		t.Errorf("a book read today was finished on %v", moved.FinishedOn)
	}
	// Entered after the new year, and finished before it
	if move(Change{FinishedOn: &earlier}, today); len(store.Year(2025).Books) != 1 || len(store.Year(2026).Books) != 0 {
		t.Error("a book does not count for the year in which it was finished")
	}
	if moved := move(Change{State: &read}, today); *moved.FinishedOn != earlier {
		t.Error("a book that was read already is finished anew")
	}
	if moved := move(Change{State: &reading}, today); moved.FinishedOn != nil {
		t.Error("a book that is read again keeps the day it was finished")
	}
	if err := store.Remove(book.ID); err != nil || len(store.Reading()) != 0 {
		t.Errorf("a removed book is still there: %v", err)
	}
	if err := store.Remove(book.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("removing it twice gives %v", err)
	}
	if _, err := store.Update(book.ID, Change{}, today); !errors.Is(err, ErrNotFound) {
		t.Errorf("changing it then gives %v", err)
	}
}

func TestABookThatCannotBeIsRefused(t *testing.T) {
	store := Open(t.TempDir())
	ahead, ancient, zero, far := day(2026, time.December, 23), day(1899, time.December, 31), 0, 99999
	for what, refused := range map[string]struct {
		book Book
		now  Date
		want error
	}{
		"no title":                       {Book{State: Planned}, today, ErrTitle},
		"a title of spaces":              {Book{Details: titled(" \t\u200b\n"), State: Planned}, today, ErrTitle},
		"a title without an end":         {Book{Details: titled(strings.Repeat("é", 201)), State: Planned}, today, ErrTitle},
		"an author without an end":       {Book{Details: Details{"A", strings.Repeat("é", 121), nil}, State: Planned}, today, ErrAuthor},
		"the year nought":                {Book{Details: Details{"A", "", &zero}, State: Planned}, today, ErrPublished},
		"a year far ahead":               {Book{Details: Details{"A", "", &far}, State: Planned}, today, ErrPublished},
		"no state":                       {Book{Details: titled("A")}, today, ErrState},
		"another state":                  {Book{Details: titled("A"), State: "burnt"}, today, ErrState},
		"finished tomorrow":              {readOn("A", ahead), today, ErrFinishedAhead},
		"finished before anybody's time": {readOn("A", ancient), today, ErrFinished},
		"finished and only planned":      {Book{Details: titled("A"), State: Planned, FinishedOn: &today}, today, ErrNotFinished},
		"read on a day nobody knows":     {Book{Details: titled("A"), State: Read}, Date{}, ErrDayUnknown},
	} {
		if _, err := store.Add(refused.book, refused.now); !errors.Is(err, refused.want) {
			t.Errorf("%s: %v, want %v", what, err, refused.want)
		}
	}
	for _, target := range []int{-1, 0, MaximumTarget + 1} {
		if err := store.SetTarget(2026, &target); !errors.Is(err, ErrTarget) {
			t.Errorf("a target of %d gives %v", target, err)
		}
	}
	if len(store.Years()) != 0 || len(store.Planned()) != 0 {
		t.Error("something that was refused is there")
	}
}

// fill writes a file with that many books read in each of some years.
func fill(t *testing.T, directory string, perYear int, years ...int) {
	t.Helper()
	var all []Book
	for _, year := range years {
		for number := range perYear {
			book := readOn(strings.Repeat("W", maximumTitleCharacters), day(year, time.March, 1))
			book.ID, book.Author = fmt.Sprintf("%d-%d", year, number), strings.Repeat("W", maximumAuthorCharacters)
			all = append(all, book)
		}
	}
	content, err := json.Marshal(map[string]any{"books": all})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, FileName), content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestThereIsAnEndToHowManyBooksAreKept(t *testing.T) {
	directory := t.TempDir()
	fill(t, directory, MaximumBooksPerYear, 2024)
	store := Open(directory)
	if _, err := store.Add(readOn("One more", day(2024, time.May, 1)), today); !errors.Is(err, ErrYearFull) {
		t.Errorf("one more in a full year gives %v", err)
	}
	later := add(t, store, readOn("One in another year", day(2025, time.May, 1)))
	full := day(2024, time.May, 1)
	if _, err := store.Update(later.ID, Change{FinishedOn: &full}, today); !errors.Is(err, ErrYearFull) {
		t.Errorf("one moved into a full year gives %v", err)
	}

	fill(t, directory, MaximumBooks/10, 2016, 2017, 2018, 2019, 2020, 2021, 2022, 2023, 2024, 2025)
	store = Open(directory)
	if len(store.Warnings()) > 0 {
		t.Fatalf("a full file is not read: %v", store.Warnings())
	}
	if _, err := store.Add(Book{Details: titled("One more"), State: Planned}, today); !errors.Is(err, ErrTooMany) {
		t.Errorf("one more than can be kept gives %v", err)
	}
	if err := store.Remove("2016-0"); err != nil {
		t.Errorf("none can be taken out of a full file: %v", err)
	}
}

// A display can go back to the release before and be updated again, and a later release may know more of a book.
func TestWhatANewerVersionWroteIsKept(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, FileName)
	if err := os.WriteFile(path, []byte(`{"shelves":["attic"],"targets":{"2026":24,"2027":{"pages":9000}},"books":[
		{"id":"a","title":"Emma","state":"reading","rating":5},
		{"id":"b","title":"Walden","state":"listening"},
		{"id":"a","title":"Emma twice","state":"planned"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := Open(directory)
	if len(store.Warnings()) != 3 || !slices.Equal(titles(store.Reading()), []string{"Emma"}) {
		t.Fatalf("read %v with warnings %v", titles(store.Reading()), store.Warnings())
	}
	read := Read
	if _, err := store.Update("a", Change{State: &read}, today); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, kept := range []string{`"shelves":["attic"]`, `"2027":{"pages":9000}`, `"2026":24`, `"rating":5`, `"listening"`,
		`"Emma twice"`, `"finished_on":"2026-12-22"`} {
		if !strings.Contains(string(content), kept) {
			t.Errorf("%s is lost from %s", kept, content)
		}
	}
}

// Nothing stored may keep the display from starting, and what somebody reads is nobody's business in a log.
func TestAnyFileOpensAndNoWarningRepeatsWhatIsInIt(t *testing.T) {
	for what, file := range map[string]struct {
		content string
		isAside bool
	}{
		"empty":                {"", true},
		"cut short":            {`{"books":[{"id":"a","title":"Secret`, true},
		"another shape":        {`["Secret"]`, true},
		"null":                 {`null`, false},
		"books that are not":   {`{"books":"Secret"}`, true},
		"targets that are not": {`{"targets":["Secret"]}`, true},
		"entries that are not": {`{"books":[null,7,"Secret",{"title":"Secret"},{"id":"a","title":7},
			{"id":"b","title":"Secret","state":"read"},{"id":"c","title":"Secret","state":"read","finished_on":"Secret"},
			{"id":"d","title":"Secret","state":"read","finished_on":"0001-01-01"}],"targets":{"Secret":1,"2026":0}}`, false},
		"far too large": {strings.Repeat(" ", maximumFileBytes+1), true},
	} {
		t.Run(what, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, FileName)
			if err := os.WriteFile(path, []byte(file.content), 0o600); err != nil {
				t.Fatal(err)
			}
			store := Open(directory)
			if len(store.Years()) != 0 || len(store.Reading()) != 0 || len(store.Planned()) != 0 {
				t.Error("it holds something")
			}
			if strings.Contains(strings.Join(store.Warnings(), " "), "Secret") {
				t.Errorf("a warning repeats what was stored: %v", store.Warnings())
			}
			add(t, store, Book{Details: titled("Emma"), State: Planned})
			if reopened := Open(directory); len(reopened.Planned()) != 1 {
				t.Error("a book added after it is not kept")
			}
			aside, err := os.ReadFile(path + ".unusable-1")
			if (err == nil) != file.isAside || file.isAside && string(aside) != file.content {
				t.Errorf("moved aside: %t, want %t", err == nil, file.isAside)
			}
		})
	}
}

// A card that will not give the file has not lost it: it is neither moved aside nor written over, and the books are
// there again once it can be read.
func TestAFileThatCannotBeReadStaysAsItIsUntilItCanBe(t *testing.T) {
	directory := t.TempDir()
	add(t, Open(directory), Book{Details: titled("Emma"), State: Planned})
	path := filepath.Join(directory, FileName)
	// A directory in its place opens and then refuses to be read, as a failing card does
	if err := errors.Join(os.Rename(path, path+".kept"), os.Mkdir(path, 0o755)); err != nil {
		t.Fatal(err)
	}

	store := Open(directory)
	if store.KeepsChanges() || len(store.Planned()) != 0 {
		t.Error("it shows books or would take changes")
	}
	if _, err := store.Add(Book{Details: titled("Walden"), State: Planned}, today); !errors.Is(err, ErrCannotSave) {
		t.Errorf("a change gives %v", err)
	}
	if _, err := os.Stat(path + ".unusable-1"); err == nil {
		t.Error("it was moved aside")
	}

	if err := errors.Join(os.Remove(path), os.Rename(path+".kept", path)); err != nil {
		t.Fatal(err)
	}
	if again := Open(directory); !again.KeepsChanges() || len(again.Planned()) != 1 {
		t.Error("the books are not back once the card gives them")
	}
}

func TestWhatAPowerCutLeftOfAChangeIsClearedAway(t *testing.T) {
	directory := t.TempDir()
	left, ofAnother := filepath.Join(directory, "."+FileName+".tmp-123"), filepath.Join(directory, ".settings.json.tmp-123")
	if err := errors.Join(os.WriteFile(left, []byte("{"), 0o600), os.WriteFile(ofAnother, []byte("{"), 0o600)); err != nil {
		t.Fatal(err)
	}
	Open(directory)
	if _, err := os.Stat(left); err == nil {
		t.Error("the half-written file is still there")
	}
	if _, err := os.Stat(ofAnother); err != nil {
		t.Error("a file that is not the books' is gone")
	}
}

func TestAChangeThatCannotBeSavedIsNotMade(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "gone")
	store := Open(directory)
	if _, err := store.Add(Book{Details: titled("Secret"), State: Planned}, today); !errors.Is(err, ErrCannotSave) ||
		strings.Contains(err.Error(), "Secret") {
		t.Errorf("a card that takes nothing gives %v", err)
	}
	if len(store.Planned()) != 0 {
		t.Error("the book is there all the same")
	}
}

func TestTextFromOutsideBecomesOneCleanLine(t *testing.T) {
	for given, want := range map[string]string{
		"  Pride \n\t and  Prejudice ": "Pride and Prejudice",
		"A\x00B\x1b[31mC":              "AB[31mC",
		"evil\u202etxt.exe\u200b":      "eviltxt.exe",
		"bad\xffbyte":                  "badbyte",
		"<b>Emma</b> & 戦争と平和 🌙":        "<b>Emma</b> & 戦争と平和 🌙",
	} {
		if got := cleanText(given); got != want {
			t.Errorf("%q became %q, want %q", given, got, want)
		}
	}
}

// The display's today goes back by a day when it is moved to a place further west.
func TestATitleCanBePutRightWhenTheDayOfTheBookIsAheadOfToday(t *testing.T) {
	store := Open(t.TempDir())
	newYear := DateOf(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC))
	book, err := store.Add(Book{Details: Details{Title: "Ema"}, State: Read}, newYear)
	if err != nil {
		t.Fatal(err)
	}
	dayBefore := DateOf(newYear.AddDate(0, 0, -1))
	if _, err := store.Update(book.ID, Change{Details: &Details{Title: "Emma"}}, dayBefore); err != nil {
		t.Errorf("a change of the title alone is refused: %v", err)
	}
}

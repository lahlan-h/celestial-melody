package books

import (
	"testing"
	"time"
)

// The entries are as Open Library gave them for "jane eyre" on 1 January 2027: most say 1847, and two that nobody
// dated say 1800.
func TestOneEntryWithAWrongYearDoesNotDateTheBook(t *testing.T) {
	entry := func(year string) string {
		return `{"title":"Jane Eyre","author_name":["Charlotte Brontë"],"first_publish_year":` + year + `}`
	}
	client := searching(t, answering(`{"docs":[`+entry("1847")+","+entry("1847")+","+entry("1847")+","+entry("1963")+","+
		entry("1847")+","+entry("1800")+","+entry("1857")+","+entry("1800")+","+entry("1847")+`]}`))
	found, err := client.Search(t.Context(), "jane eyre")
	if err != nil || len(found) != 1 {
		t.Fatalf("found %+v, %v", found, err)
	}
	if year := *found[0].FirstPublished; year != 1847 {
		t.Errorf("Jane Eyre came out in %d, want 1847", year)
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

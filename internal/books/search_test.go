package books

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

func searching(t *testing.T, handler http.HandlerFunc) *SearchClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewSearchClient(server.URL+"/search.json", http.DefaultTransport)
}

func answering(content string) http.HandlerFunc {
	return func(response http.ResponseWriter, _ *http.Request) { response.Write([]byte(content)) }
}

func TestTheSearchAsksOnlyForWhatItUses(t *testing.T) {
	var asked *http.Request
	client := searching(t, func(response http.ResponseWriter, request *http.Request) {
		asked = request
		response.Write([]byte(`{"numFound":2,"docs":[
			{"title":"Pride and Prejudice","author_name":["Jane Austen","An Editor","Another"],"first_publish_year":1813},
			{"title":"Untold"}]}`))
	})
	found, err := client.Search(t.Context(), "  pride &  prejudice ")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := asked.URL.RawQuery, "fields=title%2Cauthor_name%2Cfirst_publish_year&limit=100&q=pride+%26+prejudice"; got != want {
		t.Errorf("asked %s, want %s", got, want)
	}
	if agent := asked.UserAgent(); agent != "celestial-melody" {
		t.Errorf("it says it is %q", agent)
	}
	if len(found) != 2 || found[0].Title != "Pride and Prejudice" || found[0].Author != "Jane Austen, An Editor" ||
		*found[0].FirstPublished != 1813 || found[1].Author != "" || found[1].FirstPublished != nil {
		t.Errorf("found %+v", found)
	}
}

func TestAQueryThatCannotFindAnythingIsNotSent(t *testing.T) {
	client := searching(t, func(http.ResponseWriter, *http.Request) { t.Error("something was asked") })
	for _, query := range []string{"", "  ab ", "\x00\x01\x02\x03", strings.Repeat("a", 101)} {
		if found, err := client.Search(t.Context(), query); err != nil || found == nil || len(found) != 0 {
			t.Errorf("%q found %v, %v", query, found, err)
		}
	}
}

// Everything that is found can be added as it is, whatever the service sends.
func TestWhatTheSearchFindsIsCleanedAndCut(t *testing.T) {
	long := strings.Repeat("戦", 500)
	var numbered []string
	for number := range 20 {
		numbered = append(numbered, fmt.Sprintf(`{"title":"Volume %d"}`, number))
	}
	client := searching(t, answering(`{"docs":[
		{"title":"`+long+`","author_name":["`+long+`"],"first_publish_year":99999},
		{"title":"  \u0000\u202e ","author_name":["Nobody"]},
		{"title":"<script>alert(1)</script>\n","author_name":["","\u200b","A. Author"]},
		`+strings.Join(numbered, ",")+`]}`))
	found, err := client.Search(t.Context(), "anything")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != maximumFound {
		t.Errorf("found %d books, want %d", len(found), maximumFound)
	}
	store := Open(t.TempDir())
	for _, details := range found {
		if _, err := store.Add(Book{Details: details, State: Planned}, today); err != nil {
			t.Errorf("a book that was found cannot be added: %v", err)
		}
	}
	if found[0].FirstPublished != nil || !strings.HasSuffix(found[0].Title, "戦…") {
		t.Error("the first book is not cut, or came out in a year that cannot be")
	}
	if found[1].Title != "<script>alert(1)</script>" || found[1].Author != "A. Author" {
		t.Errorf("the second book is %+v", found[1])
	}
}

func TestABookWithManyEntriesIsFoundOnce(t *testing.T) {
	client := searching(t, answering(`{"docs":[
		{"title":"Les Misérables Illustrated","author_name":["Victor Hugo"],"first_publish_year":2021},
		{"title":"Les Misérables","author_name":["Victor Hugo"],"first_publish_year":1862},
		{"title":"LES MISE\u0301RABLES","author_name":["Víctor Hugo","An Illustrator"]},
		{"title":"Les Misérables","author_name":["An Editor","Victor Hugo"],"first_publish_year":2012},
		{"title":"Les misérables","author_name":["An Illustrator"],"first_publish_year":1800},
		{"title":"Les Misérables (Annotated)","author_name":["Hugo, Victor"],"first_publish_year":1900},
		{"title":"Les Misérables","author_name":["Another Hugo"],"first_publish_year":1950},
		{"title":"Pride & Prejudice","author_name":["Jane Austen"]},
		{"title":"Pride and Prejudice (Illustrated Edition)","author_name":["Jane Austen"],"first_publish_year":1813},
		{"title":"Jane's Illustrated"},{"title":"Janes, Annotated"},
		{"title":"Annotated"},{"title":"Illustrated"},
		{"title":"?!"},{"title":"…"},
		{"title":"Volume 1"},{"title":"Volume 2"}]}`))
	found, err := client.Search(t.Context(), "anything")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, book := range found {
		year := 0
		if book.FirstPublished != nil {
			year = *book.FirstPublished
		}
		got = append(got, fmt.Sprintf("%s|%s|%d", book.Title, book.Author, year))
	}
	want := []string{"Les Misérables|Victor Hugo|1862", "Les Misérables (Annotated)|Hugo, Victor|1900",
		"Les Misérables|Another Hugo|1950", "Pride & Prejudice|Jane Austen|1813", "Jane's Illustrated||0", "Annotated||0",
		"Illustrated||0", "?!||0", "…||0", "Volume 1||0"}
	if !slices.Equal(got, want) {
		t.Errorf("found\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The first answers can all be one book, and what comes after them is still to be found.
func TestOtherBooksAreFoundBehindTheManyEntriesOfOne(t *testing.T) {
	client := searching(t, answering(`{"docs":[`+strings.Repeat(`{"title":"One"},`, maximumEntries-1)+
		`{"title":"Another"},{"title":"Too late"}]}`))
	found, err := client.Search(t.Context(), "anything")
	if err != nil || len(found) != 2 || found[1].Title != "Another" {
		t.Errorf("found %+v, %v", found, err)
	}
}

// failing is a connection that only ever fails.
type failing struct{ err error }

func (connection failing) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, connection.err
}

func TestEveryFailureOfTheSearchIsToldApart(t *testing.T) {
	status := func(code int) http.HandlerFunc {
		return func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(code) }
	}
	for what, failure := range map[string]struct {
		client *SearchClient
		want   SearchErrorKind
	}{
		"no network":     {NewSearchClient("http://search.test", failing{&net.OpError{Op: "dial", Err: errors.New("down")}}), Unreachable},
		"no answer":      {NewSearchClient("http://search.test", failing{context.DeadlineExceeded}), Timeout},
		"too many":       {searching(t, status(http.StatusTooManyRequests)), Busy},
		"refused":        {searching(t, status(http.StatusForbidden)), Refused},
		"in trouble":     {searching(t, status(http.StatusBadGateway)), ServerError},
		"not JSON":       {searching(t, answering("<html>Sign in to the hotel</html>")), Unreadable},
		"another shape":  {searching(t, answering(`{"docs":[{"title":7}]}`)), Unreadable},
		"without an end": {searching(t, answering(`{"docs":[]}`+strings.Repeat(" ", maximumAnswerBytes))), Unreadable},
		"a sign-in page": {searching(t, func(response http.ResponseWriter, request *http.Request) {
			if request.URL.Path != "/search.json" {
				t.Error("a redirect was followed")
			}
			http.Redirect(response, request, "/sign-in", http.StatusFound)
		}), Refused},
	} {
		_, err := failure.client.Search(t.Context(), "secret longings")
		var told *SearchError
		if !errors.As(err, &told) || told.Kind != failure.want {
			t.Errorf("%s: %v, want %q", what, err, searchFailures[failure.want])
			continue
		}
		if strings.Contains(err.Error(), "secret") {
			t.Errorf("%s: %q repeats what was looked for", what, err)
		}
	}
}

func TestASearchGivesUpWhenItsPhoneHasOrTimeIsUp(t *testing.T) {
	release := make(chan struct{})
	client := searching(t, func(http.ResponseWriter, *http.Request) { <-release })
	defer close(release)
	client.http.Timeout = 50 * time.Millisecond
	var told *SearchError
	if _, err := client.Search(t.Context(), "anything"); !errors.As(err, &told) || told.Kind != Timeout {
		t.Errorf("a service that does not answer gives %v", err)
	}
}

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

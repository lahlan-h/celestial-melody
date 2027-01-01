package books

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DefaultSearchURL is Open Library's own address (https://openlibrary.org/dev/docs/api/search). It needs no key.
	DefaultSearchURL = "https://openlibrary.org/search.json"

	// The dashboard waits fifteen seconds for the display, which is to answer first
	searchTimeout = 12 * time.Second
	// Ten books are 3 KB
	maximumAnswerBytes = 256 << 10

	maximumFound = 10
	// The service refuses anything shorter than three characters
	minimumQueryCharacters = 3
	maximumQueryCharacters = 100

	searchFields = "title,author_name,first_publish_year"
	// authorsNamed is how many of a book's authors are written
	authorsNamed = 2
)

// SearchErrorKind says what went wrong with the book search.
type SearchErrorKind int

const (
	// Unreachable: no answer could be fetched (no network, no DNS, refused, cut short, bad certificate).
	Unreachable SearchErrorKind = iota + 1
	// Timeout: the service did not answer in time.
	Timeout
	// Busy: the service asked for fewer requests (429).
	Busy
	// Refused: the service would not answer this request (any other status under 500, a redirect included).
	Refused
	// ServerError: the service is in trouble itself (5xx).
	ServerError
	// Unreadable: the answer was too large or not what the service documents.
	Unreadable
)

var searchFailures = map[SearchErrorKind]string{
	Unreachable: "Couldn't reach the book search.",
	Timeout:     "The book search took too long to answer.",
	Busy:        "The book search is busy.",
	Refused:     "The book search refused the request.",
	ServerError: "The book search isn't working at the moment.",
	Unreadable:  "The book search sent an answer the display couldn't read.",
}

// SearchError is every failure of a search. Its text is a sentence for the dashboard. It carries no cause, because
// those of Go's HTTP client quote the address, and so what somebody looked for.
type SearchError struct{ Kind SearchErrorKind }

func (e *SearchError) Error() string { return searchFailures[e.Kind] }

// SearchClient asks Open Library. It may be used by any number of goroutines.
type SearchClient struct {
	address string
	http    *http.Client
}

// NewSearchClient returns a client for the service at an address: DefaultSearchURL.
func NewSearchClient(address string, transport http.RoundTripper) *SearchClient {
	return &SearchClient{address: address, http: &http.Client{
		Transport: transport,
		Timeout:   searchTimeout,
		// The service answers itself; a hotel's or a router's sign-in page redirects
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Search finds up to ten books by their title, their author or both. A query that is too short or too long finds
// nothing, as one that fits no book does.
func (client *SearchClient) Search(ctx context.Context, query string) ([]Details, error) {
	found := []Details{}
	query = cleanText(query)
	if length := utf8.RuneCountInString(query); length < minimumQueryCharacters || length > maximumQueryCharacters {
		return found, nil
	}

	content, err := client.get(ctx, url.Values{
		"q": {query}, "fields": {searchFields}, "limit": {strconv.Itoa(maximumFound)},
	})
	if err != nil {
		return nil, err
	}
	var answer struct {
		Books []struct {
			Title          string   `json:"title"`
			Authors        []string `json:"author_name"`
			FirstPublished *int     `json:"first_publish_year"`
		} `json:"docs"`
	}
	if err := json.Unmarshal(content, &answer); err != nil {
		return nil, &SearchError{Unreadable}
	}
	for _, book := range answer.Books[:min(len(answer.Books), maximumFound)] {
		details, err := Details{
			Title:          shortened(cleanText(book.Title), maximumTitleCharacters),
			Author:         nameAuthors(book.Authors),
			FirstPublished: book.FirstPublished,
		}.cleaned()
		if errors.Is(err, ErrPublished) {
			// A wrong year is no reason to keep the book from the owner
			details.FirstPublished, err = nil, nil
		}
		if err == nil {
			found = append(found, details)
		}
	}
	return found, nil
}

// nameAuthors writes the first few of a book's authors.
func nameAuthors(authors []string) string {
	var named []string
	for _, author := range authors {
		if author = cleanText(author); author != "" && len(named) < authorsNamed {
			named = append(named, author)
		}
	}
	return shortened(strings.Join(named, ", "), maximumAuthorCharacters)
}

// shortened cuts a text to so many characters, the last of which then says that something is missing.
func shortened(text string, most int) string {
	characters := []rune(text)
	if len(characters) <= most {
		return text
	}
	return strings.TrimSpace(string(characters[:most-1])) + "…"
}

func (client *SearchClient) get(ctx context.Context, query url.Values) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.address+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("the address of the book search is wrong: %w", err)
	}
	request.Header.Set("User-Agent", "celestial-melody")
	request.Header.Set("Accept", "application/json")

	response, err := client.http.Do(request)
	if err != nil {
		return nil, transportError(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(io.LimitReader(response.Body, maximumAnswerBytes+1))
	switch status := response.StatusCode; {
	case err != nil:
		return nil, transportError(err)
	case status == http.StatusTooManyRequests:
		return nil, &SearchError{Busy}
	case status >= http.StatusInternalServerError:
		return nil, &SearchError{ServerError}
	case status != http.StatusOK:
		return nil, &SearchError{Refused}
	case len(content) > maximumAnswerBytes:
		return nil, &SearchError{Unreadable}
	}
	return content, nil
}

func transportError(err error) error {
	var network net.Error
	if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &network) && network.Timeout() {
		return &SearchError{Timeout}
	}
	return &SearchError{Unreachable}
}

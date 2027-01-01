package books

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// FileName is the file inside the data directory.
	FileName = "books.json"

	// As many books as there can be take 10.3 MB with the longest titles of signs that are written as six bytes each.
	// The limit keeps a file that damage has made enormous from being read into the little memory the device has.
	maximumFileBytes = 16 << 20
)

// Store holds the books and writes changes to the card. Any number of goroutines may use it, and reading never waits
// for a change that is being made.
type Store struct {
	path     string
	warnings []string
	// unusable is why nothing may be changed, nil when changes are possible.
	unusable error

	// current is what the card holds. What it points at is never modified.
	current atomic.Pointer[shelf]
	// changing is held while the card is written to, and guards kept.
	changing sync.Mutex
	kept     kept
}

// kept is what the file holds and this version does not understand. A newer version wrote it, and it is written back,
// so that rolling back and updating again loses nothing.
type kept struct {
	fields document
	// bookFields are the unknown fields of each book by its id, and entries the books that could not be read at all.
	bookFields map[string]document
	entries    []json.RawMessage
	targets    map[string]json.RawMessage
}

// document is a JSON object whose values have not been read yet.
type document map[string]json.RawMessage

// Open reads the books in the directory. It always succeeds: a missing file is no books yet, a file that cannot be
// understood is moved aside, and a single bad entry is passed over. Warnings says what had to be put right.
func Open(directory string) *Store {
	store := &Store{path: filepath.Join(directory, FileName)}
	// A power cut in the middle of a change leaves what was being written
	unfinished, _ := filepath.Glob(filepath.Join(directory, "."+FileName+".tmp-*"))
	for _, path := range unfinished {
		os.Remove(path)
	}

	found, err := store.read()
	switch {
	case errors.Is(err, errNotRead):
		// The file may well be whole, so it stays where it is, and nothing is changed that would be written over it
		store.warn("%s could not be read, so no books are shown or changed until the next start: %v", store.path, err)
		found, store.kept, store.unusable = &shelf{}, kept{}, err
	case err != nil:
		store.warn("%s is unusable, so there are no books: %v", store.path, err)
		found, store.kept = &shelf{}, kept{}
		store.moveAside()
	}
	store.current.Store(found)
	return store
}

// KeepsChanges is false when every change is refused, because the card would not give the books or take them.
func (store *Store) KeepsChanges() bool { return store.unusable == nil }

// Warnings lists what Open had to put right or could not do, for the log.
func (store *Store) Warnings() []string { return store.warnings }

// Year returns the target of a year and the books finished in it.
func (store *Store) Year(year int) Year {
	current := store.current.Load()
	finished := slices.DeleteFunc(current.in(Read), func(book Book) bool { return book.FinishedOn.Year() != year })
	return Year{Year: year, Target: current.targetOf(year), Books: finished}
}

// Reading and Planned return the books that are being read and those that are to be, the latest added first.
func (store *Store) Reading() []Book { return store.current.Load().in(Reading) }
func (store *Store) Planned() []Book { return store.current.Load().in(Planned) }

// Years returns every year in which a book was finished or that had a target, the latest first.
func (store *Store) Years() []YearSummary {
	current := store.current.Load()
	counts := map[int]int{}
	for year := range current.targets {
		counts[year] = 0
	}
	for _, book := range current.books {
		if book.State == Read {
			counts[book.FinishedOn.Year()]++
		}
	}
	years := make([]YearSummary, 0, len(counts))
	for year, count := range counts {
		years = append(years, YearSummary{Year: year, Target: current.targetOf(year), Read: count})
	}
	slices.SortFunc(years, func(one, other YearSummary) int { return other.Year - one.Year })
	return years
}

// Counts returns how the reading of a year stands, with no target as 0. It makes no lists.
func (store *Store) Counts(year int) (read, reading, target int) {
	current := store.current.Load()
	for _, book := range current.books {
		switch {
		case book.State == Reading:
			reading++
		case book.State == Read && book.FinishedOn.Year() == year:
			read++
		}
	}
	return read, reading, current.targets[year]
}

// Add puts a book on the list of its state. Its id and the time it was added are the store's to give. One that was
// read and has no day gets today, which is zero while the display does not know it.
func (store *Store) Add(book Book, today Date) (Book, error) {
	var err error
	if book.Details, err = book.Details.cleaned(); err != nil {
		return Book{}, err
	}
	if isAhead(book.FinishedOn, today) {
		return Book{}, ErrFinishedAhead
	}
	if book, err = book.settled(today); err != nil {
		return Book{}, err
	}
	book.ID, book.AddedAt = newID(), time.Now().UTC().Truncate(time.Millisecond)

	return book, store.change(func(next *shelf) error {
		if len(next.books) >= MaximumBooks {
			return ErrTooMany
		}
		next.books = append(next.books, book)
		return next.checkYearOf(book)
	})
}

// Update corrects a book or moves it to another list. A book that is read now and was not before was finished today,
// unless the change says otherwise, and one that leaves that list loses its day.
func (store *Store) Update(id string, change Change, today Date) (updated Book, err error) {
	return updated, store.change(func(next *shelf) error {
		position := next.find(id)
		if position < 0 {
			return ErrNotFound
		}
		updated = next.books[position]
		if change.Details != nil {
			if updated.Details, err = change.Details.cleaned(); err != nil {
				return err
			}
		}
		if change.State != nil {
			if updated.State = *change.State; updated.State != Read {
				updated.FinishedOn = nil
			}
		}
		if change.FinishedOn != nil {
			updated.FinishedOn = change.FinishedOn
		}
		if updated, err = updated.settled(today); err != nil {
			return err
		}
		if updated.State == Read && isAhead(change.FinishedOn, today) {
			return ErrFinishedAhead
		}
		next.books[position] = updated
		return next.checkYearOf(updated)
	})
}

// Remove takes a book off its list for good.
func (store *Store) Remove(id string) error {
	return store.change(func(next *shelf) error {
		position := next.find(id)
		if position < 0 {
			return ErrNotFound
		}
		next.books = slices.Delete(next.books, position, position+1)
		return nil
	})
}

// SetTarget sets how many books the owner means to finish in a year, nil for no target.
func (store *Store) SetTarget(year int, target *int) error {
	if target != nil && (*target < 1 || *target > MaximumTarget) {
		return ErrTarget
	}
	return store.change(func(next *shelf) error {
		if target == nil {
			delete(next.targets, year)
		} else {
			next.targets[year] = *target
		}
		return nil
	})
}

// change lets make alter a copy of what there is, and makes that current once it is safely on the card.
func (store *Store) change(alter func(next *shelf) error) error {
	store.changing.Lock()
	defer store.changing.Unlock()

	previous := store.current.Load()
	next := &shelf{books: slices.Clone(previous.books), targets: map[int]int{}}
	maps.Copy(next.targets, previous.targets)
	if err := alter(next); err != nil {
		return err
	}
	// Saving what is already saved would only wear the SD card
	if reflect.DeepEqual(next.books, previous.books) && maps.Equal(next.targets, previous.targets) {
		return nil
	}
	if store.unusable != nil {
		return fmt.Errorf("%w (%w)", ErrCannotSave, store.unusable)
	}
	if err := store.write(next); err != nil {
		return fmt.Errorf("%w (%w)", ErrCannotSave, err)
	}
	store.current.Store(next)
	return nil
}

func (s *shelf) find(id string) int {
	return slices.IndexFunc(s.books, func(book Book) bool { return book.ID == id })
}

// checkYearOf refuses a book that makes the year it was finished in hold too many.
func (s *shelf) checkYearOf(book Book) error {
	if book.State != Read {
		return nil
	}
	count := 0
	for _, other := range s.books {
		if other.State == Read && other.FinishedOn.Year() == book.FinishedOn.Year() {
			count++
		}
	}
	if count > MaximumBooksPerYear {
		return ErrYearFull
	}
	return nil
}

func (store *Store) write(next *shelf) error {
	file := maps.Clone(store.kept.fields)
	if file == nil {
		file = document{}
	}
	entries := make([]json.RawMessage, 0, len(next.books)+len(store.kept.entries))
	for _, book := range next.books {
		entry, err := json.Marshal(book)
		if unknown := store.kept.bookFields[book.ID]; err == nil && len(unknown) > 0 {
			entry, err = withFields(entry, unknown)
		}
		if err != nil {
			return err
		}
		entries = append(entries, entry)
	}
	targets := maps.Clone(store.kept.targets)
	if targets == nil {
		targets = map[string]json.RawMessage{}
	}
	for year, target := range next.targets {
		targets[strconv.Itoa(year)] = json.RawMessage(strconv.Itoa(target))
	}

	var err error
	if file["books"], err = json.Marshal(append(entries, store.kept.entries...)); err != nil {
		return err
	}
	if file["targets"], err = json.Marshal(targets); err != nil {
		return err
	}
	content, err := json.Marshal(file)
	if err != nil {
		return err
	}
	return atomicfile.Write(store.path, append(content, '\n'), 0o600)
}

// withFields adds fields to a JSON object.
func withFields(object []byte, fields document) ([]byte, error) {
	var all document
	if err := json.Unmarshal(object, &all); err != nil {
		return nil, err
	}
	maps.Copy(all, fields)
	return json.Marshal(all)
}

func (store *Store) read() (*shelf, error) {
	found := &shelf{targets: map[int]int{}}
	content, err := readLimited(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return found, nil
	}
	if err != nil {
		return nil, err
	}

	var file document
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, fmt.Errorf("it is not JSON: %w", positionOnly(err))
	}
	var entries []json.RawMessage
	var targets map[string]json.RawMessage
	if err := errors.Join(readMember(file, "books", &entries), readMember(file, "targets", &targets)); err != nil {
		return nil, err
	}
	delete(file, "books")
	delete(file, "targets")
	store.kept = kept{fields: file, bookFields: map[string]document{}, targets: map[string]json.RawMessage{}}

	seen := map[string]bool{}
	for index, entry := range entries {
		book, unknown, err := readBook(entry)
		if err == nil && seen[book.ID] {
			err = errors.New("another has the same id")
		}
		if err != nil {
			store.warn("book %d of %d cannot be shown by this version: %v", index+1, len(entries), err)
			store.kept.entries = append(store.kept.entries, entry)
			continue
		}
		seen[book.ID] = true
		found.books = append(found.books, book)
		if len(unknown) > 0 {
			store.kept.bookFields[book.ID] = unknown
		}
	}
	for name, raw := range targets {
		year, err := strconv.Atoi(name)
		var target int
		if err != nil || json.Unmarshal(raw, &target) != nil || target < 1 || target > MaximumTarget {
			store.warn("a year's target cannot be used by this version")
			store.kept.targets[name] = raw
			continue
		}
		found.targets[year] = target
	}
	return found, nil
}

// readMember reads a member that may be missing.
func readMember(file document, name string, into any) error {
	raw, isThere := file[name]
	if !isThere {
		return nil
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("its %s cannot be read", name)
	}
	return nil
}

// readBook returns a stored book and the fields of it that this version does not know.
func readBook(entry json.RawMessage) (Book, document, error) {
	var book Book
	var fields document
	if json.Unmarshal(entry, &book) != nil || json.Unmarshal(entry, &fields) != nil {
		return Book{}, nil, errors.New("it is not a book")
	}
	if book.ID == "" {
		return Book{}, nil, errors.New("it has no id")
	}
	details, err := book.Details.cleaned()
	if err != nil {
		return Book{}, nil, err
	}
	book.Details = details
	if book.State == Read && book.FinishedOn == nil {
		return Book{}, nil, errors.New("it was read on no day")
	}
	if book, err = book.settled(Date{}); err != nil {
		return Book{}, nil, err
	}
	for _, known := range []string{"id", "title", "author", "first_published", "state", "finished_on", "added_at"} {
		delete(fields, known)
	}
	return book, fields, nil
}

// positionOnly says where JSON is broken without the characters that were found there.
func positionOnly(err error) error {
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		return fmt.Errorf("byte %d cannot be read", syntax.Offset)
	}
	return errors.New("it is of another shape")
}

// errNotRead is a file that the card would not give, which says nothing about what is in it.
var errNotRead = errors.New("it could not be read")

func readLimited(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNotRead, err)
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maximumFileBytes+1))
	switch {
	case err != nil:
		return nil, fmt.Errorf("%w: %w", errNotRead, err)
	case len(content) > maximumFileBytes:
		return nil, fmt.Errorf("it is larger than %d bytes", maximumFileBytes)
	}
	return content, nil
}

// moveAside renames an unusable file to books.json.unusable-<n>, so that nothing overwrites it. Where that fails
// nothing may be changed, or the first change would.
func (store *Store) moveAside() {
	for number := 1; ; number++ {
		aside := fmt.Sprintf("%s.unusable-%d", store.path, number)
		_, err := os.Lstat(aside)
		if err == nil {
			continue
		}
		if errors.Is(err, fs.ErrNotExist) {
			err = os.Rename(store.path, aside)
		}
		if err != nil {
			store.unusable = err
			store.warn("books cannot be saved, because %s could not be moved aside: %v", store.path, err)
			return
		}
		store.warn("moved %s aside to %s", store.path, aside)
		return
	}
}

func (store *Store) warn(format string, arguments ...any) {
	store.warnings = append(store.warnings, fmt.Sprintf(format, arguments...))
}

func newID() string {
	var random [8]byte
	rand.Read(random[:])
	return hex.EncodeToString(random[:])
}

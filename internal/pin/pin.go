// Package pin guards the dashboard with the 4-digit PIN chosen during setup, in access.json in the app's
// data directory.
//
// With no PIN saved everything is open. That is also what a damaged file comes to: the device cannot be
// opened up or logged into, so the alternative would be a dashboard that nobody can ever enter again.
//
// Set, Change, Remove and Unlock are slow: hashing a PIN takes about a tenth of a second on the Pi, on purpose. They
// belong on the goroutine of an HTTP request and never on the one that draws. Everything else is quick, and
// everything is safe from any number of goroutines.
package pin

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// FileName is the file inside the data directory.
	FileName = "access.json"

	// Go's SHA-256 without the hardware instructions, which the Pi's processor lacks, needs roughly 8 µs an
	// iteration there. Kept in the file with each hash, so it can change without locking anybody out.
	iterations = 12_000
	// A damaged file must not be able to ask for a hash that takes minutes
	maximumIterations = 1_000_000

	saltBytes    = 16
	hashBytes    = sha256.Size
	secretBytes  = 32
	sessionBytes = 16

	// The file is a few hundred bytes. The limit keeps one that damage has made enormous out of memory.
	maximumFileBytes = 1 << 16

	pinField = "pin"
)

var (
	// ErrWrongPIN is the answer to a PIN that is not the saved one.
	ErrWrongPIN = errors.New("wrong PIN")
	// ErrNotFourDigits refuses a new PIN that is not a PIN.
	ErrNotFourDigits = errors.New("a PIN is four digits")
	// ErrNotSet means that there is no PIN to check against.
	ErrNotSet = errors.New("no PIN has been set")
	// ErrAlreadySet refuses to replace a PIN whose holder was not asked for it.
	ErrAlreadySet = errors.New("a PIN is already set")
)

var fourDigits = regexp.MustCompile(`^[0-9]{4}$`)

// credentials are what the saved PIN is checked against. They are replaced whole and never modified.
type credentials struct {
	Salt       hexBytes `json:"salt"`
	Hash       hexBytes `json:"hash"`
	Iterations int      `json:"iterations"`
	// SessionSecret signs the sessions of the phones that entered this PIN. A new PIN comes with a new
	// secret, which is what ends the sessions of the old one.
	SessionSecret hexBytes `json:"session_secret"`
}

type hexBytes []byte

func (value hexBytes) MarshalText() ([]byte, error) { return []byte(hex.EncodeToString(value)), nil }

func (value *hexBytes) UnmarshalText(text []byte) error {
	decoded, err := hex.DecodeString(string(text))
	*value = decoded
	return err
}

func (saved *credentials) validate() error {
	if len(saved.Salt) != saltBytes || len(saved.Hash) != hashBytes || len(saved.SessionSecret) != secretBytes {
		return errors.New("a salt, hash or secret is missing or has the wrong length")
	}
	if saved.Iterations < 1 || saved.Iterations > maximumIterations {
		return fmt.Errorf("%d iterations is outside 1..%d", saved.Iterations, maximumIterations)
	}
	return nil
}

// Guard holds the saved PIN, counts the wrong ones and recognises the phones that entered the right one.
type Guard struct {
	path string
	log  *log.Logger

	// current is nil while no PIN is set. Checking a session loads it without taking a lock.
	current atomic.Pointer[credentials]

	// saving serialises changes of the file and guards newerFields and replaced.
	saving sync.Mutex
	// replaced is closed when the sessions of now end, and another takes its place.
	replaced chan struct{}
	// newerFields are the fields of the file this version does not know, written back with every change so
	// that rolling back and updating again loses nothing.
	newerFields map[string]json.RawMessage

	// hashing keeps guesses sent together from taking more than one of the Pi's processor cores.
	hashing sync.Mutex

	tries tries
}

// Load reads the saved PIN from the directory. It always succeeds: without a usable file there is no PIN.
func Load(directory string, logger *log.Logger) *Guard {
	guard := &Guard{path: filepath.Join(directory, FileName), log: logger, replaced: make(chan struct{})}

	saved, err := guard.read()
	if err != nil {
		logger.Printf("WARNING: THE DASHBOARD IS OPEN TO EVERYBODY ON THE NETWORK until a new PIN is set, "+
			"because %s is unusable: %v", guard.path, err)
		if err := moveAside(guard.path); err != nil {
			logger.Printf("could not move the unusable file aside: %v", err)
		}
	}
	guard.current.Store(saved)
	return guard
}

// IsSet reports whether a PIN is saved. Without one the dashboard is open.
func (guard *Guard) IsSet() bool {
	return guard.current.Load() != nil
}

// Replaced returns a channel that is closed when every session of now has ended: the PIN has been changed, set or
// removed.
func (guard *Guard) Replaced() <-chan struct{} {
	guard.saving.Lock()
	defer guard.saving.Unlock()
	return guard.replaced
}

// Check says whether Set would take the PIN. The error is ErrNotFourDigits.
func Check(newPIN string) error {
	if !fourDigits.MatchString(newPIN) {
		return ErrNotFourDigits
	}
	return nil
}

// Set saves a PIN whatever was saved before, which is for setup only: there the person has the display in
// front of them and may have forgotten the old one. It ends every session. Slow.
func (guard *Guard) Set(newPIN string) error {
	_, err := guard.replace(newPIN, func(*credentials) error { return nil })
	return err
}

// Change replaces the PIN, given the current one ("" when none is set). A wrong current PIN counts towards
// the lockout of the phone's address. It returns a session for the phone that changed it, and ends all others.
// Slow.
func (guard *Guard) Change(from netip.Addr, currentPIN, newPIN string) (session string, err error) {
	if err := Check(newPIN); err != nil {
		return "", err
	}
	checked := guard.current.Load()
	if checked != nil {
		if err := guard.check(from, checked, currentPIN); err != nil {
			return "", err
		}
	}
	return guard.replace(newPIN, func(saved *credentials) error {
		// Two phones may be setting a first PIN at once, or the PIN may have changed since it was checked
		if saved != checked {
			return ErrAlreadySet
		}
		return nil
	})
}

// Remove opens the dashboard to everybody, given the current PIN. A wrong one counts towards the lockout of the
// phone's address. The errors are ErrWrongPIN, *LockedOutError, ErrAlreadySet and ErrNotSet. Slow.
func (guard *Guard) Remove(from netip.Addr, currentPIN string) error {
	checked := guard.current.Load()
	if checked == nil {
		return ErrNotSet
	}
	if err := guard.check(from, checked, currentPIN); err != nil {
		return err
	}

	guard.saving.Lock()
	defer guard.saving.Unlock()
	// The PIN may have changed since it was checked
	if guard.current.Load() != checked {
		return ErrAlreadySet
	}
	return guard.forget()
}

// Unlock checks a PIN and returns a session for the phone that got it right. The errors are ErrWrongPIN,
// *LockedOutError and ErrNotSet. Slow.
func (guard *Guard) Unlock(from netip.Addr, enteredPIN string) (session string, err error) {
	saved := guard.current.Load()
	if saved == nil {
		return "", ErrNotSet
	}
	if err := guard.check(from, saved, enteredPIN); err != nil {
		return "", err
	}
	return saved.newSession(), nil
}

// IsUnlocked reports whether a phone with this session ("" for none) may see and change things.
func (guard *Guard) IsUnlocked(session string) bool {
	saved := guard.current.Load()
	return saved == nil || saved.isSession(session)
}

// Forget removes the PIN and ends every session, for the reset of the device.
func (guard *Guard) Forget() error {
	guard.saving.Lock()
	defer guard.saving.Unlock()
	return guard.forget()
}

// forget is called with saving held.
func (guard *Guard) forget() error {
	if err := os.Remove(guard.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("forget the PIN: %w", err)
	}
	guard.newerFields = nil
	guard.use(nil)

	if err := atomicfile.SyncDirectory(filepath.Dir(guard.path)); err != nil {
		return fmt.Errorf("forget the PIN: %w", err)
	}
	return nil
}

// use makes these the credentials, which ends every session and starts the count of wrong PINs again. It is called
// with saving held.
func (guard *Guard) use(next *credentials) {
	guard.current.Store(next)
	guard.tries.forgetAll()
	close(guard.replaced)
	guard.replaced = make(chan struct{})
}

func (guard *Guard) replace(newPIN string, allow func(saved *credentials) error) (session string, err error) {
	if err := Check(newPIN); err != nil {
		return "", err
	}

	next := &credentials{Salt: random(saltBytes), Iterations: iterations, SessionSecret: random(secretBytes)}
	if next.Hash, err = guard.hash(newPIN, next); err != nil {
		return "", err
	}

	guard.saving.Lock()
	defer guard.saving.Unlock()
	if err := allow(guard.current.Load()); err != nil {
		return "", err
	}
	if err := guard.save(next); err != nil {
		return "", fmt.Errorf("the PIN was not saved: %w", err)
	}
	guard.use(next)
	return next.newSession(), nil
}

// check compares a PIN with the saved one, unless too many from this address have been wrong. The wrong one that locks
// the address out is both ErrWrongPIN and *LockedOutError.
func (guard *Guard) check(from netip.Addr, saved *credentials, enteredPIN string) error {
	if err := guard.tries.count(from); err != nil {
		return err
	}

	hash, err := guard.hash(enteredPIN, saved)
	if err != nil {
		return err
	}
	if !hmac.Equal(hash, saved.Hash) {
		guard.log.Printf("a wrong PIN from %s", from)
		if wait := guard.tries.lockoutOf(from); wait > 0 {
			// Whoever only heard that it was wrong would take the right one for wrong too, which is refused next
			return fmt.Errorf("%w, and %w", ErrWrongPIN, &LockedOutError{RetryAfter: wait})
		}
		return ErrWrongPIN
	}
	guard.tries.forgive(from)
	return nil
}

func (guard *Guard) hash(enteredPIN string, with *credentials) ([]byte, error) {
	guard.hashing.Lock()
	defer guard.hashing.Unlock()
	return pbkdf2.Key(sha256.New, enteredPIN, with.Salt, with.Iterations, hashBytes)
}

// A session is a random name and its signature, so it needs no list of sessions and survives a restart.
func (saved *credentials) newSession() string {
	name := hex.EncodeToString(random(sessionBytes))
	return name + "." + saved.sign(name)
}

func (saved *credentials) isSession(session string) bool {
	name, signature, _ := strings.Cut(session, ".")
	return hmac.Equal([]byte(signature), []byte(saved.sign(name)))
}

func (saved *credentials) sign(name string) string {
	signer := hmac.New(sha256.New, saved.SessionSecret)
	signer.Write([]byte(name))
	return hex.EncodeToString(signer.Sum(nil))
}

func random(length int) []byte {
	value := make([]byte, length)
	// Never fails: Go ends the program when the system has no randomness
	rand.Read(value)
	return value
}

func (guard *Guard) save(next *credentials) error {
	fields := maps.Clone(guard.newerFields)
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}
	var err error
	if fields[pinField], err = json.Marshal(next); err != nil {
		return err
	}
	content, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(guard.path, append(content, '\n'), 0o600)
}

// read returns the saved credentials, nil when there is no file, and an error when there is one that cannot
// be used.
func (guard *Guard) read() (*credentials, error) {
	file, err := os.Open(guard.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maximumFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maximumFileBytes {
		return nil, fmt.Errorf("it is larger than %d bytes", maximumFileBytes)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(content, &fields); err != nil {
		return nil, err
	}
	var saved credentials
	if err := json.Unmarshal(fields[pinField], &saved); err != nil {
		return nil, fmt.Errorf("its %q field: %w", pinField, err)
	}
	if err := saved.validate(); err != nil {
		return nil, err
	}

	delete(fields, pinField)
	guard.newerFields = fields
	return &saved, nil
}

// moveAside keeps an unusable file as evidence, under the first free name.
func moveAside(path string) error {
	for number := 1; ; number++ {
		aside := fmt.Sprintf("%s.corrupt-%d", path, number)
		if _, err := os.Lstat(aside); errors.Is(err, fs.ErrNotExist) {
			return os.Rename(path, aside)
		} else if err != nil {
			return err
		}
	}
}

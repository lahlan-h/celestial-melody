// Package updater installs releases from the registry and judges a new release once it runs. It
// changes nothing the device boots from: it stages a verified release directory and asks the frozen
// selector to switch, commit or roll back.
package updater

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry"
)

// Phase is what the updater is doing right now.
type Phase string

// Nothing, a check, the phases of an install in their order, and the way back. Confirming belongs to the updater of
// the new release, after the restart.
const (
	PhaseIdle        Phase = "idle"
	PhaseChecking    Phase = "checking"
	PhasePreparing   Phase = "preparing"
	PhaseDownloading Phase = "downloading"
	PhaseVerifying   Phase = "verifying"
	PhaseTesting     Phase = "testing"
	PhaseSwitching   Phase = "switching"
	PhaseConfirming  Phase = "confirming"
	PhaseReverting   Phase = "reverting"
)

const (
	// The selector restarts everything right after a switch, a rollback or a revert. If this
	// process is still alive after this long, that restart is not coming and it may as well work.
	restartGrace = time.Minute
	stagingName  = ".staging"
)

// Clock is the time, as something a test can run fast.
type Clock interface {
	Now() time.Time
	After(wait time.Duration) <-chan time.Time
}

// SystemClock is the Clock of a real device. Its readings carry the monotonic clock, so intervals
// measured with it do not jump when the wall time is set.
type SystemClock struct{}

// Now is time.Now.
func (SystemClock) Now() time.Time { return time.Now() }

// After is time.After.
func (SystemClock) After(wait time.Duration) <-chan time.Time { return time.After(wait) }

// Config is everything the updater is given. All of it is required.
type Config struct {
	// Version is the version of the release this updater belongs to.
	Version string
	// Data is the absolute path of the data filesystem.
	Data string
	// AppURL is where the app of the same release answers, for example http://127.0.0.1:80.
	AppURL string

	// Registry names the image and the channel (as its Reference) the device follows.
	Registry registry.Settings
	Timeouts registry.Timeouts
	// Overall bounds everything one check or one download asks of the registry.
	Overall time.Duration

	Selector   Selector
	RunProgram RunProgram
	// StagedEnvironment is given to the staged updater's self-check, so that it tries the same
	// registry as this one.
	StagedEnvironment []string
	// IsMounted reports whether the data filesystem is mounted, usable or not.
	IsMounted func(path string) bool
	// EraseData starts the unit that recreates the data filesystem and reboots.
	EraseData func(ctx context.Context) error

	Clock Clock
	// ClockSyncedFlag is the file that exists once the system clock has been set from the network.
	ClockSyncedFlag string
	FreeSpace       func(path string) (uint64, error)
	SyncFilesystem  func(path string) error
	// Temperature reads the processor's temperature; readable is false when there is no reading.
	Temperature func() (celsius float64, readable bool)
	Log         *log.Logger
}

// Available is a release the last check found that is not the one running.
type Available struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	// Notes say what the release brings, and are empty for one that does not say. The display that shows them is
	// still on the version before: 0.5.1 knows nothing of notes, so it offers 0.5.2 without them.
	Notes []string `json:"notes"`
}

// RunningRelease is the release of this generation and the slot the selector took it from.
type RunningRelease struct {
	ID   string `json:"id"`
	Slot string `json:"slot"`
}

// LastResult is how the most recent change of release, or attempt at one, ended.
type LastResult struct {
	At          string `json:"at"`
	Result      string `json:"result"`
	Reason      string `json:"reason"`
	FromVersion string `json:"from_version"`
	ToVersion   string `json:"to_version"`
}

// Status is the body of GET /v1/status.
type Status struct {
	Version    string          `json:"version"`
	Running    *RunningRelease `json:"running"`
	Current    string          `json:"current"`
	Previous   string          `json:"previous"`
	Pending    string          `json:"pending"`
	DataUsable bool            `json:"data_usable"`
	// DataMounted tells the two kinds of unusable storage apart. Storage that is mounted passed the check at
	// boot and failed since, which the check at the next boot repairs. Storage that is not could not be
	// repaired.
	DataMounted bool        `json:"data_mounted"`
	Phase       Phase       `json:"phase"`
	Available   *Available  `json:"available"`
	CheckedAt   string      `json:"checked_at"`
	LastResult  *LastResult `json:"last_result"`
	Error       string      `json:"error"`
}

// Updater is the one updater of a device. It runs at most one job at a time.
type Updater struct {
	config Config
	client *registry.Client
	files  files
	app    *http.Client
	// base is the context of every job; it ends when the updater is told to stop.
	base context.Context

	mutex    sync.Mutex
	phase    Phase
	selector SelectorStatus
	// dataMounted is as old as selector
	dataMounted bool
	// runningID is the id the running release was installed under, read from its DIGEST. Empty for
	// a factory release that records none.
	runningID  string
	found      *registry.Release
	checkedAt  string
	checkError string
	lastResult *LastResult
	jobs       sync.WaitGroup
}

// New returns an updater that has not touched anything yet.
func New(config Config) (*Updater, error) {
	if !filepath.IsAbs(config.Data) {
		return nil, fmt.Errorf("data directory %q is not an absolute path", config.Data)
	}
	if !strings.HasPrefix(config.AppURL, "http://") {
		return nil, fmt.Errorf("app address %q is not an http:// address", config.AppURL)
	}
	client, err := registry.New(config.Registry, config.Timeouts)
	if err != nil {
		return nil, err
	}
	return &Updater{
		config: config,
		client: client,
		files:  diskFiles{syncFilesystem: config.SyncFilesystem},
		// The app is on this device: a proxy from the environment has no business in between
		app:   &http.Client{Timeout: appRequestLimit, Transport: &http.Transport{}},
		phase: PhaseIdle,
	}, nil
}

// Start does the work of a fresh process: it clears what earlier installs left behind, settles the
// record of an interrupted attempt and, when this release is on trial, begins to confirm it.
func (u *Updater) Start(ctx context.Context) error {
	u.base = ctx
	status, err := u.refreshSelector(ctx)
	if err != nil {
		return fmt.Errorf("ask the selector what is running: %w", err)
	}

	if status.Running != nil {
		// Only the factory release has to be asked: its id is not its name
		u.runningID = status.Running.ID
		if !validID(u.runningID) {
			digest, _ := bundle.ReadDigest(status.Running.Directory)
			u.runningID = strings.TrimPrefix(digest, "sha256:")
		}
	}

	if !status.DataUsable {
		// A data directory that is not the data filesystem must not be read or tidied
		u.config.Log.Print("storage is unusable: nothing is cleaned and nothing can be installed")
		return nil
	}
	if err := u.cleanUp(status); err != nil {
		u.config.Log.Printf("clean up %s: %v", u.releasesDirectory(), err)
	}
	u.settleAttempt(status)

	if status.Running != nil && status.Running.Slot == "pending" && status.Pending == status.Running.ID {
		u.launch(PhaseConfirming, u.confirm)
	}
	return nil
}

// Wait returns when no job is running.
func (u *Updater) Wait() { u.jobs.Wait() }

// Status reports the updater's state. It starts no program and reads no file.
func (u *Updater) Status() Status {
	u.mutex.Lock()
	defer u.mutex.Unlock()

	status := Status{
		Version:     u.config.Version,
		Current:     u.selector.Current,
		Previous:    u.selector.Previous,
		Pending:     u.selector.Pending,
		DataUsable:  u.selector.DataUsable,
		DataMounted: u.dataMounted,
		Phase:       u.phase,
		CheckedAt:   u.checkedAt,
		LastResult:  u.lastResult,
		Error:       u.checkError,
	}
	if running := u.selector.Running; running != nil {
		status.Running = &RunningRelease{ID: running.ID, Slot: running.Slot}
	}
	if u.found != nil && u.found.ID != u.runningID {
		status.Available = &Available{ID: u.found.ID, Version: u.found.Version, Notes: u.found.Notes}
	}
	return status
}

// RequestCheck starts a check unless a job is already running, and reports the status either way.
func (u *Updater) RequestCheck() Status {
	u.launch(PhaseChecking, u.check)
	return u.Status()
}

// RequestInstall starts an install unless a job is already running, and reports the status either way.
func (u *Updater) RequestInstall() Status {
	u.launch(PhasePreparing, u.install)
	return u.Status()
}

// launch runs work as the one job, unless there is one already.
func (u *Updater) launch(phase Phase, work func(ctx context.Context)) bool {
	if !u.begin(phase) {
		return false
	}
	go func() {
		defer u.end()
		work(u.base)
	}()
	return true
}

func (u *Updater) begin(phase Phase) bool {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	if u.phase != PhaseIdle {
		return false
	}
	u.phase = phase
	u.jobs.Add(1)
	return true
}

func (u *Updater) end() {
	u.setPhase(PhaseIdle)
	u.jobs.Done()
}

func (u *Updater) setPhase(phase Phase) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.phase = phase
}

// refreshSelector asks the selector for the release state and keeps the answer for Status. The
// state only changes through verbs that this updater runs or that restart it, so asking at the
// start of each job is enough and no status request ever starts a process.
func (u *Updater) refreshSelector(ctx context.Context) (SelectorStatus, error) {
	status, err := u.config.Selector.Status(ctx)
	if err != nil {
		return SelectorStatus{}, err
	}
	dataMounted := u.config.IsMounted(u.config.Data)
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.selector, u.dataMounted = status, dataMounted
	return status, nil
}

// awaitRestart holds the job open after a verb that restarts the generation, so that nothing else
// starts in the moment before this process is stopped.
func (u *Updater) awaitRestart(ctx context.Context) {
	// Whoever looks at the status in this moment should see the state the verb left
	if _, err := u.refreshSelector(ctx); err != nil {
		u.config.Log.Printf("selector status: %v", err)
	}
	select {
	case <-ctx.Done():
	case <-u.config.Clock.After(restartGrace):
		u.config.Log.Printf("still running %v after the selector was to restart everything", restartGrace)
	}
}

// check finds out what the channel points at.
func (u *Updater) check(ctx context.Context) {
	// A check is also the moment the owner looks at the status, so it should be a fresh one
	if _, err := u.refreshSelector(ctx); err != nil {
		u.config.Log.Printf("selector status: %v", err)
	}
	release, err := u.resolve(ctx)
	if ctx.Err() != nil {
		return
	}

	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.checkedAt = u.timestamp()
	switch {
	case errors.Is(err, errClockNotSet):
		u.checkError = err.Error()
	case err != nil:
		u.config.Log.Printf("check: %v", err)
		u.checkError = reasonOf(err)
	default:
		u.checkError = ""
		u.found = &release
	}
}

// resolve asks the registry which release the channel names, once the clock can be trusted.
func (u *Updater) resolve(ctx context.Context) (registry.Release, error) {
	if err := u.waitForClock(ctx); err != nil {
		return registry.Release{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, u.config.Overall)
	defer cancel()
	release, err := u.client.Resolve(ctx, u.config.Registry.Reference)
	if err == nil && release.NotesProblem != nil {
		u.config.Log.Printf("version %s is offered without notes: %v", release.Version, release.NotesProblem)
	}
	return release, err
}

const (
	clockWait = 30 * time.Second
	clockPoll = time.Second
)

var errClockNotSet = errors.New("the clock is not set yet; try again in a minute")

// waitForClock gives the system a moment to set its clock from the network. The Pi has no clock
// battery, and with a wrong date every certificate looks invalid.
func (u *Updater) waitForClock(ctx context.Context) error {
	started := u.config.Clock.Now()
	for {
		if _, err := os.Stat(u.config.ClockSyncedFlag); err == nil {
			return nil
		}
		if u.config.Clock.Now().Sub(started) >= clockWait {
			return errClockNotSet
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-u.config.Clock.After(clockPoll):
		}
	}
}

func (u *Updater) timestamp() string {
	return u.config.Clock.Now().UTC().Format(time.RFC3339)
}

func (u *Updater) releasesDirectory() string { return filepath.Join(u.config.Data, "releases") }

func (u *Updater) stagingDirectory() string { return filepath.Join(u.releasesDirectory(), stagingName) }

// cleanUp deletes the staging directory and every release directory that the selector does not
// name and that is not running.
func (u *Updater) cleanUp(status SelectorStatus) error {
	if err := u.files.RemoveAll(u.stagingDirectory()); err != nil {
		return err
	}
	if status.Running == nil {
		// Without knowing what runs, nothing else is safe to delete
		return errors.New("the selector does not say which release is running; old releases are kept")
	}

	entries, err := os.ReadDir(u.releasesDirectory())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	removed := false
	for _, entry := range entries {
		name := entry.Name()
		isNamed := name == status.Current || name == status.Previous || name == status.Pending ||
			name == status.Running.ID
		if isNamed {
			continue
		}
		if err := u.files.RemoveAll(filepath.Join(u.releasesDirectory(), name)); err != nil {
			return err
		}
		removed = true
	}
	if !removed {
		return nil
	}
	return u.files.SyncDirectory(u.releasesDirectory())
}

// reasonOf is the reason to show for an error. A registry failure speaks for itself, whatever
// noticed it first.
func reasonOf(err error) string {
	var failure *registry.Error
	if errors.As(err, &failure) {
		return failure.Reason
	}
	return err.Error()
}

// validID reports whether id is a release id: the only text a release path is built from.
func validID(id string) bool {
	if len(id) != 64 {
		return false
	}
	for _, character := range []byte(id) {
		isDigit := character >= '0' && character <= '9'
		isLowerHex := character >= 'a' && character <= 'f'
		if !isDigit && !isLowerHex {
			return false
		}
	}
	return true
}

package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	selectName       = "select.json"
	currentName      = "current"
	forceFactoryName = "force-factory"
	lockName         = "selector.lock"

	selectUnit = "celestial-select.service"
)

// Config says where one device keeps its releases and how the selector reaches the rest of it.
type Config struct {
	Data         string
	Run          string
	Factory      string
	RequireMount bool
	Systemctl    string
	// RunCommand runs a program to its end. It is how the generation is restarted.
	RunCommand func(program string, arguments ...string) error
	// FallbackWait is how long `fallback` waits before it starts a failed unit of the factory release again.
	FallbackWait time.Duration
	Sleep        func(time.Duration)
	Now          func() time.Time
	// Log receives one line per decision.
	Log io.Writer
}

// Selector runs the verbs of the selector program.
type Selector struct {
	Config
	files     files
	inspector inspector
}

// Status is what `selector status` prints: the state, what is running, and whether data is usable.
type Status struct {
	State
	Running    *Selection `json:"running"`
	DataUsable bool       `json:"data_usable"`
}

// New returns a Selector that works on the real disk.
func New(config Config) *Selector {
	disk := diskFiles{}
	return &Selector{
		Config: config,
		files:  disk,
		inspector: device{
			data: config.Data, run: config.Run, factory: config.Factory,
			requireMount: config.RequireMount, files: disk,
		},
	}
}

// Select starts one generation: it records the choice in select.json and points the symlink
// <run>/current at the chosen release. It fails only when <run> cannot be written.
func (s *Selector) Select() error {
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()

	state := s.loadState()
	facts := s.inspector.Gather(state)
	chosen := decideSelect(state, facts, s.timestamp())
	if chosen.write {
		if err := s.saveState(facts, chosen.state); err != nil {
			// A pending release must not start when its try could not be counted, and a filesystem
			// that takes no state is unusable data: decide again on that footing
			facts.DataUsable, facts.DataProblem = false, err.Error()
			chosen = decideSelect(state, facts, s.timestamp())
		}
	}

	if err := s.point(chosen.selection); err != nil {
		// A select.json left behind would describe a generation that never started
		s.files.Remove(filepath.Join(s.Run, selectName))
		return err
	}
	selection := chosen.selection
	s.logf("select: chose slot %s (%s) in %s: %s", selection.Slot, selection.ID, selection.Directory, chosen.why)
	return nil
}

// Status prints the state, the running selection and whether data is usable, as one line of JSON.
func (s *Selector) Status(output io.Writer) error {
	state, err := readState(s.statePath())
	if err != nil {
		s.logf("status: the release state is unusable (%v): reporting an empty one", err)
	}
	facts := s.inspector.Gather(state)

	content, err := json.Marshal(Status{State: state, Running: facts.Running, DataUsable: facts.DataUsable})
	if err != nil {
		return fmt.Errorf("encode the status: %w", err)
	}
	_, err = output.Write(append(content, '\n'))
	return err
}

// Switch makes an installed release the pending one and restarts the generation to try it.
func (s *Selector) Switch(id string) error {
	return s.change("switch", func(state State, facts Facts) (decision, error) {
		return decideSwitch(state, facts, id, s.inspector.Intact(id))
	})
}

// Commit makes the running pending release the current one.
func (s *Selector) Commit() error {
	return s.change("commit", func(state State, facts Facts) (decision, error) {
		return decideCommit(state, facts, s.timestamp())
	})
}

// Rollback gives the pending release up and restarts the generation.
func (s *Selector) Rollback(reason string) error {
	return s.change("rollback", func(state State, facts Facts) (decision, error) {
		return decideRollback(state, reason, s.timestamp())
	})
}

// Revert goes back to the previous release, or to the factory release, and restarts the generation.
func (s *Selector) Revert() error {
	return s.change("revert", func(state State, facts Facts) (decision, error) {
		return decideRevert(state, facts, s.timestamp())
	})
}

// Deadline rolls the running pending release back if nothing has confirmed it.
func (s *Selector) Deadline() error {
	return s.change("deadline", func(state State, facts Facts) (decision, error) {
		return decideDeadline(state, facts, s.timestamp()), nil
	})
}

// Fallback takes the running release out of service because one of its units kept failing.
func (s *Selector) Fallback(unit string) error {
	return s.change("fallback", func(state State, facts Facts) (decision, error) {
		return decideFallback(state, facts, unit, s.timestamp()), nil
	})
}

// change runs one verb that may change the state: decide and record under the lock, then act.
func (s *Selector) change(verb string, decide func(State, Facts) (decision, error)) error {
	decided, err := s.decideAndRecord(decide)
	if err != nil {
		return err
	}
	s.logf("%s: %s", verb, decided.why)

	// The lock is free by now: a slow systemctl must never keep the next `select` from running
	if decided.startUnit != "" {
		s.Sleep(s.FallbackWait)
		return s.startUnit(decided.startUnit)
	}
	if decided.restart {
		return s.restartGeneration()
	}
	return nil
}

func (s *Selector) decideAndRecord(decide func(State, Facts) (decision, error)) (decision, error) {
	unlock, err := s.lock()
	if err != nil {
		return decision{}, err
	}
	defer unlock()

	state := s.loadState()
	facts := s.inspector.Gather(state)
	decided, err := decide(state, facts)
	if err != nil || !decided.write {
		return decided, err
	}

	err = s.saveState(facts, decided.state)
	if err == nil {
		if decided.endForceFactory && facts.ForceFactory {
			if err := s.files.Remove(filepath.Join(s.Run, forceFactoryName)); err != nil {
				s.logf("could not remove the marker %s: %v", forceFactoryName, err)
			}
		}
		return decided, nil
	}
	if !decided.orFactory {
		return decision{}, err
	}
	// The failing release has to leave service even though the state cannot say so. The marker lives
	// on tmpfs, so it holds until the next boot.
	s.logf("%v: forcing the factory release instead", err)
	if err := s.files.CreateFlushed(filepath.Join(s.Run, forceFactoryName)); err != nil {
		s.logf("could not set the marker %s: %v", forceFactoryName, err)
	}
	return decided, nil
}

// lock makes the verbs take turns, so that two of them never both read the state and then both write
// it. The kernel drops the lock when the process ends, however it ends.
func (s *Selector) lock() (unlock func(), err error) {
	if err := s.files.MakeDirectories(s.Run); err != nil {
		return nil, fmt.Errorf("create %s: %w", s.Run, err)
	}
	file, err := os.OpenFile(filepath.Join(s.Run, lockName), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("lock %s: %w", file.Name(), err)
	}
	return func() { file.Close() }, nil
}

func (s *Selector) statePath() string {
	return filepath.Join(s.Data, "state", "release.json")
}

// loadState returns the state for a verb to work on, setting an unusable file aside.
func (s *Selector) loadState() State {
	path := s.statePath()
	state, err := readState(path)
	if err == nil {
		return state
	}

	s.logf("the release state is unusable (%v): starting from an empty one", err)
	// Kept only so that the damage can be looked at; the next write replaces the file either way
	if err := s.files.Rename(path, path+".corrupt"); err != nil {
		s.logf("could not set the unusable state aside: %v", err)
	}
	return state
}

func (s *Selector) saveState(facts Facts, state State) error {
	if !facts.DataUsable {
		problem := "the release state cannot be written, the data filesystem is unusable: " + facts.DataProblem
		return errors.New(problem)
	}
	content, err := encodeState(state)
	if err != nil {
		return err
	}
	if err := s.files.WriteAtomically(s.statePath(), content); err != nil {
		return fmt.Errorf("the release state cannot be written: %w", err)
	}
	return nil
}

// point writes select.json and then moves the symlink <run>/current to the selection.
func (s *Selector) point(selection Selection) error {
	content, err := json.Marshal(selection)
	if err != nil {
		return fmt.Errorf("encode the selection: %w", err)
	}
	if err := s.files.WriteAtomically(filepath.Join(s.Run, selectName), append(content, '\n')); err != nil {
		return err
	}

	// A reader must find the old release or the new one at every instant, so the new link is made
	// under another name and renamed over the old one
	link := filepath.Join(s.Run, currentName)
	temporary := link + ".new"
	if err := s.files.Remove(temporary); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := s.files.Symlink(selection.Directory, temporary); err != nil {
		return err
	}
	return s.files.Rename(temporary, link)
}

func (s *Selector) startUnit(unit string) error {
	if err := s.RunCommand(s.Systemctl, "reset-failed", unit); err != nil {
		s.logf("could not reset %s: %v", unit, err)
	}
	if err := s.RunCommand(s.Systemctl, "start", "--no-block", unit); err != nil {
		return fmt.Errorf("start %s again: %w", unit, err)
	}
	return nil
}

func (s *Selector) restartGeneration() error {
	// A unit that hit its start limit stays failed and would not start with the new generation
	if err := s.RunCommand(s.Systemctl, "reset-failed", "celestial-*"); err != nil {
		s.logf("could not reset the failed units: %v", err)
	}
	if err := s.RunCommand(s.Systemctl, "restart", "--no-block", selectUnit); err != nil {
		return fmt.Errorf("restart the generation: %w", err)
	}
	return nil
}

func (s *Selector) timestamp() string {
	return s.Now().UTC().Format(time.RFC3339)
}

func (s *Selector) logf(format string, arguments ...any) {
	fmt.Fprintf(s.Log, "selector: "+format+"\n", arguments...)
}

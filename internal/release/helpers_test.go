package release

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

// The three releases of every test: A is the previous one, B the current one, C the one being tried.
var (
	idA = strings.Repeat("a", 64)
	idB = strings.Repeat("b", 64)
	idC = strings.Repeat("c", 64)
)

const (
	testTime = "2026-12-21T10:00:00Z"
	absent   = "<absent>"
)

// fixture is one device's directories under a temporary root, with a valid factory release.
type fixture struct {
	t       *testing.T
	data    string
	run     string
	factory string
	// requireMount makes the selectors of this fixture insist on a mount point, which a temporary
	// directory is not.
	requireMount bool
	commands     []string
	sleeps       []time.Duration
	log          bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	f := &fixture{
		t:       t,
		data:    filepath.Join(root, "data"),
		run:     filepath.Join(root, "run"),
		factory: filepath.Join(root, "factory"),
	}
	if err := os.MkdirAll(f.data, 0o755); err != nil {
		t.Fatal(err)
	}
	writeRelease(t, f.factory)
	return f
}

// selector returns a Selector on the fixture that records the commands it runs and never sleeps.
func (f *fixture) selector() *Selector {
	return New(Config{
		Data:         f.data,
		Run:          f.run,
		Factory:      f.factory,
		RequireMount: f.requireMount,
		Systemctl:    "systemctl",
		RunCommand: func(program string, arguments ...string) error {
			f.commands = append(f.commands, program+" "+strings.Join(arguments, " "))
			return nil
		},
		FallbackWait: 30 * time.Second,
		Sleep:        func(duration time.Duration) { f.sleeps = append(f.sleeps, duration) },
		Now:          func() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) },
		Log:          &f.log,
	})
}

// useFiles makes the selector and its inspector work through the given file operations.
func (s *Selector) useFiles(replacement files) {
	s.files = replacement
	real := s.inspector.(device)
	real.files = replacement
	s.inspector = real
}

func (f *fixture) releaseDirectory(id string) string {
	return filepath.Join(f.data, "releases", id)
}

func (f *fixture) install(ids ...string) {
	f.t.Helper()
	for _, id := range ids {
		writeRelease(f.t, f.releaseDirectory(id))
	}
}

func (f *fixture) statePath() string {
	return filepath.Join(f.data, "state", "release.json")
}

func (f *fixture) writeStateBytes(content []byte) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(f.statePath()), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(f.statePath(), content, 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) writeState(state State) {
	f.t.Helper()
	content, err := encodeState(state)
	if err != nil {
		f.t.Fatal(err)
	}
	f.writeStateBytes(content)
}

// stateBytes returns the state file as it is on disk, or the word for a missing file.
func (f *fixture) stateBytes() string {
	f.t.Helper()
	content, err := os.ReadFile(f.statePath())
	if errors.Is(err, fs.ErrNotExist) {
		return absent
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return string(content)
}

// state returns the state on disk and fails the test if the file is not a valid state.
func (f *fixture) state() State {
	f.t.Helper()
	state, err := readState(f.statePath())
	if err != nil {
		f.t.Fatalf("the state file is unusable: %v", err)
	}
	return state
}

func (f *fixture) running() *Selection {
	return readRunning(filepath.Join(f.run, selectName))
}

// mustSelect runs one generation and returns what it chose, after checking that the symlink and
// select.json agree.
func (f *fixture) mustSelect() Selection {
	f.t.Helper()
	if err := f.selector().Select(); err != nil {
		f.t.Fatalf("select: %v", err)
	}
	running := f.running()
	if running == nil {
		f.t.Fatal("select left no readable select.json")
	}
	target, err := os.Readlink(filepath.Join(f.run, currentName))
	if err != nil {
		f.t.Fatalf("select left no symlink: %v", err)
	}
	if target != running.Directory {
		f.t.Fatalf("the symlink points at %s, select.json says %s", target, running.Directory)
	}
	return *running
}

func writeRelease(t *testing.T, directory string) {
	t.Helper()
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, program := range bundle.Programs {
		content := []byte("program " + program + " of " + filepath.Base(directory))
		if err := os.WriteFile(filepath.Join(directory, program), content, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(directory, bundle.VersionName), []byte("1.2.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := bundle.WriteManifest(directory); err != nil {
		t.Fatal(err)
	}
}

// shorten cuts a program of the release short, as a power cut during an install could.
func shorten(t *testing.T, directory string) {
	t.Helper()
	if err := os.Truncate(filepath.Join(directory, "panel"), 3); err != nil {
		t.Fatal(err)
	}
}

func sameState(a, b State) bool {
	first, _ := encodeState(a)
	second, _ := encodeState(b)
	return bytes.Equal(first, second)
}

// hookedFiles calls a hook before every operation that changes the disk. The hook may refuse the
// operation with an error, or panic to stand in for a power cut.
type hookedFiles struct {
	disk   diskFiles
	before func(operation, path string, content []byte) error
}

func (h hookedFiles) MakeDirectories(path string) error {
	if err := h.before("MakeDirectories", path, nil); err != nil {
		return err
	}
	return h.disk.MakeDirectories(path)
}

func (h hookedFiles) WriteAtomically(path string, content []byte) error {
	if err := h.before("WriteAtomically", path, content); err != nil {
		return err
	}
	return h.disk.WriteAtomically(path, content)
}

func (h hookedFiles) CreateFlushed(path string) error {
	if err := h.before("CreateFlushed", path, nil); err != nil {
		return err
	}
	return h.disk.CreateFlushed(path)
}

func (h hookedFiles) Symlink(target, link string) error {
	if err := h.before("Symlink", link, nil); err != nil {
		return err
	}
	return h.disk.Symlink(target, link)
}

func (h hookedFiles) Rename(from, to string) error {
	if err := h.before("Rename", to, nil); err != nil {
		return err
	}
	return h.disk.Rename(from, to)
}

func (h hookedFiles) Remove(path string) error {
	if err := h.before("Remove", path, nil); err != nil {
		return err
	}
	return h.disk.Remove(path)
}

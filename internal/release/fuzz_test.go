package release

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

// fuzzVerbs is every verb of the program. mayRefuse is false for the verbs that have nothing to refuse:
// whatever the files hold, they must end without an error.
var fuzzVerbs = []struct {
	name      string
	run       func(s *Selector) error
	mayRefuse bool
}{
	{"select", (*Selector).Select, false},
	{"status", func(s *Selector) error { return s.Status(&bytes.Buffer{}) }, false},
	{"switch", func(s *Selector) error { return s.Switch(idC) }, true},
	{"commit", (*Selector).Commit, true},
	{"rollback", func(s *Selector) error { return s.Rollback("fuzz") }, true},
	{"revert", (*Selector).Revert, true},
	{"deadline", (*Selector).Deadline, false},
	{"fallback", func(s *Selector) error { return s.Fallback("celestial-app.service") }, false},
}

// fuzzFixture is a device with three whole releases, and beside them whole releases in places that
// only a path built from an unchecked id could reach.
func fuzzFixture(t *testing.T) *fixture {
	// A fuzzer is worth what it executes per second, and flushing to a real disk costs most of that
	// time: the memory filesystem takes the same operations and flushes for free.
	if info, err := os.Stat("/dev/shm"); err == nil && info.IsDir() {
		t.Setenv("TMPDIR", "/dev/shm")
	}
	f := newFixture(t)
	f.install(idA, idB, idC)
	writeRelease(t, filepath.Join(f.data, "decoy"))
	writeRelease(t, filepath.Join(f.data, "releases", "decoy"))
	writeRelease(t, filepath.Join(f.data, "releases", strings.ToUpper(idA)))
	writeRelease(t, filepath.Join(f.data, "releases", ".staging"))
	return f
}

// guarded returns a selector that fails the test when it changes any path but the few it owns.
func (f *fixture) guarded() *Selector {
	owned := map[string]bool{
		f.run:                                    true,
		filepath.Join(f.run, selectName):         true,
		filepath.Join(f.run, currentName):        true,
		filepath.Join(f.run, currentName+".new"): true,
		filepath.Join(f.run, forceFactoryName):   true,
		filepath.Join(f.data, "state"):           true,
		filepath.Join(f.data, "state", ".probe"): true,
		f.statePath():                            true,
		f.statePath() + ".corrupt":               true,
	}
	selector := f.selector()
	selector.useFiles(hookedFiles{before: func(operation, path string, content []byte) error {
		if !owned[path] {
			f.t.Errorf("%s on %s, which is not a path the selector owns", operation, path)
		}
		return nil
	}})
	return selector
}

// checkGeneration fails the test unless the symlink points at the factory release or at an installed
// release with a valid id, the directory can start, and select.json says the same.
func (f *fixture) checkGeneration() {
	f.t.Helper()
	target, err := os.Readlink(filepath.Join(f.run, currentName))
	if err != nil {
		f.t.Fatalf("select left no symlink: %v", err)
	}
	if target != f.factory {
		id := filepath.Base(target)
		if !ValidID(id) || target != f.releaseDirectory(id) {
			f.t.Fatalf("the symlink points at %s, which is neither the factory nor releases/<id>", target)
		}
	}
	if err := bundle.VerifySizes(target); err != nil {
		f.t.Fatalf("the symlink points at a release that cannot start: %v", err)
	}
	running := f.running()
	if running == nil || running.Directory != target {
		f.t.Fatalf("select.json says %+v, the symlink says %s", running, target)
	}
}

// checkStateFile fails the test unless the state file is missing, a valid state, or the bytes given.
func (f *fixture) checkStateFile(untouched []byte) {
	f.t.Helper()
	content, err := os.ReadFile(f.statePath())
	if errors.Is(err, fs.ErrNotExist) || bytes.Equal(content, untouched) {
		return
	}
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := parseState(content); err != nil {
		f.t.Fatalf("the verb wrote a state file that is unusable (%v): %q", err, content)
	}
}

// addStateSeeds gives a fuzzer whole states, halves of them, and files that aim at the decoys.
func addStateSeeds(f *testing.F) {
	for _, name := range []string{
		stateEmpty, stateOnlyCurrent, stateCurrentAndPrevious, statePendingTwoTries, statePendingOneTry,
		statePendingNoTries, statePendingInBad, stateCurrentInBad, stateEverythingBad,
	} {
		content, err := encodeState(tableState(name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(content)
		f.Add(content[:len(content)/2])
	}
	for _, content := range unusableStates {
		f.Add([]byte(content))
	}
	f.Add([]byte(`{"schema":1,"current":"../decoy","previous":"decoy","pending":"../../factory","tries":2}`))
	f.Add([]byte(`{"schema":1,"current":"` + strings.ToUpper(idA) + `","pending":".staging","tries":1}`))
	f.Add([]byte(`{"schema":1,"current":"` + idB + `","bad":["../decoy"],"last_outcome":{"to":"../decoy"}}`))
	f.Add([]byte(`{"schema":1,"pending":"` + idC + `","tries":2,"last_outcome":null,"bad":null}`))
	f.Add([]byte(`{"SCHEMA":1,"Current":"` + idB + `","current":"decoy"}`))
}

// FuzzAParsedStateNeverLeadsOutsideTheReleases needs no disk, so it tries far more files per second
// than the fuzzers below: whatever the parser accepts must hold only valid ids, and no decision made
// from it may name a directory that the facts did not offer.
func FuzzAParsedStateNeverLeadsOutsideTheReleases(f *testing.F) {
	addStateSeeds(f)

	f.Fuzz(func(t *testing.T, content []byte) {
		state, err := parseState(content)
		if err != nil {
			if !sameState(state, emptyState()) {
				t.Fatalf("a refused file reads as %+v, not as the empty state", state)
			}
			return
		}

		paths := device{data: "/data", run: "/run/celestial", factory: "/factory"}
		facts := usableFacts()
		for _, id := range append([]string{state.Current, state.Previous, state.Pending}, state.Bad...) {
			if id == "" {
				continue
			}
			directory, err := paths.releaseDirectory(id)
			if err != nil || filepath.Dir(directory) != "/data/releases" || filepath.Base(directory) != id {
				t.Fatalf("the accepted id %q gives the path %q, %v", id, directory, err)
			}
			facts.Complete[id] = directory
		}
		encoded, err := encodeState(state)
		if err != nil {
			t.Fatal(err)
		}
		if again, err := parseState(encoded); err != nil || !sameState(again, state) {
			t.Fatalf("the accepted state does not survive its own file: %v", err)
		}

		for _, running := range []*Selection{
			nil,
			{ID: FactoryID, Slot: SlotFactory},
			{ID: state.Pending, Slot: SlotPending},
			{ID: state.Current, Slot: SlotCurrent},
			{ID: state.Previous, Slot: SlotPrevious},
		} {
			facts.Running = running
			chosen := decideSelect(state, facts, testTime).selection
			if chosen.Directory != "/factory" && chosen.Directory != "/data/releases/"+chosen.ID {
				t.Fatalf("select chose %+v", chosen)
			}
			decideSwitch(state, facts, idC, nil)
			decideCommit(state, facts, testTime)
			decideRollback(state, "fuzz", testTime)
			decideRevert(state, facts, testTime)
			decideDeadline(state, facts, testTime)
			decideFallback(state, facts, "celestial-app.service", testTime)
		}
	})
}

func FuzzAnyStateFileIsSafeForEveryVerb(f *testing.F) {
	addStateSeeds(f)

	f.Fuzz(func(t *testing.T, content []byte) {
		device := fuzzFixture(t)
		for _, verb := range fuzzVerbs {
			// Every verb but `select` runs inside a generation that the same state file started
			os.Remove(device.statePath() + ".corrupt")
			device.writeStateBytes(content)
			if err := device.guarded().Select(); err != nil {
				t.Fatalf("select before %s: %v", verb.name, err)
			}
			device.checkGeneration()
			device.writeStateBytes(content)

			err := verb.run(device.guarded())

			if err != nil && !verb.mayRefuse {
				t.Fatalf("%s must never fail because of the state file: %v", verb.name, err)
			}
			device.checkStateFile(content)

			if err := device.guarded().Select(); err != nil {
				t.Fatalf("select after %s: %v", verb.name, err)
			}
			device.checkGeneration()
			device.checkStateFile(nil)
		}
	})
}

func FuzzAnySelectJSONIsSafeForEveryVerb(f *testing.F) {
	f.Add([]byte(`{"id":"` + idC + `","dir":"/x","slot":"pending","data_usable":true,"note":""}`))
	f.Add([]byte(`{"id":"` + idB + `","dir":"/x","slot":"current","data_usable":true,"note":""}`))
	f.Add([]byte(`{"id":"` + idA + `","dir":"/x","slot":"previous","data_usable":true,"note":""}`))
	f.Add([]byte(`{"id":"factory","dir":"/x","slot":"factory","data_usable":false,"note":"why"}`))
	f.Add([]byte(`{"id":"../decoy","dir":"/etc","slot":"current","data_usable":true,"note":""}`))
	f.Add([]byte(`{"id":"decoy","dir":"/etc","slot":"pending"}`))
	f.Add([]byte(`{"id":7,"slot":[]}`))
	f.Add([]byte(``))
	f.Add([]byte("\x00garbage"))

	f.Fuzz(func(t *testing.T, content []byte) {
		device := fuzzFixture(t)
		if err := os.MkdirAll(device.run, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, verb := range fuzzVerbs {
			for _, state := range []string{statePendingOneTry, stateCurrentAndPrevious} {
				device.writeState(tableState(state))
				if err := os.WriteFile(filepath.Join(device.run, selectName), content, 0o644); err != nil {
					t.Fatal(err)
				}

				err := verb.run(device.guarded())

				if err != nil && !verb.mayRefuse {
					t.Fatalf("%s must never fail because of select.json: %v", verb.name, err)
				}
				device.checkStateFile(nil)

				if err := device.guarded().Select(); err != nil {
					t.Fatalf("select after %s: %v", verb.name, err)
				}
				device.checkGeneration()
			}
		}
	})
}

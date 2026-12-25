package release

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

// powerCut is what the file operations of a crash test panic with, so that the verb stops dead between
// two operations exactly as it would when the power goes.
type powerCut struct{}

// cutAfter returns file operations that carry out the first `completed` operations and cut the power
// in place of the next. With torn set, a cut that falls on an atomic write first leaves what a cut in
// the middle of that write leaves: a temporary file holding half the content beside the old file.
func cutAfter(completed int, torn bool, carriedOut *int) hookedFiles {
	return hookedFiles{before: func(operation, path string, content []byte) error {
		if *carriedOut == completed {
			if torn && operation == "WriteAtomically" {
				half := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp-123456")
				if err := os.WriteFile(half, content[:len(content)/2], 0o600); err != nil {
					panic(err)
				}
			}
			panic(powerCut{})
		}
		*carriedOut++
		return nil
	}}
}

// runUntilCut runs the verb with the power cut after `completed` operations. A negative count never
// cuts. It returns how many operations were carried out, whether the power was cut, and the verb's
// own result when it was not.
func runUntilCut(
	f *fixture, verb func(*Selector) error, completed int, torn bool,
) (carriedOut int, cut bool, err error) {
	selector := f.selector()
	selector.useFiles(cutAfter(completed, torn, &carriedOut))
	defer func() {
		if recovered := recover(); recovered != nil {
			if _, isCut := recovered.(powerCut); !isCut {
				panic(recovered)
			}
			cut = true
		}
	}()
	err = verb(selector)
	return carriedOut, false, err
}

// crashScenario is one verb in one situation. prepare brings a fresh device to the moment before it.
type crashScenario struct {
	name    string
	prepare func(f *fixture)
	verb    func(s *Selector) error
}

// pendingRuns brings a device to a generation that runs the pending release C over the current B.
func pendingRuns(f *fixture) {
	f.install(idA, idB, idC)
	f.writeState(tableState(stateCurrentAndPrevious))
	f.mustSelect()
	f.must(f.selector().Switch(idC))
	f.mustSelect()
}

var crashScenarios = []crashScenario{
	{
		name:    "select on a fresh device",
		prepare: func(f *fixture) {},
		verb:    (*Selector).Select,
	},
	{
		name: "select of the current release over the generation before",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.mustSelect()
			f.writeState(tableState(stateCurrentAndPrevious))
		},
		verb: (*Selector).Select,
	},
	{
		name: "select starting a pending release",
		prepare: func(f *fixture) {
			f.install(idA, idB, idC)
			f.writeState(tableState(stateCurrentAndPrevious))
			f.mustSelect()
			f.must(f.selector().Switch(idC))
		},
		verb: (*Selector).Select,
	},
	{
		name: "select giving a pending release its last try",
		prepare: func(f *fixture) {
			pendingRuns(f)
		},
		verb: (*Selector).Select,
	},
	{
		name: "select giving up a pending release that has no tries left",
		prepare: func(f *fixture) {
			pendingRuns(f)
			f.mustSelect()
		},
		verb: (*Selector).Select,
	},
	{
		name: "select giving up a pending release whose directory is short",
		prepare: func(f *fixture) {
			pendingRuns(f)
			shorten(f.t, f.releaseDirectory(idC))
		},
		verb: (*Selector).Select,
	},
	{
		name: "select with a state file full of garbage",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.writeState(tableState(stateCurrentAndPrevious))
			f.mustSelect()
			f.writeStateBytes([]byte("\x00\x13garbage"))
		},
		verb: (*Selector).Select,
	},
	{
		name: "select falling to the previous release",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.writeState(tableState(stateCurrentInBad))
		},
		verb: (*Selector).Select,
	},
	{
		name: "status",
		prepare: func(f *fixture) {
			pendingRuns(f)
		},
		verb: func(s *Selector) error { return s.Status(&bytes.Buffer{}) },
	},
	{
		name: "switch",
		prepare: func(f *fixture) {
			f.install(idA, idB, idC)
			f.writeState(tableState(stateCurrentAndPrevious))
			f.mustSelect()
		},
		verb: func(s *Selector) error { return s.Switch(idC) },
	},
	{
		name: "switch on a fresh device",
		prepare: func(f *fixture) {
			f.install(idC)
		},
		verb: func(s *Selector) error { return s.Switch(idC) },
	},
	{
		name:    "commit",
		prepare: pendingRuns,
		verb:    (*Selector).Commit,
	},
	{
		name:    "rollback",
		prepare: pendingRuns,
		verb:    func(s *Selector) error { return s.Rollback("the dashboard did not answer") },
	},
	{
		name:    "deadline",
		prepare: pendingRuns,
		verb:    (*Selector).Deadline,
	},
	{
		name: "revert",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.writeState(tableState(stateCurrentAndPrevious))
			f.mustSelect()
		},
		verb: (*Selector).Revert,
	},
	{
		name:    "fallback on the pending release",
		prepare: pendingRuns,
		verb:    func(s *Selector) error { return s.Fallback("celestial-app.service") },
	},
	{
		name: "fallback on the current release",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.writeState(tableState(stateCurrentAndPrevious))
			f.mustSelect()
		},
		verb: func(s *Selector) error { return s.Fallback("celestial-app.service") },
	},
	{
		name: "fallback on the previous release",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.writeState(tableState(stateCurrentInBad))
			f.mustSelect()
		},
		verb: func(s *Selector) error { return s.Fallback("celestial-app.service") },
	},
	{
		name: "fallback on the factory release",
		prepare: func(f *fixture) {
			f.install(idA, idB)
			f.writeState(tableState(stateEverythingBad))
			f.mustSelect()
		},
		verb: func(s *Selector) error { return s.Fallback("celestial-app.service") },
	},
}

// TestAPowerCutAfterAnyOperationOfAnyVerbLeavesADeviceThatStarts cuts every verb short after each of
// its file operations in turn. Whatever is left, the state file must be the old one or the new one,
// and the next `select` must choose a release that can start.
func TestAPowerCutAfterAnyOperationOfAnyVerbLeavesADeviceThatStarts(t *testing.T) {
	for _, scenario := range crashScenarios {
		t.Run(scenario.name, func(t *testing.T) {
			reference := newFixture(t)
			scenario.prepare(reference)
			before := reference.stateBytes()
			operations, _, err := runUntilCut(reference, scenario.verb, -1, false)
			if err != nil {
				t.Fatalf("the verb fails even without a power cut: %v", err)
			}
			after := reference.stateBytes()

			allowed := map[string]bool{before: true, after: true}
			if _, err := parseState([]byte(before)); before != absent && err != nil {
				// An unusable file is set aside before anything replaces it
				allowed[absent] = true
			}

			for completed := 0; completed < operations; completed++ {
				for _, torn := range []bool{false, true} {
					// The run directory is memory: it survives a killed selector, not a power cut
					for _, runSurvives := range []bool{true, false} {
						name := fmt.Sprintf("cut after %d of %d operations, torn write %v, run survives %v",
							completed, operations, torn, runSurvives)
						t.Run(name, func(t *testing.T) {
							f := newFixture(t)
							scenario.prepare(f)
							if f.stateBytes() != before {
								t.Fatalf("the scenario does not start the same way twice:\n%s\n%s", before, f.stateBytes())
							}

							_, cut, _ := runUntilCut(f, scenario.verb, completed, torn)
							if !cut {
								t.Fatal("the power was not cut")
							}

							left := f.stateBytes()
							if !allowed[left] {
								t.Fatalf("the state file is neither the old nor the new one:\n%s\nold:\n%s\nnew:\n%s",
									left, before, after)
							}
							if !runSurvives {
								f.must(os.RemoveAll(f.run))
							}

							chosen := f.mustSelect()

							if err := bundle.VerifySizes(chosen.Directory); err != nil {
								t.Fatalf("select chose %+v, which cannot start: %v", chosen, err)
							}
							if _, err := readState(f.statePath()); err != nil {
								t.Fatalf("select left a state file that is unusable: %v", err)
							}
						})
					}
				}
			}
		})
	}
}

func TestEveryCrashScenarioReallyWritesSomething(t *testing.T) {
	for _, scenario := range crashScenarios {
		f := newFixture(t)
		scenario.prepare(f)
		operations, _, err := runUntilCut(f, scenario.verb, -1, false)
		if err != nil || operations < 3 {
			t.Errorf("%s: %d operations, %v; a scenario with nothing to cut tests nothing", scenario.name, operations, err)
		}
	}
}

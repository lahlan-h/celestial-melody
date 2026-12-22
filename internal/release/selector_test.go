package release

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The verbs as the tables below run them.
var (
	commit        = (*Selector).Commit
	revert        = (*Selector).Revert
	deadline      = (*Selector).Deadline
	rollbackWhy   = func(s *Selector) error { return s.Rollback("why") }
	fallbackApp   = func(s *Selector) error { return s.Fallback("celestial-app.service") }
	statusDiscard = func(s *Selector) error { return s.Status(&bytes.Buffer{}) }
)

func switchTo(id string) func(*Selector) error {
	return func(s *Selector) error { return s.Switch(id) }
}

var restartCommands = []string{
	"systemctl reset-failed celestial-*",
	"systemctl restart --no-block celestial-select.service",
}

// refusing returns file operations that fail the operation on the path given and do the rest.
func refusing(operation, path string) hookedFiles {
	return hookedFiles{before: func(attempted, target string, content []byte) error {
		if attempted == operation && target == path {
			return errors.New("no space left on device")
		}
		return nil
	}}
}

func (f *fixture) mustNot(err error, refusal string) {
	f.t.Helper()
	if err == nil || !strings.Contains(err.Error(), refusal) {
		f.t.Fatalf("error = %v, want a refusal containing %q", err, refusal)
	}
}

func (f *fixture) must(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) exists(path string) bool {
	f.t.Helper()
	_, err := os.Lstat(path)
	return err == nil
}

func TestAFreshDeviceRunsTheFactoryReleaseAndWritesNoState(t *testing.T) {
	f := newFixture(t)

	chosen := f.mustSelect()

	want := Selection{ID: FactoryID, Directory: f.factory, Slot: SlotFactory, DataUsable: true}
	if chosen != want {
		t.Fatalf("selection = %+v, want %+v", chosen, want)
	}
	if f.stateBytes() != absent {
		t.Fatalf("a generation with nothing to record wrote the state: %s", f.stateBytes())
	}
	wantLine := "selector: select: chose slot factory (factory) in " + f.factory + ": no release is installed\n"
	if f.log.String() != wantLine {
		t.Fatalf("the journal line does not say what was chosen and why: %q", f.log.String())
	}
}

func TestSelectJSONHasExactlyTheFieldsOfTheContract(t *testing.T) {
	f := newFixture(t)
	f.install(idB)
	f.writeState(tableState(stateOnlyCurrent))
	f.mustSelect()

	content, err := os.ReadFile(filepath.Join(f.run, selectName))
	f.must(err)

	want := `{"id":"` + idB + `","dir":"` + f.releaseDirectory(idB) + `",` +
		`"slot":"current","data_usable":true,"note":""}` + "\n"
	if string(content) != want {
		t.Fatalf("select.json:\n%s\nwant:\n%s", content, want)
	}
}

func TestAReleaseThatIsNeverConfirmedGetsTwoGenerationsAndIsThenRolledBack(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idB, idC)
	f.writeState(tableState(stateCurrentAndPrevious))
	f.mustSelect()

	f.must(f.selector().Switch(idC))

	if !reflect.DeepEqual(f.commands, restartCommands) {
		t.Fatalf("commands = %q, want %q", f.commands, restartCommands)
	}
	if state := f.state(); state.Pending != idC || state.Tries != 2 {
		t.Fatalf("after the switch: %+v, want C pending with 2 tries", state)
	}
	for generation, want := range []struct {
		slot, id string
		tries    int
	}{{SlotPending, idC, 1}, {SlotPending, idC, 0}, {SlotCurrent, idB, 0}, {SlotCurrent, idB, 0}} {
		chosen := f.mustSelect()
		if chosen.Slot != want.slot || chosen.ID != want.id || f.state().Tries != want.tries {
			t.Fatalf("generation %d: %s %s with %d tries left, want %s %s with %d",
				generation+1, chosen.Slot, chosen.ID, f.state().Tries, want.slot, want.id, want.tries)
		}
	}
	want := filled(State{Current: idB, Previous: idA, LastOutcome: &Outcome{
		At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: reasonDidNotStart,
	}})
	if !sameState(f.state(), want) {
		t.Fatalf("state = %s, want the rollback recorded", f.stateBytes())
	}
}

func TestACommitAfterTheFirstGenerationKeepsTheNewReleaseAndRestartsNothing(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idB, idC)
	f.writeState(tableState(stateCurrentAndPrevious))
	f.must(f.selector().Switch(idC))
	f.mustSelect()
	f.commands = nil

	f.must(f.selector().Commit())

	want := filled(State{Current: idC, Previous: idB, LastOutcome: &Outcome{
		At: testTime, From: idB, To: idC, Result: ResultInstalled,
	}})
	if !sameState(f.state(), want) {
		t.Fatalf("state = %s, want C current and B previous", f.stateBytes())
	}
	if len(f.commands) != 0 {
		t.Fatalf("a commit must not restart anything, ran %q", f.commands)
	}
	if chosen := f.mustSelect(); chosen.Slot != SlotCurrent || chosen.ID != idC {
		t.Fatalf("the next generation runs %+v, want C as current", chosen)
	}
	// The deadline of the generation that was committed must now find nothing to do
	f.must(f.selector().Deadline())
	if len(f.commands) != 0 || !sameState(f.state(), want) {
		t.Fatalf("the deadline acted on a committed release: %q, %s", f.commands, f.stateBytes())
	}
}

func TestTheDeadlineRollsAnUnconfirmedReleaseBackAndRestartsTheGeneration(t *testing.T) {
	f := newFixture(t)
	f.install(idB, idC)
	f.writeState(tableState(stateOnlyCurrent))
	f.must(f.selector().Switch(idC))
	f.mustSelect()
	f.commands = nil

	f.must(f.selector().Deadline())

	want := filled(State{Current: idB, LastOutcome: &Outcome{
		At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: "did not confirm within 3 minutes",
	}})
	if !sameState(f.state(), want) {
		t.Fatalf("state = %s, want the rollback recorded", f.stateBytes())
	}
	if !reflect.DeepEqual(f.commands, restartCommands) {
		t.Fatalf("commands = %q, want %q", f.commands, restartCommands)
	}
	if chosen := f.mustSelect(); chosen.Slot != SlotCurrent || chosen.ID != idB {
		t.Fatalf("the next generation runs %+v, want B as current", chosen)
	}
}

func TestRevertSwapsCurrentAndPreviousAndRestartsTheGeneration(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idB)
	f.writeState(tableState(stateCurrentAndPrevious))
	f.mustSelect()

	f.must(f.selector().Revert())

	want := filled(State{Current: idA, Previous: idB, LastOutcome: &Outcome{
		At: testTime, From: idB, To: idA, Result: ResultInstalled, Reason: "reverted by the user",
	}})
	if !sameState(f.state(), want) {
		t.Fatalf("state = %s, want A current and B previous", f.stateBytes())
	}
	if !reflect.DeepEqual(f.commands, restartCommands) {
		t.Fatalf("commands = %q, want %q", f.commands, restartCommands)
	}
	if chosen := f.mustSelect(); chosen.Slot != SlotCurrent || chosen.ID != idA {
		t.Fatalf("the next generation runs %+v, want A as current", chosen)
	}
}

func TestGoingBackAfterAFallbackDoesNotStartTheSameReleaseAgain(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idB)
	f.writeState(tableState(stateCurrentAndPrevious))
	f.mustSelect()
	f.must(f.selector().Fallback("celestial-app.service"))
	if chosen := f.mustSelect(); chosen.ID != idA {
		t.Fatalf("after the fallback %+v runs, want A", chosen)
	}

	f.must(f.selector().Revert())

	if chosen := f.mustSelect(); chosen.Slot != SlotFactory {
		t.Fatalf("going back from A runs %+v, want the factory release", chosen)
	}
}

func TestAReleaseSwitchedToWhileTheFactoryIsForcedGetsItsTrial(t *testing.T) {
	f := newFixture(t)
	f.install(idB, idC)
	f.writeState(tableState(stateOnlyCurrent))
	f.mustSelect()
	// As `provision.sh --factory-only` leaves it, to have the new factory copy run at once
	f.must(os.WriteFile(filepath.Join(f.run, forceFactoryName), nil, 0o644))
	if chosen := f.mustSelect(); chosen.Slot != SlotFactory {
		t.Fatalf("the marker has %+v running, want the factory release", chosen)
	}

	f.must(f.selector().Switch(idC))

	if chosen := f.mustSelect(); chosen.Slot != SlotPending || chosen.ID != idC {
		t.Fatalf("after the switch %+v runs, want C on trial", chosen)
	}
	f.must(f.selector().Commit())
}

func TestFallbackWalksDownFromCurrentToPreviousToFactory(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idB)
	f.writeState(tableState(stateCurrentAndPrevious))

	for step, want := range []struct {
		slot    string
		wantBad []string
	}{{SlotCurrent, []string{idB}}, {SlotPrevious, []string{idB, idA}}} {
		if chosen := f.mustSelect(); chosen.Slot != want.slot {
			t.Fatalf("step %d: running %s, want %s", step, chosen.Slot, want.slot)
		}
		f.commands = nil
		f.must(f.selector().Fallback("celestial-panel.service"))
		if !reflect.DeepEqual(f.state().Bad, want.wantBad) {
			t.Fatalf("step %d: bad = %q, want %q", step, f.state().Bad, want.wantBad)
		}
		if !reflect.DeepEqual(f.commands, restartCommands) {
			t.Fatalf("step %d: commands = %q, want %q", step, f.commands, restartCommands)
		}
	}
	if chosen := f.mustSelect(); chosen.Slot != SlotFactory {
		t.Fatalf("with every release bad the generation runs %+v, want the factory release", chosen)
	}
	if len(f.sleeps) != 0 {
		t.Fatalf("only the factory release waits, slept %v", f.sleeps)
	}
}

func TestFallbackOnAPendingReleaseRollsItBackNamingTheUnit(t *testing.T) {
	f := newFixture(t)
	f.install(idB, idC)
	f.writeState(tableState(stateOnlyCurrent))
	f.must(f.selector().Switch(idC))
	f.mustSelect()
	f.commands = nil

	f.must(f.selector().Fallback("celestial-updater.service"))

	want := filled(State{Current: idB, LastOutcome: &Outcome{
		At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: "celestial-updater.service kept failing",
	}})
	if !sameState(f.state(), want) {
		t.Fatalf("state = %s, want the rollback recorded", f.stateBytes())
	}
	if !reflect.DeepEqual(f.commands, restartCommands) {
		t.Fatalf("commands = %q, want %q", f.commands, restartCommands)
	}
}

func TestFallbackOnTheFactoryReleaseWaitsThenStartsOnlyTheFailedUnitWithoutHoldingTheLock(t *testing.T) {
	f := newFixture(t)
	f.mustSelect()
	selector := f.selector()
	commandsBeforeTheWait := -1
	lockWasFree := false
	selector.Sleep = func(duration time.Duration) {
		f.sleeps = append(f.sleeps, duration)
		commandsBeforeTheWait = len(f.commands)
		// A `select` that came while this one waits must not be held up for 30 seconds
		taken := make(chan struct{})
		go func() {
			if unlock, err := f.selector().lock(); err == nil {
				unlock()
				close(taken)
			}
		}()
		select {
		case <-taken:
			lockWasFree = true
		case <-time.After(5 * time.Second):
		}
	}

	f.must(selector.Fallback("celestial-app.service"))

	if !reflect.DeepEqual(f.sleeps, []time.Duration{30 * time.Second}) {
		t.Fatalf("slept %v, want one wait of 30 s", f.sleeps)
	}
	const unit = "celestial-app.service"
	// A new generation would stop the updater too, perhaps in the middle of the install that is the cure
	startCommands := []string{"systemctl reset-failed " + unit, "systemctl start --no-block " + unit}
	if commandsBeforeTheWait != 0 || !reflect.DeepEqual(f.commands, startCommands) {
		t.Fatalf("want the unit started after the wait; %d commands ran before it, all commands: %q",
			commandsBeforeTheWait, f.commands)
	}
	if !lockWasFree {
		t.Fatal("the lock was held during the wait")
	}
	if f.stateBytes() != absent {
		t.Fatalf("a fallback on the factory release wrote the state: %s", f.stateBytes())
	}
}

func TestSelectRecordsTheTryBeforeItPointsAtThePendingRelease(t *testing.T) {
	f := newFixture(t)
	f.install(idB, idC)
	f.writeState(filled(State{Current: idB, Pending: idC, Tries: 2}))
	var operations []string
	selector := f.selector()
	selector.useFiles(hookedFiles{before: func(operation, path string, content []byte) error {
		operations = append(operations, operation+" "+strings.TrimPrefix(path, filepath.Dir(f.data)+"/"))
		return nil
	}})

	f.must(selector.Select())

	want := []string{
		"MakeDirectories run",
		"MakeDirectories data/state",
		"CreateFlushed data/state/.probe",
		"Remove data/state/.probe",
		"WriteAtomically data/state/release.json",
		"WriteAtomically run/select.json",
		"Remove run/current.new",
		"Symlink run/current.new",
		"Rename run/current",
	}
	if !reflect.DeepEqual(operations, want) {
		t.Fatalf("operations:\n%s\nwant:\n%s", strings.Join(operations, "\n"), strings.Join(want, "\n"))
	}
}

func TestSelectRunsTheFactoryReleaseWhenTheTryCannotBeRecorded(t *testing.T) {
	f := newFixture(t)
	f.install(idB, idC)
	f.writeState(filled(State{Current: idB, Pending: idC, Tries: 2}))
	before := f.stateBytes()
	selector := f.selector()
	selector.useFiles(refusing("WriteAtomically", f.statePath()))

	f.must(selector.Select())

	running := f.running()
	if running == nil || running.Slot != SlotFactory || running.DataUsable {
		t.Fatalf("selection = %+v, want the factory release with data reported unusable", running)
	}
	if !strings.Contains(running.Note, "the release state cannot be written: no space left on device") {
		t.Fatalf("note = %q, want it to say the state could not be written", running.Note)
	}
	if f.stateBytes() != before {
		t.Fatalf("the state changed although it could not be written: %s", f.stateBytes())
	}
}

func TestSelectRunsTheFactoryReleaseWhenGivingUpThePendingReleaseCannotBeRecorded(t *testing.T) {
	f := newFixture(t)
	f.install(idB)
	f.writeState(filled(State{Current: idB, Pending: idC, Tries: 2}))
	selector := f.selector()
	selector.useFiles(refusing("WriteAtomically", f.statePath()))

	f.must(selector.Select())

	if running := f.running(); running == nil || running.Slot != SlotFactory {
		t.Fatalf("selection = %+v, want the factory release", running)
	}
}

func TestSelectChoosesAnIncompleteFactoryReleaseWhenNothingElseExists(t *testing.T) {
	f := newFixture(t)
	shorten(t, f.factory)

	f.must(f.selector().Select())

	running := f.running()
	if running == nil || running.Slot != SlotFactory || running.Directory != f.factory {
		t.Fatalf("selection = %+v, want the factory release", running)
	}
	if !strings.Contains(running.Note, "the factory release is incomplete") {
		t.Fatalf("note = %q, want it to say the factory release is incomplete", running.Note)
	}
	if target, err := os.Readlink(filepath.Join(f.run, currentName)); err != nil || target != f.factory {
		t.Fatalf("symlink = %q, %v; want %s", target, err, f.factory)
	}
}

func TestSelectReplacesTheSymlinkOfTheGenerationBeforeAndLeavesNoTemporaryName(t *testing.T) {
	f := newFixture(t)
	f.install(idB)
	f.mustSelect()
	// A leftover of a select that was killed half-way
	f.must(os.Symlink("/nowhere", filepath.Join(f.run, currentName+".new")))
	f.writeState(tableState(stateOnlyCurrent))

	chosen := f.mustSelect()

	if chosen.Directory != f.releaseDirectory(idB) {
		t.Fatalf("selection = %+v, want release B", chosen)
	}
	entries, err := os.ReadDir(f.run)
	f.must(err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if want := []string{currentName, selectName, lockName}; !reflect.DeepEqual(names, want) {
		t.Fatalf("the run directory holds %q, want %q", names, want)
	}
}

func TestSelectFailsWhenTheRunDirectoryCannotBeCreated(t *testing.T) {
	f := newFixture(t)
	f.must(os.WriteFile(f.run, []byte("a file where the directory should be"), 0o644))

	if err := f.selector().Select(); err == nil {
		t.Fatal("select succeeded without a run directory")
	}
}

func TestSelectFailsAndLeavesNoSelectJSONWhenTheSymlinkCannotBeWritten(t *testing.T) {
	for _, operation := range []struct{ name, target string }{
		{"WriteAtomically", selectName}, {"Symlink", currentName + ".new"}, {"Rename", currentName},
	} {
		t.Run(operation.name, func(t *testing.T) {
			f := newFixture(t)
			f.install(idB, idC)
			f.writeState(tableState(stateOnlyCurrent))
			// The generation before ran a pending release: its select.json must not outlive a
			// failed select, or the factory copy would be taken for that pending release
			f.mustSelect()
			selector := f.selector()
			selector.useFiles(refusing(operation.name, filepath.Join(f.run, operation.target)))

			err := selector.Select()

			if err == nil {
				t.Fatal("select reported success without having written the symlink")
			}
			if f.exists(filepath.Join(f.run, selectName)) {
				t.Fatal("select.json describes a generation that select did not start")
			}
		})
	}
}

// unusableStates are the contents of a state file that no selector ever wrote.
var unusableStates = map[string]string{
	"empty":             "",
	"truncated":         `{"schema":1,"current":"` + idB + `","previous":"` + idA[:20],
	"garbage":           "\x00\xfe\xffnot json at all\x00",
	"wrong shape":       `["` + idB + `"]`,
	"wrong field types": `{"schema":1,"current":7,"bad":"none","tries":"two"}`,
	"a path as current": `{"schema":1,"current":"../../../../etc","tries":0}`,
	"a path as pending": `{"schema":1,"current":"` + idB + `","pending":"../../factory","tries":2}`,
	"a path in bad":     `{"schema":1,"current":"` + idB + `","bad":["/etc/passwd"]}`,
	"an upper case id":  `{"schema":1,"current":"` + strings.ToUpper(idB) + `"}`,
	"a short id":        `{"schema":1,"current":"` + idB[:63] + `"}`,
	"no schema":         `{"current":"` + idB + `"}`,
}

func TestSelectTreatsAnUnusableStateFileAsEmptyAndSetsItAside(t *testing.T) {
	for name, content := range unusableStates {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.install(idA, idB, idC)
			f.writeStateBytes([]byte(content))

			chosen := f.mustSelect()

			if chosen.Slot != SlotFactory || chosen.Directory != f.factory || !chosen.DataUsable {
				t.Fatalf("selection = %+v, want the factory release on usable data", chosen)
			}
			if f.stateBytes() != absent {
				t.Fatalf("the unusable state file is still in place: %q", f.stateBytes())
			}
			aside, err := os.ReadFile(f.statePath() + ".corrupt")
			if err != nil || string(aside) != content {
				t.Fatalf("release.json.corrupt = %q, %v; want the unusable content kept", aside, err)
			}
		})
	}
}

func TestEveryVerbWorksOnAnUnusableStateFileAsOnAnEmptyOne(t *testing.T) {
	verbs := map[string]struct {
		run     func(s *Selector) error
		refusal string
	}{
		"status":   {run: statusDiscard},
		"switch":   {run: switchTo(idC)},
		"commit":   {run: commit, refusal: "no release is pending"},
		"rollback": {run: rollbackWhy, refusal: "no release is pending"},
		"revert":   {run: revert, refusal: "no release to go back to"},
		"deadline": {run: deadline},
		"fallback": {run: fallbackApp},
	}
	for stateName, content := range unusableStates {
		for verbName, verb := range verbs {
			t.Run(verbName+" on "+stateName, func(t *testing.T) {
				f := newFixture(t)
				f.install(idA, idB, idC)
				f.mustSelect()
				f.writeStateBytes([]byte(content))

				err := verb.run(f.selector())

				if verb.refusal == "" {
					f.must(err)
				} else {
					f.mustNot(err, verb.refusal)
				}
				switch verbName {
				case "status":
					if f.stateBytes() != content {
						t.Fatalf("status touched the state file: %q", f.stateBytes())
					}
				case "switch":
					if !sameState(f.state(), filled(State{Pending: idC, Tries: 2})) {
						t.Fatalf("state = %s, want only C pending", f.stateBytes())
					}
				default:
					if f.stateBytes() != absent {
						t.Fatalf("the unusable state file is still in place: %q", f.stateBytes())
					}
				}
			})
		}
	}
}

func TestStatusPrintsTheStateTheRunningSelectionAndWhetherDataIsUsable(t *testing.T) {
	f := newFixture(t)
	var fresh bytes.Buffer
	f.must(f.selector().Status(&fresh))
	wantFresh := `{"schema":1,"current":"","previous":"","pending":"","tries":0,"bad":[],"last_outcome":null,` +
		`"running":null,"data_usable":true}` + "\n"
	if fresh.String() != wantFresh {
		t.Fatalf("status of a fresh device:\n%s\nwant:\n%s", fresh.String(), wantFresh)
	}

	f.install(idA, idB, idC)
	f.writeState(tableState(stateCurrentAndPrevious))
	f.must(f.selector().Switch(idC))
	f.mustSelect()
	f.must(f.selector().Commit())
	var committed bytes.Buffer
	f.must(f.selector().Status(&committed))
	wantCommitted := `{"schema":1,"current":"` + idC + `","previous":"` + idB + `","pending":"","tries":0,"bad":[],` +
		`"last_outcome":{"at":"` + testTime + `","from":"` + idB + `","to":"` + idC + `",` +
		`"result":"installed","reason":""},` +
		`"running":{"id":"` + idC + `","dir":"` + f.releaseDirectory(idC) + `",` +
		`"slot":"pending","data_usable":true,"note":""},` +
		`"data_usable":true}` + "\n"
	if committed.String() != wantCommitted {
		t.Fatalf("status after a commit:\n%s\nwant:\n%s", committed.String(), wantCommitted)
	}
}

func TestStatusReportsUnusableDataAndStillPrintsTheStateItCanRead(t *testing.T) {
	f := newFixture(t)
	f.writeState(tableState(stateOnlyCurrent))
	f.requireMount = true
	var output bytes.Buffer

	f.must(f.selector().Status(&output))

	want := `{"schema":1,"current":"` + idB + `","previous":"","pending":"","tries":0,"bad":[],"last_outcome":null,` +
		`"running":null,"data_usable":false}` + "\n"
	if output.String() != want {
		t.Fatalf("status:\n%s\nwant:\n%s", output.String(), want)
	}
}

func TestStatusIgnoresASelectJSONThatSelectDidNotWrite(t *testing.T) {
	for name, content := range map[string]string{
		"garbage":                 "\x00garbage",
		"an empty file":           "",
		"an unknown slot":         `{"id":"` + idB + `","dir":"/x","slot":"best","data_usable":true,"note":""}`,
		"a path as id":            `{"id":"../../etc","dir":"/x","slot":"current","data_usable":true,"note":""}`,
		"factory id in a slot":    `{"id":"factory","dir":"/x","slot":"pending","data_usable":true,"note":""}`,
		"a release id as factory": `{"id":"` + idB + `","dir":"/x","slot":"factory","data_usable":true,"note":""}`,
		"an array":                `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.must(os.MkdirAll(f.run, 0o755))
			f.must(os.WriteFile(filepath.Join(f.run, selectName), []byte(content), 0o644))
			var output bytes.Buffer

			f.must(f.selector().Status(&output))

			if !strings.Contains(output.String(), `"running":null`) {
				t.Fatalf("status = %s, want running null", output.String())
			}
		})
	}
}

func TestSwitchRefusesAReleaseWhoseContentDoesNotMatchItsManifest(t *testing.T) {
	f := newFixture(t)
	f.install(idB, idC)
	f.writeState(tableState(stateOnlyCurrent))
	// Same size, other content: only the hashes can tell
	app := filepath.Join(f.releaseDirectory(idC), "app")
	content, err := os.ReadFile(app)
	f.must(err)
	content[0] ^= 0xff
	f.must(os.WriteFile(app, content, 0o755))
	before := f.stateBytes()

	err = f.selector().Switch(idC)

	f.mustNot(err, "does not verify: release file app does not match its SHA-256")
	if f.stateBytes() != before || len(f.commands) != 0 {
		t.Fatalf("a refused switch changed the state or ran %q", f.commands)
	}
}

func TestSwitchRefusesIdsThatAreNotReleaseIdsWithoutLookingAtAnyPath(t *testing.T) {
	f := newFixture(t)
	// A whole release sits where a path made from the id would lead
	writeRelease(t, filepath.Join(f.data, "elsewhere"))
	f.must(os.MkdirAll(filepath.Join(f.data, "releases"), 0o755))

	for _, id := range []string{"../elsewhere", "", ".", "factory", idC[:63], strings.ToUpper(idC)} {
		err := f.selector().Switch(id)

		f.mustNot(err, "not 64 lowercase hex characters")
	}
	if f.stateBytes() != absent || len(f.commands) != 0 {
		t.Fatalf("a refused switch wrote %q or ran %q", f.stateBytes(), f.commands)
	}
}

func TestRefusedVerbsLeaveTheStateUntouchedAndRestartNothing(t *testing.T) {
	cases := map[string]struct {
		state   State
		run     func(s *Selector) error
		refusal string
	}{
		"commit without a pending release": {
			tableState(stateCurrentAndPrevious), commit, "no release is pending"},
		"commit of a pending release that is not running yet": {
			tableState(statePendingTwoTries), commit, "not the one running"},
		"rollback without a pending release": {
			tableState(stateCurrentAndPrevious), rollbackWhy, "no release is pending"},
		"revert with nothing installed": {
			tableState(stateEmpty), revert, "no release to go back to"},
		"revert while a release is pending": {
			tableState(statePendingTwoTries), revert, "is pending"},
		"switch while a release is pending": {
			tableState(statePendingTwoTries), switchTo(idA), "already pending"},
		"switch to a release that is not installed": {
			tableState(stateOnlyCurrent), switchTo(strings.Repeat("e", 64)), "does not verify"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.install(idA, idB, idC)
			f.writeState(tableState(stateCurrentAndPrevious))
			f.mustSelect()
			f.writeState(test.state)
			before := f.stateBytes()

			err := test.run(f.selector())

			f.mustNot(err, test.refusal)
			if f.stateBytes() != before || len(f.commands) != 0 {
				t.Fatalf("a refused verb changed the state or ran %q", f.commands)
			}
		})
	}
}

func TestVerbsThatOnlyRecordRefuseWhenTheStateCannotBeWritten(t *testing.T) {
	cases := map[string]struct {
		state State
		run   func(s *Selector) error
	}{
		"switch": {tableState(stateCurrentAndPrevious), switchTo(idC)},
		"commit": {tableState(statePendingOneTry), commit},
		"revert": {tableState(stateCurrentAndPrevious), revert},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.install(idA, idB, idC)
			f.writeState(filled(State{Current: idB, Previous: idA, Pending: idC, Tries: 2}))
			f.mustSelect()
			f.writeState(test.state)
			before := f.stateBytes()
			selector := f.selector()
			selector.useFiles(refusing("WriteAtomically", f.statePath()))

			err := test.run(selector)

			f.mustNot(err, "the release state cannot be written: no space left on device")
			if f.stateBytes() != before || len(f.commands) != 0 {
				t.Fatalf("the verb changed the state or ran %q", f.commands)
			}
			if f.exists(filepath.Join(f.run, forceFactoryName)) {
				t.Fatal("a verb that only records must not force the factory release")
			}
		})
	}
}

func TestVerbsThatTakeAReleaseOutOfServiceForceTheFactoryWhenTheStateCannotBeWritten(t *testing.T) {
	cases := map[string]struct {
		state State
		run   func(s *Selector) error
	}{
		"rollback":            {tableState(statePendingTwoTries), rollbackWhy},
		"deadline":            {tableState(statePendingTwoTries), deadline},
		"fallback on pending": {tableState(statePendingTwoTries), fallbackApp},
		"fallback on current": {tableState(stateCurrentAndPrevious), fallbackApp},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.install(idA, idB, idC)
			f.writeState(test.state)
			f.mustSelect()
			before := f.stateBytes()
			selector := f.selector()
			selector.useFiles(refusing("WriteAtomically", f.statePath()))

			f.must(test.run(selector))

			if f.stateBytes() != before {
				t.Fatalf("the state changed although it could not be written: %s", f.stateBytes())
			}
			if !f.exists(filepath.Join(f.run, forceFactoryName)) {
				t.Fatal("the marker force-factory was not set")
			}
			if !reflect.DeepEqual(f.commands, restartCommands) {
				t.Fatalf("commands = %q, want %q", f.commands, restartCommands)
			}
			if chosen := f.mustSelect(); chosen.Slot != SlotFactory {
				t.Fatalf("the next generation runs %+v, want the factory release", chosen)
			}
		})
	}
}

func TestAFailingReleaseIsTakenOutOfServiceEvenWhenTheDataHasBecomeUnusable(t *testing.T) {
	f := newFixture(t)
	f.install(idB)
	f.writeState(tableState(stateOnlyCurrent))
	f.mustSelect()
	before := f.stateBytes()
	f.requireMount = true

	f.must(f.selector().Fallback("celestial-app.service"))

	if f.stateBytes() != before {
		t.Fatalf("the state was written to data that is unusable: %s", f.stateBytes())
	}
	if !f.exists(filepath.Join(f.run, forceFactoryName)) || !reflect.DeepEqual(f.commands, restartCommands) {
		t.Fatalf("want the marker force-factory and a restart, ran %q", f.commands)
	}
}

func TestTheGenerationRestartsEvenWhenTheFailedUnitsCannotBeReset(t *testing.T) {
	f := newFixture(t)
	f.install(idC)
	selector := f.selector()
	var ran []string
	selector.RunCommand = func(program string, arguments ...string) error {
		ran = append(ran, arguments[0])
		if arguments[0] == "reset-failed" {
			return errors.New("exit status 1")
		}
		return nil
	}

	f.must(selector.Switch(idC))

	if !reflect.DeepEqual(ran, []string{"reset-failed", "restart"}) {
		t.Fatalf("ran %q, want reset-failed and then restart", ran)
	}
}

func TestAVerbFailsWhenTheGenerationCannotBeRestartedButKeepsWhatItRecorded(t *testing.T) {
	f := newFixture(t)
	f.install(idC)
	selector := f.selector()
	selector.RunCommand = func(program string, arguments ...string) error {
		return errors.New("exec: no such file")
	}

	err := selector.Switch(idC)

	f.mustNot(err, "restart the generation: exec: no such file")
	if state := f.state(); state.Pending != idC {
		t.Fatalf("state = %s, want C pending for the next boot", f.stateBytes())
	}
}

func TestDataIsUsableOnlyWhenItExistsIsMountedAndTakesAProbeFile(t *testing.T) {
	inspect := func(f *fixture) Facts {
		return f.selector().inspector.Gather(emptyState())
	}

	t.Run("a writable directory is usable when no mount is required", func(t *testing.T) {
		f := newFixture(t)
		facts := inspect(f)
		if !facts.DataUsable || facts.DataProblem != "" {
			t.Fatalf("facts = %+v, want usable data", facts)
		}
		if f.exists(filepath.Join(f.data, "state", ".probe")) {
			t.Fatal("the probe file was left behind")
		}
	})
	t.Run("a probe file left by a power cut does not matter", func(t *testing.T) {
		f := newFixture(t)
		f.must(os.MkdirAll(filepath.Join(f.data, "state"), 0o755))
		f.must(os.WriteFile(filepath.Join(f.data, "state", ".probe"), []byte("old"), 0o644))
		if facts := inspect(f); !facts.DataUsable {
			t.Fatalf("facts = %+v, want usable data", facts)
		}
	})
	t.Run("a missing directory is unusable", func(t *testing.T) {
		f := newFixture(t)
		f.must(os.Remove(f.data))
		if facts := inspect(f); facts.DataUsable || !strings.Contains(facts.DataProblem, "no such file") {
			t.Fatalf("facts = %+v, want unusable data", facts)
		}
	})
	t.Run("a file in its place is unusable", func(t *testing.T) {
		f := newFixture(t)
		f.must(os.Remove(f.data))
		f.must(os.WriteFile(f.data, nil, 0o644))
		if facts := inspect(f); facts.DataUsable || !strings.Contains(facts.DataProblem, "is not a directory") {
			t.Fatalf("facts = %+v, want unusable data", facts)
		}
	})
	t.Run("a directory that is not a mount point is unusable and is not written to", func(t *testing.T) {
		f := newFixture(t)
		f.requireMount = true
		facts := inspect(f)
		if facts.DataUsable || !strings.Contains(facts.DataProblem, "is not a mount point") {
			t.Fatalf("facts = %+v, want unusable data", facts)
		}
		if f.exists(filepath.Join(f.data, "state")) {
			t.Fatal("the state directory was created on a filesystem that is not the data filesystem")
		}
	})
	t.Run("a state directory that cannot be created is unusable", func(t *testing.T) {
		f := newFixture(t)
		f.must(os.WriteFile(filepath.Join(f.data, "state"), nil, 0o644))
		if facts := inspect(f); facts.DataUsable || facts.DataProblem == "" {
			t.Fatalf("facts = %+v, want unusable data", facts)
		}
	})
	t.Run("a probe file that cannot be created is unusable", func(t *testing.T) {
		f := newFixture(t)
		f.must(os.MkdirAll(filepath.Join(f.data, "state", ".probe", "in-the-way"), 0o755))
		if facts := inspect(f); facts.DataUsable || facts.DataProblem == "" {
			t.Fatalf("facts = %+v, want unusable data", facts)
		}
	})
	t.Run("a probe file that cannot be flushed is unusable", func(t *testing.T) {
		f := newFixture(t)
		selector := f.selector()
		selector.useFiles(refusing("CreateFlushed", filepath.Join(f.data, "state", ".probe")))
		if facts := selector.inspector.Gather(emptyState()); facts.DataUsable || facts.DataProblem == "" {
			t.Fatalf("facts = %+v, want unusable data", facts)
		}
	})
}

func TestARealMountPointIsUsableData(t *testing.T) {
	// The memory filesystem every Linux has is the one real mount point a test may write to
	const mounted = "/dev/shm"
	mountInfo, err := os.Stat(mounted)
	if err != nil {
		t.Skipf("no %s here: %v", mounted, err)
	}
	parentInfo, err := os.Stat(filepath.Dir(mounted))
	if err != nil {
		t.Skip(err)
	}
	if mountInfo.Sys().(*syscall.Stat_t).Dev == parentInfo.Sys().(*syscall.Stat_t).Dev {
		t.Skipf("%s is not a mount point here", mounted)
	}
	stateDirectory := filepath.Join(mounted, "state")
	if _, err := os.Lstat(stateDirectory); err == nil {
		t.Skipf("%s exists and is not this test's to touch", stateDirectory)
	}
	t.Cleanup(func() { os.RemoveAll(stateDirectory) })

	f := newFixture(t)
	f.data = mounted
	f.requireMount = true

	facts := f.selector().inspector.Gather(emptyState())

	if !facts.DataUsable {
		t.Fatalf("a mounted, writable filesystem was judged unusable: %s", facts.DataProblem)
	}
}

func TestTheFactsNameOnlyReleasesWhoseDirectoriesAreWhole(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idC)
	shorten(t, f.releaseDirectory(idC))
	f.mustSelect()
	f.must(os.WriteFile(filepath.Join(f.run, forceFactoryName), nil, 0o644))

	facts := f.selector().inspector.Gather(tableState(statePendingTwoTries))

	if want := map[string]string{idA: f.releaseDirectory(idA)}; !reflect.DeepEqual(facts.Complete, want) {
		t.Fatalf("complete = %v, want only A (B is missing, C is short)", facts.Complete)
	}
	if !facts.ForceFactory || facts.Factory != f.factory || facts.FactoryProblem != "" {
		t.Fatalf("facts = %+v, want the marker seen and a whole factory release", facts)
	}
	if facts.Running == nil || facts.Running.Slot != SlotFactory {
		t.Fatalf("running = %+v, want the factory selection", facts.Running)
	}
}

func TestAVerbWaitsForTheVerbThatHoldsTheLock(t *testing.T) {
	f := newFixture(t)
	f.mustSelect()
	unlock, err := f.selector().lock()
	f.must(err)
	finished := make(chan error, 1)
	selector := f.selector()

	go func() { finished <- selector.Deadline() }()

	select {
	case <-finished:
		t.Fatal("the verb ran while another held the lock")
	case <-time.After(200 * time.Millisecond):
	}
	unlock()
	select {
	case err := <-finished:
		f.must(err)
	case <-time.After(5 * time.Second):
		t.Fatal("the verb did not run after the lock was released")
	}
}

func TestAKeptReleaseWhoseFilesWereDamagedIsSaidOnceToHaveBeenLeft(t *testing.T) {
	f := newFixture(t)
	f.install(idA, idB)
	installed := &Outcome{At: testTime, From: idA, To: idB, Result: ResultInstalled}
	f.writeState(filled(State{Current: idB, Previous: idA, LastOutcome: installed}))
	shorten(t, f.releaseDirectory(idB))

	if chosen := f.mustSelect(); chosen.ID != idA {
		t.Fatalf("select chose %+v, want the previous release", chosen)
	}
	want := filled(State{Current: idB, Previous: idA, Bad: []string{idB}, LastOutcome: &Outcome{
		At: testTime, From: idA, To: idB, Result: ResultRolledBack, Reason: reasonDamaged,
	}})
	if state := f.state(); !sameState(state, want) {
		t.Fatalf("state = %+v (outcome %+v), want %+v (outcome %+v)", state, state.LastOutcome, want, want.LastOutcome)
	}

	// Every start after that finds it again, and must not wear the card
	before := f.stateBytes()
	decided := decideSelect(f.state(), f.selector().inspector.Gather(f.state()), "2024-03-09T00:00:00Z")
	if decided.write || f.mustSelect().ID != idA || f.stateBytes() != before {
		t.Error("the next start recorded it again")
	}
}

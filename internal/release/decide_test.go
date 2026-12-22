package release

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"testing"
)

// usableFacts are the facts of a healthy device on which the given releases are installed whole.
func usableFacts(complete ...string) Facts {
	facts := Facts{DataUsable: true, Complete: map[string]string{}, Factory: "/factory"}
	for _, id := range complete {
		facts.Complete[id] = "/releases/" + id
	}
	return facts
}

func (facts Facts) runningFrom(slot, id string) Facts {
	facts.Running = &Selection{ID: id, Directory: "/releases/" + id, Slot: slot, DataUsable: true}
	return facts
}

func (facts Facts) withUnusableData(problem string) Facts {
	facts.DataUsable = false
	facts.DataProblem = problem
	return facts
}

func rowFacts(row selectRow, condition selectCondition) Facts {
	state := tableState(row.state)
	facts := usableFacts()
	for _, id := range []string{state.Pending, state.Current, state.Previous} {
		if id != "" && directoryCondition(row.directories, state, id) == "valid" {
			facts.Complete[id] = "/releases/" + id
		}
	}
	facts.ForceFactory = condition.forceFactory
	switch condition.data {
	case dataNotMounted:
		facts = facts.withUnusableData("/data is not a mount point")
	case dataReadOnly:
		facts = facts.withUnusableData("open /data/state/.probe: read-only file system")
	}
	return facts
}

// rowState is the state a row of the select table expects afterwards.
func rowState(row selectRow) State {
	before := tableState(row.state)
	after := before
	after.Pending = row.pending
	after.Tries = row.tries
	if row.rolledBack != "" {
		after.LastOutcome = &Outcome{
			At: testTime, From: before.Current, To: before.Pending, Result: ResultRolledBack, Reason: row.rolledBack,
		}
	}

	// A damaged release that would otherwise have run is marked bad, and the first of them is the outcome
	runs := map[string]string{SlotPrevious: before.Previous}[row.slot]
	for _, id := range []string{before.Current, before.Previous} {
		if row.slot == SlotPending || id == "" || id == slotID(row.slot) {
			break
		}
		if before.isBad(id) || directoryCondition(row.directories, before, id) == "valid" {
			continue
		}
		after.Bad = append(after.badWithout(id), id)
		if after.LastOutcome == nil {
			after.LastOutcome = &Outcome{
				At: testTime, From: runs, To: id, Result: ResultRolledBack, Reason: reasonDamaged,
			}
		}
	}
	return after
}

func TestSelectDecisionFollowsTheTable(t *testing.T) {
	for _, row := range selectTable {
		for _, condition := range selectConditions {
			name := fmt.Sprintf("%s, %s, %s, force-factory %v",
				row.state, row.directories, condition.data, condition.forceFactory)
			t.Run(name, func(t *testing.T) {
				state := tableState(row.state)
				decided := decideSelect(state, rowFacts(row, condition), testTime)

				if !sameState(state, tableState(row.state)) {
					t.Fatal("the decision changed the state it was given")
				}

				if !condition.followsRow {
					want := Selection{
						ID: FactoryID, Directory: "/factory", Slot: SlotFactory, DataUsable: condition.data == dataUsable,
						Note: decided.selection.Note,
					}
					if decided.selection != want {
						t.Fatalf("selection = %+v, want the factory release", decided.selection)
					}
					if decided.selection.Note == "" {
						t.Fatal("the factory release was forced without a note saying why")
					}
					if decided.write || !sameState(decided.state, state) {
						t.Fatalf("the state must stay untouched, got write=%v state=%+v", decided.write, decided.state)
					}
					return
				}

				directory := "/factory"
				if row.slot != SlotFactory {
					directory = "/releases/" + slotID(row.slot)
				}
				want := Selection{
					ID: slotID(row.slot), Directory: directory, Slot: row.slot, DataUsable: true,
					Note: decided.selection.Note,
				}
				if decided.selection != want {
					t.Fatalf("selection = %+v, want %+v", decided.selection, want)
				}

				wantState := rowState(row)
				if !sameState(decided.state, wantState) {
					t.Fatalf("state = %+v (outcome %+v), want %+v (outcome %+v)",
						decided.state, decided.state.LastOutcome, wantState, wantState.LastOutcome)
				}
				if decided.write != !sameState(wantState, state) {
					t.Fatalf("write = %v, but the state changed: %v", decided.write, !sameState(wantState, state))
				}

				// The note is empty exactly when the first choice of a healthy device runs
				unremarkable := row.rolledBack == "" &&
					(row.slot == SlotPending || row.slot == SlotCurrent || state.Current == "")
				if unremarkable != (decided.selection.Note == "") {
					t.Fatalf("note = %q, want it empty: %v", decided.selection.Note, unremarkable)
				}
				if decided.why == "" {
					t.Fatal("the decision gives no reason for the journal")
				}
			})
		}
	}
}

func TestSelectTableCoversEveryStateAndDirectoryCondition(t *testing.T) {
	states := []string{
		stateEmpty, stateOnlyCurrent, stateCurrentAndPrevious, statePendingTwoTries, statePendingOneTry,
		statePendingNoTries, statePendingInBad, stateCurrentInBad, stateEverythingBad,
	}
	kinds := []directoryKind{allValid, firstMissing, firstShort, allMissing, allShort}

	rows := map[string]int{}
	for _, row := range selectTable {
		rows[row.state+"/"+string(row.directories)]++
	}
	for _, state := range states {
		for _, kind := range kinds {
			if rows[state+"/"+string(kind)] != 1 {
				t.Errorf("the table has %d rows for %s with %s, want 1", rows[state+"/"+string(kind)], state, kind)
			}
		}
	}
	if len(selectTable) != len(states)*len(kinds) {
		t.Errorf("the table has %d rows, want %d", len(selectTable), len(states)*len(kinds))
	}
}

func TestSelectChoosesAnIncompleteFactoryReleaseWhenThereIsNothingElseAndSaysSo(t *testing.T) {
	facts := usableFacts()
	facts.FactoryProblem = "release file panel is 3 bytes, the manifest says 30"

	decided := decideSelect(tableState(stateOnlyCurrent), facts, testTime)

	if decided.selection.Slot != SlotFactory || decided.selection.Directory != "/factory" {
		t.Fatalf("selection = %+v, want the factory release", decided.selection)
	}
	for _, expected := range []string{
		"current release " + idB + " is incomplete", "factory release is incomplete", "panel is 3 bytes",
	} {
		if !strings.Contains(decided.selection.Note, expected) {
			t.Errorf("note = %q, want it to contain %q", decided.selection.Note, expected)
		}
	}
}

func TestSelectPrefersAWholeReleaseOverAnIncompleteFactoryRelease(t *testing.T) {
	facts := usableFacts(idB)
	facts.FactoryProblem = "open manifest: no such file"

	decided := decideSelect(tableState(stateOnlyCurrent), facts, testTime)

	if decided.selection.Slot != SlotCurrent || decided.selection.Note != "" {
		t.Fatalf("selection = %+v, want the current release without a note", decided.selection)
	}
}

func TestSwitchDecision(t *testing.T) {
	missing := errors.New("open manifest: no such file or directory")
	cases := []struct {
		name    string
		state   State
		facts   Facts
		id      string
		problem error
		// refusal is part of the refusal's text, or "" when the switch is accepted with wantBad.
		refusal string
		wantBad []string
	}{
		{name: "a fresh device accepts its first release",
			state: tableState(stateEmpty), facts: usableFacts(), id: idC, wantBad: []string{}},
		{name: "a device with a current release accepts a new one",
			state: tableState(stateOnlyCurrent), facts: usableFacts(idB), id: idC, wantBad: []string{}},
		{name: "a device with current and previous accepts a new one",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB), id: idC, wantBad: []string{}},
		{name: "a release that was marked bad is forgiven when it is switched to again",
			state: filled(State{Current: idB, Bad: []string{idC, idA}}), facts: usableFacts(idB), id: idC,
			wantBad: []string{idA}},
		{name: "the bad mark of another release stays",
			state: tableState(stateCurrentInBad), facts: usableFacts(idA, idB), id: idC, wantBad: []string{idB}},
		{name: "the current release itself may be switched to",
			state: tableState(stateOnlyCurrent), facts: usableFacts(idB), id: idB, wantBad: []string{}},

		{name: "a second pending release is refused",
			state: tableState(statePendingTwoTries), facts: usableFacts(idA, idB, idC), id: idA,
			refusal: "already pending"},
		{name: "a pending release without tries still blocks until select clears it",
			state: tableState(statePendingNoTries), facts: usableFacts(idA, idB, idC), id: idA,
			refusal: "already pending"},
		{name: "a pending release listed in bad still blocks until select clears it",
			state: tableState(stateEverythingBad), facts: usableFacts(idA, idB, idC), id: idA,
			refusal: "already pending"},
		{name: "a release whose directory is missing or damaged is refused",
			state: tableState(stateOnlyCurrent), facts: usableFacts(idB), id: idC, problem: missing,
			refusal: "does not verify: open manifest"},
		{name: "data that is not mounted refuses",
			state: tableState(stateOnlyCurrent), facts: usableFacts(idB).withUnusableData("/data is not a mount point"),
			id: idC, refusal: "unusable: /data is not a mount point"},
		{name: "read-only data refuses",
			state: tableState(stateOnlyCurrent), facts: usableFacts(idB).withUnusableData("read-only file system"),
			id: idC, refusal: "unusable: read-only file system"},

		{name: "an empty id is refused", state: tableState(stateEmpty), facts: usableFacts(), id: "",
			refusal: "not 64 lowercase hex"},
		{name: "the word factory is refused", state: tableState(stateEmpty), facts: usableFacts(), id: "factory",
			refusal: "not 64 lowercase hex"},
		{name: "a path is refused", state: tableState(stateEmpty), facts: usableFacts(), id: "../../etc/passwd",
			refusal: "not 64 lowercase hex"},
		{name: "63 characters are refused", state: tableState(stateEmpty), facts: usableFacts(), id: idC[:63],
			refusal: "not 64 lowercase hex"},
		{name: "65 characters are refused", state: tableState(stateEmpty), facts: usableFacts(), id: idC + "c",
			refusal: "not 64 lowercase hex"},
		{name: "upper case hex is refused", state: tableState(stateEmpty), facts: usableFacts(),
			id: strings.ToUpper(idC), refusal: "not 64 lowercase hex"},
		{name: "64 characters holding a slash are refused", state: tableState(stateEmpty), facts: usableFacts(),
			id: idC[:60] + "/../", refusal: "not 64 lowercase hex"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decided, err := decideSwitch(test.state, test.facts, test.id, test.problem)

			if test.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), test.refusal) {
					t.Fatalf("error = %v, want a refusal containing %q", err, test.refusal)
				}
				if decided.write || decided.restart {
					t.Fatalf("a refused switch must do nothing, got %+v", decided)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}

			want := test.state
			want.Pending = test.id
			want.Tries = 2
			want.Bad = test.wantBad
			if !sameState(decided.state, want) {
				t.Fatalf("state = %+v, want %+v", decided.state, want)
			}
			if !decided.write || !decided.restart || decided.startUnit != "" || decided.orFactory {
				t.Fatalf("a switch writes the state and restarts the generation, got %+v", decided)
			}
		})
	}
}

func TestCommitDecision(t *testing.T) {
	installed := func(from, to string) *Outcome {
		return &Outcome{At: testTime, From: from, To: to, Result: ResultInstalled}
	}
	cases := []struct {
		name    string
		state   State
		facts   Facts
		refusal string
		want    State
	}{
		{name: "the running pending release becomes current and the old current becomes previous",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idC),
			want: filled(State{Current: idC, Previous: idB, LastOutcome: installed(idB, idC)})},
		{name: "a release confirmed on its second try is committed just the same",
			state: tableState(statePendingNoTries), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idC),
			want: filled(State{Current: idC, Previous: idB, LastOutcome: installed(idB, idC)})},
		{name: "the first release of a device has no previous one",
			state: filled(State{Pending: idC, Tries: 1}), facts: usableFacts(idC).runningFrom(SlotPending, idC),
			want: filled(State{Current: idC, LastOutcome: installed("", idC)})},
		{name: "a commit forgives every bad mark, and keeps no failing release to go back to",
			state: filled(State{Current: idB, Previous: idA, Pending: idC, Tries: 1, Bad: []string{idA, idB}}),
			facts: usableFacts(idC).runningFrom(SlotPending, idC),
			want:  filled(State{Current: idC, LastOutcome: installed(idB, idC)})},
		{name: "an old current that kept failing is not kept as the way back, the release before it is",
			state: filled(State{Current: idB, Previous: idA, Pending: idC, Tries: 1, Bad: []string{idB}}),
			facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idC),
			want:  filled(State{Current: idC, Previous: idA, LastOutcome: installed(idB, idC)})},
		{name: "a current release tried again keeps its previous one",
			state: filled(State{Current: idB, Previous: idA, Pending: idB, Tries: 1}),
			facts: usableFacts(idA, idB).runningFrom(SlotPending, idB),
			want:  filled(State{Current: idB, Previous: idA, LastOutcome: installed(idB, idB)})},
		{name: "a previous release tried again swaps places with the current one",
			state: filled(State{Current: idB, Previous: idA, Pending: idA, Tries: 1}),
			facts: usableFacts(idA, idB).runningFrom(SlotPending, idA),
			want:  filled(State{Current: idA, Previous: idB, LastOutcome: installed(idB, idA)})},

		{name: "nothing pending is refused",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB).runningFrom(SlotCurrent, idB),
			refusal: "no release is pending"},
		{name: "an empty state is refused",
			state: tableState(stateEmpty), facts: usableFacts(), refusal: "no release is pending"},
		{name: "a pending release that is not yet running is refused",
			state: tableState(statePendingTwoTries), facts: usableFacts(idA, idB, idC).runningFrom(SlotCurrent, idB),
			refusal: "not the one running"},
		{name: "a different release running as pending is refused",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idA),
			refusal: "not the one running"},
		{name: "the pending id running under another slot name is refused",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC).runningFrom(SlotCurrent, idC),
			refusal: "not the one running"},
		{name: "the factory release running is refused",
			state:   tableState(statePendingOneTry),
			facts:   usableFacts(idA, idB, idC).runningFrom(SlotFactory, FactoryID),
			refusal: "not the one running"},
		{name: "no select.json is refused",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC), refusal: "not the one running"},
		{name: "data that is not mounted refuses",
			state:   tableState(statePendingOneTry),
			facts:   usableFacts(idC).runningFrom(SlotPending, idC).withUnusableData("/data is not a mount point"),
			refusal: "unusable: /data is not a mount point"},
		{name: "read-only data refuses",
			state:   tableState(statePendingOneTry),
			facts:   usableFacts(idC).runningFrom(SlotPending, idC).withUnusableData("read-only file system"),
			refusal: "unusable: read-only file system"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decided, err := decideCommit(test.state, test.facts, testTime)

			if test.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), test.refusal) {
					t.Fatalf("error = %v, want a refusal containing %q", err, test.refusal)
				}
				if decided.write || decided.restart {
					t.Fatalf("a refused commit must do nothing, got %+v", decided)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if !sameState(decided.state, test.want) {
				t.Fatalf("state = %+v (outcome %+v), want %+v", decided.state, decided.state.LastOutcome, test.want)
			}
			if !decided.write || decided.restart || decided.startUnit != "" || decided.orFactory {
				t.Fatalf("a commit writes the state and restarts nothing, got %+v", decided)
			}
		})
	}
}

func TestRollbackDecision(t *testing.T) {
	const reason = "the dashboard did not answer"
	rolledBack := &Outcome{At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: reason}
	cases := []struct {
		name    string
		state   State
		refused bool
		want    State
	}{
		{name: "a pending release with tries left is given up", state: tableState(statePendingTwoTries),
			want: filled(State{Current: idB, Previous: idA, LastOutcome: rolledBack})},
		{name: "a pending release on its last try is given up", state: tableState(statePendingNoTries),
			want: filled(State{Current: idB, Previous: idA, LastOutcome: rolledBack})},
		{name: "the bad list stays as it was", state: tableState(stateEverythingBad),
			want: filled(State{Current: idB, Previous: idA, Bad: []string{idA, idB, idC}, LastOutcome: rolledBack})},
		{name: "an empty state has nothing to roll back", state: tableState(stateEmpty), refused: true},
		{name: "only a current release has nothing to roll back", state: tableState(stateOnlyCurrent), refused: true},
		{name: "current and previous have nothing to roll back", state: tableState(stateCurrentAndPrevious), refused: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decided, err := decideRollback(test.state, reason, testTime)

			if test.refused {
				if err == nil || !strings.Contains(err.Error(), "no release is pending") {
					t.Fatalf("error = %v, want the refusal that no release is pending", err)
				}
				if decided.write || decided.restart {
					t.Fatalf("a refused rollback must do nothing, got %+v", decided)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if !sameState(decided.state, test.want) {
				t.Fatalf("state = %+v (outcome %+v), want %+v", decided.state, decided.state.LastOutcome, test.want)
			}
			if !decided.write || !decided.restart || !decided.orFactory || decided.startUnit != "" {
				t.Fatalf("a rollback writes, restarts, and forces the factory if it cannot write; got %+v", decided)
			}
		})
	}
}

func TestRevertDecision(t *testing.T) {
	reverted := func(from, to string) *Outcome {
		return &Outcome{At: testTime, From: from, To: to, Result: ResultInstalled, Reason: reasonReverted}
	}
	cases := []struct {
		name    string
		state   State
		facts   Facts
		refusal string
		want    State
	}{
		{name: "current and previous change places",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB),
			want: filled(State{Current: idA, Previous: idB, LastOutcome: reverted(idB, idA)})},
		{name: "a bad current release changes places and keeps its mark",
			state: tableState(stateCurrentInBad), facts: usableFacts(idA, idB),
			want: filled(State{Current: idA, Previous: idB, Bad: []string{idB}, LastOutcome: reverted(idB, idA)})},
		{name: "a current release with a missing directory can still be left",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA),
			want: filled(State{Current: idA, Previous: idB, LastOutcome: reverted(idB, idA)})},

		{name: "a device that already fell back to the previous release leaves that one for the factory release",
			state: tableState(stateCurrentInBad), facts: usableFacts(idA, idB).runningFrom(SlotPrevious, idA),
			want: filled(State{Current: idB, Previous: idA, Bad: []string{idB, idA}, LastOutcome: reverted(idA, "")})},

		{name: "an empty state is refused",
			state: tableState(stateEmpty), facts: usableFacts(), refusal: "no release to go back to"},
		{name: "a device that is already back on the factory release is refused",
			state: filled(State{Current: idB, Bad: []string{idB}}), facts: usableFacts(idB),
			refusal: "no release to go back to"},
		{name: "the first installed release is left for the factory release",
			state: tableState(stateOnlyCurrent), facts: usableFacts(idB),
			want: filled(State{Current: idB, Bad: []string{idB}, LastOutcome: reverted(idB, "")})},
		{name: "a pending release refuses",
			state: tableState(statePendingTwoTries), facts: usableFacts(idA, idB, idC), refusal: "is pending"},
		{name: "a pending release without tries refuses",
			state: tableState(statePendingNoTries), facts: usableFacts(idA, idB, idC), refusal: "is pending"},
		{name: "a previous release whose directory is missing or short is passed over for the factory release",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idB),
			want: filled(State{Current: idB, Previous: idA, Bad: []string{idB}, LastOutcome: reverted(idB, "")})},
		{name: "a previous release marked bad is passed over for the factory release",
			state: filled(State{Current: idB, Previous: idA, Bad: []string{idA}}), facts: usableFacts(idA, idB),
			want: filled(State{Current: idB, Previous: idA, Bad: []string{idA, idB}, LastOutcome: reverted(idB, "")})},
		{name: "data that is not mounted refuses",
			state:   tableState(stateCurrentAndPrevious),
			facts:   usableFacts(idA, idB).withUnusableData("/data is not a mount point"),
			refusal: "unusable: /data is not a mount point"},
		{name: "read-only data refuses",
			state:   tableState(stateCurrentAndPrevious),
			facts:   usableFacts(idA, idB).withUnusableData("read-only file system"),
			refusal: "unusable: read-only file system"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decided, err := decideRevert(test.state, test.facts, testTime)

			if test.refusal != "" {
				if err == nil || !strings.Contains(err.Error(), test.refusal) {
					t.Fatalf("error = %v, want a refusal containing %q", err, test.refusal)
				}
				if decided.write || decided.restart {
					t.Fatalf("a refused revert must do nothing, got %+v", decided)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if !sameState(decided.state, test.want) {
				t.Fatalf("state = %+v (outcome %+v), want %+v", decided.state, decided.state.LastOutcome, test.want)
			}
			if !decided.write || !decided.restart || decided.startUnit != "" || decided.orFactory {
				t.Fatalf("a revert writes the state and restarts the generation, got %+v", decided)
			}
		})
	}
}

func TestDeadlineDecision(t *testing.T) {
	notConfirmed := &Outcome{At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: reasonNotConfirmed}
	cases := []struct {
		name  string
		state State
		facts Facts
		// rollsBack is whether the pending release is given up. Otherwise nothing at all may happen.
		rollsBack bool
	}{
		{name: "an unconfirmed pending release that is running is rolled back",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idC),
			rollsBack: true},
		{name: "an unconfirmed pending release on its last try is rolled back",
			state: tableState(statePendingNoTries), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idC),
			rollsBack: true},
		{name: "it is rolled back even when the data has become unusable",
			state:     tableState(statePendingOneTry),
			facts:     usableFacts(idC).runningFrom(SlotPending, idC).withUnusableData("read-only file system"),
			rollsBack: true},

		{name: "a release committed in time is left alone",
			state: filled(State{Current: idC, Previous: idB}), facts: usableFacts(idB, idC).runningFrom(SlotPending, idC)},
		{name: "a release already rolled back is left alone",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB).runningFrom(SlotPending, idC)},
		{name: "another release pending than the one running is left alone",
			state: tableState(statePendingTwoTries), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idA)},
		{name: "a pending release that has not started yet is left alone",
			state: tableState(statePendingTwoTries), facts: usableFacts(idA, idB, idC).runningFrom(SlotCurrent, idB)},
		{name: "a current release running is left alone",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB).runningFrom(SlotCurrent, idB)},
		{name: "a previous release running is left alone",
			state: tableState(stateCurrentInBad), facts: usableFacts(idA, idB).runningFrom(SlotPrevious, idA)},
		{name: "the factory release running is left alone",
			state: tableState(statePendingTwoTries), facts: usableFacts().runningFrom(SlotFactory, FactoryID)},
		{name: "an empty state is left alone",
			state: tableState(stateEmpty), facts: usableFacts().runningFrom(SlotFactory, FactoryID)},
		{name: "no select.json means nothing is done",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC)},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decided := decideDeadline(test.state, test.facts, testTime)

			if !test.rollsBack {
				if decided.write || decided.restart || decided.startUnit != "" || !sameState(decided.state, test.state) {
					t.Fatalf("the deadline must do nothing here, got %+v", decided)
				}
				return
			}
			want := filled(State{Current: idB, Previous: idA, LastOutcome: notConfirmed})
			if !sameState(decided.state, want) {
				t.Fatalf("state = %+v (outcome %+v), want %+v", decided.state, decided.state.LastOutcome, want)
			}
			if !decided.write || !decided.restart || !decided.orFactory || decided.startUnit != "" {
				t.Fatalf("the deadline writes, restarts, and forces the factory if it cannot write; got %+v", decided)
			}
		})
	}
}

func TestFallbackDecision(t *testing.T) {
	const unit = "celestial-app.service"
	keptFailing := &Outcome{At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: unit + " kept failing"}
	failedLater := func(back, failed string) *Outcome {
		return &Outcome{At: testTime, From: back, To: failed, Result: ResultRolledBack,
			Reason: "it worked at first, but then " + unit + " kept failing"}
	}
	cases := []struct {
		name  string
		state State
		facts Facts
		// want is the state afterwards; wantWrite and startsUnitAlone say what else the decision holds.
		want            State
		wantWrite       bool
		startsUnitAlone bool
	}{
		{name: "a failing pending release is rolled back",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC).runningFrom(SlotPending, idC),
			want: filled(State{Current: idB, Previous: idA, LastOutcome: keptFailing}), wantWrite: true},
		{name: "a failing current release is marked bad",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB).runningFrom(SlotCurrent, idB),
			want:      filled(State{Current: idB, Previous: idA, Bad: []string{idB}, LastOutcome: failedLater(idA, idB)}),
			wantWrite: true},
		{name: "a failing current release is marked bad while another release is pending",
			state: tableState(statePendingTwoTries), facts: usableFacts(idA, idB, idC).runningFrom(SlotCurrent, idB),
			want: filled(State{Current: idB, Previous: idA, Pending: idC, Tries: 2, Bad: []string{idB},
				LastOutcome: failedLater(idA, idB)}),
			wantWrite: true},
		{name: "a failing previous release is marked bad too",
			state: tableState(stateCurrentInBad), facts: usableFacts(idA, idB).runningFrom(SlotPrevious, idA),
			want:      filled(State{Current: idB, Previous: idA, Bad: []string{idB, idA}, LastOutcome: failedLater("", idA)}),
			wantWrite: true},
		{name: "a release committed during this generation still runs as pending and is marked bad",
			state: filled(State{Current: idC, Previous: idB}), facts: usableFacts(idB, idC).runningFrom(SlotPending, idC),
			want:      filled(State{Current: idC, Previous: idB, Bad: []string{idC}, LastOutcome: failedLater(idB, idC)}),
			wantWrite: true},
		{name: "a release that is already marked bad is not listed twice",
			state: tableState(stateCurrentInBad), facts: usableFacts(idA, idB).runningFrom(SlotCurrent, idB),
			want:      filled(State{Current: idB, Previous: idA, Bad: []string{idB}, LastOutcome: failedLater(idA, idB)}),
			wantWrite: true},
		{name: "a failing release is marked bad even when the data has become unusable",
			state: tableState(stateOnlyCurrent),
			facts: usableFacts(idB).runningFrom(SlotCurrent, idB).withUnusableData("read-only file system"),
			want:  filled(State{Current: idB, Bad: []string{idB}, LastOutcome: failedLater("", idB)}), wantWrite: true},

		{name: "a release the state no longer names only restarts the generation",
			state: tableState(stateCurrentAndPrevious), facts: usableFacts(idA, idB).runningFrom(SlotPending, idC),
			want: tableState(stateCurrentAndPrevious)},
		{name: "a failing unit of the factory release is started again by itself",
			state: tableState(stateEverythingBad), facts: usableFacts().runningFrom(SlotFactory, FactoryID),
			want: tableState(stateEverythingBad), startsUnitAlone: true},
		{name: "a failing unit of the factory release on an empty device is started again by itself",
			state: tableState(stateEmpty), facts: usableFacts().runningFrom(SlotFactory, FactoryID),
			want: tableState(stateEmpty), startsUnitAlone: true},
		{name: "no select.json is treated like the factory release",
			state: tableState(statePendingOneTry), facts: usableFacts(idA, idB, idC),
			want: tableState(statePendingOneTry), startsUnitAlone: true},
		{name: "a running id that is not a release id is treated like the factory release",
			state: tableState(stateEmpty), facts: usableFacts().runningFrom(SlotCurrent, ""),
			want: tableState(stateEmpty), startsUnitAlone: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			decided := decideFallback(test.state, test.facts, unit, testTime)

			if !sameState(decided.state, test.want) {
				t.Fatalf("state = %+v (outcome %+v), want %+v", decided.state, decided.state.LastOutcome, test.want)
			}
			if decided.restart == test.startsUnitAlone || (decided.startUnit == unit) != test.startsUnitAlone {
				t.Fatalf("restart=%v startUnit=%q: want either a new generation or the unit alone (%v)",
					decided.restart, decided.startUnit, test.startsUnitAlone)
			}
			if decided.write != test.wantWrite || decided.orFactory != test.wantWrite {
				t.Fatalf("write=%v orFactory=%v, want both %v", decided.write, decided.orFactory, test.wantWrite)
			}
			if !strings.Contains(decided.why, unit) {
				t.Fatalf("why = %q, want it to name the unit", decided.why)
			}
		})
	}
}

func TestThreeGenerationsOfAnUnconfirmedReleaseEndOnTheCurrentOneRolledBack(t *testing.T) {
	facts := usableFacts(idA, idB, idC)
	switched, err := decideSwitch(tableState(stateCurrentAndPrevious), facts, idC, nil)
	if err != nil {
		t.Fatal(err)
	}
	state := switched.state

	for generation, want := range []struct {
		slot  string
		tries int
	}{{SlotPending, 1}, {SlotPending, 0}, {SlotCurrent, 0}} {
		decided := decideSelect(state, facts, testTime)
		if decided.selection.Slot != want.slot || decided.state.Tries != want.tries {
			t.Fatalf("generation %d: slot %s with %d tries left, want %s with %d",
				generation+1, decided.selection.Slot, decided.state.Tries, want.slot, want.tries)
		}
		state = decided.state
	}

	want := filled(State{Current: idB, Previous: idA, LastOutcome: &Outcome{
		At: testTime, From: idB, To: idC, Result: ResultRolledBack, Reason: reasonDidNotStart,
	}})
	if !sameState(state, want) {
		t.Fatalf("state = %+v (outcome %+v), want %+v", state, state.LastOutcome, want)
	}

	again := decideSelect(state, facts, testTime)
	if again.write || again.selection.Slot != SlotCurrent {
		t.Fatalf("a later generation must run the current release and write nothing, got %+v", again)
	}
}

func TestAnInstalledReleaseThatFailsItsNewTryDoesNotRunAgain(t *testing.T) {
	facts := usableFacts(idA, idB)
	for name, retried := range map[string]string{"current": idB, "previous": idA} {
		t.Run(name, func(t *testing.T) {
			state := filled(State{Current: idB, Previous: idA, Pending: retried, Tries: 1})
			other := map[string]string{idA: idB, idB: idA}[retried]

			decided, err := decideRollback(state, "the dashboard did not answer", testTime)
			if err != nil {
				t.Fatal(err)
			}
			next := decideSelect(decided.state, facts, testTime)

			if next.selection.ID != other {
				t.Fatalf("release %s runs after its try failed, want %s", next.selection.ID, other)
			}
		})
	}
}

func TestACommitAfterTheFirstGenerationMakesTheNewReleaseCurrentAndTheOldOnePrevious(t *testing.T) {
	facts := usableFacts(idA, idB, idC)
	switched, err := decideSwitch(tableState(stateCurrentAndPrevious), facts, idC, nil)
	if err != nil {
		t.Fatal(err)
	}
	first := decideSelect(switched.state, facts, testTime)
	facts.Running = &first.selection

	committed, err := decideCommit(first.state, facts, testTime)
	if err != nil {
		t.Fatal(err)
	}

	if committed.state.Current != idC || committed.state.Previous != idB || committed.state.Pending != "" {
		t.Fatalf("state = %+v, want current C, previous B and nothing pending", committed.state)
	}
	next := decideSelect(committed.state, facts, testTime)
	if next.selection.Slot != SlotCurrent || next.selection.ID != idC || next.write {
		t.Fatalf("the next generation must run C as current and write nothing, got %+v", next)
	}
}

// TestRandomVerbSequencesKeepTheStateSound walks through random verbs under random facts and checks
// after each one what must always hold.
func TestRandomVerbSequencesKeepTheStateSound(t *testing.T) {
	random := rand.New(rand.NewSource(20261221))
	ids := []string{idA, idB, idC, strings.Repeat("d", 64)}
	state := emptyState()
	var running *Selection

	for step := 0; step < 100_000; step++ {
		facts := Facts{
			DataUsable:   random.Intn(10) != 0,
			DataProblem:  "read-only file system",
			ForceFactory: random.Intn(20) == 0,
			Complete:     map[string]string{},
			Factory:      "/factory",
			Running:      running,
		}
		for _, id := range ids {
			if random.Intn(6) != 0 {
				facts.Complete[id] = "/releases/" + id
			}
		}
		before, _ := encodeState(state)
		id := ids[random.Intn(len(ids))]

		var next State
		write := false
		verb := []string{"select", "switch", "commit", "rollback", "revert", "deadline", "fallback"}[random.Intn(7)]
		switch verb {
		case "select":
			decided := decideSelect(state, facts, testTime)
			selection := decided.selection
			switch {
			case selection.Slot == SlotPending:
				if state.Tries < 1 || decided.state.Tries != state.Tries-1 || !decided.write {
					t.Fatalf("step %d: pending chosen with tries %d -> %d", step, state.Tries, decided.state.Tries)
				}
			case decided.state.Tries != state.Tries && decided.state.Tries != 0:
				t.Fatalf("step %d: tries went from %d to %d without the pending release starting",
					step, state.Tries, decided.state.Tries)
			}
			if selection.Slot == SlotFactory {
				if selection.Directory != "/factory" || selection.ID != FactoryID {
					t.Fatalf("step %d: factory selection %+v", step, selection)
				}
			} else {
				if selection.Directory == "" || selection.Directory != facts.Complete[selection.ID] {
					t.Fatalf("step %d: chose %+v, which is not a complete release", step, selection)
				}
				if state.isBad(selection.ID) {
					t.Fatalf("step %d: chose the bad release %s", step, selection.ID)
				}
			}
			if (!facts.DataUsable || facts.ForceFactory) && (selection.Slot != SlotFactory || decided.write) {
				t.Fatalf("step %d: unusable data or the marker must give the factory untouched, got %+v", step, decided)
			}
			next, write = decided.state, decided.write
			running = &selection
		case "switch":
			var problem error
			if facts.Complete[id] == "" {
				problem = errors.New("incomplete")
			}
			decided, err := decideSwitch(state, facts, id, problem)
			if err == nil && (decided.state.Tries != pendingTries || decided.state.Pending != id) {
				t.Fatalf("step %d: switch gave %+v", step, decided.state)
			}
			next, write = decided.state, err == nil
		case "commit":
			decided, err := decideCommit(state, facts, testTime)
			next, write = decided.state, err == nil
		case "rollback":
			decided, err := decideRollback(state, "test", testTime)
			next, write = decided.state, err == nil
		case "revert":
			decided, err := decideRevert(state, facts, testTime)
			next, write = decided.state, err == nil
		case "deadline":
			decided := decideDeadline(state, facts, testTime)
			next, write = decided.state, decided.write
		case "fallback":
			decided := decideFallback(state, facts, "celestial-app.service", testTime)
			next, write = decided.state, decided.write
		}

		if after, _ := encodeState(state); string(after) != string(before) {
			t.Fatalf("step %d: %s changed the state it was given", step, verb)
		}
		// A state that cannot be written stays what it was, as on the device
		if write && facts.DataUsable {
			state = next
		}

		encoded, _ := encodeState(state)
		parsed, err := parseState(encoded)
		if err != nil || !sameState(parsed, state) {
			t.Fatalf("step %d: after %s the state does not survive its own file: %v\n%s", step, verb, err, encoded)
		}
		if state.Pending == "" && state.Tries != 0 {
			t.Fatalf("step %d: after %s there are %d tries without a pending release", step, verb, state.Tries)
		}
		seen := map[string]bool{}
		for _, bad := range state.Bad {
			if seen[bad] {
				t.Fatalf("step %d: after %s the bad list names %s twice", step, verb, bad)
			}
			seen[bad] = true
		}
	}
}

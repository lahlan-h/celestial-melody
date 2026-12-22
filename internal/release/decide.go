package release

import (
	"errors"
	"fmt"
	"strings"
)

// The reasons a pending release is given up, as the dashboard later shows them.
const (
	reasonDidNotStart  = "did not start"
	reasonIncomplete   = "the release directory was incomplete"
	reasonMarkedBad    = "the release was marked bad"
	reasonNotConfirmed = "did not confirm within 3 minutes"
	reasonReverted     = "reverted by the user"
	// Before the name of the failed unit, for a release that was kept and failed later.
	reasonFailedLater = "it worked at first, but then "
	reasonDamaged     = reasonFailedLater + "its files on the memory card were damaged"
)

// selectDecision is what `select` does: the state to record first, then the release to run.
type selectDecision struct {
	state     State
	write     bool
	selection Selection
	// why is the reason for the journal.
	why string
}

// decision is what every other verb does once the state and the facts are known.
type decision struct {
	state State
	write bool
	// orFactory is for the verbs that take a failing release out of service: when the state cannot be
	// written they force the factory release instead of giving up.
	orFactory bool
	// endForceFactory takes the marker force-factory away once the state is written: with it the next
	// generation would run the factory release and never try the pending one.
	endForceFactory bool
	// restart starts a new generation.
	restart bool
	// startUnit names one failed unit to start again by itself, after a wait. A failing part of the
	// factory release gets this in place of a new generation: that would also stop the updater, which is
	// the only way out from there, before it could finish an install.
	startUnit string
	why       string
}

// decideSelect picks the release one generation runs: pending, current, previous, then factory.
func decideSelect(state State, facts Facts, at string) selectDecision {
	if !facts.DataUsable {
		return selectFactory(state, false, facts, []string{"the data filesystem is unusable: " + facts.DataProblem})
	}
	if facts.ForceFactory {
		return selectFactory(state, false, facts, []string{"the marker force-factory is set"})
	}

	next, write := state, false
	var notes []string

	if state.Pending != "" {
		reason := pendingProblem(state, facts)
		if reason == "" {
			// The try is spent before the release starts: this is the only thing that catches a
			// release which hangs or resets the whole device.
			next.Tries--
			return selectDecision{
				state:     next,
				write:     true,
				selection: releaseSelection(facts, SlotPending, state.Pending, ""),
				why:       fmt.Sprintf("it is pending, with %d of %d tries left after this", next.Tries, pendingTries),
			}
		}
		next, write = withoutPending(state, reason, at), true
		notes = append(notes, fmt.Sprintf("pending release %s was given up: %s", state.Pending, reason))
	}

	installed := []struct{ slot, id string }{{SlotCurrent, state.Current}, {SlotPrevious, state.Previous}}
	for _, candidate := range installed {
		if candidate.id == "" {
			continue
		}
		problem := startProblem(state, facts, candidate.id)
		if problem == "" {
			note := strings.Join(notes, "; ")
			return selectDecision{
				state:     next,
				write:     write,
				selection: releaseSelection(facts, candidate.slot, candidate.id, note),
				why:       noteOr(note, "it is the "+candidate.slot+" release"),
			}
		}
		notes = append(notes, fmt.Sprintf("%s release %s %s", candidate.slot, candidate.id, problem))
		if state.isBad(candidate.id) {
			continue
		}
		// Marked, so that this is recorded once, and so that a damaged release is never the one to go back to
		next.Bad, write = append(next.badWithout(candidate.id), candidate.id), true
		// What was given up first is what the owner should hear of
		if next.LastOutcome == state.LastOutcome {
			next.LastOutcome = &Outcome{
				At: at, From: nextInstalled(next, facts), To: candidate.id, Result: ResultRolledBack, Reason: reasonDamaged,
			}
		}
	}

	return selectFactory(next, write, facts, notes)
}

func selectFactory(state State, write bool, facts Facts, notes []string) selectDecision {
	if facts.FactoryProblem != "" {
		problem := "the factory release is incomplete, but there is nothing else to start: " + facts.FactoryProblem
		notes = append(notes, problem)
	}
	note := strings.Join(notes, "; ")
	return selectDecision{
		state: state,
		write: write,
		selection: Selection{
			ID: FactoryID, Directory: facts.Factory, Slot: SlotFactory, DataUsable: facts.DataUsable, Note: note,
		},
		why: noteOr(note, "no release is installed"),
	}
}

// releaseSelection is the selection of an installed release, which is only ever chosen on usable data.
func releaseSelection(facts Facts, slot, id, note string) Selection {
	return Selection{ID: id, Directory: facts.Complete[id], Slot: slot, DataUsable: true, Note: note}
}

// noteOr gives the journal the note of an unusual choice, or the plain reason of a usual one.
func noteOr(note, usual string) string {
	if note != "" {
		return note
	}
	return usual
}

// pendingProblem says why the pending release must be given up, or "" when it may be tried.
func pendingProblem(state State, facts Facts) string {
	switch {
	case state.isBad(state.Pending):
		return reasonMarkedBad
	case facts.Complete[state.Pending] == "":
		return reasonIncomplete
	case state.Tries <= 0:
		return reasonDidNotStart
	}
	return ""
}

// startProblem says why an installed release cannot be started, or "" when it can.
func startProblem(state State, facts Facts, id string) string {
	switch {
	case state.isBad(id):
		return "is marked bad"
	case facts.Complete[id] == "":
		return "is incomplete"
	}
	return ""
}

// nextInstalled is the installed release a generation of this state runs, or "" for the factory release.
func nextInstalled(state State, facts Facts) string {
	for _, id := range []string{state.Current, state.Previous} {
		if id != "" && startProblem(state, facts, id) == "" {
			return id
		}
	}
	return ""
}

// withoutPending is the state after the pending release was given up. When it was an installed release
// being tried again it is marked bad, or the next generation would start it as current or previous.
func withoutPending(state State, reason, at string) State {
	next := state
	if state.Pending == state.Current || state.Pending == state.Previous {
		next.Bad = append(state.badWithout(state.Pending), state.Pending)
	}
	next.Pending = ""
	next.Tries = 0
	next.LastOutcome = &Outcome{
		At: at, From: state.Current, To: state.Pending, Result: ResultRolledBack, Reason: reason,
	}
	return next
}

// runsPending reports whether the running generation is the release the state still has pending.
func runsPending(state State, facts Facts) bool {
	running := facts.Running
	return running != nil && running.Slot == SlotPending && state.Pending != "" && running.ID == state.Pending
}

// decideSwitch makes a staged release the pending one. problem is why its files cannot be trusted.
func decideSwitch(state State, facts Facts, id string, problem error) (decision, error) {
	switch {
	case !ValidID(id):
		return decision{}, errors.New("the release id is not 64 lowercase hex characters")
	case !facts.DataUsable:
		return decision{}, errors.New("the data filesystem is unusable: " + facts.DataProblem)
	case state.Pending != "":
		return decision{}, fmt.Errorf("release %s is already pending", state.Pending)
	case problem != nil:
		return decision{}, fmt.Errorf("release %s does not verify: %w", id, problem)
	}

	next := state
	next.Pending = id
	next.Tries = pendingTries
	next.Bad = state.badWithout(id)
	why := "release " + id + " is now pending"
	return decision{state: next, write: true, endForceFactory: true, restart: true, why: why}, nil
}

// decideCommit makes the running pending release the current one.
func decideCommit(state State, facts Facts, at string) (decision, error) {
	switch {
	case !facts.DataUsable:
		return decision{}, errors.New("the data filesystem is unusable: " + facts.DataProblem)
	case state.Pending == "":
		return decision{}, errors.New("no release is pending")
	case !runsPending(state, facts):
		return decision{}, fmt.Errorf("the pending release %s is not the one running", state.Pending)
	}

	next := state
	next.Previous = previousAfterCommit(state)
	next.Current = state.Pending
	next.Pending = ""
	next.Tries = 0
	next.Bad = []string{}
	next.LastOutcome = &Outcome{At: at, From: state.Current, To: state.Pending, Result: ResultInstalled}
	why := "release " + state.Pending + " is confirmed and now current"
	return decision{state: next, write: true, why: why}, nil
}

// previousAfterCommit is the release to go back to once the pending one is current: the newest installed
// release that is not known to fail. The old current is not it when it was marked bad and the device had
// already fallen back to the one before, and the new release is never its own way back.
func previousAfterCommit(state State) string {
	for _, id := range []string{state.Current, state.Previous} {
		if id != "" && id != state.Pending && !state.isBad(id) {
			return id
		}
	}
	return ""
}

// decideRollback gives the pending release up and restarts the generation without it.
func decideRollback(state State, reason, at string) (decision, error) {
	if state.Pending == "" {
		return decision{}, errors.New("no release is pending")
	}
	return rollback(state, reason, at), nil
}

// rollback is the decision to give up the pending release of a state that has one.
func rollback(state State, reason, at string) decision {
	return decision{
		state:     withoutPending(state, reason, at),
		write:     true,
		orFactory: true,
		restart:   true,
		why:       fmt.Sprintf("pending release %s is rolled back: %s", state.Pending, reason),
	}
}

// decideRevert leaves the current release at the user's request: for the previous one, or for the factory
// release when there is no previous one that can start. The left release can still be switched to again.
func decideRevert(state State, facts Facts, at string) (decision, error) {
	switch {
	case !facts.DataUsable:
		return decision{}, errors.New("the data filesystem is unusable: " + facts.DataProblem)
	case state.Pending != "":
		return decision{}, fmt.Errorf("release %s is pending", state.Pending)
	}

	next := state
	outcome := &Outcome{At: at, From: state.Current, Result: ResultInstalled, Reason: reasonReverted}
	next.LastOutcome = outcome
	if facts.Running != nil && facts.Running.Slot == SlotPrevious && facts.Running.ID == state.Previous {
		// The current release could not run, so the device has already gone back once: this is the one to leave
		outcome.From = state.Previous
		next.Bad = append(state.badWithout(state.Previous), state.Previous)
		return decision{state: next, write: true, restart: true, why: "reverted to the factory release"}, nil
	}
	if state.Previous != "" && startProblem(state, facts, state.Previous) == "" {
		outcome.To = state.Previous
		next.Current, next.Previous = state.Previous, state.Current
		return decision{state: next, write: true, restart: true, why: "reverted to release " + state.Previous}, nil
	}
	if state.Current == "" || state.isBad(state.Current) {
		return decision{}, errors.New("there is no release to go back to")
	}
	// The mark is what makes the next generation pass this release over
	next.Bad = append(state.badWithout(state.Current), state.Current)
	return decision{state: next, write: true, restart: true, why: "reverted to the factory release"}, nil
}

// decideDeadline rolls the running pending release back if it has still not been confirmed.
func decideDeadline(state State, facts Facts, at string) decision {
	if !runsPending(state, facts) {
		return decision{state: state, why: "no pending release is running, nothing to do"}
	}
	return rollback(state, reasonNotConfirmed, at)
}

// decideFallback takes the running release out of service after one of its units kept failing.
func decideFallback(state State, facts Facts, unit, at string) decision {
	running := facts.Running
	if running == nil || running.Slot == SlotFactory || !ValidID(running.ID) {
		return decision{
			state: state, startUnit: unit,
			why: unit + " kept failing and there is nothing below the factory release: starting it again after a wait",
		}
	}

	// The id decides, not the slot name: a release committed during this generation still runs under
	// the name "pending", and by now it is the current one.
	id := running.ID
	switch {
	case id == state.Pending:
		return rollback(state, unit+" kept failing", at)
	case id == state.Current || id == state.Previous:
		next := state
		next.Bad = append(state.badWithout(id), id)
		next.LastOutcome = &Outcome{
			At: at, From: nextInstalled(next, facts), To: id, Result: ResultRolledBack,
			Reason: reasonFailedLater + unit + " kept failing",
		}
		return decision{
			state: next, write: true, orFactory: true, restart: true,
			why: fmt.Sprintf("%s kept failing: release %s is marked bad", unit, id),
		}
	}
	return decision{
		state: state, restart: true,
		why: fmt.Sprintf("%s kept failing, but the state no longer names release %s: restarting only", unit, id),
	}
}

package release

// The table of what `select` must choose. It is checked twice: against the pure decision function
// (decide_test.go) and against the real program on a real directory (select_disk_test.go).

// filled gives a state the two fields every written state has, so that tables can leave them out.
func filled(state State) State {
	state.Schema = stateSchema
	if state.Bad == nil {
		state.Bad = []string{}
	}
	return state
}

// The states of the table.
const (
	stateEmpty              = "empty"
	stateOnlyCurrent        = "only current"
	stateCurrentAndPrevious = "current and previous"
	statePendingTwoTries    = "pending with 2 tries"
	statePendingOneTry      = "pending with 1 try"
	statePendingNoTries     = "pending with 0 tries"
	statePendingInBad       = "pending listed in bad"
	stateCurrentInBad       = "current in bad"
	stateEverythingBad      = "everything bad"
)

func tableState(name string) State {
	states := map[string]State{
		stateEmpty:              {},
		stateOnlyCurrent:        {Current: idB},
		stateCurrentAndPrevious: {Current: idB, Previous: idA},
		statePendingTwoTries:    {Current: idB, Previous: idA, Pending: idC, Tries: 2},
		statePendingOneTry:      {Current: idB, Previous: idA, Pending: idC, Tries: 1},
		statePendingNoTries:     {Current: idB, Previous: idA, Pending: idC, Tries: 0},
		statePendingInBad:       {Current: idB, Previous: idA, Pending: idC, Tries: 2, Bad: []string{idC}},
		stateCurrentInBad:       {Current: idB, Previous: idA, Bad: []string{idB}},
		stateEverythingBad:      {Current: idB, Previous: idA, Pending: idC, Tries: 2, Bad: []string{idA, idB, idC}},
	}
	state, known := states[name]
	if !known {
		panic("no table state called " + name)
	}
	return filled(state)
}

// directoryKind is the condition of the release directories. "First" is the release `select` looks at
// first: the pending one when the state has one, else the current one. The others are valid.
type directoryKind string

const (
	allValid     directoryKind = "all directories valid"
	firstMissing directoryKind = "first directory missing"
	firstShort   directoryKind = "first directory short"
	allMissing   directoryKind = "all directories missing"
	allShort     directoryKind = "all directories short"
)

// directoryCondition says what the kind means for one release of a state: "valid", "missing", "short".
func directoryCondition(kind directoryKind, state State, id string) string {
	first := state.Current
	if state.Pending != "" {
		first = state.Pending
	}
	switch {
	case kind == allMissing, kind == firstMissing && id == first:
		return "missing"
	case kind == allShort, kind == firstShort && id == first:
		return "short"
	}
	return "valid"
}

// dataKind is the condition of the data filesystem.
type dataKind string

const (
	dataUsable     dataKind = "data usable"
	dataNotMounted dataKind = "data not mounted"
	dataReadOnly   dataKind = "data read-only"
)

// selectRow is one line of the table: with usable data and no force-factory marker, this state and
// these directories must end in this slot and this state.
type selectRow struct {
	state       string
	directories directoryKind
	// slot is the slot chosen. Pending is release C, current is B, previous is A.
	slot string
	// pending and tries are the state's fields afterwards.
	pending string
	tries   int
	// rolledBack is the reason of the outcome recorded for the pending release, or "" when it was not given up.
	// What a damaged installed release leaves in the state follows from the directories: see rowState.
	rolledBack string
}

var selectTable = []selectRow{
	// Nothing installed: the factory release, and nothing to record
	{stateEmpty, allValid, SlotFactory, "", 0, ""},
	{stateEmpty, firstMissing, SlotFactory, "", 0, ""},
	{stateEmpty, firstShort, SlotFactory, "", 0, ""},
	{stateEmpty, allMissing, SlotFactory, "", 0, ""},
	{stateEmpty, allShort, SlotFactory, "", 0, ""},

	// Only a current release: it runs if its directory is whole, else there is only the factory
	{stateOnlyCurrent, allValid, SlotCurrent, "", 0, ""},
	{stateOnlyCurrent, firstMissing, SlotFactory, "", 0, ""},
	{stateOnlyCurrent, firstShort, SlotFactory, "", 0, ""},
	{stateOnlyCurrent, allMissing, SlotFactory, "", 0, ""},
	{stateOnlyCurrent, allShort, SlotFactory, "", 0, ""},

	// Current and previous: a damaged current falls to the previous release and is marked bad
	{stateCurrentAndPrevious, allValid, SlotCurrent, "", 0, ""},
	{stateCurrentAndPrevious, firstMissing, SlotPrevious, "", 0, ""},
	{stateCurrentAndPrevious, firstShort, SlotPrevious, "", 0, ""},
	{stateCurrentAndPrevious, allMissing, SlotFactory, "", 0, ""},
	{stateCurrentAndPrevious, allShort, SlotFactory, "", 0, ""},

	// Pending with tries left: it runs and one try is spent; a damaged directory ends the attempt
	// without spending a try
	{statePendingTwoTries, allValid, SlotPending, idC, 1, ""},
	{statePendingTwoTries, firstMissing, SlotCurrent, "", 0, reasonIncomplete},
	{statePendingTwoTries, firstShort, SlotCurrent, "", 0, reasonIncomplete},
	{statePendingTwoTries, allMissing, SlotFactory, "", 0, reasonIncomplete},
	{statePendingTwoTries, allShort, SlotFactory, "", 0, reasonIncomplete},

	{statePendingOneTry, allValid, SlotPending, idC, 0, ""},
	{statePendingOneTry, firstMissing, SlotCurrent, "", 0, reasonIncomplete},
	{statePendingOneTry, firstShort, SlotCurrent, "", 0, reasonIncomplete},
	{statePendingOneTry, allMissing, SlotFactory, "", 0, reasonIncomplete},
	{statePendingOneTry, allShort, SlotFactory, "", 0, reasonIncomplete},

	// Pending with no tries left: it was started twice and nothing confirmed it
	{statePendingNoTries, allValid, SlotCurrent, "", 0, reasonDidNotStart},
	{statePendingNoTries, firstMissing, SlotCurrent, "", 0, reasonIncomplete},
	{statePendingNoTries, firstShort, SlotCurrent, "", 0, reasonIncomplete},
	{statePendingNoTries, allMissing, SlotFactory, "", 0, reasonIncomplete},
	{statePendingNoTries, allShort, SlotFactory, "", 0, reasonIncomplete},

	// Pending listed in bad: never started, and cleared so that it cannot block every later update
	{statePendingInBad, allValid, SlotCurrent, "", 0, reasonMarkedBad},
	{statePendingInBad, firstMissing, SlotCurrent, "", 0, reasonMarkedBad},
	{statePendingInBad, firstShort, SlotCurrent, "", 0, reasonMarkedBad},
	{statePendingInBad, allMissing, SlotFactory, "", 0, reasonMarkedBad},
	{statePendingInBad, allShort, SlotFactory, "", 0, reasonMarkedBad},

	// Current in bad: the previous release runs whatever the current directory looks like
	{stateCurrentInBad, allValid, SlotPrevious, "", 0, ""},
	{stateCurrentInBad, firstMissing, SlotPrevious, "", 0, ""},
	{stateCurrentInBad, firstShort, SlotPrevious, "", 0, ""},
	{stateCurrentInBad, allMissing, SlotFactory, "", 0, ""},
	{stateCurrentInBad, allShort, SlotFactory, "", 0, ""},

	// Everything bad: the factory release, and the pending release is given up
	{stateEverythingBad, allValid, SlotFactory, "", 0, reasonMarkedBad},
	{stateEverythingBad, firstMissing, SlotFactory, "", 0, reasonMarkedBad},
	{stateEverythingBad, firstShort, SlotFactory, "", 0, reasonMarkedBad},
	{stateEverythingBad, allMissing, SlotFactory, "", 0, reasonMarkedBad},
	{stateEverythingBad, allShort, SlotFactory, "", 0, reasonMarkedBad},
}

// selectCondition is the data filesystem and the force-factory marker one row is checked under.
type selectCondition struct {
	data         dataKind
	forceFactory bool
	// followsRow is true where the row's own expectation holds. Everywhere else `select` must choose
	// the factory release and leave the state exactly as it was.
	followsRow bool
}

var selectConditions = []selectCondition{
	{dataUsable, false, true},
	{dataUsable, true, false},
	{dataNotMounted, false, false},
	{dataNotMounted, true, false},
	{dataReadOnly, false, false},
	{dataReadOnly, true, false},
}

// slotID is the release each slot holds in the table's states.
func slotID(slot string) string {
	return map[string]string{SlotPending: idC, SlotCurrent: idB, SlotPrevious: idA, SlotFactory: FactoryID}[slot]
}

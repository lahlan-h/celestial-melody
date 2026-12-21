package release

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

// stage builds on a real directory what one row of the select table describes under one condition.
func stage(t *testing.T, row selectRow, condition selectCondition) *fixture {
	t.Helper()
	f := newFixture(t)
	state := tableState(row.state)

	for _, id := range []string{idA, idB, idC} {
		switch directoryCondition(row.directories, state, id) {
		case "valid":
			f.install(id)
		case "short":
			f.install(id)
			shorten(t, f.releaseDirectory(id))
		}
	}
	// A fresh device has no state file at all
	if row.state != stateEmpty {
		f.writeState(state)
	}

	switch condition.data {
	case dataNotMounted:
		f.requireMount = true
	case dataReadOnly:
		// The tests run as root, which a read-only permission does not stop, so the probe file is
		// made impossible to create instead: a directory already has its name.
		if err := os.MkdirAll(filepath.Join(f.data, "state", ".probe", "in-the-way"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if condition.forceFactory {
		if err := os.MkdirAll(f.run, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(f.run, forceFactoryName), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func TestSelectOnARealDiskFollowsTheTable(t *testing.T) {
	for _, row := range selectTable {
		for _, condition := range selectConditions {
			name := fmt.Sprintf("%s, %s, %s, force-factory %v",
				row.state, row.directories, condition.data, condition.forceFactory)
			t.Run(name, func(t *testing.T) {
				f := stage(t, row, condition)
				before := f.stateBytes()

				chosen := f.mustSelect()

				if err := bundle.VerifySizes(chosen.Directory); err != nil {
					t.Fatalf("select chose a release that cannot start: %v", err)
				}

				if !condition.followsRow {
					want := Selection{
						ID: FactoryID, Directory: f.factory, Slot: SlotFactory,
						DataUsable: condition.data == dataUsable, Note: chosen.Note,
					}
					if chosen != want {
						t.Fatalf("selection = %+v, want the factory release", chosen)
					}
					if chosen.Note == "" {
						t.Fatal("the factory release was forced without a note saying why")
					}
					if after := f.stateBytes(); after != before {
						t.Fatalf("the state file must stay untouched:\n%s\nbecame:\n%s", before, after)
					}
					return
				}

				directory := f.factory
				if row.slot != SlotFactory {
					directory = f.releaseDirectory(slotID(row.slot))
				}
				want := Selection{
					ID: slotID(row.slot), Directory: directory, Slot: row.slot, DataUsable: true, Note: chosen.Note,
				}
				if chosen != want {
					t.Fatalf("selection = %+v, want %+v", chosen, want)
				}
				if state, wantState := f.state(), rowState(row); !sameState(state, wantState) {
					t.Fatalf("state = %+v (outcome %+v), want %+v (outcome %+v)",
						state, state.LastOutcome, wantState, wantState.LastOutcome)
				}
			})
		}
	}
}

package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

func TestGardenLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	sheet := frametest.Sheet{Columns: 4, DotPitch: 6}
	for _, b := range [][3]int{{0, 0, 0}, {0, 1, 24}, {1, 1, 24}, {6, 2, 24}, {12, 0, 24}, {18, 1, 24}, {23, 1, 24}, {24, 0, 24}, {31, 0, 24},
		{40, 0, 0}, {60, 0, 100}, {200, 0, 24}, {100, 0, 24}, {24, 2, 12}, {3, 2, 5}, {5, 1, 5}} {
		in := Inputs{TicksPerSecond: 30, Tick: uint64(1200 + 660*(b[0]%2)*(b[1]+1)), Now: at(9, 41), ClockSynced: true, Southern: true, Garden: GardenLook{true, true},
			Books: NewBooks(b[0], b[1], b[2])}
		var p frame.Frame
		newGarden().Draw(&p, &in)
		t.Log(b, meanLevel(&p))
		sheet.Add(&p)
	}
	sheet.Write(t, "garden")
	sheet = frametest.Sheet{Columns: 2, DotPitch: 11}
	for n, b := range []*Books{NewBooks(0, 1, 24), NewBooks(18, 2, 24), NewBooks(24, 0, 24), NewBooks(9, 0, 0)} {
		in := Inputs{TicksPerSecond: 30, Tick: uint64(1700 + n*40), Now: at(9, 41).AddDate(0, 0, -n*5), ClockSynced: n != 1, Southern: n != 3, Garden: GardenLook{true, true},
			Books: b}
		var p frame.Frame
		newGarden().Draw(&p, &in)
		sheet.Add(&p)
	}
	sheet.Write(t, "garden-large")
}

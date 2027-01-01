package scene

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

const (
	// gardenLookFrames are 24 seconds, of which every second step is drawn.
	gardenLookFrames = 360
	// gardenChangesAt is when the count moves on in a look at a book that is finished, two seconds in.
	gardenChangesAt = 30
)

// gardenLook is a garden that is worth looking at.
type gardenLook struct {
	name                  string
	read, reading, target int
	// more is how many books are finished while it is looked at.
	more int
	// nights is how far before the full moon of 24 December it is.
	nights int
}

var gardenLooks = []gardenLook{
	{name: "zero-no-target"}, {name: "zero-of-24", target: 24}, {name: "1-of-24", read: 1, target: 24},
	{name: "6-of-24", read: 6, target: 24}, {name: "12-of-24", read: 12, target: 24},
	{name: "18-of-24", read: 18, target: 24}, {name: "23-of-24", read: 23, target: 24},
	{name: "24-of-24", read: 24, target: 24}, {name: "31-of-24", read: 31, target: 24},
	{name: "9-no-target", read: 9}, {name: "40-no-target", read: 40}, {name: "60-of-100", read: 60, target: 100},
	{name: "200-of-24", read: 200, target: 24}, {name: "3-of-5", read: 3, target: 5},
	{name: "9-of-24-reading-3", read: 9, reading: 3, target: 24},
	{name: "12-of-24-crescent", read: 12, target: 24, nights: 11},
	{name: "12-of-24-new-moon", read: 12, target: 24, nights: 15},
	{name: "a-book-opens-8-to-9-of-24", read: 8, reading: 1, target: 24, more: 1},
	{name: "stars-join-11-to-12-of-24", read: 11, reading: 1, target: 24, more: 1},
	{name: "the-lily-opens-23-to-24-of-24", read: 23, reading: 1, target: 24, more: 1},
}

// TestGardenLooks draws nothing unless it is asked to. It writes a contact sheet, garden.png, 24 seconds of every
// garden in gardenLooks, and growth.frames.gz, which has the garden after each book from none to 40.
//
//	dev/go test ./internal/scene/ -run TestGardenLooks -look /src/build/look
func TestGardenLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	var picture frame.Frame

	sheet := frametest.Sheet{Columns: 5, DotPitch: 6}
	for _, each := range gardenLooks {
		garden := newGarden()
		in := gardenInputs(each.read, each.reading, each.target, gardenWriting)
		in.Now = at(9, 41).Add(time.Duration(2-each.nights) * 24 * time.Hour)
		first := in.Tick
		writePackedFrames(t, each.name, gardenLookFrames, func(step int) *frame.Frame {
			if step == gardenChangesAt && each.more > 0 {
				in.Books = NewBooks(each.read+each.more, each.reading-each.more, each.target)
			}
			in.Tick = first + uint64(2*step)
			garden.Draw(&picture, &in)
			return &picture
		})
		// As it stands at the end, when whatever was to open has opened
		sheet.Add(&picture)
	}
	sheet.Write(t, "garden")

	const mostBooks, target = 40, 24
	writePackedFrames(t, "growth", mostBooks+1, func(read int) *frame.Frame {
		in := gardenInputs(read, 0, target, gardenWriting)
		DrawGarden(&picture, &in)
		return &picture
	})
}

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
	// next is what the books come to while it is looked at, nil if nothing changes.
	next *Books
	// nights is how far before the full moon of 24 December it is.
	nights int
}

var gardenLooks = []gardenLook{
	{name: "zero-no-target"}, {name: "zero-of-24", target: 24}, {name: "1-of-24", read: 1, target: 24},
	{name: "6-of-24", read: 6, target: 24}, {name: "12-of-24", read: 12, target: 24},
	{name: "18-of-24", read: 18, target: 24}, {name: "23-of-24", read: 23, target: 24},
	{name: "24-of-24", read: 24, target: 24}, {name: "25-of-24", read: 25, target: 24},
	{name: "30-of-24", read: 30, target: 24}, {name: "36-of-24", read: 36, target: 24},
	{name: "42-of-24", read: 42, target: 24}, {name: "48-of-24", read: 48, target: 24},
	{name: "60-of-24", read: 60, target: 24}, {name: "100-of-24", read: 100, target: 24},
	{name: "6-of-12", read: 6, target: 12}, {name: "24-of-12", read: 24, target: 12},
	{name: "150-of-100", read: 150, target: 100}, {name: "9-no-target", read: 9}, {name: "48-no-target", read: 48},
	{name: "9-of-24-reading-3", read: 9, reading: 3, target: 24},
	{name: "a-book-opens-8-to-9-of-24", read: 8, reading: 1, target: 24, next: NewBooks(9, 0, 24)},
	{name: "the-lily-opens-23-to-24-of-24", read: 23, reading: 1, target: 24, next: NewBooks(24, 0, 24)},
	{name: "a-book-opens-30-to-31-of-24", read: 30, reading: 1, target: 24, next: NewBooks(31, 0, 24)},
	{name: "a-new-year-48-to-0-of-24", read: 48, target: 24, next: NewBooks(0, 0, 24)},
	{name: "24-of-24-new-moon", read: 24, target: 24, nights: 15},
}

// TestGardenLooks draws nothing unless it is asked to. It writes a contact sheet, garden.png, 24 seconds of every
// garden in gardenLooks, and growth.frames.gz, which has the garden after each book from none to 60.
//
//	dev/go test ./internal/scene/ -run TestGardenLooks -look /src/build/look
func TestGardenLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	var picture frame.Frame

	sheet := frametest.Sheet{Columns: 5, DotPitch: 6}
	for _, each := range gardenLooks {
		garden := newGarden()
		in := gardenInputs(each.read, each.reading, each.target)
		in.Now = at(9, 41).Add(time.Duration(2-each.nights) * 24 * time.Hour)
		first := in.Tick
		writePackedFrames(t, each.name, gardenLookFrames, func(step int) *frame.Frame {
			if step == gardenChangesAt && each.next != nil {
				in.Books = each.next
			}
			in.Tick = first + uint64(2*step)
			garden.Draw(&picture, &in)
			return &picture
		})
		// As it stands at the end, when whatever was to open has opened
		sheet.Add(&picture)
	}
	sheet.Write(t, "garden")

	const mostBooks, target = 60, 24
	writePackedFrames(t, "growth", mostBooks+1, func(read int) *frame.Frame {
		in := gardenInputs(read, 0, target)
		newGarden().Draw(&picture, &in)
		return &picture
	})
}

package scene

import (
	"bytes"
	"compress/gzip"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// forestMoment is a step of a forest's loop that is worth looking at, and what happens then.
type forestMoment struct {
	what string
	step int
}

// forestMoments names, for each forest, the moments its contact sheet shows after the eight that are spread
// evenly over the loop: an animal half way across, a fish at the top of its leap, a bird in the open.
var forestMoments = map[string][]forestMoment{
	"moon-ring": {
		{"bats before the moon", 255}, {"the left bush shakes", 500}, {"the fox stands in the ring", 720},
		{"the fox goes into the right bush", 930}, {"the sailkin rides under the moon", 1120},
		{"the owl crosses the moon", 1430}, {"the thimblet looks out", 1650}, {"the first rabbit comes out", 2010},
		{"both rabbits", 2250}, {"the owl comes back", 2890}, {"eyes in the right trunk", 1600},
	},
	"hollow-log": {
		{"the owl sets out", 150}, {"the bush behind the log shakes", 425}, {"the marten stands on the log", 640},
		{"the marten bounds on", 850}, {"the puffle wakes", 720}, {"the fern shakes", 1050},
		{"the hedgehog stops", 1300}, {"the nibbin looks over the log", 1390}, {"the hedgehog goes on", 1480},
		{"the owl comes back", 2100}, {"eyes in the hollow", 2450},
	},
	"moon-pond": {
		{"a fish at the top of its leap", 230}, {"it goes back in, and the rings spread", 268}, {"the right bush shakes", 630},
		{"the stag stands under the moon", 1000}, {"a fish leaps the other way", 1150}, {"the stag walks on", 1470},
		{"the lumewink looks up", 1510}, {"the owl passes under the moon", 2060}, {"two fish after one another", 2172},
		{"the mossel sits on the willow", 2370}, {"the badger stops at the shore", 2870}, {"the badger under the firs", 3040},
		{"the owl comes back", 3860},
	},
}

// TestForestLooks draws nothing unless it is asked to. For every forest it writes a contact sheet,
// forest-<name>.png, and the whole loop for the page that plays it, forest-<name>.frames.gz: every step's
// frame as rows of R G B, each but the first as its difference from the one before, so that it packs small.
//
//	dev/go test ./internal/scene/ -run TestForestLooks -look /src/build/look
func TestForestLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	directory := flag.Lookup("look").Value.String()

	for _, entry := range forestBackgrounds {
		background := entry.painted()
		var picture frame.Frame

		sheet := frametest.Sheet{Columns: 4, DotPitch: 6}
		for nth := range 8 {
			background.draw(&picture, nth*entry.loopSteps/8)
			sheet.Add(&picture)
		}
		for _, moment := range forestMoments[entry.name] {
			background.draw(&picture, moment.step)
			sheet.Add(&picture)
		}
		sheet.Write(t, "forest-"+entry.name)

		var packed bytes.Buffer
		packer := gzip.NewWriter(&packed)
		var before frame.Frame
		for step := range entry.loopSteps {
			background.draw(&picture, step)
			changed := picture.Pix
			for index := range changed {
				changed[index] ^= before.Pix[index]
			}
			if _, err := packer.Write(changed[:]); err != nil {
				t.Fatal(err)
			}
			before = picture
		}
		if err := packer.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(directory, "forest-"+entry.name+".frames.gz"), packed.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d steps, %d KiB packed", entry.name, entry.loopSteps, packed.Len()/1024)
	}
}

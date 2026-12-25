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
	"lantern-oak": {
		{"two swallows cross the sunset", 260}, {"the door opens a crack", 430}, {"a fox crosses, and stops to look", 1050},
		{"a robin rests on the post", 1560}, {"the Mossnib looks over the roots", 1500}, {"a hedgehog crosses", 1990},
		{"the Hobbin looks out on the landing", 2180}, {"the owl", 2590}, {"the bush shakes", 2830}, {"a hare crosses", 3060},
	},
	"willow-mooring": {
		{"a fish leaps", 117}, {"two nightjars pass the moon", 330}, {"a deer stops on the far bank", 760},
		{"the door opens a crack", 1080}, {"the Leaflurk under the jetty", 1245}, {"the owl on the lantern's post", 1560},
		{"the bush shakes", 1680}, {"a fox crosses", 1890}, {"the Pondwick puts up its head", 2210},
		{"a badger crosses", 2880}, {"a fish leaps the other way", 3278},
	},
	"ropewalk-glade": {
		{"two birds chase through the glade", 185}, {"a fish leaps", 268}, {"the bush shakes", 490}, {"a hare crosses", 640},
		{"the door opens a crack", 860}, {"a robin on the rope, and the Danglewort under the bridge", 1320},
		{"a deer stops at the brook", 1750}, {"the basket comes down", 2020}, {"the Bramblewink over the bush", 2270},
		{"a squirrel crosses", 3095}, {"a bird goes home", 3390},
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

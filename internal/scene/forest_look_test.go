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
	"bluebell-path": {
		{"two blue tits cross", 270}, {"the bush shakes", 560}, {"the fox comes out", 640}, {"the fox stops", 830},
		{"the Umbel strolls among the trees", 1240}, {"the deer in the haze", 1560}, {"the robin lands", 1960},
		{"the hare sits up", 2470}, {"the owlet looks out", 2900}, {"the Quillow leans out", 2120},
		{"the jay swoops", 3110}, {"the Dapplebit rises", 3360},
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

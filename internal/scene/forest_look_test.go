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
	"golden-bend": {{"the bush shakes and the fox comes out", 330}, {"the fox leaps from stone to stone", 455},
		{"a trout leaps", 577}, {"it falls back into its rings", 610}, {"the deer stands and listens", 1800},
		{"the kingfisher waits", 2400}, {"the kingfisher dives", 2535}, {"the Stilter walks", 1320}, {"Orrel looks out", 1130}},
	"willow-pool": {{"a trout leaps", 318}, {"the bush shakes before the rabbit", 550}, {"the rabbit sits up", 700},
		{"the ducks go by", 1300}, {"the hedgehog on its way", 2150}, {"the otter under water", 2540},
		{"the otter on its back", 2760}, {"the Umble on the bed", 2090}, {"the Pell looks out", 3400}},
	"lamplit-falls": {{"the bush shakes before the squirrel", 420}, {"the squirrel nibbles", 590}, {"a trout leaps", 977},
		{"the badger on the log", 2000}, {"a fish leaps up the falls", 2080}, {"the frog jumps", 2810},
		{"the robin on its stone", 1350}, {"the Wickle on its stone", 1500}, {"the Hush behind the water", 2450}},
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

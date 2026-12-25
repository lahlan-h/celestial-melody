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
	"giants-at-dawn": {
		{"the woodpecker drums", 160}, {"the stag and the doe stand in the mist", 700}, {"birds cross the glow", 860},
		{"the squirrel sits on the bough while the owl looks out", 1500}, {"two birds chase each other", 1760},
		{"the ferns shake before the fox", 1840}, {"the fox stands", 2030}, {"the barkskate glides down the giant", 2400},
		{"the tuffet wades by", 2650}, {"the crozel looks out", 3100},
	},
	"fern-hollow": {
		{"the blue bird sings on the root", 150}, {"the fern shakes before the boars", 270},
		{"the sow roots while her piglets wait", 570}, {"the piglets run after her", 760}, {"the trivet looks out", 1000},
		{"the hare hops", 1230}, {"the hare sits up while birds cross the glow", 1430}, {"the sashling swims by", 1820},
		{"the quillop looks round the trunk", 2050}, {"the hedgehog crosses", 2420},
	},
	"fallen-giant": {
		{"two birds wheel in the glow", 170}, {"a fish leaps", 495}, {"the bear and her cub stand on the trunk", 780},
		{"the heron strikes", 1145}, {"the lampwing opens its wings", 1400}, {"the ferns shake before the badger", 1500},
		{"the badger crosses under the skein", 1760}, {"the otter swims across", 2190}, {"one fish after another", 2503},
		{"the owl keeps watch", 2650}, {"the hemble comes out of the roots", 2830}, {"the periscoot looks round", 3120},
	},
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
	"golden-bend": {{"the bush shakes and the fox comes out", 330}, {"the fox leaps from stone to stone", 455},
		{"a trout leaps", 577}, {"it falls back into its rings", 610}, {"the deer stands and listens", 1800},
		{"the kingfisher waits", 2400}, {"the kingfisher dives", 2535}, {"the Stilter walks", 1320}, {"Orrel looks out", 1130}},
	"willow-pool": {{"a trout leaps", 318}, {"the bush shakes before the rabbit", 550}, {"the rabbit sits up", 700},
		{"the ducks go by", 1300}, {"the hedgehog on its way", 2150}, {"the otter under water", 2540},
		{"the otter on its back", 2760}, {"the Umble on the bed", 2090}, {"the Pell looks out", 3400}},
	"lamplit-falls": {{"the bush shakes before the squirrel", 420}, {"the squirrel nibbles", 590}, {"a trout leaps", 977},
		{"the badger on the log", 2000}, {"a fish leaps up the falls", 2080}, {"the frog jumps", 2810},
		{"the robin on its stone", 1350}, {"the Wickle on its stone", 1500}, {"the Hush behind the water", 2450}},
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
	"bluebell-path": {
		{"two blue tits cross", 270}, {"the bush shakes", 560}, {"the fox comes out", 640}, {"the fox stops", 830},
		{"the Umbel strolls among the trees", 1240}, {"the deer in the haze", 1560}, {"the robin lands", 1960},
		{"the hare sits up", 2470}, {"the owlet looks out", 2900}, {"the Quillow leans out", 2120},
		{"the jay swoops", 3110}, {"the Dapplebit rises", 3360},
	},
	"amber-oak": {
		{"geese go over", 330}, {"the bush shakes", 720}, {"the badger comes out", 830}, {"the badger sniffs", 960},
		{"the Shufflet gets up", 1330}, {"the squirrel on the log", 1650}, {"the squirrel climbs", 1850},
		{"the squirrel in its hollow", 1990}, {"the stag before the sun", 2460}, {"the woodpecker", 2750},
		{"the Crookle on the bough", 2960}, {"the pigeon crosses", 3230}, {"the Vesperkite passes the sun", 3470},
	},
	"kingfisher-brook": {
		{"the kingfisher waits", 300}, {"it dives", 498}, {"a fish leaps", 662}, {"the bush shakes", 920},
		{"the roe deer walks", 1120}, {"the roe deer drinks", 1400}, {"two swallows skim over", 1390},
		{"the Skerrit looks out of the brook", 1745}, {"a second fish leaps", 2412}, {"the ducks swim by", 2920},
		{"the hedgehog on the near bank", 3800}, {"the Loopling on the bough", 3900}, {"a third fish leaps", 4322},
		{"the dove crosses", 4710}, {"the Nib behind the stone", 4980},
	},
}

// TestForestLooks draws nothing unless it is asked to. For every forest it writes a contact sheet,
// forest-<name>.png, and the whole loop for the page that plays it, forest-<name>.frames.gz: every step's
// frame as rows of R G B, each but the first as its difference from the one before, so that it packs small.
//
//	dev/go test ./internal/scene/ -run TestForestLooks -look /src/build/look
func TestForestLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)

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

		writePackedFrames(t, "forest-"+entry.name, entry.loopSteps, func(step int) *frame.Frame {
			background.draw(&picture, step)
			return &picture
		})
	}
}

// writePackedFrames writes <name>.frames.gz into the -look directory: the frame of every step as rows of R G B,
// each but the first as its difference from the one before, so that it packs small.
func writePackedFrames(t *testing.T, name string, steps int, drawn func(step int) *frame.Frame) {
	t.Helper()
	var packed bytes.Buffer
	packer := gzip.NewWriter(&packed)
	var before frame.Frame
	for step := range steps {
		picture := drawn(step)
		changed := picture.Pix
		for index := range changed {
			changed[index] ^= before.Pix[index]
		}
		if _, err := packer.Write(changed[:]); err != nil {
			t.Fatal(err)
		}
		before = *picture
	}
	if err := packer.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(flag.Lookup("look").Value.String(), name+".frames.gz")
	if err := os.WriteFile(path, packed.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%s: %d steps, %d KiB packed", name, steps, packed.Len()/1024)
}

package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// riverbankInks colours the animals of the riverbank, which all face right.
var riverbankInks = map[byte]frame.Color{
	'k': {R: 16, G: 12, B: 14},
	'w': {R: 235, G: 225, B: 205},
	'G': {R: 58, G: 56, B: 66},
	'o': {R: 235, G: 96, B: 16},
	'O': {R: 150, G: 50, B: 10},
	't': {R: 176, G: 110, B: 50},
	'T': {R: 104, G: 58, B: 24},
	'c': {R: 232, G: 170, B: 96},
	'a': {R: 214, G: 168, B: 100},
	'b': {R: 20, G: 120, B: 255},
	'B': {R: 10, G: 60, B: 180},
	'r': {R: 230, G: 40, B: 24},
	's': {R: 150, G: 210, B: 235},
	'S': {R: 60, G: 130, B: 170},
}

var (
	foxTrot = []*stamp{
		newStamp(riverbankInks,
			".......o.o.",
			".......ooo.",
			"wo...oooOok",
			".oooooooww.",
			"..Ooooooo..",
			"..O.o..o.O.",
			".k..k.k...k"),
		newStamp(riverbankInks,
			".......o.o.",
			".......ooo.",
			".....oooOok",
			"wooooooow..",
			"..Ooooooo..",
			"...Oo..Oo..",
			"...kk..kk.."),
	}
	foxSits = newStamp(riverbankInks,
		"...o.o.",
		"...ooo.",
		"...oOok",
		"..ooww.",
		".ooow..",
		"wooow..",
		".wookk.")

	deerWalk = []*stamp{
		newStamp(riverbankInks,
			".........a.a",
			"..........a.",
			".........tt.",
			".........tkt",
			"........tt..",
			".wttttttt...",
			".tcttcttt...",
			"..ttttttT...",
			"..t.t.t.t...",
			".t..t.t..t..",
			".k..k.k..k.."),
		newStamp(riverbankInks,
			".........a.a",
			"..........a.",
			".........tt.",
			".........tkt",
			"........tt..",
			".wttttttt...",
			".tttcttct...",
			"..ttttttT...",
			"...tt..tt...",
			"...tt..tt...",
			"...kk..kk..."),
	}
	deerListens = newStamp(riverbankInks,
		".......a.a..",
		".......aa...",
		".......tt...",
		".......tkt..",
		".......tt...",
		".wttttttt...",
		".tcttcttt...",
		"..ttttttT...",
		"..tt...tt...",
		"..tt...tt...",
		"..kk...kk...")

	kingfisherFlies = []*stamp{
		newStamp(riverbankInks,
			"..b....",
			"..bb...",
			"BbbbbkG",
			"..ooo.."),
		newStamp(riverbankInks,
			".......",
			"...bb..",
			"BbbbbkG",
			".bBoo.."),
	}
	kingfisherPerches = newStamp(riverbankInks,
		".bbb..",
		".bkwGG",
		"bbow..",
		"Bboo..",
		"B.....")

	swallowGlides = []*stamp{
		newStamp(riverbankInks,
			"s...s",
			".S.S.",
			"..w.."),
		newStamp(riverbankInks,
			".....",
			"sSsSs",
			"..w.."),
		newStamp(riverbankInks,
			"..w..",
			".SsS.",
			"s...s"),
		newStamp(riverbankInks,
			".....",
			"sSsSs",
			"..w.."),
	}

	dragonflyDarts = []*stamp{
		newStamp(riverbankInks,
			".s.s",
			"rrrk"),
		newStamp(riverbankInks,
			"....",
			"rrrk",
			".S.S"),
	}

	troutRises = newStamp(riverbankInks,
		"...wk",
		"..swo",
		".swo.",
		"swo..",
		"So...",
		"S....")
	troutArches = newStamp(riverbankInks,
		"..wwww..",
		"Sswooowk",
		"S.....o.")
	troutDives = newStamp(riverbankInks,
		"S....",
		"So...",
		"swo..",
		".swo.",
		"..swk",
		"...ow")

	// The Stilter is a mossy pebble, until it thinks that nobody looks: then it stands up on three long legs and
	// moves to where it lies better.
	stilterInks = map[byte]frame.Color{'m': {R: 60, G: 110, B: 20}, 'n': {R: 96, G: 92, B: 96},
		'd': {R: 54, G: 52, B: 60},
		'l': {R: 190, G: 120, B: 150}, 'i': {R: 255, G: 240, B: 150}}
	stilterLies   = newStamp(stilterInks, ".mm.", "nnnd")
	stilterStalks = []*stamp{
		newStamp(stilterInks, ".mm.", "nnin", "l.ll", "l.l."),
		newStamp(stilterInks, ".mm.", "nnin", ".ll.", ".l.l"),
	}

	// Orrel lives in a hollow tree, thin as a bookmark, with three eyes one above the other that open in turn.
	orrelInks  = map[byte]frame.Color{'v': {R: 70, G: 24, B: 60}, 'i': {R: 255, G: 190, B: 30}}
	orrelWakes = newStamp(orrelInks, "v", "v", "v", "i", "v")
	orrelLooks = newStamp(orrelInks, "i", "v", "i", "v", "i")
	orrelWinks = newStamp(orrelInks, "i", "v", "v", "v", "i")
)

// troutBody and carpBody are fish as they are seen through the water, from the head to the tail.
var (
	troutBody = []frame.Color{{R: 210, G: 220, B: 150}, {R: 180, G: 200, B: 120}, {R: 150, G: 170, B: 90},
		{R: 110, G: 140, B: 70}, {R: 130, G: 150, B: 80}}
	carpBody = []frame.Color{{R: 255, G: 170, B: 70}, {R: 255, G: 110, B: 20}, {R: 250, G: 84, B: 10},
		{R: 255, G: 150, B: 70}, {R: 230, G: 70, B: 10}, {R: 200, G: 60, B: 20}}
)

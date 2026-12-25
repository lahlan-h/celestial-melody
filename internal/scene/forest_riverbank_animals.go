package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// riverbankInks colours the animals of the riverbank, which all face right.
var riverbankInks = map[byte]frame.Color{
	'k': {R: 16, G: 12, B: 14},
	'w': {R: 235, G: 225, B: 205},
	'g': {R: 120, G: 116, B: 122},
	'G': {R: 58, G: 56, B: 66},
	'o': {R: 235, G: 96, B: 16},
	'O': {R: 150, G: 50, B: 10},
	't': {R: 176, G: 110, B: 50},
	'T': {R: 104, G: 58, B: 24},
	'c': {R: 232, G: 170, B: 96},
	'a': {R: 214, G: 168, B: 100},
	'b': {R: 20, G: 120, B: 255},
	'B': {R: 10, G: 60, B: 180},
	'y': {R: 255, G: 200, B: 30},
	'r': {R: 230, G: 40, B: 24},
	'e': {R: 30, G: 190, B: 80},
	's': {R: 150, G: 210, B: 235},
	'S': {R: 60, G: 130, B: 170},
	'p': {R: 255, G: 130, B: 150},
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

	rabbitHops = []*stamp{
		newStamp(riverbankInks,
			"...aa.",
			"....a.",
			".aaaka",
			"waaaa.",
			".a..a."),
		newStamp(riverbankInks,
			"..aa..",
			"....a.",
			".aaaka",
			"waaaa.",
			"aa...a"),
	}
	rabbitSits = newStamp(riverbankInks,
		"...a.a",
		"...a.a",
		"...aka",
		"..aaa.",
		"waaca.",
		".aaaa.")

	badgerPlods = []*stamp{
		newStamp(riverbankInks,
			"...ggggg..",
			".gggggggw.",
			"wggggggkkw",
			".GGGGGGww.",
			".kk...kk.."),
		newStamp(riverbankInks,
			"...ggggg..",
			".gggggggw.",
			"wggggggkkw",
			".GGGGGGww.",
			"..kk.kk..."),
	}
	badgerSniffs = newStamp(riverbankInks,
		"...gggg...",
		".ggggggg..",
		"wggggggkw.",
		".GGGGGGkkw",
		".kk...kww.")

	hedgehogTrundles = []*stamp{
		newStamp(riverbankInks,
			".aTaT..",
			"TaTaTt.",
			"aTaTckt",
			".t..t.."),
		newStamp(riverbankInks,
			".aTaT..",
			"TaTaTt.",
			"aTaTckt",
			"..tt..."),
	}
	hedgehogCurls = newStamp(riverbankInks,
		".aTaT..",
		"TaTaTa.",
		"aTaTaT.",
		".TaTa..")

	squirrelRuns = []*stamp{
		newStamp(riverbankInks,
			"gg....k.",
			"ggg..ggg",
			".gggggkw",
			"..ggggw.",
			".G...G.."),
		newStamp(riverbankInks,
			".gg...k.",
			"gggg.ggg",
			"..ggggkw",
			"..ggggw.",
			"...kk..."),
	}
	squirrelNibbles = newStamp(riverbankInks,
		"gg..k...",
		"ggg.gg..",
		"gg..gkg.",
		".ggggwg.",
		".gggw...",
		"..ggk...")

	otterSwims = []*stamp{
		newStamp(riverbankInks,
			"............",
			"T...tttttt..",
			"TTTttttttttk",
			"...ccccccc..",
			"...T....T..."),
		newStamp(riverbankInks,
			"T...........",
			"TT..tttttt..",
			".TTttttttttk",
			"...ccccccc..",
			"....T..T...."),
	}
	otterFloats = []*stamp{
		newStamp(riverbankInks,
			"t......T.t.",
			"tT.cccc.tkt",
			"TTttttttttt"),
		newStamp(riverbankInks,
			".t....T..t.",
			"tT.cccc.tkt",
			"TTttttttttt"),
	}

	duckPaddles = []*stamp{newStamp(riverbankInks,
		"....ee.",
		"....eky",
		"T.ttw..",
		"wTtttT.")}
	ducklingPaddles = []*stamp{newStamp(riverbankInks,
		".yy",
		"yy.")}

	frogSits = newStamp(riverbankInks,
		"..ek",
		"eeee",
		"e.e.")
	frogJumps = []*stamp{newStamp(riverbankInks,
		"...ek",
		".eee.",
		"e....")}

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

	bluetitFlies = []*stamp{
		newStamp(riverbankInks,
			".b..",
			"bbbw",
			".yy."),
		newStamp(riverbankInks,
			"....",
			"bbbw",
			"byy."),
	}
	robinFlies = []*stamp{
		newStamp(riverbankInks,
			".t...",
			".tt..",
			"tttrk"),
		newStamp(riverbankInks,
			".....",
			"tttrk",
			".tt.."),
	}
	robinPerches = newStamp(riverbankInks,
		"..tk",
		".trr",
		"ttc.")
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
	butterflyFlaps = []*stamp{
		newStamp(riverbankInks, "p.p", ".p."),
		newStamp(riverbankInks, ".p.", ".p."),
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

	perchSwims = []*stamp{
		newStamp(riverbankInks,
			"...e...",
			"e.yyyy.",
			"eyoyoyk",
			"e.cccy."),
		newStamp(riverbankInks,
			"...e...",
			"..yyyy.",
			"eyoyoyk",
			"..cccy."),
	}
	goldfishSwims = []*stamp{
		newStamp(riverbankInks,
			"o.ooo.",
			".orock",
			"o.ooo."),
		newStamp(riverbankInks,
			"..ooo.",
			"oorock",
			"..ooo."),
	}
	frySwims = []*stamp{
		newStamp(riverbankInks,
			"..ss...",
			".....ss",
			"ss.....",
			"...ss.."),
		newStamp(riverbankInks,
			"..Ss...",
			".....Ss",
			"Ss.....",
			"...Ss.."),
	}
	voleScurries = []*stamp{
		newStamp(riverbankInks,
			"..tta",
			"Ttttk",
			".T.T."),
		newStamp(riverbankInks,
			"..tta",
			"Ttttk",
			"..TT."),
	}
	voleNibbles = newStamp(riverbankInks,
		"..tt.",
		".ttk.",
		".ttay",
		"Ttt..")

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

	// The Umble is a bell of jelly that never learnt to swim, and walks along the bed of the pool on two feet.
	umbleInks = map[byte]frame.Color{'v': {R: 150, G: 90, B: 220}, 'V': {R: 84, G: 50, B: 150},
		'i': {R: 255, G: 235, B: 160}}
	umbleStands = newStamp(umbleInks, ".vv.", "vViv", "VVVV", ".V.V")
	umbleWalks  = []*stamp{
		newStamp(umbleInks, ".vv.", "vViv", "VVVV", "V..V"),
		newStamp(umbleInks, ".vv.", "vViv", "VVVV", ".VV."),
	}

	// The Pell is a banded ribbon that lives behind the willow's roots. It comes out as far as its middle, smells the
	// water with its two feelers and draws itself in again.
	pellInks = map[byte]frame.Color{'c': {R: 250, G: 220, B: 150}, 'v': {R: 190, G: 30, B: 90},
		'f': {R: 120, G: 220, B: 120}}
	pellPeers = newStamp(pellInks,
		"........f",
		"cvvccvvc.",
		"........f")
	pellRipples = []*stamp{pellPeers, newStamp(pellInks,
		".......f.",
		"cvvccvvc.",
		".......f.")}

	// A Wickle is a snail that has a lit lamp where others have a shell, and is never in a hurry.
	wickleInks = map[byte]frame.Color{'h': {R: 120, G: 60, B: 20}, 'i': {R: 255, G: 170, B: 40},
		'b': {R: 160, G: 130, B: 170}}
	wickleCreeps = []*stamp{
		newStamp(wickleInks, ".h..b", ".ih.b", "bbbb."),
		newStamp(wickleInks, ".h..b", ".hi.b", ".bbb."),
	}

	// The Hush sits behind the falling water, where nothing is heard, and only its eyes show, set far apart, with the
	// pale tips of its horns above them.
	hushInks  = map[byte]frame.Color{'h': {R: 150, G: 110, B: 130}, 'i': {R: 190, G: 255, B: 170}}
	hushLooks = newStamp(hushInks, "h....h", ".i..i.")
	hushBlink = newStamp(hushInks, "h....h", "......")
)

// troutBody and carpBody are fish as they are seen through the water, from the head to the tail.
var (
	troutBody = []frame.Color{{R: 210, G: 220, B: 150}, {R: 180, G: 200, B: 120}, {R: 150, G: 170, B: 90},
		{R: 110, G: 140, B: 70}, {R: 130, G: 150, B: 80}}
	carpBody = []frame.Color{{R: 255, G: 170, B: 70}, {R: 255, G: 110, B: 20}, {R: 250, G: 84, B: 10},
		{R: 255, G: 150, B: 70}, {R: 230, G: 70, B: 10}, {R: 200, G: 60, B: 20}}
)

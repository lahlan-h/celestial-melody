package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// giantsAtDawnLoopSteps is two minutes.
const giantsAtDawnLoopSteps = 3600

// giantsAtDawnForest looks up a slope between two enormous trunks as the sun comes up behind the wood: the mist
// lies between the rows of trees, and the first light falls through it in shafts.
type giantsAtDawnForest struct {
	still               mistPainting
	farMist, nearMist   *mistBank
	shafts, dapples     *mistSunlight
	hanging, ferns      []*mistPlant
	motes               []mistMote
	birds, inMist, near []mistTraveller
	acts                []mistAct
	mushrooms           []mistMushroom
}

// Places in the painting that things refer to more than once.
const (
	dawnHeartX = 33
	dawnHeartY = 21
	// dawnTrailY is the row the deer walk on, dawnBankY the one the fox trots on.
	dawnTrailY = 45
	dawnBankY  = 57
)

// dawnSlope is the ground among the farther trees, which rises to the right, and dawnBank the ground before it.
func dawnSlope(x float32) float32 { return 45 - x*0.05 }
func dawnBank(x float32) float32  { return 55 - 3*ease((x-30)/30) + 1.5*ease((20-x)/20) }

func newGiantsAtDawnForest() forestBackground {
	made := &giantsAtDawnForest{}
	made.paint()

	still := &made.still
	made.farMist = newMistBank(still, frame.Color{R: 104, G: 116, B: 50},
		func(x float32) float32 { return 39 - x*0.04 }, 12, 190, mistMiddle, 1, 301)
	made.nearMist = newMistBank(still, frame.Color{R: 40, G: 78, B: 50},
		func(float32) float32 { return 50 }, 9, 150, mistNear, -2, 311)

	made.shafts = newMistSunlight(frame.Color{R: 255, G: 196, B: 92}, 6, 10, 321)
	made.shafts.addShafts(still, -0.62, func(x, y float32) float32 {
		return 0.62 * ease(y/12) * ease((58-y)/26) * ease((x+4)/14)
	})
	made.dapples = newMistSunlight(frame.Color{R: 255, G: 214, B: 110}, 8, 12, 331)
	made.dapples.addDapples(still, func(x, y float32) float32 {
		if y < 44 {
			// The lit side of each giant, where the light finds the bark
			return 0.4 * ease((44-y)/8) * max(ease((x-8)/6)*ease((16-x)/4), ease((x-45)/3)*ease((54-x)/6))
		}
		return 0.5 * ease((y-46)/6)
	})

	made.plantHangings()
	made.plantFerns()
	made.motes = scatterMistMotes(16, 14, 10, 46, 46, 7, 13, 341)
	made.placeMushrooms()
	made.placeAnimals()
	return made
}

func (g *giantsAtDawnForest) paint() {
	still := &g.still
	still.paintGlow(dawnHeartX, dawnHeartY, 36, 40, []frame.Color{{R: 255, G: 200, B: 98}, {R: 186, G: 118, B: 34},
		{R: 90, G: 80, B: 24}, {R: 36, G: 60, B: 28}, {R: 12, G: 38, B: 30}, {R: 3, G: 20, B: 22}})

	dawnHaze := frame.Color{R: 104, G: 84, B: 32}
	for _, far := range []struct{ foot, half, lean float32 }{{18, 0.8, 1}, {27, 1.2, -2}, {31, 0.6, 1},
		{36, 0.9, 1}, {47, 0.8, -1}} {
		still.paintTrunk(mistTrunk{foot: far.foot, groundY: 42, lean: far.lean, half: far.half, flare: 0.8,
			dark: frame.Color{R: 52, G: 52, B: 20}, lit: frame.Color{R: 84, G: 74, B: 26}, rim: frame.Color{R: 160,
				G: 124, B: 48},
			rimSide: 1, haze: dawnHaze, hazeShare: 0.4, depth: mistFar, seed: 400 + int(far.foot)})
	}
	still.paintCanopy(mistCanopy{reaches: func(x float32) float32 { return 3 + 0.012*(x-32)*(x-32) },
		dark: frame.Color{R: 26, G: 50, B: 22}, lit: frame.Color{R: 142, G: 136, B: 36}, depth: mistFar, seed: 420})
	still.paintGround(dawnSlope, frame.Color{R: 156, G: 146, B: 44}, frame.Color{R: 58, G: 88, B: 26},
		frame.Color{R: 18, G: 42, B: 20}, mistBeyond, 430)
	for _, middle := range []mistTrunk{
		{foot: 20, groundY: 47, lean: -1, half: 1.7, flare: 2, rimSide: 1, seed: 441},
		{foot: 41, groundY: 46, lean: 4, half: 2.9, flare: 3, rimSide: -1, seed: 451},
	} {
		middle.dark, middle.lit = frame.Color{R: 22, G: 32, B: 16}, frame.Color{R: 62, G: 58, B: 24}
		middle.rim = frame.Color{R: 220, G: 158, B: 58}
		middle.moss, middle.mossShare = frame.Color{R: 50, G: 86, B: 22}, 0.35
		middle.haze, middle.hazeShare = frame.Color{R: 50, G: 64, B: 28}, 0.4
		middle.depth = mistMiddle
		still.paintTrunk(middle)
	}

	still.paintGround(dawnBank, frame.Color{R: 96, G: 128, B: 34}, frame.Color{R: 18, G: 42, B: 16},
		frame.Color{R: 3, G: 13, B: 9}, mistNear, 460)
	giant := mistTrunk{dark: frame.Color{R: 16, G: 13, B: 12}, lit: frame.Color{R: 104, G: 62, B: 28},
		rim: frame.Color{R: 236, G: 146, B: 50}, moss: frame.Color{R: 38, G: 78,
			B: 18}, mossShare: 0.36, depth: mistNearest}
	left, right := giant, giant
	left.foot, left.groundY, left.lean, left.half, left.flare, left.rimSide, left.seed = 6, 58, -2, 7.5, 6, 1, 471
	right.foot, right.groundY, right.lean, right.half, right.flare, right.rimSide, right.seed = 55, 56, 3, 7, 6, -1, 481
	still.paintTrunk(left)
	still.paintTrunk(right)
	// The hole high in the right giant where the owl lives
	for _, dark := range newStamp(map[byte]frame.Color{'d': {R: 4, G: 3, B: 2}, 'r': {R: 96, G: 58, B: 26}},
		"...rrr...", "..rdddr..", ".rdddddr.", ".rddddd..", ".rddddd..", ".rddddd..", "..ddddd..", "...rrd...").pixels {
		still.put(52+int(dark.x), 16+int(dark.y), dark.c, mistNearest)
	}
	still.paintBough(12, 13, 25, 9, 1.5, 2.4, frame.Color{R: 18, G: 16, B: 10}, frame.Color{R: 120, G: 78, B: 28},
		mistNearest)
	still.paintCanopy(mistCanopy{reaches: func(x float32) float32 { return -3 + 11*ease((22-x)/22) + 10*ease((x-42)/22) },
		dark: frame.Color{R: 5, G: 20, B: 10}, lit: frame.Color{R: 82, G: 112, B: 22}, depth: mistNearest, seed: 490})
}

func (g *giantsAtDawnForest) plantHangings() {
	dark, lit := frame.Color{R: 18, G: 44, B: 14}, frame.Color{R: 118, G: 136, B: 34}
	for _, strand := range []struct {
		x, y   float32
		long   int
		leaves bool
	}{{15, 13, 11, false}, {18, 13, 15, false}, {22, 11, 9, false}, {46, 6, 13, false}, {49, 8, 20, true}, {2, 9,
		25, true}, {62, 8, 28, true}} {
		g.hanging = append(g.hanging, newMistVine(strand.x, strand.y, strand.long, strand.leaves, dark, lit,
			500+int(strand.x)))
	}
}

func (g *giantsAtDawnForest) plantFerns() {
	for index, fern := range []struct {
		x, y, size, to float32
		fronds         int
	}{{13, 60, 9, 0.2, 5}, {48, 58, 9, -0.2, 5}, {4, 66, 15, 0.2, 5}, {59, 66, 17, -0.2, 5}, {31, 66, 8, 0, 5}} {
		dark, lit := frame.Color{R: 14, G: 40, B: 14}, frame.Color{R: 80, G: 122, B: 30}
		if index >= 2 {
			// Those at the very front stand in the shade
			dark, lit = frame.Color{R: 4, G: 22, B: 13}, frame.Color{R: 26, G: 84, B: 34}
		}
		g.ferns = append(g.ferns, newMistFern(fern.x, fern.y, fern.size, fern.to, fern.fronds, dark, lit, 520+index))
	}
}

func (g *giantsAtDawnForest) placeMushrooms() {
	blue, mint := frame.Color{R: 40, G: 190, B: 255}, frame.Color{R: 60, G: 255, B: 170}
	g.mushrooms = []mistMushroom{
		{shape: mistTallMushroom, x: 19, y: 51, color: blue, pulses: 20, reach: 4},
		{shape: mistButton, x: 26, y: 55, color: blue, pulses: 20, begins: 200, reach: 3},
		{shape: mistMushroomCap, x: 38, y: 50, color: mint, pulses: 24, begins: 500, reach: 3},
		{shape: mistButton, x: 34, y: 55, color: mint, pulses: 24, begins: 650, reach: 2},
		{shape: mistShelf, x: 9, y: 34, color: blue, pulses: 15, begins: 300, reach: 3},
		{shape: mistShelf, x: 11, y: 39, color: blue, pulses: 15, begins: 420, reach: 2},
		{shape: mistShelf, x: 50, y: 36, color: mint, pulses: 18, begins: 800, reach: 3},
	}
}

var dawnDeerInks = map[byte]frame.Color{'b': {R: 122, G: 64, B: 24}, 'l': {R: 206, G: 126, B: 48},
	'a': {R: 236, G: 190, B: 110},
	'd': {R: 54, G: 30, B: 14}, 'w': {R: 246, G: 214, B: 150}}

var dawnStagBody = []string{
	"........a..a.a",
	"........a.aa.a",
	".........aaaa.",
	"..........bb..",
	".........lbdbb",
	".........lbbb.",
	".........lbb..",
	"w.lllllllbbb..",
	"wbbbbbbbbbbb..",
	".bbbbbbbbbbb..",
	".bbbwwwwbbb...",
}

var dawnDoeBody = []string{
	"........l.l.",
	"........lbl.",
	"........bdbb",
	"........lbb.",
	".......lbb..",
	"wlllllllbb..",
	"wbbbbbbbbb..",
	".bbwwwwbb...",
}

var (
	dawnStagStands = newMistGait(dawnDeerInks, dawnStagBody,
		[]string{".bb.....bb....", ".b.b....b.b...", ".d.d....d.d..."})[0]
	dawnStagWalks = newMistGait(dawnDeerInks, dawnStagBody,
		[]string{".bb.....bb....", "b..b....b.b...", "d...d..d...d.."},
		[]string{".bb.....bb....", ".b.b....bb....", ".d..d...d.d..."},
		[]string{".bb.....bb....", "..bb.....bb...", "..d......d...."},
		[]string{".bb.....bb....", ".b.b....b.b...", "d..d...d..d..."})
	dawnDoeStands = newMistGait(dawnDeerInks, dawnDoeBody, []string{".b.b...b.b..", ".d.d...d.d.."})[0]
	dawnDoeWalks  = newMistGait(dawnDeerInks, dawnDoeBody,
		[]string{".b.b...b.b..", "d...d.d...d."},
		[]string{".bb....bb...", ".d.d...d.d.."},
		[]string{"..b.....b...", "..d.....d..."},
		[]string{".b.b...bb...", ".d..d..d.d.."})
)

var dawnFoxInks = map[byte]frame.Color{'o': {R: 214, G: 92, B: 22}, 'l': {R: 250, G: 142, B: 48},
	'w': {R: 240, G: 214, B: 170},
	'd': {R: 62, G: 26, B: 14}, 'e': {R: 12, G: 8, B: 4}}

var dawnFoxBody = []string{
	"...........l.l.",
	"...........lll.",
	"wl.........lelw",
	".oo..lllllloowd",
	"..ooooooooooow.",
	".....oooooow...",
}

var (
	dawnFoxStands = newMistGait(dawnFoxInks, dawnFoxBody, []string{".....d.d..d.d..", ".....d.d..d.d.."})[0]
	dawnFoxTrots  = newMistGait(dawnFoxInks, dawnFoxBody,
		[]string{".....d.d..d.d..", "....d...dd...d."},
		[]string{".....d.d..d.d..", ".....d..d.d.d.."},
		[]string{"......dd...dd..", "......d....d..."},
		[]string{".....d.d..d.d..", ".....dd...d..d."})
)

var dawnSquirrelInks = map[byte]frame.Color{'o': {R: 220, G: 96, B: 28}, 'l': {R: 255, G: 164, B: 74},
	'd': {R: 40, G: 16, B: 8}}

// The squirrel runs up the trunk with its tail behind it, and sits on the bough.
var (
	dawnSquirrelClimbs = []*stamp{
		newStamp(dawnSquirrelInks, ".oo", "ood", "oo.", ".oo", "l..", "lo.", ".l."),
		newStamp(dawnSquirrelInks, ".oo", ".od", "ooo", "oo.", ".l.", "ol.", "l.."),
	}
	dawnSquirrelSits = newStamp(dawnSquirrelInks, "ll..o.", "ol.odo", "ol.oo.", ".oooll", "..ooo.")
	dawnSquirrelRuns = []*stamp{
		newStamp(dawnSquirrelInks, ".ll...o.", "lo..oodo", "...oooo.", "...o..o."),
		newStamp(dawnSquirrelInks, "......o.", "lll.oodo", "..ooooo.", "..o...o."),
	}
)

var dawnWoodpeckerInks = map[byte]frame.Color{'r': {R: 255, G: 30, B: 24}, 'k': {R: 26, G: 24, B: 34},
	'w': {R: 230, G: 226, B: 210},
	'y': {R: 190, G: 170, B: 120}}

// The woodpecker leans back from the trunk and strikes it.
var (
	dawnWoodpeckerLeans = newStamp(dawnWoodpeckerInks, ".rr..", "rwky.", ".ww..", "kww..", "kkw..", ".kk..",
		".k...")
	dawnWoodpeckerStrikes = newStamp(dawnWoodpeckerInks, "..rr.", ".rwky", ".ww..", "kww..", "kkw..", ".kk..",
		".k...")
	dawnWoodpeckerDrums = []*stamp{dawnWoodpeckerStrikes, dawnWoodpeckerLeans}
	dawnWoodpeckerWaits = []*stamp{dawnWoodpeckerLeans}
)

// Three creatures that live only here. Tuffet is a tussock of moss that wades on three thin legs and has its
// two eyes on stalks. Barkskate is flat, with a hem of violet lights, and glides down bark as a ray does over
// sand. Crozel carries a curled fern head on its back and looks out from under it.
var (
	dawnTuffetInks = map[byte]frame.Color{'m': {R: 70, G: 122, B: 34}, 'g': {R: 36, G: 78, B: 26},
		'e': {R: 255, G: 170, B: 60},
		's': {R: 90, G: 74, B: 40}}
	dawnTuffetWades = []*stamp{
		newStamp(dawnTuffetInks, "...e.e", "...s.s", ".mmmmm", "mgmgmg", ".ggmg.", ".s.s.s", ".s.s.s"),
		newStamp(dawnTuffetInks, "...e.e", "...s.s", ".mmmmm", "mgmgmg", ".ggmg.", ".s.s.s", "s..s..", "...s.."),
	}
	dawnBarkskateInks = map[byte]frame.Color{'b': {R: 84, G: 56, B: 44}, 'v': {R: 176, G: 74, B: 255},
		't': {R: 112, G: 66, B: 120}}
	dawnBarkskate = []*stamp{
		newStamp(dawnBarkskateInks, "..t..", "..t..", ".vbv.", "vbbbv", "bbbbb", ".vbv."),
		newStamp(dawnBarkskateInks, ".t...", "..t..", ".bvb.", "bbbbb", "vbbbv", ".vbv."),
	}
	dawnCrozelInks = map[byte]frame.Color{'f': {R: 120, G: 196, B: 60}, 'p': {R: 210, G: 80, B: 120},
		'e': {R: 230, G: 250, B: 255}}
	dawnCrozel = []*stamp{
		newStamp(dawnCrozelInks, ".ff...", "f..f..", "f.ff..", ".f..pp", "..fppe", "..p.p."),
		newStamp(dawnCrozelInks, ".ff...", "f..f..", "f.ff..", ".f..pp", "..fppp", "..p.p."),
	}
)

func (g *giantsAtDawnForest) placeAnimals() {
	g.inMist = []mistTraveller{
		{way: []mistPlace{{300, -14, dawnTrailY + 4}, {560, 23, dawnTrailY + 4}, {760, 23, dawnTrailY + 4},
			{1060, 64, dawnTrailY + 3}},
			rests: dawnStagStands, moves: dawnStagWalks, stride: 1.6, depth: mistMiddle},
		{way: []mistPlace{{420, -14, dawnTrailY + 5}, {600, 11, dawnTrailY + 5}, {800, 11, dawnTrailY + 5},
			{1180, 64, dawnTrailY + 4}},
			rests: dawnDoeStands, moves: dawnDoeWalks, stride: 1.4, depth: mistMiddle},
		{way: []mistPlace{{2560, 41, dawnTrailY + 3}, {2620, 33, dawnTrailY + 3}, {2690, 33, dawnTrailY + 3},
			{2760, 24, dawnTrailY + 3}, {2860, 12, dawnTrailY + 3}},
			rests: dawnTuffetWades[0], moves: dawnTuffetWades, stride: 1.5, depth: mistMiddle},
	}
	g.near = []mistTraveller{
		{way: []mistPlace{{1840, 64, dawnBankY + 1}, {1990, 27, dawnBankY + 2}, {2080, 27, dawnBankY + 2},
			{2230, -16, dawnBankY + 3}},
			rests: dawnFoxStands, moves: dawnFoxTrots, stride: 1.5, depth: mistNearest},
		// Up the left giant, out along the bough and back
		{way: []mistPlace{{1240, 14, 52}, {1300, 13, 36}, {1340, 13, 36}, {1390, 12, 15}},
			rests: dawnSquirrelClimbs[0], moves: dawnSquirrelClimbs, stride: 2, depth: mistNearest},
		{way: []mistPlace{{1390, 12, 12}, {1420, 18, 11}, {1620, 18, 11}, {1650, 8, 12}},
			rests: dawnSquirrelSits, moves: dawnSquirrelRuns, stride: 2, depth: mistNearest},
	}
	g.placeBirds()

	const trunkX, trunkFootY = 43, 33
	g.acts = []mistAct{
		{begins: 60, lasts: 90, x: trunkX, footY: trunkFootY, beat: 90, pictures: dawnWoodpeckerWaits},
		{begins: 150, lasts: 44, x: trunkX, footY: trunkFootY, beat: 2, pictures: dawnWoodpeckerDrums},
		{begins: 194, lasts: 76, x: trunkX, footY: trunkFootY, beat: 90, pictures: dawnWoodpeckerWaits},
		{begins: 270, lasts: 44, x: trunkX, footY: trunkFootY, beat: 2, pictures: dawnWoodpeckerDrums},
		{begins: 314, lasts: 66, x: trunkX, footY: trunkFootY, beat: 90, pictures: dawnWoodpeckerWaits},
		{begins: 1000, lasts: 600, x: 54, footY: 22, beat: 40,
			pictures: []*stamp{mistOwlLooks, mistOwlLooks, mistOwlBlinks, mistOwlLooks, mistOwlTurns, mistOwlTurns}},
		{begins: 3060, lasts: 180, x: 7, footY: 58, beat: 36, pictures: dawnCrozel},
	}
	for down := range 22 {
		g.acts = append(g.acts, mistAct{begins: 2300 + 9*down, lasts: 9, x: 53, footY: 28 + down, beat: 9,
			pictures: dawnBarkskate[down/2%2 : down/2%2+1]})
	}
}

func (g *giantsAtDawnForest) placeBirds() {
	dark, warm := newMistWings(frame.Color{R: 52, G: 34, B: 16}), newMistWings(frame.Color{R: 255, G: 120, B: 60})
	for _, bird := range []struct{ late, x, y float32 }{{0, 0, 0}, {9, -2, 4}, {14, 2, -4}, {26, 0, 2}, {33, -1, 7}} {
		late := int(bird.late)
		g.birds = append(g.birds, mistTraveller{way: []mistPlace{{late + 760, 48 + bird.x, 24 + bird.y},
			{late + 830, 36, 18 + bird.y},
			{late + 900, 24, 22 + bird.y}, {late + 970, 6, 12 + bird.y}}, moves: dark, beat: 4, depth: mistFar})
	}
	g.near = append(g.near,
		// The woodpecker comes and goes
		mistTraveller{way: []mistPlace{{0, 16, 8}, {25, 28, 24}, {60, 43, 29}}, moves: warm, beat: 3,
			depth: mistNearest},
		mistTraveller{way: []mistPlace{{380, 43, 29}, {420, 26, 24}, {460, 10, 6}, {470, 6, -2}}, moves: warm,
			beat: 3, depth: mistNearest},
		// Two that chase each other round the clearing
		mistTraveller{way: []mistPlace{{1660, -5, 20}, {1700, 20, 30}, {1740, 40, 22}, {1775, 34, 10},
			{1810, 20, 16}, {1850, 30, 32}, {1910, 66, 18}},
			moves: warm, beat: 3, depth: mistNearest},
		mistTraveller{way: []mistPlace{{1672, -5, 23}, {1712, 20, 32}, {1752, 40, 24}, {1787, 34, 12},
			{1822, 20, 18}, {1862, 30, 34}, {1922, 66, 22}},
			moves: newMistWings(frame.Color{R: 90, G: 170, B: 255}), beat: 3, depth: mistNearest},
		mistTraveller{way: []mistPlace{{3300, 66, 26}, {3350, 44, 14}, {3400, 24, 28}, {3460, -6, 16}}, moves: warm,
			beat: 3, depth: mistNearest})
}

// The ferns by their places in the list: what goes through each of them, a moment before it is seen.
var dawnRustles = []mistRustle{
	{plant: 1, begins: 1810, lasts: 80}, {plant: 3, begins: 1800, lasts: 100}, {plant: 4, begins: 1950, lasts: 70},
	{plant: 0, begins: 2110, lasts: 80}, {plant: 2, begins: 2150, lasts: 100},
	{plant: 0, begins: 1200, lasts: 70}, {plant: 0, begins: 3030, lasts: 50}, {plant: 2, begins: 300, lasts: 60},
}

func (g *giantsAtDawnForest) draw(f *frame.Frame, step int) {
	const loop = giantsAtDawnLoopSteps
	f.CopyFrom(&g.still.picture)
	drawMistTravellers(f, &g.still, g.birds, step)
	g.farMist.draw(f, step, loop)
	drawMistTravellers(f, &g.still, g.inMist, step)
	g.nearMist.draw(f, step, loop)
	g.shafts.drawShafts(f, step, loop)
	drawMistMotes(f, g.motes, frame.Color{R: 255, G: 220, B: 130}, 230, step, loop)
	drawMistActs(f, &g.still, g.acts, step)
	drawMistPlants(f, g.hanging, nil, 1.6, step, loop)
	drawMistTravellers(f, &g.still, g.near, step)
	drawMistPlants(f, g.ferns, dawnRustles, 1.1, step, loop)
	g.dapples.drawDapples(f, step, loop)
	drawMistMushrooms(f, g.mushrooms, step, loop)
}

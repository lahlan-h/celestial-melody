package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// fernHollowLoopSteps is a minute and a half.
const fernHollowLoopSteps = 2700

// fernHollowForest is a hollow after rain, seen from under the ferns: a leaning giant and its roots on the left,
// creepers hanging on the right, water dripping from the leaves, and a soft green light at the heart of the wood.
type fernHollowForest struct {
	still                 mistPainting
	farMist, lowMist      *mistBank
	shafts, dapples       *mistSunlight
	creepers, small, tall []*mistPlant
	motes                 []mistMote
	far, middle, near     []mistTraveller
	acts                  []mistAct
	mushrooms             []mistMushroom
	drips                 []mistDrip
}

const (
	hollowHeartX = 36
	hollowHeartY = 30
	// hollowPathY is the row the boars walk on, across the floor of the hollow.
	hollowPathY = 49
)

// hollowFloor dips to the heart of the hollow and climbs on both sides, and hollowLip is the edge before it.
func hollowFloor(x float32) float32 { return 45 - (x-hollowHeartX)*(x-hollowHeartX)*0.012 }
func hollowLip(x float32) float32   { return 58 - (x-34)*(x-34)*0.009 }

func newFernHollowForest() forestBackground {
	made := &fernHollowForest{}
	made.paint()

	still := &made.still
	made.farMist = newMistBank(still, frame.Color{R: 76, G: 126, B: 58}, func(float32) float32 { return 37 }, 13,
		170, mistMiddle, 1, 601)
	made.lowMist = newMistBank(still, frame.Color{R: 34, G: 92, B: 72}, func(float32) float32 { return 47 }, 7, 170,
		mistNear, -1, 611)

	made.shafts = newMistSunlight(frame.Color{R: 206, G: 236, B: 96}, 5, 9, 621)
	made.shafts.addShafts(still, 0.45, func(x, y float32) float32 {
		return 0.42 * ease((y-6)/14) * ease((50-y)/22) * ease((x-12)/10) * ease((60-x)/12)
	})
	made.dapples = newMistSunlight(frame.Color{R: 236, G: 236, B: 110}, 6, 10, 631)
	made.dapples.addDapples(still, func(x, y float32) float32 {
		return 0.5 * ease((y-24)/18) * ease((62-y)/8)
	})

	made.plant()
	made.motes = scatterMistMotes(20, 16, 12, 56, 48, 5, 9, 641)
	made.placeMushrooms()
	made.placeAnimals()
	made.drips = []mistDrip{{x: 47, fromY: 17, toY: 47, drops: 18},
		{x: 24, fromY: 12, toY: 46, drops: 12, begins: 70},
		{x: 56, fromY: 26, toY: 52, drops: 15, begins: 130}, {x: 39, fromY: 9, toY: 49, drops: 10, begins: 40},
		{x: 30, fromY: 10, toY: 53, drops: 9, begins: 200}}
	return made
}

func (h *fernHollowForest) paint() {
	still := &h.still
	still.paintGlow(hollowHeartX, hollowHeartY, 34, 36,
		[]frame.Color{{R: 238, G: 232, B: 126}, {R: 148, G: 184, B: 62},
			{R: 62, G: 116, B: 44}, {R: 22, G: 72, B: 42}, {R: 8, G: 40, B: 36}, {R: 3, G: 18, B: 22}})
	for _, far := range []struct{ foot, half, lean float32 }{{23, 1, -3}, {29, 0.7, 1}, {34, 1.1, -1}, {41, 0.7, 2},
		{45, 1.2, 3}, {52, 0.8, 1}} {
		still.paintTrunk(mistTrunk{foot: far.foot, groundY: 44, lean: far.lean, half: far.half, flare: 0.9,
			dark: frame.Color{R: 24, G: 58, B: 30}, lit: frame.Color{R: 52, G: 90, B: 36}, rim: frame.Color{R: 120,
				G: 156, B: 60},
			rimSide: -1, haze: frame.Color{R: 72, G: 116,
				B: 44}, hazeShare: 0.45, depth: mistFar, seed: 700 + int(far.foot)})
	}
	still.paintCanopy(mistCanopy{reaches: func(x float32) float32 { return 6 + 0.014*(x-hollowHeartX)*(x-hollowHeartX) },
		dark: frame.Color{R: 10, G: 42, B: 26}, lit: frame.Color{R: 96, G: 146, B: 46}, depth: mistFar, seed: 720})
	still.paintGround(hollowFloor, frame.Color{R: 128, G: 164, B: 52}, frame.Color{R: 32, G: 82, B: 34},
		frame.Color{R: 10, G: 38, B: 28}, mistBeyond, 730)

	bark := mistTrunk{dark: frame.Color{R: 12, G: 24, B: 20}, lit: frame.Color{R: 48, G: 58, B: 30},
		rim: frame.Color{R: 176, G: 188, B: 72}, moss: frame.Color{R: 34, G: 88, B: 28}, mossShare: 0.4,
		haze: frame.Color{R: 30, G: 72, B: 44}, hazeShare: 0.35, depth: mistMiddle}
	right := bark
	right.foot, right.groundY, right.lean, right.half, right.flare, right.rimSide, right.seed = 55, 49, -5, 3.2, 3, -1, 741
	still.paintTrunk(right)

	still.paintGround(hollowLip, frame.Color{R: 60, G: 108, B: 36}, frame.Color{R: 10, G: 38, B: 20},
		frame.Color{R: 2, G: 12, B: 10}, mistNear, 750)
	giant := bark
	giant.dark, giant.lit = frame.Color{R: 13, G: 13, B: 14}, frame.Color{R: 86, G: 62, B: 34}
	giant.rim, giant.hazeShare, giant.depth = frame.Color{R: 226, G: 206, B: 82}, 0, mistNearest
	giant.foot, giant.groundY, giant.lean, giant.half, giant.flare, giant.rimSide, giant.seed = 9, 56, -7, 7, 8, 1, 761
	still.paintTrunk(giant)
	h.paintRoots()
	still.paintCanopy(mistCanopy{reaches: func(x float32) float32 { return 2 + 9*ease((x-38)/24) + 7*ease((16-x)/16) },
		dark: frame.Color{R: 3, G: 20, B: 13}, lit: frame.Color{R: 62, G: 118, B: 30}, depth: mistNearest, seed: 770})
}

// paintRoots lets the giant's roots arch out over the floor of the hollow, with the dark under them where
// something lives.
func (h *fernHollowForest) paintRoots() {
	dark, lit := frame.Color{R: 34, G: 26, B: 16}, frame.Color{R: 104, G: 92, B: 38}
	for y := 45; y < 57; y++ {
		for x := 5; x < 17; x++ {
			across, up := (float32(x)-10.5)/5.6, (57-float32(y))/11
			if across*across+up*up < 1 {
				h.still.put(x, y, frame.Color{}, mistNearest)
			}
		}
	}
	h.still.paintBough(14, 44, 27, 55, -3.5, 3, dark, lit, mistNearest)
	h.still.paintBough(13, 41, 21, 57, -3, 3, dark, lit, mistNearest)
	h.still.paintBough(3, 47, 17, 47, -2.5, 1, dark, scaled(lit, 150), mistNearest)
}

func (h *fernHollowForest) plant() {
	dark, lit := frame.Color{R: 8, G: 42, B: 18}, frame.Color{R: 96, G: 158, B: 42}
	for _, strand := range []struct {
		x, y   float32
		long   int
		leaves bool
	}{{61, 8, 38, true}, {57, 9, 26, true}, {52, 8, 14, true}, {47, 6, 11, false}, {43, 4, 8, false}, {17, 7, 16,
		true},
		{21, 5, 9, false}, {2, 8, 24, true}, {30, 2, 8, false}} {
		h.creepers = append(h.creepers, newMistVine(strand.x, strand.y, strand.long, strand.leaves, dark, lit,
			800+int(strand.x)))
	}
	for index, fern := range []struct {
		x, y, size, to float32
	}{{29, 57, 7, 0.1}, {44, 57, 8, -0.1}, {53, 53, 9, -0.3}} {
		h.small = append(h.small, newMistFern(fern.x, fern.y, fern.size, fern.to, 5,
			frame.Color{R: 10, G: 46, B: 18}, frame.Color{R: 78, G: 138, B: 38}, 820+index))
	}
	for index, fern := range []struct {
		x, y, size, to float32
		fronds         int
	}{{-1, 67, 23, 0.4, 5}, {59, 67, 21, -0.1, 6}, {20, 69, 13, 0.15, 5}, {42, 70, 12, -0.2, 5}} {
		h.tall = append(h.tall, newMistFern(fern.x, fern.y, fern.size, fern.to, fern.fronds,
			frame.Color{R: 4, G: 26, B: 16}, frame.Color{R: 48, G: 124, B: 44}, 830+index))
	}
}

func (h *fernHollowForest) placeMushrooms() {
	rose, amber := frame.Color{R: 255, G: 70, B: 150}, frame.Color{R: 255, G: 140, B: 30}
	h.mushrooms = []mistMushroom{
		{shape: mistTallMushroom, x: 33, y: 52, color: rose, pulses: 15, reach: 4},
		{shape: mistMushroomCap, x: 38, y: 54, color: rose, pulses: 15, begins: 180, reach: 3},
		{shape: mistButton, x: 30, y: 56, color: rose, pulses: 18, begins: 400, reach: 2},
		{shape: mistMushroomCap, x: 51, y: 50, color: amber, pulses: 20, begins: 600, reach: 3},
		{shape: mistShelf, x: 11, y: 24, color: amber, pulses: 12, begins: 100, reach: 3},
		{shape: mistShelf, x: 12, y: 30, color: amber, pulses: 12, begins: 260, reach: 3},
		{shape: mistShelf, x: 13, y: 35, color: amber, pulses: 12, begins: 420, reach: 2},
	}
}

var hollowBoarInks = map[byte]frame.Color{'b': {R: 92, G: 50, B: 28}, 'l': {R: 176, G: 112, B: 54},
	'd': {R: 34, G: 18, B: 12},
	'w': {R: 250, G: 236, B: 190}, 'p': {R: 200, G: 110, B: 90}, 's': {R: 230, G: 176, B: 92}, 'e': {R: 8, G: 4,
		B: 2}}

var hollowBoarBody = []string{
	"...lllll.l...",
	".llbbbbblll..",
	"lbbbbbbblbelb",
	"bbbbbbbbbbbbp",
	"b.bbbbbbbbw..",
}

// The sow roots in the earth where she stops, and her three striped piglets run after her.
var (
	hollowBoarRoots = newStamp(hollowBoarInks, "...lllll.....", ".llbbbbbl.l..", "lbbbbbbbblll.", "bbbbbbbbbbeb.",
		"b.bbbbbbbbbbp", "..d.d..d.d.w.")
	hollowBoarWalks = newMistGait(hollowBoarInks, hollowBoarBody, []string{"..d.d..d.d..."},
		[]string{"...dd...dd..."},
		[]string{"..d..d.d..d.."}, []string{"...d....d...."})
	hollowPigletStands = newStamp(hollowBoarInks, ".sss.b.", "sbbbbep", "bssssb.", ".d..d..")
	hollowPigletRuns   = []*stamp{
		newStamp(hollowBoarInks, ".sss.b.", "sbbbbep", "bssssb.", "d....d."),
		newStamp(hollowBoarInks, ".sss.b.", "sbbbbep", "bssssb.", ".dd.d.."),
	}
)

var hollowHareInks = map[byte]frame.Color{'h': {R: 150, G: 100, B: 54}, 'l': {R: 214, G: 158, B: 92},
	'p': {R: 226, G: 130, B: 110},
	'w': {R: 255, G: 246, B: 224}, 'e': {R: 10, G: 6, B: 4}}

var (
	hollowHareSits = newStamp(hollowHareInks, "...l.l.", "...p.l.", "...lll.", "..lhheh", ".hhhhh.", "whhlhl.",
		".hh.ll.")
	hollowHareHops = []*stamp{
		newStamp(hollowHareInks, "...l.l.", "...p.l.", ".hhlll.", "whhhheh", ".hhhhh.", ".hh.hl."),
		newStamp(hollowHareInks, "...ll...", "..pplll.", ".hhhhheh", "whhhhhl.", "hh....ll"),
	}
)

var hollowHedgehogInks = map[byte]frame.Color{'q': {R: 84, G: 62, B: 44}, 'l': {R: 170, G: 134, B: 88},
	'f': {R: 224, G: 170, B: 110},
	'e': {R: 8, G: 6, B: 4}}

var hollowHedgehogWalks = []*stamp{
	newStamp(hollowHedgehogInks, ".lqlq..", "qlqlqf.", "lqlqfef", ".f..f.."),
	newStamp(hollowHedgehogInks, ".lqlq..", "qlqlqf.", "lqlqfef", "..ff..."),
}

// Three creatures that live only here. Trivet is all that is seen of something under the roots: three eyes, one
// over two, that do not blink together. A sashling is a ribbon that swims through the air, coral with a mint
// head. Quillop stands on two legs behind the trunk, teal, with a crest like the new moon.
var (
	hollowTrivetInks = map[byte]frame.Color{'t': {R: 255, G: 176, B: 40}, 'u': {R: 180, G: 255, B: 90},
		'c': {R: 70, G: 34, B: 12}}
	hollowTrivetOpen = newStamp(hollowTrivetInks, "...u..", "......", ".t...t")
	hollowTrivet     = []*stamp{
		hollowTrivetOpen, hollowTrivetOpen, newStamp(hollowTrivetInks, "...c..", "......", ".t...t"),
		hollowTrivetOpen, newStamp(hollowTrivetInks, "...u..", "......", ".c...t"),
		newStamp(hollowTrivetInks, "...u..", "......", ".t...c"),
	}
	hollowSashlingInks = map[byte]frame.Color{'c': {R: 255, G: 96, B: 84}, 'd': {R: 150, G: 40, B: 60},
		'm': {R: 130, G: 255, B: 200}}
	hollowSashlingSwims = []*stamp{
		newStamp(hollowSashlingInks, ".cc.....", "d..c..cm", "....cc..", "........"),
		newStamp(hollowSashlingInks, "...cc...", "..c..c..", "dc....cm", "........"),
		newStamp(hollowSashlingInks, "....cc..", "d..c..cm", ".cc.....", "........"),
		newStamp(hollowSashlingInks, "dc....cm", "..c..c..", "...cc...", "........"),
	}
	hollowQuillopInks = map[byte]frame.Color{'q': {R: 24, G: 150, B: 150}, 'k': {R: 200, G: 250, B: 220},
		'b': {R: 10, G: 84, B: 100},
		'e': {R: 255, G: 240, B: 120}}
	hollowQuillopLooks = newStamp(hollowQuillopInks, "k...k", ".kkk.", ".qqq.", "bqqeq", "bqqqq", ".bqq.", ".b.q.")
)

func (h *fernHollowForest) placeAnimals() {
	h.middle = []mistTraveller{
		{way: []mistPlace{{240, 66, hollowPathY}, {470, 36, hollowPathY}, {620, 36, hollowPathY},
			{860, 2, hollowPathY + 1}},
			rests: hollowBoarRoots, moves: hollowBoarWalks, stride: 1.4, depth: mistMiddle},
		// The quillop looks round the right trunk and draws back
		{way: []mistPlace{{1990, 53, 48}, {2010, 48, 48}, {2110, 48, 48}, {2130, 53, 48}},
			rests: hollowQuillopLooks, moves: []*stamp{hollowQuillopLooks}, stride: 1, depth: mistMiddle},
	}
	for nth := range 3 {
		late, waitsX := 22*nth, 50+7*float32(nth)
		h.middle = append(h.middle, mistTraveller{way: []mistPlace{{310 + late, 66, hollowPathY + 1},
			{480 + late, waitsX, hollowPathY + 1},
			{640 + late/2, waitsX, hollowPathY + 1}, {900 + late, 6, hollowPathY + 2}},
			rests: hollowPigletStands, moves: hollowPigletRuns, stride: 1.2, depth: mistMiddle})
	}

	h.near = []mistTraveller{
		{way: hollowHareWay(), rests: hollowHareSits, moves: hollowHareHops, stride: 1.3, depth: mistNearest},
		{way: []mistPlace{{2180, 66, 57}, {2400, 32, 60}, {2440, 32, 60}, {2660, 2, 60}},
			rests: hollowHedgehogWalks[0], moves: hollowHedgehogWalks, stride: 1, depth: mistNearest},
		{way: []mistPlace{{1730, 50, 14}, {1780, 42, 20}, {1840, 46, 27}, {1900, 58, 24}, {1930, 66, 28}},
			moves: hollowSashlingSwims, beat: 6, depth: mistNearest},
	}
	h.acts = []mistAct{
		{begins: 960, lasts: 150, x: 7, footY: 53, beat: 25, pictures: hollowTrivet, depth: mistNearest},
		{begins: 2440, lasts: 150, x: 7, footY: 53, beat: 25, pictures: hollowTrivet, depth: mistNearest},
	}
	h.placeBirds()
}

// hollowHareWay takes the hare across the lip of the hollow in hops, with a long look round on the way.
func hollowHareWay() []mistPlace {
	const hop, groundY = 4.8, 59
	step, x := 1180, float32(-8)
	way := []mistPlace{{step, x, groundY}}
	for nth := range 15 {
		waits := 10
		if nth == 7 {
			waits = 150
		}
		way = append(way, mistPlace{step + 6, x + hop/2, groundY - 2}, mistPlace{step + 12, x + hop, groundY},
			mistPlace{step + 12 + waits, x + hop, groundY})
		step, x = step+12+waits, x+hop
	}
	return way
}

var hollowBirdInks = map[byte]frame.Color{'b': {R: 40, G: 130, B: 255}, 'o': {R: 255, G: 130, B: 50},
	'w': {R: 240, G: 240, B: 220},
	'k': {R: 12, G: 12, B: 24}}

// The small blue bird sits on the root and sings, looking one way and the other.
var hollowBirdSings = []*stamp{
	newStamp(hollowBirdInks, "..bb.", "..bkw", "bboo.", ".bw.."),
	newStamp(hollowBirdInks, "...bw", "..bk.", "bboow", ".bw.."),
	newStamp(hollowBirdInks, "..bb.", ".wkb.", "bboo.", ".bw.."),
}

func (h *fernHollowForest) placeBirds() {
	blue, shade := newMistWings(hollowBirdInks['b']), newMistWings(frame.Color{R: 12, G: 40, B: 24})
	for _, bird := range []struct {
		late int
		y    float32
	}{{0, 0}, {10, 4}, {17, -3}, {30, 1}} {
		h.far = append(h.far,
			mistTraveller{way: []mistPlace{{bird.late + 1330, 14, 18 + bird.y}, {bird.late + 1390, 30, 25 + bird.y},
				{bird.late + 1450, 42, 17 + bird.y}, {bird.late + 1520, 62,
					13 + bird.y}}, moves: shade, beat: 4, depth: mistFar},
			mistTraveller{way: []mistPlace{{bird.late + 2240, 62, 22 + bird.y}, {bird.late + 2310, 42, 28 + bird.y},
				{bird.late + 2370, 28, 20 + bird.y}, {bird.late + 2430, 12,
					24 + bird.y}}, moves: shade, beat: 4, depth: mistFar})
	}
	const perchX, perchY = 19, 43
	h.near = append(h.near,
		mistTraveller{way: []mistPlace{{20, 66, 10}, {60, 44, 24}, {90, 30, 34}, {110, perchX, perchY}},
			moves: blue, beat: 3, depth: mistNearest},
		mistTraveller{way: []mistPlace{{230, perchX, perchY}, {260, 32, 30}, {300, 44, 32}, {340, 40, 16},
			{390, 20, 12}, {440, -6, 20}},
			moves: blue, beat: 3, depth: mistNearest},
		mistTraveller{way: []mistPlace{{1560, -6, 30}, {1610, 24, 22}, {1650, 40, 34}, {1700, 66, 20}}, moves: blue,
			beat: 3, depth: mistNearest})
	h.acts = append(h.acts, mistAct{begins: 110, lasts: 120, x: perchX, footY: perchY + 1, beat: 12,
		pictures: hollowBirdSings, depth: mistNearest})
}

// The small ferns by their places in the list, and the tall ones by theirs: what goes through them.
var (
	hollowSmallRustles = []mistRustle{{plant: 2, begins: 180, lasts: 90}, {plant: 2, begins: 320, lasts: 80},
		{plant: 1, begins: 2330, lasts: 60}, {plant: 0, begins: 2500, lasts: 60}, {plant: 2, begins: 1975, lasts: 40}}
	hollowTallRustles = []mistRustle{{plant: 1, begins: 200, lasts: 110}, {plant: 0, begins: 1120, lasts: 110},
		{plant: 2, begins: 1220, lasts: 70}, {plant: 3, begins: 1500, lasts: 60}, {plant: 1, begins: 1540, lasts: 80},
		{plant: 1, begins: 2130, lasts: 110}, {plant: 0, begins: 2570, lasts: 90}}
)

func (h *fernHollowForest) draw(f *frame.Frame, step int) {
	const loop = fernHollowLoopSteps
	f.CopyFrom(&h.still.picture)
	drawMistTravellers(f, &h.still, h.far, step)
	h.farMist.draw(f, step, loop)
	h.shafts.drawShafts(f, step, loop)
	drawMistTravellers(f, &h.still, h.middle, step)
	h.lowMist.draw(f, step, loop)
	drawMistMotes(f, h.motes, frame.Color{R: 226, G: 255, B: 130}, 220, step, loop)
	drawMistPlants(f, h.creepers, nil, 1.5, step, loop)
	drawMistDrips(f, h.drips, frame.Color{R: 150, G: 220, B: 255}, step, loop)
	drawMistActs(f, &h.still, h.acts, step)
	drawMistPlants(f, h.small, hollowSmallRustles, 1, step, loop)
	h.dapples.drawDapples(f, step, loop)
	drawMistMushrooms(f, h.mushrooms, step, loop)
	drawMistTravellers(f, &h.still, h.near, step)
	drawMistPlants(f, h.tall, hollowTallRustles, 1.4, step, loop)
}

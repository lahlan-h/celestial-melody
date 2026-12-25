package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// fallenGiantLoopSteps is two minutes.
const fallenGiantLoopSteps = 3600

// fallenGiantForest is a gully at dusk that the greatest tree of the wood has fallen across: its roots stand in
// the air on the right, the animals use it as a bridge, and a stream runs under it into a pool with fish.
type fallenGiantForest struct {
	still                     mistPainting
	farMist, lowMist          *mistBank
	shafts, dapples           *mistSunlight
	pool, fall                *mistWater
	beards, onBanks, inFront  []*mistPlant
	fireflies                 []mistMote
	far, inPool, onLog, front []mistTraveller
	acts                      []mistAct
	mushrooms                 []mistMushroom
}

const (
	duskHeartX = 37
	duskHeartY = 16
	// duskPoolY is the first row of the pool, which reaches the foot of the panel.
	duskPoolY = 49
	// The waterfall is duskFallWide LEDs wide from duskFallX, and begins at duskFallY.
	duskFallX    = 24
	duskFallY    = 39
	duskFallWide = 4
)

// duskLogTop is the upper edge of the fallen trunk, and duskLogThick how thick it is.
func duskLogTop(x float32) float32   { return 25 + x*0.09 + 0.7*(mistNoise(x/7, 0.5, 0, 901)-0.5) }
func duskLogThick(x float32) float32 { return 7.5 + x*0.055 }

// duskLeftBank and duskRightBank are the edges of the two sides of the gully on a row.
func duskLeftBank(y float32) float32  { return 17 - 0.45*(y-40) + 3*mistNoise(y/4, 0.5, 0, 911) }
func duskRightBank(y float32) float32 { return 47 + 0.35*(y-40) - 3*mistNoise(y/4, 0.5, 0, 921) }

func newFallenGiantForest() forestBackground {
	made := &fallenGiantForest{}
	made.paint()

	still := &made.still
	made.farMist = newMistBank(still, frame.Color{R: 90, G: 44, B: 72}, func(float32) float32 { return 35 }, 13,
		165, mistMiddle, 1, 931)
	made.lowMist = newMistBank(still, frame.Color{R: 50, G: 46, B: 100}, func(float32) float32 { return 46 }, 6,
		150, mistNear, -2, 941)

	made.shafts = newMistSunlight(frame.Color{R: 255, G: 138, B: 76}, 6, 10, 951)
	made.shafts.addShafts(still, 0.7, func(x, y float32) float32 {
		return 0.26 * ease((y-4)/12) * ease((48-y)/20) * ease((x-10)/12)
	})
	made.dapples = newMistSunlight(frame.Color{R: 255, G: 176, B: 96}, 8, 12, 961)
	made.dapples.addDapples(still, func(x, y float32) float32 {
		if y < duskLogTop(x)+duskLogThick(x) {
			return 0.4 * ease((x-4)/10)
		}
		return 0.45
	})
	made.runWater()
	made.plant()
	made.fireflies = scatterMistMotes(16, 6, 34, 58, 60, 7, 17, 971)
	made.placeMushrooms()
	made.placeAnimals()
	return made
}

func (d *fallenGiantForest) paint() {
	still := &d.still
	still.paintGlow(duskHeartX, duskHeartY, 34, 36, []frame.Color{{R: 255, G: 180, B: 84}, {R: 166, G: 64, B: 34},
		{R: 70, G: 26, B: 44}, {R: 30, G: 20, B: 52}, {R: 13, G: 17, B: 46}, {R: 4, G: 12, B: 30}})
	for _, far := range []struct{ foot, half, lean float32 }{{13, 1.4, 1}, {21, 0.9, -1}, {28, 1.1, 1},
		{33, 0.7, -2}, {42, 1, 2}, {49, 1.5, 2}} {
		still.paintTrunk(mistTrunk{foot: far.foot, groundY: 42, lean: far.lean, half: far.half, flare: 0.9,
			dark: frame.Color{R: 32, G: 17, B: 42}, lit: frame.Color{R: 74, G: 34, B: 62}, rim: frame.Color{R: 210,
				G: 96, B: 66},
			rimSide: 1, haze: frame.Color{R: 80, G: 36,
				B: 62}, hazeShare: 0.35, depth: mistFar, seed: 1000 + int(far.foot)})
	}
	still.paintCanopy(mistCanopy{reaches: func(x float32) float32 { return 1 + 0.011*(x-duskHeartX)*(x-duskHeartX) },
		dark: frame.Color{R: 20, G: 20, B: 50}, lit: frame.Color{R: 150, G: 62, B: 60}, depth: mistFar, seed: 1020})
	still.paintGround(func(x float32) float32 { return 40 }, frame.Color{R: 140, G: 74, B: 90},
		frame.Color{R: 50, G: 42, B: 82},
		frame.Color{R: 18, G: 22, B: 50}, mistBeyond, 1030)
	d.paintPool()
	d.paintBanks()

	giant := mistTrunk{foot: 3, groundY: 58, lean: -4, half: 6, flare: 5, rimSide: 1, depth: mistNearest, seed: 1040,
		dark: frame.Color{R: 14, G: 12, B: 22}, lit: frame.Color{R: 70, G: 38, B: 38}, rim: frame.Color{R: 236,
			G: 112, B: 58},
		moss: frame.Color{R: 22, G: 70, B: 44}, mossShare: 0.4}
	still.paintTrunk(giant)
	d.paintLog()
	d.paintRootPlate()
	still.paintCanopy(mistCanopy{reaches: func(x float32) float32 { return -4 + 12*ease((20-x)/20) + 9*ease((x-46)/18) },
		dark: frame.Color{R: 4, G: 14, B: 22}, lit: frame.Color{R: 96, G: 62, B: 44}, depth: mistNearest, seed: 1050})
}

// paintPool lays the water, which holds the light of the sky under the place it comes from.
func (d *fallenGiantForest) paintPool() {
	for y := duskPoolY; y < frame.Height; y++ {
		for x := range frame.Width {
			// Each row is broken off a little to one side of the last, as light is on moving water
			aside := (float32(x) - duskHeartX - 9*(mistNoise(0.5, float32(y)*0.9, 0, 1060)-0.5)) / 11
			sky := ease(1-aside*aside) * (0.6 - 0.035*float32(y-duskPoolY))
			d.still.put(x, y, mixed(frame.Color{R: 7, G: 20, B: 46}, frame.Color{R: 196, G: 82, B: 62}, sky),
				mistMiddle)
		}
	}
	// The ledge that the stream comes over
	for y := duskFallY; y < duskPoolY; y++ {
		for x := duskFallX - 6; x < duskFallX+duskFallWide+6; x++ {
			rough := mistNoise(float32(x)/2, float32(y)/1.6, 0, 1070)
			c := mixed(frame.Color{R: 12, G: 16, B: 34}, frame.Color{R: 74, G: 54, B: 84}, rough)
			if x >= duskFallX && x < duskFallX+duskFallWide {
				c = mixed(frame.Color{R: 18, G: 30, B: 70}, frame.Color{R: 44, G: 62, B: 116},
					float32(y-duskFallY)/10)
			}
			d.still.put(x, y, c, mistBeyond)
		}
	}
}

func (d *fallenGiantForest) paintBanks() {
	for y := 38; y < frame.Height; y++ {
		row := float32(y)
		left, right := duskLeftBank(row), duskRightBank(row)
		for x := range frame.Width {
			inside := max(left-float32(x), float32(x)-right)
			if inside < 0 {
				continue
			}
			rough := mistNoise(float32(x)/2.4, row/1.8, 0, 1080)
			c := mixed(frame.Color{R: 4, G: 14, B: 18}, frame.Color{R: 26, G: 62, B: 44},
				rough*clampUnit(1.2-inside/14))
			if inside < 1 {
				c = mixed(c, frame.Color{R: 150, G: 84, B: 74}, 0.6*rough+0.2)
			}
			d.still.put(x, y, c, mistNear)
		}
	}
}

// paintLog lays the fallen trunk over the gully: the light of the sky along its upper edge, moss over its back,
// and the ridges of its bark running from root to crown.
func (d *fallenGiantForest) paintLog() {
	for x := range frame.Width {
		column := float32(x)
		top, thick := duskLogTop(column), duskLogThick(column)
		for y := int(top); float32(y) < top+thick; y++ {
			down := (float32(y) - top) / thick
			ridge := 0.7*mistNoise(column/9, down*thick*0.9, 0, 1090) + 0.3*mistNoise(column/2.5, down*thick*1.4, 0,
				1091)
			c := mixed(frame.Color{R: 18, G: 12, B: 20}, frame.Color{R: 122, G: 66, B: 50},
				clampUnit((ridge-0.25)*1.6)*(1-0.7*down))
			if mistNoise(column/4, 0.5, 0, 1092)*0.75 > down {
				c = mixed(c, frame.Color{R: 44, G: 84, B: 36}, 0.5+0.5*ridge)
			}
			if y == int(top) {
				c = mixed(c, frame.Color{R: 255, G: 158, B: 76}, 0.25+0.6*mistNoise(column/3, 0.5, 0, 1093))
			}
			d.still.put(x, y, c, mistNearest)
		}
	}
	// What is left of two of its boughs
	d.still.paintBough(17, 27, 13, 18, 0, 2, frame.Color{R: 24, G: 16, B: 22}, frame.Color{R: 190, G: 100, B: 60},
		mistNearest)
	d.still.paintBough(13, 18, 15, 14, 0, 1, frame.Color{R: 24, G: 16, B: 22}, frame.Color{R: 190, G: 100, B: 60},
		mistNearest)
}

// paintRootPlate stands the roots up at the end of the trunk, with the earth that they tore out between them.
func (d *fallenGiantForest) paintRootPlate() {
	const middleX, middleY = 61, 34
	for y := range frame.Height {
		for x := 48; x < frame.Width; x++ {
			dx, dy := float64(x-middleX)*1.35, float64(y-middleY)
			angle := math.Atan2(dy, dx)
			roots := mistNoise(float32(angle)*2.6+20, 0.5, 0, 1100)
			away := float32(math.Hypot(dx, dy))
			if away > 8+8*roots*roots {
				continue
			}
			rings := mistNoise(float32(angle)*4+20, away/5, 0, 1101)
			d.still.put(x, y, mixed(frame.Color{R: 10, G: 8, B: 16}, frame.Color{R: 86, G: 44, B: 36},
				clampUnit(1.7*(rings*0.5+roots*0.5)-0.45)), mistNearest)
		}
	}
	dark, lit := frame.Color{R: 52, G: 28, B: 28}, frame.Color{R: 140, G: 68, B: 42}
	for _, root := range []struct{ toX, toY, sag, thickness float32 }{{53, 13, -2, 4}, {60, 9, 1, 4},
		{49, 21, 2, 4}, {65, 15, 1, 3}} {
		d.still.paintBough(middleX, middleY, root.toX, root.toY, root.sag, root.thickness, dark, lit, mistNearest)
	}
}

func (d *fallenGiantForest) runWater() {
	rowBegins := func(y int) int { return int(256 * mistChance(0, y, 1110)) }
	d.pool = newMistWater(frame.Color{R: 255, G: 176, B: 150}, 11, 0, duskPoolY, frame.Width-1, frame.Height-1,
		1111, 0.52,
		func(x, y int) int { return x*(9-(y-duskPoolY)/4) + rowBegins(y) },
		func(x, y int) float32 {
			if d.still.depth[y*frame.Width+x] != mistMiddle {
				return 0
			}
			return 0.42 - 0.014*float32(max(x-duskHeartX, duskHeartX-x))
		})
	d.fall = newMistWater(frame.Color{R: 190, G: 220, B: 255}, 60, duskFallX, duskFallY, duskFallX+duskFallWide-1,
		duskPoolY, 1121, 0.32,
		func(x, y int) int { return y*13 + x*71 },
		func(x, y int) float32 { return 1 })
}

func (d *fallenGiantForest) plant() {
	for _, strand := range []struct {
		x      float32
		long   int
		leaves bool
	}{{10, 9, false}, {14, 13, true}, {20, 7, false}, {31, 6, false}, {36, 10, false}, {39, 7, false}, {46, 12,
		true}, {51, 8, false}} {
		top := duskLogTop(strand.x) + duskLogThick(strand.x) - 1
		d.beards = append(d.beards, newMistVine(strand.x, top, strand.long, strand.leaves,
			frame.Color{R: 14, G: 38, B: 30}, frame.Color{R: 84, G: 118, B: 58}, 1130+int(strand.x)))
	}
	for _, creeper := range []struct {
		x, y float32
		long int
	}{{3, 8, 20}, {8, 6, 13}, {59, 6, 11}, {63, 7, 17}} {
		d.beards = append(d.beards, newMistVine(creeper.x, creeper.y, creeper.long, true,
			frame.Color{R: 10, G: 30, B: 28}, frame.Color{R: 104, G: 92, B: 50}, 1140+int(creeper.x)))
	}
	for index, fern := range []struct {
		x, y, size, to float32
	}{{11, 57, 8, 0.25}, {55, 56, 8, -0.25}} {
		d.onBanks = append(d.onBanks, newMistFern(fern.x, fern.y, fern.size, fern.to, 5,
			frame.Color{R: 8, G: 36, B: 28}, frame.Color{R: 66, G: 128, B: 62}, 1150+index))
	}
	for index, fern := range []struct {
		x, y, size, to float32
	}{{0, 68, 17, 0.35}, {65, 68, 18, -0.35}} {
		d.inFront = append(d.inFront, newMistFern(fern.x, fern.y, fern.size, fern.to, 5,
			frame.Color{R: 4, G: 22, B: 24}, frame.Color{R: 28, G: 92, B: 66}, 1160+index))
	}
}

func (d *fallenGiantForest) placeMushrooms() {
	aqua, rose := frame.Color{R: 30, G: 220, B: 255}, frame.Color{R: 255, G: 80, B: 190}
	d.mushrooms = []mistMushroom{
		{shape: mistShelf, x: 23, y: 31, color: aqua, pulses: 18, reach: 3},
		{shape: mistShelf, x: 27, y: 33, color: aqua, pulses: 18, begins: 150, reach: 3},
		{shape: mistShelf, x: 43, y: 33, color: aqua, pulses: 15, begins: 500, reach: 3},
		{shape: mistMushroomCap, x: 50, y: 48, color: aqua, pulses: 20, begins: 300, reach: 3},
		{shape: mistButton, x: 54, y: 52, color: aqua, pulses: 20, begins: 460, reach: 2},
		{shape: mistTallMushroom, x: 9, y: 45, color: rose, pulses: 24, begins: 700, reach: 4},
		{shape: mistButton, x: 14, y: 51, color: rose, pulses: 24, begins: 820, reach: 2},
	}
}

var duskBearInks = map[byte]frame.Color{'b': {R: 66, G: 34, B: 24}, 'l': {R: 206, G: 108, B: 52},
	'm': {R: 170, G: 110, B: 74},
	'd': {R: 34, G: 16, B: 14}, 'e': {R: 6, G: 4, B: 4}}

var duskBearBody = []string{
	"...llllll..l..",
	"..lbbbbbblllb.",
	".lbbbbbbbbbbeb",
	".bbbbbbbbbbbmm",
	".bbbbbbbbbbb..",
	".bbbbbbbbbb...",
}

var (
	duskBearStands = newMistGait(duskBearInks, duskBearBody, []string{".bbd..dbbd....", ".bbd..dbbd...."})[0]
	duskBearWalks  = newMistGait(duskBearInks, duskBearBody,
		[]string{".bbd..dbbd....", "bb.d.d..bb...."},
		[]string{".bbd..bbd.....", ".bbd..bbd....."},
		[]string{"..bbd..dbb....", "..bb.d.d.bb..."},
		[]string{".bbd..dbb.....", ".bb.d..dbb...."})
	duskCubStands = newStamp(duskBearInks, "..ll.l.", ".lbblbe", "bbbbbbm", "bbbbb..", "b.bb.b.")
	duskCubRuns   = []*stamp{
		newStamp(duskBearInks, "..ll.l.", ".lbblbe", "bbbbbbm", "bbbbb..", "b..b..b"),
		newStamp(duskBearInks, "..ll.l.", ".lbblbe", "bbbbbbm", "bbbbb..", ".bb.bb."),
	}
)

var duskBadgerInks = map[byte]frame.Color{'g': {R: 104, G: 100, B: 122}, 'l': {R: 176, G: 156, B: 164},
	'w': {R: 250, G: 240, B: 236},
	'k': {R: 20, G: 16, B: 26}}

var duskBadgerBody = []string{
	"...lllllll...",
	".gggggggggww.",
	"ggggggggggkkw",
	"w.gggggggwwww",
}

var (
	duskBadgerStands = newMistGait(duskBadgerInks, duskBadgerBody, []string{"..kk....kk..."})[0]
	duskBadgerWalks  = newMistGait(duskBadgerInks, duskBadgerBody, []string{"..k.k..k.k..."},
		[]string{"...kk...kk..."})
)

var duskOtterInks = map[byte]frame.Color{'o': {R: 156, G: 78, B: 36}, 'l': {R: 244, G: 184, B: 130},
	'e': {R: 8, G: 6, B: 8},
	'w': {R: 190, G: 200, B: 240}}

// The otter swims with its head and back out of the water, and its wake behind it.
var duskOtterSwims = []*stamp{
	newStamp(duskOtterInks, "..........oo.", "...ll.lll.oel", "ww.oooooooolw", ".ww.w.ww.www."),
	newStamp(duskOtterInks, "..........oo.", ".....llll.oel", ".wwooooooollw", "ww.ww.www.ww."),
}

var duskHeronInks = map[byte]frame.Color{'g': {R: 120, G: 136, B: 190}, 'w': {R: 236, G: 232, B: 244},
	'k': {R: 22, G: 22, B: 44},
	'y': {R: 255, G: 170, B: 50}, 'l': {R: 120, G: 84, B: 60}}

// The heron stands and waits, strikes at the water, and flies with its legs behind it.
var (
	duskHeronWaits = newStamp(duskHeronInks, ".kww...", "..wkyyy", "..w....", ".ww....", ".w.....", ".wgg...",
		"gggggg.",
		"ggggg..", "kgg....", "..l....", "..l....", "..ll...")
	duskHeronStrikes = newStamp(duskHeronInks, ".......", ".......", ".......", ".......", "..gggww", "ggggg.w",
		"gggg..w",
		"kg...ww", "..l..wk", "..l...y", "..l...y", "..ll...")
	duskHeronFlies = []*stamp{
		newStamp(duskHeronInks, "...gg......", "...ggg.....", "....ggg.ww.", "llwggggwwyy", "..........."),
		newStamp(duskHeronInks, "...........", "...........", "..ggggg.ww.", "llwggggwwyy", "..........."),
		newStamp(duskHeronInks, "...........", "...........", "........ww.", "llwggggwwyy", "...ggg.....",
			"...gg......"),
	}
)

var duskFishInks = map[byte]frame.Color{'s': {R: 255, G: 226, B: 200}, 'o': {R: 255, G: 120, B: 60},
	'd': {R: 190, G: 92, B: 60},
	'b': {R: 124, G: 60, B: 66}, 'w': {R: 220, G: 226, B: 255}}

// Fish are bright in the air and dim under the water. A leap is a rise, a turn and a fall.
var (
	duskFishLeaps = []*stamp{
		newStamp(duskFishInks, "...os", "..oos", "o.os.", "oo...", ".o..."),
		newStamp(duskFishInks, "o.ooo.", "oooooo", "o.sss."),
		newStamp(duskFishInks, ".o...", "oo...", "o.oo.", "..oos", "...os"),
	}
	duskFishSwims = []*stamp{
		newStamp(duskFishInks, "d.ddd.", ".ddddb", "b.bbb."),
		newStamp(duskFishInks, "..ddd.", "dddddb", "..bbb."),
		newStamp(duskFishInks, "b.ddd.", ".ddddb", "d.bbb."),
	}
	duskSplash = []*stamp{
		newStamp(duskFishInks, "....w....", "..w...w..", "...www..."),
		newStamp(duskFishInks, "..w...w..", ".........", ".ww...ww."),
		newStamp(duskFishInks, ".........", ".........", "ww.....ww"),
	}
)

// Three creatures that live only here. Hemble is a small dusky bell that walks on its hem and trails a gold
// clapper. Lampwing hangs head down under the trunk and opens wings with a lit pane in each. Periscoot stays under
// the water and puts up only its long nose, curled over at the end, with the one eye that sits on it.
var (
	duskHembleInks = map[byte]frame.Color{'m': {R: 130, G: 116, B: 190}, 'h': {R: 74, G: 60, B: 130},
		'g': {R: 255, G: 206, B: 70},
		'e': {R: 20, G: 12, B: 30}}
	duskHembleWalks = []*stamp{
		newStamp(duskHembleInks, "...m..", "..mmm.", "..mme.", ".mmmmm", "ghhhhh", "..h.h."),
		newStamp(duskHembleInks, "...m..", "..mmm.", "..mme.", ".mmmmm", ".hhhhh", "g.h..h"),
	}
	duskLampwingInks = map[byte]frame.Color{'b': {R: 98, G: 70, B: 140}, 'p': {R: 255, G: 120, B: 220},
		'e': {R: 240, G: 250, B: 180}}
	duskLampwing = []*stamp{
		newStamp(duskLampwingInks, "...b...", "...b...", "..bbb..", "..bbb..", "..ebe..", "......."),
		newStamp(duskLampwingInks, "...b...", "..bbb..", ".bbbbb.", ".bbbbb.", "..ebe..", "......."),
		newStamp(duskLampwingInks, "...b...", "bbbbbbb", "bpbbbpb", "bppbppb", ".bebeb.", "......."),
		newStamp(duskLampwingInks, "...b...", "bbbbbbb", "bpbbbpb", "bppbppb", ".bebeb.", "......."),
		newStamp(duskLampwingInks, "...b...", "..bbb..", ".bbbbb.", ".bbbbb.", "..ebe..", "......."),
	}
	duskPeriscootInks = map[byte]frame.Color{'c': {R: 70, G: 220, B: 180}, 'd': {R: 30, G: 120, B: 124},
		'e': {R: 255, G: 250, B: 170},
		'w': {R: 150, G: 160, B: 220}}
	duskPeriscoot = []*stamp{
		newStamp(duskPeriscootInks, ".ccc.", ".e..c", ".c..d", "....d", ".w.dw"),
		newStamp(duskPeriscootInks, ".ccc.", ".d..c", ".c..d", "....d", "w..dw"),
	}
)

func (d *fallenGiantForest) placeAnimals() {
	const logLeftY, logRightY = 24, 30
	d.onLog = []mistTraveller{
		{way: []mistPlace{{400, -16, logLeftY}, {700, 22, logLeftY + 2}, {820, 22, logLeftY + 2},
			{1130, 64, logRightY}},
			rests: duskBearStands, moves: duskBearWalks, stride: 1.8, depth: mistNearest},
		{way: []mistPlace{{560, -9, logLeftY}, {700, 13, logLeftY + 1}, {850, 13, logLeftY + 1},
			{1190, 64, logRightY}},
			rests: duskCubStands, moves: duskCubRuns, stride: 1.4, depth: mistNearest},
		{way: []mistPlace{{2700, 57, logRightY}, {2800, 44, logRightY - 2}, {2860, 44, logRightY - 2},
			{2980, 57, logRightY}},
			rests: duskHembleWalks[0], moves: duskHembleWalks, stride: 1, depth: mistNearest},
	}
	d.inPool = []mistTraveller{
		{way: []mistPlace{{0, 10, 56}, {240, 44, 58}, {460, 14, 59}, {640, 58, 56}}, moves: duskFishSwims,
			stride: 1.6, depth: mistMiddle},
		{way: []mistPlace{{1250, 58, 60}, {1500, 24, 57}, {1700, 44, 59}, {1980, 2, 58}}, moves: duskFishSwims,
			stride: 1.6, depth: mistMiddle},
		{way: []mistPlace{{2700, 4, 57}, {2960, 40, 59}, {3200, 20, 56}, {3500, 60, 59}}, moves: duskFishSwims,
			stride: 1.6, depth: mistMiddle},
		{way: []mistPlace{{2020, 62, 55}, {2300, -12, 57}}, moves: duskOtterSwims, stride: 3, depth: mistMiddle},
	}
	d.front = []mistTraveller{
		{way: []mistPlace{{1500, 64, 62}, {1720, 28, 62}, {1800, 28, 62}, {2010, -14, 62}},
			rests: duskBadgerStands, moves: duskBadgerWalks, stride: 1.6, depth: mistNearest},
	}
	for _, leap := range []struct {
		begins int
		x, to  float32
	}{{480, 25, 9}, {1200, 36, -9}, {2430, 22, 10}, {2490, 28, 9}, {3240, 38, -9}} {
		d.front = append(d.front, mistTraveller{way: []mistPlace{{leap.begins, leap.x, 56},
			{leap.begins + 15, leap.x + leap.to/2, 47},
			{leap.begins + 30, leap.x + leap.to, 56}}, moves: duskFishLeaps, beat: 10, depth: mistNear})
		d.acts = append(d.acts,
			mistAct{begins: leap.begins, lasts: 24, x: int(leap.x) - 2, footY: 57, beat: 8, pictures: duskSplash,
				depth: mistMiddle},
			mistAct{begins: leap.begins + 28, lasts: 24, x: int(leap.x+leap.to) - 2, footY: 57, beat: 8,
				pictures: duskSplash, depth: mistMiddle})
	}
	d.acts = append(d.acts,
		mistAct{begins: 1330, lasts: 150, x: 32, footY: 41, beat: 30, pictures: duskLampwing, depth: mistNearest},
		mistAct{begins: 3080, lasts: 160, x: 44, footY: 58, beat: 40, pictures: duskPeriscoot, depth: mistMiddle})
	d.placeBirds()
}

func (d *fallenGiantForest) placeBirds() {
	dark := newMistWings(frame.Color{R: 40, G: 14, B: 40})
	// A skein on its way to roost, in the shape of an arrow head
	for _, bird := range []struct{ late, y float32 }{{0, 0}, {28, 4}, {28, -4}, {56, 8}, {56, -8}} {
		late := int(bird.late)
		d.far = append(d.far, mistTraveller{way: []mistPlace{{late + 1560, 4, 20 + bird.y},
			{late + 1660, 24, 14 + bird.y},
			{late + 1760, 44, 11 + bird.y}, {late + 1860, 66, 6 + bird.y}}, moves: dark, beat: 5, depth: mistFar})
	}
	ember := newMistWings(frame.Color{R: 255, G: 196, B: 120})
	for _, late := range []int{0, 14} {
		d.front = append(d.front, mistTraveller{way: []mistPlace{{late + 60, -6, 12}, {late + 110, 20, 20},
			{late + 150, 40, 10},
			{late + 180, 48, 18}, {late + 220, 30, 21}, {late + 260, 22, 8}, {late + 310, 44, 4}, {late + 340, 60,
				-4}},
			moves: ember, beat: 3, depth: mistNearest})
	}
	const heronX, heronY = 40, 55
	d.inPool = append(d.inPool,
		mistTraveller{way: []mistPlace{{2560, heronX, heronY - 4}, {2600, 26, 44}, {2660, -12, 34}},
			moves: duskHeronFlies, beat: 6, depth: mistNear},
		mistTraveller{way: []mistPlace{{640, -12, 36}, {710, 22, 44}, {760, heronX, heronY - 4}},
			moves: duskHeronFlies, beat: 6, depth: mistNear})
	for _, stand := range []struct {
		begins, lasts int
		picture       *stamp
	}{{760, 380, duskHeronWaits}, {1140, 14, duskHeronStrikes}, {1154, 700, duskHeronWaits}, {1854, 14,
		duskHeronStrikes},
		{1868, 692, duskHeronWaits}} {
		d.acts = append(d.acts, mistAct{begins: stand.begins, lasts: stand.lasts, x: heronX, footY: heronY,
			beat:     stand.lasts,
			pictures: []*stamp{stand.picture}, depth: mistMiddle})
	}
	// The owl keeps watch on the broken bough
	const owlX, owlY = 12, 13
	owl := newMistWings(mistOwlInks['l'])
	d.front = append(d.front,
		mistTraveller{way: []mistPlace{{2220, 60, 8}, {2270, 34, 16}, {2310, owlX, owlY - 2}}, moves: owl, beat: 5,
			depth: mistNearest},
		mistTraveller{way: []mistPlace{{3000, owlX, owlY - 2}, {3050, 30, 18}, {3110, 66, 4}}, moves: owl, beat: 5,
			depth: mistNearest})
	d.acts = append(d.acts, mistAct{begins: 2310, lasts: 690, x: owlX, footY: owlY, beat: 46, depth: mistNearest,
		pictures: []*stamp{mistOwlLooks, mistOwlLooks, mistOwlBlinks, mistOwlLooks, mistOwlTurns}})
}

// The ferns on the banks by their places in the list, and those in front by theirs: what goes through them.
var (
	duskBankRustles = []mistRustle{{plant: 1, begins: 1440, lasts: 80}, {plant: 1, begins: 1985, lasts: 70},
		{plant: 0, begins: 2210, lasts: 70}}
	duskFrontRustles = []mistRustle{{plant: 1, begins: 1450, lasts: 130}, {plant: 0, begins: 1860, lasts: 130},
		{plant: 0, begins: 340, lasts: 90}, {plant: 1, begins: 3000, lasts: 60}}
)

func (d *fallenGiantForest) draw(f *frame.Frame, step int) {
	const loop = fallenGiantLoopSteps
	f.CopyFrom(&d.still.picture)
	drawMistTravellers(f, &d.still, d.far, step)
	d.farMist.draw(f, step, loop)
	d.shafts.drawShafts(f, step, loop)
	d.fall.draw(f, step, loop)
	d.pool.draw(f, step, loop)
	drawMistTravellers(f, &d.still, d.inPool, step)
	d.lowMist.draw(f, step, loop)
	drawMistPlants(f, d.beards, nil, 1.4, step, loop)
	drawMistActs(f, &d.still, d.acts, step)
	drawMistMotes(f, d.fireflies, frame.Color{R: 255, G: 226, B: 90}, 256, step, loop)
	drawMistPlants(f, d.onBanks, duskBankRustles, 1, step, loop)
	d.dapples.drawDapples(f, step, loop)
	drawMistMushrooms(f, d.mushrooms, step, loop)
	drawMistTravellers(f, &d.still, d.onLog, step)
	drawMistTravellers(f, &d.still, d.front, step)
	drawMistPlants(f, d.inFront, duskFrontRustles, 1, step, loop)
}

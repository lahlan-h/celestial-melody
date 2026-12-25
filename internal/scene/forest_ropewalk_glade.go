package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// ropewalkGlade is a glade late in the afternoon, between two great trunks that are one household: a rope bridge
// from tree to tree, a ladder, the washing out in the sun, a basket that goes up and down on its rope, and a
// brook along the front.
type ropewalkGlade struct {
	still       frame.Frame
	sunlight    *woodlandDapple
	beams       []woodlandShine
	leaves      *woodlandLayer
	bridge      *woodlandLayer
	washing     []*woodlandLayer
	windows     []woodlandWindow
	door        woodlandDoor
	smoke       woodlandSmoke
	basket      *stamp
	glints      []woodlandGlint
	swimmers    []woodlandSwimmer
	leaps       []woodlandLeap
	mushrooms   []woodlandMushroom
	bushes      []woodlandBush
	animals     []woodlandJourney
	birds       []woodlandJourney
	butterflies []woodlandMoth
	hidden      []woodlandPeep
}

// woodlandGlint is light on running water, which goes along with it.
type woodlandGlint struct {
	x, y, length int
	// laps is how often it goes through the picture and round again in one loop.
	laps int
}

// gladeLap is how far a glint goes before it comes back, the part out of the picture included.
const gladeLap = frame.Width + 8

var (
	gladeBark = woodlandTones{{R: 18, G: 12, B: 14}, {R: 30, G: 18, B: 16}, {R: 44, G: 26, B: 18}, {R: 64, G: 38, B: 22},
		{R: 92, G: 58, B: 30}}
	gladeLeaves = woodlandTones{{R: 0, G: 26, B: 20}, {R: 0, G: 44, B: 22}, {R: 16, G: 60, B: 24}, {R: 44, G: 86, B: 26},
		{R: 104, G: 124, B: 34}}
	gladeFloor = woodlandTones{{R: 0, G: 24, B: 16}, {R: 0, G: 34, B: 18}, {R: 15, G: 46, B: 20}, {R: 28, G: 62, B: 24}}
	gladeBush  = woodlandTones{{R: 0, G: 46, B: 30}, {R: 16, G: 76, B: 36}, {R: 40, G: 116, B: 44}, {R: 110, G: 164, B: 52}}
	gladeWater = woodlandTones{{R: 0, G: 30, B: 46}, {R: 0, G: 44, B: 58}, {R: 13, G: 60, B: 70}}
)

func newRopewalkGlade() forestBackground {
	made := &ropewalkGlade{}
	still := &made.still
	paintWoodlandSky(still, woodlandSkyStop{0, frame.Color{R: 14, G: 52, B: 36}},
		woodlandSkyStop{16, frame.Color{R: 46, G: 78, B: 36}}, woodlandSkyStop{36, frame.Color{R: 130, G: 92, B: 28}},
		woodlandSkyStop{64, frame.Color{R: 130, G: 92, B: 28}})
	view := &woodlandView{sky: *still}
	paintGladeDistance(still)
	paintWoodlandGround(still, gladeFloor, 65, func(x int) int { return 46 + (x-32)*(x-32)/600 })
	paintGladeBrook(still)

	paintWoodlandTrunk(still.Set, gladeBark, 61, 0.7, woodlandGirth{0, 2, 13}, woodlandGirth{28, 1, 14},
		woodlandGirth{42, -1, 16}, woodlandGirth{50, -4, 21})
	paintWoodlandTrunk(still.Set, gladeBark, 63, 0.25, woodlandGirth{0, 49, 61}, woodlandGirth{28, 48, 62},
		woodlandGirth{42, 46, 64}, woodlandGirth{50, 41, 68})
	paintGladeLadder(still)

	made.door = newWoodlandDoor(still, 51, 14, map[byte]frame.Color{
		'f': {R: 190, G: 150, B: 84}, 'w': {R: 176, G: 46, B: 36}, 'v': {R: 130, G: 30, B: 30}, 'k': {R: 255, G: 214, B: 90},
		's': {R: 180, G: 126, B: 66},
	}, []string{
		"..fff..",
		".fwvwf.",
		"fwwvwwf",
		"fwwvwwf",
		"fwwvkwf",
		"fwwvwwf",
		"fwwvwwf",
	}, woodlandSpan{760, 960}, woodlandSpan{2360, 2520})
	still.FillRect(46, 21, 15, 1, frame.Color{R: 190, G: 134, B: 68})
	still.FillRect(47, 22, 13, 1, frame.Color{R: 52, G: 32, B: 22})
	still.FillRect(3, 21, 14, 1, frame.Color{R: 190, G: 134, B: 68})
	still.FillRect(3, 22, 13, 1, frame.Color{R: 52, G: 32, B: 22})
	made.windows = []woodlandWindow{
		newWoodlandWindow(still, 5, 12, woodlandRoundWindow, woodlandSpan{2700, 500}),
		newWoodlandWindow(still, 52, 28, woodlandRoundWindow, woodlandSpan{900, 2300}),
		newWoodlandWindow(still, 3, 30, woodlandTallWindow, woodlandSpan{1500, 3000}),
	}
	for _, bend := range [...][2]int{{47, 13}, {46, 13}, {46, 12}} {
		still.Set(bend[0], bend[1], frame.Color{R: 104, G: 100, B: 104})
	}
	still.FillRect(45, 11, 3, 1, frame.Color{R: 150, G: 146, B: 150})
	made.smoke = woodlandSmoke{x: 46, y: 10, height: 13, drift: -9, color: frame.Color{R: 150, G: 150, B: 150}}

	made.washing = hangGladeWashing(still)
	made.bridge = hangGladeBridge()
	made.leaves = newWoodlandLayer(-4, 3, 72, 12)
	for index, clump := range [...][4]float32{{4, 2, 9, 5}, {17, 1, 8, 4}, {30, 0, 8, 4}, {43, 1, 7, 4}, {55, 3, 9, 5}, {63, 6, 5, 4},
		{0, 7, 4, 4}} {
		paintWoodlandClump(still.Set, clump[0], clump[1], clump[2], clump[3], gladeLeaves, 130+index)
		paintWoodlandClump(made.leaves.paint, clump[0], clump[1], clump[2], clump[3], gladeLeaves, 130+index)
	}
	made.leaves.finish()
	steadyWoodland(still)
	view.seen = *still

	made.door.lightUp(view)
	for index := range made.windows {
		made.windows[index].lightUp(view, 4)
	}
	made.basket = newStamp(map[byte]frame.Color{'r': {R: 200, G: 170, B: 110}, 'b': {R: 206, G: 140, B: 62},
		'd': {R: 130, G: 80, B: 38}, 'a': {R: 230, G: 50, B: 40}, 'g': {R: 120, G: 190, B: 60}},
		".rr.", "r..r", "aagb", "bdbd", ".bd.")
	made.mushrooms = []woodlandMushroom{
		newWoodlandMushroom(view, 19, 49, woodlandBlueGlow, woodlandLargeMushroom, 180, 0),
		newWoodlandMushroom(view, 23, 50, woodlandBlueGlow, woodlandSmallMushroom, 180, 40),
		newWoodlandMushroom(view, 43, 49, woodlandRoseGlow, woodlandTallMushroom, 225, 80),
		newWoodlandMushroom(view, 39, 50, woodlandRoseGlow, woodlandSmallMushroom, 225, 120),
		newWoodlandMushroom(view, 6, 63, woodlandTealGlow, woodlandSmallMushroom, 200, 100),
	}

	day := frame.Color{R: 255, G: 255, B: 255}
	deer, squirrel, hare := newWoodlandDeer(day), newWoodlandSquirrel(day), newWoodlandHare(day)
	made.animals = []woodlandJourney{
		{hare, []woodlandWaypoint{{520, 3, 53}, {600, 24, 53}, {690, 24, 53}, {820, 60, 53}}},
		{deer, []woodlandWaypoint{{1500, 61, 53}, {1660, 40, 53}, {1840, 40, 53}, {2080, 2, 53}}},
		{squirrel, []woodlandWaypoint{{2900, 3, 53}, {2960, 18, 53}, {3010, 18, 53}, {3060, 34, 53}, {3130, 34, 53}, {3220, 60, 53}}},
	}
	made.bushes = []woodlandBush{
		newWoodlandBush(3, 54, 7, 5.5, gladeBush, 140, woodlandSpan{430, 550}, woodlandSpan{2020, 2130}, woodlandSpan{2800, 2930}),
		newWoodlandBush(61, 54, 6, 5.5, gladeBush, 144, woodlandSpan{780, 870}, woodlandSpan{1400, 1560}, woodlandSpan{3180, 3270}),
	}
	made.birds = gladeBirds()
	made.butterflies = []woodlandMoth{
		{26, 42, 400, 0, frame.Color{R: 255, G: 190, B: 40}}, {36, 46, 450, 300, frame.Color{R: 130, G: 170, B: 255}},
	}
	random := dice(311)
	for lane := range 14 {
		made.glints = append(made.glints, woodlandGlint{x: int(random.roll() * gladeLap), y: 55 + lane%6,
			length: 2 + lane%4, laps: 7 + lane%6})
	}
	made.swimmers = []woodlandSwimmer{
		{24, 58, 17, 1.6, 720, 0, frame.Color{R: 255, G: 110, B: 30}},
		{44, 58, 13, 1.4, -900, 400, frame.Color{R: 220, G: 200, B: 170}},
	}
	made.leaps = []woodlandLeap{{250, 25, 59, 12, 9}, {1180, 41, 59, -13, 9}, {2620, 24, 59, 13, 10}}
	made.hidden = gladeCreatures()

	made.sunlight = newWoodlandDapple(view, frame.Color{R: 255, G: 178, B: 70}, 1.8, 148, 8, func(x, y int) bool {
		return y > 14 && y < 55 || y > 61
	})
	made.beams = []woodlandShine{gladeBeam(6, 4.5), gladeBeam(25, 6)}
	return made
}

// gladeBeam is a shaft of sunlight that comes down aslant between the trunks, from a column at the top.
func gladeBeam(from, width float32) woodlandShine {
	var beam woodlandShine
	for y := 9; y < 46; y++ {
		for x := range frame.Width {
			across := (float32(x) - from - 0.55*float32(y)) / (width * (0.6 + float32(y)/64))
			strength := (1 - across*across) * (1 - float32(y)/60)
			if strength > 0.14 {
				beam = append(beam, newWoodlandLitPixel(x, y, scaled(frame.Color{R: 96, G: 70, B: 16}, int(256*strength))))
			}
		}
	}
	return beam
}

// paintGladeDistance paints the trunks behind the glade, paler in the haze the farther off they are, and the
// undergrowth at their feet.
func paintGladeDistance(still *frame.Frame) {
	for depth, tones := range [...]woodlandTones{
		{{R: 40, G: 62, B: 28}, {R: 46, G: 66, B: 28}}, {{R: 16, G: 38, B: 22}, {R: 20, G: 42, B: 22}},
	} {
		for tree := range 6 {
			left := 14 + tree*7 + 5*depth + int(4*woodlandGrain(150+depth, tree, 0))
			for y := range 48 {
				for across := range 2 + depth {
					still.Set(left+across, y, tones.at(woodlandGrain(152+tree, across, y)))
				}
			}
			paintWoodlandClump(still.Set, float32(left), float32(49+depth), 6, 5, tones, 160+tree)
		}
	}
}

// gladeBrook is where the brook is in a column, from one row to before another.
func gladeBrook(x int) (from, to int) {
	bend := int(1.2*sinTurn(x*18) + 1.5)
	return 54 + bend, 61 + bend/2
}

func paintGladeBrook(still *frame.Frame) {
	for x := range frame.Width {
		from, to := gladeBrook(x)
		still.Set(x, from-1, frame.Color{R: 62, G: 46, B: 28})
		for y := from; y < to; y++ {
			still.Set(x, y, gladeWater.at(0.2+0.12*float32(y-from)+0.5*(woodlandMottle(170, float32(x)/4, float32(y))-0.5)))
		}
	}
	for _, stone := range [...][2]int{{13, 57}, {34, 61}, {53, 58}} {
		still.FillRect(stone[0], stone[1]-1, 3, 1, frame.Color{R: 140, G: 136, B: 126})
		still.FillRect(stone[0]-1, stone[1], 5, 1, frame.Color{R: 82, G: 82, B: 84})
	}
}

// paintGladeLadder leans the ladder against the left trunk, up to where the bridge begins.
func paintGladeLadder(still *frame.Frame) {
	for y := 22; y < 48; y++ {
		left := 9 + (y-22)/9
		still.Set(left, y, frame.Color{R: 214, G: 156, B: 82})
		still.Set(left+4, y, frame.Color{R: 174, G: 120, B: 62})
		if y%3 == 0 {
			still.FillRect(left+1, y, 3, 1, frame.Color{R: 196, G: 140, B: 72})
		}
	}
}

// gladeSag is how far a rope between two columns hangs down at one between them.
func gladeSag(x, from, to int, sag float32) int {
	share := float32(x-from) / float32(to-from)
	return int(sag*4*share*(1-share) + 0.5)
}

// hangGladeBridge hangs the bridge from landing to landing: its planks, and a rope to hold on to.
func hangGladeBridge() *woodlandLayer {
	const from, to = 16, 46
	bridge := newWoodlandLayer(from-1, 15, to-from+3, 13)
	rope := frame.Color{R: 206, G: 172, B: 112}
	for x := from; x <= to; x++ {
		deck, rail := 21+gladeSag(x, from, to, 5), 16+gladeSag(x, from, to, 5.6)
		if x%4 == 0 {
			for y := rail; y < deck; y++ {
				bridge.paint(x, y, frame.Color{R: 142, G: 110, B: 68})
			}
		}
		bridge.paint(x, rail, rope)
		plank := frame.Color{R: 176, G: 112, B: 52}
		if x%2 == 0 {
			plank = frame.Color{R: 126, G: 76, B: 36}
		}
		bridge.paint(x, deck, plank)
		bridge.paint(x, deck+1, frame.Color{R: 48, G: 32, B: 20})
	}
	return bridge.finish()
}

// hangGladeWashing ties a line under the bridge and pegs the wash out on it.
func hangGladeWashing(still *frame.Frame) []*woodlandLayer {
	const from, to = 14, 47
	for x := from; x <= to; x++ {
		still.Set(x, 31+gladeSag(x, from, to, 2), frame.Color{R: 214, G: 196, B: 150})
	}
	inks := map[byte]frame.Color{'a': {R: 226, G: 220, B: 206}, 'b': {R: 70, G: 130, B: 214}, 'c': {R: 214, G: 60, B: 52},
		'd': {R: 60, G: 170, B: 150}, 'e': {R: 170, G: 84, B: 180}}
	var washing []*woodlandLayer
	for _, cloth := range [...]struct {
		x, y int
		rows []string
	}{
		{17, 33, []string{"bbbbb", ".bbb.", ".bab.", ".bbb."}},
		{24, 34, []string{"aaaaa", "ccccc", "aaaaa", "ccccc", "aaaaa"}},
		{31, 34, []string{"dd", "dd", "d.", "dd"}},
		{34, 34, []string{"dd", "dd", ".d", "dd"}},
		{38, 34, []string{"eee", "eee", "eee", "eee"}},
	} {
		hung := newWoodlandLayer(cloth.x, cloth.y, len(cloth.rows[0]), len(cloth.rows))
		hung.print(newStamp(inks, cloth.rows...), cloth.x, cloth.y)
		washing = append(washing, hung.finish())
	}
	return washing
}

// gladeBirds are a pair that chase each other through the glade, one that rests on the rope of the bridge, and a
// jay that goes over.
func gladeBirds() []woodlandJourney {
	blue := newWoodlandSongbird(frame.Color{R: 60, G: 130, B: 240}, frame.Color{R: 170, G: 214, B: 255},
		frame.Color{R: 255, G: 210, B: 70})
	robin := newWoodlandSongbird(frame.Color{R: 150, G: 100, B: 70}, frame.Color{R: 226, G: 186, B: 140},
		frame.Color{R: 255, G: 70, B: 30})
	white := newWoodlandSongbird(frame.Color{R: 230, G: 230, B: 235}, frame.Color{R: 255, G: 255, B: 255},
		frame.Color{R: 210, G: 180, B: 170})
	return []woodlandJourney{
		{blue, []woodlandWaypoint{{40, -4, 26}, {130, 24, 40}, {200, 42, 30}, {280, 68, 36}}},
		{blue, []woodlandWaypoint{{62, -4, 30}, {150, 24, 43}, {222, 42, 33}, {304, 68, 40}}},
		{robin, []woodlandWaypoint{{1000, 68, 10}, {1090, 44, 14}, {1150, 31, 20}, {1420, 31, 20}, {1490, 18, 12}, {1580, -5, 16}}},
		{white, []woodlandWaypoint{{2160, 68, 28}, {2260, 40, 38}, {2340, 22, 28}, {2430, -5, 34}}},
		{blue, []woodlandWaypoint{{3300, 68, 38}, {3390, 38, 28}, {3460, 20, 41}, {3560, -5, 30}}},
	}
}

// gladeCreatures are those who share the glade with the household, and are never mentioned.
func gladeCreatures() []woodlandPeep {
	// The Danglewort, which hangs by its toes under the bridge
	danglewort := newWoodlandPeep(map[byte]frame.Color{'c': {R: 40, G: 170, B: 150}, 'e': {R: 255, G: 255, B: 220},
		'd': {R: 24, G: 110, B: 104}, 'n': {R: 255, G: 130, B: 90}}, 36, 27, "d.d", "ccc", "ccc", "ece", ".n.")
	danglewort.fromY, danglewort.top, danglewort.seen = -5, 27, []woodlandSpan{{1250, 1380}, {3480, 3580}}
	// The Bramblewink, violet with a leaf on its head, over the right bush
	bramblewink := newWoodlandPeep(map[byte]frame.Color{'c': {R: 150, G: 90, B: 190}, 'e': {R: 255, G: 246, B: 190},
		'l': {R: 170, G: 220, B: 70}}, 54, 42, "..ll.", ".l...", "ccccc", "cecec", "ccccc")
	bramblewink.fromY, bramblewink.bottom, bramblewink.seen = 6, 48, []woodlandSpan{{2200, 2330}}
	return []woodlandPeep{danglewort, bramblewink}
}

// gladeBasketRow is how far down its rope the basket is: at the bridge, or let down to the ground and drawn up again.
func gladeBasketRow(step int) int {
	const up, down = 25, 44
	lowered := woodlandSpan{1900, 2800}.presence(step, 240)
	return up + int((down-up)*lowered+0.5)
}

func (g *ropewalkGlade) draw(f *frame.Frame, step int) {
	f.CopyFrom(&g.still)
	g.sunlight.draw(f, step)
	for index := range g.windows {
		g.windows[index].draw(f, step)
	}
	g.door.draw(f, step)
	g.smoke.draw(f, step)
	wind := woodlandWind(step)
	for index, cloth := range g.washing {
		cloth.draw(f, 0, int(170*wind+190*sinTurn(woodlandTurn(step, 80)+index*230)))
	}
	for index, beam := range g.beams {
		beam.draw(f, 120+int(100*sinTurn(woodlandTurn(step, 600)+index*400)))
	}
	for index := range g.hidden {
		g.hidden[index].draw(f, step)
	}
	basket := gladeBasketRow(step)
	for y := 22; y < basket; y++ {
		f.Set(44, y, frame.Color{R: 190, G: 160, B: 104})
	}
	g.basket.draw(f, 43, basket)
	g.bridge.draw(f, 0, int(110*wind))
	for index := range g.birds {
		g.birds[index].draw(f, step)
	}
	g.leaves.draw(f, 0, int(300*wind))
	for index := range g.mushrooms {
		g.mushrooms[index].draw(f, step)
	}
	for index := range g.animals {
		g.animals[index].draw(f, step)
	}
	for index := range g.bushes {
		g.bushes[index].draw(f, step)
	}
	for index := range g.swimmers {
		g.swimmers[index].draw(f, step)
	}
	for index := range g.glints {
		g.glints[index].draw(f, step)
	}
	for index := range g.leaps {
		g.leaps[index].draw(f, step)
	}
	for index := range g.butterflies {
		g.butterflies[index].draw(f, step)
	}
}

func (g *woodlandGlint) draw(f *frame.Frame, step int) {
	along := float32(g.x) + float32(step*g.laps%woodlandLoopSteps)*gladeLap/woodlandLoopSteps
	if along >= gladeLap {
		along -= gladeLap
	}
	for part := range g.length {
		x := along - float32(part)
		if from, to := gladeBrook(max(int(x), 0)); g.y >= from && g.y < to {
			glowAt(f, x, float32(g.y), frame.Color{R: 150, G: 220, B: 200}, 150)
		}
	}
}

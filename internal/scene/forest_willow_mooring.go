package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// willowMooring is a pool under the moon, with an old willow on its bank that somebody lives in: windows between
// the hanging fronds, a jetty with a lantern at its end, and a boat that rocks on its rope. Everything above the
// water is seen again in it.
type willowMooring struct {
	still     frame.Frame
	stars     []woodlandStar
	moonlight *woodlandDapple
	fronds    *woodlandLayer
	windows   []woodlandWindow
	door      woodlandDoor
	smoke     woodlandSmoke
	lantern   woodlandLantern
	moths     []woodlandMoth
	boat      *woodlandLayer
	jetty     *stamp
	pads      []woodlandPad
	mushrooms []woodlandMushroom
	bushes    []woodlandBush
	animals   []woodlandJourney
	birds     []woodlandJourney
	swimmers  []woodlandSwimmer
	leaps     []woodlandLeap
	hidden    []woodlandPeep
	fireflies []woodlandFirefly
}

// woodlandPad is a lily pad, and where it floats.
type woodlandPad struct {
	picture *stamp
	x, y    int
}

const (
	// mooringWaterline is the first row of the pool.
	mooringWaterline                          = 39
	mooringMoonX, mooringMoonY, mooringMoonIn = 49, 11, 4.6
)

var (
	willowBark = woodlandTones{{R: 13, G: 12, B: 26}, {R: 26, G: 20, B: 34}, {R: 44, G: 32, B: 42}, {R: 66, G: 48, B: 54},
		{R: 92, G: 72, B: 72}}
	willowLeaves = woodlandTones{{R: 0, G: 28, B: 34}, {R: 12, G: 50, B: 48}, {R: 24, G: 80, B: 64}, {R: 64, G: 124, B: 86}}
	willowBank   = woodlandTones{{R: 0, G: 20, B: 26}, {R: 12, G: 34, B: 36}, {R: 14, G: 52, B: 44}, {R: 30, G: 78, B: 56}}
	willowBush   = woodlandTones{{R: 0, G: 28, B: 34}, {R: 14, G: 56, B: 50}, {R: 34, G: 96, B: 70}, {R: 90, G: 150, B: 104}}
)

func newWillowMooring() forestBackground {
	made := &willowMooring{}
	still := &made.still
	paintWoodlandSky(still, woodlandSkyStop{0, frame.Color{B: 34}}, woodlandSkyStop{20, frame.Color{R: 14, G: 26, B: 66}},
		woodlandSkyStop{38, frame.Color{R: 26, G: 62, B: 84}}, woodlandSkyStop{64, frame.Color{R: 26, G: 62, B: 84}})
	steadyWoodland(still)
	view := &woodlandView{sky: *still}
	paintMooringMoon(still)
	paintMooringShores(still)

	paintWoodlandTrunk(still.Set, willowBark, 31, 0.8, woodlandGirth{0, 3, 13}, woodlandGirth{14, 3, 13},
		woodlandGirth{28, 2, 14}, woodlandGirth{36, 0, 17}, woodlandGirth{42, -4, 23})
	made.door = newWoodlandDoor(still, 5, 31, map[byte]frame.Color{
		'f': {R: 112, G: 76, B: 58}, 'w': {R: 122, G: 34, B: 48}, 'v': {R: 86, G: 22, B: 40}, 'k': {R: 255, G: 190, B: 60},
		's': {R: 78, G: 80, B: 96},
	}, []string{
		"..fff..",
		".fwvwf.",
		"fwwvwwf",
		"fwwvwwf",
		"fwwvkwf",
		"fwwvwwf",
		"fwwvwwf",
		"sssssss",
	}, woodlandSpan{1000, 1160}, woodlandSpan{2300, 2480})
	made.windows = []woodlandWindow{
		newWoodlandWindow(still, 6, 19, woodlandRoundWindow, woodlandSpan{400, 1100}, woodlandSpan{2440, 3540}),
		newWoodlandWindow(still, 7, 8, woodlandTallWindow, woodlandSpan{3300, 700}, woodlandSpan{1500, 1900}),
	}
	for _, bend := range [...][2]int{{14, 25}, {15, 25}, {16, 25}, {16, 24}, {16, 23}} {
		still.Set(bend[0], bend[1], frame.Color{R: 86, G: 88, B: 112})
	}
	still.FillRect(15, 22, 3, 1, frame.Color{R: 124, G: 126, B: 150})
	made.smoke = woodlandSmoke{x: 16, y: 21, height: 23, drift: 9, color: frame.Color{R: 120, G: 134, B: 170}}

	made.fronds = hangWillowFronds()
	steadyWoodland(still)
	view.seen = *still
	made.door.lightUp(view)
	for index := range made.windows {
		made.windows[index].lightUp(view, 8)
	}
	made.jetty = newMooringJetty()
	made.lantern = newWoodlandLantern(view, 40, 28, 2, 11, 240, 100)
	made.moths = []woodlandMoth{{40, 31, 144, 0, woodlandMothColor}, {40, 31, 200, 500, woodlandMothColor}}
	made.boat = newWoodlandLayer(43, 41, 13, 5)
	made.boat.print(newStamp(map[byte]frame.Color{
		'b': {R: 160, G: 92, B: 48}, 'r': {R: 60, G: 32, B: 28}, 'd': {R: 84, G: 44, B: 32}, 'c': {R: 170, G: 60, B: 60},
		'o': {R: 190, G: 150, B: 96},
	}, "b.........oob", "bb.cc..ooo.bb", "bbrccoorrrrbb", ".bbbbbbbbbbb.", "..ddddddddd.."), 43, 41)
	made.boat.finish()

	made.mushrooms = []woodlandMushroom{
		newWoodlandMushroom(view, 5, 61, woodlandTealGlow, woodlandLargeMushroom, 180, 0),
		newWoodlandMushroom(view, 10, 62, woodlandTealGlow, woodlandSmallMushroom, 180, 50),
		newWoodlandMushroom(view, 58, 62, woodlandBlueGlow, woodlandLargeMushroom, 225, 90),
		newWoodlandMushroom(view, 62, 60, woodlandBlueGlow, woodlandSmallMushroom, 225, 130),
		newWoodlandMushroom(view, 21, 41, woodlandRoseGlow, woodlandSmallMushroom, 200, 40),
	}
	made.pads = floatMooringPads()

	moonlit := frame.Color{R: 225, G: 225, B: 240}
	fox, deer, badger := newWoodlandFox(moonlit), newWoodlandDeer(moonlit), newWoodlandBadger(moonlit)
	made.animals = []woodlandJourney{
		{deer, []woodlandWaypoint{{560, 62, 38}, {700, 47, 38}, {820, 47, 38}, {1060, 20, 38}}},
		{fox, []woodlandWaypoint{{1700, 20, 38}, {1790, 36, 38}, {1840, 36, 38}, {1970, 62, 38}}},
		{badger, []woodlandWaypoint{{2700, 62, 38}, {3060, 20, 38}}},
	}
	made.bushes = []woodlandBush{
		newWoodlandBush(20, 41, 5, 4.5, willowBush, 50, woodlandSpan{1010, 1100}, woodlandSpan{1610, 1740}, woodlandSpan{3010, 3100}),
		newWoodlandBush(61, 40, 6, 6, willowBush, 54, woodlandSpan{470, 620}, woodlandSpan{1930, 2010}, woodlandSpan{2610, 2750}),
	}

	nightjar := newWoodlandSongbird(frame.Color{R: 150, G: 170, B: 220}, frame.Color{R: 210, G: 224, B: 255},
		frame.Color{R: 220, G: 190, B: 180})
	owl := newWoodlandOwl(frame.Color{R: 240, G: 240, B: 255})
	made.birds = []woodlandJourney{
		{nightjar, []woodlandWaypoint{{200, 68, 14}, {290, 44, 22}, {370, 26, 16}, {460, -5, 20}}},
		{nightjar, []woodlandWaypoint{{225, 68, 20}, {310, 46, 27}, {400, 28, 20}, {490, -5, 26}}},
		{owl, []woodlandWaypoint{{1240, 72, 10}, {1360, 48, 17}, {1480, 38, 27}, {1660, 38, 27}, {1740, 52, 18}, {1840, 72, 8}}},
		{nightjar, []woodlandWaypoint{{2140, -5, 26}, {2240, 30, 14}, {2310, 48, 21}, {2390, 68, 12}}},
	}

	made.swimmers = []woodlandSwimmer{
		{34, 53, 14, 4, 900, 0, frame.Color{R: 255, G: 120, B: 40}},
		{40, 56, 13, 3, -720, 300, frame.Color{R: 230, G: 210, B: 190}},
		{30, 49, 9, 2, 600, 700, frame.Color{R: 255, G: 90, B: 40}},
	}
	made.leaps = []woodlandLeap{{100, 28, 58, 12, 10}, {1330, 47, 59, -13, 11}, {2560, 25, 60, 12, 12}, {3260, 50, 57, -11, 9}}
	made.hidden = mooringCreatures()
	made.fireflies = scatterWoodlandFireflies(8, 12, 28, 46, 14, 131)

	made.stars = scatterWoodlandStars(110, 24, view, 23)
	made.moonlight = newWoodlandDapple(view, frame.Color{R: 120, G: 150, B: 220}, 1, 145, 6, func(x, y int) bool {
		return x < 24 && y < 56 || y > 34 && y < mooringWaterline
	})
	return made
}

// paintMooringMoon paints the moon, a little past full, and the light round it.
func paintMooringMoon(still *frame.Frame) {
	for y := range mooringWaterline {
		for x := range frame.Width {
			away := squareRoot(float32((x-mooringMoonX)*(x-mooringMoonX) + (y-mooringMoonY)*(y-mooringMoonY)))
			if away < mooringMoonIn {
				grey := 0.55 + 0.45*woodlandMottle(8, float32(x)/2.3, float32(y)/2.3)
				still.Set(x, y, mixed(frame.Color{}, frame.Color{R: 255, G: 244, B: 214}, grey))
				continue
			}
			haze := clampUnit(1 - (away-mooringMoonIn)/13)
			glow(still, x, y, frame.Color{R: 90, G: 120, B: 170}, int(150*haze*haze))
		}
	}
}

// paintMooringShores paints the woods across the pool, the far bank, and the near one that comes round it.
func paintMooringShores(still *frame.Frame) {
	for depth, tones := range [...]woodlandTones{
		{{R: 20, G: 44, B: 70}, {R: 22, G: 50, B: 74}}, {{R: 0, G: 26, B: 44}, {R: 12, G: 34, B: 48}},
	} {
		for tree := range 9 {
			x := float32(tree*8+depth*3) + 4*woodlandGrain(90+depth, tree, 0)
			y := 28 + 4*float32(depth) + 5*woodlandGrain(94+depth, tree, 0)
			paintWoodlandClump(still.Set, x, y, 6, 6, tones, 100+10*depth+tree)
			still.FillRect(int(x)-5, int(y), 11, 38-int(y), tones[0])
		}
	}
	for y := 36; y < frame.Height; y++ {
		from, to := mooringWater(y)
		for x := range frame.Width {
			if x >= from && x < to {
				continue
			}
			light := 0.45 + 0.8*(woodlandMottle(15, float32(x)/2.6, float32(y)/1.4)-0.5)
			if y == 36 || x == from-1 || x == to {
				light += 0.3
			}
			still.Set(x, y, willowBank.at(light))
		}
	}
}

// mooringWater is where the pool is in a row, from one column to before another.
func mooringWater(y int) (from, to int) {
	if y < mooringWaterline {
		return frame.Width, frame.Width
	}
	down := y - mooringWaterline
	from, to = 25-down, frame.Width
	if down > 14 {
		from = 11 + (down-14)/2
	}
	if down > 17 {
		to = frame.Width - (down-17)*2
	}
	return from, to
}

// hangWillowFronds paints the crown and the strands that hang from it, short in front of the windows and long
// out over the water.
func hangWillowFronds() *woodlandLayer {
	fronds := newWoodlandLayer(-3, 0, 70, 30)
	for strand := range 25 {
		x := -2 + strand*3/2
		length := 7 + int(6*woodlandGrain(120, strand, 0))
		if x < 3 || x > 14 {
			length += 6 + int(9*woodlandGrain(121, strand, 0))
		}
		if x > 24 {
			length -= (x - 24) * 3 / 2
		}
		for y := range length {
			light := 0.35 + 0.5*float32(y)/float32(length) + 0.5*(woodlandGrain(122, x, y)-0.5)
			fronds.paint(x, y, willowLeaves.at(light))
			if y%3 == strand%3 && y > 2 {
				fronds.paint(x+1, y, willowLeaves.at(light-0.25))
			}
		}
	}
	for _, clump := range [...][4]float32{{2, 1, 8, 4}, {13, 0, 9, 4}, {25, -1, 8, 4}, {63, 0, 5, 4}} {
		paintWoodlandClump(fronds.paint, clump[0], clump[1], clump[2], clump[3], willowLeaves, 126)
	}
	return fronds.finish()
}

// newMooringJetty builds the jetty, with the post that its lantern hangs from.
func newMooringJetty() *stamp {
	return newStamp(map[byte]frame.Color{
		't': {R: 150, G: 104, B: 68}, 'u': {R: 116, G: 78, B: 54}, 'd': {R: 40, G: 26, B: 30}, 'p': {R: 78, G: 52, B: 44},
	},
		"...................ppp",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"...................p..",
		"tututututututututututu",
		"dddddddddddddddddddddd",
		"......p......p.....p..",
		"......p......p.....p..",
		"......d......d.....d..",
	)
}

func floatMooringPads() []woodlandPad {
	inks := map[byte]frame.Color{'g': {R: 26, G: 104, B: 66}, 'l': {R: 60, G: 148, B: 84}, 'p': {R: 255, G: 150, B: 190},
		'w': {R: 255, G: 226, B: 236}}
	large, small := newStamp(inks, ".ll..", "llggl", ".ggg."), newStamp(inks, "llg", ".gg")
	flowering := newStamp(inks, "..p..", ".pwp.", "lgggl", ".ggg.")
	return []woodlandPad{{flowering, 19, 55}, {large, 34, 60}, {small, 26, 60}, {small, 58, 50}, {small, 49, 62}}
}

// mooringCreatures are those who come out when the pool is quiet.
func mooringCreatures() []woodlandPeep {
	// The Pondwick, a swimmer with a crest like three small candles, which only ever shows its head
	pondwick := newWoodlandPeep(map[byte]frame.Color{'c': {R: 64, G: 110, B: 190}, 'e': {R: 255, G: 240, B: 170},
		'f': {R: 90, G: 255, B: 220}}, 55, 50, "f.f.f", "ccccc", "cecec")
	pondwick.fromY, pondwick.bottom, pondwick.seen = 3, 52, []woodlandSpan{{2160, 2320}, {3400, 3520}}
	// The Leaflurk, a pale face as wide as a leaf, under the jetty
	leaflurk := newWoodlandPeep(map[byte]frame.Color{'c': {R: 150, G: 190, B: 120}, 'e': {R: 50, G: 20, B: 60},
		'd': {R: 90, G: 130, B: 90}}, 28, 44, ".ccc.", "cecec", ".ddd.")
	leaflurk.fromY, leaflurk.top, leaflurk.seen = -3, 44, []woodlandSpan{{1180, 1310}}
	return []woodlandPeep{pondwick, leaflurk}
}

// reflect paints the pool: what stands above the water, upside down, dimmer and bluer, and drawn to and fro in
// every row by the ripples, more so the nearer they are.
func (m *willowMooring) reflect(f *frame.Frame, step int) {
	slow, quick := woodlandTurn(step, 200), woodlandTurn(step, 120)
	for y := mooringWaterline; y < frame.Height; y++ {
		down := y - mooringWaterline
		from, to := mooringWater(y)
		ripple := sinTurn(slow+down*190) + 0.6*sinTurn(down*330-quick)
		aside := int((0.4+0.07*float32(down))*ripple+16.5) - 16
		above := (mooringWaterline - 1 - down*3/2) * frame.Width
		row := f.Pix[y*frame.Width*3 : (y+1)*frame.Width*3]
		// Crests catch the light of the sky, and troughs are the dark of the water
		crest := int(9 + 7*sinTurn(slow*2+down*260))
		for x := from; x < to; x++ {
			source := (above + min(max(x+aside, 0), frame.Width-1)) * 3
			mirrored := f.Pix[source : source+3 : source+3]
			pixel := row[x*3 : x*3+3 : x*3+3]
			pixel[0] = uint8(int(mirrored[0]) * 125 >> 8)
			pixel[1] = uint8(int(mirrored[1])*140>>8 + crest)
			pixel[2] = uint8(int(mirrored[2])*160>>8 + crest + 12)
		}
	}
}

func (m *willowMooring) draw(f *frame.Frame, step int) {
	f.CopyFrom(&m.still)
	for index := range m.stars {
		m.stars[index].draw(f, step)
	}
	m.moonlight.draw(f, step)
	for index := range m.windows {
		m.windows[index].draw(f, step)
	}
	m.door.draw(f, step)
	m.smoke.draw(f, step)
	for index := range m.birds {
		m.birds[index].draw(f, step)
	}
	wind := woodlandWind(step)
	m.fronds.draw(f, 0, int(560*wind+120*sinTurn(woodlandTurn(step, 100))))
	for index := range m.animals {
		m.animals[index].draw(f, step)
	}
	for index := range m.bushes {
		m.bushes[index].draw(f, step)
	}
	m.lantern.draw(f, step)
	for index := range m.fireflies {
		m.fireflies[index].draw(f, step)
	}

	m.reflect(f, step)
	for index := range m.swimmers {
		m.swimmers[index].draw(f, step)
	}
	for index := range m.pads {
		pad := &m.pads[index]
		pad.picture.draw(f, pad.x, pad.y)
	}
	for index := range m.hidden {
		m.hidden[index].draw(f, step)
	}
	m.jetty.draw(f, 21, 28)
	for index := range m.moths {
		m.moths[index].draw(f, step)
	}
	rocking := int(100 * sinTurn(woodlandTurn(step, 180)))
	m.boat.drawAt(f, int(1.5+0.9*sinTurn(woodlandTurn(step, 300))), rocking, -rocking/2)
	for index := range m.leaps {
		m.leaps[index].draw(f, step)
	}
	for index := range m.mushrooms {
		m.mushrooms[index].draw(f, step)
	}
}

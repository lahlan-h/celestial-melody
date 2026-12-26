package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// goldenBend is a stream that comes winding out of a low sun towards the viewer: amber haze between tall trunks,
// turquoise water among mossy boulders, and the shade of an old oak in front.
type goldenBend struct{ riverbank }

// Where the sun stands behind the trees, which is also where the stream comes from.
const (
	bendSunX, bendSunY = 35, 15
	bendHorizon        = 25
)

var (
	bendSun      = frame.Color{R: 255, G: 168, B: 40}
	bendMushroom = frame.Color{R: 214, G: 60, B: 255}
)

func newGoldenBend() forestBackground {
	made := &goldenBend{riverbank{ripples: newRippleMap(), leaves: newCanopies(), sway: 9}}
	made.paintHaze()
	made.paintBanks()
	made.runStream()
	made.growTrees()
	made.setStones()
	made.plant()
	made.lightUp()
	made.settle()
	made.finish()
	return made
}

// paintHaze paints the light behind the trees and the first rows of trunks, which it eats into.
func (b *goldenBend) paintHaze() {
	mottled := newPatchwork(dice(5), 32, 32)
	for y := range bendHorizon + 4 {
		for x := range frame.Width {
			across, down := float32(x-bendSunX)/26, float32(y-bendSunY)/17
			near := clampUnit(1 - (across*across+down*down)*0.8)
			c := mixed(frame.Color{R: 14, G: 34, B: 10}, frame.Color{R: 158, G: 70, B: 4}, near)
			c = mixed(c, frame.Color{R: 255, G: 196, B: 70}, clampUnit(near*near*near*1.5-0.6))
			b.paint(x, y, scaled(c, int(126+74*mottled.at(float32(x)*0.5, float32(y)*0.5))), inTheHaze)
		}
	}
	random := dice(618)
	for nth := range 13 {
		x := 2 + float32(nth)*5 + 3*random.spread()
		if x > bendSunX-3 && x < bendSunX+3 {
			continue
		}
		haze := clampUnit(1 - absolute(x-bendSunX)/28)
		bark := mixed(frame.Color{R: 22, G: 26, B: 8}, frame.Color{R: 140, G: 62, B: 6}, haze)
		width := 1 + 1.3*random.roll()
		b.paintTrunk(riverTrunk{x: x, lean: random.spread(), topWidth: width, girth: width, foot: bendHorizon + 1,
			lit: scaled(bark, 380), bark: bark, shade: scaled(bark, 190), sunFrom: riverSideOf(bendSunX - x),
			near: amongTheFarTrunks}, dice(700+nth))
	}
}

// paintBanks lays the mossy ground on both sides of the stream, gold where the sun gets in low.
func (b *goldenBend) paintBanks() {
	moss := newPatchwork(dice(23), 32, 32)
	for y := bendHorizon; y < frame.Height; y++ {
		for x := range frame.Width {
			rise := bendHorizon + 1 + int(2.4*moss.at(float32(x)*0.22, 3))
			if y < rise {
				continue
			}
			grain := moss.at(float32(x)*0.5, float32(y)*0.9)
			away := clampUnit(1 - float32(y-bendHorizon)/20)
			c := mixed(frame.Color{R: 4, G: 30, B: 14}, frame.Color{R: 16, G: 56, B: 10}, grain)
			c = mixed(c, frame.Color{R: 112, G: 84, B: 4}, away*away*(0.4+0.6*grain))
			if y == rise {
				c = scaled(c, 350)
			}
			near := onTheFarBank
			if y > 44 {
				near = onTheNearBank
			}
			b.paint(x, y, c, near)
		}
	}
}

// bendStream is the stream's middle and half its width on a row: it swings to the left, and back as it widens.
func bendStream(y int) (middle, half float32) {
	down := float32(y-bendHorizon-1) / float32(frame.Height-bendHorizon-1)
	middle = bendSunX + 1 - 13*sinTurn(int(ease(down*1.25)*wholeTurn*0.62)) - 2*down
	return middle, 1.2 + 25*down*(0.45+0.55*down)
}

// runStream lets the water in, turquoise with the sun on the far end of it.
func (b *goldenBend) runStream() {
	b.current = current{turns: [2]int{22, 14}, glint: frame.Color{R: 190, G: 170, B: 90}, crest: 400}
	depths := newPatchwork(dice(61), 32, 32)
	for y := bendHorizon + 1; y < frame.Height; y++ {
		middle, half := bendStream(y)
		down := float32(y-bendHorizon) / float32(frame.Height-bendHorizon)
		for x := range frame.Width {
			across := (float32(x) - middle) / half
			if across < -1 || across > 1 {
				continue
			}
			depth := depths.at(float32(x)*0.3, float32(y)*0.45)
			c := mixed(frame.Color{R: 0, G: 82, B: 96}, frame.Color{R: 0, G: 44, B: 74},
				clampUnit(depth*1.3-absolute(across)*0.4))
			c = mixed(c, frame.Color{R: 20, G: 120, B: 96}, clampUnit(absolute(across)*1.6-1.1)*0.8)
			// The sun lies on the water under it, and thins out as it comes nearer
			gold := clampUnit(1-absolute(float32(x)-bendSunX)/(5+8*down)) * clampUnit(1.15-1.7*down)
			c = mixed(c, frame.Color{R: 255, G: 158, B: 36}, gold*0.85)
			sun := scaled(mixed(scaled(c, 560), frame.Color{R: 160, G: 170, B: 40}, 0.3),
				int(100*clampUnit(4*down-0.4)))
			b.addWater(x, y, c, int(420*squareRoot(down)+260*down), int(32+across*(5+15*down)), int(50+140*down),
				sun, 2)
		}
	}
}

func (b *goldenBend) growTrees() {
	gold, bark, shade := frame.Color{R: 210, G: 112, B: 18}, frame.Color{R: 54, G: 32, B: 14},
		frame.Color{R: 14, G: 14, B: 12}
	b.paintTrunk(riverTrunk{x: 13, lean: 1.5, topWidth: 3, girth: 4, foot: 31, flare: 2, lit: gold, bark: bark,
		shade: shade, sunFrom: 1, near: onTheFarBank}, 31)
	b.paintTrunk(riverTrunk{x: 47, lean: -1, topWidth: 2.4, girth: 3.4, foot: 28, flare: 0.5, lit: gold, bark: bark,
		shade: shade, sunFrom: -1, near: onTheFarBank}, 47)
	b.paintTrunk(riverTrunk{x: 3, lean: -1, topWidth: 4, girth: 6, foot: 42, flare: 3, lit: scaled(gold, 200), bark: bark,
		shade: shade, sunFrom: 1, near: onTheNearBank}, 53)
	b.paintTrunk(riverTrunk{x: 59.5, lean: 2, topWidth: 7, girth: 9, foot: 47, flare: 5, lit: gold,
		bark:  scaled(bark, 220),
		shade: shade, sunFrom: -1, near: onTheNearBank}, 67)
	// The oak is hollow
	for y := 26; y <= 32; y++ {
		for x := 58; x <= 61; x++ {
			if (x > 58 && x < 61) || (y > 26 && y < 32) {
				b.paint(x, y, frame.Color{R: 12}, onTheNearBank)
			}
		}
	}
}

func (b *goldenBend) setStones() {
	stone, moss := frame.Color{R: 86, G: 84, B: 84}, frame.Color{R: 50, G: 104, B: 14}
	for index, at := range [...]boulder{
		{x: 24, y: 35, reachX: 2.8, reachY: 1.8}, {x: 35, y: 39, reachX: 3.4, reachY: 2.4},
		{x: 17, y: 41, reachX: 3.4, reachY: 2.4}, {x: 33, y: 47.5, reachX: 3.8, reachY: 2.6},
		{x: 50, y: 47, reachX: 4.4, reachY: 3}, {x: 58, y: 61, reachX: 6, reachY: 4.4},
		{x: 5, y: 57, reachX: 6.5, reachY: 5},
	} {
		at.stone, at.moss, at.sunFrom, at.near = stone, moss, riverSideOf(bendSunX-at.x), onTheNearBank
		b.paintBoulder(at, dice(211+index))
		// The water breaks white where it meets the stone
		for foam := range int(at.reachX * 1.6) {
			x := int(at.x-at.reachX*0.8) + foam
			y := int(at.y+at.reachY*0.8) + 1
			if b.shows(x, y, onTheWater) && b.near[y*frame.Width+x] == onTheWater {
				b.glimmers = append(b.glimmers, glimmer{x, y, frame.Color{R: 120, G: 190, B: 180},
					60 + 30*(foam%3), foam * 37})
			}
		}
	}
}

// lightUp decides where the sun gets to: between the trunks as shafts, and in patches on whatever they stand on.
func (b *goldenBend) lightUp() {
	for y := range frame.Height {
		for x := range frame.Width {
			near := b.near[y*frame.Width+x]
			switch {
			case near == onTheNearBank:
				b.letSunOnto(x, y, bendSun, 0.7, 1)
			case near == onTheFarBank && y >= bendHorizon:
				b.letSunOnto(x, y, bendSun, 0.9, 2)
			case y < bendHorizon && x < bendSunX+14:
				b.addShaft(x, y, scaled(bendSun, int(66*(1-float32(y)/44))), -0.8)
			}
		}
	}
}

func (b *goldenBend) plant() {
	b.growMushroom(55, 49, 3, bendMushroom, inFront, 180, 0)
	b.growMushroom(61, 50, 2, bendMushroom, inFront, 200, 70)
	b.growMushroom(52, 44, 2, bendMushroom, inFront, 225, 120)
	b.growMushroom(8, 45, 2, bendMushroom, inFront, 240, 30)
	b.growMushroom(3, 48, 3, bendMushroom, inFront, 200, 150)

	lit, dark := frame.Color{R: 150, G: 150, B: 14}, frame.Color{R: 10, G: 40, B: 12}
	b.foliage = append(b.foliage,
		riverFoliage{leaves: b.growTuft(riverTuft{x: 9, y: 31, reachX: 7, reachY: 5.5, light: lit, dark: dark, sunFrom: 1,
			loose: 0.5, freedom: 0.5, near: onTheNearBank}, 801), period: 180, near: onTheNearBank,
			rustles: []rustle{{250, 110}, {1980, 100}}},
		riverFoliage{leaves: b.growTuft(riverTuft{x: 52, y: 32, reachX: 8, reachY: 5.5, light: lit, dark: dark, sunFrom: -1,
			loose: 0.5, freedom: 0.5, near: onTheNearBank}, 802), period: 200, offset: 60, near: onTheNearBank,
			rustles: []rustle{{760, 90}, {1500, 110}}},
		riverFoliage{leaves: b.growTuft(riverTuft{x: 12, y: -1, reachX: 17, reachY: 6, light: scaled(lit, 200), dark: dark,
			sunFrom: 1,
			loose:   0.35, freedom: 1.1, near: inFront}, 803), period: 360, near: inFront},
		riverFoliage{leaves: b.growTuft(riverTuft{x: 54, y: -1, reachX: 15, reachY: 8, light: scaled(lit, 200), dark: dark,
			sunFrom: -1,
			loose:   0.35, freedom: 1.1, near: inFront}, 804), period: 300, offset: 90, near: inFront})

	var reeds []riverLeaf
	for nth := range 7 {
		reeds = append(reeds, riverFrond(float32(12+nth*2), 63, 0, -1, float32(nth-3)*0.8, 7+nth*3%5, 1.6,
			frame.Color{R: 8, G: 60, B: 14}, frame.Color{R: 150, G: 160, B: 20})...)
	}
	b.foliage = append(b.foliage, riverFoliage{leaves: reeds, period: 150, near: inFront})
}

// settle gives the bend its animals, each with its hour.
func (b *goldenBend) settle() {
	b.fish = []fish{
		{meander{x: 40, y: 54, reachX: 11, reachY: 4, period: 600, turnsX: 1, turnsY: 2}, carpBody, 240},
		{meander{x: 42, y: 57, reachX: 13, reachY: 4, period: 900, offset: 500, turnsX: 1, turnsY: 1}, troutBody,
			225},
		{meander{x: 36, y: 59, reachX: 9, reachY: 2.5, period: 720, offset: 200, turnsX: 1, turnsY: 1},
			carpBody[:4], 220},
	}
	spray := frame.Color{R: 190, G: 235, B: 225}
	for _, one := range [...]riverLeap{
		{begins: 560, lasts: 34, fromX: 32, toX: 46, y: 56, toY: 57, height: 15},
		{begins: 1760, lasts: 30, fromX: 48, toX: 36, y: 59, toY: 58, height: 12},
		{begins: 3060, lasts: 36, fromX: 30, toX: 45, y: 57, toY: 59, height: 16},
	} {
		one.rising, one.level, one.falling, one.spray = troutRises, troutArches, troutDives, spray
		b.addLeap(one, 0.4)
	}

	b.walkers = []walker{
		// The fox comes out of the left bush, crosses on the stones and goes into the right one
		{gait: foxTrot, stride: 2, rest: foxSits, near: onTheNearBank, way: route{
			{step: 300, x: 8, y: 36}, {step: 350, x: 16, y: 37}, {step: 368, x: 24, y: 33, arc: 4},
			{step: 440, x: 24, y: 33},
			{step: 464, x: 35, y: 37, arc: 6}, {step: 500, x: 35, y: 37}, {step: 560, x: 54, y: 35}}},
		// The deer walks the far bank the other way, and stands in the light to listen
		{gait: deerWalk, stride: 2, rest: deerListens, near: onTheFarBank, way: route{
			{step: 1560, x: 58, y: 31}, {step: 1700, x: 41, y: 30}, {step: 1850, x: 41, y: 30},
			{step: 2060, x: 8, y: 31}}},
		// The kingfisher waits on a stone, and comes up from its dive on the far side of the rings
		{gait: kingfisherFlies, stride: 1, beat: 3, rest: kingfisherPerches, near: inFront, way: route{
			{step: 2300, x: 70, y: 20}, {step: 2350, x: 50, y: 43, arc: -4}, {step: 2520, x: 50, y: 43},
			{step: 2540, x: 42, y: 56, arc: 6}}},
		{gait: kingfisherFlies, stride: 1, beat: 3, rest: kingfisherPerches, near: inFront, way: route{
			{step: 2556, x: 40, y: 57}, {step: 2640, x: -8, y: 26, arc: -5}}},
		{gait: stilterStalks, stride: 1, rest: stilterLies, near: onTheNearBank, way: route{{step: 0, x: 11, y: 51},
			{step: 1260, x: 11, y: 51}, {step: 1380, x: 18, y: 50}, {step: 2860, x: 18, y: 50},
			{step: 2980, x: 11, y: 51},
			{step: riverbankLoopSteps, x: 11, y: 51}}},
		{rest: orrelWakes, near: onTheNearBank, way: route{{step: 1000, x: 60, y: 31}, {step: 1024, x: 60, y: 31}}},
		{rest: orrelLooks, near: onTheNearBank, way: route{{step: 1024, x: 60, y: 31}, {step: 1090, x: 60, y: 31}}},
		{rest: orrelWinks, near: onTheNearBank, way: route{{step: 1090, x: 60, y: 31}, {step: 1102, x: 60, y: 31}}},
		{rest: orrelLooks, near: onTheNearBank, way: route{{step: 1102, x: 60, y: 31}, {step: 1160, x: 60, y: 31}}},
	}
	b.flyers = []flyer{
		{meander{x: 34, y: 12, reachX: 22, reachY: 7, period: 600, turnsX: 1, turnsY: 2}, swallowGlides, 5,
			onTheFarBank},
		{meander{x: 30, y: 10, reachX: 25, reachY: 5, period: 720, offset: 300, turnsX: 1, turnsY: 3},
			swallowGlides, 6, onTheFarBank},
		{meander{x: 33, y: 46, reachX: 13, reachY: 5, period: 450, turnsX: 1, turnsY: 3}, dragonflyDarts, 2,
			inFront},
	}
	b.rings = append(b.rings, ring{41, 57, 9, 0.4, 2540, 80, spray.Scaled(130)})
	random := dice(99)
	for nth := range 7 {
		b.fireflies = append(b.fireflies, riverFirefly{meander{x: 4 + float32(nth%2)*50 + 6*random.roll(),
			y:      34 + 24*random.roll(),
			reachX: 3, reachY: 2, period: 360, offset: nth * 97, turnsX: 1, turnsY: 2},
			frame.Color{R: 220, G: 255, B: 60},
			[...]int{120, 150, 180, 200}[nth%4], inFront})
	}
}

package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// lamplitFalls is a small waterfall at the very end of the day: the sky burns coral between the trunks, a fallen
// tree bridges the lip of the fall, and down among the ledges the mushrooms are the lamps.
type lamplitFalls struct{ riverbank }

const (
	fallsLip  = 18
	fallsStep = 32
	fallsPool = 47
	// fallsLog is the row that whatever crosses on the fallen tree has its feet on
	fallsLog = 12
)

var (
	fallsSun      = frame.Color{R: 255, G: 110, B: 40}
	fallsMushroom = frame.Color{R: 20, G: 210, B: 255}
)

func newLamplitFalls() forestBackground {
	made := &lamplitFalls{}
	made.sway = 10
	made.paintSky()
	made.stackCliffs()
	made.pourFalls()
	made.layLog()
	made.plant()
	made.lightUp()
	made.settle()
	made.finish()
	return made
}

// paintSky paints the last of the sun behind the trees at the top of the falls.
func (l *lamplitFalls) paintSky() {
	leaves := newPatchwork(dice(64), 32, 32)
	for y := range fallsLip + 4 {
		for x := range frame.Width {
			across, down := float32(x-34)/27, float32(y-17)/19
			near := clampUnit(1.1 - across*across - down*down)
			c := mixed(frame.Color{R: 22, G: 14, B: 52}, frame.Color{R: 170, G: 26, B: 50}, clampUnit(near*1.4))
			c = mixed(c, frame.Color{R: 240, G: 120, B: 20}, clampUnit(near*near*1.5-0.55))
			if leaves.at(float32(x)*0.45, float32(y)*0.5) > 0.35+near*0.55 {
				c = mixed(c, frame.Color{R: 14, G: 30, B: 40}, 0.75)
			}
			l.paint(x, y, c, inTheHaze)
		}
	}
	random := dice(12)
	for nth := range 11 {
		x := 4 + float32(nth)*5.6 + 2*random.spread()
		width := 1 + 1.8*random.roll()
		haze := clampUnit(1 - absolute(x-34)/30)
		bark := mixed(frame.Color{R: 14, G: 14, B: 32}, frame.Color{R: 96, G: 18, B: 40}, haze)
		l.paintTrunk(riverTrunk{x: x, lean: 2 * random.spread(), topWidth: width, girth: width + 0.5, foot: fallsLip + 3,
			lit: frame.Color{R: 230, G: 90, B: 30}, bark: bark, shade: scaled(bark, 170), sunFrom: riverSideOf(34 - x),
			near: amongTheFarTrunks}, dice(130+nth))
	}
}

// stackCliffs stacks the ledges on both sides of the falls, each in front of the one above it.
func (l *lamplitFalls) stackCliffs() {
	rough := newPatchwork(dice(33), 32, 32)
	for _, ledge := range [...]struct{ left, right, top, foot int }{
		{0, 64, fallsLip, fallsPool + 2}, {0, 31, 21, fallsPool + 2}, {46, 64, 19, fallsPool + 2},
		{28, 48, fallsStep, fallsPool + 2},
		{0, 22, 30, 54}, {51, 64, 29, 53}, {0, 13, 41, 58}, {57, 64, 40, 58},
	} {
		for x := ledge.left; x < ledge.right; x++ {
			edge := min(x-ledge.left, ledge.right-1-x)
			if ledge.left == 0 {
				edge = ledge.right - 1 - x
			} else if ledge.right == frame.Width {
				edge = x - ledge.left
			}
			top := ledge.top + max(0, 1-edge) + int(1.6*rough.at(float32(x)*0.4, float32(ledge.top)))
			for y := top; y <= ledge.foot-max(0, 2-edge); y++ {
				grain := rough.at(float32(x)*0.42, float32(y)*0.75)
				c := mixed(frame.Color{R: 14, G: 16, B: 34}, frame.Color{R: 48, G: 40, B: 80},
					clampUnit(1.5*grain-0.25))
				c = scaled(c, max(110, 290-11*(y-top)))
				if moss := 1.4 + 3.2*rough.at(float32(x)*0.7, 11); float32(y-top) < moss {
					c = mixed(frame.Color{R: 8, G: 52, B: 34}, frame.Color{R: 46, G: 108, B: 28},
						clampUnit(1-float32(y-top)/moss+0.4*(grain-0.5)))
				}
				l.paint(x, y, c, onTheFarBank)
			}
		}
	}
}

// pourFalls lets the water fall in two drops and spread through the pool.
func (l *lamplitFalls) pourFalls() {
	l.current = current{turns: [2]int{24, 17}, glint: frame.Color{R: 255, G: 190, B: 170}, crest: 390}
	deep := newPatchwork(dice(71), 32, 32)
	for y := fallsPool; y < frame.Height; y++ {
		for x := range frame.Width {
			if l.near[y*frame.Width+x] == onTheFarBank && y < fallsPool+3 && (x < 26 || x > 50) || l.isLedge(x, y) {
				continue
			}
			across, down := float32(x-38), 2.4*float32(y-fallsPool)
			away := squareRoot(across*across + down*down)
			c := mixed(frame.Color{R: 6, G: 78, B: 116}, frame.Color{R: 4, G: 22, B: 70},
				clampUnit(away/34+0.5*deep.at(float32(x)*0.3, float32(y)*0.5)-0.2))
			// The sky lies on the water in the middle
			c = mixed(c, frame.Color{R: 190, G: 60, B: 90},
				0.5*clampUnit(1-absolute(across+3)/11)*clampUnit(float32(y-fallsPool)/9))
			angle := 0.5 + across/(away+3)*0.5
			l.addWater(x, y, c, int(22*away), int(angle*28), int(200-3*away), scaled(fallsSun, 36), 2)
		}
	}
	for y := fallsLip; y < fallsPool; y++ {
		left, right, top := 36, 43, fallsLip
		if y >= fallsStep {
			left, right, top = 31, 45, fallsStep
		}
		for x := left; x <= right; x++ {
			if y >= fallsStep+2 && (x == 37 || x == 38 && y > 37) || y-top < 1 && (x == left || x == right) {
				continue
			}
			c := mixed(frame.Color{R: 50, G: 140, B: 176}, frame.Color{R: 8, G: 70, B: 130},
				clampUnit(float32(y-top)/11))
			if y-top < 2 {
				c = mixed(c, frame.Color{R: 255, G: 130, B: 90}, 0.6)
			}
			l.addWater(x, y, c, 7*(y-top), x*3, 220, scaled(fallsSun, 40), 1)
		}
	}
}

// isLedge reports whether one of the two lowest ledges stands at a place in the pool.
func (l *lamplitFalls) isLedge(x, y int) bool {
	return l.near[y*frame.Width+x] == onTheFarBank && (x < 22 && y < 54 || x >= 51 && y < 53 || x < 13 || x >= 57)
}

// layLog lays the fallen tree over the lip.
func (l *lamplitFalls) layLog() {
	grain := newPatchwork(dice(19), 64, 16)
	for x := 3; x < 62; x++ {
		top := fallsLog + 1
		for y := top; y < top+4; y++ {
			streak := grain.at(float32(x)*0.3, float32(y)*1.3)
			c := mixed(frame.Color{R: 34, G: 14, B: 18}, frame.Color{R: 128, G: 58, B: 26},
				clampUnit(streak*1.2-0.27*float32(y-top)+0.2))
			if y == top && grain.at(float32(x)*0.5, 9) > 0.45 {
				c = frame.Color{R: 66, G: 120, B: 30}
			}
			l.paint(x, y, c, onTheNearBank)
		}
	}
	// Moss hangs down from it
	for _, hang := range [...][2]int{{14, 3}, {15, 2}, {23, 2}, {29, 4}, {30, 2}, {47, 3}, {48, 4}, {55, 2}} {
		for y := range hang[1] {
			l.paint(hang[0], fallsLog+5+y, frame.Color{R: 40, G: uint8(104 - 18*y), B: 30}, onTheNearBank)
		}
	}
}

func (l *lamplitFalls) plant() {
	for index, stone := range [...]boulder{{x: 25, y: 52, reachX: 4, reachY: 2.6},
		{x: 50, y: 55, reachX: 4, reachY: 2.8},
		{x: 8, y: 61, reachX: 8, reachY: 4.5}} {
		stone.stone, stone.moss, stone.sunFrom, stone.near = frame.Color{R: 70, G: 66, B: 96},
			frame.Color{R: 40, G: 110, B: 50}, 0.5, onTheNearBank
		l.paintBoulder(stone, dice(900+index))
	}
	l.growMushroom(18, 30, 3, fallsMushroom, inFront, 180, 0)
	l.growMushroom(14, 31, 2, fallsMushroom, inFront, 200, 60)
	l.growMushroom(7, 41, 3, fallsMushroom, inFront, 225, 90)
	l.growMushroom(3, 42, 2, fallsMushroom, inFront, 180, 130)
	l.growMushroom(55, 30, 2, fallsMushroom, inFront, 200, 100)
	l.growMushroom(60, 40, 3, fallsMushroom, inFront, 240, 20)
	l.growMushroom(27, 33, 1, fallsMushroom, inFront, 150, 20)
	l.growMushroom(50, 20, 1, fallsMushroom, inFront, 225, 60)
	l.growMushroom(4, 57, 3, fallsMushroom, inFront, 200, 170)

	lit, dark := frame.Color{R: 90, G: 140, B: 30}, frame.Color{R: 8, G: 36, B: 34}
	l.foliage = append(l.foliage,
		riverFoliage{leaves: l.growTuft(riverTuft{x: 5, y: 12, reachX: 7, reachY: 6, light: lit, dark: dark, sunFrom: 1,
			loose: 0.5, freedom: 0.5, near: onTheNearBank}, 601), period: 200, near: onTheNearBank,
			rustles: []rustle{{360, 100}, {2220, 90}, {2700, 60}}},
		riverFoliage{leaves: l.growTuft(riverTuft{x: 59, y: 11, reachX: 7, reachY: 7, light: lit, dark: dark, sunFrom: -1,
			loose: 0.5, freedom: 0.5, near: onTheNearBank}, 602), period: 225, offset: 50, near: onTheNearBank,
			rustles: []rustle{{660, 70}, {1720, 110}}},
		riverFoliage{leaves: l.growTuft(riverTuft{x: 32, y: -3, reachX: 36, reachY: 6, light: scaled(lit, 170), dark: dark,
			sunFrom: 1,
			loose:   0.35, freedom: 1, near: inFront}, 603), period: 360, near: inFront})

	var ferns []riverLeaf
	for nth, root := range [...][2]float32{{19, 20}, {29, 21}, {10, 20}, {55, 19}, {47, 19}} {
		for side := float32(-1); side <= 1; side++ {
			ferns = append(ferns, riverFrond(root[0], root[1], 0.6*side, -0.7, 0.5*side, 4+nth%3, 1,
				frame.Color{R: 10, G: 70, B: 40},
				frame.Color{R: 90, G: 170, B: 50})...)
		}
	}
	l.foliage = append(l.foliage, riverFoliage{leaves: ferns, period: 150, near: inFront})

	// The falls throw up spray where they land
	random := dice(5)
	for nth := range 30 {
		x, y := 31+int(14*random.roll()), fallsPool-1+int(2.5*random.roll())
		if nth%3 == 0 {
			x, y = 35+int(9*random.roll()), fallsStep-1+int(1.6*random.roll())
		}
		l.glimmers = append(l.glimmers, glimmer{x, y, frame.Color{R: 150, G: 200, B: 215},
			[...]int{36, 45, 60}[nth%3], nth * 17})
	}
}

func (l *lamplitFalls) lightUp() {
	for y := range frame.Height {
		for x := range frame.Width {
			switch near := l.near[y*frame.Width+x]; near {
			case onTheNearBank, onTheFarBank:
				l.letSunOnto(x, y, fallsSun, 0.42*(1-float32(y)/110), 1)
			case inTheHaze, amongTheFarTrunks:
				l.addShaft(x, y, scaled(fallsSun, 50), 0.9)
			}
		}
	}
}

// settle gives the falls their animals, each with its hour.
func (l *lamplitFalls) settle() {
	l.fish = []fish{
		{meander{x: 35, y: 57, reachX: 13, reachY: 3, period: 720, turnsX: 1, turnsY: 2}, carpBody, 235},
		{meander{x: 33, y: 59, reachX: 14, reachY: 2.5, period: 900, offset: 400, turnsX: 1, turnsY: 1},
			troutBody, 215},
		{meander{x: 37, y: 56, reachX: 9, reachY: 4, period: 600, offset: 300, turnsX: 1, turnsY: 1},
			carpBody[:4], 220},
	}
	spray := frame.Color{R: 200, G: 225, B: 240}
	for _, one := range [...]riverLeap{
		{begins: 960, lasts: 34, fromX: 24, toX: 38, y: 58, toY: 58, height: 14},
		// This one is on its way upstream
		{begins: 2060, lasts: 34, fromX: 36, toX: 41, y: 50, toY: fallsStep + 1, height: 11},
		{begins: 3120, lasts: 34, fromX: 44, toX: 30, y: 57, toY: 59, height: 13},
	} {
		one.rising, one.level, one.falling, one.spray = troutRises, troutArches, troutDives, spray
		l.addLeap(one, 0.4)
	}
	l.rings = append(l.rings, ring{29, 58, 8, 0.4, 2904, 80, scaled(spray, 130)})

	l.walkers = []walker{
		// The squirrel runs over the fallen tree, and stops half way for a nut
		{gait: squirrelRuns, stride: 2, hop: 1, rest: squirrelNibbles, near: onTheFarBank, way: route{
			{step: 440, x: 6, y: fallsLog}, {step: 520, x: 35, y: fallsLog}, {step: 620, x: 35, y: fallsLog},
			{step: 700, x: 58, y: fallsLog}}},
		{gait: badgerPlods, stride: 2, rest: badgerSniffs, near: onTheFarBank, way: route{
			{step: 1800, x: 58, y: fallsLog}, {step: 1960, x: 38, y: fallsLog}, {step: 2050, x: 38, y: fallsLog},
			{step: 2280, x: 5, y: fallsLog}}},
		// The frog comes over the stones and jumps in
		{gait: frogJumps, stride: 1, rest: frogSits, near: inFront, way: route{
			{step: 2720, x: -3, y: 59}, {step: 2740, x: 9, y: 57, arc: 6}, {step: 2800, x: 9, y: 57},
			{step: 2820, x: 21, y: 51, arc: 6},
			{step: 2884, x: 21, y: 51}, {step: 2904, x: 29, y: 58, arc: 5}}},
		{gait: robinFlies, stride: 1, beat: 3, rest: robinPerches, near: inFront, way: route{
			{step: 1190, x: -4, y: 20}, {step: 1250, x: 25, y: 49, arc: -4}, {step: 1420, x: 25, y: 49},
			{step: 1500, x: 70, y: 24}}},
		{gait: wickleCreeps, stride: 1, near: onTheNearBank,
			way: route{{step: 1300, x: 49, y: 53}, {step: 1660, x: 53, y: 53}}},
		{rest: hushLooks, near: onTheNearBank, way: route{{step: 2420, x: 41, y: 26}, {step: 2500, x: 41, y: 26}}},
		{rest: hushBlink, near: onTheNearBank, way: route{{step: 2500, x: 41, y: 26}, {step: 2508, x: 41, y: 26}}},
		{rest: hushLooks, near: onTheNearBank, way: route{{step: 2508, x: 41, y: 26}, {step: 2570, x: 41, y: 26}}},
	}
	l.flyers = []flyer{
		{meander{x: 32, y: 6, reachX: 22, reachY: 3, period: 600, turnsX: 1, turnsY: 2}, swallowGlides, 5,
			onTheFarBank},
		{meander{x: 36, y: 7, reachX: 20, reachY: 3.5, period: 450, offset: 200, turnsX: 1, turnsY: 3},
			swallowGlides, 6, onTheFarBank},
		{meander{x: 33, y: 51, reachX: 12, reachY: 3, period: 480, turnsX: 1, turnsY: 3}, dragonflyDarts, 2,
			inFront},
	}
	random := dice(31)
	for nth := range 10 {
		l.fireflies = append(l.fireflies, riverFirefly{meander{x: 5 + 54*random.roll(), y: 24 + 30*random.roll(),
			reachX: 4,
			reachY: 2.5, period: 450, offset: nth * 131, turnsX: 1, turnsY: 2}, frame.Color{R: 240, G: 230, B: 50},
			[...]int{120, 150, 180, 200}[nth%4], inFront})
	}
}

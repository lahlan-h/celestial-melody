package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// willowPool is a still pool at noon, cut open like a doll's house: above the surface a sunny wood with a willow,
// below it the green water with its fish, and beside that the inside of the bank, where a vole keeps house.
type willowPool struct{ riverbank }

const (
	poolSurface = 37
	poolBed     = 59
)

var (
	poolSun      = frame.Color{R: 250, G: 224, B: 70}
	poolMushroom = frame.Color{R: 255, G: 60, B: 96}
)

func newWillowPool() forestBackground {
	made := &willowPool{}
	made.sway = 11
	made.paintWood()
	made.fillPool()
	made.cutBank()
	made.growWillow()
	made.plant()
	made.lightUp()
	made.settle()
	made.finish()
	return made
}

// paintWood paints the wood on the far side: sunlit leaves without edges, trunks, and a strip of grass.
func (p *willowPool) paintWood() {
	leaves := newPatchwork(dice(15), 32, 32)
	for y := range poolSurface {
		for x := range frame.Width {
			across, down := float32(x-40)/34, float32(y-16)/20
			open := clampUnit(1.05 - across*across - down*down)
			clump := leaves.at(float32(x)*0.32, float32(y)*0.4)
			c := mixed(frame.Color{R: 4, G: 36, B: 16}, frame.Color{R: 38, G: 84, B: 8},
				clampUnit(open*0.8+clump*0.5-0.2))
			c = mixed(c, frame.Color{R: 136, G: 126, B: 14}, clampUnit(open*1.3+clump*1.5-1.55))
			p.paint(x, y, scaled(c, 244), inTheHaze)
		}
	}
	random := dice(77)
	for nth := range 8 {
		x := 17 + float32(nth)*6 + 3*random.spread()
		width := 1 + 1.6*random.roll()
		p.paintTrunk(riverTrunk{x: x, lean: 1.5 * random.spread(), topWidth: width, girth: width + 0.6, foot: 31,
			lit: frame.Color{R: 150, G: 130, B: 30}, bark: frame.Color{R: 48, G: 58, B: 18},
			shade:   frame.Color{R: 26, G: 46, B: 18},
			sunFrom: 1, near: amongTheFarTrunks}, dice(300+nth))
	}
	for x := range frame.Width {
		for y := 30 - int(2.2*leaves.at(float32(x)*0.2, 9)); y < poolSurface; y++ {
			blade := leaves.at(float32(x)*0.9, float32(y)*0.5)
			c := mixed(frame.Color{R: 8, G: 48, B: 12}, frame.Color{R: 60, G: 110, B: 10}, blade)
			p.paint(x, y, scaled(c, 280-20*(y-28)), onTheFarBank)
		}
	}
}

// fillPool fills the lower half with water: bright at the surface, and darker and bluer down to the bed.
func (p *willowPool) fillPool() {
	p.current = current{turns: [2]int{5, -3}, glint: frame.Color{R: 200, G: 230, B: 150}, crest: 415}
	mottled := newPatchwork(dice(28), 32, 32)
	for y := poolSurface - 1; y < frame.Height; y++ {
		down := float32(y-poolSurface) / float32(poolBed-poolSurface)
		for x := range frame.Width {
			c := mixed(frame.Color{R: 0, G: 76, B: 72}, frame.Color{R: 0, G: 22, B: 56},
				clampUnit(down*0.95+0.25*mottled.at(float32(x)*0.25, float32(y)*0.3)-0.1))
			lively := 60
			if y <= poolSurface {
				c, lively = frame.Color{R: 40, G: 140, B: 116}, 190
			}
			sun := scaled(frame.Color{R: 54, G: 102, B: 38}, int(230*clampUnit(1-0.8*down)))
			p.addWater(x, y, c, 16*x, y, lively, sun, 1)
			// Under water the light stands in slanting shafts, so what counts on the canopy is only which shaft it is
			lit := &p.water[len(p.water)-1]
			lit.u, lit.v = uint8(3*x+(y-poolSurface)*2), 64
		}
	}
	// The bed is sand and pebbles, in long low heaps
	for x := range frame.Width {
		for y := poolBed + 2 - int(3.4*mottled.at(float32(x)*0.13, 17)); y < frame.Height; y++ {
			pebble := mottled.at(float32(x)*0.8, float32(y)*1.1)
			c := mixed(frame.Color{R: 20, G: 44, B: 40}, frame.Color{R: 76, G: 72, B: 34}, clampUnit(1.7*pebble-0.4))
			p.paint(x, y, c, onTheNearBank)
		}
	}
}

// bankEdge is how far the bank reaches into the picture on a row.
func bankEdge(y int) int {
	return 17 - (y-31)*4/10 + int(1.5*sinTurn(y*130))
}

// cutBank paints the bank as if it were sliced through: turf, earth with stones in it, and the vole's burrow.
func (p *willowPool) cutBank() {
	earth := newPatchwork(dice(52), 32, 32)
	for y := 31; y < frame.Height; y++ {
		for x := range bankEdge(y) {
			grain := earth.at(float32(x)*0.6, float32(y)*0.8)
			c := mixed(frame.Color{R: 40, G: 20, B: 8}, frame.Color{R: 86, G: 46, B: 14}, grain)
			if earth.at(float32(x)*0.7+9, float32(y)*0.9) > 0.8 {
				c = frame.Color{R: 104, G: 96, B: 84}
			}
			if y < 34 {
				c = mixed(frame.Color{R: 14, G: 64, B: 10}, frame.Color{R: 90, G: 140, B: 14}, grain)
			}
			p.paint(x, y, scaled(c, 256-3*(y-31)), onTheNearBank)
		}
	}
	// The burrow, warm from the glow of the mushroom that lights it, and its way down to the water
	for y := 41; y <= 48; y++ {
		for x := range 14 {
			across, down := (float32(x)-6)/6.2, (float32(y)-45)/3.6
			if across*across+down*down < 1 {
				p.paint(x, y, scaled(frame.Color{R: 96, G: 40, B: 10}, 210-22*(y-41)), onTheNearBank)
			}
		}
	}
	for along := range 7 {
		p.still.FillRect(10+along/2, 48+along, 2, 1, frame.Color{R: 30, G: 12, B: 4})
	}
	// Straw on its floor
	for x := 2; x <= 9; x++ {
		p.paint(x, 48, frame.Color{R: 150, G: uint8(96 + x*x*7%30), B: 20}, onTheNearBank)
	}
}

func (p *willowPool) growWillow() {
	p.paintTrunk(riverTrunk{x: 7, lean: -2, topWidth: 5, girth: 6, foot: 32, flare: 4,
		lit:  frame.Color{R: 170, G: 124, B: 36},
		bark: frame.Color{R: 66, G: 46, B: 18}, shade: frame.Color{R: 18, G: 20, B: 14}, sunFrom: 1,
		near: onTheNearBank}, 88)
	// Its roots go down through the earth, and some come out into the water
	root := frame.Color{R: 130, G: 84, B: 34}
	for _, one := range [...]struct {
		x, y, dx, dy, bend float32
		length             int
	}{
		{12, 34, 0.5, 0.8, 4, 11}, {14, 34, 0.7, 0.6, -1, 9}, {3, 34, -0.1, 1, 2, 7}, {13, 50, 0.7, 0.6, -2, 7},
	} {
		for _, led := range riverFrond(one.x, one.y, one.dx, one.dy, one.bend, one.length, 0, root, scaled(root, 150)) {
			p.paint(led.x, led.y, led.c, onTheNearBank)
		}
	}
	var strands []riverLeaf
	random := dice(404)
	for x := 1; x < 40; x += 2 {
		length := 9 + int(15*random.roll()*clampUnit(1.3-float32(x)/44))
		strands = append(strands, riverFrond(float32(x), 0, 0.06, 1, 1, length, 2.4, frame.Color{R: 24, G: 74, B: 10},
			frame.Color{R: 150, G: 176, B: 20})...)
	}
	p.foliage = append(p.foliage, riverFoliage{leaves: strands, period: 300, near: onTheNearBank},
		riverFoliage{leaves: p.growTuft(riverTuft{x: 16, y: -2, reachX: 25, reachY: 6,
			light: frame.Color{R: 110, G: 150, B: 16},
			dark:  frame.Color{R: 8, G: 44, B: 10}, sunFrom: 1, loose: 0.35, freedom: 0.9, near: inFront}, 21),
			period: 360, near: inFront})
}

func (p *willowPool) plant() {
	p.paintBoulder(boulder{x: 60.5, y: 48, reachX: 7, reachY: 14, stone: frame.Color{R: 60, G: 70, B: 72},
		moss: frame.Color{R: 36, G: 84, B: 12}, sunFrom: -1, near: onTheNearBank}, 14)
	p.paintBoulder(boulder{x: 40, y: 60, reachX: 4.5, reachY: 3, stone: frame.Color{R: 50, G: 84, B: 84},
		moss: frame.Color{R: 20, G: 90, B: 40}, sunFrom: 1, near: onTheNearBank}, 15)
	p.growMushroom(61, 34, 3, poolMushroom, inFront, 180, 0)
	p.growMushroom(57, 36, 2, poolMushroom, inFront, 225, 80)
	p.growMushroom(14, 31, 3, poolMushroom, inFront, 200, 40)
	p.growMushroom(18, 31, 1, poolMushroom, inFront, 240, 150)
	p.growMushroom(3, 47, 2, frame.Color{R: 255, G: 120, B: 20}, inFront, 300, 0)

	lit, dark := frame.Color{R: 130, G: 170, B: 14}, frame.Color{R: 6, G: 46, B: 12}
	p.foliage = append(p.foliage,
		riverFoliage{leaves: p.growTuft(riverTuft{x: 26, y: 29, reachX: 6, reachY: 5, light: lit, dark: dark, sunFrom: 1,
			loose: 0.5, freedom: 0.5, near: onTheNearBank}, 501), period: 200, near: onTheNearBank,
			rustles: []rustle{{480, 100}, {2140, 90}}},
		riverFoliage{leaves: p.growTuft(riverTuft{x: 56, y: 28, reachX: 7, reachY: 5.5, light: lit, dark: dark, sunFrom: -1,
			loose: 0.5, freedom: 0.5, near: onTheNearBank}, 502), period: 225, offset: 50, near: onTheNearBank,
			rustles: []rustle{{850, 80}, {1820, 110}}})

	p.foliage = append(p.foliage, riverFoliage{leaves: p.growTuft(riverTuft{x: 0, y: 28, reachX: 4, reachY: 5, light: lit,
		dark:    dark,
		sunFrom: 1, loose: 0.5, freedom: 0.6, near: onTheNearBank}, 503), period: 240, near: onTheNearBank})

	var weeds, iris []riverLeaf
	for nth, x := range [...]float32{19, 21, 24, 33, 35, 45, 48, 50, 53} {
		weeds = append(weeds, riverFrond(x, poolBed+2, 0, -1, float32(nth%3)-1, 8+nth*5%8, 2.6,
			frame.Color{R: 4, G: 60, B: 30},
			frame.Color{R: 60, G: 170, B: 40})...)
	}
	for nth := range 5 {
		blade := riverFrond(float32(47+nth*2), poolSurface+3, 0, -1, float32(nth-2)*1.3, 9+nth*3%5, 1.2,
			frame.Color{R: 10, G: 80, B: 30},
			frame.Color{R: 110, G: 170, B: 20})
		if nth%2 == 0 {
			// Every other one has a flower
			blade[len(blade)-1].c = frame.Color{R: 150, G: 80, B: 255}
			blade[len(blade)-2].c = frame.Color{R: 90, G: 40, B: 220}
		}
		iris = append(iris, blade...)
	}
	p.foliage = append(p.foliage, riverFoliage{leaves: weeds, period: 240, near: onTheWater},
		riverFoliage{leaves: iris, period: 180, offset: 20, near: onTheNearBank})
}

func (p *willowPool) lightUp() {
	for y := range frame.Height {
		for x := range frame.Width {
			switch near := p.near[y*frame.Width+x]; {
			case near == onTheNearBank && y > poolSurface+2 && x < bankEdge(y):
				// The sun does not get into the earth
			case near == onTheNearBank && y > poolSurface+8:
				p.letSunOnto(x, y, frame.Color{R: 110, G: 190, B: 90}, 0.6, 2)
			case near == onTheNearBank, near == onTheFarBank:
				p.letSunOnto(x, y, poolSun, 0.55, 2)
			case near == amongTheFarTrunks, near == inTheHaze && x > 16:
				p.addShaft(x, y, scaled(poolSun, 36), 0.7)
			}
		}
	}
}

// settle gives the pool its animals, each with its hour.
func (p *willowPool) settle() {
	p.flyers = []flyer{
		{meander{x: 38, y: 46, reachX: 15, reachY: 3, period: 900, turnsX: 1, turnsY: 2}, perchSwims, 9, onTheWater},
		{meander{x: 36, y: 53, reachX: 14, reachY: 2, period: 1200, offset: 700, turnsX: 1, turnsY: 3},
			goldfishSwims, 8, onTheWater},
		{meander{x: 34, y: 50, reachX: 13, reachY: 5, period: 720, offset: 100, turnsX: 1, turnsY: 2}, frySwims,
			7, onTheWater},
		{meander{x: 40, y: 14, reachX: 26, reachY: 7, period: 600, turnsX: 1, turnsY: 2}, bluetitFlies, 4,
			onTheFarBank},
		{meander{x: 44, y: 11, reachX: 22, reachY: 6, period: 450, offset: 90, turnsX: 1, turnsY: 2},
			bluetitFlies, 5, onTheFarBank},
		{meander{x: 38, y: 27, reachX: 12, reachY: 3, period: 400, turnsX: 1, turnsY: 3}, dragonflyDarts, 2,
			inFront},
		{meander{x: 24, y: 22, reachX: 9, reachY: 5, period: 600, turnsX: 2, turnsY: 3}, butterflyFlaps, 6, inFront},
	}
	spray := frame.Color{R: 210, G: 245, B: 230}
	for _, one := range [...]riverLeap{
		{begins: 300, lasts: 34, fromX: 30, toX: 44, y: poolSurface, toY: poolSurface, height: 15},
		{begins: 1640, lasts: 32, fromX: 43, toX: 30, y: poolSurface, toY: poolSurface, height: 13},
		{begins: 3200, lasts: 36, fromX: 25, toX: 41, y: poolSurface, toY: poolSurface, height: 17},
	} {
		one.rising, one.level, one.falling, one.spray = troutRises, troutArches, troutDives, spray
		p.addLeap(one, 0.12)
	}

	p.walkers = []walker{
		// The rabbit hops from one bush to the other, and sits up between them
		{gait: rabbitHops, stride: 2, hop: 2, rest: rabbitSits, near: onTheFarBank, way: route{
			{step: 560, x: 24, y: 34}, {step: 620, x: 36, y: 34}, {step: 730, x: 36, y: 34},
			{step: 860, x: 58, y: 34}}},
		{gait: hedgehogTrundles, stride: 1, rest: hedgehogCurls, near: onTheFarBank, way: route{
			{step: 1880, x: 56, y: 34}, {step: 1990, x: 44, y: 34}, {step: 2060, x: 44, y: 34},
			{step: 2220, x: 24, y: 34}}},
		// The otter goes by under the water, turns up on its back and lets itself drift
		{gait: otterSwims, stride: 2, near: onTheWater, way: route{
			{step: 2420, x: 70, y: 52}, {step: 2560, x: 36, y: 50, arc: -5}, {step: 2600, x: 28, y: 40}}},
		{gait: otterFloats, stride: 3, rest: otterFloats[0], near: onTheNearBank, way: route{
			{step: 2600, x: 28, y: 37}, {step: 2680, x: 28, y: 37}, {step: 2980, x: 74, y: 37}}},
		{gait: duckPaddles, stride: 2, near: onTheNearBank, way: route{{step: 1080, x: 70, y: 36},
			{step: 1560, x: 10, y: 36}}},
		{gait: ducklingPaddles, stride: 2, near: onTheNearBank,
			way: route{{step: 1130, x: 70, y: 36}, {step: 1610, x: 10, y: 36}}},
		{gait: ducklingPaddles, stride: 2, near: onTheNearBank,
			way: route{{step: 1162, x: 70, y: 36}, {step: 1642, x: 10, y: 36}}},
		{gait: ducklingPaddles, stride: 2, near: onTheNearBank,
			way: route{{step: 1200, x: 70, y: 36}, {step: 1670, x: 10, y: 36}}},
		// The vole is always about
		{gait: voleScurries, stride: 1, rest: voleNibbles, near: onTheNearBank, way: route{
			{step: 0, x: 9, y: 47}, {step: 420, x: 9, y: 47}, {step: 450, x: 6, y: 47}, {step: 900, x: 6, y: 47},
			{step: 930, x: 9, y: 47}, {step: 1700, x: 9, y: 47}, {step: 1730, x: 6, y: 47},
			{step: 2500, x: 6, y: 47},
			{step: 2530, x: 9, y: 47}, {step: riverbankLoopSteps, x: 9, y: 47}}},
		{gait: umbleWalks, stride: 1, rest: umbleStands, near: inFront, way: route{
			{step: 1960, x: 52, y: 59}, {step: 2060, x: 47, y: 59}, {step: 2120, x: 47, y: 59},
			{step: 2220, x: 52, y: 59}}},
		{gait: pellRipples, stride: 1, rest: pellPeers, near: onTheWater, way: route{
			{step: 3300, x: 9, y: 57}, {step: 3350, x: 14, y: 57}, {step: 3440, x: 14, y: 57},
			{step: 3480, x: 9, y: 57}}},
	}
	random := dice(83)
	for nth := range 9 {
		// A willow leaf comes down, lies on the water and goes with it
		begins, x := 60+nth*370, 10+30*random.roll()
		p.drifters = append(p.drifters, riverDrifter{frame.Color{R: 220, G: 190, B: 20}, onTheNearBank, route{
			{step: begins, x: x, y: 8}, {step: begins + 220, x: x + 8, y: poolSurface - 1},
			{step: begins + 560, x: x + 20, y: poolSurface - 1}}})
	}
	for nth := range 14 {
		begins, x := 20+nth*250, 22+26*random.roll()
		p.drifters = append(p.drifters, riverDrifter{frame.Color{R: 90, G: 190, B: 170}, onTheWater, route{
			{step: begins, x: x, y: poolBed}, {step: begins + 100, x: x + 1, y: poolSurface}}})
	}
	for nth := range 4 {
		p.fireflies = append(p.fireflies, riverFirefly{meander{x: 4 + 14*random.roll(), y: 20 + 9*random.roll(),
			reachX: 3,
			reachY: 2, period: 360, offset: nth * 97, turnsX: 1, turnsY: 2}, frame.Color{R: 230, G: 255, B: 70},
			150, inFront})
	}
}

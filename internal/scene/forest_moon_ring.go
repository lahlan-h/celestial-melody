package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// moonRingLoopSteps is two minutes.
const moonRingLoopSteps = 3600

// moonRing is a clearing under the full moon with a fairy ring of great mushrooms in it. A fox and two rabbits
// cross the ring, and an owl the moon.
type moonRing struct {
	still       frame.Frame
	stars       []twinkling
	beam, mist  *veil
	patches     *veil
	owls        []flyingBird
	bats        []flyingBird
	behindRing  []animal
	nearHalf    *cutout
	left, right bush
	canopy      foliage
	lamps       []lamp
	grass       []grassBlade
	spores      []spore
	moths       []moth
	fireflies   []firefly
	eyes        watchingEyes
	thread      spiderThread
	kite        hiddenCreature
	thimble     hiddenCreature
}

// The far half of the ring is painted before whatever crosses it, and the near half after.
var (
	moonRingFar = []mushroom{
		{x: 16, foot: 45, width: 5, height: 3, stem: 2, kind: &roseCap, reach: 8, times: 24, begins: 0},
		{x: 23, foot: 42, width: 3, height: 2, stem: 2, kind: &tealCap, reach: 7, times: 24, begins: 940},
		{x: 30, foot: 41, width: 5, height: 3, stem: 2, kind: &violetCap, reach: 8, times: 24, begins: 860},
		{x: 38, foot: 42, width: 3, height: 2, stem: 2, kind: &amberCap, reach: 7, times: 24, begins: 780},
		{x: 45, foot: 44, width: 5, height: 3, stem: 2, kind: &blueCap, reach: 8, times: 24, begins: 700},
	}
	moonRingNear = []mushroom{
		{x: 51, foot: 51, width: 7, height: 4, stem: 4, kind: &roseCap, reach: 11, times: 24, begins: 600},
		{x: 43, foot: 58, width: 9, height: 5, stem: 5, kind: &tealCap, reach: 14, times: 24, begins: 480},
		{x: 30, foot: 61, width: 5, height: 4, stem: 3, kind: &amberCap, reach: 10, times: 24, begins: 360},
		{x: 36, foot: 62, width: 3, height: 2, stem: 2, kind: &amberCap, reach: 6, times: 24, begins: 400},
		{x: 18, foot: 60, width: 13, height: 7, stem: 6, kind: &violetCap, reach: 17, times: 24, begins: 240},
		{x: 8, foot: 52, width: 7, height: 4, stem: 4, kind: &blueCap, reach: 11, times: 24, begins: 100},
	}
)

func newMoonRing() forestBackground {
	made := &moonRing{}
	random := dice(4127)
	picture := &made.still

	paintNightSky(picture, frame.Color{B: 14}, frame.Color{G: 28, B: 62}, 36)
	moon := moonFace{x: 40, y: 13, radius: 8.2, dark: -1, color: frame.Color{R: 214, G: 198, B: 154},
		halo: frame.Color{R: 30, G: 50, B: 110}, haloReach: 21}
	moon.paint(picture)
	sky := *picture

	far, middle := frame.Color{G: 18, B: 34}, frame.Color{B: 12}
	for _, fir := range [...][3]int{{12, 17, 4}, {20, 22, 4}, {27, 19, 4}, {35, 27, 3}, {43, 26, 3},
		{50, 20, 4}, {57, 16, 5}} {
		paintConifer(picture, fir[0], fir[1], 39, float32(fir[2]), far)
	}
	for _, fir := range [...][3]int{{9, 24, 5}, {17, 28, 4}, {24, 30, 3}, {47, 29, 4}, {54, 25, 5}} {
		paintConifer(picture, fir[0], fir[1], 40, float32(fir[2]), middle)
	}
	made.stars = scatterTwinkling(&random, 46, 26, &sky, picture)
	horizon := func(x int) int { return 38 + (x-32)*(x-32)/500 }
	paintMoss(picture, &random, horizon, frame.Color{G: 17}, frame.Color{G: 38, B: 34})
	for index := range moonRingFar {
		moonRingFar[index].paint(picture)
	}

	beforeNear := *picture
	bark := trunkLook{body: frame.Color{R: 20, G: 12, B: 14}, bark: frame.Color{R: 46, G: 32, B: 34},
		rim: frame.Color{R: 90, G: 112, B: 150}}
	paintTrunk(picture, &random, 2, 50, 3.4, 5, 0, 1, bark)
	paintTrunk(picture, &random, 61, 53, 3, 4.4, 1, -1, bark)
	for index := range moonRingNear {
		moonRingNear[index].paint(picture)
	}
	made.nearHalf = nearerThan(&beforeNear, picture)

	for _, group := range [][]mushroom{moonRingFar, moonRingNear} {
		for index := range group {
			made.lamps = append(made.lamps, group[index].lampOver(picture))
		}
	}
	made.spores = sporesOf(&random, moonRingNear, 2)

	made.beam = newVeil(frame.Color{R: 90, G: 130, B: 190}, 96, 3, func(x, y int) float32 {
		across := float32(x) - (40 - 0.42*float32(y-13))
		width := 5 + 0.22*float32(y-13)
		if y < 22 || y > 54 {
			return 0
		}
		return 74 * (1 - across*across/(width*width)) * min(1, float32(y-20)/8, float32(56-y)/8)
	}, asShafts(-0.42))
	made.mist = newVeil(frame.Color{R: 30, G: 84, B: 130}, 100, 3, func(x, y int) float32 {
		return 126 - 22*float32(max(y-37, 37-y))
	}, asMist)
	made.patches = newVeil(frame.Color{R: 120, G: 170, B: 190}, 138, 5, func(x, y int) float32 {
		if y > 41 {
			outX, outY := float32(x-32)/27, float32(y-51)/11
			return 130 * (1 - outX*outX - outY*outY)
		}
		if (x > 2 && x < 7 || x > 56 && x < 61) && y > 9 {
			return 72
		}
		return 0
	}, asPatches)

	leafDark, leafLit := frame.Color{G: 20, B: 12}, frame.Color{R: 40, G: 104, B: 76}
	made.left.clump(&random, 9, 43, 6.5, 4.5, 48, 1, 0.8, leafDark, leafLit)
	made.left.rustling = []span{{430, 560}, {1130, 1215}, {2440, 2570}}
	made.right.clump(&random, 55, 44, 6, 5, 49, 1, -0.8, leafDark, leafLit)
	made.right.begins = 300
	made.right.rustling = []span{{880, 985}, {1880, 2010}, {3150, 3230}}
	for _, bough := range [...][4]float32{{3, 2, 11, 4}, {12, 1, 7, 3}, {61, 3, 9, 5}, {52, 0, 7, 2.6},
		{0, 9, 5, 5}} {
		made.canopy.clump(&random, bough[0], bough[1], bough[2], bough[3], -3, 1.6, 0, leafDark,
			frame.Color{R: 22, G: 74, B: 62})
	}
	for index := range 26 {
		made.grass = append(made.grass, grassBlade{x: int(random.roll() * 64), foot: 63, height: 2 + index%4,
			color: frame.Color{R: 16, G: 88, B: 44}})
	}

	foxInks := map[byte]frame.Color{'o': {R: 214, G: 84, B: 14}, 'd': {R: 118, G: 40, B: 8},
		'w': {R: 240, G: 206, B: 168},
		'e': {R: 255, G: 240, B: 120}, 'k': {R: 30, G: 14, B: 0}}
	fox := newPoses(foxInks, false, foxPictures...)
	rabbitInks := map[byte]frame.Color{'g': {R: 172, G: 150, B: 130}, 'e': {R: 24, G: 12, B: 0},
		'w': {R: 240, G: 236, B: 228},
		'p': {R: 200, G: 120, B: 120}}
	rabbit := newPoses(rabbitInks, true, rabbitPictures...)
	hops := func(begins int) animal {
		return animal{moving: rabbit[1:], resting: rabbit[0], stride: 3, hop: 2.4, way: journey{{begins, 58, 50},
			{begins + 90, 43, 50}, {begins + 230, 43, 50}, {begins + 320, 28, 49}, {begins + 390, 28, 49},
			{begins + 510, 6, 48}}}
	}
	made.behindRing = []animal{
		{moving: fox[1:], resting: fox[0], stride: 3, way: journey{{500, 5, 49}, {640, 30, 50}, {790, 30, 50},
			{970, 62, 49}}},
		hops(1950),
		hops(2040),
	}
	made.owls = []flyingBird{
		newOwl(false, journey{{1290, -7, 24}, {1420, 34, 14}, {1510, 72, 8}}),
		newOwl(true, journey{{2780, 71, 27}, {2990, -8, 20}}),
	}
	made.bats = []flyingBird{
		newBat(journey{{180, 66, 6}, {250, 40, 14}, {320, 20, 7}, {370, -4, 12}}),
		newBat(journey{{205, 67, 11}, {270, 44, 8}, {345, 18, 13}, {390, -4, 6}}),
	}

	made.moths = []moth{{x: 18, y: 45, reach: 8, times: 17, begins: 0},
		{x: 43, y: 47, reach: 6, times: 23, begins: 500},
		{x: 19, y: 44, reach: 5, times: 29, begins: 700}}
	made.fireflies = scatterFireflies(&random, 11, 6, 28, 52, 26)
	made.eyes = watchingEyes{x: 59, y: 33, apart: 3, color: frame.Color{R: 255, G: 170, B: 20},
		open: []span{{60, 420}, {1500, 1790}, {2620, 2760}}}
	made.thread = spiderThread{x: 13, top: 4, length: 12, times: 5}

	// The sailkin, a kite of thin skin that rides the air under the moon with a beaded tail
	made.kite = hiddenCreature{x: 30, y: 21, climbs: 3, swims: 13, seen: []span{{1040, 1200}, {3340, 3500}},
		picture: newStamp(map[byte]frame.Color{'s': {R: 150, G: 90, B: 190}, 'h': {R: 255, G: 190, B: 120},
			't': {R: 90, G: 60, B: 130}},
			"...s.",
			"..shs",
			".t.s.",
			"t....")}
	// The thimblet, which wears its tail curled over its head with a lit bead on the end
	made.thimble = hiddenCreature{x: 23, y: 58, climbs: 5, seen: []span{{1560, 1740}, {3000, 3140}},
		picture: newStamp(map[byte]frame.Color{'b': {R: 40, G: 130, B: 120}, 'e': {R: 255, G: 255, B: 220},
			't': {R: 24, G: 84, B: 90},
			'l': {R: 255, G: 210, B: 70}},
			".tt.",
			"l..t",
			".bbt",
			"ebeb",
			".bbb")}
	return made
}

func (r *moonRing) draw(f *frame.Frame, step int) {
	now := moonlitMoment{step, moonRingLoopSteps}
	sway := now.sway(0)

	layGround(f, &r.still)
	drawTwinkling(f, r.stars, now)
	r.kite.draw(f, step)
	for index := range r.bats {
		r.bats[index].draw(f, step)
	}
	for index := range r.owls {
		r.owls[index].draw(f, step)
	}
	r.mist.draw(f, cloudColumns*now.share(1, 0))
	r.beam.draw(f, 2*sway+cloudColumns*now.share(1, 0))
	for index := range r.behindRing {
		r.behindRing[index].draw(f, step)
	}
	r.thimble.draw(f, step)
	r.left.draw(f, now)
	r.right.draw(f, now)
	r.nearHalf.draw(f)
	r.patches.draw(f, 4*sway)
	for index := range r.lamps {
		r.lamps[index].draw(f, now)
	}
	drawGrass(f, r.grass, now)
	r.eyes.draw(f, step)
	r.canopy.draw(f, sway, 0, step)
	r.thread.draw(f, now)
	drawSpores(f, r.spores, now)
	drawMoths(f, r.moths, now)
	drawFireflies(f, r.fireflies, now)
	putOutTheFaintest(f)
}

// foxPictures is a fox standing, and then its three steps.
var foxPictures = [][]string{
	{
		"..........o.o..",
		"..........ooo..",
		"oo........oeoo.",
		"woo.oooooooowwk",
		".wooooooooooww.",
		"..ooooooooow...",
		"...ddoooodww...",
		"...d.d..d.d....",
		"...d.d..d.d....",
	},
	{
		"..........o.o..",
		"..........ooo..",
		"oo........oeoo.",
		"woo.oooooooowwk",
		".wooooooooooww.",
		"..ooooooooow...",
		"...ddoooodww...",
		"...dd.d.d.d....",
		"...d..dd...d...",
	},
	{
		"..........o.o..",
		"..........ooo..",
		"oo........oeoo.",
		"woo.oooooooowwk",
		".wooooooooooww.",
		"..ooooooooow...",
		"...ddoooodww...",
		"...ddd..dd.....",
		"....dd...dd....",
	},
	{
		"..........o.o..",
		"..........ooo..",
		"oo........oeoo.",
		"woo.oooooooowwk",
		".wooooooooooww.",
		"..ooooooooow...",
		"...ddoooodww...",
		"..d.dd..dd.....",
		"..d..d...d.d...",
	},
}

// rabbitPictures is a rabbit sitting, and then in the air and landing.
var rabbitPictures = [][]string{
	{
		"....g.g.",
		"....g.p.",
		"....ggg.",
		"..ggggeg",
		".gggggg.",
		"wggggg..",
		".gg..gg.",
	},
	{
		"........",
		"...gg...",
		"....ggg.",
		"..ggggeg",
		"wggggggg",
		"gg....g.",
		"g.......",
	},
	{
		"........",
		"...gg...",
		"....ggg.",
		"..ggggeg",
		".gggggg.",
		"wgg..gg.",
		"..gg.g..",
	},
}

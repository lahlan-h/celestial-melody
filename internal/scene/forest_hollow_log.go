package scene

import (
	"slices"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// hollowLogLoopSteps is a minute and a half.
const hollowLogLoopSteps = 2700

// hollowLog is an autumn night close to the ground: a great fallen log, hollow at one end, that mushrooms have
// taken for their own. A marten runs along it, a hedgehog passes before it, and something lives inside.
type hollowLog struct {
	still          frame.Frame
	stars          []twinkling
	beam, mist     *veil
	patches        *veil
	owls           []flyingBird
	marten         animal
	hedgehog       animal
	eyes           watchingEyes
	nibbin, puffle hiddenCreature
	log, greatOnes *cutout
	behindLog      bush
	fernsBefore    [2]bush
	canopy         foliage
	lamps          []lamp
	grass          []grassBlade
	spores         []spore
	moths          []moth
	fireflies      []firefly
	falling        []fallingLeaf
	thread         spiderThread
}

// The log lies across the picture, with its open end to the left.
const (
	logLeft, logTop, logFoot = 13, 34, 52
	logHollowX, logHollowY   = 13, 43
)

var hollowLogMushrooms = []mushroom{
	// A family of small blue ones on the back of the log, which pulse one after another
	{x: 21, foot: 34, width: 3, height: 2, stem: 2, kind: &blueCap, reach: 7, times: 18, begins: 0},
	{x: 25, foot: 34, width: 5, height: 3, stem: 4, kind: &blueCap, reach: 10, times: 18, begins: 900},
	{x: 30, foot: 34, width: 3, height: 2, stem: 3, kind: &blueCap, reach: 7, times: 18, begins: 780},
	{x: 45, foot: 34, width: 3, height: 2, stem: 2, kind: &tealCap, reach: 7, times: 15, begins: 300},
	{x: 49, foot: 34, width: 5, height: 3, stem: 3, kind: &tealCap, reach: 10, times: 15, begins: 180},
}

// hollowLogGreatOnes stand on the ground before the log, nearer than whatever passes it.
var hollowLogGreatOnes = []mushroom{
	{x: 54, foot: 61, width: 13, height: 7, stem: 7, kind: &roseCap, reach: 16, times: 10, begins: 500},
	{x: 43, foot: 62, width: 7, height: 4, stem: 4, kind: &roseCap, reach: 10, times: 10, begins: 380},
	{x: 6, foot: 61, width: 7, height: 5, stem: 5, kind: &violetCap, reach: 13, times: 12, begins: 0},
	{x: 13, foot: 62, width: 3, height: 2, stem: 2, kind: &violetCap, reach: 6, times: 12, begins: 900},
}

var logBrackets = [...]bracketFungus{{26, 40, 7, 0}, {30, 43, 9, 120}, {27, 46, 6, 240}, {38, 39, 5, 420},
	{41, 42, 6, 540}}

// fallingLeaf comes down from the canopy, swinging from side to side.
type fallingLeaf struct {
	x, foot, times, begins int
	color                  frame.Color
}

func newHollowLog() forestBackground {
	made := &hollowLog{}
	random := dice(90210)
	picture := &made.still

	paintNightSky(picture, frame.Color{B: 14}, frame.Color{G: 30, B: 46}, 34)
	moon := moonFace{x: 17, y: 11, radius: 6.6, dark: 0.45, color: frame.Color{R: 255, G: 236, B: 184},
		halo: frame.Color{R: 34, G: 56, B: 84}, haloReach: 19}
	moon.paint(picture)
	sky := *picture

	// The wood goes back in rows, each darker and nearer than the one behind it
	far := trunkLook{body: frame.Color{G: 20, B: 32}, bark: frame.Color{G: 22, B: 36},
		rim: frame.Color{G: 34, B: 52}}
	for _, x := range [...]int{9, 26, 32, 41, 47, 58} {
		paintTrunk(picture, &random, x, 36, 0.6, 1, 1, -1, far)
	}
	middle := trunkLook{body: frame.Color{B: 12}, bark: frame.Color{R: 14, G: 14, B: 24},
		rim: frame.Color{R: 48, G: 76, B: 104}}
	paintTrunk(picture, &random, 37, 36, 1.8, 2.6, -2, -1, middle)
	paintTrunk(picture, &random, 53, 36, 2.6, 3.4, 2, -1, middle)
	paintTrunk(picture, &random, 1, 48, 3, 4, 0, 1, middle)
	made.stars = scatterTwinkling(&random, 40, 28, &sky, picture)

	beforeLog := *picture
	paintMoss(picture, &random, func(x int) int {
		// The ground rises a little behind the open end
		if x < logLeft {
			return 47
		}
		return 50
	}, frame.Color{R: 14, G: 16}, frame.Color{R: 30, G: 34, B: 14})
	for range 60 {
		// Fallen leaves
		x, y := int(random.roll()*frame.Width), 53+int(random.roll()*11)
		picture.Set(x, y, mixed(frame.Color{R: 60, G: 18}, frame.Color{R: 104, G: 58, B: 12}, random.roll()))
	}
	paintLog(picture, &random)
	for index := range hollowLogMushrooms {
		hollowLogMushrooms[index].paint(picture)
	}
	for _, one := range logBrackets {
		one.paint(picture)
	}
	made.log = nearerThan(&beforeLog, picture)
	beforeGreatOnes := *picture
	for index := range hollowLogGreatOnes {
		hollowLogGreatOnes[index].paint(picture)
	}
	made.greatOnes = nearerThan(&beforeGreatOnes, picture)

	everyMushroom := slices.Concat(hollowLogMushrooms, hollowLogGreatOnes)
	for index := range everyMushroom {
		made.lamps = append(made.lamps, everyMushroom[index].lampOver(picture))
	}
	for _, one := range logBrackets {
		made.lamps = append(made.lamps, one.lampOver(picture, 9))
	}
	made.spores = sporesOf(&random, everyMushroom, 2)

	made.beam = newVeil(frame.Color{R: 110, G: 150, B: 170}, 90, 3, func(x, y int) float32 {
		across := float32(x) - (20 + 0.75*float32(y-11))
		width := 5 + 0.2*float32(y-11)
		if y < 17 || y > 50 {
			return 0
		}
		return 84 * (1 - across*across/(width*width)) * min(1, float32(y-15)/8, float32(52-y)/10)
	}, asShafts(0.75))
	made.mist = newVeil(frame.Color{G: 80, B: 110}, 104, 3, func(x, y int) float32 {
		return 130 - 20*float32(max(y-29, 29-y))
	}, asMist)
	made.patches = newVeil(frame.Color{R: 150, G: 170, B: 150}, 140, 5, func(x, y int) float32 {
		if y >= logTop && y < logTop+6 && x > logLeft+3 {
			return 110
		}
		if y > logFoot && x > 13 && x < 50 {
			return 78
		}
		return 0
	}, asPatches)

	fernDark, fernLit := frame.Color{R: 14, G: 22}, frame.Color{R: 96, G: 92, B: 20}
	made.behindLog.clump(&random, 59, 31, 6, 5, 36, 1.1, -0.8, frame.Color{G: 20, B: 12},
		frame.Color{R: 44, G: 92, B: 50})
	made.behindLog.rustling = []span{{360, 490}, {1840, 1910}}
	made.fernsBefore[0].clump(&random, 1, 56, 5, 5, 61, 1, 0.8, fernDark, fernLit)
	made.fernsBefore[0].begins = 500
	made.fernsBefore[0].rustling = []span{{990, 1120}, {2100, 2160}}
	made.fernsBefore[1].clump(&random, 63, 56, 4.5, 6, 62, 1, -0.8, fernDark, fernLit)
	made.fernsBefore[1].begins = 200
	made.fernsBefore[1].rustling = []span{{1660, 1760}}
	autumnDark, autumnLit := frame.Color{R: 40, G: 14}, frame.Color{R: 142, G: 62, B: 10}
	for _, bough := range [...][4]float32{{38, 0, 9, 4}, {54, 1, 12, 5}, {62, 7, 5, 5}, {0, 1, 7, 4}} {
		made.canopy.clump(&random, bough[0], bough[1], bough[2], bough[3], -3, 1.6, -0.3, autumnDark, autumnLit)
	}
	for index := range 18 {
		made.grass = append(made.grass, grassBlade{x: 14 + int(random.roll()*34), foot: 63, height: 2 + index%3,
			color: frame.Color{R: 62, G: 78, B: 14}})
	}
	leafColors := [...]frame.Color{{R: 220, G: 84, B: 8}, {R: 196, G: 40, B: 12}, {R: 232, G: 150, B: 20}}
	for index := range 7 {
		made.falling = append(made.falling, fallingLeaf{x: 24 + int(random.roll()*36), foot: 52 + index%3*4,
			times: 4 + index%3, begins: int(random.roll() * wholeTurn), color: leafColors[index%len(leafColors)]})
	}

	martenInks := map[byte]frame.Color{'b': {R: 150, G: 82, B: 40}, 'd': {R: 84, G: 40, B: 20},
		'c': {R: 255, G: 206, B: 120},
		'e': {R: 255, G: 255, B: 200}, 'n': {R: 30, G: 14, B: 12}}
	marten := newPoses(martenInks, true, martenPictures...)
	made.marten = animal{moving: marten[1:], resting: marten[0], stride: 3, way: journey{
		{430, 60, 33}, {560, 38, 33}, {700, 38, 33}, {760, 28, 33}, {800, 28, 33}, {880, 14, 33}, {930, 6, 40},
		{960, -8, 44}}}
	hedgehogInks := map[byte]frame.Color{'s': {R: 92, G: 62, B: 44}, 'S': {R: 158, G: 116, B: 84},
		'f': {R: 255, G: 204, B: 140},
		'n': {R: 24, G: 12, B: 12}, 'k': {R: 120, G: 80, B: 56}}
	hedgehog := newPoses(hedgehogInks, false, hedgehogPictures...)
	made.hedgehog = animal{moving: hedgehog[1:], resting: hedgehog[0], stride: 2, way: journey{
		{1050, 0, 58}, {1230, 20, 59}, {1350, 20, 59}, {1520, 36, 58}, {1580, 36, 58}, {1740, 66, 57}}}
	made.owls = []flyingBird{
		newOwl(true, journey{{1960, 71, 14}, {2180, 24, 20}, {2290, -8, 13}}),
		newOwl(false, journey{{60, -7, 25}, {250, 71, 18}}),
	}

	made.eyes = watchingEyes{x: 11, y: 42, apart: 3, color: frame.Color{R: 255, G: 196, B: 40},
		open: []span{{20, 330}, {1180, 1480}, {2380, 2640}}}
	made.thread = spiderThread{x: 47, top: 5, length: 13, times: 4}
	made.moths = []moth{{x: 54, y: 48, reach: 8, times: 14, begins: 0},
		{x: 26, y: 29, reach: 6, times: 17, begins: 400},
		{x: 53, y: 49, reach: 5, times: 22, begins: 800}}
	made.fireflies = scatterFireflies(&random, 8, 14, 20, 46, 34)

	// The nibbin, all neck, which rises behind the log like a question mark and thinks better of it
	made.nibbin = hiddenCreature{x: 36, y: 34, climbs: 6, seen: []span{{1300, 1450}, {2420, 2560}},
		picture: newStamp(map[byte]frame.Color{'m': {R: 80, G: 190, B: 140}, 'c': {R: 255, G: 110, B: 90},
			'e': {R: 255, G: 240, B: 140}},
			"c..c",
			"mmmm",
			"emmm",
			"..mm",
			".mm.",
			".mm.")}
	// The puffle, a round thing of violet down that sleeps under the great rose cap and wakes with a yawn
	made.puffle = hiddenCreature{x: 58, y: 61, climbs: 2, seen: []span{{640, 800}, {2230, 2350}},
		picture: newStamp(map[byte]frame.Color{'v': {R: 122, G: 86, B: 190}, 'l': {R: 200, G: 170, B: 255},
			'e': {R: 255, G: 240, B: 170}},
			".lv.",
			"evev",
			"vvvv")}
	return made
}

// paintLog draws the log: bark lit along its back, moss hanging over it, and the open end with its rings.
func paintLog(f *frame.Frame, random *dice) {
	back, belly := frame.Color{R: 80, G: 54, B: 38}, frame.Color{R: 24, G: 14, B: 12}
	for x := logLeft; x < frame.Width; x++ {
		top := logTop + int(0.8+0.8*sinTurn(x*37))
		for y := top; y <= logFoot; y++ {
			down := float32(y-logTop) / float32(logFoot-logTop)
			color := mixed(back, belly, clampUnit(down*1.25))
			// Furrows run along it
			if (y*3+(x+y*11)/9)%4 == 0 {
				color = scaled(color, 130)
			}
			f.Set(x, y, color)
		}
		for hanging := range 1 + int(4*random.roll()*random.roll()+0.8*(1+sinTurn(x*61))) {
			f.Set(x, top+hanging, mixed(frame.Color{R: 40, G: 122, B: 44}, frame.Color{G: 44, B: 20},
				float32(hanging)/4))
		}
	}
	const halfWidth, halfHeight = 7.4, 9.4
	for y := logTop - 1; y <= logFoot+1; y++ {
		for x := logLeft - 8; x <= logLeft+8; x++ {
			outX, outY := float32(x-logHollowX)/halfWidth, float32(y-logHollowY)/halfHeight
			switch out := squareRoot(outX*outX + outY*outY); {
			case out < 0.66:
				f.Set(x, y, frame.Color{})
			case out < 0.78:
				f.Set(x, y, frame.Color{R: 70, G: 40, B: 22})
			case out < 0.9:
				f.Set(x, y, frame.Color{R: 128, G: 88, B: 52})
			case out < 1.02:
				f.Set(x, y, mixed(frame.Color{R: 60, G: 40, B: 28}, frame.Color{R: 140, G: 130, B: 116},
					clampUnit(-outY)))
			}
		}
	}
}

func (l *hollowLog) draw(f *frame.Frame, step int) {
	now := moonlitMoment{step, hollowLogLoopSteps}
	sway := now.sway(0)

	layGround(f, &l.still)
	drawTwinkling(f, l.stars, now)
	for index := range l.owls {
		l.owls[index].draw(f, step)
	}
	l.mist.draw(f, cloudColumns*now.share(1, 0))
	l.behindLog.draw(f, now)
	l.nibbin.draw(f, step)
	l.log.draw(f)
	l.marten.draw(f, step)
	l.eyes.draw(f, step)
	l.beam.draw(f, 2*sway+cloudColumns*now.share(1, 0))
	l.patches.draw(f, 4*sway)
	l.hedgehog.draw(f, step)
	for index := range l.fernsBefore {
		l.fernsBefore[index].draw(f, now)
	}
	l.puffle.draw(f, step)
	l.greatOnes.draw(f)
	for index := range l.lamps {
		l.lamps[index].draw(f, now)
	}
	drawGrass(f, l.grass, now)
	l.canopy.draw(f, sway, 0, step)
	l.thread.draw(f, now)
	drawFallingLeaves(f, l.falling, now)
	drawSpores(f, l.spores, now)
	drawMoths(f, l.moths, now)
	drawFireflies(f, l.fireflies, now)
	putOutTheFaintest(f)
}

// drawFallingLeaves lets each leaf fall, and lie for a little while before it fades and the next one falls.
func drawFallingLeaves(f *frame.Frame, leaves []fallingLeaf, now moonlitMoment) {
	const fallShare = 0.8
	for index := range leaves {
		one := &leaves[index]
		gone := now.share(one.times, one.begins)
		fallen := min(1, gone/fallShare)
		swing := sinTurn(int(fallen * 4 * wholeTurn))
		level := 256 * min(1, gone*12, (1-gone)*12)
		glowAt(f, float32(one.x)+4*swing, 5+float32(one.foot-5)*fallen-0.8*swing*swing, one.color, level)
	}
}

// martenPictures is a marten standing, and then stretched and gathered as it bounds.
var martenPictures = [][]string{
	{
		"...........b.b..",
		"dd.........bbb..",
		"ddd........bebn.",
		".ddd.bbbbbbbcc..",
		"..dbbbbbbbbcc...",
		"...bbbbbbbbb....",
		"...b.b....b.b...",
	},
	{
		"...........b.b..",
		"dd.........bbb..",
		"ddd........bebn.",
		".ddd.bbbbbbbcc..",
		"..dbbbbbbbbcc...",
		"...bbbbbbbbb....",
		"..b.b......b.b..",
	},
	{
		"............b.b.",
		"......bbb...bbb.",
		"dddd.bbbbbb.bebn",
		".dddbbbbbbbbcc..",
		"...bbbb..bbbb...",
		".....bb.bb......",
		"......bb........",
	},
}

// hedgehogPictures is a hedgehog standing, and then its two steps.
var hedgehogPictures = [][]string{
	{
		"...SsS....",
		".SsSsSsS..",
		"sSssSssSf.",
		"SssSssSfnf",
		"ssssssffff",
		".k..k..k..",
	},
	{
		"...SsS....",
		".SsSsSsS..",
		"sSssSssSf.",
		"SssSssSfnf",
		"ssssssffff",
		".k..k..k..",
	},
	{
		"...SsS....",
		".SsSsSsS..",
		"sSssSssSf.",
		"SssSssSfnf",
		"ssssssffff",
		"..k.k.k...",
	},
}

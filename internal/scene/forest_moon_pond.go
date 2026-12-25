package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// moonPondLoopSteps is two and a half minutes.
const moonPondLoopSteps = 4500

// moonPond is a summer night at still water under a willow. The far bank, the moon and whatever passes them
// stand on their heads in it, and fish leap through the moon.
type moonPond struct {
	still                frame.Frame
	stars                []twinkling
	owls                 []flyingBird
	bat                  flyingBird
	onFarBank            []animal
	farBushes            [2]bush
	farMushrooms, nearer *cutout
	farLamps, nearLamps  []lamp
	mist, glitter        *veil
	patches              *veil
	willow               []willowStrand
	canopy               foliage
	reeds                []grassBlade
	spores               []spore
	moths                []moth
	farFlies, nearFlies  []firefly
	lumewink, mossel     hiddenCreature
}

// pondShore is the last row of the far bank; the water begins under it.
const pondShore = 36

var (
	moonPondFar = []mushroom{
		{x: 23, foot: 36, width: 3, height: 2, stem: 1, kind: &tealCap, reach: 7, times: 25, begins: 0},
		{x: 45, foot: 36, width: 5, height: 3, stem: 2, kind: &violetCap, reach: 9, times: 20, begins: 300},
		{x: 49, foot: 36, width: 3, height: 2, stem: 1, kind: &violetCap, reach: 7, times: 20, begins: 200},
		{x: 55, foot: 36, width: 5, height: 3, stem: 2, kind: &roseCap, reach: 9, times: 18, begins: 700},
	}
	moonPondNear = []mushroom{
		{x: 55, foot: 60, width: 13, height: 6, stem: 6, kind: &tealCap, reach: 17, times: 18, begins: 0},
		{x: 45, foot: 62, width: 7, height: 4, stem: 3, kind: &blueCap, reach: 11, times: 18, begins: 860},
		{x: 62, foot: 62, width: 5, height: 4, stem: 3, kind: &violetCap, reach: 9, times: 18, begins: 700},
		{x: 13, foot: 61, width: 7, height: 4, stem: 4, kind: &amberCap, reach: 12, times: 15, begins: 400},
		{x: 18, foot: 62, width: 3, height: 2, stem: 2, kind: &amberCap, reach: 6, times: 15, begins: 280},
	}
	// The shelves on the willow climb in a crooked line, and their pulse climbs with them
	willowShelves = [...]bracketFungus{{6, 47, 7, 0}, {6, 39, 4, 900}, {4, 34, 6, 740}, {2, 21, 5, 560}}
)

func newMoonPond() forestBackground {
	made := &moonPond{}
	random := dice(31337)
	picture := &made.still

	paintNightSky(picture, frame.Color{B: 14}, frame.Color{R: 16, G: 36, B: 78}, 34)
	moon := moonFace{x: 32, y: 13, radius: 7.2, dark: -0.68, color: frame.Color{R: 232, G: 180, B: 94},
		halo: frame.Color{R: 74, G: 48, B: 66}, haloReach: 22}
	moon.paint(picture)
	sky := *picture

	far, middle := frame.Color{G: 22, B: 46}, frame.Color{B: 14}
	for _, crown := range [...][4]int{{16, 25, 8, 9}, {29, 30, 7, 6}, {42, 26, 7, 9}, {53, 21, 8, 13},
		{62, 24, 6, 12}} {
		paintCrown(picture, crown[0], crown[1], crown[2], crown[3], far)
	}
	for _, fir := range [...][3]int{{12, 20, 5}, {21, 27, 4}, {38, 28, 3}, {48, 22, 5}, {59, 17, 6}} {
		paintConifer(picture, fir[0], fir[1], pondShore, float32(fir[2]), middle)
	}
	made.stars = scatterTwinkling(&random, 42, 26, &sky, picture)
	for x := range frame.Width {
		top := 33 + int(1.2+sinTurn(x*42))
		picture.FillRect(x, top, 1, pondShore+1-top, frame.Color{G: 42, B: 28})
		picture.Set(x, pondShore, frame.Color{R: 12, G: 26, B: 24})
	}
	picture.FillRect(0, pondShore+1, frame.Width, frame.Height-pondShore-1, frame.Color{G: 18, B: 34})

	beforeFarMushrooms := *picture
	for index := range moonPondFar {
		moonPondFar[index].paint(picture)
	}
	made.farMushrooms = nearerThan(&beforeFarMushrooms, picture)
	for index := range moonPondFar {
		made.farLamps = append(made.farLamps, moonPondFar[index].lampOver(picture))
	}

	beforeNearer := *picture
	paintNearBank(picture, &random)
	paintTrunk(picture, &random, 3, 59, 3.4, 5, 1, 1, trunkLook{body: frame.Color{R: 18, G: 14, B: 12},
		bark: frame.Color{R: 44, G: 36, B: 28}, rim: frame.Color{R: 110, G: 98, B: 80}})
	for _, shelf := range willowShelves {
		shelf.paint(picture)
	}
	for _, pad := range [...][3]int{{24, 59, 5}, {40, 47, 4}, {22, 46, 3}, {50, 44, 3}} {
		paintLilyPad(picture, pad[0], pad[1], pad[2])
	}
	newStamp(map[byte]frame.Color{'p': {R: 220, G: 90, B: 150}, 'l': {R: 255, G: 190, B: 210},
		'y': {R: 255, G: 220, B: 90}},
		".l.", "pyp").draw(picture, 38, 45)
	newStamp(map[byte]frame.Color{'g': {R: 70, G: 170, B: 40}, 'd': {R: 30, G: 96, B: 30},
		'e': {R: 255, G: 220, B: 80}},
		"..e.", "dggg", "ddgd").draw(picture, 23, 56)
	for index := range moonPondNear {
		moonPondNear[index].paint(picture)
	}
	made.nearer = nearerThan(&beforeNearer, picture)
	for index := range moonPondNear {
		made.nearLamps = append(made.nearLamps, moonPondNear[index].lampOver(picture))
	}
	for _, one := range willowShelves {
		made.nearLamps = append(made.nearLamps, one.lampOver(picture, 15))
	}
	made.spores = sporesOf(&random, moonPondNear, 2)

	made.mist = newVeil(frame.Color{R: 40, G: 84, B: 130}, 100, 3, func(x, y int) float32 {
		return 130 - 24*float32(max(y-32, 32-y))
	}, asMist)
	made.glitter = newVeil(frame.Color{R: 255, G: 190, B: 100}, 140, 6, func(x, y int) float32 {
		away := float32(max(x-32, 32-x))
		if y <= pondShore {
			return 0
		}
		return 90 * (1 - away/(4+0.4*float32(y-pondShore)))
	}, func(x, y int) (u, v float32) { return float32(x) * 1.1, float32(y) * 5.3 })
	made.patches = newVeil(frame.Color{R: 170, G: 160, B: 110}, 138, 5, func(x, y int) float32 {
		switch {
		case x > 2 && x < 9 && y > 12:
			return 80
		case beforeNearer.At(x, y) != picture.At(x, y) && y > 52:
			return 80
		case y > 31 && y < pondShore:
			return 90
		}
		return 0
	}, asPatches)

	leafDark, leafLit := frame.Color{G: 22, B: 14}, frame.Color{R: 52, G: 100, B: 60}
	made.farBushes[0].clump(&random, 14, 32, 5, 4, 36, 1, 0.8, leafDark, leafLit)
	made.farBushes[0].rustling = []span{{2580, 2720}, {1590, 1650}}
	made.farBushes[1].clump(&random, 60, 31, 5, 5, 36, 1, -0.8, leafDark, leafLit)
	made.farBushes[1].begins = 400
	made.farBushes[1].rustling = []span{{560, 700}, {3030, 3110}}
	willowDark, willowLit := frame.Color{R: 14, G: 40, B: 14}, frame.Color{R: 84, G: 124, B: 50}
	for _, bough := range [...][4]float32{{5, 1, 12, 5}, {17, 0, 7, 3}, {60, 1, 8, 4}} {
		made.canopy.clump(&random, bough[0], bough[1], bough[2], bough[3], -3, 1.4, 0.3, willowDark, willowLit)
	}
	for index, strand := range [...][3]int{{10, 3, 19}, {13, 3, 26}, {16, 2, 14}, {19, 2, 21}, {22, 1, 11},
		{54, 3, 9},
		{57, 4, 15}, {60, 4, 22}, {63, 4, 13}} {
		made.willow = append(made.willow, willowStrand{x: strand[0], top: strand[1], length: strand[2],
			begins: index * 45})
	}
	for index, x := range [...]int{37, 38, 40, 41, 49, 50, 21, 23} {
		made.reeds = append(made.reeds, grassBlade{x: x, foot: 63, height: 5 + index*5%7,
			color: frame.Color{R: 40, G: 108, B: 48}})
	}

	deerInks := map[byte]frame.Color{'b': {R: 150, G: 88, B: 44}, 'd': {R: 86, G: 46, B: 24},
		'm': {R: 226, G: 172, B: 108},
		'a': {R: 232, G: 212, B: 170}, 'w': {R: 255, G: 246, B: 228}, 'e': {R: 24, G: 12},
		'k': {R: 30, G: 18, B: 14}}
	deer := newPoses(deerInks, true, deerPictures...)
	badgerInks := map[byte]frame.Color{'g': {R: 130, G: 132, B: 146}, 'd': {R: 46, G: 44, B: 56},
		'w': {R: 244, G: 240, B: 232},
		'k': {R: 16, G: 14, B: 18}}
	badger := newPoses(badgerInks, false, badgerPictures...)
	made.onFarBank = []animal{
		{moving: deer, resting: deer[1], stride: 3, way: journey{{640, 66, 35}, {920, 34, 35}, {1300, 34, 35},
			{1620, 4, 35}}},
		{moving: badger[1:], resting: badger[0], stride: 2, way: journey{{2650, 9, 35}, {2830, 33, 35},
			{2920, 33, 35}, {3160, 66, 35}}},
	}
	made.owls = []flyingBird{
		newOwl(false, journey{{1890, -7, 22}, {2060, 30, 24}, {2230, 71, 12}}),
		newOwl(true, journey{{3700, 71, 8}, {3960, 14, 25}, {4040, -8, 26}}),
	}
	made.bat = newBat(journey{{330, 67, 8}, {410, 40, 16}, {470, 28, 9}, {560, -4, 18}})
	made.moths = []moth{{x: 55, y: 46, reach: 8, times: 22, begins: 0},
		{x: 54, y: 47, reach: 5, times: 31, begins: 500},
		{x: 13, y: 52, reach: 6, times: 26, begins: 300}}
	made.farFlies = scatterFireflies(&random, 7, 12, 22, 46, 10)
	made.nearFlies = scatterFireflies(&random, 5, 8, 38, 48, 18)

	// The lumewink, which comes up under a light of its own to see whether the moon is still there
	made.lumewink = hiddenCreature{x: 41, y: 53, climbs: 2, swims: 3, seen: []span{{1420, 1600}, {3300, 3480}},
		picture: newStamp(map[byte]frame.Color{'l': {R: 150, G: 255, B: 230}, 'b': {R: 30, G: 84, B: 120},
			'e': {R: 255, G: 160, B: 60}},
			"l....",
			".bbb.",
			"ebebb")}
	// The mossel, a cushion of moss on stilts, which comes to sit on the lowest shelf of the willow
	made.mossel = hiddenCreature{x: 9, y: 42, seen: []span{{2280, 2440}, {4150, 4310}},
		picture: newStamp(map[byte]frame.Color{'m': {R: 90, G: 180, B: 60}, 'p': {R: 255, G: 130, B: 160},
			'e': {R: 255, G: 255, B: 220},
			'k': {R: 120, G: 90, B: 60}},
			"..p.",
			".mm.",
			"mmem",
			"mmmm",
			"k..k")}
	return made
}

// paintCrown draws a round tree as a shape against the sky, on a trunk that goes down to the shore.
func paintCrown(f *frame.Frame, x, y, halfWidth, halfHeight int, color frame.Color) {
	for down := -halfHeight; down <= halfHeight; down++ {
		share := float32(down) / float32(halfHeight)
		half := int(float32(halfWidth)*squareRoot(1-share*share) + 0.7*sinTurn((y+down)*260))
		f.FillRect(x-half, y+down, 2*half+1, 1, color)
	}
	f.FillRect(x-1, y, 2, pondShore-y, color)
}

// paintNearBank draws the ground in both lower corners, which slopes down to the water between them.
func paintNearBank(f *frame.Frame, random *dice) {
	for x := range frame.Width {
		top := 56 + max(0, x-12)/2
		if x > 32 {
			top = 57 + max(0, 52-x)/3
		}
		for y := top; y < frame.Height; y++ {
			color := mixed(frame.Color{R: 14, G: 54, B: 28}, frame.Color{G: 20, B: 12}, min(1, float32(y-top)/6))
			if y == top {
				color = frame.Color{R: 36, G: 92, B: 48}
			}
			if random.roll() < 0.2 {
				color = scaled(color, 350)
			}
			f.Set(x, y, color)
		}
	}
}

// paintLilyPad draws a leaf that floats, notched on one side and lit along its far edge.
func paintLilyPad(f *frame.Frame, x, y, half int) {
	f.FillRect(x-half+1, y-1, 2*half-2, 1, frame.Color{R: 50, G: 128, B: 62})
	f.FillRect(x-half, y, 2*half-1, 1, frame.Color{R: 14, G: 84, B: 44})
	f.FillRect(x-half+1, y+1, 2*half-2, 1, frame.Color{G: 46, B: 30})
}

func (p *moonPond) draw(f *frame.Frame, step int) {
	now := moonlitMoment{step, moonPondLoopSteps}
	sway := now.sway(0)

	layGround(f, &p.still)
	drawTwinkling(f, p.stars, now)
	p.bat.draw(f, step)
	for index := range p.owls {
		p.owls[index].draw(f, step)
	}
	for index := range p.onFarBank {
		p.onFarBank[index].draw(f, step)
	}
	for index := range p.farBushes {
		p.farBushes[index].draw(f, now)
	}
	p.farMushrooms.draw(f)
	p.mist.draw(f, cloudColumns*now.share(1, 0))
	for index := range p.farLamps {
		p.farLamps[index].draw(f, now)
	}
	drawFireflies(f, p.farFlies, now)
	reflectInPond(f, now)
	p.glitter.draw(f, 3*sway+cloudColumns*now.share(3, 0))
	for index := range pondSwimmers {
		pondSwimmers[index].draw(f, now)
	}
	for index := range pondLeaps {
		pondLeaps[index].drawRings(f, step)
	}
	p.lumewink.draw(f, step)
	p.nearer.draw(f)
	p.mossel.draw(f, step)
	p.patches.draw(f, 4*sway)
	for index := range p.nearLamps {
		p.nearLamps[index].draw(f, now)
	}
	for index := range pondLeaps {
		pondLeaps[index].draw(f, step)
	}
	drawGrass(f, p.reeds, now)
	for index := range p.willow {
		p.willow[index].draw(f, now)
	}
	p.canopy.draw(f, sway, 0, step)
	drawSpores(f, p.spores, now)
	drawMoths(f, p.moths, now)
	drawFireflies(f, p.nearFlies, now)
	putOutTheFaintest(f)
}

// reflectInPond turns everything above the shore on its head in the water, darker and bluer, with each row
// pushed aside by the ripples: the nearer the viewer, the further.
func reflectInPond(f *frame.Frame, now moonlitMoment) {
	for y := pondShore + 1; y < frame.Height; y++ {
		out := y - pondShore
		// The picture is a little shorter in the water, so that all of the moon is in it
		source := pondShore - out*5/4
		push := (0.3 + 0.05*float32(out)) * (sinTurn(now.turn(40, -y*190)) + 0.6*sinTurn(now.turn(27, y*330)))
		aside := int(push+8.5) - 8
		to := f.Pix[ledAt(0, y):ledAt(0, y+1)]
		from := f.Pix[ledAt(0, source):ledAt(0, source+1)]
		for at := 0; at+2 < len(to); at += 3 {
			taken := min(max(at+3*aside, 0), len(from)-3)
			to[at] = uint8(int(from[taken]) * 160 >> 8)
			to[at+1] = uint8(int(from[taken+1]) * 160 >> 8)
			to[at+2] = uint8(int(from[taken+2])*175>>8 + steadiest)
		}
	}
}

// pondSwimmer is a fish under the water, which goes round and round its part of the pond.
type pondSwimmer struct {
	x, y, halfWidth, halfHeight float32
	times, begins               int
	color                       frame.Color
}

var pondSwimmers = [...]pondSwimmer{
	{x: 31, y: 51, halfWidth: 14, halfHeight: 5, times: 5, begins: 0, color: frame.Color{R: 255, G: 90, B: 10}},
	{x: 36, y: 46, halfWidth: 17, halfHeight: 4, times: -4, begins: 300, color: frame.Color{R: 230, G: 210,
		B: 190}},
	{x: 26, y: 48, halfWidth: 11, halfHeight: 6, times: 6, begins: 620, color: frame.Color{R: 255, G: 150, B: 20}},
}

// draw follows the fish's way back from its head to its tail, so that its body bends as it turns.
func (s *pondSwimmer) draw(f *frame.Frame, now moonlitMoment) {
	levels := [...]float32{150, 200, 190, 130, 80, 110}
	head, back := now.turn(s.times, s.begins), int(wholeTurn/(6.4*s.halfWidth))
	if s.times < 0 {
		back = -back
	}
	for part, level := range levels {
		turn := head - part*back
		wag := 0.18 * float32(part) * sinTurn(now.turn(150, part*-130))
		glowAt(f, s.x+s.halfWidth*cosTurn(turn), s.y+s.halfHeight*sinTurn(turn)+wag, s.color, level)
	}
}

// pondLeap is a fish that comes out of the water at one place and goes back in at another.
type pondLeap struct {
	begins       int
	x, y, across float32
	height       float32
	color        frame.Color
}

const leapSteps = 40

var pondLeaps = [...]pondLeap{
	{begins: 210, x: 25, y: 54, across: 13, height: 13, color: frame.Color{R: 255, G: 120, B: 40}},
	{begins: 1130, x: 38, y: 56, across: -12, height: 12, color: frame.Color{R: 236, G: 236, B: 255}},
	{begins: 2110, x: 43, y: 49, across: -9, height: 8, color: frame.Color{R: 255, G: 180, B: 50}},
	{begins: 2160, x: 27, y: 55, across: 11, height: 12, color: frame.Color{R: 255, G: 120, B: 40}},
	{begins: 3560, x: 41, y: 55, across: -14, height: 14, color: frame.Color{R: 236, G: 236, B: 255}},
}

// at is where the leap is after a share of it.
func (l *pondLeap) at(share float32) (x, y float32) {
	return l.x + l.across*share, l.y - 4*l.height*share*(1-share)
}

// draw shows as much of the fish as is out of the water, and the drops it throws up at both ends of its leap.
func (l *pondLeap) draw(f *frame.Frame, step int) {
	since := step - l.begins
	if since < 0 || since >= 2*leapSteps {
		return
	}
	share := float32(since) / leapSteps
	for part := range 12 {
		x, y := l.at(share)
		// The next part is half an LED further back along the leap
		climb := 4 * l.height * (1 - 2*share)
		share -= 0.5 / squareRoot(l.across*l.across+climb*climb)
		if y > l.y {
			continue
		}
		color := l.color
		if part > 9 {
			color = scaled(color, 170)
		}
		lay(f, int(x+0.5), int(y+0.5), color, 256)
		if part > 1 && part < 8 {
			lay(f, int(x+0.5), int(y+1.5), scaled(color, 190), 256)
		}
	}
	for _, splash := range [...]struct {
		x      float32
		begins int
	}{{l.x, 0}, {l.x + l.across, leapSteps}} {
		flown := float32(since-splash.begins) / 22
		if flown < 0 || flown > 1 {
			continue
		}
		for drop := float32(-2); drop <= 2; drop++ {
			glowAt(f, splash.x+drop*(0.4+1.3*flown), l.y-(20-4*drop*drop)*flown*(1-flown), snowColor,
				220*(1-flown))
		}
	}
}

// drawRings spreads two rings from where the fish left the water, and two from where it went back in.
func (l *pondLeap) drawRings(f *frame.Frame, step int) {
	const ringSteps, betweenRings, ringLEDs = 100, 22, 44
	for nth := range 4 {
		since := step - l.begins - nth/2*leapSteps - nth%2*betweenRings
		if since < 0 || since >= ringSteps {
			continue
		}
		grown := float32(since) / ringSteps
		middle, reach := l.x+l.across*float32(nth/2), 1.5+10*grown
		for led := range ringLEDs {
			turn := led * wholeTurn / ringLEDs
			if y := l.y + 0.38*reach*sinTurn(turn); y > pondShore+1 {
				glowAt(f, middle+reach*cosTurn(turn), y, frame.Color{R: 150, G: 200, B: 255},
					150*(1-grown)*min(1, reach/7))
			}
		}
	}
}

// willowStrand hangs over the water and swings from its top.
type willowStrand struct{ x, top, length, begins int }

func (s *willowStrand) draw(f *frame.Frame, now moonlitMoment) {
	lean := 3 * now.sway(s.begins)
	for down := range s.length {
		share := float32(down) / float32(s.length)
		x := int(float32(s.x)+lean*share*share+8.5) - 8
		lay(f, x, s.top+down, mixed(frame.Color{R: 14, G: 48, B: 18}, frame.Color{R: 104, G: 146, B: 58},
			share), 256)
		// Leaves stand off it now on one side and now on the other
		if down%3 == 1 {
			lay(f, x+1-down%2*2, s.top+down, frame.Color{R: 30, G: 78, B: 30}, 256)
		}
	}
}

// deerPictures is a stag's four steps, the second of which is also how it stands.
var deerPictures = [][]string{
	{
		"..........a...a..",
		".........aa.a.aa.",
		"..........aaa.a..",
		"...........aaa...",
		"..........m.bb...",
		"...........mbeb..",
		"...........bbbbbk",
		"..........mbb....",
		"..........mbb....",
		".mmmmmmmmmbbb....",
		"wbbbbbbbbbbbb....",
		"wbbbbbbbbbbb.....",
		".bbbbbbbbbbb.....",
		".bbddddddbbb.....",
		".bd.......bd.....",
		".bd.......bd.....",
		"..bd.....d.b.....",
		"..b.d...d...b....",
	},
	{
		"..........a...a..",
		".........aa.a.aa.",
		"..........aaa.a..",
		"...........aaa...",
		"..........m.bb...",
		"...........mbeb..",
		"...........bbbbbk",
		"..........mbb....",
		"..........mbb....",
		".mmmmmmmmmbbb....",
		"wbbbbbbbbbbbb....",
		"wbbbbbbbbbbb.....",
		".bbbbbbbbbbb.....",
		".bbddddddbbb.....",
		".b.d.....b.d.....",
		".b.d.....b.d.....",
		".b.d.....b.d.....",
		".b.d.....b.d.....",
	},
	{
		"..........a...a..",
		".........aa.a.aa.",
		"..........aaa.a..",
		"...........aaa...",
		"..........m.bb...",
		"...........mbeb..",
		"...........bbbbbk",
		"..........mbb....",
		"..........mbb....",
		".mmmmmmmmmbbb....",
		"wbbbbbbbbbbbb....",
		"wbbbbbbbbbbb.....",
		".bbbbbbbbbbb.....",
		".bbddddddbbb.....",
		".bd......b.d.....",
		".b.d....b...d....",
		"b...d...b....d...",
		"b...d..b.....d...",
	},
	{
		"..........a...a..",
		".........aa.a.aa.",
		"..........aaa.a..",
		"...........aaa...",
		"..........m.bb...",
		"...........mbeb..",
		"...........bbbbbk",
		"..........mbb....",
		"..........mbb....",
		".mmmmmmmmmbbb....",
		"wbbbbbbbbbbbb....",
		"wbbbbbbbbbbb.....",
		".bbbbbbbbbbb.....",
		".bbddddddbbb.....",
		".b.d.....b.d.....",
		".b.d.....b.d.....",
		".b.d.....b.d.....",
		".b.d.....b.d.....",
	},
}

// badgerPictures is a badger standing, and then its two steps.
var badgerPictures = [][]string{
	{
		"....ggggg......",
		"..ggggggggg.w..",
		".gggggggggggww.",
		"ggggggggggwkkw.",
		"ggggggggggwwwwk",
		".dddddddddddww.",
		".dd......dd....",
	},
	{
		"....ggggg......",
		"..ggggggggg.w..",
		".gggggggggggww.",
		"ggggggggggwkkw.",
		"ggggggggggwwwwk",
		".dddddddddddww.",
		".dd......dd....",
	},
	{
		"....ggggg......",
		"..ggggggggg.w..",
		".gggggggggggww.",
		"ggggggggggwkkw.",
		"ggggggggggwwwwk",
		".dddddddddddww.",
		"..dd....d.dd...",
	},
}

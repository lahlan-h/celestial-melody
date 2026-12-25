package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// bluebellPathSteps is two minutes.
const bluebellPathSteps = 3600

// bluebellPath is a spring morning: a path winds from the foreground between bluebells and under tall beeches into
// a bright haze, and the sun slants in from the right.
type bluebellPath struct {
	*glade
	canopy      canopy
	bushes      [2]bush
	blades      []blade
	mushrooms   []mushroom
	deer        crossing
	fox, hare   crossing
	birds       []flight
	robin       perching
	owlet       owlet
	umbel       crossing
	quillow     peep
	dapplebit   peep
	butterflies []butterfly
	petals      []drifter
	motes       []mote
	spider      spider
}

const bluebellHorizon = 31

// bluebellPathMiddle is where the path is in a row of the ground, and half how wide it is there.
func bluebellPathMiddle(y int) (middle, half float64) {
	near := float64(y-bluebellHorizon) / float64(frame.Height-bluebellHorizon)
	return 36 + 9*math.Sin(near*5.2)*math.Pow(near, 0.8) - 5*near, 0.6 + 8.5*math.Pow(near, 1.5)
}

func newBluebellPath() forestBackground {
	painting := newGladePainting(bluebellPathSteps, bluebellHorizon, 238, frame.Color{R: 240, G: 210, B: 96},
		frame.Color{R: 46, G: 56, B: 64}, frame.Color{R: 158, G: 142, B: 92})
	paintBluebellDistance(painting)
	paintBluebellGround(painting)

	bark := frame.Color{R: 142, G: 104, B: 70}
	for _, tree := range []trunk{
		{x: 25, width: 2, foot: 35, lean: 0.6, spread: 0.4, color: frame.Color{R: 104, G: 104, B: 70}},
		{x: 45, width: 2, foot: 36, lean: -0.5, spread: 0.5, color: frame.Color{R: 104, G: 104, B: 70}},
		{x: 18, width: 3, foot: 39, lean: -1, spread: 0.8, color: frame.Color{R: 112, G: 96, B: 66}},
		{x: 53, width: 3.4, foot: 41, lean: 1.5, spread: 1, color: frame.Color{R: 112, G: 96, B: 66}},
		{x: 8, width: 8, foot: 50, lean: -1.5, spread: 2.6, color: bark},
	} {
		painting.paintTrunk(&tree, 1)
	}
	painting.paintHollow(5, 21, 50, bark)
	// The branch that the robin likes
	for along := range 11 {
		painting.upright(52-along, 19-along/5, 41, frame.Color{R: 120, G: 90, B: 54})
	}
	painting.slantShafts(0.62, 54, func(x, y int) float64 {
		// Less of it in front of what is near
		if painting.made.standsAt[y*frame.Width+x] == 50 {
			return 0
		}
		return 0.3
	})

	made := &bluebellPath{glade: painting.finish()}
	random := dice(5077)
	made.plantBluebells(&random)
	made.growCanopy(&random)
	made.settleAnimals()
	made.hideCreatures()
	made.motes = scatterMotes(&random, 14, 14, 12, 58, 48)
	for index, period := range [...]int{900, 720, 1200, 900, 600} {
		made.petals = append(made.petals, drifter{x: 16 + 11*float32(index), top: 8, ground: 44 + index*4%17,
			period: period, begins: index * 230, color: frame.Color{R: 255, G: 196, B: 214}})
	}
	return made
}

// paintBluebellDistance paints the haze at the end of the path, with the far trees standing in it.
func paintBluebellDistance(painting *gladePainting) {
	for y := range bluebellHorizon + 4 {
		for x := range frame.Width {
			painting.distance(x, y, bluebellHaze(painting, x, y))
		}
	}
	for index, x := range [...]int{2, 14, 22, 29, 33, 41, 48, 58, 62} {
		tree := frame.Color{R: 86, G: 104, B: 44}
		if index%2 == 0 {
			tree = frame.Color{R: 44, G: 74, B: 36}
		}
		for y := range bluebellHorizon + 1 + index%3 {
			painting.distance(x, y, mixed(tree, painting.shade.At(x, y), 0.25))
		}
	}
}

// bluebellHaze is the colour of the air in the distance, brightest at the end of the path and darkest under the
// canopy.
func bluebellHaze(painting *gladePainting, x, y int) frame.Color {
	bright, middling := frame.Color{R: 186, G: 162, B: 58}, frame.Color{R: 40, G: 84, B: 30}
	dark := frame.Color{R: 12, G: 40, B: 20}
	away := float32(math.Hypot(float64(x-38)*1.05, float64(y-28))) / 32
	// Leaf masses, in few enough shades to have edges
	mass := float32(painting.made.leaves.at(x*300, y*380)) / 255
	away = clampUnit(away + float32(int(mass*5))*0.12 - 0.22)
	if away > 0.5 {
		return mixed(middling, dark, away*2-1)
	}
	return mixed(bright, middling, away*2)
}

func paintBluebellGround(painting *gladePainting) {
	random := dice(811)
	for x := range frame.Width {
		// The undergrowth in the distance has no straight edge
		edge := bluebellHorizon + painting.made.leaves.at(x*420, 7000)/64 - 1
		for y := edge; y < frame.Height; y++ {
			near := clampUnit(float32(y-bluebellHorizon) / float32(frame.Height-bluebellHorizon))
			middle, half := bluebellPathMiddle(max(y, bluebellHorizon))
			from := math.Abs(float64(x)-middle) - half
			drift := painting.made.leaves.at(int(float32(x-32)*420/(0.35+near)), 2600+int(9000*math.Sqrt(float64(near))))
			grain := random.roll()
			color := mixed(frame.Color{R: 104, G: 140, B: 60}, frame.Color{R: 48, G: 140, B: 34}, clampUnit(near*1.6))
			if grain < 0.2 {
				color = scaled(color, 170)
			}
			switch {
			case from < 0:
				color = frame.Color{R: 206, G: 148, B: 84}
				if grain < 0.12 {
					color = frame.Color{R: 158, G: 104, B: 58}
				}
			case from < 0.9:
				color = frame.Color{R: 110, G: 126, B: 46}
			case drift > 112:
				// A drift of flowers, with leaves between them where they are near
				if grain < 1-0.45*near {
					color = mixed(frame.Color{R: 128, G: 116, B: 226}, frame.Color{R: 84, G: 58, B: 236}, clampUnit(near*1.4))
				}
			}
			if away := (0.22 - near) / 0.22; away > 0 {
				color = mixed(color, bluebellHaze(painting, x, y), away*0.7)
			}
			painting.ground(x, y, color)
		}
	}
}

func (b *bluebellPath) plantBluebells(random *dice) {
	inks := map[byte]frame.Color{'v': {R: 96, G: 70, B: 255}, 'b': {R: 62, G: 84, B: 240}, 'l': {R: 170, G: 130, B: 255},
		'w': {R: 255, G: 246, B: 214}, 'y': {R: 255, G: 200, B: 30}}
	bells := []*stamp{newStamp(inks, "l.", "vv", ".b"), newStamp(inks, ".l", "vv", "b."), newStamp(inks, "l", "v"),
		newStamp(inks, ".w.", "wyw", ".w.")}
	for foot := 42; foot < frame.Height+3; foot += 2 {
		for range 5 {
			x := int(random.roll() * frame.Width)
			middle, half := bluebellPathMiddle(min(foot, frame.Height-1))
			if math.Abs(float64(x)-middle) < half+2 {
				continue
			}
			height, kind := 2+(foot-42)/7, int(random.roll()*2)
			if foot < 50 {
				kind = 2
			} else if random.roll() < 0.13 {
				kind = 3
			}
			b.blades = append(b.blades, b.newBlade(x, foot, height, frame.Color{R: 60, G: 176, B: 40}, bells[kind]))
		}
	}
}

func (b *bluebellPath) growCanopy(random *dice) {
	inks := []frame.Color{{R: 176, G: 224, B: 50}, {R: 96, G: 180, B: 36}, {R: 40, G: 122, B: 30}, {R: 16, G: 70, B: 26}}
	b.canopy.reach = 1.3
	for _, at := range [...]spot{{0, 1}, {7, 0}, {14, 1}, {20, -1}, {40, -1}, {46, 0}, {52, 1}, {58, 1}, {63, 2},
		{2, 6}, {11, 5}, {55, 6}, {61, 8}, {63, 14}, {58, 12}, {0, 12}} {
		b.canopy.tufts = append(b.canopy.tufts, newTuft(random, int(at.x), int(at.y), 3.6, 0.6, inks))
	}
	bushInks := []frame.Color{{R: 150, G: 220, B: 60}, {R: 58, G: 160, B: 44}, {R: 22, G: 98, B: 36}, {R: 10, G: 54, B: 26}}
	b.bushes = [2]bush{
		newBush(61, 59, 52, 13, 8, 0.6, bushInks, 510, 2660),
		newBush(67, 2, 56, 11, 7, 0.6, bushInks, 950, 2240),
	}
}

func (b *bluebellPath) settleAnimals() {
	b.fox = crossing{gait: foxGait, stride: 2, stands: 50, way: []stop{{580, 60}, {780, 30}, {880, 30}, {1080, -18}}}
	b.hare = crossing{gait: hareGait, stride: 2.6, hop: 2.4, stands: 57,
		way: []stop{{2310, -8}, {2420, 21}, {2540, 21}, {2730, 68}}}
	b.deer = crossing{gait: hazyDeerGait(), stride: 1.4, stands: 36,
		way: []stop{{1330, 66}, {1520, 37}, {1660, 37}, {1900, -12}}}

	blue, yellow := frame.Color{R: 40, G: 130, B: 255}, frame.Color{R: 255, G: 224, B: 60}
	tits := smallWings(blue, yellow, frame.Color{R: 190, G: 226, B: 255})
	robin := frame.Color{R: 150, G: 92, B: 52}
	red := frame.Color{R: 255, G: 72, B: 20}
	robinWings := smallWings(robin, red, frame.Color{R: 206, G: 150, B: 96})
	jay := wideWings(frame.Color{R: 236, G: 140, B: 110}, frame.Color{R: 255, G: 204, B: 180}, frame.Color{R: 50, G: 130, B: 255})
	b.birds = []flight{
		{begins: 170, long: 190, path: [4]spot{{-4, 26}, {20, 10}, {40, 40}, {68, 12}}, beat: 4, wings: tits},
		{begins: 192, long: 200, path: [4]spot{{-4, 33}, {22, 14}, {42, 44}, {68, 20}}, beat: 4, wings: tits},
		{begins: 1860, long: 90, path: [4]spot{{-4, 34}, {14, 38}, {34, 26}, {45, 16}}, beat: 4, wings: robinWings},
		{begins: 2200, long: 100, path: [4]spot{{45, 16}, {38, 24}, {20, 20}, {-4, 10}}, beat: 4, wings: robinWings},
		{begins: 3030, long: 190, path: [4]spot{{70, 14}, {44, 44}, {24, 34}, {-6, 8}}, beat: 6, wings: jay},
		// Two that chase each other round the clearing
		{begins: 1130, long: 260, path: [4]spot{{68, 24}, {-34, 44}, {-10, -14}, {68, 18}}, beat: 4, wings: robinWings},
		{begins: 1148, long: 260, path: [4]spot{{68, 24}, {-34, 44}, {-10, -14}, {68, 18}}, beat: 4, wings: tits},
	}
	b.robin = perching{begins: 1950, long: 250, x: 43, y: 13, looks: perchedBird(robin, red)}
	b.owlet = owlet{x: 5, y: 21, visits: []int{420, 2780}}

	b.spider = spider{x: 48, top: 18, shortest: 3, longest: 15, period: 1800, begins: 300, color: frame.Color{R: 66, G: 32, B: 24}}
	b.butterflies = []butterfly{
		{x: 22, y: 45, reachX: 8, reachY: 4, periodX: 900, periodY: 600, color: frame.Color{R: 255, G: 236, B: 90}},
		{x: 48, y: 47, reachX: 7, reachY: 5, periodX: 720, periodY: 900, color: frame.Color{R: 255, G: 130, B: 40}},
	}
	ember, frost := frame.Color{R: 255, G: 62, B: 70}, frame.Color{R: 60, G: 240, B: 255}
	b.mushrooms = []mushroom{
		{looks: tallMushroom(ember), x: 13, stands: 53, light: ember, period: 240},
		{looks: smallMushroom(ember), x: 19, stands: 55, light: ember, period: 180, begins: 60},
		{looks: smallMushroom(frost), x: 46, stands: 59, light: frost, period: 200, begins: 40},
		{looks: tallMushroom(frost), x: 51, stands: 61, light: frost, period: 300, begins: 90},
	}
}

// hideCreatures puts in the three that are seen only by who looks closely.
func (b *bluebellPath) hideCreatures() {
	// The Umbel walks on two thin legs under a flat flower head that is its own.
	umbelInks := map[byte]frame.Color{'f': {R: 255, G: 226, B: 236}, 'p': {R: 224, G: 90, B: 170}, 'l': {R: 120, G: 50, B: 100}}
	b.umbel = crossing{stride: 1.2, stands: 37, way: []stop{{1010, 19}, {1100, 24}, {1150, 24}, {1250, 18}},
		gait: gait{
			walk: []looks{newLooks(umbelInks, "ffff", ".pp.", ".pp.", "l..l"), newLooks(umbelInks, "ffff", ".pp.", ".pp.", ".ll.")},
			rest: newLooks(umbelInks, "ffff", ".pp.", ".pp.", ".l.l"),
		}}
	// The Quillow is long and thin with a fan on its head, and leans out from behind trunks.
	b.quillow = peep{begins: 2060, long: 150, hidden: spot{52, 31}, out: spot{49, 31}, stands: 40,
		looks: newStamp(map[byte]frame.Color{'t': {R: 40, G: 220, B: 190}, 'm': {R: 170, G: 90, B: 220}, 'k': {R: 255, G: 250, B: 180}},
			"t.t.", ".tt.", "kmm.", ".mm.", ".mm.", ".mm.", "..mm")}
	// The Dapplebit has three round humps the colour of patches of sunlight, and is taken for them.
	b.dapplebit = peep{begins: 3270, long: 170, hidden: spot{23, 60}, out: spot{23, 55}, stands: 58,
		looks: newStamp(map[byte]frame.Color{'g': {R: 255, G: 210, B: 70}, 'c': {R: 240, G: 120, B: 80}, 'k': {R: 40, G: 10, B: 20}},
			".g..g..g.", "gggggggg.", "cccccccck", ".cccccccc")}
}

// hazyDeerGait is a deer far off, already half the colour of the haze.
func hazyDeerGait() gait {
	inks := map[byte]frame.Color{'d': {R: 140, G: 66, B: 20}, 'a': {R: 84, G: 44, B: 16}, 'w': {R: 240, G: 226, B: 160}}
	body := func(legs string) looks {
		return newLooks(inks, ".....a.a", ".....aa.", "......dd", "wddddd..", ".ddddd..", legs, legs)
	}
	return gait{walk: []looks{body(".d.d.d.."), body("..dd.d.."), body(".d..dd..")},
		rest: newLooks(inks, "........", "........", "wddddd..", ".dddddd.", ".d.d.da.", ".d.d.ddd")}
}

// owlet is a young owl that lives in a hollow and comes to its door at each of its visits.
type owlet struct {
	x, y   int
	visits []int
}

const owletStays = 330

func (o *owlet) draw(f *frame.Frame, air *gladeAir) {
	for _, begins := range o.visits {
		since := air.step - begins
		if since < 0 || since >= owletStays {
			continue
		}
		cover := int(256 * min(ease(float32(since)/40), ease(float32(owletStays-since)/40)))
		feathers, eyes := frame.Color{R: 176, G: 136, B: 92}, frame.Color{R: 255, G: 214, B: 30}
		for down := 1; down < 5; down++ {
			for across := 1; across < 4; across++ {
				lay(f, o.x+across, o.y+down, scaled(feathers, 256-40*((across+down)%2)), cover)
			}
		}
		if since%95 < 7 {
			eyes = scaled(feathers, 110)
		}
		// It turns its head a little for a while
		aside := 0
		if since%160 > 100 {
			aside = 1
		}
		lay(f, o.x+aside, o.y+2, eyes, cover)
		lay(f, o.x+1+aside, o.y+2, frame.Color{R: 20, G: 10, B: 8}, cover*aside)
		lay(f, o.x+3+aside, o.y+2, eyes, cover)
		lay(f, o.x+2+aside/2, o.y+3, frame.Color{R: 255, G: 150, B: 40}, cover)
	}
}

func (b *bluebellPath) draw(f *frame.Frame, step int) {
	air := b.airAt(step)
	b.drawStill(f, &air)
	b.umbel.draw(f, b.glade, &air)
	b.quillow.draw(f, b.glade, &air)
	b.drawShafts(f, &air)
	b.deer.draw(f, b.glade, &air)
	b.owlet.draw(f, &air)
	b.drawBlades(f, b.blades, &air, 0, 49)
	b.fox.draw(f, b.glade, &air)
	b.bushes[0].draw(f, b.glade, &air)
	b.drawBlades(f, b.blades, &air, 50, 55)
	for index := range b.mushrooms {
		b.mushrooms[index].draw(f, b.glade, &air)
	}
	b.hare.draw(f, b.glade, &air)
	b.dapplebit.draw(f, b.glade, &air)
	b.bushes[1].draw(f, b.glade, &air)
	b.drawBlades(f, b.blades, &air, 56, frame.Height+3)
	for index := range b.birds {
		b.birds[index].draw(f, b.glade, &air, 45)
	}
	b.robin.draw(f, b.glade, &air)
	b.canopy.draw(f, b.glade, &air)
	b.spider.draw(f, &air)
	for index := range b.petals {
		b.petals[index].draw(f, &air)
	}
	for index := range b.butterflies {
		b.butterflies[index].draw(f, &air)
	}
	for index := range b.motes {
		b.motes[index].draw(f, b.glade, &air)
	}
}

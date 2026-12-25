package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// amberOakSteps is two minutes.
const amberOakSteps = 3600

// amberOak is a clearing late on an autumn afternoon: an old oak with a hollow in it, a mossy log and a ring of
// mushrooms among fallen leaves, and the low sun between the far trunks, whose rays fan out over it all.
type amberOak struct {
	*glade
	canopy      canopy
	bushes      [2]sunlitBush
	blades      []blade
	mushrooms   []gladeMushroom
	stag        gladeCrossing
	badger      gladeCrossing
	squirrel    gladeCrossing
	climb       climb
	atHome      peep
	birds       []flight
	woodpecker  perching
	shufflet    gladeCrossing
	crookle     gladeCrossing
	vesperkite  flight
	leaves      []gladeDrifter
	butterflies []butterfly
	motes       []mote
	spider      spider
}

const (
	amberHorizon = 36
	amberSunX    = 17
	amberSunY    = 25
)

func newAmberOak() forestBackground {
	painting := newGladePainting(amberOakSteps, amberHorizon, 240, frame.Color{R: 255, G: 176, B: 70},
		frame.Color{R: 50, G: 44, B: 66}, frame.Color{R: 160, G: 128, B: 74})
	paintAmberSky(painting)
	paintAmberGround(painting)
	for _, tree := range []gladeTrunk{
		{x: 3, width: 3, foot: 41, lean: -1, spread: 0.8, color: frame.Color{R: 120, G: 70, B: 56}},
		{x: 27, width: 2.4, foot: 39, lean: 1.5, spread: 0.6, color: frame.Color{R: 116, G: 70, B: 60}},
	} {
		painting.paintTrunk(&tree, -1)
	}
	bark := frame.Color{R: 150, G: 98, B: 64}
	painting.paintTrunk(&gladeTrunk{x: 50, width: 12, foot: 53, lean: 1, spread: 4, color: bark}, -1)
	paintBough(painting, spot{46, 20}, spot{12, 9}, 4, bark)
	paintBough(painting, spot{30, 14}, spot{22, 5}, 2, bark)
	paintBough(painting, spot{54, 17}, spot{66, 8}, 4, bark)
	painting.paintHollow(48, 26, 53, bark)
	paintAmberLog(painting)
	paintAmberRays(painting)

	made := &amberOak{glade: painting.finish()}
	random := dice(9203)
	made.growFoliage(&random)
	made.settleAnimals()
	made.hideCreatures()
	made.motes = scatterMotes(&random, 12, 4, 20, 40, 50)
	colors := [...]frame.Color{{R: 255, G: 120, B: 20}, {R: 255, G: 190, B: 30}, {R: 226, G: 50, B: 24}}
	periods := [...]int{600, 720, 900, 450}
	for index := range 11 {
		period := periods[index%len(periods)]
		made.leaves = append(made.leaves, gladeDrifter{x: 8 + 5.4*float32(index), top: 9 + index%3*2, ground: 41 + index*7%20,
			period: period, begins: int(random.roll() * float32(period)), color: colors[index%len(colors)]})
	}
	return made
}

// paintAmberSky paints the glow of the low sun, and the far trees that stand dark before it.
func paintAmberSky(painting *gladePainting) {
	for x := range frame.Width {
		crowns := 15 + 4*math.Sin(float64(x)*0.24+2) + 2*math.Sin(float64(x)*0.63)
		for y := range amberHorizon + 3 {
			away := float32(math.Hypot(float64(x-amberSunX), float64(y-amberSunY)*1.15))
			color := mixed(frame.Color{R: 214, G: 124, B: 22}, frame.Color{R: 122, G: 44, B: 24}, clampUnit((away-4)/20))
			color = mixed(color, frame.Color{R: 46, G: 22, B: 56}, clampUnit((away-20)/30))
			if mass := painting.made.leaves.at(x*460, y*460) / 52; float64(y) < crowns || away > 26 {
				// The crowns of the far trees let the glow through where they are thin
				color = scaled(color, 100+mass*26)
			}
			if away < 3.6 {
				color = frame.Color{R: 255, G: 232, B: 130}
			}
			painting.distance(x, y, color)
		}
	}
	for index, x := range [...]int{8, 12, 21, 24, 32, 36, 41, 58, 62} {
		for y := range amberHorizon + index%3 {
			glow := painting.shade.At(x, y)
			painting.distance(x, y, mixed(glow, frame.Color{R: 66, G: 26, B: 34}, 0.55))
		}
	}
}

// paintAmberGround paints grass under fallen leaves, which lie thickest round the oak.
func paintAmberGround(painting *gladePainting) {
	random := dice(1213)
	fallen := [...]frame.Color{{R: 236, G: 110, B: 24}, {R: 240, G: 160, B: 40}, {R: 176, G: 50, B: 26}, {R: 150, G: 80, B: 36}, {R: 170, G: 96, B: 40}}
	for x := range frame.Width {
		edge := amberHorizon + painting.made.leaves.at(x*480, 3000)/70 - 1
		for y := edge; y < frame.Height; y++ {
			near := clampUnit(float32(y-amberHorizon) / float32(frame.Height-amberHorizon))
			thick := painting.made.leaves.at(int(float32(x-32)*400/(0.4+near)), 9000+int(9000*math.Sqrt(float64(near))))
			color := mixed(frame.Color{R: 150, G: 120, B: 50}, frame.Color{R: 84, G: 116, B: 34}, near)
			if random.roll() < 0.25 {
				color = scaled(color, 180)
			}
			if int(random.roll()*255) < thick+40 {
				color = scaled(fallen[int(random.roll()*float32(len(fallen)))], 214)
			}
			if away := (0.2 - near) / 0.2; away > 0 {
				color = mixed(color, frame.Color{R: 190, G: 110, B: 50}, away*0.6)
			}
			painting.ground(x, y, color)
		}
	}
}

// paintBough paints a branch from the trunk of the oak to its tip, which hangs a little.
func paintBough(painting *gladePainting, from, to spot, thick float32, bark frame.Color) {
	const parts = 48
	for part := range parts {
		along := float32(part) / parts
		x := from.x + (to.x-from.x)*along
		y := from.y + (to.y-from.y)*along - 3*sinTurn(int(along*wholeTurn/2))
		for down := range int(thick*(1-along)+0.5) + 1 {
			painting.upright(int(x), int(y)+down, 53, scaled(bark, 270-50*down))
		}
	}
}

// paintAmberLog lays the fallen log in the foreground, with moss on its back and its rings towards us.
func paintAmberLog(painting *gladePainting) {
	inks := map[byte]frame.Color{'m': {R: 120, G: 190, B: 40}, 'n': {R: 70, G: 140, B: 36}, 'b': {R: 136, G: 86, B: 54},
		'd': {R: 86, G: 52, B: 38}, 'r': {R: 236, G: 180, B: 110}, 'q': {R: 170, G: 110, B: 64}}
	log := newStamp(inks,
		"....mmnmm...........",
		"mmnmmnnmmmmnmmm.mm..",
		"nbbmnbbbnmmbbnmmmqr.",
		"bbbbbdbbbbbbdbbbqrqr",
		"bdbbbbbbdbbbbbbbrqrq",
		"dddbdddbbdddbddbqrqr",
		".ddddddddddddddd.qr.")
	for _, pixel := range log.pixels {
		painting.upright(int(pixel.x)-1, 48+int(pixel.y), 54, scaled(pixel.c, 390))
	}
}

// paintAmberRays fans the light out from the sun. What stands near by takes it out of the air.
func paintAmberRays(painting *gladePainting) {
	for y := range frame.Height {
		for x := range frame.Width {
			if painting.made.standsAt[y*frame.Width+x] >= 53 {
				continue
			}
			across, down := float64(x-amberSunX), float64(y-amberSunY)
			away := math.Hypot(across, down)
			if away < 4 {
				continue
			}
			turn := math.Atan2(down, across) / (2 * math.Pi)
			painting.shaft(x, y, int((turn+1)*shaftLanes), 0.38*math.Exp(-away/34))
		}
	}
}

func (o *amberOak) growFoliage(random *dice) {
	gold := []frame.Color{{R: 255, G: 190, B: 40}, {R: 240, G: 130, B: 24}, {R: 170, G: 66, B: 20}, {R: 84, G: 28, B: 24}}
	red := []frame.Color{{R: 255, G: 120, B: 34}, {R: 220, G: 62, B: 24}, {R: 146, G: 30, B: 26}, {R: 70, G: 18, B: 28}}
	o.canopy.reach = 1.2
	for index, at := range [...]spot{{2, 1}, {9, 2}, {16, 0}, {24, 1}, {31, 2}, {38, 0}, {45, 2}, {52, 1}, {59, 1}, {63, 3},
		{12, 7}, {20, 6}, {35, 7}, {42, 8}, {56, 6}, {62, 10}, {4, 7}} {
		inks := gold
		if index%3 == 1 {
			inks = red
		}
		o.canopy.tufts = append(o.canopy.tufts, newTuft(random, int(at.x), int(at.y), 3.5, -0.6, inks))
	}
	o.bushes = [2]sunlitBush{
		newBush(83, 60, 58, 11, 8, -0.6, red, 670),
		newBush(89, 0, 45, 8, 7, -0.6, gold, 1010, 1460),
	}

	inks := map[byte]frame.Color{'w': {R: 255, G: 240, B: 220}, 'v': {R: 190, G: 110, B: 255}, 'y': {R: 255, G: 200, B: 40}}
	aster := newStamp(inks, ".v.", "vyv", ".v.")
	for index, at := range [...][2]int{{5, 63}, {12, 65}, {20, 63}, {41, 65}, {47, 62}, {55, 65}, {60, 63}} {
		o.blades = append(o.blades, o.newBlade(at[0], at[1], 3+index%2, frame.Color{R: 120, G: 170, B: 50}, aster))
	}
	for x := 2; x < frame.Width; x += 4 {
		o.blades = append(o.blades, o.newBlade(x+int(random.roll()*3), 58+int(random.roll()*8), 3+int(random.roll()*3),
			frame.Color{R: 210, G: 170, B: 60}, nil))
	}
}

// climb is a squirrel's way up a trunk.
type climb struct {
	begins, long int
	x            int
	from, to     float32
	looks        [2]*stamp
}

func (c *climb) draw(f *frame.Frame, g *glade, air *gladeAir) {
	since := air.step - c.begins
	if since < 0 || since >= c.long {
		return
	}
	// In dashes, holding still between them
	const dashes = 3
	along := float32(since) * dashes / float32(c.long)
	dash := int(along)
	y := c.from + (c.to-c.from)*(float32(dash)+ease((along-float32(dash))*2))/dashes
	g.show(f, c.looks[int(y)&1], c.x, int(y), frame.Height, 240)
}

func (o *amberOak) settleAnimals() {
	// Dark against the glow, and with its head up while it waits
	stag := farDeerGait(frame.Color{R: 74, G: 20, B: 34})
	stag.rest = stag.walk[0]
	o.stag = gladeCrossing{gait: stag, stride: 1.4, stands: 36,
		way: []stop{{2160, 66, 0}, {2400, 15, 0}, {2520, 15, 0}, {2640, -12, 0}}}

	inks := map[byte]frame.Color{'g': {R: 150, G: 150, B: 160}, 'l': {R: 200, G: 200, B: 206}, 'k': {R: 34, G: 26, B: 36},
		'w': {R: 255, G: 250, B: 240}}
	badger := func(legs string) looks {
		return newLooks(inks, "...lllll.....", ".lggggggg.k..", "wgggggggwwww.", ".ggggggkkkkkw", ".kkkkkkkwwww.", legs)
	}
	o.badger = gladeCrossing{stride: 1.6, stands: 58, way: []stop{{740, 62, 0}, {930, 32, 0}, {1020, 32, 0}, {1280, -15, 0}},
		gait: gait{walk: []looks{badger("..kk...kk...."), badger("...kk.kk....."), badger("..kk...kk...."), badger(".kk.....kk...")},
			rest: newLooks(inks, "...lllll.....", ".lggggggg....", "wggggggggk...", ".gggggggwww..", ".kkkkkkkkkkw.", "..kk...kkwwww")}}

	fur := map[byte]frame.Color{'r': {R: 255, G: 84, B: 20}, 'd': {R: 255, G: 170, B: 96}, 'w': {R: 255, G: 236, B: 206},
		'k': {R: 24, G: 10, B: 10}, 'n': {R: 150, G: 96, B: 40}}
	bounding := newLooks(fur, "......r.", "drr..rkr", "ddrrrrrr", "..rrrrw.", ".r....r.")
	gathered := newLooks(fur, ".rr...r.", "drrr.rkr", "dd.rrrrr", "...rrrw.", "...r.r..")
	// It runs along the back of the log and leaps down from its end
	o.squirrel = gladeCrossing{gait: gait{walk: []looks{bounding, gathered},
		rest: newLooks(fur, ".rr..r..", "rrdr.rkr", "rd.rrrr.", "dd.rrnn.", ".drrrw..", "..rrrr..")},
		stride: 2.4, stands: 54, way: []stop{{1530, -9, 5}, {1590, 4, 5}, {1690, 4, 5}, {1740, 15, 6}, {1758, 21, 0}, {1810, 38, 0}}}
	o.climb = climb{begins: 1810, long: 120, x: 44, from: 45, to: 25,
		looks: [2]*stamp{newStamp(fur, ".r..", "rkr.", ".rw.", "rrr.", ".rr.", "r.dd", ".ddr", ".drr"),
			newStamp(fur, ".r..", "rkr.", ".rw.", ".rrr", ".rr.", ".rdd", ".ddr", ".drr")}}
	o.atHome = peep{begins: 1935, long: 190, hidden: spot{49, 28}, out: spot{49, 27}, stands: 53,
		looks: newStamp(fur, "r.r", "krk", "rwr")}

	goose := []looks{newLooks(map[byte]frame.Color{'g': {R: 70, G: 34, B: 50}}, "g...", ".ggg", "...."),
		newLooks(map[byte]frame.Color{'g': {R: 70, G: 34, B: 50}}, "....", "gggg", ".g..")}
	for index, behind := range [...]spot{{0, 0}, {-5, -3}, {-5, 3}, {-10, -5}, {-10, 6}} {
		path := [4]spot{{-6, 27}, {14, 21}, {40, 24}, {80, 14}}
		for corner := range path {
			path[corner].x += behind.x
			path[corner].y += behind.y
		}
		o.birds = append(o.birds, flight{begins: 200 + index*3, long: 420, path: path, beat: 11, wings: goose})
	}
	black, red := frame.Color{R: 70, G: 64, B: 104}, frame.Color{R: 255, G: 40, B: 40}
	pecker := smallWings(black, red, frame.Color{R: 255, G: 250, B: 240})
	wren := smallWings(frame.Color{R: 170, G: 90, B: 40}, frame.Color{R: 255, G: 220, B: 160}, frame.Color{R: 220, G: 140, B: 70})
	o.birds = append(o.birds,
		flight{begins: 2590, long: 80, path: [4]spot{{-4, 30}, {16, 36}, {34, 40}, {42, 34}}, beat: 4, wings: pecker},
		flight{begins: 2880, long: 90, path: [4]spot{{42, 34}, {30, 38}, {14, 22}, {-5, 26}}, beat: 4, wings: pecker},
		flight{begins: 3130, long: 200, path: [4]spot{{70, 34}, {46, 38}, {24, 18}, {-7, 20}}, beat: 6, wings: wideWings(
			frame.Color{R: 150, G: 160, B: 200}, frame.Color{R: 240, G: 170, B: 180}, frame.Color{R: 214, G: 220, B: 240})},
		flight{begins: 1090, long: 230, path: [4]spot{{-4, 34}, {80, 20}, {50, 58}, {-4, 38}}, beat: 3, wings: wren},
		flight{begins: 1115, long: 230, path: [4]spot{{-4, 36}, {80, 24}, {50, 60}, {-4, 34}}, beat: 3, wings: wren},
	)
	// It keeps its bill to the bark
	clinging := newStamp(map[byte]frame.Color{'k': black, 'r': red, 'w': {R: 255, G: 250, B: 240}, 'g': {R: 200, G: 200, B: 200}},
		"..rr.", ".kwkg", ".kww.", "kwkw.", "kkw..", "kr...")
	o.woodpecker = perching{begins: 2670, long: 210, x: 40, y: 31, looks: looks{right: clinging, left: clinging}}

	o.spider = spider{x: 34, top: 12, shortest: 3, longest: 15, period: 1800, begins: 500, color: frame.Color{R: 70, G: 26, B: 24}}
	o.butterflies = []butterfly{{x: 34, y: 47, reachX: 9, reachY: 4, periodX: 900, periodY: 720, color: frame.Color{R: 255, G: 90, B: 40}}}

	teal, rose := frame.Color{R: 40, G: 255, B: 190}, frame.Color{R: 255, G: 90, B: 200}
	o.mushrooms = []gladeMushroom{
		{looks: smallMushroom(teal), x: 1, stands: 48, light: teal, period: 240},
		{looks: tallMushroom(teal), x: 10, stands: 49, light: teal, period: 300, begins: 80},
	}
	ringed := newStamp(capInks(rose), ".c.", "ccc", ".s.")
	// The ring, seen from the side as an ellipse, brightens all the way round
	for index, at := range [...][2]int{{25, 53}, {31, 52}, {37, 53}, {39, 56}, {34, 59}, {27, 59}, {22, 56}} {
		o.mushrooms = append(o.mushrooms, gladeMushroom{looks: ringed, x: at[0], stands: at[1], light: scaled(rose, 170),
			period: 360, begins: 360 - index*360/7})
	}
}

// hideCreatures puts in the three that are seen only by who looks closely.
func (o *amberOak) hideCreatures() {
	// The Shufflet lies under fallen leaves until it gets up and goes a few steps, leaves and all.
	inks := map[byte]frame.Color{'o': {R: 236, G: 110, B: 24}, 'y': {R: 250, G: 170, B: 40}, 'd': {R: 170, G: 56, B: 26},
		'e': {R: 210, G: 255, B: 240}, 'f': {R: 90, G: 170, B: 190}}
	o.shufflet = gladeCrossing{stride: 1, stands: 62, way: []stop{{1290, 9, 0}, {1360, 16, 0}, {1430, 16, 0}, {1520, 7, 0}},
		gait: gait{
			walk: []looks{newLooks(inks, "..yo..", ".oydo.", "oydeoe", "f...f."), newLooks(inks, "..yo..", ".oydo.", "oydeoe", ".f.f..")},
			rest: newLooks(inks, "......", "..yo..", ".oydo.", "oydoyo"),
		}}
	// The Crookle is blue, carries one curled horn before it and creeps along the bough.
	horned := map[byte]frame.Color{'b': {R: 70, G: 110, B: 220}, 'l': {R: 140, G: 190, B: 255}, 'h': {R: 255, G: 226, B: 190}}
	o.crookle = gladeCrossing{stride: 1.5, stands: 53, way: []stop{{2860, 37, 38}, {2940, 30, 41}, {3010, 30, 41}, {3090, 37, 38}},
		gait: gait{
			walk: []looks{newLooks(horned, "....hh", ".ll..h", "bbbbh."), newLooks(horned, "....hh", "..ll.h", ".bbbh.")},
			rest: newLooks(horned, "....hh", ".ll..h", "bbbbh."),
		}}
	// The Vesperkite is a lilac diamond with a tail of beads, and slips by before the sun.
	kite := map[byte]frame.Color{'v': {R: 170, G: 90, B: 230}, 'k': {R: 60, G: 20, B: 80}, 'b': {R: 90, G: 200, B: 220}}
	o.vesperkite = flight{begins: 3390, long: 170, path: [4]spot{{-5, 34}, {14, 22}, {22, 32}, {31, 16}}, beat: 12,
		wings: []looks{newLooks(kite, ".....v.", "b...vkv", ".b.b.v.", "..b...."), newLooks(kite, ".....v.", "..b.vkv", ".b.b.v.", "b......")}}
}

func (o *amberOak) draw(f *frame.Frame, step int) {
	air := o.airAt(step)
	o.drawStill(f, &air)
	for index := range o.birds[:5] {
		o.birds[index].draw(f, o.glade, &air, 0)
	}
	o.vesperkite.draw(f, o.glade, &air, 0)
	o.stag.draw(f, o.glade, &air)
	o.bushes[1].draw(f, o.glade, &air)
	for index := range o.mushrooms {
		o.mushrooms[index].draw(f, o.glade, &air)
	}
	o.squirrel.draw(f, o.glade, &air)
	o.climb.draw(f, o.glade, &air)
	o.atHome.draw(f, o.glade, &air)
	o.badger.draw(f, o.glade, &air)
	o.bushes[0].draw(f, o.glade, &air)
	o.shufflet.draw(f, o.glade, &air)
	o.drawBlades(f, o.blades, &air, 0, frame.Height+3)
	for index := range o.birds[5:] {
		o.birds[5+index].draw(f, o.glade, &air, frame.Height)
	}
	o.woodpecker.draw(f, o.glade, &air)
	o.crookle.draw(f, o.glade, &air)
	o.canopy.draw(f, o.glade, &air)
	o.spider.draw(f, &air)
	for index := range o.leaves {
		o.leaves[index].draw(f, &air)
	}
	for index := range o.butterflies {
		o.butterflies[index].draw(f, &air)
	}
	for index := range o.motes {
		o.motes[index].draw(f, o.glade, &air)
	}
}

package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// kingfisherBrookSteps is three minutes.
const kingfisherBrookSteps = 5400

// kingfisherBrook is a glade at noon in summer: a brook runs across it from a sunny meadow's edge, under the bough
// of an old willow where a kingfisher fishes, with birches on the far bank.
type kingfisherBrook struct {
	*glade
	// isWater tells where the brook shows, which is where fish swim.
	isWater     [frame.Width * frame.Height]bool
	canopy      canopy
	fronds      []gladeFrond
	bushes      [3]sunlitBush
	blades      []blade
	mushrooms   []gladeMushroom
	glints      []glint
	fish        []swimmer
	leaps       []gladeLeap
	deer        gladeCrossing
	ducks       []gladeCrossing
	hedgehog    gladeCrossing
	birds       []flight
	kingfisher  []perching
	dives       []splash
	loopling    gladeCrossing
	skerrit     peep
	nib         peep
	butterflies []butterfly
	petals      []gladeDrifter
	motes       []mote
	spider      spider
}

const brookHorizon = 25

// brookBanks are the first row of the water in a column, and the first row of the bank below it.
func brookBanks(x int) (far, near int) {
	along := float64(x)
	return int(35.5 + 1.2*math.Sin(along*0.13+0.6) + 0.6*math.Sin(along*0.41)),
		int(51.5 + 2.2*math.Sin(along*0.075+2.2) + 0.7*math.Sin(along*0.5))
}

func newKingfisherBrook() forestBackground {
	painting := newGladePainting(kingfisherBrookSteps, brookHorizon, 236, frame.Color{R: 210, G: 230, B: 130},
		frame.Color{R: 36, G: 50, B: 58}, frame.Color{R: 152, G: 146, B: 92})
	made := &kingfisherBrook{}
	paintBrookMeadow(painting)
	paintBrookBanks(painting)
	birch := frame.Color{R: 214, G: 206, B: 186}
	for _, tree := range []gladeTrunk{
		{x: 5.5, width: 3, foot: 34, lean: -1.5, spread: 0.6, color: birch},
		{x: 13, width: 2, foot: 32, lean: 1.8, spread: 0.4, color: birch},
	} {
		painting.paintTrunk(&tree, 1)
		// The dark marks of a birch
		for y := 3; y < tree.foot; y += 4 {
			painting.upright(int(tree.middle(y))-y/4%2, y, tree.foot, frame.Color{R: 50, G: 44, B: 44})
		}
	}
	paintBrook(painting)
	bark := frame.Color{R: 128, G: 104, B: 74}
	painting.paintTrunk(&gladeTrunk{x: 57, width: 9, foot: 54, lean: -3, spread: 3, color: bark}, -1)
	for along := range 40 {
		// The bough, thinner and lower towards its end
		y := 11 + int(2.4*math.Sin(float64(along)*0.09))
		for thick := range 3 - along/16 {
			painting.upright(54-along, y+thick, 54, scaled(bark, 270-60*thick))
		}
	}
	for along := range 9 {
		// The perch of the kingfisher
		painting.upright(52-along, 28+along/4, 54, scaled(bark, 280))
	}
	painting.slantShafts(-0.3, 52, func(x, y int) float64 {
		if painting.made.standsAt[y*frame.Width+x] == 54 {
			return 0
		}
		return 0.22
	})

	made.glade = painting.finish()
	for x := range frame.Width {
		far, near := brookBanks(x)
		for y := far; y < near; y++ {
			made.isWater[y*frame.Width+x] = int(made.standsAt[y*frame.Width+x]) == y
		}
	}
	random := dice(7151)
	made.plantBanks(&random)
	made.growWillow(&random)
	made.settleWater(&random)
	made.settleAnimals()
	made.hideCreatures()
	made.motes = scatterMotes(&random, 10, 10, 14, 50, 50)
	for index, period := range [...]int{900, 1080, 1350, 1800} {
		made.petals = append(made.petals, gladeDrifter{x: 20 + 12*float32(index), top: 14, ground: 40 + 5*index,
			period: period, begins: index * 310, color: frame.Color{R: 180, G: 230, B: 70}})
	}
	return made
}

// paintBrookMeadow paints what lies behind the far bank: a little sky, the edge of the wood and a meadow in the sun.
func paintBrookMeadow(painting *gladePainting) {
	for x := range frame.Width {
		crowns := 9 + 5*math.Sin(float64(x)*0.21+1) + 2.5*math.Sin(float64(x)*0.57)
		nearer := 17 + 3*math.Sin(float64(x)*0.33) + 1.6*math.Sin(float64(x)*0.8+2)
		meadow := 24 + int(1.3*math.Sin(float64(x)*0.17+4)+0.8*math.Sin(float64(x)*0.7))
		for y := range brookHorizon + 12 {
			mass := painting.made.leaves.at(x*520, y*520) / 52
			color := mixed(frame.Color{R: 22, G: 76, B: 150}, frame.Color{R: 58, G: 104, B: 126}, clampUnit(float32(y)/16))
			switch {
			case y >= meadow:
				// Bright in the middle, with the shadow of the wood on either side and flowers in the grass
				aside := clampUnit(float32(math.Abs(float64(x)-31)) / 30)
				color = mixed(frame.Color{R: 146, G: 140, B: 34}, frame.Color{R: 40, G: 92, B: 30}, clampUnit(float32(y-meadow)/14+aside*0.75))
				if y > meadow && (x*7+y*19)%41 == 0 {
					color = frame.Color{R: 226, G: 150, B: 120}
				}
				if mass%2 == 0 {
					color = scaled(color, 212)
				}
			case float64(y) > nearer:
				color = scaled(frame.Color{R: 38, G: 98, B: 36}, 136+mass*32)
			case float64(y) > crowns:
				color = scaled(frame.Color{R: 36, G: 92, B: 76}, 160+mass*26)
			}
			painting.distance(x, y, color)
		}
	}
}

func paintBrookBanks(painting *gladePainting) {
	random := dice(377)
	for x := range frame.Width {
		far, near := brookBanks(x)
		for y := 31 + int(1.4*math.Sin(float64(x)*0.3)); y < far; y++ {
			color := frame.Color{R: 74, G: 158, B: 48}
			if random.roll() < 0.3 {
				color = frame.Color{R: 44, G: 112, B: 40}
			}
			if y == far-1 {
				color = frame.Color{R: 104, G: 82, B: 48}
			}
			painting.ground(x, y, color)
		}
		for y := near; y < frame.Height; y++ {
			color := frame.Color{R: 56, G: 150, B: 40}
			grain := random.roll()
			switch {
			case y == near:
				color = frame.Color{R: 150, G: 190, B: 70}
			case y == near+1 && grain < 0.6:
				color = frame.Color{R: 104, G: 82, B: 48}
			case grain < 0.3:
				color = frame.Color{R: 30, G: 104, B: 36}
			case grain > 0.9:
				color = frame.Color{R: 120, G: 190, B: 50}
			}
			painting.ground(x, y, color)
		}
	}
}

// paintBrook paints the water, which shows what stands behind it upside down, and the stones across it.
func paintBrook(painting *gladePainting) {
	for x := range frame.Width {
		far, near := brookBanks(x)
		for y := far; y < near; y++ {
			depth := float32(y-far) / float32(near-far)
			mirrored := painting.lit.At(x, max(0, 2*far-y-1-(y-far)/2))
			color := mixed(frame.Color{R: 24, G: 150, B: 160}, frame.Color{R: 14, G: 96, B: 150}, depth)
			color = mixed(color, mirrored, 0.34-0.2*depth)
			painting.ground(x, y, color)
		}
	}
	stone := newStamp(map[byte]frame.Color{'l': {R: 255, G: 250, B: 220}, 'm': {R: 214, G: 204, B: 184}, 'd': {R: 96, G: 96, B: 100},
		'g': {R: 90, G: 160, B: 60}}, ".lllg.", "lmmmmg", ".dddd.")
	for _, at := range [...][2]int{{24, 36}, {29, 41}, {22, 46}} {
		for _, pixel := range stone.pixels {
			painting.upright(at[0]+int(pixel.x), at[1]+int(pixel.y), at[1]+stone.height-1, pixel.c)
		}
	}
}

func (b *kingfisherBrook) plantBanks(random *dice) {
	inks := map[byte]frame.Color{'r': {R: 255, G: 44, B: 24}, 'd': {R: 170, G: 16, B: 20}, 'w': {R: 255, G: 250, B: 226},
		'y': {R: 255, G: 200, B: 20}, 'p': {R: 240, G: 90, B: 210}, 'l': {R: 255, G: 170, B: 236}, 'c': {R: 130, G: 76, B: 34}}
	poppy, daisy := newStamp(inks, "r.r", "rrr", ".d."), newStamp(inks, ".w.", "wyw", ".w.")
	foxglove := newStamp(inks, ".l.", "pl.", ".pl", "pp.", ".pp")
	reedMace := newStamp(inks, "c", "c", "c")
	leaf := frame.Color{R: 70, G: 190, B: 50}
	for _, flower := range [...]struct {
		x, foot, height int
		kind            *stamp
	}{
		{3, 64, 4, foxglove}, {8, 66, 5, foxglove}, {21, 62, 3, poppy}, {26, 65, 4, poppy}, {17, 66, 3, daisy}, {31, 62, 2, daisy},
		{36, 65, 4, daisy}, {42, 63, 3, poppy}, {48, 66, 5, poppy}, {52, 63, 2, daisy}, {59, 66, 4, daisy},
		{44, 36, 6, reedMace}, {47, 37, 8, reedMace}, {50, 36, 5, reedMace},
	} {
		b.blades = append(b.blades, b.newBlade(flower.x, flower.foot, flower.height, leaf, flower.kind))
	}
	for x := 1; x < frame.Width; x += 3 {
		b.blades = append(b.blades, b.newBlade(x+int(random.roll()*2), 58+int(random.roll()*8), 2+int(random.roll()*3), leaf, nil))
	}
	for x := 41; x < 53; x += 2 {
		b.blades = append(b.blades, b.newBlade(x, 36, 4+int(random.roll()*4), frame.Color{R: 90, G: 180, B: 60}, nil))
	}
}

// gladeFrond is a hanging branch of the willow. It swings from where it hangs.
type gladeFrond struct {
	x, top, lag int
	leaves      []frame.Color
}

func (d *gladeFrond) draw(f *frame.Frame, g *glade, air *gladeAir) {
	swing := 2.4 * sway(air.step, d.lag)
	light := 150 + g.lightAt(air, d.x*330, d.top*330)*106>>8
	for down, leaf := range d.leaves {
		share := float32(down) / float32(len(d.leaves))
		layBetween(f, float32(d.x)+swing*share*share, d.top+down, scaled(leaf, light), 256)
	}
}

func (b *kingfisherBrook) growWillow(random *dice) {
	inks := []frame.Color{{R: 186, G: 224, B: 60}, {R: 110, G: 190, B: 44}, {R: 48, G: 132, B: 40}, {R: 18, G: 78, B: 34}}
	b.canopy.reach = 1.2
	for _, at := range [...]spot{{0, 1}, {6, -1}, {22, 0}, {29, 1}, {36, 0}, {43, 1}, {50, 0}, {57, 1}, {63, 2},
		{33, 5}, {40, 6}, {47, 5}, {62, 8}, {55, 6}} {
		b.canopy.tufts = append(b.canopy.tufts, newTuft(random, int(at.x), int(at.y), 3.4, -0.5, inks))
	}
	for index, x := range [...]int{17, 20, 24, 28, 33, 38, 42, 47} {
		hanging := gladeFrond{x: x, top: 13 - index/3, lag: x * 31}
		for down := range 6 + int(random.roll()*7) {
			// Leaves alternate along it, and it is lightest at its tip
			hanging.leaves = append(hanging.leaves, mixed(inks[2-down%2], inks[0], float32(down)/14))
		}
		b.fronds = append(b.fronds, hanging)
	}
	bushInks := []frame.Color{{R: 170, G: 220, B: 60}, {R: 70, G: 168, B: 46}, {R: 28, G: 104, B: 38}, {R: 12, G: 58, B: 28}}
	b.bushes = [3]sunlitBush{
		newBush(23, 0, 35, 9, 7, -0.5, bushInks, 890),
		newBush(29, 1, 61, 10, 8, -0.5, bushInks, 3480),
		newBush(31, 62, 60, 7, 7, -0.5, bushInks, 4110),
	}
}

// glint is a gleam that the current carries along a row of the water.
type glint struct {
	row, length    int
	period, begins int
	cover          int
}

func (b *kingfisherBrook) drawGlint(f *frame.Frame, each *glint, air *gladeAir) {
	const reach = frame.Width + 12
	x := float32((air.step+each.begins)%each.period)*reach/float32(each.period) - 8
	left := int(x+8) - 8
	for along := range each.length {
		at := each.row*frame.Width + left + along
		if column := left + along; column >= 0 && column < frame.Width && b.isWater[at] {
			glow(f, column, each.row, frame.Color{R: 150, G: 236, B: 230}, each.cover)
		}
	}
}

// swimmer is a fish that swims under the water from the left to the right and back again.
type swimmer struct {
	middle, reach  float32
	row            int
	period, begins int
	looks          []looks
}

func (b *kingfisherBrook) drawSwimmer(f *frame.Frame, each *swimmer, air *gladeAir) {
	turn := (air.step + each.begins) % each.period * wholeTurn / each.period
	picture := each.looks[air.step/9%len(each.looks)].facing(cosTurn(turn) < 0)
	left := int(each.middle+each.reach*sinTurn(turn)+64.5) - 64 - picture.width/2
	top := each.row + int(1.4*sinTurn(3*turn)+8.5) - 8
	for _, pixel := range picture.pixels {
		x, y := left+int(pixel.x), top+int(pixel.y)
		if x >= 0 && x < frame.Width && b.isWater[y*frame.Width+x] {
			lay(f, x, y, pixel.c, 190)
		}
	}
}

// splash is a ring that spreads on the water from a spot where something went in or came out, and drops in the air.
type splash struct {
	begins int
	x, row int
}

const splashing = 54

func (b *kingfisherBrook) drawSplash(f *frame.Frame, each *splash, air *gladeAir) {
	since := air.step - each.begins
	if since < 0 || since >= splashing {
		return
	}
	foam := frame.Color{R: 216, G: 255, B: 250}
	spread := float32(since) / splashing
	for part := range 20 {
		turn := part * wholeTurn / 20
		x := int(float32(each.x) + (1+7*spread)*cosTurn(turn) + 0.5)
		y := int(float32(each.row) + (0.4+2.2*spread)*sinTurn(turn) + 0.5)
		if x >= 0 && x < frame.Width && b.isWater[y*frame.Width+x] {
			glow(f, x, y, foam, int(190*(1-spread)))
		}
	}
	const flying = 20
	if since < flying {
		for drop := -2; drop <= 2; drop++ {
			along := float32(since) / flying
			height := (5 - float32(drop*drop)*0.6) * 4 * along * (1 - along)
			f.Set(each.x+int(float32(drop)*(0.6+1.6*along)+8.5)-8, each.row-int(height+0.5), foam)
		}
	}
}

// gladeLeap is a fish that jumps clear of the water, with a splash as it leaves and another as it falls back.
type gladeLeap struct {
	out, in splash
	height  float32
	rising  *stamp
	level   *stamp
	falling *stamp
}

const leaping = 44

func newLeap(begins, from, to, row int, height float32) gladeLeap {
	inks := map[byte]frame.Color{'o': {R: 255, G: 130, B: 30}, 'w': {R: 255, G: 240, B: 200}, 'r': {R: 255, G: 70, B: 30},
		'k': {R: 40, G: 10, B: 10}}
	return gladeLeap{
		out: splash{begins: begins, x: from, row: row}, in: splash{begins: begins + leaping, x: to, row: row}, height: height,
		rising:  newStamp(inks, "...oo", "..ook", ".oow.", "row..", "rr..."),
		level:   newStamp(inks, "r.ooo.", ".roooo", "r.www."),
		falling: newStamp(inks, "rr...", "roo..", ".ooo.", "..wok", "...wo"),
	}
}

func (b *kingfisherBrook) drawLeap(f *frame.Frame, each *gladeLeap, air *gladeAir) {
	b.drawSplash(f, &each.out, air)
	b.drawSplash(f, &each.in, air)
	since := air.step - each.out.begins
	if since < 0 || since >= leaping {
		return
	}
	along := float32(since) / leaping
	picture := each.level
	if along < 0.36 {
		picture = each.rising
	} else if along > 0.64 {
		picture = each.falling
	}
	x := float32(each.out.x) + float32(each.in.x-each.out.x)*along
	y := float32(each.out.row) - each.height*4*along*(1-along)
	picture.draw(f, int(x+0.5)-2, int(y+0.5)-2)
}

func (b *kingfisherBrook) settleWater(random *dice) {
	periods := [...]int{540, 600, 675, 900, 1080}
	for index := range 13 {
		period := periods[index%len(periods)]
		b.glints = append(b.glints, glint{row: 36 + index, length: 2 + index%4, period: period,
			begins: int(random.roll() * float32(period)), cover: 44 + index%3*34})
	}
	inks := map[byte]frame.Color{'o': {R: 255, G: 120, B: 30}, 'w': {R: 255, G: 226, B: 170}, 'g': {R: 240, G: 200, B: 60},
		't': {R: 200, G: 70, B: 30}}
	orange := []looks{newLooks(inks, "t.oo..", ".toooo", "..ww.."), newLooks(inks, "..oo..", "ttoooo", "..ww..")}
	golden := []looks{newLooks(inks, "g.gg.", ".gggw"), newLooks(inks, "..gg.", "ggggw")}
	b.fish = []swimmer{
		{middle: 36, reach: 17, row: 45, period: 1080, looks: orange},
		{middle: 24, reach: 21, row: 39, period: 1350, begins: 500, looks: golden},
		{middle: 21, reach: 19, row: 48, period: 1800, begins: 900, looks: golden},
	}
	b.leaps = []gladeLeap{newLeap(640, 34, 46, 45, 12), newLeap(2390, 18, 6, 44, 10), newLeap(4300, 36, 48, 47, 13)}
	b.leaps[1].rising, b.leaps[1].falling = mirrored(b.leaps[1].rising), mirrored(b.leaps[1].falling)
	b.leaps[1].level = mirrored(b.leaps[1].level)
}

func (b *kingfisherBrook) settleAnimals() {
	b.deer = gladeCrossing{gait: roeGait(), stride: 2, stands: 34, way: []stop{{960, -13, 0}, {1180, 15, 0}, {1520, 15, 0}, {1860, 66, 0}}}

	inks := map[byte]frame.Color{'g': {R: 20, G: 170, B: 100}, 'b': {R: 170, G: 124, B: 84}, 'y': {R: 255, G: 190, B: 20},
		'w': {R: 255, G: 250, B: 240}, 's': {R: 110, G: 76, B: 56}, 'd': {R: 255, G: 220, B: 80}, 'k': {R: 70, G: 46, B: 20}}
	drake := newLooks(inks, ".....gg.", ".....ggy", "s...ww..", "sbbbbbb.", ".bbbbb..")
	duckling := newLooks(inks, "..d.", ".kdy", "ddd.")
	b.ducks = []gladeCrossing{{gait: gait{walk: []looks{drake}}, stride: 1, stands: 45, way: []stop{{2610, 66, 0}, {3250, -10, 0}}}}
	for index := range 3 {
		behind := 70 + 48*index
		b.ducks = append(b.ducks, gladeCrossing{gait: gait{walk: []looks{duckling}}, stride: 1, stands: 45 + index%2,
			way: []stop{{2610 + behind, 66, 0}, {3250 + behind, -10, 0}}})
	}

	spines := map[byte]frame.Color{'s': {R: 150, G: 104, B: 66}, 'l': {R: 220, G: 176, B: 120}, 'f': {R: 240, G: 200, B: 150},
		'k': {R: 30, G: 14, B: 10}}
	body := func(legs string) looks { return newLooks(spines, "..lsl...", ".slsls..", "slslsff.", "slslskfk", legs) }
	b.hedgehog = gladeCrossing{stride: 1.2, stands: 61, way: []stop{{3550, -8, 0}, {3750, 20, 0}, {3850, 20, 0}, {4180, 66, 0}},
		gait: gait{walk: []looks{body(".f..f..."), body("..f..f..")}, rest: body(".f..f...")}}

	blue, chest := frame.Color{R: 0, G: 150, B: 255}, frame.Color{R: 255, G: 120, B: 20}
	halcyon := smallWings(blue, chest, frame.Color{R: 60, G: 226, B: 255})
	swallow := smallWings(frame.Color{R: 50, G: 70, B: 200}, frame.Color{R: 255, G: 236, B: 220}, frame.Color{R: 30, G: 40, B: 140})
	dove := wideWings(frame.Color{R: 236, G: 232, B: 224}, frame.Color{R: 255, G: 210, B: 200}, frame.Color{R: 200, G: 206, B: 220})
	b.birds = []flight{
		{begins: 60, long: 110, path: [4]spot{{68, 40}, {56, 42}, {50, 34}, {46, 27}}, beat: 3, wings: halcyon},
		// It dives and comes up again with a fish, twice
		{begins: 470, long: 26, path: [4]spot{{46, 27}, {42, 28}, {38, 36}, {37, 45}}, beat: 3, wings: halcyon},
		{begins: 506, long: 60, path: [4]spot{{37, 45}, {34, 34}, {40, 26}, {46, 27}}, beat: 3, wings: halcyon},
		{begins: 2060, long: 26, path: [4]spot{{46, 27}, {40, 28}, {33, 36}, {32, 47}}, beat: 3, wings: halcyon},
		{begins: 2096, long: 170, path: [4]spot{{32, 47}, {28, 30}, {10, 40}, {-5, 38}}, beat: 3, wings: halcyon},
		{begins: 1240, long: 220, path: [4]spot{{-4, 18}, {24, 2}, {30, 40}, {68, 14}}, beat: 5, wings: swallow},
		{begins: 1275, long: 220, path: [4]spot{{-4, 24}, {20, 6}, {36, 46}, {68, 20}}, beat: 5, wings: swallow},
		{begins: 3300, long: 260, path: [4]spot{{-4, 30}, {90, 46}, {60, 0}, {-6, 16}}, beat: 5, wings: swallow},
		{begins: 4560, long: 300, path: [4]spot{{70, 20}, {44, 26}, {24, 10}, {-6, 24}}, beat: 7, wings: dove},
	}
	perched := newLooks(map[byte]frame.Color{'b': blue, 'l': {R: 80, G: 230, B: 255}, 'r': chest, 'k': {R: 16, G: 16, B: 30},
		'w': {R: 255, G: 250, B: 240}}, ".lbb..", ".brkkk", ".lbw..", "lbrr..", "b.r...")
	b.kingfisher = []perching{{begins: 170, long: 300, x: 43, y: 24, looks: perched}, {begins: 566, long: 1494, x: 43, y: 24, looks: perched}}
	b.dives = []splash{{begins: 494, x: 37, row: 44}, {begins: 2084, x: 32, row: 45}}

	b.spider = spider{x: 60, top: 12, shortest: 4, longest: 17, period: 1800, begins: 200, color: frame.Color{R: 110, G: 50, B: 30}}
	b.butterflies = []butterfly{
		{x: 14, y: 53, reachX: 9, reachY: 4, periodX: 1080, periodY: 675, color: frame.Color{R: 255, G: 240, B: 220}},
		{x: 38, y: 55, reachX: 11, reachY: 4, periodX: 1350, periodY: 900, color: frame.Color{R: 90, G: 150, B: 255}},
	}
	violet, lime := frame.Color{R: 220, G: 90, B: 255}, frame.Color{R: 150, G: 255, B: 70}
	b.mushrooms = []gladeMushroom{
		{looks: tallMushroom(violet), x: 11, stands: 60, light: violet, period: 270},
		{looks: smallMushroom(violet), x: 17, stands: 62, light: violet, period: 200, begins: 50},
		{looks: smallMushroom(lime), x: 48, stands: 56, light: lime, period: 225, begins: 30},
		{looks: tallMushroom(lime), x: 52, stands: 59, light: lime, period: 300, begins: 120},
	}
}

// roeGait is a roe deer. While it waits it drinks.
func roeGait() gait {
	inks := map[byte]frame.Color{'d': {R: 226, G: 130, B: 58}, 's': {R: 160, G: 82, B: 34}, 'w': {R: 255, G: 236, B: 206},
		'k': {R: 30, G: 14, B: 10}}
	body := func(legs, feet string) looks {
		return newLooks(inks,
			".........s.s.",
			".........ddd.",
			".........dkdd",
			".........dd.k",
			"wdddddddddd..",
			"wddwddwdddd..",
			".ddddddddd...",
			".sddwwwwds...",
			legs, legs, feet)
	}
	return gait{
		walk: []looks{body(".s.d...d.s...", ".s.d...d.s..."), body("..sd...ds....", ".s..d.d..s..."),
			body("..ds...sd....", "..ds...sd...."), body("..sd...ds....", ".s..d.d..s...")},
		rest: newLooks(inks,
			"wdddddddd....",
			"wddwddwddd...",
			".ddddddddd...",
			".sddwwwwddd..",
			".s.d...d.dds.",
			".s.d...d.ddds",
			".s.d...d.s.dk"),
	}
}

// hideCreatures puts in the three that are seen only by who looks closely.
func (b *kingfisherBrook) hideCreatures() {
	// The Loopling is a hoop with one eye, which rolls along the bough.
	inks := map[byte]frame.Color{'b': {R: 110, G: 120, B: 255}, 'e': {R: 255, G: 240, B: 120}}
	rolling := []looks{newLooks(inks, ".be.", "b..b", "b..b", ".bb."), newLooks(inks, ".bb.", "b..e", "b..b", ".bb."),
		newLooks(inks, ".bb.", "b..b", "b..b", ".be."), newLooks(inks, ".bb.", "b..b", "e..b", ".bb.")}
	b.loopling = gladeCrossing{gait: gait{walk: rolling, rest: rolling[0]}, stride: 1.6, stands: 10,
		way: []stop{{3700, 52, 0}, {3860, 25, 0}, {3950, 25, 0}, {4090, 52, 0}}}
	// The Skerrit lifts a striped snout and two flat horns out of the brook.
	b.skerrit = peep{begins: 1660, long: 170, hidden: spot{6, 47}, out: spot{6, 42}, stands: 46,
		looks: newStamp(map[byte]frame.Color{'h': {R: 255, G: 180, B: 60}, 't': {R: 40, G: 230, B: 190}, 'o': {R: 230, G: 90, B: 40},
			'k': {R: 20, G: 20, B: 40}}, "hh..", ".ttt", "tkto", ".tot", "tttt")}
	// The Nib is a cone with a stripe, and looks over the stone in the middle of the brook.
	b.nib = peep{begins: 4900, long: 160, hidden: spot{30, 42}, out: spot{30, 38}, stands: 42,
		looks: newStamp(map[byte]frame.Color{'r': {R: 240, G: 70, B: 110}, 's': {R: 250, G: 230, B: 190}, 'k': {R: 30, G: 10, B: 40}},
			"..r.", ".ss.", ".rr.", "krkr", "rrrr")}
}

func (b *kingfisherBrook) draw(f *frame.Frame, step int) {
	air := b.airAt(step)
	b.drawStill(f, &air)
	for index := range b.glints {
		b.drawGlint(f, &b.glints[index], &air)
	}
	for index := range b.fish {
		b.drawSwimmer(f, &b.fish[index], &air)
	}
	b.deer.draw(f, b.glade, &air)
	b.bushes[0].draw(f, b.glade, &air)
	b.drawBlades(f, b.blades, &air, 0, 40)
	b.nib.draw(f, b.glade, &air)
	b.skerrit.draw(f, b.glade, &air)
	for index := range b.ducks {
		b.ducks[index].draw(f, b.glade, &air)
	}
	for index := range b.leaps {
		b.drawLeap(f, &b.leaps[index], &air)
	}
	for index := range b.dives {
		b.drawSplash(f, &b.dives[index], &air)
	}
	for index := range b.mushrooms {
		b.mushrooms[index].draw(f, b.glade, &air)
	}
	b.hedgehog.draw(f, b.glade, &air)
	for index := range b.bushes[1:] {
		b.bushes[1+index].draw(f, b.glade, &air)
	}
	b.drawBlades(f, b.blades, &air, 41, frame.Height+3)
	for index := range b.birds {
		b.birds[index].draw(f, b.glade, &air, 53)
	}
	for index := range b.kingfisher {
		b.kingfisher[index].draw(f, b.glade, &air)
	}
	for index := range b.fronds {
		b.fronds[index].draw(f, b.glade, &air)
	}
	b.canopy.draw(f, b.glade, &air)
	b.loopling.draw(f, b.glade, &air)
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

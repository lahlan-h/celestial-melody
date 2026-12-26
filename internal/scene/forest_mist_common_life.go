package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// What moves in the forests of old giants in the mist. Every motion is told how many times it is to happen in a
// loop, a whole number, so that every one of them is back where it began when the loop closes.

// mistTurn is the angle, in units of wholeTurn, of something that turns the given number of times in a loop.
func mistTurn(step, times, loop int) int { return step * times * wholeTurn / loop }

// mistPulse swells and sinks between 0 and 1 the given number of times in a loop.
func mistPulse(step, times, loop, begins int) float32 {
	return 0.5 - 0.5*cosTurn(mistTurn(step, times, loop)+begins)
}

// mistWind is how far the air leans a plant, from -1 to 1. It comes to each a little later than to the last.
func mistWind(step, loop, begins int) float32 {
	return 0.6*sinTurn(mistTurn(step, loop/300, loop)-begins) + 0.4*sinTurn(mistTurn(step, loop/129, loop)-2*begins)
}

// draw paints the plant as it stands when it leans by so many LEDs at its far end.
func (p *mistPlant) draw(f *frame.Frame, lean float32) {
	push := int(lean * 256)
	for index := range p.leaves {
		leaf := &p.leaves[index]
		// Half an LED is added so that the shift rounds to the nearest one on both sides
		f.Set(int(leaf.x)+(int(leaf.bend)*push+1<<15)>>16, int(leaf.y), leaf.c)
	}
}

// mistRustle is something pushing through a plant.
type mistRustle struct {
	// plant is the plant's place in the forest's list.
	plant         int
	begins, lasts int
}

// drawMistPlants draws a forest's plants in the wind, and shakes those that something is moving through.
func drawMistPlants(f *frame.Frame, plants []*mistPlant, rustles []mistRustle, sway float32, step, loop int) {
	for index, plant := range plants {
		lean := sway * mistWind(step, loop, index*170)
		for _, rustle := range rustles {
			if since := step - rustle.begins; rustle.plant == index && since >= 0 && since < rustle.lasts {
				lean += 2.4 * surge(since, 6, rustle.lasts) * sinTurn(since*wholeTurn/9)
			}
		}
		plant.draw(f, lean)
	}
}

func (b *mistBank) draw(f *frame.Frame, step, loop int) {
	drift := step * b.drifts * mistBankColumns * 256 / loop
	whole, part := drift>>8, drift&255
	red, green, blue := int(b.color.R), int(b.color.G), int(b.color.B)
	for index := range b.veiled {
		veiled := &b.veiled[index]
		row := &b.pattern[veiled.y]
		column := int(veiled.x) + whole
		thick := int(row[column&(mistBankColumns-1)])*(256-part) + int(row[(column+1)&(mistBankColumns-1)])*part
		cover := thick >> 8 * int(veiled.level) >> 8
		keep := 256 - cover
		pixel := (*[3]uint8)(f.Pix[veiled.offset:])
		pixel[0] = uint8((int(pixel[0])*keep + red*cover) >> 8)
		pixel[1] = uint8((int(pixel[1])*keep + green*cover) >> 8)
		pixel[2] = uint8((int(pixel[2])*keep + blue*cover) >> 8)
	}
}

// mistGaps is how much light each place in a layer of leaves lets through at one moment.
type mistGaps [mistGapPlaces]uint8

// moved is the layer when it has swayed so many sixteenths of a place.
func (g *mistGaps) moved(swayed int) (now mistGaps) {
	whole, part := swayed>>4, swayed&15
	for place := range now {
		at := place + whole
		now[place] = uint8((int(g[at&(mistGapPlaces-1)])*(16-part) + int(g[(at+1)&(mistGapPlaces-1)])*part) >> 4)
	}
	return now
}

// swayed is the two layers of leaves as they are at a step.
func (l *mistSunlight) swayed(step, loop int) (upper, lower mistGaps) {
	upperTurn, lowerTurn := mistTurn(step, l.upperSways, loop), mistTurn(step, l.lowerSways, loop)
	return l.upperGaps.moved(int(16 * (13*sinTurn(upperTurn) + 4*sinTurn(3*upperTurn)))),
		l.lowerGaps.moved(int(16 * 17 * sinTurn(lowerTurn)))
}

// drawShafts adds the light to the air. The faintest of it is added too: it falls on LEDs that are lit already,
// and to choose costs more time than to add.
func (l *mistSunlight) drawShafts(f *frame.Frame, step, loop int) {
	upper, lower := l.swayed(step, loop)
	red, green, blue := int(l.color.R), int(l.color.G), int(l.color.B)
	for index := range l.lit {
		lit := &l.lit[index]
		shine := int(upper[lit.upper]) * int(lower[lit.lower]) * int(lit.level) >> 16
		pixel := (*[3]uint8)(f.Pix[lit.offset:])
		pixel[0] = saturate(int(pixel[0]) + red*shine>>8)
		pixel[1] = saturate(int(pixel[1]) + green*shine>>8)
		pixel[2] = saturate(int(pixel[2]) + blue*shine>>8)
	}
}

// drawDapples brightens whatever the light falls on, in the colours that it has.
func (l *mistSunlight) drawDapples(f *frame.Frame, step, loop int) {
	upper, lower := l.swayed(step, loop)
	red, green, blue := int(l.color.R), int(l.color.G), int(l.color.B)
	for index := range l.lit {
		lit := &l.lit[index]
		shine := int(upper[lit.upper]) * int(lower[lit.lower]) * int(lit.level) >> 16
		pixel := (*[3]uint8)(f.Pix[lit.offset:])
		pixel[0] = saturate(int(pixel[0]) * (1<<14 + shine*red) >> 14)
		pixel[1] = saturate(int(pixel[1]) * (1<<14 + shine*green) >> 14)
		pixel[2] = saturate(int(pixel[2]) * (1<<14 + shine*blue) >> 14)
	}
}

// mistMote is a speck that drifts round a place of its own and shines now and then.
type mistMote struct {
	x, y, reachX, reachY float32
	// rounds and shines are how many times in a loop it goes round and lights up.
	rounds, shines, begins int
}

// scatterMistMotes spreads motes over the part of the panel from (left, top) to (right, bottom).
func scatterMistMotes(count int, left, top, right, bottom float32, rounds, shines int, seed dice) []mistMote {
	motes := make([]mistMote, count)
	for index := range motes {
		motes[index] = mistMote{x: left + (right-left)*seed.roll(), y: top + (bottom-top)*seed.roll(),
			reachX: 2 + 4*seed.roll(), reachY: 1.5 + 2.5*seed.roll(), rounds: rounds + index%4,
			shines: shines + index%7, begins: int(seed.roll() * wholeTurn)}
	}
	return motes
}

func drawMistMotes(f *frame.Frame, motes []mistMote, c frame.Color, level float32, step, loop int) {
	for index := range motes {
		mote := &motes[index]
		shine := mistPulse(step, mote.shines, loop, 3*mote.begins)
		if shine < 0.3 {
			continue
		}
		turn := mistTurn(step, mote.rounds, loop) + mote.begins
		glowAt(f, mote.x+mote.reachX*cosTurn(turn), mote.y+mote.reachY*sinTurn(2*turn), c, level*shine*shine)
	}
}

// mistMushroom glows from within, swelling and sinking slowly.
type mistMushroom struct {
	shape  *stamp
	x, y   int
	color  frame.Color
	pulses int
	begins int
	// reach is how far its light goes over what stands round it.
	reach int
}

// Pictures of mushrooms. Their inks are not colours of their own: R is the share of the mushroom's light that an
// LED has, and G how far it is towards white.
var (
	mistMushroomInks = map[byte]frame.Color{'o': {R: 255, G: 150}, 'c': {R: 215, G: 20}, 's': {R: 130, G: 80}}
	mistTallMushroom = newStamp(mistMushroomInks, ".cco.", "ccccc", "s.o.s", "..s..", "..s..")
	mistMushroomCap  = newStamp(mistMushroomInks, ".co.", "cccc", ".os.", ".s..")
	mistButton       = newStamp(mistMushroomInks, "co.", "ccc", ".s.")
	mistShelf        = newStamp(mistMushroomInks, "cooc", ".ss.")
)

func drawMistMushrooms(f *frame.Frame, mushrooms []mistMushroom, step, loop int) {
	for index := range mushrooms {
		mushroom := &mushrooms[index]
		pulse := 0.45 + 0.55*mistPulse(step, mushroom.pulses, loop, mushroom.begins)
		heartX, heartY := mushroom.x+mushroom.shape.width/2, mushroom.y+1
		for dy := -mushroom.reach; dy <= mushroom.reach; dy++ {
			for dx := -mushroom.reach; dx <= mushroom.reach; dx++ {
				near := (mushroom.reach+1)*(mushroom.reach+1) - dx*dx - dy*dy
				if near > 0 {
					level := 44 * pulse * float32(near) / float32((mushroom.reach+1)*(mushroom.reach+1))
					glow(f, heartX+dx, heartY+dy, mushroom.color, int(level))
				}
			}
		}
		for _, pixel := range mushroom.shape.pixels {
			lit := mixed(mushroom.color, frame.Color{R: 255, G: 255, B: 255}, float32(pixel.c.G)/255)
			f.Set(mushroom.x+int(pixel.x), mushroom.y+int(pixel.y), scaled(lit, int(float32(pixel.c.R)*pulse)))
		}
	}
}

// print draws a picture with its lowest left LED at (x, footY), behind everything painted nearer than depth.
func (p *mistPainting) print(f *frame.Frame, picture *stamp, x, footY int, isMirrored bool, depth uint8) {
	top := footY - picture.height + 1
	for _, pixel := range picture.pixels {
		column := int(pixel.x)
		if isMirrored {
			column = picture.width - 1 - column
		}
		atX, atY := x+column, top+int(pixel.y)
		if uint(atX) < frame.Width && uint(atY) < frame.Height && !p.hides(atX, atY, depth) {
			f.Set(atX, atY, pixel.c)
		}
	}
}

// mistPlace is where something is at a step of the loop.
type mistPlace struct {
	step int
	x, y float32
}

// mistTraveller is an animal on its way through the picture, from the step of its first place to that of its
// last. Its pictures face right, and it turns to face the way it goes.
type mistTraveller struct {
	way []mistPlace
	// rests is how it looks while two places of its way are the same, and moves the pictures of its gait.
	rests *stamp
	moves []*stamp
	// stride is how many LEDs it goes in one picture of its gait. If it is 0 the animal flies, along a curve, and
	// changes its picture every beat steps.
	stride float32
	beat   int
	depth  uint8
}

func (t *mistTraveller) draw(f *frame.Frame, p *mistPainting, step int) {
	last := len(t.way) - 1
	if step < t.way[0].step || step >= t.way[last].step {
		return
	}
	leg := 0
	for step >= t.way[leg+1].step {
		leg++
	}
	from, to := &t.way[leg], &t.way[leg+1]
	isMirrored := to.x < from.x
	if from.x == to.x && from.y == to.y {
		// It goes on facing the way it came
		isMirrored = leg > 0 && from.x < t.way[leg-1].x
		p.print(f, t.rests, int(from.x), int(from.y), isMirrored, t.depth)
		return
	}
	along := float32(step-from.step) / float32(to.step-from.step)
	if t.stride > 0 {
		x, y := from.x+(to.x-from.x)*along, from.y+(to.y-from.y)*along
		gone := max(x-from.x, from.x-x) + max(y-from.y, from.y-y)
		p.print(f, t.moves[int(gone/t.stride)%len(t.moves)], int(x+0.5), int(y+0.5), isMirrored, t.depth)
		return
	}
	before, after := &t.way[max(leg-1, 0)], &t.way[min(leg+2, last)]
	x := mistCurve(before.x, from.x, to.x, after.x, along)
	y := mistCurve(before.y, from.y, to.y, after.y, along)
	p.print(f, t.moves[step/t.beat%len(t.moves)], int(x+0.5), int(y+0.5), isMirrored, t.depth)
}

func drawMistTravellers(f *frame.Frame, p *mistPainting, travellers []mistTraveller, step int) {
	for index := range travellers {
		travellers[index].draw(f, p, step)
	}
}

// mistCurve goes from one value to the next so that it passes smoothly through all four.
func mistCurve(before, from, to, after, along float32) float32 {
	return from + 0.5*along*(to-before+along*(2*before-5*from+4*to-after+along*(3*(from-to)+after-before)))
}

// mistAct is something that stays where it is and is seen for a while: it goes through its pictures in turn,
// beat steps each, and begins again until its time is over.
type mistAct struct {
	begins, lasts int
	x, footY      int
	depth         uint8
	beat          int
	pictures      []*stamp
}

func drawMistActs(f *frame.Frame, p *mistPainting, acts []mistAct, step int) {
	for index := range acts {
		act := &acts[index]
		if since := step - act.begins; since >= 0 && since < act.lasts {
			p.print(f, act.pictures[since/act.beat%len(act.pictures)], act.x, act.footY, false, act.depth)
		}
	}
}

// mistDrip is a leaf that lets go of a drop of water every so often, which falls and splashes.
type mistDrip struct {
	x, fromY, toY int
	drops, begins int
}

// mistDropSteps is how long a drop gathers, falls and splashes.
const mistDropSteps = 54

func drawMistDrips(f *frame.Frame, drips []mistDrip, c frame.Color, step, loop int) {
	for index := range drips {
		drip := &drips[index]
		since := (step + drip.begins) % (loop / drip.drops)
		const gathers = 24
		falling := since - gathers
		landed := drip.fromY + falling*falling/9
		switch {
		case since >= mistDropSteps:
		case falling < 0:
			glow(f, drip.x, drip.fromY, c, 160*since/gathers)
		case landed < drip.toY:
			glow(f, drip.x, landed, c, 210)
			glow(f, drip.x, landed-1, c, 70)
		default:
			fades := 200 * (mistDropSteps - since) / mistDropSteps
			glow(f, drip.x, drip.toY, c, fades)
			glow(f, drip.x-1, drip.toY-1, c, fades/2)
			glow(f, drip.x+1, drip.toY-1, c, fades/2)
		}
	}
}

// newMistGait makes the pictures of an animal's walk: the same body over each of the ways its legs stand.
func newMistGait(inks map[byte]frame.Color, body []string, legs ...[]string) []*stamp {
	gait := make([]*stamp, len(legs))
	for index, stand := range legs {
		rows := append(append([]string{}, body...), stand...)
		gait[index] = newStamp(inks, rows...)
	}
	return gait
}

// newMistWings makes the pictures of a bird's wings, in one colour: up, level, down and level again.
func newMistWings(c frame.Color) []*stamp {
	inks := map[byte]frame.Color{'x': c}
	level := newStamp(inks, ".....", "xx.xx", "..x..", ".....")
	return []*stamp{newStamp(inks, "x...x", ".x.x.", "..x..", "....."), level,
		newStamp(inks, ".....", "..x..", ".x.x.", "x...x"), level}
}

// mistWater is light on running water: glints that move along it.
type mistWater struct {
	color frame.Color
	// runs is how many times the whole pattern of glints passes in a loop, to the left or upwards if negative.
	runs   int
	glints [mistGapPlaces]uint8
	lit    []mistGlint
}

// mistGlint is an LED on the water: its place along the pattern and the most light it gives, out of 256.
type mistGlint struct {
	x, y, place uint8
	level       uint16
}

// newMistWater finds the glints on the water from (left, top) to (right, bottom). place is where in the pattern
// an LED is, and level how brightly it can glint, from 0 to 1. calm is how much of the water does not glint.
func newMistWater(color frame.Color, runs, left, top, right, bottom, seed int, calm float32, place func(x, y int) int,
	level func(x, y int) float32) *mistWater {
	water := &mistWater{color: color, runs: runs}
	for at := range mistGapPlaces {
		water.glints[at] = uint8(255 * ease((mistNoise(float32(at)/16, 0.5, 16, seed)-calm)*3))
	}
	for y := top; y <= bottom; y++ {
		for x := left; x <= right; x++ {
			if most := level(x, y); most > 0 {
				water.lit = append(water.lit, mistGlint{uint8(x), uint8(y), uint8(place(x, y)), uint16(most * 256)})
			}
		}
	}
	return water
}

func (w *mistWater) draw(f *frame.Frame, step, loop int) {
	drift := step * w.runs * mistGapPlaces / loop
	for index := range w.lit {
		lit := &w.lit[index]
		glow(f, int(lit.x), int(lit.y), w.color,
			int(w.glints[(int(lit.place)-drift)&(mistGapPlaces-1)])*int(lit.level)>>8)
	}
}

var mistOwlInks = map[byte]frame.Color{'b': {R: 104, G: 70, B: 38}, 'l': {R: 170, G: 124, B: 70},
	'e': {R: 255, G: 190, B: 30},
	'd': {R: 40, G: 24, B: 14}}

// The owl looks out, blinks, and turns its head.
var (
	mistOwlLooks  = newStamp(mistOwlInks, "b...b", "blblb", "beleb", "bldlb", "lblbl", ".lbl.")
	mistOwlBlinks = newStamp(mistOwlInks, "b...b", "blblb", "bdldb", "bldlb", "lblbl", ".lbl.")
	mistOwlTurns  = newStamp(mistOwlInks, "b...b", "blblb", "lebeb", "lblbb", "lblbl", ".lbl.")
)

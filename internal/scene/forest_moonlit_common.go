package scene

import (
	"encoding/binary"
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// What the moonlit forests share: how their still layers are painted, and the few kinds of thing that move in
// them. Everything that moves takes its place from a moonlitMoment, so that every one of them closes its loop.

// steadiest is the lowest level an LED holds without flickering. The night is full of faint light, so whatever
// ends under it is put out.
const steadiest = 12

// moonlitMoment is a step of a loop, which everything that moves is worked out from.
type moonlitMoment struct{ step, loop int }

// turn is the angle of something that comes round the given number of times in the loop. A whole number of
// times is what closes it.
func (m moonlitMoment) turn(times, begins int) int { return m.step*times*wholeTurn/m.loop + begins }

// swell rises and sinks between 0 and 1 that many times in the loop.
func (m moonlitMoment) swell(times, begins int) float32 {
	return 0.5 - 0.5*cosTurn(m.turn(times, begins))
}

// share is how far something is through what it does that many times in the loop, from 0 to 1.
func (m moonlitMoment) share(times, begins int) float32 {
	return float32(m.turn(times, begins)&(wholeTurn-1)) / wholeTurn
}

// sway is where the air leans everything that hangs or grows, from -1 to 1: two rhythms, so that it is never
// seen to repeat.
func (m moonlitMoment) sway(begins int) float32 {
	return 0.65*sinTurn(m.turn(13, begins)) + 0.35*sinTurn(m.turn(31, begins*2))
}

// span is a stretch of the loop, from its first step to the one after its last.
type span struct{ from, to int }

// rise is how strongly something shows that comes and goes within the span, taking the given steps for each.
func (s span) rise(step, taking int) float32 {
	return ease(float32(min(step-s.from, s.to-step)) / float32(taking))
}

// layGround begins a frame with what never moves.
func layGround(f, still *frame.Frame) { copy(f.Pix[:], still.Pix[:]) }

// ledAt is where an LED's three levels begin in a frame.
func ledAt(x, y int) int { return (y*frame.Width + x) * 3 }

// addLight adds to the three levels of the LED that begins there.
func addLight(f *frame.Frame, at, r, g, b int) {
	pixel := f.Pix[at : at+3 : at+3]
	pixel[0] = saturate(int(pixel[0]) + r)
	pixel[1] = saturate(int(pixel[1]) + g)
	pixel[2] = saturate(int(pixel[2]) + b)
}

// coverLED lays a colour over the LED whose levels begin there, by the share cover out of 256.
func coverLED(f *frame.Frame, at int, c frame.Color, cover int) {
	pixel, keep := f.Pix[at:at+3:at+3], 256-cover
	pixel[0] = uint8((int(pixel[0])*keep + int(c.R)*cover) >> 8)
	pixel[1] = uint8((int(pixel[1])*keep + int(c.G)*cover) >> 8)
	pixel[2] = uint8((int(pixel[2])*keep + int(c.B)*cover) >> 8)
}

// veil is light whose shape is a map that moves over it: mist that drifts, a beam that the leaves cut into
// shafts, the patches of moonlight on the ground.
type veil struct {
	// open is how much light gets through, for every row of the picture along the map. It is worked out once, so
	// that a frame only reads between two of its cells.
	open   [frame.Height][cloudColumns]uint8
	lights []veilLight
}

// veilLight is one LED of a veil: how far along its row of the map it reads, in 1/256ths of a cell, and its
// light at the most.
type veilLight struct {
	at, u   int32
	row     uint8
	r, g, b uint8
}

// newVeil covers every LED that has a level. Light begins at the height from of the map of clouds, and grows by
// slope from there. The map is read where place puts the LED, in cells: v must be the same all along a row.
func newVeil(color frame.Color, from, slope int, level func(x, y int) float32,
	place func(x, y int) (u, v float32)) *veil {
	made := &veil{}
	clouds := newCloudMap()
	for y := range frame.Height {
		for cell := range cloudColumns {
			_, v := place(0, y)
			made.open[y][cell] = uint8(min(255, max(0, (clouds.at(cell<<8, int(v*256))-from)*slope)))
		}
		for x := range frame.Width {
			// The thin edges add too little to be seen, and are many LEDs
			most := int(level(x, y))
			if int(max(color.R, color.G, color.B))*most>>8 >= steadiest {
				u, _ := place(x, y)
				made.lights = append(made.lights, veilLight{at: int32(ledAt(x, y)), u: int32(u * 256),
					row: uint8(y),
					r:   saturate(int(color.R) * most >> 8), g: saturate(int(color.G) * most >> 8),
					b: saturate(int(color.B) * most >> 8)})
			}
		}
	}
	return made
}

// draw adds the light with the map moved along by the given cells.
func (v *veil) draw(f *frame.Frame, along float32) {
	moved := int(along * 256)
	for index := range v.lights {
		light := &v.lights[index]
		u, row := int(light.u)+moved, &v.open[light.row&(frame.Height-1)]
		cell, across := u>>8&(cloudColumns-1), u&255
		open := int(row[cell])*(256-across) + int(row[(cell+1)&(cloudColumns-1)])*across
		addLight(f, int(light.at), int(light.r)*open>>16, int(light.g)*open>>16, int(light.b)*open>>16)
	}
}

// asPatches reads the map so that light through leaves falls in small patches, flattened as the ground is.
func asPatches(x, y int) (u, v float32) { return float32(x) * 1.3, float32(y) * 2.4 }

// asMist reads it so that mist lies in long banks.
func asMist(x, y int) (u, v float32) { return float32(x) * 0.5, float32(y) * 1.6 }

// asShafts reads one row of it along lines that slant by the given LEDs a row, so that light falls in shafts.
func asShafts(slant float32) func(x, y int) (u, v float32) {
	return func(x, y int) (u, v float32) { return (float32(x) - slant*float32(y)) * 1.5, 0 }
}

// lamp is something that glows and what its light falls on, worked out once so that a pulse only scales it.
type lamp struct {
	lights []lampLight
	// times is how often it pulses in the loop, and begins where in a pulse it starts.
	times, begins int
	// least is what is left of its light between pulses.
	least float32
}

type lampLight struct {
	at      int32
	r, g, b uint8
}

func (l *lamp) draw(f *frame.Frame, now moonlitMoment) {
	level := int(256 * (l.least + (1-l.least)*now.swell(l.times, l.begins)))
	for index := range l.lights {
		light := &l.lights[index]
		addLight(f, int(light.at), int(light.r)*level>>8, int(light.g)*level>>8, int(light.b)*level>>8)
	}
}

// shineOver lets a lamp at (x, y) light what is painted round it, as far as it reaches. A black LED stays off.
func (l *lamp) shineOver(painted *frame.Frame, x, y, reach float32, color frame.Color) {
	const leastSeen = 16
	for ledY := range frame.Height {
		for ledX := range frame.Width {
			outX, outY := float32(ledX)-x, float32(ledY)-y
			falloff := 1 - squareRoot(outX*outX+outY*outY)/reach
			surface := painted.At(ledX, ledY)
			if falloff <= 0 || surface == (frame.Color{}) {
				continue
			}
			brightness := float32(max(surface.R, surface.G, surface.B)) / 160
			share := falloff * falloff * (0.22 + min(0.4, brightness))
			light := lampLight{int32(ledAt(ledX, ledY)),
				uint8(float32(color.R) * share), uint8(float32(color.G) * share), uint8(float32(color.B) * share)}
			// The far reaches add too little to be seen, and are most of the LEDs
			if max(light.r, light.g, light.b) >= leastSeen {
				l.lights = append(l.lights, light)
			}
		}
	}
}

// mushroom is one glowing mushroom, standing with the middle of its stem at x and its lowest LED at foot.
type mushroom struct {
	x, foot int
	// width and height are the cap's, and stem how much of the stem shows under it. A width is odd, so that the
	// cap sits evenly on it.
	width, height, stem int
	kind                *mushroomKind
	// reach is how far its light falls, and times and begins its pulse.
	reach         float32
	times, begins int
}

// mushroomKind is the colours of a kind: the cap, the gills that glow under it, and the spots on a large one.
type mushroomKind struct{ cap, gills, spots frame.Color }

var (
	tealCap = mushroomKind{frame.Color{R: 0, G: 118, B: 112}, frame.Color{R: 120, G: 255, B: 220},
		frame.Color{R: 170, G: 255, B: 235}}
	violetCap = mushroomKind{frame.Color{R: 92, G: 24, B: 150}, frame.Color{R: 226, G: 130, B: 255},
		frame.Color{R: 236, G: 190, B: 255}}
	amberCap = mushroomKind{frame.Color{R: 168, G: 66, B: 0}, frame.Color{R: 255, G: 190, B: 60},
		frame.Color{R: 255, G: 226, B: 150}}
	roseCap = mushroomKind{frame.Color{R: 160, G: 14, B: 60}, frame.Color{R: 255, G: 120, B: 150},
		frame.Color{R: 255, G: 210, B: 214}}
	blueCap = mushroomKind{frame.Color{R: 14, G: 60, B: 170}, frame.Color{R: 110, G: 200, B: 255},
		frame.Color{R: 190, G: 230, B: 255}}
)

// paint draws the mushroom as it is between pulses, lit from the upper left.
func (m *mushroom) paint(f *frame.Frame) {
	gillsRow := m.foot - m.stem
	top := gillsRow - m.height
	halfStem := (m.width - 1) / 8
	for y := gillsRow + 1; y <= m.foot; y++ {
		for x := -halfStem; x <= halfStem; x++ {
			shade := 0.62 - 0.12*float32(x) - 0.25*float32(y-gillsRow)/float32(m.stem+1)
			f.Set(m.x+x, y, mixed(frame.Color{}, mixed(m.kind.gills, white, 0.25), shade))
		}
	}
	middle := float32(m.width) / 2
	for row := range m.height {
		up := 1 - (float32(row)+0.8)/float32(m.height)
		half := int(middle * squareRoot(1-up*up))
		for x := -half; x <= half; x++ {
			shade := 0.72 + 0.4*up - 0.35*float32(x)/middle
			f.Set(m.x+x, top+row, scaled(m.kind.cap, int(256*shade)))
		}
	}
	gillsHalf := max(1, (m.width-1)/2-1)
	for x := -gillsHalf; x <= gillsHalf; x++ {
		f.Set(m.x+x, gillsRow, mixed(frame.Color{}, m.kind.gills, 0.85-0.35*float32(max(x,
			-x))/float32(gillsHalf)))
	}
	if m.width < 7 {
		return
	}
	for _, spot := range [...][2]float32{{-0.22, 0.3}, {0.12, 0.05}, {0.3, 0.55}, {-0.36, 0.75}, {0.02, 0.6}} {
		f.Set(m.x+int(math.Round(float64(spot[0]*float32(m.width)))), top+int(spot[1]*float32(m.height)),
			m.kind.spots)
	}
}

// lampOver is the mushroom's light on a picture that has everything it falls on.
func (m *mushroom) lampOver(painted *frame.Frame) lamp {
	made := lamp{times: m.times, begins: m.begins, least: 0.3}
	made.shineOver(painted, float32(m.x), float32(m.foot-m.stem), m.reach, mixed(m.kind.cap, m.kind.gills, 0.5))
	return made
}

// bracketFungus is a glowing shelf that grows out of the side of a tree, standing or fallen. begins is where in
// its pulse it starts.
type bracketFungus struct{ x, y, width, begins int }

// paint draws the shelf from above and in front: a bright lip, and the shadowed flesh under it.
func (b *bracketFungus) paint(f *frame.Frame) {
	lit, lip, under := frame.Color{R: 190, G: 78, B: 6}, frame.Color{R: 255, G: 176, B: 60},
		frame.Color{R: 96, G: 30, B: 4}
	f.FillRect(b.x+1, b.y, b.width-2, 1, lit)
	f.FillRect(b.x, b.y+1, b.width, 1, lip)
	f.FillRect(b.x+2, b.y+2, b.width-4, 1, under)
}

// lampOver is the shelf's light on a picture that has everything it falls on, pulsing so many times in the loop.
func (b *bracketFungus) lampOver(painted *frame.Frame, times int) lamp {
	made := lamp{times: times, begins: b.begins, least: 0.35}
	made.shineOver(painted, float32(b.x)+float32(b.width)/2, float32(b.y)+1, 8, frame.Color{R: 255, G: 128, B: 16})
	return made
}

// cutout is whatever stands nearer than the things that move behind it, laid over them again.
type cutout struct {
	at     []int
	colors []frame.Color
}

// nearerThan takes what has been painted since the picture was as before.
func nearerThan(before, after *frame.Frame) *cutout {
	made := &cutout{}
	for y := range frame.Height {
		for x := range frame.Width {
			if color := after.At(x, y); color != before.At(x, y) {
				made.at = append(made.at, ledAt(x, y))
				made.colors = append(made.colors, color)
			}
		}
	}
	return made
}

func (c *cutout) draw(f *frame.Frame) {
	for index, at := range c.at {
		pixel, color := f.Pix[at:at+3:at+3], c.colors[index]
		pixel[0], pixel[1], pixel[2] = color.R, color.G, color.B
	}
}

// foliage is leaves that move with the air, each as far as it is loose.
type foliage struct{ leaves []leaf }

type leaf struct {
	x, y  int
	color frame.Color
	// loose is how many LEDs it moves when the air leans the most.
	loose float32
}

// clump adds a rounded mass of leaves, lit on the side towards the moon, which is to its left when moonward is
// negative. Leaves are looser the further they are from its root.
func (g *foliage) clump(random *dice, x, y, halfWidth, halfHeight, rootY, loose float32, moonward float32,
	dark, lit frame.Color) {
	for ledY := int(y - halfHeight); ledY <= int(y+halfHeight+1); ledY++ {
		for ledX := int(x - halfWidth); ledX <= int(x+halfWidth+1); ledX++ {
			outX, outY := (float32(ledX)-x)/halfWidth, (float32(ledY)-y)/halfHeight
			if ledY < 0 || ledY >= frame.Height || outX*outX+outY*outY > 0.8+0.35*random.roll() {
				continue
			}
			light := 0.25 + 0.4*moonward*outX - 0.4*outY + 0.45*random.spread()
			away := max(float32(ledY)-rootY, rootY-float32(ledY)) / (2 * halfHeight)
			g.leaves = append(g.leaves, leaf{ledX, ledY, mixed(dark, lit, clampUnit(light)), loose * min(1.3,
				away)})
		}
	}
}

// draw moves the leaves by the sway of the air, and by a shiver of so many LEDs when something shakes them.
func (g *foliage) draw(f *frame.Frame, sway, shiver float32, step int) {
	// A leaf that is nearly all on one LED is drawn on that one alone
	const leastShare = 24
	for index := range g.leaves {
		one := &g.leaves[index]
		shift := one.loose * sway
		if shiver > 0 {
			shift += one.loose * shiver * sinTurn(step*88+one.y*310+one.x*90)
		}
		// Eight whole LEDs more keep the sum above nought, where cutting it off rounds it down
		shifted := int(256 * (shift + 8))
		left, moved := shifted>>8-8, shifted&255
		if x := one.x + left; moved < 256-leastShare && uint(x) < frame.Width {
			coverLED(f, ledAt(x, one.y), one.color, 256-moved)
		}
		if x := one.x + left + 1; moved > leastShare && uint(x) < frame.Width {
			coverLED(f, ledAt(x, one.y), one.color, moved)
		}
	}
}

// bush is foliage on the ground, which shakes while something is in it.
type bush struct {
	foliage
	begins   int
	rustling []span
}

func (b *bush) draw(f *frame.Frame, now moonlitMoment) {
	shiver := float32(0)
	for _, shaking := range b.rustling {
		shiver = max(shiver, shaking.rise(now.step, 14))
	}
	b.foliage.draw(f, 0.6*now.sway(b.begins), 1.7*shiver, now.step)
}

// grassBlade grows from its foot and leans at the tip.
type grassBlade struct {
	x, foot, height int
	color           frame.Color
}

// drawGrass leans the blades in a wave that runs over the ground.
func drawGrass(f *frame.Frame, blades []grassBlade, now moonlitMoment) {
	for index := range blades {
		blade := &blades[index]
		lean := 1.5 * now.sway(-blade.x*14)
		for up := range blade.height {
			share := float32(up+1) / float32(blade.height)
			x := float32(blade.x) + lean*share*share
			lay(f, int(x+0.5), blade.foot-up, scaled(blade.color, 110+int(146*share)), 256)
		}
	}
}

// waypoint is where a traveller is at a step. From one to the next it goes straight and evenly.
type waypoint struct {
	step int
	x, y float32
}

// journey is a way through the picture. Two waypoints at one place are a rest.
type journey []waypoint

// at is where the traveller is, whether it is resting there, and whether it is on its way at all.
func (j journey) at(step int) (x, y float32, resting, abroad bool) {
	if step < j[0].step || step >= j[len(j)-1].step {
		return 0, 0, false, false
	}
	leg := 1
	for step >= j[leg].step {
		leg++
	}
	from, to := j[leg-1], j[leg]
	share := float32(step-from.step) / float32(to.step-from.step)
	return from.x + (to.x-from.x)*share, from.y + (to.y-from.y)*share, from.x == to.x && from.y == to.y, true
}

// animal is one that walks, flies or swims along its journey.
type animal struct {
	// moving is its pictures as it goes, one after another every stride LEDs, and resting the one while it stands.
	moving  []*stamp
	resting *stamp
	stride  float32
	// hop is how high it leaps in every stride.
	hop float32
	way journey
}

// draw prints the animal with the middle of its lowest row where its journey has it.
func (a *animal) draw(f *frame.Frame, step int) {
	x, y, resting, abroad := a.way.at(step)
	if !abroad {
		return
	}
	pose := a.resting
	if !resting {
		gone := (x - a.way[0].x) / a.stride
		if gone < 0 {
			gone = -gone
		}
		pose = a.moving[int(gone)%len(a.moving)]
		if a.hop > 0 {
			y -= a.hop * max(0, sinTurn(int(gone*wholeTurn/float32(len(a.moving)))))
		}
	}
	pose.draw(f, int(x+100.5)-100-pose.width/2, int(y+0.5)-pose.height+1)
}

// flyingBird is a bird, which beats its wings and then glides on them.
type flyingBird struct {
	// beats is its wings from raised to lowered, of which the middle one is the glide.
	beats [3]*stamp
	way   journey
}

// wingOrder is which picture each part of a beat takes.
var wingOrder = [...]int{0, 1, 2, 1}

func (b *flyingBird) draw(f *frame.Frame, step int) {
	x, y, _, abroad := b.way.at(step)
	if !abroad {
		return
	}
	const flightSteps, beatingSteps, stepsPerPicture = 72, 40, 5
	wings := b.beats[1]
	since := (step - b.way[0].step) % flightSteps
	if since < beatingSteps {
		wings = b.beats[wingOrder[since/stepsPerPicture%len(wingOrder)]]
	}
	// It sinks as it glides and climbs as it beats
	y += 1.5 * sinTurn(since*wholeTurn/flightSteps+wholeTurn/2)
	wings.draw(f, int(x+100.5)-100-wings.width/2, int(y+0.5)-wings.height/2)
}

// newPoses makes the pictures of an animal that is drawn facing right, or its reflection.
func newPoses(inks map[byte]frame.Color, facingLeft bool, pictures ...[]string) []*stamp {
	poses := make([]*stamp, len(pictures))
	for index, rows := range pictures {
		poses[index] = newStamp(inks, rows...)
		if !facingLeft {
			continue
		}
		for nth := range poses[index].pixels {
			pixel := &poses[index].pixels[nth]
			pixel.x = int8(poses[index].width) - 1 - pixel.x
		}
	}
	return poses
}

// newOwl is a barn owl on its way.
func newOwl(facingLeft bool, way journey) flyingBird {
	inks := map[byte]frame.Color{'w': {R: 150, G: 104, B: 58}, 'c': {R: 232, G: 204, B: 156},
		't': {R: 110, G: 80, B: 52}, 'f': {R: 255, G: 246, B: 224}, 'e': {R: 24, G: 12, B: 0}}
	poses := newPoses(inks, facingLeft, []string{
		"..ww.........",
		"..wwww.......",
		"...wwwwcff...",
		"ttccwwwccfe..",
		".ttcccccff...",
		".............",
		".............",
	}, []string{
		".............",
		"..www........",
		"....wwwcff...",
		"ttcccwwwcfe..",
		".ttcccwwwf...",
		".......www...",
		".............",
	}, []string{
		".............",
		".............",
		".......cff...",
		"ttcccccccfe..",
		".ttcwwwwff...",
		"...wwww......",
		"..www........",
	})
	return flyingBird{beats: [3]*stamp(poses), way: way}
}

// newBat is a bat, dark enough to be a shape against the sky.
func newBat(way journey) flyingBird {
	inks := map[byte]frame.Color{'b': {R: 58, G: 30, B: 84}}
	poses := newPoses(inks, false, []string{"b...b", "bbbbb", "..b.."}, []string{".....", "bbbbb", "b.b.b"},
		[]string{".....", ".bbb.", "bb.bb"})
	return flyingBird{beats: [3]*stamp(poses), way: way}
}

// firefly drifts round a place of its own and glows as it goes.
type firefly struct {
	x, y, reach   float32
	times, begins int
}

var fireflyColor = frame.Color{R: 214, G: 255, B: 70}

// scatterFireflies puts them at random within a rectangle.
func scatterFireflies(random *dice, count, left, top, width, height int) []firefly {
	made := make([]firefly, count)
	for index := range made {
		made[index] = firefly{x: float32(left) + random.roll()*float32(width),
			y:     float32(top) + random.roll()*float32(height),
			reach: 2 + 3*random.roll(), times: 5 + index*3%8, begins: int(random.roll() * wholeTurn)}
	}
	return made
}

func drawFireflies(f *frame.Frame, flies []firefly, now moonlitMoment) {
	for index := range flies {
		one := &flies[index]
		turn := now.turn(one.times, one.begins)
		x := one.x + one.reach*cosTurn(turn)
		y := one.y + 0.6*one.reach*sinTurn(2*turn)
		level := now.swell(one.times*4, one.begins*3)
		glowAt(f, x, y, fireflyColor, 300*level*level)
	}
}

// moth goes round a light that it cannot leave.
type moth struct {
	x, y, reach   float32
	times, begins int
}

var mothColor = frame.Color{R: 210, G: 196, B: 170}

func drawMoths(f *frame.Frame, moths []moth, now moonlitMoment) {
	for index := range moths {
		one := &moths[index]
		turn := now.turn(one.times, one.begins)
		x := one.x + one.reach*cosTurn(turn) + 1.2*sinTurn(turn*5)
		y := one.y + 0.55*one.reach*sinTurn(turn) + sinTurn(turn*7)
		// Its wings catch the light as they open
		glowAt(f, x, y, mothColor, 130+90*sinTurn(turn*24))
	}
}

// spore rises from a mushroom and fades.
type spore struct {
	x, y, climb   float32
	color         frame.Color
	times, begins int
}

// sporesOf lets a few spores rise from each of the mushrooms.
func sporesOf(random *dice, from []mushroom, each int) []spore {
	var made []spore
	for index := range from {
		one := &from[index]
		for range each {
			made = append(made, spore{x: float32(one.x) + random.spread()*float32(one.width)/2,
				y: float32(one.foot - one.stem - one.height), climb: 7 + 9*random.roll(), color: one.kind.gills,
				times: 9 + int(random.roll()*9), begins: int(random.roll() * wholeTurn)})
		}
	}
	return made
}

func drawSpores(f *frame.Frame, spores []spore, now moonlitMoment) {
	for index := range spores {
		one := &spores[index]
		risen := now.share(one.times, one.begins)
		x := one.x + 1.6*sinTurn(int(risen*2*wholeTurn)+one.begins)
		glowAt(f, x, one.y-one.climb*risen, one.color, 170*sinTurn(int(risen*wholeTurn/2)))
	}
}

// twinkling is a star of the sky.
type twinkling struct {
	x, y, level, times, begins int
}

// scatterTwinkling puts stars where the sky is still bare, and never on the moon.
func scatterTwinkling(random *dice, count, lowest int, sky, painted *frame.Frame) []twinkling {
	const brightestSky = 60
	var made []twinkling
	for range count {
		x, y := int(random.roll()*frame.Width), int(random.roll()*float32(lowest))
		if bare := sky.At(x, y); bare == painted.At(x, y) && bare.R < brightestSky {
			made = append(made, twinkling{x, y, 70 + int(130*random.roll()*random.roll()),
				11 + int(random.roll()*20),
				int(random.roll() * wholeTurn)})
		}
	}
	return made
}

func drawTwinkling(f *frame.Frame, stars []twinkling, now moonlitMoment) {
	for index := range stars {
		one := &stars[index]
		glow(f, one.x, one.y, snowColor, one.level*(200+int(56*sinTurn(now.turn(one.times, one.begins))))>>8)
	}
}

// watchingEyes look out of the dark, now this way and now that, and blink.
type watchingEyes struct {
	x, y, apart int
	color       frame.Color
	open        []span
}

func (e *watchingEyes) draw(f *frame.Frame, step int) {
	const blinkEvery, blinkSteps, lookSteps = 97, 5, 110
	for _, seen := range e.open {
		if level := seen.rise(step, 12); level > 0 && (step-seen.from)%blinkEvery >= blinkSteps {
			x := e.x + (step-seen.from)/lookSteps%2
			lay(f, x, e.y, e.color, int(256*level))
			lay(f, x+e.apart, e.y, e.color, int(256*level))
		}
	}
}

// spiderThread hangs from a branch, and a glint of the moon runs along it as it swings.
type spiderThread struct{ x, top, length, times int }

func (s spiderThread) draw(f *frame.Frame, now moonlitMoment) {
	length := s.length + int(3*sinTurn(now.turn(s.times, 0)))
	glint := now.share(s.times*5, 0) * 1.6 * float32(length)
	swing := 1.2 * now.sway(s.x)
	for down := range length {
		away := float32(down) - glint
		level := 52 + 190*max(0, 1-away*away/6)
		share := float32(down) / float32(length)
		glowAt(f, float32(s.x)+swing*share, float32(s.top+down), snowColor, level)
	}
	lay(f, int(float32(s.x)+swing+0.5), s.top+length, frame.Color{R: 150, G: 96, B: 60}, 256)
}

// hiddenCreature is an easter egg: a small thing that shows itself for a moment.
type hiddenCreature struct {
	picture *stamp
	x, y    int
	// climbs is how many LEDs it rises from behind what hides it, and swims how many it goes across meanwhile.
	climbs, swims int
	seen          []span
}

// draw shows as much of the creature as has risen, faded in so that it never catches the eye by starting.
func (h *hiddenCreature) draw(f *frame.Frame, step int) {
	for _, shown := range h.seen {
		level := shown.rise(step, 24)
		if level <= 0 {
			continue
		}
		x := h.x + h.swims*(step-shown.from)/(shown.to-shown.from)
		y := h.y - int(float32(h.climbs)*level+0.5)
		for _, pixel := range h.picture.pixels {
			lay(f, x+int(pixel.x), y+int(pixel.y), pixel.c, int(256*level))
		}
	}
}

// paintNightSky fades from one colour at the top to another at the given row, and stays that below it.
func paintNightSky(f *frame.Frame, top, low frame.Color, lowest int) {
	for y := range frame.Height {
		f.FillRect(0, y, frame.Width, 1, mixed(top, low, min(1, float32(y)/float32(lowest))))
	}
}

// moonFace is the moon as a forest sees it. dark is where its shadow ends, from -1 for a full moon to 1 for a
// new one.
type moonFace struct {
	x, y, radius, dark float32
	color, halo        frame.Color
	// haloReach is how far the light round it goes, in LEDs from its middle.
	haloReach float32
}

func (m *moonFace) paint(f *frame.Frame) {
	seas := [...]struct{ x, y, radius float32 }{{-0.35, -0.3, 0.34}, {0.1, -0.42, 0.24}, {0.3, 0.05, 0.28},
		{-0.3, 0.3, 0.22}, {0.2, 0.55, 0.16}}
	for ledY := range frame.Height {
		for ledX := range frame.Width {
			outX, outY := float32(ledX)-m.x, float32(ledY)-m.y
			out := squareRoot(outX*outX + outY*outY)
			if near := 1 - out/m.haloReach; near > 0 {
				glow(f, ledX, ledY, m.halo, int(256*near*near))
			}
			inside := clampUnit(m.radius - out + 0.5)
			if inside == 0 {
				continue
			}
			u, v := outX/m.radius, outY/m.radius
			edge := m.dark * squareRoot(max(0, 1-v*v))
			lit := inside * clampUnit((u-edge)*m.radius+0.5)
			shade := float32(1)
			for _, sea := range seas {
				if (u-sea.x)*(u-sea.x)+(v-sea.y)*(v-sea.y) < sea.radius*sea.radius {
					shade = 0.72
				}
			}
			lay(f, ledX, ledY, mixed(frame.Color{}, m.color, shade), int(256*lit))
		}
	}
}

// paintConifer draws a fir as a shape against the sky.
func paintConifer(f *frame.Frame, x, top, foot int, halfWidth float32, color frame.Color) {
	const tierRows = 4
	for y := top; y <= foot; y++ {
		down := float32(y-top) / float32(foot-top+1)
		ragged := 0.65 + 0.35*float32((y-top)%tierRows)/(tierRows-1)
		half := int(halfWidth*down*ragged + 0.3)
		f.FillRect(x-half, y, 2*half+1, 1, color)
	}
}

// trunkLook is a trunk's colours: its body, its bark, and the edge that the moon lights.
type trunkLook struct{ body, bark, rim frame.Color }

// paintTrunk draws a trunk from the top of the picture, leaning by so many LEDs, that spreads into roots at its
// foot. The moon lights its left edge when moonward is negative and its right one when it is not.
func paintTrunk(f *frame.Frame, random *dice, x, foot int, halfTop, halfFoot, lean float32, moonward int,
	look trunkLook) {
	for y := 0; y <= foot; y++ {
		down := float32(y) / float32(foot)
		half := halfTop + (halfFoot-halfTop)*down*down
		if rows := foot - y; rows < 6 {
			half += float32((6-rows)*(6-rows)) * 0.02 * halfFoot
		}
		// It bends and swells as it grows
		middle := float32(x) + lean*(1-down) + 0.8*sinTurn(y*31+x*70)
		half += 0.5 * sinTurn(y*67+x*110)
		left, right := int(middle-half+0.5), int(middle+half+0.5)
		for ledX := left; ledX <= right; ledX++ {
			color := look.body
			// The bark runs down the trunk in strokes, each a few rows long
			if (ledX*7+(y+ledX*5)/6*3)%5 < 2 && random.roll() < 0.85 {
				color = look.bark
			}
			f.Set(ledX, y, color)
		}
		edge, within := left, left+1
		if moonward > 0 {
			edge, within = right, right-1
		}
		if lit := random.roll(); lit > 0.25 {
			f.Set(edge, y, mixed(look.bark, look.rim, lit))
			f.Set(within, y, mixed(look.bark, look.rim, 0.4*lit))
		}
	}
}

// paintMoss covers the ground from the given row in short strokes, darker towards the viewer.
func paintMoss(f *frame.Frame, random *dice, horizon func(x int) int, near, far frame.Color) {
	for x := range frame.Width {
		for y := horizon(x); y < frame.Height; y++ {
			down := float32(y-horizon(x)) / float32(frame.Height-horizon(x))
			f.Set(x, y, mixed(far, near, down))
		}
	}
	for range 150 {
		x, y := int(random.roll()*frame.Width), 30+int(random.roll()*34)
		for along := range 2 + int(random.roll()*3) {
			if x+along < frame.Width && y > horizon(x+along)+1 {
				f.Set(x+along, y, scaled(f.At(x+along, y), 330))
			}
		}
	}
}

// putOutTheFaintest switches off every colour of every LED that is too low to hold steady, eight at a time.
func putOutTheFaintest(f *frame.Frame) {
	const everyByte, highBits = 0x0101010101010101, 0x8080808080808080
	for at := 0; at < len(f.Pix); at += 8 {
		eight := f.Pix[at : at+8 : at+8]
		levels := binary.LittleEndian.Uint64(eight)
		// The high bit of each byte says whether the level reaches the steadiest
		reached := ((levels &^ highBits) + (0x80-steadiest)*everyByte | levels) & highBits
		binary.LittleEndian.PutUint64(eight, levels&(reached>>7*0xff))
	}
}

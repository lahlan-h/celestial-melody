package scene

import (
	"slices"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// riverbankLoopSteps is two minutes, the loop of every forest on a river. It has many divisors, and whatever
// moves without end in them has one of those as its period.
const riverbankLoopSteps = 3600

// nearness is how near to the viewer something in a riverbank forest is. What is nearer hides what is farther.
type nearness uint8

const (
	inTheHaze nearness = iota
	amongTheFarTrunks
	onTheFarBank
	onTheWater
	onTheNearBank
	inFront
)

// riverbank is a forest with water in it, taken apart: what is the same in every frame, already painted, and
// each kind of thing that moves. A design is one of these, composed and lit in its own way.
type riverbank struct {
	still frame.Frame
	near  [frame.Width * frame.Height]nearness

	water   []waterPixel
	current current

	// sway is how far the trees move the holes in the canopy, in quarters of an LED.
	sway   float32
	sunlit []sunlitPixel
	shafts []sunlitPixel

	glimmers  []glimmer
	mushrooms []riverMushroom
	foliage   []riverFoliage
	fish      []fish
	leaps     []riverLeap
	rings     []ring
	drifters  []riverDrifter
	walkers   []walker
	flyers    []flyer
	fireflies []riverFirefly
}

// draw draws whatever moves over the still picture, from the back to the front. Like the forests themselves it only
// reads what was made beforehand, since two may be drawing the same one at once.
func (r *riverbank) draw(f *frame.Frame, step int) {
	copy(f.Pix[:], r.still.Pix[:])
	r.drawSunlight(f, step)
	r.drawCurrent(f, step)
	for index := range r.fish {
		r.fish[index].draw(f, r, step)
	}
	for index := range r.glimmers {
		r.glimmers[index].draw(f, step)
	}
	for index := range r.rings {
		r.rings[index].draw(f, r, step)
	}
	for index := range r.drifters {
		r.drifters[index].draw(f, r, step)
	}
	for index := range r.leaps {
		r.leaps[index].draw(f, r, step)
	}
	for index := range r.walkers {
		r.walkers[index].draw(f, r, step)
	}
	for index := range r.mushrooms {
		r.mushrooms[index].draw(f, step)
	}
	for index := range r.foliage {
		r.foliage[index].draw(f, r, step)
	}
	for index := range r.flyers {
		r.flyers[index].draw(f, r, step)
	}
	for index := range r.fireflies {
		r.fireflies[index].draw(f, r, step)
	}
}

// shows reports whether something that near can be seen at that LED.
func (r *riverbank) shows(x, y int, near nearness) bool {
	return uint(x) < frame.Width && uint(y) < frame.Height && r.near[y*frame.Width+x] <= near
}

// paint colours one LED of the still picture and says how near it is.
func (r *riverbank) paint(x, y int, c frame.Color, near nearness) {
	if uint(x) < frame.Width && uint(y) < frame.Height {
		r.still.Set(x, y, c)
		r.near[y*frame.Width+x] = near
	}
}

// print draws a stamp with its top left LED at (x, y), but for what is hidden by something nearer. Stamps are
// drawn facing right, and mirrored is one that faces left.
func (r *riverbank) print(f *frame.Frame, s *stamp, x, y int, mirrored bool, near nearness) {
	for _, pixel := range s.pixels {
		across := int(pixel.x)
		if mirrored {
			across = s.width - 1 - across
		}
		if r.shows(x+across, y+int(pixel.y), near) {
			f.Set(x+across, y+int(pixel.y), pixel.c)
		}
	}
}

// tint covers a place between LEDs with a colour, shared among the four round it, by the share cover of 256.
func (r *riverbank) tint(f *frame.Frame, x, y float32, c frame.Color, cover float32, near nearness) {
	if x < 0 || y < 0 {
		return
	}
	left, top := int(x), int(y)
	fx, fy := x-float32(left), y-float32(top)
	for corner := range 4 {
		across, down := corner&1, corner>>1
		share := (1 - fx + float32(across)*(2*fx-1)) * (1 - fy + float32(down)*(2*fy-1))
		if r.shows(left+across, top+down, near) {
			lay(f, left+across, top+down, c, int(cover*share))
		}
	}
}

// swing goes from -1 to 1 and back once in a period.
func swing(step, period, offset int) float32 {
	return sinTurn((step + offset) % period * wholeTurn / period)
}

// patchwork is smooth noise between 0 and 1 over a grid of cells whose edges meet.
type patchwork struct {
	columns, rows int
	heights       []float32
}

func newPatchwork(seed dice, columns, rows int) *patchwork {
	made := &patchwork{columns, rows, make([]float32, columns*rows)}
	for index := range made.heights {
		made.heights[index] = seed.roll()
	}
	return made
}

// at reads the noise at a place counted in cells.
func (p *patchwork) at(x, y float32) float32 {
	x, y = x+float32(8*p.columns), y+float32(8*p.rows)
	left, top := int(x), int(y)
	across, down := ease(x-float32(left)), ease(y-float32(top))
	height := func(column, row int) float32 { return p.heights[row%p.rows*p.columns+column%p.columns] }
	upper := height(left, top)*(1-across) + height(left+1, top)*across
	lower := height(left, top+1)*(1-across) + height(left+1, top+1)*across
	return upper*(1-down) + lower*down
}

// The ripples on the water: lanes side by side, each a turn of rippleTurn that closes. There are sixteen steps
// along a lane to an LED, so that the water flows without a jerk.
const (
	rippleTurn  = 1024
	rippleLanes = 64
)

// rippleMap makes the ripples the first time a river is wanted, for all of them.
var rippleMap = sync.OnceValue(func() *[rippleLanes][rippleTurn]uint8 {
	made := &[rippleLanes][rippleTurn]uint8{}
	long, short := newPatchwork(311, 14, rippleLanes), newPatchwork(87, 32, rippleLanes)
	for lane := range made {
		for along := range made[lane] {
			share := float32(along) / rippleTurn
			height := 0.6*long.at(share*14, float32(lane)) + 0.4*short.at(share*32, float32(lane))
			made[lane][along] = uint8(255 * clampUnit((height-0.2)/0.6))
		}
	}
	return made
})

// waterPixel is one LED of water: where it is, where on the map of ripples, and its colour when it is calm.
type waterPixel struct {
	at    uint16
	along uint16
	lane  uint8
	// lively is how much the ripples change it, out of 256.
	lively uint8
	// u and v are where it is on the map of the canopy, and light what it gives back of the sun.
	u, v        uint8
	calm, light frame.Color
}

// current is how the water moves: two sheets of ripples that pass over one another.
type current struct {
	// turns is how often each sheet passes in a loop, which is a whole number so that the loop closes.
	turns [2]int
	// glint is the light on the crests, and crest how high the two sheets together must be for it, out of 510.
	glint frame.Color
	crest int
}

// addWater makes one LED of the still picture water. along and lane are where it is on the map of ripples, sun the
// light on it where the canopy lets it through, and flat how much flatter than wide the patches of that are.
func (r *riverbank) addWater(x, y int, calm frame.Color, along, lane, lively int, sun frame.Color, flat int) {
	r.paint(x, y, calm, onTheWater)
	r.water = append(r.water, waterPixel{at: uint16(y*frame.Width + x), along: uint16(along & (rippleTurn - 1)),
		lane: uint8(lane), lively: uint8(lively), u: uint8(4 * x), v: uint8(4 * y * flat), calm: calm, light: sun})
}

func (r *riverbank) drawCurrent(f *frame.Frame, step int) {
	ripples, leaves := rippleMap(), canopies()
	first := step * r.current.turns[0] * rippleTurn / riverbankLoopSteps
	second := step*r.current.turns[1]*rippleTurn/riverbankLoopSteps + rippleTurn/3
	near, far := r.breeze(step)
	glint, crest := r.current.glint, r.current.crest
	for index := range r.water {
		pixel := &r.water[index]
		along, lane := int(pixel.along), int(pixel.lane)
		height := int(ripples[lane&(rippleLanes-1)][(along-first)&(rippleTurn-1)]) +
			int(ripples[(lane+23)&(rippleLanes-1)][(along-second)&(rippleTurn-1)])
		level := 256 + (height-255)*int(pixel.lively)>>8
		over := max(0, (height-crest)*int(pixel.lively)>>6)
		sun := int(leaves[0][near.over(pixel.u, pixel.v)]) * int(leaves[1][far.over(pixel.u, pixel.v)]) >> 8
		led := (*[3]uint8)(f.Pix[int(pixel.at)*3:])
		led[0] = saturate((int(pixel.calm.R)*level + int(glint.R)*over + int(pixel.light.R)*sun) >> 8)
		led[1] = saturate((int(pixel.calm.G)*level + int(glint.G)*over + int(pixel.light.G)*sun) >> 8)
		led[2] = saturate((int(pixel.calm.B)*level + int(glint.B)*over + int(pixel.light.B)*sun) >> 8)
	}
}

// canopySide is how many places the map of the canopy has along each side. There are four to an LED, so that the
// light moves without a jerk, and a position on the map is a byte, so that it wraps by itself.
const canopySide = 256

// canopies are two layers of leaves with holes in them, lighter where more sun comes through. They sway each in
// its own time, and where a hole is over a hole there is a patch of sunlight, which so changes its shape.
var canopies = sync.OnceValue(func() *[2][canopySide * canopySide]uint8 {
	made := &[2][canopySide * canopySide]uint8{}
	for layer := range made {
		broad, fine := newPatchwork(dice(41+layer), 9, 9), newPatchwork(dice(97+layer), 22, 22)
		for index := range made[layer] {
			u, v := float32(index%canopySide)/canopySide, float32(index/canopySide)/canopySide
			opening := 0.72*broad.at(u*9, v*9) + 0.28*fine.at(u*22, v*22)
			made[layer][index] = uint8(255 * clampUnit((opening-0.4)*6))
		}
	}
	return made
})

// shift is how far the wind has moved a layer of the canopy.
type shift struct{ u, v uint8 }

// over is the place on the map of that layer over a place in the picture.
func (moved shift) over(u, v uint8) int { return int(v+moved.v)<<8 | int(u+moved.u) }

// breeze is how far the wind has moved the two layers of the canopy at a step.
func (r *riverbank) breeze(step int) (near, far shift) {
	first := r.sway * (swing(step, 360, 0) + 0.5*swing(step, 225, 40))
	second := r.sway * (swing(step, 450, 130) + 0.6*swing(step, 200, 0))
	return shift{uint8(int(first)), uint8(int(first / 2))}, shift{uint8(int(-second)), uint8(int(second / 3))}
}

// sunlitPixel is an LED that the sun reaches when the canopy lets it: where it is, where on the map of the canopy,
// its colour in the shade and the light that the sun adds. Each colour is three lanes of sixteen bits in one
// number, so that a single multiplication does for all of them: this is most of what a riverbank costs to draw.
type sunlitPixel struct {
	at            uint16
	u, v          uint8
	shaded, light uint64
}

func inLanes(c frame.Color) uint64 { return uint64(c.R) | uint64(c.G)<<16 | uint64(c.B)<<32 }

// newSunlitPixel makes an LED of the still picture one that the sun reaches. The light is held to what the LED has
// left to give, so that no lane runs into the next.
func (r *riverbank) newSunlitPixel(x, y int, u, v uint8, light frame.Color) sunlitPixel {
	shaded := r.still.At(x, y)
	light = frame.Color{R: min(light.R, 255-shaded.R), G: min(light.G, 255-shaded.G), B: min(light.B, 255-shaded.B)}
	return sunlitPixel{uint16(y*frame.Width + x), u, v, inLanes(shaded) << 8, inLanes(light)}
}

// isDim reports whether the sun adds so little there that it would not be missed.
func (p *sunlitPixel) isDim() bool {
	const least = 26
	return p.light&0xff < least && p.light>>16&0xff < least && p.light>>32 < least
}

// letSunOnto lets the sun reach an LED of the still picture, which gives back its own colour, brighter and warmer.
// flat is how much flatter than wide the patches are: 1 on what stands, more on what lies.
func (r *riverbank) letSunOnto(x, y int, sun frame.Color, level float32, flat int) {
	light := scaled(mixed(scaled(r.still.At(x, y), 560), sun, 0.3), int(256*level))
	r.sunlit = append(r.sunlit, r.newSunlitPixel(x, y, uint8(4*x), uint8(4*y*flat), light))
}

// addShaft lets a slanting shaft of light pass an LED. The shafts lean by slant LEDs for every row.
func (r *riverbank) addShaft(x, y int, light frame.Color, slant float32) {
	across := int(2.5 * (float32(x) - slant*float32(y)))
	r.shafts = append(r.shafts, r.newSunlitPixel(x, y, uint8(across), uint8(y/2), light))
}

// drawSunlight lets the sun through the canopy, onto what stands under it and into the haze between the trunks.
func (r *riverbank) drawSunlight(f *frame.Frame, step int) {
	near, far := r.breeze(step)
	riverShine(f, r.sunlit, near, far)
	// The shafts are longer than the patches, and seem to move less
	riverShine(f, r.shafts, shift{near.v, 0}, shift{-far.v, 0})
}

func riverShine(f *frame.Frame, pixels []sunlitPixel, near, far shift) {
	nearLeaves, farLeaves, leds := canopies()[0][:], canopies()[1][:], f.Pix[:]
	for index := range pixels {
		pixel := &pixels[index]
		level := uint64(nearLeaves[near.over(pixel.u, pixel.v)]) * uint64(farLeaves[far.over(pixel.u, pixel.v)]) >> 8
		lit := pixel.shaded + pixel.light*level
		led := (*[3]uint8)(leds[int(pixel.at)*3:])
		led[0], led[1], led[2] = uint8(lit>>8), uint8(lit>>24), uint8(lit>>40)
	}
}

// finish leaves out what would be drawn for nothing: water under whatever stands in it, and sunlight that is dim or
// falls under leaves, which are drawn over it.
func (r *riverbank) finish() {
	r.water = slices.DeleteFunc(r.water, func(pixel waterPixel) bool { return r.near[pixel.at] != onTheWater })
	var covered [frame.Width * frame.Height]bool
	for _, branch := range r.foliage {
		for _, one := range branch.leaves {
			if r.shows(one.x, one.y, branch.near) {
				covered[one.y*frame.Width+one.x] = true
			}
		}
	}
	r.sunlit = slices.DeleteFunc(r.sunlit, func(pixel sunlitPixel) bool {
		return covered[pixel.at] ||
			pixel.isDim()
	})
	r.shafts = slices.DeleteFunc(r.shafts, func(pixel sunlitPixel) bool {
		return covered[pixel.at] ||
			pixel.isDim()
	})
}

// glimmer is one LED that swells and sinks: foam against a stone, dew, a spark in the haze.
type glimmer struct {
	x, y           int
	c              frame.Color
	period, offset int
}

func (g *glimmer) draw(f *frame.Frame, step int) {
	level := breath(uint64(step+g.offset), g.period)
	glow(f, g.x, g.y, g.c, int(256*level*level))
}

// riverMushroom is the light of a mushroom, whose cap is in the still picture: it pulses, and its surroundings with it.
type riverMushroom struct {
	x, y           int
	c              frame.Color
	reach          int
	period, offset int
}

func (m *riverMushroom) draw(f *frame.Frame, step int) {
	level := 0.3 + 0.7*breath(uint64(step+m.offset), m.period)
	for down := -m.reach; down <= m.reach; down++ {
		for across := -m.reach; across <= m.reach; across++ {
			near := 1 - float32(across*across+down*down)/float32((m.reach+1)*(m.reach+1))
			if near > 0 {
				glow(f, m.x+across, m.y+down, m.c, int(110*level*near*near*near))
			}
		}
	}
}

// growMushroom paints a mushroom whose stalk stands on (x, y), one LED of cap or three or five wide, and has it
// glow.
func (r *riverbank) growMushroom(x, y, size int, c frame.Color, near nearness, period, offset int) {
	stalk := mixed(c, frame.Color{R: 255, G: 235, B: 200}, 0.5)
	for up := range size {
		r.paint(x, y-up, scaled(stalk, 120), near)
	}
	top := y - size
	for across := -size + 1; across < size; across++ {
		r.paint(x+across, top, scaled(c, 190), near)
	}
	for across := -size + 2; across < size-1; across++ {
		r.paint(x+across, top-1, scaled(mixed(c, frame.Color{R: 255, G: 255, B: 255}, 0.3), 220), near)
	}
	r.mushrooms = append(r.mushrooms, riverMushroom{x, top, c, 1 + size, period, offset})
}

// riverLeaf is one LED of leaves that the wind moves, and freedom how far it goes with it.
type riverLeaf struct {
	x, y int
	// freedom is in 1/256ths of an LED, and offset an angle that its shaking begins at.
	freedom, offset int
	c               frame.Color
}

// riverFoliage is leaves that move together: a branch, a bush, reeds.
type riverFoliage struct {
	leaves         []riverLeaf
	period, offset int
	near           nearness
	// rustles are when something moves about in it.
	rustles []rustle
}

type rustle struct{ begins, lasts int }

func (b *riverFoliage) draw(f *frame.Frame, r *riverbank, step int) {
	wind := int(256 * (swing(step, b.period, b.offset) + 0.4*swing(step, b.period*2/5, b.offset)))
	shaken := float32(0)
	for _, one := range b.rustles {
		if since := step - one.begins; since >= 0 && since < one.lasts {
			// Something moves in bursts, and stops between them to listen
			shaken = min(1, 3*sinTurn(since*wholeTurn/2/one.lasts)) * (0.4 + 0.6*breath(uint64(since), 22))
		}
	}
	for index := range b.leaves {
		one := &b.leaves[index]
		x := one.x<<8 + one.freedom*wind>>8
		if shaken > 0 {
			x += int(340 * shaken * sinTurn(step*wholeTurn/9+one.offset))
		}
		left, share := x>>8, x&255
		if r.shows(left, one.y, b.near) {
			lay(f, left, one.y, one.c, 256-share)
		}
		if share > 0 && r.shows(left+1, one.y, b.near) {
			lay(f, left+1, one.y, one.c, share)
		}
	}
}

// riverWaypoint is where something is at a step.
type riverWaypoint struct {
	step int
	x, y float32
	// arc is how high it rises on its way here above the straight line from the waypoint before.
	arc float32
}

// route is a way through the picture, taken once in a loop.
type route []riverWaypoint

// at returns where something on the route is, and the waypoint it is making for, or 0 when it is not on its way.
func (way route) at(step int) (x, y float32, next int) {
	if step < way[0].step || step >= way[len(way)-1].step {
		return 0, 0, 0
	}
	next = 1
	for way[next].step <= step {
		next++
	}
	from, to := &way[next-1], &way[next]
	share := float32(step-from.step) / float32(to.step-from.step)
	return from.x + (to.x-from.x)*share, from.y + (to.y-from.y)*share - to.arc*4*share*(1-share), next
}

// facesLeft tells which way something looks on the way to a waypoint: ahead, or as before when it stands.
func (way route) facesLeft(next int) bool {
	for ; next > 0; next-- {
		if way[next].x != way[next-1].x {
			return way[next].x < way[next-1].x
		}
	}
	return false
}

// walker is an animal that crosses the picture on a route, by foot, wing or paddle.
type walker struct {
	// gait is the poses of a pace, and stride how many LEDs it covers in each.
	gait   []*stamp
	stride float32
	// beat is set for what moves its limbs whether it gets ahead or not: how many steps it keeps each pose.
	beat int
	// hop is how high it leaves the ground in every pace.
	hop float32
	// rest is the pose it stands still in.
	rest *stamp
	near nearness
	way  route
}

func (w *walker) draw(f *frame.Frame, r *riverbank, step int) {
	x, y, next := w.way.at(step)
	if next == 0 {
		return
	}
	pose := w.rest
	if w.way[next].x != w.way[next-1].x || w.way[next].y != w.way[next-1].y {
		pace := (x + frame.Width) / w.stride
		if w.beat > 0 {
			pace = float32(step / w.beat)
		}
		pose = w.gait[int(pace)%len(w.gait)]
		y -= w.hop * max(0, sinTurn(int(pace*wholeTurn/float32(len(w.gait)))))
	}
	// The route is that of the feet, half way along the animal
	r.print(f, pose, int(x+frame.Width)-frame.Width-pose.width/2, int(y+0.5)-pose.height+1, w.way.facesLeft(next),
		w.near)
}

// meander is a closed path round a place, for what wanders without end.
type meander struct {
	x, y, reachX, reachY float32
	period, offset       int
	// turnsX and turnsY are how often it goes to and fro in a period, which together make its shape.
	turnsX, turnsY int
}

func (m *meander) at(step int) (x, y float32) {
	turn := (step + m.offset) % m.period * wholeTurn * 4 / m.period
	return m.x + m.reachX*sinTurn(turn*m.turnsX/4), m.y + m.reachY*cosTurn(turn*m.turnsY/4)
}

// flyer is what flies about without end: a bird that circles, a butterfly, a dragonfly.
type flyer struct {
	meander
	wings []*stamp
	beat  int
	near  nearness
}

func (b *flyer) draw(f *frame.Frame, r *riverbank, step int) {
	x, y := b.at(step)
	before, _ := b.at(step + b.period - 4)
	r.print(f, b.wings[step/b.beat%len(b.wings)], int(x+frame.Width)-frame.Width, int(y), x < before, b.near)
}

// riverFirefly drifts and glows once in every period of its glow.
type riverFirefly struct {
	meander
	c    frame.Color
	glow int
	near nearness
}

func (b *riverFirefly) draw(f *frame.Frame, r *riverbank, step int) {
	x, y := b.at(step)
	if level := breath(uint64(step+b.offset), b.glow); level > 0.2 && r.shows(int(x+0.5), int(y+0.5), b.near) {
		glowAt(f, x, y, b.c, 270*level*level)
	}
}

// fish swims under the surface: a body that follows its own head round a meander.
type fish struct {
	meander
	// body is its colours from the head to the tail, and cover how much of them the water lets through.
	body  []frame.Color
	cover float32
}

func (b *fish) draw(f *frame.Frame, r *riverbank, step int) {
	// The parts of the body are an LED apart, however fast it swims
	stepsApart := int(float32(b.period) / (6.5 * b.reachX))
	for behind := len(b.body) - 1; behind >= 0; behind-- {
		x, y := b.at(step + b.period - behind*stepsApart)
		// The tail beats, the head hardly
		y += 0.25 * float32(behind) * sinTurn(step*wholeTurn/30-behind*150)
		r.tint(f, x, y, b.body[behind], b.cover, onTheWater)
	}
}

// ring is the rings that something leaves on the water where it touches it.
type ring struct {
	x, y, reach float32
	// flat is how high a ring looks for its width.
	flat          float32
	begins, lasts int
	c             frame.Color
}

func (o *ring) draw(f *frame.Frame, r *riverbank, step int) {
	since := step - o.begins
	if since < 0 || since >= o.lasts {
		return
	}
	for nth := range 2 {
		share := float32(since)/float32(o.lasts) - 0.25*float32(nth)
		if share <= 0 {
			continue
		}
		radius := 1 + o.reach*share
		level := 200 * (1 - share) * (1 - share)
		points := 8 + int(5*radius)
		for point := range points {
			angle := point * wholeTurn / points
			x, y := o.x+radius*cosTurn(angle), o.y+radius*o.flat*sinTurn(angle)
			if r.shows(int(x+0.5), int(y+0.5), onTheWater) {
				glowAt(f, x, y, o.c, level)
			}
		}
	}
}

// riverLeap is a fish that jumps out of the water and falls back into it.
type riverLeap struct {
	begins, lasts          int
	fromX, toX, y, toY     float32
	height                 float32
	rising, level, falling *stamp
	spray                  frame.Color
}

func (l *riverLeap) draw(f *frame.Frame, r *riverbank, step int) {
	since := step - l.begins
	if since >= 0 && since < l.lasts {
		share := float32(since) / float32(l.lasts)
		x := l.fromX + (l.toX-l.fromX)*share
		y := l.y + (l.toY-l.y)*share - 4*l.height*share*(1-share)
		pose := l.level
		if share < 0.36 {
			pose = l.rising
		} else if share > 0.64 {
			pose = l.falling
		}
		r.print(f, pose, int(x)-pose.width/2, int(y)-pose.height/2, l.toX < l.fromX, onTheNearBank)
	}
	l.splash(f, since, l.fromX, l.y, 0.7)
	l.splash(f, since-l.lasts, l.toX, l.toY, 1)
}

// splash throws drops up where the fish breaks the water, higher the harder it does.
func (l *riverLeap) splash(f *frame.Frame, since int, x, y, force float32) {
	const splashSteps = 22
	if since < 0 || since >= splashSteps {
		return
	}
	time := float32(since) / splashSteps
	for drop := range 7 {
		aside := float32(drop-3) * 1.5 * force
		up := (7 - 0.5*float32((drop-3)*(drop-3))) * force
		glowAt(f, x+aside*time, y-4*up*time*(1-time), l.spray, 300*(1-time))
	}
}

// addLeap has a fish leap, with the rings it leaves. flat is how high a ring looks for its width.
func (r *riverbank) addLeap(l riverLeap, flat float32) {
	r.leaps = append(r.leaps, l)
	ringColor := scaled(l.spray, 130)
	r.rings = append(r.rings, ring{l.fromX, l.y, 6, flat, l.begins, 60, ringColor},
		ring{l.toX, l.toY, 10, flat, l.begins + l.lasts, 90, ringColor})
}

// riverDrifter is a leaf that the water or the air carries down a route.
type riverDrifter struct {
	c    frame.Color
	near nearness
	way  route
}

func (d *riverDrifter) draw(f *frame.Frame, r *riverbank, step int) {
	x, y, next := d.way.at(step)
	if next == 0 {
		return
	}
	x += 0.7 * swing(step, 90, d.way[0].step)
	r.tint(f, x, y, d.c, 256, d.near)
	r.tint(f, x+1, y, scaled(d.c, 150), 200, d.near)
}

// riverTrunk is a tree as a riverbank forest paints it, from top to foot.
type riverTrunk struct {
	// x is the middle of its foot, and lean how far to the side of that its top is.
	x, lean         float32
	topWidth, girth float32
	top, foot       int
	// flare is how much wider its roots spread at the foot, on each side.
	flare float32
	// lit is its colour where the sun reaches it, bark where it does not, and shade on the far side of that.
	lit, bark, shade frame.Color
	// sunFrom is -1 for a sun on the left and 1 for one on the right.
	sunFrom float32
	near    nearness
}

func (r *riverbank) paintTrunk(t riverTrunk, seed dice) {
	grain := newPatchwork(seed, 64, 24)
	for y := t.top; y <= t.foot; y++ {
		down := float32(y-t.top) / float32(max(1, t.foot-t.top))
		middle := t.x + t.lean*(1-down) + 0.5*sinTurn(int(down*900)+int(seed)*97)
		half := (t.topWidth+(t.girth-t.topWidth)*down)/2 + t.flare*surgeAtFoot(down)
		for x := int(middle - half + 0.5); x < int(middle+half+0.5); x++ {
			side := (float32(x) + 0.5 - middle) / max(half, 0.5) * t.sunFrom
			rough := grain.at(float32(x)*1.4, float32(y)*0.22) - 0.5
			c := mixed(t.shade, t.bark, clampUnit(0.6+0.7*side+1.1*rough))
			if half > 0.9 {
				c = mixed(c, t.lit, clampUnit((side-0.45)*2+0.8*rough))
			}
			r.paint(x, y, c, t.near)
		}
	}
}

// surgeAtFoot is how far the roots have spread that far down a trunk, from 0 to 1.
func surgeAtFoot(down float32) float32 {
	near := clampUnit((down - 0.8) * 5)
	return near * near * near
}

// boulder is a stone with moss on its back.
type boulder struct {
	x, y, reachX, reachY float32
	stone, moss          frame.Color
	sunFrom              float32
	near                 nearness
}

func (r *riverbank) paintBoulder(b boulder, seed dice) {
	rough := newPatchwork(seed, 16, 16)
	for y := int(b.y - b.reachY); y <= int(b.y+b.reachY); y++ {
		for x := int(b.x - b.reachX); x <= int(b.x+b.reachX); x++ {
			across, down := (float32(x)-b.x)/b.reachX, (float32(y)-b.y)/b.reachY
			grain := rough.at(float32(x)*0.55, float32(y)*0.7) - 0.5
			if across*across+down*down > 1+0.35*grain || down > 0.8 {
				continue
			}
			light := clampUnit(0.5 - 0.55*down + 0.4*across*b.sunFrom + 0.7*grain)
			c := scaled(b.stone, int(60+330*light))
			if down+0.9*grain < -0.05 {
				c = scaled(b.moss, int(60+300*light))
			}
			r.paint(x, y, c, b.near)
		}
	}
}

// riverTuft scatters loose leaves in an ellipse, lighter towards the top and the sun, over others that hang deeper in and
// keep still, so that a bush is dense even as it shakes.
type riverTuft struct {
	x, y, reachX, reachY float32
	light, dark          frame.Color
	sunFrom              float32
	// loose is the share of LEDs that have a leaf the wind moves.
	loose, freedom float32
	near           nearness
}

func (r *riverbank) growTuft(t riverTuft, seed dice) []riverLeaf {
	clumps := newPatchwork(seed, 24, 24)
	var leaves []riverLeaf
	for y := int(t.y - t.reachY); y <= int(t.y+t.reachY); y++ {
		for x := int(t.x - t.reachX); x <= int(t.x+t.reachX); x++ {
			across, down := (float32(x)-t.x)/t.reachX, (float32(y)-t.y)/t.reachY
			clump := clumps.at(float32(x)*0.5, float32(y)*0.6) - 0.5
			if across*across+down*down > 1+0.9*clump {
				continue
			}
			c := mixed(t.dark, t.light, clampUnit(0.36-0.55*down+0.3*across*t.sunFrom+1.3*clump+0.3*seed.spread()))
			r.paint(x, y, mixed(t.dark, c, 0.4), t.near)
			if seed.roll() < t.loose {
				leaves = append(leaves, riverLeaf{x, y, int(256 * t.freedom * (0.6 - 0.4*down)),
					int(seed.roll() * wholeTurn), c})
			}
		}
	}
	return leaves
}

// riverFrond is a line of leaves that hangs or stands from a root and moves more the farther from it: a willow's
// strand, a reed, a fern. It grows by (dx, dy) an LED and bends by bend more at its end.
func riverFrond(x, y, dx, dy, bend float32, length int, freedom float32, root, tip frame.Color) []riverLeaf {
	leaves := make([]riverLeaf, length)
	for along := range leaves {
		share := float32(along) / float32(max(1, length-1))
		leaves[along] = riverLeaf{int(x + dx*float32(along) + bend*share*share + 0.5), int(y + dy*float32(along) + 0.5),
			int(256 * freedom * share * share), along * 60, mixed(root, tip, share)}
	}
	return leaves
}

func absolute(value float32) float32 { return max(value, -value) }

// riverSideOf is -1 for what is to the left and 1 for what is to the right.
func riverSideOf(value float32) float32 {
	if value < 0 {
		return -1
	}
	return 1
}

package scene

import (
	"encoding/binary"
	"math"
	"slices"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// A glade is a forest by day. What stands still in it is painted once, twice over: as it is in the shade and as
// it is in the sun. In every frame the light that comes through the swaying leaves decides, LED by LED, how much
// of either shows, and only what lives is drawn on top.
type glade struct {
	still frame.Frame
	// standsAt is the row where what an LED shows meets the ground, and 0 for the distance: whatever stands
	// further down is nearer, and hides it.
	standsAt [frame.Width * frame.Height]uint8
	// sunlit is what the sun reaches, each pair lit through a place of its own in the canopy.
	sunlit   []lightPair
	overhead []canopyPlace
	// shafts is the light in the air, each pair lit as its lane is.
	shafts []lightPair
	// leaves is the canopy overhead, as thick as the map is high, and gap how thin it must be to let light through.
	leaves     *leafMap
	gap        int
	shaftColor frame.Color
	horizon    int
	loopSteps  int
}

// leafMap is how thick the leaves are overhead: the map of clouds, which will do for leaves as well, read between
// its cells beforehand, so that a look at it costs next to nothing. Places in it are in 256ths of a cell.
type leafMap [cloudRows * leafParts][cloudColumns * leafParts]uint8

const leafParts = 4

var newLeafMap = sync.OnceValue(func() *leafMap {
	clouds, made := newCloudMap(), &leafMap{}
	for row := range made {
		for column := range made[row] {
			made[row][column] = uint8(clouds.at(column*256/leafParts, row*256/leafParts))
		}
	}
	return made
})

func (m *leafMap) at(u, v int) int {
	return int(m[v*leafParts>>8&(len(m)-1)][u*leafParts>>8&(len(m[0])-1)])
}

// lightPair is the light that two LEDs side by side can gain. Their six colours are held two apart, each in
// two bytes of a number, so that all of a number's are dimmed in one multiplication. This light falls on half of
// the picture in every frame.
type lightPair struct {
	at int32
	// lamp is which of the lights it shines with.
	lamp      int32
	even, odd uint64
}

// pairBytes is how much of a frame is read and written for a pair, two bytes more than it lights.
const pairBytes = 8

// lightPairs are the pairs of a picture of light that hold any worth seeing, each lit by the lamp that lampOf gives
// for the brighter of its LEDs. They lie like bricks, so that the light has no columns, and every second one of a
// row is left for the end: the two bytes more are the next pair's, which would have to wait for them.
func lightPairs(light *frame.Frame, lampOf func(led int) int) []lightPair {
	// Less than this is not missed, even where the picture is dark
	const leastWorthIt = 18
	var pairs []lightPair
	for turn := range 2 {
		for y := range frame.Height {
			for x := 2*turn - y%2; x < frame.Width; x += 4 {
				const bothLEDs, leftLED, rightLED = 0xffffffffffff, 0xffffff, 0xffffff000000
				first, lit := x, uint64(bothLEDs)
				if x < 0 {
					// Half a brick at either end of every second row
					first, lit = 0, leftLED
				} else if x == frame.Width-1 {
					first, lit = x-1, rightLED
				}
				led := y*frame.Width + first
				at := led * 3
				if at+pairBytes > len(light.Pix) {
					continue
				}
				left, right := slices.Max(light.Pix[at:at+3]), slices.Max(light.Pix[at+3:at+6])
				if max(left, right) < leastWorthIt {
					continue
				}
				if right > left {
					led++
				}
				const evenBytes = 0x00ff00ff00ff
				together := binary.LittleEndian.Uint64(light.Pix[at:at+pairBytes]) & lit
				pairs = append(pairs, lightPair{at: int32(at), lamp: int32(lampOf(led)),
					even: together & evenBytes, odd: together >> 8 & evenBytes})
			}
		}
	}
	return pairs
}

// gladeShine adds the light of every pair at the level of its lamp, out of 256. The painting has made sure that no
// colour can go past its brightest, so nothing is carried from one into the next.
func gladeShine(f *frame.Frame, pairs []lightPair, lamps []uint16) {
	const evenBytes, oddBytes = 0x00ff00ff00ff, 0xff00ff00ff00
	for index := range pairs {
		pair := &pairs[index]
		level := uint64(lamps[pair.lamp])
		pixels := f.Pix[pair.at : pair.at+pairBytes : pair.at+pairBytes]
		binary.LittleEndian.PutUint64(pixels, binary.LittleEndian.Uint64(pixels)+
			(pair.even*level>>8&evenBytes)+(pair.odd*level&oddBytes))
	}
}

// canopyPlace is a place in the map of the leaves.
type canopyPlace struct{ u, v int32 }

// shaftLanes is how many lanes of light there are side by side, two to an LED.
const shaftLanes = 256

// Every period here divides the loop of every glade.
const (
	swayPeriod      = 360
	quickSwayPeriod = 150
	gustPeriod      = 1800
	sunPeriod       = 1800
)

// gladeAir is what the wind and the sun do at one step.
type gladeAir struct {
	step int
	// sun is how much of it no passing cloud takes away, out of 256.
	sun int
	// The canopy has two layers that sway apart, each by so many 256ths of a cell of the map.
	upperU, upperV, lowerU, lowerV int
}

func (g *glade) airAt(step int) gladeAir {
	cloud := ease((breath(uint64(step), sunPeriod) - 0.72) / 0.28)
	// While the trees sway the sun moves on, and in a loop it goes once round the map of the leaves
	passed := step * cloudColumns * 256 / g.loopSteps
	return gladeAir{
		step: step, sun: 256 - int(150*cloud),
		upperU: passed + int(1150*sway(step, 0)), upperV: int(420 * sway(step, 300)),
		lowerU: int(900 * sway(step, 520)), lowerV: int(520 * sway(step, 760)),
	}
}

// sway is how far the wind bends what gives way to it, from -1 to 1. Whatever has a lag of its own, in parts of a
// turn, bends a little after its neighbour.
func sway(step, lag int) float32 {
	gust := 0.55 + 0.45*breath(uint64(step), gustPeriod)
	slow := sinTurn(step%swayPeriod*wholeTurn/swayPeriod + lag)
	quick := sinTurn(step%quickSwayPeriod*wholeTurn/quickSwayPeriod + 2*lag)
	return gust * (0.7*slow + 0.3*quick)
}

// lightAt is how much sun comes through the canopy at a place in it, out of 256.
func (g *glade) lightAt(air *gladeAir, u, v int) int {
	thick := g.leaves.at(u+air.upperU, v+air.upperV) + g.leaves.at(air.lowerU+9000-u, v+air.lowerV+4000)
	return min(max(0, thick-g.gap)*4, 256) * air.sun >> 8
}

// overGround is the place in the canopy above a place on the ground, where patches of light lie flat and shrink
// with the distance.
func (g *glade) overGround(x, y int) (u, v int) {
	near := float32(y-g.horizon+7) / float32(frame.Height-g.horizon+7)
	return int(float32(x-frame.Width/2) * 520 / (0.3 + near)), int(30000 * math.Log(float64(0.35+near)))
}

func (g *glade) groundLight(air *gladeAir, x, y int) int {
	u, v := g.overGround(x, y)
	return g.lightAt(air, u, v)
}

// drawStill draws the ground and the trees with the sun on them as it falls now, and the light that stands in the
// air under the gaps in the canopy.
func (g *glade) drawStill(f *frame.Frame, air *gladeAir) {
	// Quicker than CopyFrom, which goes through it in smaller parts
	copy(f.Pix[:], g.still.Pix[:])
	var lamps [frame.Width * frame.Height / 2]uint16
	for index, place := range g.overhead {
		lamps[index] = uint16(g.lightAt(air, int(place.u), int(place.v)))
	}
	gladeShine(f, g.sunlit, lamps[:])

	var lanes [shaftLanes]uint16
	for lane := range lanes {
		thick := g.leaves.at(lane*150+air.upperU, 5000+air.upperV/2) + g.leaves.at(lane*90+air.lowerU, 11000)
		lanes[lane] = uint16(min(max(0, thick-g.gap+20)*3, 256) * air.sun >> 8)
	}
	gladeShine(f, g.shafts, lanes[:])
}

// show prints a stamp at a level of light, except where something nearer than the row it stands at hides it.
func (g *glade) show(f *frame.Frame, s *stamp, x, y, stands, level int) {
	for _, pixel := range s.pixels {
		column, row := x+int(pixel.x), y+int(pixel.y)
		if uint(column) >= frame.Width || uint(row) >= frame.Height ||
			int(g.standsAt[row*frame.Width+column]) > stands {
			continue
		}
		f.Set(column, row, scaled(pixel.c, level))
	}
}

// gladePainting is a glade while it is painted.
type gladePainting struct {
	made       *glade
	shade, lit frame.Frame
	overhead   [frame.Width * frame.Height]canopyPlace
	// inAir is the light that stands before each LED under a gap in the canopy, and lanes the shaft it is in.
	inAir frame.Frame
	lanes [frame.Width * frame.Height]int
	// shadeTint and sunTint are what the shade and the sun make of a colour, where 128 leaves it as it is.
	shadeTint, sunTint frame.Color
}

func newGladePainting(loopSteps, horizon, gap int, shaftColor, shadeTint, sunTint frame.Color) *gladePainting {
	return &gladePainting{
		made:      &glade{loopSteps: loopSteps, leaves: newLeafMap(), gap: gap, horizon: horizon, shaftColor: shaftColor},
		shadeTint: shadeTint, sunTint: sunTint,
	}
}

func tinted(c, tint frame.Color) frame.Color {
	return frame.Color{R: saturate(int(c.R) * int(tint.R) >> 7), G: saturate(int(c.G) * int(tint.G) >> 7),
		B: saturate(int(c.B) * int(tint.B) >> 7)}
}

// distance paints what is too far away for the light on it to change.
func (p *gladePainting) distance(x, y int, c frame.Color) {
	p.shade.Set(x, y, c)
	p.lit.Set(x, y, c)
	if uint(x) < frame.Width && uint(y) < frame.Height {
		p.made.standsAt[y*frame.Width+x] = 0
	}
}

// ground paints an LED of what lies flat.
func (p *gladePainting) ground(x, y int, c frame.Color) {
	u, v := p.made.overGround(x, y)
	p.paint(x, y, y, u, v, c)
}

// upright paints an LED of what stands at a row, as trunks and stones do.
func (p *gladePainting) upright(x, y, stands int, c frame.Color) {
	p.paint(x, y, stands, x*520+y*190, y*330+stands*700, c)
}

func (p *gladePainting) paint(x, y, stands, u, v int, c frame.Color) {
	if uint(x) >= frame.Width || uint(y) >= frame.Height {
		return
	}
	at := y*frame.Width + x
	p.shade.Set(x, y, tinted(c, p.shadeTint))
	p.lit.Set(x, y, tinted(c, p.sunTint))
	p.made.standsAt[at] = uint8(stands)
	p.overhead[at] = canopyPlace{int32(u), int32(v)}
}

// gladeTrunk is a tree as far as it is seen: where it stands, how wide it is there, and how far it leans on its way up.
type gladeTrunk struct {
	x, width float64
	foot     int
	// top is the first row it is seen in, and lean how many LEDs further right it is there.
	top  int
	lean float64
	// spread is how far the roots reach out on either side.
	spread float64
	color  frame.Color
}

// middle is where the trunk is in a row.
func (t *gladeTrunk) middle(y int) float64 {
	up := float64(t.foot-y) / float64(t.foot-t.top)
	return t.x + t.lean*up + 0.35*math.Sin(float64(y)*0.23+t.x)
}

// paintTrunk paints a tree with ridges in its bark, lighter on the side of the sun: 1 for the right, -1 for the left.
func (p *gladePainting) paintTrunk(t *gladeTrunk, sunSide float64) {
	random := dice(uint32(t.x*977) + 31)
	var ridges [16]float64
	for index := range ridges {
		ridges[index] = float64(random.roll())
	}
	for y := t.top; y <= t.foot; y++ {
		half := t.width/2 + t.spread*math.Exp(-float64(t.foot-y)/2.6)
		middle := t.middle(y)
		for x := int(math.Ceil(middle - half)); float64(x) < middle+half; x++ {
			across := (float64(x) - middle + 0.5) / half
			level := 0.74 + 0.3*across*sunSide
			ridge := ridges[(x-int(middle)+8)&15]
			if t.width > 3 && math.Mod(float64(y)*0.17+ridge*3, 1) < 0.42*ridge+0.12 {
				level *= 0.62
			}
			p.upright(x, y, t.foot, scaled(t.color, int(256*level)))
		}
	}
}

// paintHollow makes a hole in a trunk, with a worn lip on its lower edge.
func (p *gladePainting) paintHollow(x, y, stands int, wood frame.Color) {
	rows := [...]string{".###.", "#####", "#####", "#####", ".###."}
	for down, row := range rows {
		for across := range len(row) {
			if row[across] == '#' {
				p.upright(x+across, y+down, stands, frame.Color{R: 26, G: 14, B: 8})
			}
		}
	}
	for across := 1; across < 4; across++ {
		p.upright(x+across, y+len(rows), stands, scaled(wood, 380))
	}
}

// slantShafts lets the light in from above in parallel shafts that go so many LEDs left for each one down, and
// thin out towards the lowest row. strength is how much of the light a place has, from 0 to 1.
func (p *gladePainting) slantShafts(slant float64, lowest int, strength func(x, y int) float64) {
	for y := range frame.Height {
		for x := range frame.Width {
			fade := float64(1-ease(float32(y-lowest+22)/22)) * strength(x, y)
			across := int(2 * (float64(x) + float64(y)*slant))
			p.shaft(x, y, across, fade)
		}
	}
}

// shaft puts light in the air before an LED, in the lane of the shaft it belongs to.
func (p *gladePainting) shaft(x, y, across int, strength float64) {
	p.inAir.Set(x, y, scaled(p.made.shaftColor, int(256*strength)))
	p.lanes[y*frame.Width+x] = across & (shaftLanes - 1)
}

// finish works out what the sun adds.
func (p *gladePainting) finish() *glade {
	made := p.made
	made.still = p.shade
	var gain frame.Frame
	for at := range gain.Pix {
		brightest := max(p.lit.Pix[at], p.shade.Pix[at])
		gain.Pix[at] = brightest - p.shade.Pix[at]
		p.inAir.Pix[at] = min(p.inAir.Pix[at], 255-brightest)
	}
	made.sunlit = lightPairs(&gain, func(led int) int {
		made.overhead = append(made.overhead, p.overhead[led])
		return len(made.overhead) - 1
	})
	made.shafts = lightPairs(&p.inAir, func(led int) int { return p.lanes[led] })
	return made
}

// layBetween covers a place between two LEDs of a row, shared between them.
func layBetween(f *frame.Frame, x float32, y int, c frame.Color, cover int) {
	left := int(x+8) - 8
	right := int((x - float32(left)) * float32(cover))
	lay(f, left, y, c, cover-right)
	if right > 0 {
		lay(f, left+1, y, c, right)
	}
}

// gladeTuft is a handful of leaves that moves as one. Canopies and bushes are made of them.
type gladeTuft struct {
	x, y   int
	lag    int
	leaves []gladeLeaf
}

// gladeLeaf is one LED of a tuft and the one to its left, which it shows a share of when the tuft is between two LEDs.
type gladeLeaf struct {
	x, y          int8
	first, last   bool
	color, before frame.Color
}

// newTuft makes a round tuft of leaves, from the lightest colour on the side of the sun to the darkest.
func newTuft(random *dice, x, y int, radius, sunX float32, inks []frame.Color) gladeTuft {
	made := gladeTuft{x: x, y: y, lag: x*37 + y*23}
	reach := int(radius + 1)
	for down := -reach; down <= reach; down++ {
		// Every row is whole, with ragged ends
		half := radius*radius - float32(down*down)*1.3
		if half < 0 {
			continue
		}
		half = float32(math.Sqrt(float64(half)))
		from, to := int(-half-random.roll()), int(half+random.roll())
		var before frame.Color
		for across := from; across <= to; across++ {
			const farthest = 3
			if outside := max(-x-across, x+across-frame.Width, -y-down); outside > farthest {
				// Never blown into the picture
				continue
			}
			shade := 0.5 + (float32(down)*0.8-float32(across)*sunX*0.6)/(2*radius) + 0.22*random.spread()
			ink := inks[int(clampUnit(shade)*float32(len(inks)-1)+0.5)]
			made.leaves = append(made.leaves, gladeLeaf{x: int8(across), y: int8(down), first: across == from,
				last: across == to, color: ink, before: before})
			before = ink
		}
	}
	return made
}

func (t *gladeTuft) draw(f *frame.Frame, aside float32, down, level int) {
	whole := int(aside+8) - 8
	share := int((aside - float32(whole)) * 256)
	own, before := (256-share)*level>>8, share*level>>8
	for index := range t.leaves {
		each := &t.leaves[index]
		x, y := t.x+whole+int(each.x), t.y+down+int(each.y)
		if each.last {
			lay(f, x+1, y, scaled(each.color, level), share)
		}
		if each.first {
			lay(f, x, y, scaled(each.color, level), 256-share)
			continue
		}
		f.Set(x, y, frame.Color{R: uint8((int(each.color.R)*own + int(each.before.R)*before) >> 8),
			G: uint8((int(each.color.G)*own + int(each.before.G)*before) >> 8),
			B: uint8((int(each.color.B)*own + int(each.before.B)*before) >> 8)})
	}
}

// canopy is the leaves of the trees near by, which hang into the picture and sway.
type canopy struct {
	tufts []gladeTuft
	reach float32
}

func (c *canopy) draw(f *frame.Frame, g *glade, air *gladeAir) {
	for index := range c.tufts {
		each := &c.tufts[index]
		light := g.lightAt(air, each.x*330, each.y*330)
		each.draw(f, c.reach*sway(air.step, each.lag), 0, 150+light*106>>8)
	}
}

// rustling is how long a bush shakes, and rustleLead how long before the animal in it comes out.
const (
	rustling   = 110
	rustleLead = 70
)

// sunlitBush is a bush that animals hide in. It shakes from each of the steps in rustles on.
type sunlitBush struct {
	tufts   []gladeTuft
	stands  int
	rustles []int
}

// newBush makes a bush of tufts heaped over the row it stands at, the nearer ones over the ones behind.
func newBush(seed dice, x, stands, width, height int, sunX float32, inks []frame.Color, rustles ...int) sunlitBush {
	made := sunlitBush{stands: stands, rustles: rustles}
	const layers = 3
	for layer := range layers {
		up := height * (layers - 1 - layer) / layers
		// The heap narrows towards its top
		half := float32(width) / 2 * (1 - 0.28*float32(layers-1-layer))
		for across := -half; across <= half; across += 3.2 {
			made.tufts = append(made.tufts, newTuft(&seed, x+int(across+seed.spread()), stands-up-2+int(1.4*seed.spread()),
				2.6, sunX, inks))
		}
	}
	return made
}

func (b *sunlitBush) draw(f *frame.Frame, g *glade, air *gladeAir) {
	shake := float32(0)
	for _, begins := range b.rustles {
		if since := air.step - begins; since >= 0 && since < rustling {
			shake = surge(since, 14, rustling)
		}
	}
	for index := range b.tufts {
		each := &b.tufts[index]
		aside := 0.45 * sway(air.step, each.lag)
		down := 0
		if shake > 0 {
			aside += 2.2 * shake * sinTurn(air.step*96+each.lag*5)
			down = int(1.9 * shake * sinTurn(air.step*70+each.lag*9))
		}
		each.draw(f, aside, down, 170+g.groundLight(air, each.x, b.stands)*86>>8)
	}
}

// blade is a stalk that bends in the wind, with a flower at its tip or none.
type blade struct {
	x, foot, height int
	color           frame.Color
	flower          *stamp
	u, v, lag       int
}

func (g *glade) newBlade(x, foot, height int, color frame.Color, flower *stamp) blade {
	u, v := g.overGround(x, foot)
	return blade{x: x, foot: foot, height: height, color: color, flower: flower, u: u, v: v, lag: x*19 + foot*11}
}

// drawBlades draws those that are rooted from one row to another, so that animals can pass between them.
func (g *glade) drawBlades(f *frame.Frame, blades []blade, air *gladeAir, from, to int) {
	for index := range blades {
		each := &blades[index]
		if each.foot < from || each.foot > to {
			continue
		}
		level := 105 + g.lightAt(air, each.u, each.v)*151>>8
		bend := sway(air.step, each.lag) * (0.35 + 0.22*float32(each.height))
		color := scaled(each.color, level)
		for up := range each.height {
			share := float32(up+1) / float32(each.height)
			layBetween(f, float32(each.x)+bend*share*share, each.foot-up, color, 256)
		}
		if each.flower != nil {
			left := float32(each.x-each.flower.width/2) + bend
			for _, petal := range each.flower.pixels {
				layBetween(f, left+float32(petal.x), each.foot-each.height-each.flower.height+1+int(petal.y),
					scaled(petal.c, level+30), 256)
			}
		}
	}
}

// gladeMushroom shines by itself, more and less in a period of its own.
type gladeMushroom struct {
	looks          *stamp
	x, stands      int
	light          frame.Color
	period, begins int
}

// mushroomHalo is how far a mushroom lights what is round it.
const mushroomHalo = 5

// haloLED is an LED near a mushroom, and how much of its light it gets.
type haloLED struct {
	x, y  int
	level float32
}

var mushroomHaloLEDs = func() (halo []haloLED) {
	for down := -mushroomHalo; down <= mushroomHalo; down++ {
		for across := -mushroomHalo; across <= mushroomHalo; across++ {
			out := math.Hypot(float64(across), float64(down)) / (mushroomHalo + 1)
			if level := float32(math.Pow(max(0, 1-out), 1.6)); level > 0.06 {
				halo = append(halo, haloLED{x: across, y: down, level: level})
			}
		}
	}
	return halo
}()

func (m *gladeMushroom) draw(f *frame.Frame, g *glade, air *gladeAir) {
	shine := breath(uint64(air.step+m.begins), m.period)
	middleX, middleY := m.x+m.looks.width/2, m.stands-m.looks.height+2
	for _, led := range mushroomHaloLEDs {
		glow(f, middleX+led.x, middleY+led.y, m.light, int(led.level*(50+140*shine)))
	}
	g.show(f, m.looks, m.x, m.stands-m.looks.height+1, m.stands, 165+int(91*shine))
}

// looks is one picture of an animal, facing right and facing left.
type looks struct{ right, left *stamp }

func newLooks(inks map[byte]frame.Color, rows ...string) looks {
	right := newStamp(inks, rows...)
	return looks{right: right, left: mirrored(right)}
}

func mirrored(s *stamp) *stamp {
	made := &stamp{width: s.width, height: s.height}
	for _, pixel := range s.pixels {
		made.pixels = append(made.pixels, stampPixel{int8(s.width-1) - pixel.x, pixel.y, pixel.c})
	}
	return made
}

func (l *looks) facing(left bool) *stamp {
	if left {
		return l.left
	}
	return l.right
}

// stop is where an animal is at a step, and how far above the ground: on a log, say. Between two of them it walks,
// or waits if they are the same place.
type stop struct {
	step  int
	x, up float32
}

// gladeCrossing is an animal's way through the picture, from its first stop to its last.
type gladeCrossing struct {
	gait
	// stride is how far it goes in each picture of its walk, and hop how high it leaps in a whole round of them.
	stride, hop float32
	stands      int
	way         []stop
}

func (c *gladeCrossing) draw(f *frame.Frame, g *glade, air *gladeAir) {
	next := 0
	for next < len(c.way) && c.way[next].step <= air.step {
		next++
	}
	if next == 0 || next == len(c.way) {
		return
	}
	from, to := c.way[next-1], c.way[next]
	along := float32(air.step-from.step) / float32(to.step-from.step)
	x, up := from.x+(to.x-from.x)*along, from.up+(to.up-from.up)*along
	heading := c.heading(next)
	picture := c.rest.facing(heading)
	if from.x != to.x {
		gone := max(x-c.way[0].x, c.way[0].x-x) / c.stride
		picture = c.walk[int(gone)%len(c.walk)].facing(heading)
		round := gone / float32(len(c.walk))
		up += c.hop * sinTurn(int(round*wholeTurn/2)&(wholeTurn/2-1))
	}
	level := 186 + g.groundLight(air, int(x)+picture.width/2, c.stands)*70>>8
	g.show(f, picture, int(x+64.5)-64, c.stands-picture.height+1-int(up+0.5), c.stands, level)
}

// heading reports whether the animal faces left on its way to a stop. While it waits it faces as it came.
func (c *gladeCrossing) heading(next int) bool {
	for ; next > 1 && c.way[next].x == c.way[next-1].x; next-- {
	}
	return c.way[next].x < c.way[next-1].x
}

// spot is a place in the picture.
type spot struct{ x, y float32 }

// flight is a bird's way through the air, along a curve that its two middle spots pull at.
type flight struct {
	begins, long int
	path         [4]spot
	// beat is how many steps a wing stays in each picture.
	beat  int
	wings []looks
}

func (l *flight) at(along float32) spot {
	back := 1 - along
	first, second, third, fourth := back*back*back, 3*back*back*along, 3*back*along*along, along*along*along
	return spot{
		first*l.path[0].x + second*l.path[1].x + third*l.path[2].x + fourth*l.path[3].x,
		first*l.path[0].y + second*l.path[1].y + third*l.path[2].y + fourth*l.path[3].y,
	}
}

func (l *flight) draw(f *frame.Frame, g *glade, air *gladeAir, stands int) {
	since := air.step - l.begins
	if since < 0 || since >= l.long {
		return
	}
	along := float32(since) / float32(l.long)
	here, ahead := l.at(along), l.at(along+0.02)
	picture := l.wings[since/l.beat%len(l.wings)].facing(ahead.x < here.x)
	g.show(f, picture, int(here.x+64.5)-64-picture.width/2, int(here.y+64.5)-64-picture.height/2, stands, 256)
}

// peep is something that comes out of hiding, stays a while and goes back the way it came.
type peep struct {
	looks        *stamp
	begins, long int
	hidden, out  spot
	stands       int
}

// peepMoves is how many steps it takes to come out, and to go back.
const peepMoves = 34

func (p *peep) draw(f *frame.Frame, g *glade, air *gladeAir) {
	since := air.step - p.begins
	if since < 0 || since >= p.long {
		return
	}
	share := min(ease(float32(since)/peepMoves), ease(float32(p.long-since)/peepMoves))
	x, y := p.hidden.x+(p.out.x-p.hidden.x)*share, p.hidden.y+(p.out.y-p.hidden.y)*share
	g.show(f, p.looks, int(x+64.5)-64, int(y+64.5)-64, p.stands, 215)
}

// butterfly wanders round a place of its own.
type butterfly struct {
	x, y, reachX, reachY float32
	periodX, periodY     int
	color                frame.Color
}

func (b *butterfly) draw(f *frame.Frame, air *gladeAir) {
	turnX := air.step % b.periodX * wholeTurn / b.periodX
	turnY := air.step % b.periodY * wholeTurn / b.periodY
	x := b.x + b.reachX*sinTurn(turnX) + 1.2*sinTurn(5*turnX)
	y := int(b.y + b.reachY*cosTurn(turnY) + 1.1*sinTurn(7*turnY))
	column := int(x)
	switch air.step / 5 % 4 {
	case 0, 1:
		f.Set(column-1, y-1, b.color)
		f.Set(column+1, y-1, b.color)
		f.Set(column-1, y, scaled(b.color, 190))
		f.Set(column+1, y, scaled(b.color, 190))
	default:
		f.Set(column, y-1, b.color)
	}
	f.Set(column, y, frame.Color{R: 60, G: 34, B: 30})
}

// gladeDrifter is a leaf or a petal that comes down through the air, lies for a while and is gone.
type gladeDrifter struct {
	x              float32
	top, ground    int
	period, begins int
	color          frame.Color
}

func (d *gladeDrifter) draw(f *frame.Frame, air *gladeAir) {
	const falling = 0.8
	along := float32((air.step+d.begins)%d.period) / float32(d.period)
	fall := min(along/falling, 1)
	turn := int(fall * 3 * wholeTurn)
	x := d.x + (1-fall)*2 + 3*sinTurn(turn) - 7*fall
	y := float32(d.top) + float32(d.ground-d.top)*fall + 0.8*cosTurn(2*turn)
	// It comes out of the leaves, and sinks into the grass
	cover := int(256 * min(1, along*12) * min(1, (1-along)*8))
	layBetween(f, x, int(y), d.color, cover)
	if cosTurn(turn) > 0.3 {
		layBetween(f, x+1, int(y), scaled(d.color, 170), cover)
	}
}

// mote is dust or a midge that shines where the sun catches it.
type mote struct {
	x, y           float32
	period, begins int
}

func scatterMotes(random *dice, count int, left, top, right, bottom float32) []mote {
	periods := [...]int{300, 360, 450, 600}
	motes := make([]mote, count)
	for index := range motes {
		period := periods[index%len(periods)]
		motes[index] = mote{x: left + (right-left)*random.roll(), y: top + (bottom-top)*random.roll(),
			period: period, begins: int(random.roll() * float32(period))}
	}
	return motes
}

func (m *mote) draw(f *frame.Frame, g *glade, air *gladeAir) {
	turn := (air.step + m.begins) % m.period * wholeTurn / m.period
	shine := sinTurn(turn / 2)
	glowAt(f, m.x+3.5*cosTurn(turn/2), m.y+2.5*sinTurn(turn), g.shaftColor, 230*shine*shine*float32(air.sun)/256)
}

// spider lets itself down on its thread and climbs up again.
type spider struct {
	x, top, shortest, longest int
	period, begins            int
	color                     frame.Color
}

func (s *spider) draw(f *frame.Frame, air *gladeAir) {
	hangs := s.shortest + int(float32(s.longest-s.shortest)*ease(1.6*breath(uint64(air.step+s.begins), s.period)-0.3)+0.5)
	glint := air.step / 9 % 40
	for down := range hangs {
		cover := 70
		if down == glint {
			cover = 220
		}
		lay(f, s.x, s.top+down, frame.Color{R: 225, G: 235, B: 220}, cover)
	}
	f.Set(s.x, s.top+hangs, s.color)
	f.Set(s.x, s.top+hangs+1, s.color)
	// Its legs work while it moves, and at times while it hangs
	if air.step/12%5 < 3 {
		f.Set(s.x-1, s.top+hangs, scaled(s.color, 150))
		f.Set(s.x+1, s.top+hangs, scaled(s.color, 150))
	}
}

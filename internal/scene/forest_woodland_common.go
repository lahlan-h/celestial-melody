package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// What the lived-in woodlands share: forests where somebody small has made a home. Nobody is ever seen in them;
// the lights, the doors and the washing tell it.

// woodlandLoopSteps is two minutes. Every period in a woodland divides it, so that all of them close together.
const woodlandLoopSteps = 120 * stepsPerSecond

// woodlandTurn is how far round its period a step is, as an angle.
func woodlandTurn(step, period int) int { return step % period * wholeTurn / period }

// woodlandSpan is a part of the loop, from one step to another. It may run over the end of the loop.
type woodlandSpan struct{ begins, ends int }

// share is how far into the span a step is, from 0 to 1, and whether it is in it at all.
func (span woodlandSpan) share(step int) (float32, bool) {
	since := (step - span.begins + woodlandLoopSteps) % woodlandLoopSteps
	length := (span.ends - span.begins + woodlandLoopSteps) % woodlandLoopSteps
	return float32(since) / float32(length), since < length
}

// presence is 1 within the span and 0 outside it, and takes so many steps to come and to go.
func (span woodlandSpan) presence(step, fade int) float32 {
	since := (step - span.begins + woodlandLoopSteps) % woodlandLoopSteps
	length := (span.ends - span.begins + woodlandLoopSteps) % woodlandLoopSteps
	if since >= length {
		return 0
	}
	return ease(float32(min(since, length-since)) / float32(fade))
}

// woodlandGrain is a value from 0 to 1 that belongs to a place, and has nothing to do with the one beside it.
func woodlandGrain(seed, x, y int) float32 {
	random := dice(uint32(x+97)*73856093 ^ uint32(y+89)*19349663 ^ uint32(seed+1)*83492791 | 1)
	random.roll()
	return random.roll()
}

// woodlandMottle is a value from 0 to 1 that changes smoothly from place to place.
func woodlandMottle(seed int, x, y float32) float32 {
	left, top := int(math.Floor(float64(x))), int(math.Floor(float64(y)))
	across, down := ease(x-float32(left)), ease(y-float32(top))
	upper := woodlandGrain(seed, left, top)*(1-across) + woodlandGrain(seed, left+1, top)*across
	lower := woodlandGrain(seed, left, top+1)*(1-across) + woodlandGrain(seed, left+1, top+1)*across
	return upper*(1-down) + lower*down
}

// woodlandTones are the few colours one thing is painted in, from its shadow to its light.
type woodlandTones []frame.Color

// at is the tone for a light from 0 to 1.
func (tones woodlandTones) at(light float32) frame.Color {
	return tones[min(int(clampUnit(light)*float32(len(tones))), len(tones)-1)]
}

// woodlandBrush paints one LED of whatever is being painted, a still picture or a layer that moves.
type woodlandBrush func(x, y int, c frame.Color)

// woodlandSkyStop is the colour of the sky at a row, which blends into the next one's.
type woodlandSkyStop struct {
	row   int
	color frame.Color
}

func paintWoodlandSky(still *frame.Frame, stops ...woodlandSkyStop) {
	for index, stop := range stops[:len(stops)-1] {
		next := stops[index+1]
		for y := stop.row; y < next.row; y++ {
			share := float32(y-stop.row) / float32(next.row-stop.row)
			still.FillRect(0, y, frame.Width, 1, mixed(stop.color, next.color, share))
		}
	}
}

// paintWoodlandClump paints a mass of leaves: round, ragged at its edge, and lit from above.
func paintWoodlandClump(paint woodlandBrush, centreX, centreY, reachX, reachY float32, tones woodlandTones,
	seed int) {
	for y := int(centreY - 1.4*reachY); y <= int(centreY+1.4*reachY); y++ {
		for x := int(centreX - 1.4*reachX); x <= int(centreX+1.4*reachX); x++ {
			across, down := (float32(x)-centreX)/reachX, (float32(y)-centreY)/reachY
			edge := 0.72 + 0.55*woodlandMottle(seed, float32(x)/2.2, float32(y)/2.2)
			if across*across+down*down > edge*edge {
				continue
			}
			leaves := woodlandMottle(seed+1, float32(x)/1.7, float32(y)/1.3)
			paint(x, y, tones.at(0.42-0.45*down-0.12*across+0.9*(leaves-0.5)))
		}
	}
}

// woodlandGirth is where the two sides of a trunk are at a row.
type woodlandGirth struct{ row, left, right float32 }

// paintWoodlandTrunk paints a trunk down through its girths, furrowed along its length. The light falls on it so
// far across, from 0 at its left side to 1 at its right.
func paintWoodlandTrunk(paint woodlandBrush, tones woodlandTones, seed int, lightFrom float32,
	girths ...woodlandGirth) {
	for index, upper := range girths[:len(girths)-1] {
		lower := girths[index+1]
		for y := int(upper.row); y < int(lower.row); y++ {
			share := (float32(y) - upper.row) / (lower.row - upper.row)
			left := upper.left + (lower.left-upper.left)*share
			right := upper.right + (lower.right-upper.right)*share
			for x := int(left + 0.5); x < int(right+0.5); x++ {
				across := (float32(x) - left) / (right - left)
				away := max(across-lightFrom, lightFrom-across)
				furrow := woodlandMottle(seed, 12*across/max(1, 12/(right-left)), float32(y)/5)
				paint(x, y, tones.at(0.8-0.85*away+0.75*(furrow-0.5)))
			}
		}
	}
}

// paintWoodlandLimb paints a branch from one place to another, thinner towards its end, that sags or, for a sag
// under 0, arches.
func paintWoodlandLimb(paint woodlandBrush, tones woodlandTones, fromX, fromY, toX, toY, sag, thickness float32) {
	const parts = 160
	for part := range parts + 1 {
		share := float32(part) / parts
		x := fromX + (toX-fromX)*share
		y := fromY + (toY-fromY)*share + sag*4*share*(1-share)
		thick := max(1, int(thickness*(1-0.75*share)+0.5))
		for down := range thick {
			paint(int(x), int(y)+down, tones.at(0.85-0.7*float32(down)/float32(thick)))
		}
	}
}

// paintWoodlandGround paints the forest floor from its upper edge to the foot of the picture, with blades of
// grass along the edge.
func paintWoodlandGround(still *frame.Frame, tones woodlandTones, seed int, top func(x int) int) {
	for x := range frame.Width {
		edge := top(x)
		if woodlandGrain(seed, x, 0) > 0.6 {
			edge--
		}
		for y := edge; y < frame.Height; y++ {
			light := 0.75 - 0.03*float32(y-edge) + 0.8*(woodlandMottle(seed, float32(x)/3, float32(y)/1.4)-0.5)
			still.Set(x, y, tones.at(light))
		}
	}
}

// steadyWoodland leaves no level in a still picture that is too low for an LED to hold: it is off, or bright enough.
func steadyWoodland(still *frame.Frame) {
	const lowest = 12
	for index, level := range still.Pix {
		if level < lowest/2 {
			still.Pix[index] = 0
		} else if level < lowest {
			still.Pix[index] = lowest
		}
	}
}

// woodlandLayer is a part of the picture that leans in the wind, painted once and drawn between LEDs.
type woodlandLayer struct {
	left, top, width, height int
	leaves                   []woodlandLeaf
	// seams is every place that the layer can cover, for draw to go through. finish makes them.
	seams []woodlandSeam
}

// woodlandLeaf is one LED of a layer. Its cover is 0 where the layer is open.
type woodlandLeaf struct{ red, green, blue, cover uint8 }

// woodlandSeam is a leaf and the one to its left, which share an LED while the layer is between two.
type woodlandSeam struct {
	column, row  uint8
	here, beside woodlandLeaf
}

func newWoodlandLayer(left, top, width, height int) *woodlandLayer {
	return &woodlandLayer{left: left, top: top, width: width, height: height, leaves: make([]woodlandLeaf, width*height)}
}

// paint colours one LED of the layer, at its place on the panel while nothing leans.
func (l *woodlandLayer) paint(x, y int, c frame.Color) {
	x, y = x-l.left, y-l.top
	if x >= 0 && x < l.width && y >= 0 && y < l.height {
		l.leaves[y*l.width+x] = woodlandLeaf{c.R, c.G, c.B, 255}
	}
}

// print paints a small picture onto the layer.
func (l *woodlandLayer) print(picture *stamp, x, y int) {
	for _, pixel := range picture.pixels {
		l.paint(x+int(pixel.x), y+int(pixel.y), pixel.c)
	}
}

// finish makes the layer ready to draw, once everything is painted on it.
func (l *woodlandLayer) finish() *woodlandLayer {
	for row := range l.height {
		var beside woodlandLeaf
		for column := range l.width + 1 {
			var here woodlandLeaf
			if column < l.width {
				here = l.leaves[row*l.width+column]
			}
			if here.cover|beside.cover != 0 {
				l.seams = append(l.seams, woodlandSeam{uint8(column), uint8(row), here, beside})
			}
			beside = here
		}
	}
	return l
}

// draw lays the layer over the picture, moved sideways by one distance at its top row and another at its foot,
// and evenly in between. The distances are in 1/256ths of an LED.
func (l *woodlandLayer) draw(f *frame.Frame, atTop, atFoot int) {
	l.drawAt(f, 0, atTop, atFoot)
}

// drawAt is draw for a layer that has also moved down by some rows.
func (l *woodlandLayer) drawAt(f *frame.Frame, down, atTop, atFoot int) {
	row, left, start, part := -1, 0, 0, 0
	for index := range l.seams {
		seam := &l.seams[index]
		if int(seam.row) != row {
			row = int(seam.row)
			shift := atTop + (atFoot-atTop)*row/max(l.height-1, 1)
			left, part = l.left+shift>>8, shift&255
			start = (l.top + row + down) * frame.Width
		}
		x := left + int(seam.column)
		at := (start + x) * 3
		if uint(x) >= frame.Width || uint(at) >= uint(len(f.Pix)) {
			continue
		}
		stay := 256 - part
		keep := 255 - (int(seam.here.cover)*stay+int(seam.beside.cover)*part)>>8
		pixel := f.Pix[at : at+3 : at+3]
		pixel[0] = uint8((int(pixel[0])*keep + int(seam.here.red)*stay + int(seam.beside.red)*part) >> 8)
		pixel[1] = uint8((int(pixel[1])*keep + int(seam.here.green)*stay + int(seam.beside.green)*part) >> 8)
		pixel[2] = uint8((int(pixel[2])*keep + int(seam.here.blue)*stay + int(seam.beside.blue)*part) >> 8)
	}
}

// woodlandWind is how far the trees lean at a step, from about -1 to 1: a slow sway with a quicker one in it.
func woodlandWind(step int) float32 {
	return 0.7*sinTurn(woodlandTurn(step, 240)) + 0.3*sinTurn(woodlandTurn(step, 144)+200)
}

// woodlandBush is a bush that shakes while something is in it.
type woodlandBush struct {
	leaves *woodlandLayer
	shakes []woodlandSpan
}

// newWoodlandBush paints a bush that stands on the row foot.
func newWoodlandBush(centreX, foot, reachX, reachY float32, tones woodlandTones, seed int,
	shakes ...woodlandSpan) woodlandBush {
	top := int(foot - 2.6*reachY)
	// Lit along the top and dark at the foot, to stand out from the ground behind it
	leaves := newWoodlandLayer(int(centreX-1.4*reachX)-1, top, int(2.8*reachX)+3, int(foot)-top+1)
	paintWoodlandClump(leaves.paint, centreX, foot-reachY, reachX, reachY, tones, seed)
	return woodlandBush{leaves: leaves.finish(), shakes: shakes}
}

func (b *woodlandBush) draw(f *frame.Frame, step int) {
	lean := 90 * woodlandWind(step+60)
	for _, shake := range b.shakes {
		lean += 420 * shake.presence(step, 12) * sinTurn(woodlandTurn(step, 9))
	}
	b.leaves.draw(f, int(lean), 0)
}

// woodlandLitPixel is a place that light falls on, by where its colour begins in the frame, and what the light adds
// there at its full.
type woodlandLitPixel struct {
	at     int
	gained frame.Color
}

// woodlandView is the picture while nothing moves, which every lamp lights in its own way, and the bare sky
// behind it, which none of them does.
type woodlandView struct{ seen, sky frame.Frame }

// isSky reports whether nothing stands before the sky at a place.
func (v *woodlandView) isSky(x, y int) bool { return v.seen.At(x, y) == v.sky.At(x, y) }

// gain is what a light adds at a place. What is there takes the light by how bright it is, so that bark and
// leaves show their grain in it.
func (v *woodlandView) gain(x, y int, light frame.Color, share float32) frame.Color {
	ground := v.seen.At(x, y)
	gained := func(ground, light uint8) uint8 {
		return uint8(min(255, share*float32(light)*(16+1.7*float32(ground))/256))
	}
	return frame.Color{R: gained(ground.R, light.R), G: gained(ground.G, light.G), B: gained(ground.B, light.B)}
}

// newWoodlandLitPixel is the place at a column and a row.
func newWoodlandLitPixel(x, y int, gained frame.Color) woodlandLitPixel {
	return woodlandLitPixel{(y*frame.Width + x) * 3, gained}
}

// woodlandShine is the light of one lamp on what stands round it.
type woodlandShine []woodlandLitPixel

// shineOf works out how a lamp at (x, y) lights the view as far as its reach. In the sky there is only a haze,
// close to the lamp.
func (v *woodlandView) shineOf(x, y, reach float32, light frame.Color) woodlandShine {
	var shine woodlandShine
	for row := range frame.Height {
		for column := range frame.Width {
			across, down := float32(column)-x, float32(row)-y
			near := 1 - (across*across+down*down)/(reach*reach)
			if near <= 0 {
				continue
			}
			gained := v.gain(column, row, light, near*near)
			if v.isSky(column, row) {
				near = max(0, 1-(across*across+down*down)/20)
				gained = scaled(light, int(60*near*near))
			}
			if max(gained.R, gained.G, gained.B) >= 8 {
				shine = append(shine, newWoodlandLitPixel(column, row, gained))
			}
		}
	}
	return shine
}

func (s woodlandShine) draw(f *frame.Frame, level int) {
	for index := range s {
		lit := &s[index]
		pixel := f.Pix[lit.at : lit.at+3 : lit.at+3]
		pixel[0] = woodlandBrightened(pixel[0], lit.gained.R, level)
		pixel[1] = woodlandBrightened(pixel[1], lit.gained.G, level)
		pixel[2] = woodlandBrightened(pixel[2], lit.gained.B, level)
	}
}

// woodlandBrightened is one channel of a place with so much light added, by a level of 256.
func woodlandBrightened(channel, gained uint8, level int) uint8 {
	return uint8(min(int(channel)+int(gained)*level>>8, 255))
}

// woodlandDapple is the light that comes down through the gaps between the leaves, and moves over the trunks and
// the ground as the trees sway.
type woodlandDapple struct {
	gaps *cloudMap
	// from is how open the leaves must be for light to come through, and slope how quickly it grows from there.
	from, slope int
	lit         []woodlandDapplePixel
}

// woodlandDapplePixel is a place under the leaves, and where that is on the map of the gaps between them.
type woodlandDapplePixel struct {
	column, row int
	woodlandLitPixel
}

// woodlandDappleReach is how many cells of its map the light moves to either side, and up and down, at most.
const woodlandDappleReach = 3

// newWoodlandDapple lets light of a colour fall on the view wherever falls says, so many times as strong as a
// lamp's. A place that no gap ever comes over is left out.
func newWoodlandDapple(view *woodlandView, light frame.Color, strength float32, from, slope int,
	falls func(x, y int) bool) *woodlandDapple {
	made := &woodlandDapple{gaps: newCloudMap(), from: from, slope: slope}
	for y := range frame.Height {
		for x := range frame.Width {
			if falls(x, y) && !view.isSky(x, y) && made.isEverOpen(x, y) {
				gained := view.gain(x, y, light, strength)
				made.lit = append(made.lit, woodlandDapplePixel{x, y, newWoodlandLitPixel(x, y, gained)})
			}
		}
	}
	return made
}

func (d *woodlandDapple) isEverOpen(x, y int) bool {
	for down := -woodlandDappleReach; down <= woodlandDappleReach; down++ {
		for across := -woodlandDappleReach; across <= woodlandDappleReach; across++ {
			if d.gaps.at((x+across)<<8, (y+down)<<8) > d.from {
				return true
			}
		}
	}
	return false
}

func (d *woodlandDapple) draw(f *frame.Frame, step int) {
	across := int(620 * woodlandWind(step))
	down := int(260 * sinTurn(woodlandTurn(step, 360)))
	// Every place reads the map as far between its cells as the others, so the four shares are worked out once
	left, top, right, below := across>>8, down>>8, across&255, down&255
	upperLeft, upperRight := (256-right)*(256-below), right*(256-below)
	lowerLeft, lowerRight := (256-right)*below, right*below
	for index := range d.lit {
		lit := &d.lit[index]
		column, row := lit.column+left, lit.row+top
		upper, lower := &d.gaps[row&(cloudRows-1)], &d.gaps[(row+1)&(cloudRows-1)]
		open := (int(upper[column&(cloudColumns-1)])*upperLeft + int(upper[(column+1)&(cloudColumns-1)])*upperRight +
			int(lower[column&(cloudColumns-1)])*lowerLeft + int(lower[(column+1)&(cloudColumns-1)])*lowerRight) >> 16
		if open <= d.from {
			continue
		}
		level := min((open-d.from)*d.slope, 256)
		pixel := f.Pix[lit.at : lit.at+3 : lit.at+3]
		pixel[0] = woodlandBrightened(pixel[0], lit.gained.R, level)
		pixel[1] = woodlandBrightened(pixel[1], lit.gained.G, level)
		pixel[2] = woodlandBrightened(pixel[2], lit.gained.B, level)
	}
}

// woodlandLampColor is the light of every flame in the woodlands.
var woodlandLampColor = frame.Color{R: 255, G: 158, B: 48}

// woodlandLantern hangs from a branch by a cord and swings.
type woodlandLantern struct {
	hung *woodlandLayer
	// swungLeft and swungRight are its light at either end of its swing, which are shared out in between.
	swungLeft, swungRight woodlandShine
	period, lead          int
}

// woodlandSwing is how far a lantern swings to either side.
const woodlandSwing = 1.5

// newWoodlandLantern hangs a lantern so many LEDs under a hook.
func newWoodlandLantern(view *woodlandView, hookX, hookY, cord, reach, period, lead int) woodlandLantern {
	hung := newWoodlandLayer(hookX-1, hookY, 3, cord+4)
	for down := range cord {
		hung.paint(hookX, hookY+down, frame.Color{R: 52, G: 38, B: 30})
	}
	hung.print(newStamp(map[byte]frame.Color{
		'i': {R: 92, G: 58, B: 30}, 'g': {R: 255, G: 150, B: 34}, 'h': {R: 255, G: 232, B: 150},
	}, ".i.", "ghg", "ghg", ".i."), hookX-1, hookY+cord)
	x, y := float32(hookX), float32(hookY+cord)+1.5
	return woodlandLantern{hung: hung.finish(), period: period, lead: lead,
		swungLeft:  view.shineOf(x-woodlandSwing, y, float32(reach), woodlandLampColor),
		swungRight: view.shineOf(x+woodlandSwing, y, float32(reach), woodlandLampColor)}
}

func (l *woodlandLantern) draw(f *frame.Frame, step int) {
	turn := woodlandTurn(step, l.period) + l.lead
	lean := 0.75*sinTurn(turn) + 0.25*sinTurn(2*turn+300)
	flame := 225 + 25*sinTurn(woodlandTurn(step, 75)+l.lead)
	l.swungLeft.draw(f, int(flame*(1-lean)/2))
	l.swungRight.draw(f, int(flame*(1+lean)/2))
	l.hung.draw(f, 0, int(lean*woodlandSwing*256))
}

// woodlandWindow is a window that somebody lights and puts out.
type woodlandWindow struct {
	glass *stamp
	x, y  int
	shine woodlandShine
	lit   []woodlandSpan
}

var woodlandWindowInks = map[byte]frame.Color{
	'f': {R: 104, G: 62, B: 34}, 'b': {R: 74, G: 42, B: 26}, 'g': {R: 18, G: 24, B: 44}, 'h': {R: 30, G: 40, B: 62},
}

// The windows there are. In them f is the frame, b a bar, and g and h the glass, darker and lighter.
var (
	woodlandRoundWindow = []string{".fff.", "fgbhf", "fbbbf", "fgbgf", ".fff."}
	woodlandTallWindow  = []string{".f.", "fhf", "fgf", "fbf", "fgf"}
	woodlandSmallWindow = []string{".ff.", "fhgf", "fggf", ".ff."}
)

// newWoodlandWindow paints the window, dark, into the still picture, and lights it in the spans given.
func newWoodlandWindow(still *frame.Frame, x, y int, rows []string, lit ...woodlandSpan) woodlandWindow {
	newStamp(woodlandWindowInks, rows...).draw(still, x, y)
	glass := &stamp{width: len(rows[0]), height: len(rows)}
	for down, row := range rows {
		for across := range len(row) {
			switch row[across] {
			case 'g':
				glass.pixels = append(glass.pixels, stampPixel{int8(across), int8(down), frame.Color{R: 255, G: 158, B: 38}})
			case 'h':
				glass.pixels = append(glass.pixels, stampPixel{int8(across), int8(down), frame.Color{R: 255, G: 214, B: 110}})
			case 'b':
				glass.pixels = append(glass.pixels, stampPixel{int8(across), int8(down), frame.Color{R: 168, G: 84, B: 24}})
			}
		}
	}
	return woodlandWindow{glass: glass, x: x, y: y, lit: lit}
}

// lightUp works out what the window lights round it, once the view is finished.
func (w *woodlandWindow) lightUp(view *woodlandView, reach float32) {
	middleX, middleY := float32(w.x)+float32(w.glass.width-1)/2, float32(w.y)+float32(w.glass.height-1)/2
	w.shine = view.shineOf(middleX, middleY, reach, woodlandLampColor)
}

func (w *woodlandWindow) draw(f *frame.Frame, step int) {
	shine := float32(0)
	for _, span := range w.lit {
		shine = max(shine, span.presence(step, 24))
	}
	if shine == 0 {
		return
	}
	shine *= 0.93 + 0.07*sinTurn(woodlandTurn(step, 100)+w.x*37)
	w.shine.draw(f, int(200*shine))
	for _, pixel := range w.glass.pixels {
		lay(f, w.x+int(pixel.x), w.y+int(pixel.y), pixel.c, int(256*shine))
	}
}

// woodlandDoor is a door that opens a crack, lets the light out, and closes.
type woodlandDoor struct {
	wood   *stamp
	x, y   int
	shine  woodlandShine
	opened []woodlandSpan
}

// newWoodlandDoor paints the door, shut, into the still picture. In its rows, w and v are the wood of the door
// itself, which is what opens.
func newWoodlandDoor(still *frame.Frame, x, y int, inks map[byte]frame.Color, rows []string,
	opened ...woodlandSpan) woodlandDoor {
	newStamp(inks, rows...).draw(still, x, y)
	door := woodlandDoor{wood: &stamp{width: len(rows[0]), height: len(rows)}, x: x, y: y, opened: opened}
	for down, row := range rows {
		for across := range len(row) {
			if row[across] == 'w' || row[across] == 'v' || row[across] == 'k' {
				door.wood.pixels = append(door.wood.pixels, stampPixel{int8(across), int8(down),
					frame.Color{R: 255, G: uint8(150 + 9*down), B: uint8(40 + 8*down)}})
			}
		}
	}
	return door
}

// lightUp works out what falls out of the door onto the ground before it, once the view is finished.
func (d *woodlandDoor) lightUp(view *woodlandView) {
	d.shine = view.shineOf(float32(d.x+d.wood.width/2+1), float32(d.y+d.wood.height+2), 9, woodlandLampColor)
}

func (d *woodlandDoor) draw(f *frame.Frame, step int) {
	open := float32(0)
	for _, span := range d.opened {
		open = max(open, span.presence(step, 40))
	}
	if open == 0 {
		return
	}
	d.shine.draw(f, int(256*open))
	// The door is hung on its left side, so the crack is at its right
	crack := open * 0.6 * float32(d.wood.width)
	for _, pixel := range d.wood.pixels {
		within := crack - float32(d.wood.width-2-int(pixel.x))
		if within > 0 {
			lay(f, d.x+int(pixel.x), d.y+int(pixel.y), pixel.c, int(256*min(within, 1)))
		}
	}
}

// woodlandSmoke is a thread of smoke from a chimney, that curls and thins as it rises.
type woodlandSmoke struct {
	x, y, height, drift float32
	color               frame.Color
}

func (s *woodlandSmoke) draw(f *frame.Frame, step int) {
	const puffs, period = 15, 360
	for puff := range puffs {
		risen := float32((step+puff*period/puffs)%period) / period
		curl := sinTurn(int(risen*1.6*wholeTurn) - woodlandTurn(step, 240))
		x := s.x + s.drift*risen*risen + (0.4+2.4*risen)*curl
		y := s.y - s.height*risen
		level := 190 * (1 - risen) * ease(risen*9)
		glowAt(f, x, y, s.color, level)
		glowAt(f, x+0.5+risen, y-0.6, s.color, level*0.6)
	}
}

// The colours that mushrooms glow in.
var (
	woodlandTealGlow = frame.Color{R: 30, G: 232, B: 200}
	woodlandRoseGlow = frame.Color{R: 255, G: 74, B: 150}
	woodlandBlueGlow = frame.Color{R: 70, G: 130, B: 255}
)

// woodlandMushroom glows, and its light swells and sinks on what grows round it.
type woodlandMushroom struct {
	picture      *stamp
	x, y         int
	shine        woodlandShine
	period, lead int
}

var (
	woodlandLargeMushroom = []string{"..c..", ".chc.", "cchcc", "..s..", "..s.."}
	woodlandSmallMushroom = []string{".h.", "ccc", ".s."}
	woodlandTallMushroom  = []string{".c.", "chc", ".s.", ".s."}
)

// newWoodlandMushroom stands a mushroom with its foot at a place. Its cap is of the colour of its light.
func newWoodlandMushroom(view *woodlandView, x, foot int, light frame.Color, rows []string,
	period, lead int) woodlandMushroom {
	picture := newStamp(map[byte]frame.Color{
		'c': light, 'h': mixed(light, frame.Color{R: 255, G: 255, B: 255}, 0.55),
		's': mixed(light, frame.Color{R: 150, G: 150, B: 140}, 0.7),
	}, rows...)
	return woodlandMushroom{picture: picture, x: x - picture.width/2, y: foot - picture.height + 1,
		shine:  view.shineOf(float32(x), float32(foot-picture.height+2), float32(2+picture.width), light),
		period: period, lead: lead}
}

func (m *woodlandMushroom) draw(f *frame.Frame, step int) {
	shine := breath(uint64(step+m.lead), m.period)
	m.shine.draw(f, 90+int(166*shine))
	for _, pixel := range m.picture.pixels {
		f.Set(m.x+int(pixel.x), m.y+int(pixel.y), scaled(pixel.c, 150+int(106*shine)))
	}
}

// woodlandFirefly drifts round a place of its own and glows once in every period.
type woodlandFirefly struct{ x, y, period, lead int }

func scatterWoodlandFireflies(count, left, top, width, height int, seed uint32) []woodlandFirefly {
	random := dice(seed)
	periods := [...]int{120, 144, 150, 180, 200, 225, 240}
	flies := make([]woodlandFirefly, count)
	for index := range flies {
		flies[index] = woodlandFirefly{x: left + int(random.roll()*float32(width)), y: top + int(random.roll()*float32(height)),
			period: periods[index%len(periods)], lead: int(random.roll() * 240)}
	}
	return flies
}

func (w *woodlandFirefly) draw(f *frame.Frame, step int) {
	turn := woodlandTurn(step+w.lead, w.period)
	shine := 0.5 - 0.5*cosTurn(turn)
	x := float32(w.x) + 3.2*cosTurn(woodlandTurn(step, 600)+w.lead*9) + sinTurn(turn)
	y := float32(w.y) + 1.8*sinTurn(woodlandTurn(step, 400)+w.lead*5)
	glowAt(f, x, y, frame.Color{R: 214, G: 255, B: 74}, 300*shine*shine)
}

// woodlandMoth flutters round a lamp, or a butterfly round a flower.
type woodlandMoth struct {
	x, y         float32
	period, lead int
	color        frame.Color
}

var woodlandMothColor = frame.Color{R: 236, G: 214, B: 176}

func (m *woodlandMoth) draw(f *frame.Frame, step int) {
	turn := woodlandTurn(step, m.period) + m.lead
	x := m.x + 3.4*cosTurn(turn) + 1.4*sinTurn(3*turn)
	y := m.y + 2.2*sinTurn(2*turn) + 1.1*cosTurn(5*turn)
	wings := 150 + 90*sinTurn(woodlandTurn(step, 8))
	glowAt(f, x, y, m.color, wings)
}

// woodlandStar twinkles where the sky is open.
type woodlandStar struct{ x, y, period, lead int }

// scatterWoodlandStars puts stars where the finished picture still shows the bare sky.
func scatterWoodlandStars(count, lowest int, view *woodlandView, seed uint32) []woodlandStar {
	random := dice(seed)
	periods := [...]int{120, 150, 180, 200, 225}
	var stars []woodlandStar
	for try := range count {
		x, y := int(random.roll()*frame.Width), int(random.roll()*float32(lowest))
		if view.isSky(x, y) {
			stars = append(stars, woodlandStar{x: x, y: y, period: periods[try%len(periods)], lead: int(random.roll() * 225)})
		}
	}
	return stars
}

func (s *woodlandStar) draw(f *frame.Frame, step int) {
	glow(f, s.x, s.y, starColor, 60+int(130*breath(uint64(step+s.lead), s.period)))
}

// woodlandPeep is a creature that looks out from behind something for a few seconds and draws back.
type woodlandPeep struct {
	watching, blinking *stamp
	x, y               int
	// fromX and fromY are how far off it is while it hides, and the rectangle where it can be seen at all.
	fromX, fromY             int
	left, top, right, bottom int
	seen                     []woodlandSpan
}

func (p *woodlandPeep) draw(f *frame.Frame, step int) {
	out := float32(0)
	for _, span := range p.seen {
		out = max(out, span.presence(step, 30))
	}
	if out == 0 {
		return
	}
	picture := p.watching
	if step%80 < 6 {
		picture = p.blinking
	}
	x := p.x + int(math.Round(float64(float32(p.fromX)*(1-out))))
	y := p.y + int(math.Round(float64(float32(p.fromY)*(1-out))))
	for _, pixel := range picture.pixels {
		column, row := x+int(pixel.x), y+int(pixel.y)
		if column >= p.left && column <= p.right && row >= p.top && row <= p.bottom {
			f.Set(column, row, pixel.c)
		}
	}
}

// newWoodlandPeep makes a creature of its picture, where e is an eye, which closes to the colour of the ink c.
func newWoodlandPeep(inks map[byte]frame.Color, x, y int, rows ...string) woodlandPeep {
	watching := newStamp(inks, rows...)
	blinking := &stamp{width: watching.width, height: watching.height, pixels: append([]stampPixel(nil), watching.pixels...)}
	for index := range blinking.pixels {
		if blinking.pixels[index].c == inks['e'] {
			blinking.pixels[index].c = inks['c']
		}
	}
	return woodlandPeep{watching: watching, blinking: blinking, x: x, y: y, right: frame.Width - 1, bottom: frame.Height - 1}
}

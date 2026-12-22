package director

import (
	"math"
	"math/rand/v2"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// tipSeconds is how long the tip takes. The times below are in milliseconds of it.
const tipSeconds = 1.1

const (
	// A pixel with no level above this is too dark to be a lamp that falls: it only goes out.
	loosestDark  = 34
	darkGoneBy   = 160
	coolingFrom  = 330
	coolingLasts = 350

	// emberGlow is how much of its colour a lamp keeps once it lies in the heap.
	// Much less, and a dim picture's embers would be below what an LED can show.
	emberGlow = 0.3
	// The embers go out one after another, the first of them once all the lamps have landed.
	embersDieFrom  = 760
	embersDieOver  = 230
	emberDiesLasts = 90

	// fallMillis is how long a fall of one row takes. A fall of n rows takes the root of n times as long.
	fallMillis = 50
	// rollMillis is how long a lamp needs at least for each column it moves sideways.
	rollMillis = 6

	// The heap is highest at heapPeak, to the left, which is the side the panel was tipped to.
	heapPeak    = 20
	heapReach   = frame.Width - heapPeak
	tallestHeap = 18
)

// tip lets go of the picture: its lamps slide off to the lower side, fall into a heap and go out as embers.
// It is how the panel is switched off by hand, so the next picture is black.
//
// It works the fall out at the first step and keeps it for the others, so two pictures cannot be tipped with
// the same tip at the same time.
type tip struct {
	// chance is a number from 0 up to 1 for each pixel, so that neighbours do not move as one.
	chance [frame.Width * frame.Height]float32

	lamps [frame.Width * frame.Height]looseLamp
	loose int

	// The pixels that are lamps, as plan sorts them
	fromFloor, fromLeft [frame.Width * frame.Height]uint16
}

// looseLamp is one lit pixel on its way from its place in the picture to its place in the heap.
type looseLamp struct {
	color          frame.Color
	x, y           float32
	across, down   float32
	leaves, travel float32
	dies           float32
}

func newTip() *tip {
	t := &tip{}
	random := rand.New(rand.NewPCG(11, 0))
	for index := range t.chance {
		t.chance[index] = random.Float32()
	}
	return t
}

func (t *tip) Draw(dst, from, to *frame.Frame, step, steps int) {
	if step >= steps {
		dst.CopyFrom(to)
		return
	}
	if step == 1 {
		t.plan(from)
	}
	now := float32(step) / float32(steps) * tipSeconds * 1000

	dst.Clear()
	if now < darkGoneBy {
		drawTheDark(dst, from, 1-now/darkGoneBy)
	}
	cooled := portion(now, coolingFrom, coolingLasts)
	for index := range t.lamps[:t.loose] {
		lamp := &t.lamps[index]
		gone := portion(now, lamp.leaves, lamp.travel)
		glow := (1 - (1-emberGlow)*cooled*gone) * (1 - portion(now, lamp.dies, emberDiesLasts))
		// Sideways it keeps its speed, and downwards it gathers it
		x, y := int(lamp.x+lamp.across*gone+0.5), int(lamp.y+lamp.down*gone*gone+0.5)
		dst.Set(x, y, lamp.color.Scaled(uint8(255*glow)))
	}
}

// drawTheDark draws the pixels that do not fall, at a part of their light.
func drawTheDark(dst, from *frame.Frame, light float32) {
	level := uint8(255 * light)
	for y := range frame.Height {
		for x := range frame.Width {
			if color := from.At(x, y); isDark(color) {
				dst.Set(x, y, color.Scaled(level))
			}
		}
	}
}

func isDark(c frame.Color) bool { return max(c.R, c.G, c.B) <= loosestDark }

// portion is how much of something that starts at from and lasts so long is over, 0 to 1.
func portion(now, from, lasts float32) float32 {
	return max(0, min(1, (now-from)/lasts))
}

// plan gives every lamp of the picture its place in the heap and works out its way there.
func (t *tip) plan(picture *frame.Frame) {
	lit := t.litFromFloor(picture)
	height := tallestHeap
	for height > 1 && heapSize(height) > len(lit) {
		height--
	}
	size := heapSize(height)

	t.loose = 0
	filled := 0
	for level := range height {
		left, right := heapRow(height, level)
		// A full picture has more lamps than the heap has places, so they share them evenly
		first, last := filled*len(lit)/size, (filled+right-left)*len(lit)/size
		filled += right - left

		// The lowest lamps land first and so lie lowest, or the heap would hang in the air until the others
		// came. Within a row of it they lie as they stood, so that few of them cross.
		layer := t.sortFromLeft(lit[first:last])
		for order, pixel := range layer {
			x, y := int(pixel)%frame.Width, int(pixel)/frame.Width
			across := left + order*(right-left)/len(layer) - x
			// Nothing falls upwards: a lamp that stood lower than its place only slides
			down := max(frame.Height-1-level-y, 0)
			chance := t.chance[pixel]
			t.lamps[t.loose] = looseLamp{
				color: picture.At(x, y),
				x:     float32(x), y: float32(y),
				across: float32(across), down: float32(down),
				// The lower side goes first
				leaves: float32(frame.Height-1-y)*2.2 + float32(x)*1.3 + chance*55,
				travel: max(fallMillis*float32(math.Sqrt(float64(max(down, 1)))),
					rollMillis*float32(max(across, -across))),
				dies: embersDieFrom + chance*embersDieOver,
			}
			t.loose++
		}
	}
}

// heapRow returns the columns, from left up to right, that a heap of the given height covers at a level above
// the floor.
func heapRow(height, level int) (left, right int) {
	covers := func(x int) bool {
		away := float32(x-heapPeak) / heapReach
		return float32(height)*(1-0.8*away*away) > float32(level)
	}
	left, right = heapPeak, heapPeak+1
	for left > 0 && covers(left-1) {
		left--
	}
	for right < frame.Width && covers(right) {
		right++
	}
	return left, right
}

// heapSize is how many lamps a heap of the given height has places for.
func heapSize(height int) int {
	size := 0
	for level := range height {
		left, right := heapRow(height, level)
		size += right - left
	}
	return size
}

// litFromFloor returns the picture's lamps from the lowest row up.
func (t *tip) litFromFloor(picture *frame.Frame) []uint16 {
	lit := t.fromFloor[:0]
	for y := frame.Height - 1; y >= 0; y-- {
		for x := range frame.Width {
			if !isDark(picture.At(x, y)) {
				lit = append(lit, uint16(y*frame.Width+x))
			}
		}
	}
	return lit
}

// sortFromLeft returns the same pixels from left to right.
func (t *tip) sortFromLeft(pixels []uint16) []uint16 {
	var ends [frame.Width + 1]int
	for _, pixel := range pixels {
		ends[pixel%frame.Width+1]++
	}
	for index := 1; index < len(ends); index++ {
		ends[index] += ends[index-1]
	}
	for _, pixel := range pixels {
		place := &ends[pixel%frame.Width]
		t.fromLeft[*place] = pixel
		*place++
	}
	return t.fromLeft[:len(pixels)]
}

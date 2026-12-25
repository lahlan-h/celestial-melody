package scene

import (
	"slices"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// visitor is something that crosses the sky of a page now and then, behind everything the page has to say: a
// shooting star, a comet, a probe on its way out.
type visitor struct {
	name string
	// lasts is how many steps it takes to cross. There are stepsPerSecond steps in a second.
	lasts int
	// weight is how often it comes beside the others: one of weight 3 comes three times as often as one of 1.
	weight int
	// draw paints it as it is the given number of steps after it came, onto a picture that is black but for
	// it. way differs from one visit to the next, for a visitor that does not always come the same way. It
	// stays within the rows of the sky, comes in from an edge or out of the dark and leaves the same way, and
	// must not allocate.
	draw func(f *frame.Frame, since int, way uint32, sky skyBand)
}

// skyBand is the rows of a page where its sky is open, from top to bottom, both within it.
type skyBand struct{ top, bottom int }

// visitors lists everything that may come. Each of the four files it is put together from holds the visitors of
// one kind.
var visitors = slices.Concat(phenomenonVisitors, spacecraftVisitors, strangerVisitors, whimsyVisitors)

const (
	// visitSlotSeconds is how often a visitor comes: once in every twenty minutes of the clock, at a moment of
	// its own within them.
	visitSlotSeconds = 20 * 60
	// earliestVisitSeconds keeps the top of the hour free, which belongs to the sun's flare.
	earliestVisitSeconds = 3 * 60
	// latestVisitSeconds leaves the slowest visitor the time to cross before the next may come.
	latestVisitSeconds = 19 * 60
	// visitMargin is the rows and columns along the panel's edges that no visitor lights. The trimmings of a
	// special day hang in the outer two and make way for any light right beside them, so with a visitor in the
	// third they would blink.
	visitMargin = 3
)

// The pages that are visited.
const (
	planetsPage uint32 = iota + 1
	earthPage
)

// visits decides when a visitor comes to a page, and draws it behind what the page shows.
type visits struct {
	// page tells the pages apart, so that they are not visited at the same moments by the same things.
	page uint32
	sky  skyBand
	// isOpen is where a visitor may show if nothing else does: not where the page writes, nor right beside it.
	isOpen [frame.Height][frame.Width]bool
	// backdrop is what the page draws only to set its scene, which a visitor may pass in front of: the bare
	// rings of the orbits, and nothing for a page whose sky is black. An LED that shows anything else is the
	// page's own and stays as it is.
	backdrop *frame.Frame

	// lastSecond is the clock on the wall as the last frame had it, if isWatching: a visitor comes only when its
	// moment is seen to pass, not when the clock is set or the page has just opened.
	isWatching bool
	lastSecond int64

	// visitor is the one that is crossing, nil while none is. It came at the tick cameAt.
	visitor *visitor
	cameAt  uint64
	way     uint32
	// picture is the visitor alone, before it is put behind the page.
	picture frame.Frame
}

// blackSky is the backdrop of a page that draws nothing behind what it shows.
var blackSky frame.Frame

// newVisits prepares the visits to a page. isWritten reports where the page writes, or so near that a light
// there would be read as part of it.
func newVisits(page uint32, sky skyBand, backdrop *frame.Frame, isWritten func(x, y int) bool) *visits {
	made := &visits{page: page, sky: sky, backdrop: backdrop}
	for y := visitMargin; y < frame.Height-visitMargin; y++ {
		for x := visitMargin; x < frame.Width-visitMargin; x++ {
			made.isOpen[y][x] = !isWritten(x, y)
		}
	}
	return made
}

// draw puts the visitor of the moment, if there is one, wherever the finished page is open and shows nothing
// but its backdrop.
func (v *visits) draw(f *frame.Frame, in *Inputs) {
	v.follow(in)
	if v.visitor == nil {
		return
	}
	if in.Tick < v.cameAt || int(stepsIn(in.Tick-v.cameAt, in)) >= v.visitor.lasts {
		v.visitor = nil
		return
	}
	v.picture.Clear()
	v.visitor.draw(&v.picture, int(stepsIn(in.Tick-v.cameAt, in)), v.way, v.sky)
	for y := visitMargin; y < frame.Height-visitMargin; y++ {
		for x := visitMargin; x < frame.Width-visitMargin; x++ {
			if !v.isOpen[y][x] {
				continue
			}
			lit := v.picture.At(x, y)
			if shown := f.At(x, y); lit != (frame.Color{}) && (shown == (frame.Color{}) || shown == v.backdrop.At(x, y)) {
				f.Set(x, y, lit)
			}
		}
	}
}

// follow lets a visitor in when its moment passes.
func (v *visits) follow(in *Inputs) {
	// By the clock on the wall, for in some zones its hour turns in the middle of twenty minutes of UTC
	_, aheadOfUTC := in.Now.Zone()
	second := in.Now.Unix() + int64(aheadOfUTC)
	wasWatching, before := v.isWatching, v.lastSecond
	v.isWatching, v.lastSecond = in.ClockSynced, second
	// A clock that jumps has been set, and says nothing about a moment having passed
	if !in.ClockSynced || !wasWatching || second <= before || second-before > 2 || v.visitor != nil {
		return
	}
	slot := second / visitSlotSeconds
	choice := scrambled(uint32(slot), v.page)
	due := slot*visitSlotSeconds + earliestVisitSeconds + int64(choice%(latestVisitSeconds-earliestVisitSeconds))
	if before < due && due <= second {
		v.begin(visitorChosenBy(scrambled(choice, 1)), in.Tick, scrambled(choice, 2))
	}
}

// begin lets that visitor in at once.
func (v *visits) begin(visitor *visitor, tick uint64, way uint32) {
	v.visitor, v.cameAt, v.way = visitor, tick, way
}

// visitorChosenBy returns the visitor that a number picks, each as often as its weight says, or nil when
// there are none.
func visitorChosenBy(number uint32) *visitor {
	total := 0
	for index := range visitors {
		total += visitors[index].weight
	}
	if total == 0 {
		return nil
	}
	left := int(number % uint32(total))
	for index := range visitors {
		if left -= visitors[index].weight; left < 0 {
			return &visitors[index]
		}
	}
	return nil
}

// scrambled turns two numbers into one that looks like chance, and is the same every time.
func scrambled(number, salt uint32) uint32 {
	number = (number ^ salt*0x9e3779b9) * 0x85ebca6b
	number ^= number >> 13
	number *= 0xc2b2ae35
	return number ^ number>>16
}

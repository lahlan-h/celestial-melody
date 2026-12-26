package scene

import (
	"slices"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// visitor is something that crosses the sky of a page now and then, behind everything the page has to say: a
// shooting star, a saucer that stops to look, the northern lights.
type visitor struct {
	name string
	// lasts is how many steps it takes to cross. There are stepsPerSecond steps in a second.
	lasts int
	// weight is how often it comes beside the others: one of weight 3 comes three times as often as one of 1.
	weight int
	// isSeenFromEarthOnly keeps it to the page of the weather: the northern lights do not hang among the planets.
	isSeenFromEarthOnly bool
	// draw paints it as it is the given number of steps after it came, onto a picture that is black but for
	// it. way differs from one visit to the next, for a visitor that does not always come the same way. It
	// lights nothing outside the rows of the sky, comes in from the left or the right edge or out of the dark
	// and leaves the same way, and must not allocate.
	draw func(f *frame.Frame, since int, way uint32, sky skyBand)
}

// skyBand is the rows of a page, from top to bottom and both within it, where nothing is written from one side
// of the panel to the other. A visitor keeps to them for the whole of its crossing: one that went higher or
// lower would pass behind a widget or the time and be cut off where nothing can be seen to hide it.
type skyBand struct{ top, bottom int }

// visitors lists everything that may come. Each of the four files it is put together from holds the visitors of
// one kind.
var visitors = slices.Concat(phenomenonVisitors, strangerVisitors, whimsyVisitors, earthSkyVisitors)

// comesTo tells whether it is one of those that visit a page.
func (v *visitor) comesTo(page uint32) bool { return page == earthPage || !v.isSeenFromEarthOnly }

const (
	// visitSlotSeconds is how often a visitor comes: once in every four minutes of the clock, at a moment of its
	// own within them. Nobody watches the display for long, so one that came much less often would hardly be
	// seen at all.
	visitSlotSeconds = 4 * 60
	// earliestVisitSeconds and latestVisitSeconds are the first and the last moment of the four minutes that a
	// visitor may come at. With half a minute left out at either end, one comes from one to seven minutes after
	// the one before, which is time for the slowest to cross, and the top of the hour stays free for the sun's
	// flare.
	earliestVisitSeconds = 30
	latestVisitSeconds   = visitSlotSeconds - 30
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
	// backdrop is what the page draws only to set its scene, as it is in this frame, which a visitor passes in
	// front of: the rings and trails of the orbits, the stars over the Earth. An LED that shows anything else is
	// the page's own and stays as it is.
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

// newVisits prepares the visits to a page.
func newVisits(page uint32, sky skyBand, backdrop *frame.Frame) *visits {
	return &visits{page: page, sky: sky, backdrop: backdrop}
}

// draw puts the visitor of the moment, if there is one, wherever the finished page shows nothing but its
// backdrop.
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
	for y := v.sky.top; y <= v.sky.bottom; y++ {
		for x := visitMargin; x < frame.Width-visitMargin; x++ {
			lit := v.picture.At(x, y)
			if shown := f.At(x, y); lit != (frame.Color{}) && (shown == (frame.Color{}) || shown == v.backdrop.At(x, y)) {
				f.Set(x, y, lit)
			}
		}
	}
}

// follow lets a visitor in when its moment passes.
func (v *visits) follow(in *Inputs) {
	// By the clock on the wall, for its hour does not turn with that of UTC everywhere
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
		v.begin(visitorChosenBy(scrambled(choice, 1), v.page), in.Tick, scrambled(choice, 2))
	}
}

// begin lets that visitor in at once.
func (v *visits) begin(visitor *visitor, tick uint64, way uint32) {
	v.visitor, v.cameAt, v.way = visitor, tick, way
}

// visitorChosenBy returns the visitor to a page that a number picks, each as often as its weight says, or nil
// when there are none.
func visitorChosenBy(number, page uint32) *visitor {
	total := 0
	for index := range visitors {
		if visitors[index].comesTo(page) {
			total += visitors[index].weight
		}
	}
	if total == 0 {
		return nil
	}
	left := int(number % uint32(total))
	for index := range visitors {
		if !visitors[index].comesTo(page) {
			continue
		}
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

package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// gardenLoopSteps is two minutes.
	gardenLoopSteps = 3600
	// gardenOpeningSteps is how long the garden takes to become what another book makes of it.
	gardenOpeningSteps = 150
)

// gardenPicture is a garden as it is painted once, and the things in it that move.
type gardenPicture struct {
	still  frame.Frame
	stars  []gardenStar
	blooms []bloom
	lily   lilyStage
	motes  int
	mist   *veil
}

// gardenMist lies over the far beds and the water, and is the same for every garden.
var gardenMist = sync.OnceValue(newGardenMist)

func newGardenMist() *veil {
	return newVeil(frame.Color{R: 40, G: 70, B: 130}, 104, 3, func(x, y int) float32 {
		return 120 - 20*float32(max(y-43, 43-y))
	}, asMist)
}

// unreadGarden is the garden before anything is known of the books.
var unreadGarden = sync.OnceValue(newUnreadGarden)

func newUnreadGarden() *Books { return NewBooks(0, 0, 0) }

func paintGarden(growth gardenGrowth) *gardenPicture {
	made := &gardenPicture{lily: growth.lily, motes: growth.motes, mist: gardenMist(), stars: starsOf(growth),
		blooms: gardenBlooms(gardenPlaces(), growth.blooms, growth.buds)}
	paintGardenGround(&made.still)
	paintFigures(&made.still, growth.figureStars)
	for index, place := range bedPlaces {
		if index >= growth.blooms+growth.buds {
			paintSprout(&made.still, place.x, place.foot)
		}
	}
	lightFrom := func(x, y, reach float32, color frame.Color) {
		for ledY := range frame.Height {
			for ledX := range frame.Width {
				falloff := 1 - float32(math.Hypot(float64(float32(ledX)-x), float64(float32(ledY)-y)))/reach
				if falloff > 0 && ledY > wallTop {
					glow(&made.still, ledX, ledY, color, int(48*falloff*falloff))
				}
			}
		}
	}
	for index := range made.blooms {
		one := &made.blooms[index]
		lightFrom(float32(one.x), float32(one.foot-one.height), one.reach, one.light)
	}
	if growth.lily == lilyOpen {
		lightFrom(lilyHeartX, lilyHeartY, 24, frame.Color{R: 230, G: 150, B: 190})
	}
	return made
}

// paintSprout draws what shows of a flower that is still to come.
func paintSprout(f *frame.Frame, x, foot int) {
	f.Set(x, foot, scaled(gardenSprout, 180))
	f.Set(x, foot-1, gardenSprout)
	f.Set(x-1, foot-2, gardenSprout)
	f.Set(x+1, foot-2, scaled(gardenSprout, 340))
}

// gardenPlaces are bedPlaces and after them the small flowers that fill the ground between.
var gardenPlaces = sync.OnceValue(func() []bedPlace {
	const wanted = 150
	random := dice(777)
	places := bedPlaces
	inks := [...]*bloomInks{&moonWhite, &iceBlue, &nightLilac, &paleRose, &iceBlue}
	for try := 0; try < 6000 && len(places) < wanted; try++ {
		x, y := int(random.roll()*frame.Width), wallFoot+2+int(random.roll()*20)
		place := bedPlace{x, y, 1, &posyHead, inks[int(random.roll()*5)]}
		apart := 4.5
		if len(places) > 44 {
			// The smallest flowers stand in drifts, each of one colour
			place.head, place.height, apart = &speckHead, 0, 2
			place.inks = inks[int(3+2*sinTurn(x*37)+1.4*sinTurn(y*90+x*11)+5)%5]
		}
		isFree := insidePond(x, y) < -0.25 && math.Abs(float64(x)-gateX) > 4
		for _, other := range places {
			isFree = isFree && math.Hypot(float64(x-other.x), float64(y-other.foot+other.height)) >= apart
		}
		if isFree {
			places = append(places, place)
		}
	}
	return places
})

// garden is the page of the books: a garden at night that has a flower and a star for every one finished this year,
// with the moon over it as it is tonight.
type garden struct {
	// isCounted writes the number of books over it.
	isCounted     bool
	shown, before *Books
	// opensAt is the tick at which shown took the place of before.
	opensAt uint64
	// moon is the moon over shown, which turns with the days, and moonBefore the one that stood over before.
	moon, moonBefore gardenMoon
	// shownUnderMoon and beforeUnderMoon are what stands still in each of the two.
	shownUnderMoon, beforeUnderMoon moonlitGarden
	from                            frame.Frame
}

// moonlitGarden is a garden's still picture with the moon in its sky. The moon changes so slowly that it is drawn
// anew only now and then.
type moonlitGarden struct {
	of      *gardenPicture
	moon    gardenMoon
	picture frame.Frame
}

// newGarden paints the garden of no books as well, which the render loop would otherwise do in its first frame.
func newGarden() Scene {
	unreadGarden()
	return &garden{isCounted: true}
}

// DrawGarden draws one moment of the garden without the count, for a picture of it apart from the display.
func DrawGarden(f *frame.Frame, in *Inputs) { new(garden).Draw(f, in) }

func (s *garden) Draw(f *frame.Frame, in *Inputs) {
	books := in.Books
	if books == nil {
		books = unreadGarden()
	}
	moon := gardenMoonNow(in)
	opened := stepsIn(in.Tick-s.opensAt, in)
	// A moon that comes up at once, as it does when the clock is set, opens like another book. One that comes while
	// another is opening waits for it, or the picture would jump
	if (s.shown != books || !s.moon.hangsAs(moon)) && (s.before == nil || opened >= gardenOpeningSteps) {
		s.before, s.beforeUnderMoon, s.moonBefore = s.shown, s.shownUnderMoon, s.moon
		s.shown, s.moon, s.opensAt, opened = books, moon, in.Tick, 0
	}
	if s.moon.hangsAs(moon) {
		// Its phase turns too slowly to be seen
		s.moon = moon
	}

	s.shownUnderMoon.draw(f, s.shown.garden, s.moon, in)
	s.writeCount(f, s.shown, in)
	if s.before != nil && opened < gardenOpeningSteps {
		// What another book brings opens slowly out of the garden as it was
		s.beforeUnderMoon.draw(&s.from, s.before.garden, s.moonBefore, in)
		s.writeCount(&s.from, s.before, in)
		f.Blend(&s.from, f, uint8(255*ease(float32(opened)/gardenOpeningSteps)))
	} else {
		s.before = nil
	}
}

// draw paints the whole frame but the count.
func (g *moonlitGarden) draw(f *frame.Frame, picture *gardenPicture, moon gardenMoon, in *Inputs) {
	if g.of != picture || g.moon != moon {
		g.of, g.moon, g.picture = picture, moon, picture.still
		moon.paint(&g.picture)
	}
	now := moonlitMoment{int(stepsIn(in.Tick, in) % gardenLoopSteps), gardenLoopSteps}

	layGround(f, &g.picture)
	for index := range picture.stars {
		one := &picture.stars[index]
		glow(f, one.x, one.y, one.color, one.level*(200+int(56*sinTurn(now.turn(one.times, one.begins))))>>8)
	}
	if g.moon.isUp {
		drawMoonOnWater(f, now, g.moon.litShare())
	}
	picture.mist.draw(f, cloudColumns*now.share(1, 0))
	paintLily(f, picture.lily)
	for index := range picture.blooms {
		picture.blooms[index].draw(f, now)
	}
	drawGlowFlies(f, now)
	drawMotes(f, picture.motes, now)
	silverMoth.draw(f, now.step)
	putOutTheFaintest(f)
}

// drawMoonOnWater lays the moon's light on the pond in short strokes, which the water shifts and breaks.
func drawMoonOnWater(f *frame.Frame, now moonlitMoment, share float32) {
	for y := pondTop; y < pondTop+12; y++ {
		down := float32(y - pondTop)
		reach := 1.2 + 0.25*down + 0.9*sinTurn(now.turn(23, y*370))
		middle := gardenMoonX + 1.1*sinTurn(now.turn(17, y*290))
		for x := int(middle - reach - 1); x <= int(middle+reach+1); x++ {
			cover := clampUnit(reach - max(float32(x)-middle, middle-float32(x)) + 0.5)
			if insidePond(x, y) > 0 {
				glow(f, x, y, gardenMoonBright, int((30+110*share)*cover*(0.75+0.25*sinTurn(now.turn(29, y*611)))))
			}
		}
	}
}

// writeCount writes how many books were finished in the upper right corner, which the stars keep clear of. Nothing
// is written before the books are known, or where a mark stands already.
func (s *garden) writeCount(f *frame.Frame, books *Books, in *Inputs) {
	if !s.isCounted || books == unreadGarden() || in.HasMark {
		return
	}
	var count phrase
	count.addNumber(books.Read)
	width := compactFace.width(count.text())
	compactFace.draw(f, frame.Width-1-width, 1, count.text(), widgetColor)
	widgetBook.draw(f, frame.Width-1-width-2-widgetBook.width, 1)
}

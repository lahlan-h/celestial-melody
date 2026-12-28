package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayPageInsteadSize is the size of the galaxy here beside the one that fills the panel. Its light then
	// ends just short of the widgets, so that nothing has to be shaded for them to be read.
	milkyWayPageInsteadSize = 0.8
	// milkyWayPageInsteadRadius is how far from the centre the galaxy is drawn, in LEDs.
	milkyWayPageInsteadRadius = 24.5

	// A star flashes once in every five seconds, at a moment of its own within them.
	milkyWayPageInsteadFlashEverySteps = 5 * stepsPerSecond
	milkyWayPageInsteadFlashRiseSteps  = 7
	milkyWayPageInsteadFlashSteps      = 26
	// milkyWayPageInsteadFlashes is how many flashes there are before the first star flashes again. By then the
	// galaxy has turned on, so that it does so elsewhere on the panel.
	milkyWayPageInsteadFlashes = 101
)

var milkyWayPageInsteadFlashColor = frame.Color{R: 214, G: 232, B: 255}

// milkyWayPageInstead is the galaxy where the solar system stands on its page, with that page's time and corners
// round it. It is a photograph: apart from its slow turning only a star glints in it now and then, and neither
// the minute nor the hour is marked.
type milkyWayPageInstead struct {
	photograph *milkyWayPageInsteadPhotograph
}

// milkyWayPageInsteadPhotograph is what is painted once and shared by every page that shows it.
type milkyWayPageInsteadPhotograph struct {
	galaxy  milkyWayObservatory
	flashes [milkyWayPageInsteadFlashes]milkyWayPageInsteadFlash
}

// milkyWayPageInsteadFlash is a star that flashes.
type milkyWayPageInsteadFlash struct {
	// reach is how far from the centre it is, in LEDs, and angle which way when the galaxy's loop begins, as a
	// share of wholeTurn.
	reach float32
	angle int
	// begins is how many steps of its five seconds have passed when it begins to brighten.
	begins int
}

var milkyWayPageInsteadPhotographed = sync.OnceValue(func() *milkyWayPageInsteadPhotograph {
	made := &milkyWayPageInsteadPhotograph{}
	plate := exposeMilkyWayObservatory()
	made.layGalaxy(plate)
	made.chooseFlashes(plate)
	return made
})

func newMilkyWayPageInstead() Scene {
	return &milkyWayPageInstead{milkyWayPageInsteadPhotographed()}
}

// layGalaxy winds the plate into rings, at the size and the place it has on this page.
func (p *milkyWayPageInsteadPhotograph) layGalaxy(plate *milkyWayObservatoryPlate) {
	const rings = int(milkyWayPageInsteadRadius*milkyWayObservatoryRingsPerLED) + 1
	for ring := range rings {
		reach := float64(ring) / milkyWayObservatoryRingsPerLED / milkyWayPageInsteadSize
		for bearing := range milkyWayObservatoryBearings {
			sine, cosine := math.Sincos(2 * math.Pi * float64(bearing) / milkyWayObservatoryBearings)
			light := plate.at(reach*cosine, reach*sine)
			p.galaxy.rings[ring*milkyWayObservatoryBearings+bearing] = light.developed()
		}
	}
	for y := range frame.Height {
		for x := range frame.Width {
			right, up := float64(x)-sunX, sunY-float64(y)
			reach := math.Hypot(right, up)
			if reach > milkyWayPageInsteadRadius {
				continue
			}
			bearing := math.Atan2(up, right) / (2 * math.Pi) * milkyWayObservatoryTurn
			p.galaxy.leds = append(p.galaxy.leds, milkyWayObservatoryLED{
				at:      ledAt(x, y),
				ring:    int(math.Round(reach*milkyWayObservatoryRingsPerLED)) * milkyWayObservatoryBearings,
				bearing: int(math.Round(bearing)) & (milkyWayObservatoryTurn - 1),
			})
		}
	}
}

// chooseFlashes picks the stars that flash, in the arms and each well away from the one before it.
func (p *milkyWayPageInsteadPhotograph) chooseFlashes(plate *milkyWayObservatoryPlate) {
	const (
		// Nearer the centre a flash would be lost in the light of the core, and further out it would stand alone
		nearest, furthest = 7.5, 21.0
		// faintestArm is the least light of an arm, as a level of blue, that a star is taken to belong to
		faintestArm    = 60
		leastApart     = 10.0
		blueLevelShift = 2*milkyWayObservatoryLane + milkyWayObservatoryFineness
	)
	random := dice(20261228)
	beforeRight, beforeUp := 0.0, 0.0
	for chosen := 0; chosen < len(p.flashes); {
		// The root spreads them evenly over the disc and not towards its middle
		reach := math.Sqrt(nearest*nearest + float64(random.roll())*(furthest*furthest-nearest*nearest))
		angle := int(random.roll() * wholeTurn)
		sine, cosine := math.Sincos(2 * math.Pi * float64(angle) / wholeTurn)
		right, up := reach*cosine, reach*sine
		light := plate.at(right/milkyWayPageInsteadSize, up/milkyWayPageInsteadSize)
		if light.developed()>>blueLevelShift < faintestArm || math.Hypot(right-beforeRight, up-beforeUp) < leastApart {
			continue
		}
		p.flashes[chosen] = milkyWayPageInsteadFlash{reach: float32(reach), angle: angle,
			begins: int(random.roll() * (milkyWayPageInsteadFlashEverySteps - milkyWayPageInsteadFlashSteps))}
		beforeRight, beforeUp = right, up
		chosen++
	}
}

func (s *milkyWayPageInstead) Draw(f *frame.Frame, in *Inputs) {
	step := stepsIn(in.Tick, in)
	s.photograph.galaxy.draw(f, int(step%milkyWayObservatoryLoopSteps))
	s.photograph.drawFlash(f, step)

	for index, widget := range in.Planets.Corners {
		if in.HasMark && corner(index) == topRight {
			// The mark would cut off a part of it
			continue
		}
		if days, isShown := daysCountedAt(corner(index), in); isShown {
			drawCountdown(f, corner(index), days)
			continue
		}
		drawWidget(f, corner(index), widget, in)
	}
	now, c := timeNow(in), timeColor
	if !in.ClockSynced {
		c = widgetColor
	}
	now.drawLarge(f, (frame.Width-now.largeWidth()+1)/2, timeTop, c)
}

// drawFlash adds the light of the star that is flashing, if one is.
func (p *milkyWayPageInsteadPhotograph) drawFlash(f *frame.Frame, step uint64) {
	flash := &p.flashes[step/milkyWayPageInsteadFlashEverySteps%milkyWayPageInsteadFlashes]
	since := int(step%milkyWayPageInsteadFlashEverySteps) - flash.begins
	if since < 0 || since >= milkyWayPageInsteadFlashSteps {
		return
	}
	// It stays on the one LED where it is brightest: shared between two, it would be a smudge and not a point
	brightestAt := (step - uint64(since) + milkyWayPageInsteadFlashRiseSteps) % milkyWayObservatoryLoopSteps
	angle := flash.angle - int(brightestAt*wholeTurn/milkyWayObservatoryLoopSteps)
	x := int(math.Round(float64(sunX + flash.reach*cosTurn(angle))))
	y := int(math.Round(float64(sunY - flash.reach*sinTurn(angle))))

	shine := surge(since, milkyWayPageInsteadFlashRiseSteps, milkyWayPageInsteadFlashSteps)
	glow(f, x, y, milkyWayPageInsteadFlashColor, int(300*shine))
	beside := int(96 * shine)
	glow(f, x-1, y, milkyWayPageInsteadFlashColor, beside)
	glow(f, x+1, y, milkyWayPageInsteadFlashColor, beside)
	glow(f, x, y-1, milkyWayPageInsteadFlashColor, beside)
	glow(f, x, y+1, milkyWayPageInsteadFlashColor, beside)
}

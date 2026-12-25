package scene

import (
	"math"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/orbit"
)

// Durations are in steps, of which there are stepsPerSecond whatever the panel's frame rate.
const (
	sunBreathSteps   = 180
	minuteFlashSteps = 45

	// On the hour the sun flares, and a ring of light leaves it that lights each orbit up whole as it passes
	hourFlareSteps   = 90
	waveDelaySteps   = 6
	hourSteps        = 210
	orbitGlowSteps   = 90
	planetFlareSteps = 44
	// waveReachesTimeSteps is when the ring reaches the foot of the panel and the time turns gold
	waveReachesTimeSteps = waveDelaySteps + 78

	settleSteps = 75
	// windingSteps is a whole number of turns of every planet at the speeds that windingAngle gives them
	windingSteps = 50 * wholeTurn
)

// planets is the solar system as it stands today, seen from nearly overhead, with the time at its foot and what
// the owner chose in the corners. The sun flashes as a minute turns, and more grandly on the hour.
type planets struct {
	// lastMinute counts from 1970 and is the minute that was last shown, if timeShown.
	timeShown  bool
	lastMinute int64
	turned     minuteTurn
	turnedAt   uint64

	// angles are where the planets belong. When the clock has just been set they glide there from
	// woundTo, where they had got to.
	angles, woundTo   planetAngles
	winding, settling bool
	settledFrom       uint64

	// resting is a picture of standing, kept because it seldom changes.
	resting  frame.Frame
	standing standing

	visits *visits
}

// planetAngles are directions from the sun, anticlockwise from the right, in 1/wholeTurn of a turn.
type planetAngles [planetsShown]int

// standing is everything that decides how the orbits and the planets are drawn.
type standing struct {
	angles         planetAngles
	orbits, trails bool
}

// minuteTurn is what the last change of minute was worth.
type minuteTurn uint8

const (
	turnUnmarked minuteTurn = iota
	turnOfMinute
	turnOfHour
)

// planetsSky is where a visitor may cross: the whole of the solar system, down to the time.
var planetsSky = skyBand{top: visitMargin, bottom: systemBottom - 1}

// isWrittenOnPlanets reports whether a corner's widget or the time can stand at a place, or right beside it.
func isWrittenOnPlanets(x, y int) bool {
	if y >= frame.Height-WidgetHeight-2 {
		return true
	}
	return y < WidgetHeight+2 && (x < WidgetWidth+2 || x >= frame.Width-WidgetWidth-2)
}

func newPlanets() Scene {
	s := &planets{visits: newVisits(planetsPage, planetsSky, bareOrbits, isWrittenOnPlanets)}
	s.standing.draw(&s.resting)
	return s
}

func (s *planets) Draw(f *frame.Frame, in *Inputs) {
	s.follow(in)
	if now := (standing{s.anglesNow(in), in.Planets.Orbits, in.Planets.Trails}); now != s.standing {
		s.standing = now
		s.standing.draw(&s.resting)
	}
	f.CopyFrom(&s.resting)

	since := int(stepsIn(in.Tick-s.turnedAt, in))
	flash, reach, gilding := float32(0), float32(0), float32(0)
	switch s.turned {
	case turnOfMinute:
		if since < minuteFlashSteps {
			flash = 0.8 * surge(since, 7, minuteFlashSteps)
			reach = 8 + 12*flash
		}
	case turnOfHour:
		if since < hourFlareSteps {
			flash = surge(since, 10, hourFlareSteps)
			reach = 8 + 26*flash
		}
		if since < hourSteps {
			drawWave(f, &s.standing.angles, since-waveDelaySteps)
			sinceGold := float32(since - waveReachesTimeSteps)
			gilding = ease((sinceGold+8)/8) * (1 - ease((sinceGold-20)/70))
		}
	}
	if flash > 0 {
		flare(f, sunX, sunY, reach, sunFlareColor, 560*flash)
	}
	drawSunDisc(f, breath(stepsIn(in.Tick, in), sunBreathSteps), flash)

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
	now, c := timeNow(in), mixed(timeColor, gildedColor, gilding)
	if !in.ClockSynced {
		c = widgetColor
	}
	now.drawLarge(f, (frame.Width-now.largeWidth()+1)/2, timeTop, c)
	s.visits.draw(f, in)
}

// follow notices the clock being set and the minute changing.
func (s *planets) follow(in *Inputs) {
	if !in.ClockSynced {
		s.timeShown, s.turned, s.settling = false, turnUnmarked, false
		s.winding, s.woundTo = true, windingAngles(stepsIn(in.Tick, in))
		return
	}
	minute := in.Now.Unix() / 60
	if s.timeShown && minute == s.lastMinute {
		return
	}

	// Only a minute that was seen to pass is marked: not the clock being set, nor a screen just opened
	s.turned = turnUnmarked
	if s.timeShown && minute == s.lastMinute+1 {
		s.turned, s.turnedAt = turnOfMinute, in.Tick
		if in.Now.Minute() == 0 {
			s.turned = turnOfHour
		}
	}
	if s.winding {
		s.winding, s.settling, s.settledFrom = false, true, in.Tick
	}
	s.timeShown, s.lastMinute = true, minute
	s.angles = anglesAt(in.Now)
}

// anglesNow is where the planets are to be drawn.
func (s *planets) anglesNow(in *Inputs) planetAngles {
	if s.winding {
		return s.woundTo
	}
	if !s.settling {
		return s.angles
	}
	share := ease(float32(stepsIn(in.Tick-s.settledFrom, in)) / settleSteps)
	s.settling = share < 1
	var between planetAngles
	for index, from := range s.woundTo {
		ahead := (s.angles[index] - from) & (wholeTurn - 1)
		between[index] = (from + int(float32(ahead)*share)) & (wholeTurn - 1)
	}
	return between
}

// stepsIn is how many steps the given number of frames takes.
func stepsIn(ticks uint64, in *Inputs) uint64 {
	return ticks * stepsPerSecond / uint64(in.TicksPerSecond)
}

func anglesAt(moment time.Time) planetAngles {
	var angles planetAngles
	for index := range angles {
		longitude := orbit.PositionOf(orbit.Planet(index), moment).Longitude
		angles[index] = int(math.Round(longitude/360*wholeTurn)) & (wholeTurn - 1)
	}
	return angles
}

// windingAngles turns the planets like an orrery being wound, the inner ones faster. While nobody knows the
// date they claim nothing.
func windingAngles(step uint64) planetAngles {
	var angles planetAngles
	wound := int(step % windingSteps)
	for index := range angles {
		angles[index] = (index*389 + wound*(120-17*index)/50) & (wholeTurn - 1)
	}
	return angles
}

package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// The galaxy keeps the size it has alone, and stands round the place of the sun on the solar-system page: a
	// little higher than the middle, so that its core is as far from the time as from the upper corners.
	milkyWayPageFullframeCentreX = sunX
	milkyWayPageFullframeCentreY = sunY

	// milkyWayPageFullframeSwellSteps is how long the core takes to swell on the hour and to sink again, and
	// milkyWayPageFullframeSwellRise how long until it is at its largest.
	milkyWayPageFullframeSwellSteps = hourSteps
	milkyWayPageFullframeSwellRise  = 60
)

// milkyWayPageFullframe is the solar-system page with the whole galaxy in place of the planets, as large as the
// panel. The corners and the time are written over it, and its light sinks round them. A star of its arms
// explodes now and then, and its core swells on the hour.
type milkyWayPageFullframe struct {
	picture *milkyWayPageFullframePicture
	writing milkyWayPageFullframeWriting

	// lastMinute counts from 1970 and is the minute that was last shown, if timeShown.
	timeShown  bool
	lastMinute int64
	// hourTurnedAt is the tick at which the hour was last seen to turn, if hourTurned.
	hourTurned   bool
	hourTurnedAt uint64
}

// milkyWayPageFullframePicture is what is painted once and shared by every page.
type milkyWayPageFullframePicture struct {
	galaxy milkyWayObservatory
	swell  []milkyWayPageFullframeSwellLED
}

// milkyWayPageFullframeSwellLED is an LED that the core reaches as it swells, and the light it then adds there.
type milkyWayPageFullframeSwellLED struct{ x, y, level int }

var milkyWayPageFullframePainted = sync.OnceValue(func() *milkyWayPageFullframePicture {
	alone := newMilkyWayObservatory().(*milkyWayObservatory)
	// Without the stars of the foreground, which stand where the corners are written
	made := &milkyWayPageFullframePicture{galaxy: milkyWayObservatory{rings: alone.rings}}
	for index, light := range made.galaxy.rings {
		made.galaxy.rings[index] = milkyWayPageFullframeDimmed(light)
	}
	for y := range frame.Height {
		for x := range frame.Width {
			right, up := float64(x)-milkyWayPageFullframeCentreX, milkyWayPageFullframeCentreY-float64(y)
			reach := math.Hypot(right, up)
			if reach > milkyWayObservatoryRadius {
				continue
			}
			bearing := math.Atan2(up, right) / (2 * math.Pi) * milkyWayObservatoryTurn
			made.galaxy.leds = append(made.galaxy.leds, milkyWayObservatoryLED{
				at:      ledAt(x, y),
				ring:    int(math.Round(reach*milkyWayObservatoryRingsPerLED)) * milkyWayObservatoryBearings,
				bearing: int(math.Round(bearing)) & (milkyWayObservatoryTurn - 1),
			})
			const swellLevel, swellWidth = 130, 4.6
			if level := int(swellLevel * milkyWayObservatoryBell(reach, swellWidth)); level >= faintest {
				made.swell = append(made.swell, milkyWayPageFullframeSwellLED{x, y, level})
			}
		}
	}
	return made
})

// milkyWayPageFullframeDimmed is a light of the galaxy a little under the one it has alone, for the writing and the
// exploding stars add theirs to the page.
func milkyWayPageFullframeDimmed(light uint64) uint64 {
	const kept, lane = 240, milkyWayObservatoryLane
	dimmed := uint64(0)
	for shift := 0; shift < 3*lane; shift += lane {
		dimmed |= light >> shift & (1<<lane - 1) * kept >> 8 << shift
	}
	return dimmed
}

func newMilkyWayPageFullframe() Scene {
	return &milkyWayPageFullframe{picture: milkyWayPageFullframePainted()}
}

func (s *milkyWayPageFullframe) Draw(f *frame.Frame, in *Inputs) {
	s.follow(in)
	step := stepsIn(in.Tick, in)
	s.picture.galaxy.draw(f, int(step%milkyWayObservatoryLoopSteps))
	drawMilkyWayPageFullframeNova(f, step)

	gilding := float32(0)
	if s.hourTurned {
		since := int(stepsIn(in.Tick-s.hourTurnedAt, in))
		if since < milkyWayPageFullframeSwellSteps {
			swelling := surge(since, milkyWayPageFullframeSwellRise, milkyWayPageFullframeSwellSteps)
			for _, led := range s.picture.swell {
				glow(f, led.x, led.y, sunBodyColor, int(float32(led.level)*swelling))
			}
			// The time turns gold when it does over the planets
			sinceGold := float32(since - waveReachesTimeSteps)
			gilding = ease((sinceGold+8)/8) * (1 - ease((sinceGold-20)/70))
		}
	}
	s.writing.draw(f, in, gilding)
}

// follow notices the hour turning.
func (s *milkyWayPageFullframe) follow(in *Inputs) {
	if !in.ClockSynced {
		s.timeShown, s.hourTurned = false, false
		return
	}
	minute := in.Now.Unix() / 60
	// Only an hour that was seen to turn is marked: not the clock being set, nor a screen just opened
	if s.timeShown && minute == s.lastMinute+1 && in.Now.Minute() == 0 {
		s.hourTurned, s.hourTurnedAt = true, in.Tick
	}
	s.timeShown, s.lastMinute = true, minute
}

package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// Durations are in steps, of which there are stepsPerSecond whatever the panel's frame rate. Places in the galaxy
// are in LEDs from its centre, to the right and up, as it lies when its loop begins.
const (
	// milkyWayPageHomeScale is how large the galaxy is beside the one that has the panel to itself, so that its
	// arms end where the outermost orbit would.
	milkyWayPageHomeScale = 0.86
	milkyWayPageHomeRings = 28 * milkyWayObservatoryRingsPerLED

	// milkyWayPageHomeSunReach is how far out the sun lies, a little over half way, in the middle of the Orion Spur.
	milkyWayPageHomeSunReach = 17.8

	// On the hour the light that leaves the sun crosses the whole galaxy, and the arms glow for a while after it
	milkyWayPageHomeWaveFades = 48
	milkyWayPageHomeArmsGlow  = 80

	// A star flashes once in every milkyWayPageHomeGlintEvery steps, at a moment of its own within them, so that
	// somebody who glances up for ten seconds sees one.
	milkyWayPageHomeGlintEvery = 7 * stepsPerSecond
	milkyWayPageHomeGlintLasts = 44
	milkyWayPageHomeGlintRise  = 11
	milkyWayPageHomeGlintStars = 64
)

var (
	milkyWayPageHomeSunColor   = frame.Color{R: 255, G: 184, B: 60}
	milkyWayPageHomeGlintColor = frame.Color{R: 206, G: 228, B: 255}
)

// milkyWayPageHome is the solar-system page seen from much further away: the galaxy turns where the planets did,
// and the sun is one gold point in it, which flashes as a minute turns and more grandly on the hour. Now and then
// another star flashes, white.
type milkyWayPageHome struct {
	galaxy *milkyWayPageHomeGalaxy

	// lastMinute counts from 1970 and is the minute that was last shown, if timeShown.
	timeShown  bool
	lastMinute int64
	turned     minuteTurn
	turnedAt   uint64
}

// milkyWayPageHomePlace is a place in the galaxy, or on the panel in columns and rows.
type milkyWayPageHomePlace struct{ x, y float64 }

// milkyWayPageHomeGalaxy is what is painted once, and only read afterwards.
type milkyWayPageHomeGalaxy struct {
	// rings holds the light at every bearing of every ring, as milkyWayObservatory.rings does.
	rings [milkyWayPageHomeRings * milkyWayObservatoryBearings]uint64
	leds  []milkyWayPageHomeLED
	// clearance is how much light an LED may show, of 256: less the nearer it lies to where something is written.
	// shaded are those that may not show all of it.
	clearance [frame.Height][frame.Width]uint16
	shaded    []milkyWayPageHomeShade
	sun       milkyWayPageHomePlace
	// stars are those that flash.
	stars [milkyWayPageHomeGlintStars]milkyWayPageHomePlace
}

// milkyWayPageHomeLED is an LED that the galaxy passes over.
type milkyWayPageHomeLED struct {
	milkyWayObservatoryLED
	// x and y are its column and its row.
	x, y float32
	// crest is how brightly the hour's ring of light shows there, of 256. It dies away with the galaxy's own light
	// and does not run on through empty sky.
	crest float32
}

// milkyWayPageHomeShade is an LED whose levels begin at a place in a frame, and how much of them it keeps, of 256.
type milkyWayPageHomeShade struct{ at, keeps int }

var milkyWayPageHomePainted = sync.OnceValue(paintMilkyWayPageHome)

func newMilkyWayPageHome() Scene { return &milkyWayPageHome{galaxy: milkyWayPageHomePainted()} }

func paintMilkyWayPageHome() *milkyWayPageHomeGalaxy {
	made := &milkyWayPageHomeGalaxy{}
	plate := exposeMilkyWayObservatory()
	for ring := range milkyWayPageHomeRings {
		reach := float64(ring) / milkyWayObservatoryRingsPerLED / milkyWayPageHomeScale
		for bearing := range milkyWayObservatoryBearings {
			sine, cosine := math.Sincos(2 * math.Pi * float64(bearing) / milkyWayObservatoryBearings)
			made.rings[ring*milkyWayObservatoryBearings+bearing] = plate.at(reach*cosine, reach*sine).developed()
		}
	}
	for y := range frame.Height {
		for x := range frame.Width {
			clearance := milkyWayPageHomeClearance(x, y)
			made.clearance[y][x] = uint16(clearance)
			if clearance < 256 {
				made.shaded = append(made.shaded, milkyWayPageHomeShade{ledAt(x, y), clearance})
			}
			right, up := float64(x)-sunX, sunY-float64(y)
			ring := int(math.Round(math.Hypot(right, up) * milkyWayObservatoryRingsPerLED))
			if ring >= milkyWayPageHomeRings || clearance == 0 {
				continue
			}
			bearing := int(math.Round(math.Atan2(up, right) / (2 * math.Pi) * milkyWayObservatoryTurn))
			made.leds = append(made.leds, milkyWayPageHomeLED{
				milkyWayObservatoryLED: milkyWayObservatoryLED{at: ledAt(x, y),
					ring: ring * milkyWayObservatoryBearings, bearing: bearing & (milkyWayObservatoryTurn - 1)},
				x: float32(x), y: float32(y),
				crest: 130 * clampUnit(float32(milkyWayPageHomeRings-ring)/(6*milkyWayObservatoryRingsPerLED)),
			})
		}
	}

	orionSpur := &milkyWayObservatoryArms[2]
	made.sun = milkyWayPageHomeIn(orionSpur, milkyWayPageHomeSunReach)
	random := dice(2612)
	for index := range made.stars {
		// Far enough from the sun that nobody takes one for the other
		const besideSun = 9
		for star := &made.stars[index]; *star == (milkyWayPageHomePlace{}) || star.awayFrom(made.sun) < besideSun; {
			arm := &milkyWayObservatoryArms[int(random.roll()*float32(len(milkyWayObservatoryArms)))]
			*star = milkyWayPageHomeIn(arm, arm.from+2+float64(random.roll())*(arm.to-arm.from-6))
		}
	}
	return made
}

// milkyWayPageHomeIn is the place in the middle of an arm at a reach, which is that of the galaxy at its full size.
func milkyWayPageHomeIn(arm *milkyWayObservatoryArm, reach float64) milkyWayPageHomePlace {
	sine, cosine := math.Sincos(arm.angleAt(reach))
	return milkyWayPageHomePlace{reach * cosine * milkyWayPageHomeScale, reach * sine * milkyWayPageHomeScale}
}

func (p milkyWayPageHomePlace) awayFrom(other milkyWayPageHomePlace) float64 {
	return math.Hypot(p.x-other.x, p.y-other.y)
}

// milkyWayPageHomeClearance is how much of its light an LED may show, of 256, for what is written to be read: none
// right beside it, and all of it a few LEDs further off.
func milkyWayPageHomeClearance(x, y int) int {
	const (
		darkFor, wholeFrom = 1.5, 5.5
		// The second line of a widget is narrower than its first
		secondLineWidth = 13
		timeWidth       = 46
	)
	away := math.Inf(1)
	keepFrom := func(left, top, width, height int) {
		away = min(away, math.Hypot(float64(beyond(x, left, width)), float64(beyond(y, top, height))))
	}
	for _, place := range [...]corner{topLeft, topRight} {
		keepFrom(place.left(WidgetWidth), 0, WidgetWidth, TextHeight)
		keepFrom(place.left(secondLineWidth), 0, secondLineWidth, WidgetHeight)
	}
	for _, place := range [...]corner{bottomLeft, bottomRight} {
		keepFrom(place.left(WidgetWidth), place.top(WidgetHeight), WidgetWidth, WidgetHeight)
	}
	keepFrom((frame.Width-timeWidth)/2, timeTop, timeWidth, largeHeight)
	return int(256 * ease(float32((away-darkFor)/(wholeFrom-darkFor))))
}

func (s *milkyWayPageHome) Draw(f *frame.Frame, in *Inputs) {
	s.follow(in)
	step := stepsIn(in.Tick, in)
	s.galaxy.draw(f, step)

	since := int(stepsIn(in.Tick-s.turnedAt, in))
	flash, reach, gilding := float32(0), float32(0), float32(0)
	switch s.turned {
	case turnOfMinute:
		if since < minuteFlashSteps {
			flash = 0.6 * surge(since, 9, minuteFlashSteps)
			reach = 3 + 5*flash
		}
	case turnOfHour:
		if since < hourFlareSteps {
			flash = surge(since, 12, hourFlareSteps)
			reach = 5 + 19*flash
		}
		// The light goes out from where the sun was when it left
		from := milkyWayPageHomeOnPanel(s.galaxy.sun, stepsIn(s.turnedAt, in))
		s.galaxy.drawWave(f, from, since-waveDelaySteps)
		reachesTime := from.awayFrom(milkyWayPageHomePlace{sunX, timeTop + largeHeight/2}) / waveSpeed
		sinceGold := float32(since-waveDelaySteps) - float32(reachesTime)
		gilding = ease((sinceGold+8)/8) * (1 - ease((sinceGold-20)/70))
	}
	s.galaxy.drawGlint(f, step)
	s.galaxy.drawSun(f, step, flash, reach)
	for _, led := range s.galaxy.shaded {
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		for channel, level := range pixel {
			pixel[channel] = uint8(int(level) * led.keeps >> 8)
		}
	}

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
}

// follow notices the minute changing.
func (s *milkyWayPageHome) follow(in *Inputs) {
	if !in.ClockSynced {
		s.timeShown, s.turned = false, turnUnmarked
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
	s.timeShown, s.lastMinute = true, minute
}

// draw paints the galaxy as it lies at a step, and nothing else.
func (g *milkyWayPageHomeGalaxy) draw(f *frame.Frame, step uint64) {
	const (
		shift = 8 + milkyWayObservatoryFineness
		half  = 1 << (shift - 1)
		// halves rounds each of the three colours to the nearest level
		halves = half | half<<milkyWayObservatoryLane | half<<(2*milkyWayObservatoryLane)
	)
	f.Clear()
	turned := int(step%milkyWayObservatoryLoopSteps) * milkyWayObservatoryTurn / milkyWayObservatoryLoopSteps
	for index := range g.leds {
		led := &g.leds[index]
		// What stands at an LED now lay further anticlockwise when the loop began
		place := led.bearing + turned
		bearing, share := place>>8, uint64(place&255)
		light := g.rings[led.ring+bearing&(milkyWayObservatoryBearings-1)]*(256-share) +
			g.rings[led.ring+(bearing+1)&(milkyWayObservatoryBearings-1)]*share + halves
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0] = uint8(light >> shift)
		pixel[1] = uint8(light >> (shift + milkyWayObservatoryLane))
		pixel[2] = uint8(light >> (shift + 2*milkyWayObservatoryLane))
	}
}

// milkyWayPageHomeOnPanel is the column and the row where a place in the galaxy stands at a step.
func milkyWayPageHomeOnPanel(place milkyWayPageHomePlace, step uint64) milkyWayPageHomePlace {
	turned := 2 * math.Pi * float64(step%milkyWayObservatoryLoopSteps) / milkyWayObservatoryLoopSteps
	sine, cosine := math.Sincos(turned)
	return milkyWayPageHomePlace{sunX + place.x*cosine + place.y*sine, sunY - place.y*cosine + place.x*sine}
}

// drawSun draws the sun, a gold point that breathes as the one of the planets does, and its flash.
func (g *milkyWayPageHomeGalaxy) drawSun(f *frame.Frame, step uint64, flash, reach float32) {
	// The sun lies in a hollow of the galaxy's gas, and here that is what keeps it from being lost among the stars
	const pointWidth, hollowWidth, around = 0.64, 1.9, 4
	sun := milkyWayPageHomeOnPanel(g.sun, step)
	color := mixed(milkyWayPageHomeSunColor, sunWhiteColor, flash)
	level := 300 + 60*float64(breath(step, sunBreathSteps)) + 500*float64(flash)
	for y := int(sun.y) - around; y <= int(sun.y)+around; y++ {
		for x := int(sun.x) - around; x <= int(sun.x)+around; x++ {
			away := sun.awayFrom(milkyWayPageHomePlace{float64(x), float64(y)})
			lay(f, x, y, frame.Color{}, int(190*milkyWayObservatoryBell(away, hollowWidth)))
			glow(f, x, y, color, int(level*milkyWayObservatoryBell(away, pointWidth)))
		}
	}
	if flash > 0 {
		flare(f, float32(sun.x), float32(sun.y), reach, sunFlareColor, 480*flash)
	}
}

// drawGlint draws the star that is flashing at a step, if one is.
func (g *milkyWayPageHomeGalaxy) drawGlint(f *frame.Frame, step uint64) {
	turn := step / milkyWayPageHomeGlintEvery
	choice := scrambled(uint32(turn), 1)
	begins := uint64(choice % (milkyWayPageHomeGlintEvery - milkyWayPageHomeGlintLasts))
	since := int(step%milkyWayPageHomeGlintEvery) - int(begins)
	if since < 0 || since >= milkyWayPageHomeGlintLasts {
		return
	}
	// On whole LEDs, where it is at its height, for between them the points of a star are blurred
	height := turn*milkyWayPageHomeGlintEvery + begins + milkyWayPageHomeGlintRise
	first := scrambled(choice, 2)
	for next := range uint32(milkyWayPageHomeGlintStars) {
		star := milkyWayPageHomeOnPanel(g.stars[(first+next)%milkyWayPageHomeGlintStars], height)
		x, y := int(math.Round(star.x)), int(math.Round(star.y))
		if g.clearance[y][x] < 256 {
			// It would flash into what is written
			continue
		}
		flash := surge(since, milkyWayPageHomeGlintRise, milkyWayPageHomeGlintLasts)
		size := 4 + 3*chanceOf(choice, 3)
		glow(f, x, y, milkyWayPageHomeGlintColor, int(420*flash))
		flare(f, float32(x), float32(y), 1+size*flash, milkyWayPageHomeGlintColor, 330*flash)
		return
	}
}

// drawWave draws the hour going out from the sun, the given number of steps after it left: a ring of light, and
// behind it the arms that it has lit up.
func (g *milkyWayPageHomeGalaxy) drawWave(f *frame.Frame, from milkyWayPageHomePlace, since int) {
	front := float32(since) * waveSpeed
	if front <= 0 || since >= hourSteps {
		return
	}
	fromX, fromY := float32(from.x), float32(from.y)
	strength := clampUnit((milkyWayPageHomeWaveFades - front) / 16)
	for index := range g.leds {
		led := &g.leds[index]
		right, down := led.x-fromX, led.y-fromY
		behind := front - float32(math.Sqrt(float64(right*right+down*down)))
		if behind < -1 {
			continue
		}
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		// The brighter an arm is, the more gold it takes on, and the dark between the arms stays dark
		brightest := float32(max(pixel[0], pixel[1], pixel[2]))
		gold := 0.95 * brightest * min(1, (behind+1)/2) * (1 - ease(behind/(waveSpeed*milkyWayPageHomeArmsGlow)))
		if behind < 4 {
			// Sharp in front and soft behind
			gold += strength * led.crest * (1 - max(behind, -behind*4)/4)
		}
		pixel[0] = saturate(int(pixel[0]) + int(waveColor.R)*int(gold)>>8)
		pixel[1] = saturate(int(pixel[1]) + int(waveColor.G)*int(gold)>>8)
		pixel[2] = saturate(int(pixel[2]) + int(waveColor.B)*int(gold)>>8)
	}
}

package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayPageBackdropLoopSteps is three minutes, in which the galaxy turns once.
	milkyWayPageBackdropLoopSteps = 5400

	// milkyWayPageBackdropZoom is how much larger the galaxy is than alone, so that its arms reach past the
	// orbits. It lies as flat as they do, for then both are seen from the same place.
	milkyWayPageBackdropZoom = 1.2
	// milkyWayPageBackdropExposure is how much of the light the plate is shown. A shorter exposure loses the
	// haze between the arms before the arms themselves.
	milkyWayPageBackdropExposure = 0.6
	// milkyWayPageBackdropStrength is how much of its light the galaxy keeps behind the planets, out of 256.
	milkyWayPageBackdropStrength = 189
	// milkyWayPageBackdropBesideSun is the share of that which it keeps right beside the sun.
	milkyWayPageBackdropBesideSun = 0.8

	// milkyWayPageBackdropRoom is how many LEDs beyond a corner's widget the galaxy has all its light again.
	milkyWayPageBackdropRoom = 6
	// Where the galaxy ends, in LEDs from the sun along the plane of the orbits: just past the outermost of them.
	milkyWayPageBackdropFadesFrom, milkyWayPageBackdropEndsAt = 29, 34
)

// milkyWayPageBackdrop is the solar system as its own page has it, with the galaxy turning slowly behind it all
// and a star of its arms flashing now and then. No visitor crosses it: a meteor burns in the air of the
// Earth, and a duck in front of a galaxy would be thousands of light years long.
type milkyWayPageBackdrop struct {
	system planets
	galaxy *milkyWayPageBackdropGalaxy
	flash  milkyWayPageBackdropFlash
}

func newMilkyWayPageBackdrop() Scene {
	s := &milkyWayPageBackdrop{galaxy: milkyWayPageBackdropGalaxyOnce()}
	s.system.standing.draw(&s.system.lines, &s.system.resting)
	return s
}

func (s *milkyWayPageBackdrop) Draw(f *frame.Frame, in *Inputs) {
	s.system.keepUp(in)
	angles := &s.system.standing.angles
	step := stepsIn(in.Tick, in)
	s.galaxy.draw(f, milkyWayPageBackdropTurnedAt(step))
	for planet, angle := range angles {
		darkenRoundMilkyWayPageBackdropPlanet(f, planet, angle)
	}
	s.galaxy.drawLines(f, &s.system.lines)
	s.flash.draw(f, step, angles)

	for planet, angle := range angles {
		left, top := planetCorner(planet, angle)
		planetLooks[planet].picture.draw(f, left, top)
	}
	s.system.drawOverPlanets(f, in)
}

// milkyWayPageBackdropTurnedAt is how far the galaxy has turned at a step, of milkyWayObservatoryTurn.
func milkyWayPageBackdropTurnedAt(step uint64) int {
	return int(step%milkyWayPageBackdropLoopSteps) * milkyWayObservatoryTurn / milkyWayPageBackdropLoopSteps
}

// milkyWayPageBackdropGalaxy is the galaxy of the long exposure, laid in the plane of the orbits with the sun
// before its core. It is painted once and shared by every page made.
type milkyWayPageBackdropGalaxy struct {
	// rings holds the light at every bearing of every ring, as milkyWayObservatory.rings does.
	rings [milkyWayObservatoryRings * milkyWayObservatoryBearings]uint64
	// open are the LEDs that show its light whole, and shaded those that show only a share of it. They are kept
	// apart because the first are many and quickly drawn.
	open   []milkyWayObservatoryLED
	shaded []milkyWayPageBackdropShadedLED
	// lines is where the levels of every LED that an orbit runs over begin in a frame.
	lines []int
}

// milkyWayPageBackdropShadedLED is an LED near the sun, a corner, the time or the galaxy's end.
type milkyWayPageBackdropShadedLED struct {
	milkyWayObservatoryLED
	// share is how much of the galaxy's light it shows, out of 256.
	share uint32
}

var milkyWayPageBackdropGalaxyOnce = sync.OnceValue(func() *milkyWayPageBackdropGalaxy {
	made := &milkyWayPageBackdropGalaxy{}
	plate := exposeMilkyWayObservatory()
	for ring := range milkyWayObservatoryRings {
		reach := float64(ring) / milkyWayObservatoryRingsPerLED
		for bearing := range milkyWayObservatoryBearings {
			sine, cosine := math.Sincos(2 * math.Pi * float64(bearing) / milkyWayObservatoryBearings)
			var light milkyWayObservatoryLight
			light.add(plate.at(reach*cosine, reach*sine), milkyWayPageBackdropExposure)
			made.rings[ring*milkyWayObservatoryBearings+bearing] = milkyWayPageBackdropDimmed(light.developed())
		}
	}
	for index := range systemPixels {
		pixel := &systemPixels[index]
		if pixel.orbit >= 0 {
			made.lines = append(made.lines, ledAt(pixel.x, pixel.y))
		}
		ring := int(math.Round(float64(pixel.reach) / milkyWayPageBackdropZoom * milkyWayObservatoryRingsPerLED))
		share := milkyWayPageBackdropShareAt(pixel)
		if ring >= milkyWayObservatoryRings || share == 0 {
			continue
		}
		bearing := math.Atan2((sunY-float64(pixel.y))/orbitFlatness, float64(pixel.x)-sunX) / (2 * math.Pi)
		led := milkyWayObservatoryLED{
			at:      ledAt(pixel.x, pixel.y),
			ring:    ring * milkyWayObservatoryBearings,
			bearing: int(math.Round(bearing*milkyWayObservatoryTurn)) & (milkyWayObservatoryTurn - 1),
		}
		if share == 256 {
			made.open = append(made.open, led)
		} else {
			made.shaded = append(made.shaded, milkyWayPageBackdropShadedLED{led, share})
		}
	}
	return made
})

// milkyWayPageBackdropShareAt is how much of the galaxy's light an LED shows, out of 256: less beside the sun,
// and none beside the corners and over the time.
func milkyWayPageBackdropShareAt(pixel *systemPixel) uint32 {
	fromSide := min(pixel.x, frame.Width-1-pixel.x) - (WidgetWidth - 1)
	left := float32(1)
	for _, fromEnd := range [...]int{pixel.y - (WidgetHeight - 1), frame.Height - WidgetHeight - pixel.y} {
		away := math.Hypot(float64(max(0, fromSide)), float64(max(0, fromEnd)))
		left = min(left, ease(float32(away-1)/(milkyWayPageBackdropRoom-1)))
	}
	left *= ease(float32(timeTop-1-pixel.y) / 4)
	const fading = milkyWayPageBackdropEndsAt - milkyWayPageBackdropFadesFrom
	left *= ease((milkyWayPageBackdropEndsAt - pixel.reach) / fading)
	besideSun := milkyWayPageBackdropBesideSun + (1-milkyWayPageBackdropBesideSun)*ease((pixel.reach-6)/6)
	return uint32(256 * left * besideSun)
}

// milkyWayPageBackdropFading is what light keeps, out of 256, by the level of its brightest colour: what an LED
// would show badly sinks to black, and does so gently, so that nothing blinks as it passes.
var milkyWayPageBackdropFading = func() (kept [256]uint32) {
	for level := range kept {
		kept[level] = uint32(256 * ease((float32(level)-8)/14))
	}
	return kept
}()

// milkyWayPageBackdropLevels takes the three colours out of their lanes, in parts of a level.
func milkyWayPageBackdropLevels(lanes uint64) (red, green, blue uint32) {
	const mask = 1<<milkyWayObservatoryLane - 1
	return uint32(lanes & mask), uint32(lanes >> milkyWayObservatoryLane & mask),
		uint32(lanes >> (2 * milkyWayObservatoryLane) & mask)
}

// milkyWayPageBackdropDimmed is light as strong as it is behind the planets, in the lanes it came in.
func milkyWayPageBackdropDimmed(lanes uint64) uint64 {
	red, green, blue := milkyWayPageBackdropLevels(lanes)
	kept := uint32(milkyWayPageBackdropStrength)
	kept = kept * milkyWayPageBackdropFading[max(red, green, blue)*kept>>(8+milkyWayObservatoryFineness)] >> 8
	return uint64(red*kept>>8) | uint64(green*kept>>8)<<milkyWayObservatoryLane |
		uint64(blue*kept>>8)<<(2*milkyWayObservatoryLane)
}

// lightAt is what stands at an LED once the galaxy has turned clockwise so far, in parts of 256 to those of rings.
func (g *milkyWayPageBackdropGalaxy) lightAt(led *milkyWayObservatoryLED, turned int) uint64 {
	place := led.bearing + turned
	bearing, share := place>>8, uint64(place&255)
	return g.rings[led.ring+bearing&(milkyWayObservatoryBearings-1)]*(256-share) +
		g.rings[led.ring+(bearing+1)&(milkyWayObservatoryBearings-1)]*share
}

// draw paints the galaxy, turned so far of milkyWayObservatoryTurn, onto a black frame.
func (g *milkyWayPageBackdropGalaxy) draw(f *frame.Frame, turned int) {
	const (
		shift = 8 + milkyWayObservatoryFineness
		half  = 1 << (shift - 1)
		// halves rounds each of the three colours to the nearest level
		halves = half | half<<milkyWayObservatoryLane | half<<(2*milkyWayObservatoryLane)
	)
	f.Clear()
	for index := range g.open {
		led := &g.open[index]
		light := g.lightAt(led, turned) + halves
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0] = uint8(light >> shift)
		pixel[1] = uint8(light >> (shift + milkyWayObservatoryLane))
		pixel[2] = uint8(light >> (shift + 2*milkyWayObservatoryLane))
	}
	for index := range g.shaded {
		led := &g.shaded[index]
		red, green, blue := milkyWayPageBackdropLevels(g.lightAt(&led.milkyWayObservatoryLED, turned))
		kept := led.share * milkyWayPageBackdropFading[max(red, green, blue)>>8*led.share>>shift] >> 8
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0] = uint8((red>>8*kept + half) >> shift)
		pixel[1] = uint8((green>>8*kept + half) >> shift)
		pixel[2] = uint8((blue>>8*kept + half) >> shift)
	}
}

// drawLines adds the orbits and the trails to the galaxy. A line gives way by as much light as passes behind it:
// it is as bright as ever between the arms and goes under where an arm outshines it, so that no arm is cut into
// strips. The galaxy in turn gives way to what is brighter than an orbit, the head of a trail.
func (g *milkyWayPageBackdropGalaxy) drawLines(f, lines *frame.Frame) {
	for _, at := range g.lines {
		drawn, pixel := lines.Pix[at:at+3:at+3], f.Pix[at:at+3:at+3]
		lineLevel := int(max(drawn[0], drawn[1], drawn[2]))
		if lineLevel == 0 {
			continue
		}
		galaxyLeft := 256 - min(256, 4*max(0, lineLevel-int(orbitColor.B)))
		galaxyLevel := int(max(pixel[0], pixel[1], pixel[2])) * galaxyLeft >> 8
		lineLeft := max(0, lineLevel-galaxyLevel) * 256 / lineLevel
		for channel := range pixel {
			pixel[channel] = uint8((int(pixel[channel])*galaxyLeft + int(drawn[channel])*lineLeft) >> 8)
		}
	}
}

// milkyWayPageBackdropMoat is how much of the galaxy is left at a distance from the middle of a planet beyond
// its own size, out of 256.
var milkyWayPageBackdropMoat = [...]uint32{0, 40, 130, 210}

// darkenRoundMilkyWayPageBackdropPlanet keeps the galaxy off a planet, which would be lost in an arm.
func darkenRoundMilkyWayPageBackdropPlanet(f *frame.Frame, planet, angle int) {
	left, top := planetCorner(planet, angle)
	picture := planetLooks[planet].picture
	const reach = len(milkyWayPageBackdropMoat) - 1
	for y := max(0, top-reach); y < min(frame.Height, top+picture.height+reach); y++ {
		for x := max(0, left-reach); x < min(frame.Width, left+picture.width+reach); x++ {
			away := max(beyond(x, left, picture.width), beyond(y, top, picture.height))
			kept, at := milkyWayPageBackdropMoat[away], ledAt(x, y)
			for channel := range 3 {
				f.Pix[at+channel] = uint8(uint32(f.Pix[at+channel]) * kept >> 8)
			}
		}
	}
}

const (
	// A star flashes in every six seconds, at a moment of its own within them.
	milkyWayPageBackdropFlashEvery = 6 * stepsPerSecond
	milkyWayPageBackdropFlashRise  = 20
	milkyWayPageBackdropFlashSteps = 70
	// milkyWayPageBackdropFlashRoom is how many LEDs a star that flashes keeps from the middle of a planet,
	// beside which it would be taken for one.
	milkyWayPageBackdropFlashRoom = 7
)

var milkyWayPageBackdropFlashColor = frame.Color{R: 214, G: 232, B: 255}

// milkyWayPageBackdropFlash is the star that flashes in the stretch of time that is passing.
type milkyWayPageBackdropFlash struct {
	// stretch counts them from 1, and is 0 until the first star has been chosen.
	stretch uint64
	// begins is the step of the stretch at which it begins to shine.
	begins int
	// isFound is false when no place could be found for one.
	isFound bool
	// reach is how far from the sun it lies, and bearing its direction as the galaxy lies when its loop begins.
	reach   float32
	bearing int
}

// draw paints the star as it is at a step, turning with the arm it belongs to.
func (s *milkyWayPageBackdropFlash) draw(f *frame.Frame, step uint64, angles *planetAngles) {
	if stretch := step/milkyWayPageBackdropFlashEvery + 1; stretch != s.stretch {
		s.choose(stretch, angles)
	}
	since := int(step%milkyWayPageBackdropFlashEvery) - s.begins
	if !s.isFound || since < 0 || since >= milkyWayPageBackdropFlashSteps {
		return
	}
	level := 400 * surge(since, milkyWayPageBackdropFlashRise, milkyWayPageBackdropFlashSteps)
	x, y := s.at(milkyWayPageBackdropTurnedAt(step))
	glowAt(f, x, y, milkyWayPageBackdropFlashColor, level)
	flare(f, x, y, 4, milkyWayPageBackdropFlashColor, 0.7*level)
}

// at is where on the panel the star is once the galaxy has turned so far.
func (s *milkyWayPageBackdropFlash) at(turned int) (x, y float32) {
	sine, cosine := math.Sincos(2 * math.Pi * float64(s.bearing-turned) / milkyWayObservatoryTurn)
	return sunX + s.reach*float32(cosine), sunY - s.reach*orbitFlatness*float32(sine)
}

// choose finds a star in one of the two great arms that lies clear of the sun, the planets and all that is
// written.
func (s *milkyWayPageBackdropFlash) choose(stretch uint64, angles *planetAngles) {
	chance := scrambled(uint32(stretch), 0)
	s.stretch, s.isFound = stretch, false
	s.begins = int(chance % (milkyWayPageBackdropFlashEvery - milkyWayPageBackdropFlashSteps))
	// Where it is at its height is what counts, for by then its arm has moved on
	height := (stretch-1)*milkyWayPageBackdropFlashEvery + uint64(s.begins) + milkyWayPageBackdropFlashRise
	turned := milkyWayPageBackdropTurnedAt(height)
	const tries, nearest, farthest = 24, 11, 29
	for try := range uint32(tries) {
		chance = scrambled(chance, try+1)
		arm := &milkyWayObservatoryArms[3*(chance&1)]
		s.reach = nearest + (farthest-nearest)*float32(chance>>16)/(1<<16)
		angle := arm.angleAt(float64(s.reach) / milkyWayPageBackdropZoom)
		s.bearing = int(angle / (2 * math.Pi) * milkyWayObservatoryTurn)
		if s.isFound = s.isClear(turned, angles); s.isFound {
			return
		}
	}
}

// isClear tells whether the star would stand alone once the galaxy has turned so far.
func (s *milkyWayPageBackdropFlash) isClear(turned int, angles *planetAngles) bool {
	x, y := s.at(turned)
	if x < 2 || x > frame.Width-3 || y > systemBottom-4 {
		return false
	}
	if fromSide := min(x, frame.Width-1-x); fromSide < WidgetWidth+4 &&
		(y < WidgetHeight+4 || y > frame.Height-WidgetHeight-5) {
		return false
	}
	for planet, angle := range angles {
		reach := orbitReach(planet)
		away := math.Hypot(float64(sunX+reach*cosTurn(angle)-x), float64(sunY-reach*orbitFlatness*sinTurn(angle)-y))
		if away < milkyWayPageBackdropFlashRoom {
			return false
		}
	}
	return true
}

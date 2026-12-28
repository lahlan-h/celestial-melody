package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// galaxyLoopSteps is three minutes, in which the galaxy turns once.
	galaxyLoopSteps = 5400

	// The galaxy is as large as the panel and stands round the place of the sun: a little higher than the middle,
	// so that its core is as far from the time as from the upper corners, and its rim is cut off at the top.
	galaxyCentreX, galaxyCentreY = sunX, sunY
	// galaxyRadius is how far from the centre the galaxy is drawn, in LEDs.
	galaxyRadius = 31.5

	// The photograph is developed on a plate finer than the panel, so that a star can lie between LEDs.
	galaxyDotsPerLED = 4
	galaxyPlateSide  = 66 * galaxyDotsPerLED

	// The plate is then wound into rings round the centre, for along a ring to turn the galaxy is only to begin
	// at another place. The bearings are closer together than half an LED even at the rim.
	galaxyRingsPerLED = 4
	galaxyRings       = 32 * galaxyRingsPerLED
	galaxyBearings    = 512
	// galaxyTurn is a whole turn, in parts of 256 to a bearing.
	galaxyTurn = galaxyBearings << 8

	// galaxyLane is how many bits each colour has in a bearing's light, and galaxyFineness how many of them are
	// finer than a level of the frame.
	galaxyLane     = 21
	galaxyFineness = 4

	// galaxyCoreSwellRise is how many steps after the hour the core is at its largest. It has sunk again when the
	// planets would be through with their hour.
	galaxyCoreSwellRise = 60
)

// galaxy is the solar-system page with the Milky Way in place of the sun and the planets, as an observatory's
// long exposure would show it from above its north pole: a cream and gold bar, mottled blue-white arms with dust
// along their inner edges, and rose knots where stars are being born. It turns clockwise, as the real one does
// from there, and its arms trail. The corners and the time are written over it, and its light sinks round them.
// A star of its arms explodes now and then, and its core swells on the hour.
type galaxy struct {
	writing galaxyWriting
}

// galaxyPicture is the galaxy as it is painted once, for every page to turn.
type galaxyPicture struct {
	// rings holds the light at every bearing of every ring, red, green and blue in one number, so that one
	// multiplication mixes all three.
	rings [galaxyRings * galaxyBearings]uint64
	leds  []galaxyLED
	core  []galaxyCoreLED
}

// galaxyLED is an LED that the galaxy passes over.
type galaxyLED struct {
	// at is where its levels begin in a frame, and ring where its ring begins among the rings.
	at, ring int
	// bearing is its direction from the centre, anticlockwise from the right, of galaxyTurn.
	bearing int
}

// galaxyCoreLED is an LED that the core reaches as it swells, and the light it then adds there.
type galaxyCoreLED struct{ x, y, level int }

var paintedGalaxy = sync.OnceValue(func() *galaxyPicture {
	made := &galaxyPicture{}
	plate := exposeGalaxy()
	for ring := range galaxyRings {
		reach := float64(ring) / galaxyRingsPerLED
		for bearing := range galaxyBearings {
			sine, cosine := math.Sincos(2 * math.Pi * float64(bearing) / galaxyBearings)
			light := plate.at(reach*cosine, reach*sine)
			made.rings[ring*galaxyBearings+bearing] = galaxyDimmed(light.developed())
		}
	}
	for y := range frame.Height {
		for x := range frame.Width {
			if !galaxyCovers[y][x] {
				continue
			}
			right, up := float64(x)-galaxyCentreX, galaxyCentreY-float64(y)
			reach := math.Hypot(right, up)
			bearing := math.Atan2(up, right) / (2 * math.Pi) * galaxyTurn
			made.leds = append(made.leds, galaxyLED{
				at:      ledAt(x, y),
				ring:    int(math.Round(reach*galaxyRingsPerLED)) * galaxyBearings,
				bearing: int(math.Round(bearing)) & (galaxyTurn - 1),
			})
			const swollenLevel, swollenWidth = 130, 4.6
			if level := int(swollenLevel * galaxyBell(reach, swollenWidth)); level >= faintest {
				made.core = append(made.core, galaxyCoreLED{x, y, level})
			}
		}
	}
	return made
})

// PrepareGalaxy paints the galaxy, if it has not been painted yet. That takes longer than drawing any frame, so it
// is done before the render loop is told that the galaxy is chosen. A second call costs nothing.
func PrepareGalaxy() { paintedGalaxy() }

// galaxyDimmed is a light of the plate a little under what was exposed, for the writing and the exploding stars
// add theirs to the page, and all of it together is to stay as cool as any other screen.
func galaxyDimmed(light uint64) uint64 {
	const kept, lane = 240, galaxyLane
	dimmed := uint64(0)
	for shift := 0; shift < 3*lane; shift += lane {
		dimmed |= light >> shift & (1<<lane - 1) * kept >> 8 << shift
	}
	return dimmed
}

// draw paints the whole page. coreSwell is how far the core has swollen for the hour, and gilding how golden the
// time is, both from 0 to 1.
func (g *galaxy) draw(f *frame.Frame, in *Inputs, coreSwell, gilding float32) {
	picture := paintedGalaxy()
	step := stepsIn(in.Tick, in)
	picture.drawTurned(f, int(step%galaxyLoopSteps))
	drawGalaxyNova(f, step)
	if coreSwell > 0 {
		for _, led := range picture.core {
			glow(f, led.x, led.y, sunBodyColor, int(float32(led.level)*coreSwell))
		}
	}
	g.writing.draw(f, in, gilding)
}

// drawTurned fills the frame with the galaxy as it lies at a step of its loop, and with black round it.
func (p *galaxyPicture) drawTurned(f *frame.Frame, step int) {
	const (
		shift = 8 + galaxyFineness
		half  = 1 << (shift - 1)
		// halves rounds each of the three colours to the nearest level
		halves = half | half<<galaxyLane | half<<(2*galaxyLane)
	)
	f.Clear()
	turned := step * galaxyTurn / galaxyLoopSteps
	for index := range p.leds {
		led := &p.leds[index]
		// What stands at an LED now lay further anticlockwise when the loop began
		place := led.bearing + turned
		bearing, share := place>>8, uint64(place&255)
		light := p.rings[led.ring+bearing&(galaxyBearings-1)]*(256-share) +
			p.rings[led.ring+(bearing+1)&(galaxyBearings-1)]*share + halves
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0] = uint8(light >> shift)
		pixel[1] = uint8(light >> (shift + galaxyLane))
		pixel[2] = uint8(light >> (shift + 2*galaxyLane))
	}
}

package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayObservatoryLoopSteps is three minutes, in which the galaxy turns once.
	milkyWayObservatoryLoopSteps = 5400

	milkyWayObservatoryCentre = 31.5
	// milkyWayObservatoryRadius is how far from the centre the galaxy is drawn, in LEDs.
	milkyWayObservatoryRadius = 31.5

	// The photograph is developed on a plate finer than the panel, so that a star can lie between LEDs.
	milkyWayObservatoryDotsPerLED = 4
	milkyWayObservatoryPlateSide  = 66 * milkyWayObservatoryDotsPerLED

	// The plate is then wound into rings round the centre, for along a ring to turn the galaxy is only to begin
	// at another place. The bearings are closer together than half an LED even at the rim.
	milkyWayObservatoryRingsPerLED = 4
	milkyWayObservatoryRings       = 32 * milkyWayObservatoryRingsPerLED
	milkyWayObservatoryBearings    = 512
	// milkyWayObservatoryTurn is a whole turn, in parts of 256 to a bearing.
	milkyWayObservatoryTurn = milkyWayObservatoryBearings << 8

	// milkyWayObservatoryLane is how many bits each colour has in a bearing's light, and
	// milkyWayObservatoryFineness how many of them are finer than a level of the frame.
	milkyWayObservatoryLane     = 21
	milkyWayObservatoryFineness = 4
)

// milkyWayObservatory is the galaxy as an observatory's long exposure would show it from above its north pole:
// a cream and gold bar, mottled blue-white arms with dust along their inner edges, and rose knots where stars
// are being born. It turns clockwise, as the real one does from there, and its arms trail.
type milkyWayObservatory struct {
	// rings holds the light at every bearing of every ring, red, green and blue in one number, so that one
	// multiplication mixes all three.
	rings [milkyWayObservatoryRings * milkyWayObservatoryBearings]uint64
	leds  []milkyWayObservatoryLED
	stars []milkyWayObservatoryStar
}

// milkyWayObservatoryLED is an LED that the galaxy passes over.
type milkyWayObservatoryLED struct {
	// at is where its levels begin in a frame, and ring where its ring begins among the rings.
	at, ring int
	// bearing is its direction from the centre, anticlockwise from the right, of milkyWayObservatoryTurn.
	bearing int
}

// milkyWayObservatoryStar is a star of the foreground, which the galaxy turns behind.
type milkyWayObservatoryStar struct {
	x, y  int
	color frame.Color
	// arm is the level of the four LEDs beside it, and times how often it breathes in a loop.
	arm, times int
}

// They stand in the corners, where they are not taken for stars of the galaxy.
var milkyWayObservatoryStars = []milkyWayObservatoryStar{
	{x: 5, y: 7, color: frame.Color{R: 255, G: 226, B: 190}, arm: 64, times: 20},
	{x: 12, y: 2, color: frame.Color{R: 96, G: 112, B: 140}, times: 27},
	{x: 58, y: 3, color: frame.Color{R: 120, G: 140, B: 176}, times: 24},
	{x: 61, y: 11, color: frame.Color{R: 104, G: 88, B: 70}, times: 18},
	{x: 3, y: 55, color: frame.Color{R: 104, G: 118, B: 146}, times: 25},
	{x: 9, y: 61, color: frame.Color{R: 130, G: 104, B: 78}, times: 15},
	{x: 59, y: 58, color: frame.Color{R: 190, G: 214, B: 255}, arm: 48, times: 18},
}

func newMilkyWayObservatory() forestBackground {
	made := &milkyWayObservatory{stars: milkyWayObservatoryStars}
	plate := exposeMilkyWayObservatory()
	for ring := range milkyWayObservatoryRings {
		reach := float64(ring) / milkyWayObservatoryRingsPerLED
		for bearing := range milkyWayObservatoryBearings {
			sine, cosine := math.Sincos(2 * math.Pi * float64(bearing) / milkyWayObservatoryBearings)
			light := plate.at(reach*cosine, reach*sine)
			made.rings[ring*milkyWayObservatoryBearings+bearing] = light.developed()
		}
	}
	for y := range frame.Height {
		for x := range frame.Width {
			right, up := float64(x)-milkyWayObservatoryCentre, milkyWayObservatoryCentre-float64(y)
			reach := math.Hypot(right, up)
			if reach > milkyWayObservatoryRadius {
				continue
			}
			bearing := math.Atan2(up, right) / (2 * math.Pi) * milkyWayObservatoryTurn
			made.leds = append(made.leds, milkyWayObservatoryLED{
				at:      ledAt(x, y),
				ring:    int(math.Round(reach*milkyWayObservatoryRingsPerLED)) * milkyWayObservatoryBearings,
				bearing: int(math.Round(bearing)) & (milkyWayObservatoryTurn - 1),
			})
		}
	}
	return made
}

func (m *milkyWayObservatory) draw(f *frame.Frame, step int) {
	const (
		shift = 8 + milkyWayObservatoryFineness
		half  = 1 << (shift - 1)
		// halves rounds each of the three colours to the nearest level
		halves = half | half<<milkyWayObservatoryLane | half<<(2*milkyWayObservatoryLane)
	)
	f.Clear()
	turned := step * milkyWayObservatoryTurn / milkyWayObservatoryLoopSteps
	for index := range m.leds {
		led := &m.leds[index]
		// What stands at an LED now lay further anticlockwise when the loop began
		place := led.bearing + turned
		bearing, share := place>>8, uint64(place&255)
		light := m.rings[led.ring+bearing&(milkyWayObservatoryBearings-1)]*(256-share) +
			m.rings[led.ring+(bearing+1)&(milkyWayObservatoryBearings-1)]*share + halves
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0] = uint8(light >> shift)
		pixel[1] = uint8(light >> (shift + milkyWayObservatoryLane))
		pixel[2] = uint8(light >> (shift + 2*milkyWayObservatoryLane))
	}
	for index := range m.stars {
		star := &m.stars[index]
		// Never far from its full light, for the air over an observatory is still
		shine := 216 + int(40*sinTurn(step*star.times*wholeTurn/milkyWayObservatoryLoopSteps))
		glow(f, star.x, star.y, star.color, shine)
		arm := star.arm * shine >> 8
		glow(f, star.x-1, star.y, star.color, arm)
		glow(f, star.x+1, star.y, star.color, arm)
		glow(f, star.x, star.y-1, star.color, arm)
		glow(f, star.x, star.y+1, star.color, arm)
	}
}

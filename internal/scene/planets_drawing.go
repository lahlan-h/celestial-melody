package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/orbit"
)

// The solar system is seen from north of the ecliptic, with longitude 0 to the right and the planets going
// round anticlockwise. The rings are evenly spaced: to scale, Mars would be inside the sun.
const (
	// planetsShown are those the eye can see. With Uranus and Neptune the rings would stand two LEDs apart
	// and close into a grating.
	planetsShown = int(orbit.Saturn) + 1

	sunX, sunY = 31.5, 28.5
	// innermostReach keeps Mercury from ever touching the sun
	innermostReach = 9.3
	orbitSpacing   = 3.8
	// orbitFlatness is an orbit's height as a share of its width.
	orbitFlatness = 0.8

	systemBottom = 54
	timeTop      = frame.Height - largeHeight

	trailLength = wholeTurn / 7
	// faintestTrail is the lowest level of a trail that has no orbit under it: below this an LED flickers.
	faintestTrail = 12

	// waveSpeed is how many LEDs the hour's ring of light crosses in a step.
	waveSpeed = 0.42
)

var (
	orbitColor    = frame.Color{R: 20, G: 42, B: 78}
	sunBodyColor  = frame.Color{R: 255, G: 196, B: 92}
	sunWhiteColor = frame.Color{R: 255, G: 246, B: 226}
	sunHaloColor  = frame.Color{R: 255, G: 104, B: 16}
	sunFlareColor = frame.Color{R: 255, G: 218, B: 150}
	waveColor     = frame.Color{R: 255, G: 178, B: 84}
	gildedColor   = frame.Color{R: 255, G: 176, B: 56}
)

// planetLooks are printed on whole LEDs, so that each planet keeps its shape wherever it is. The light is the
// colour of its trail, and of its orbit when that lights up.
var planetLooks = [planetsShown]struct {
	picture *stamp
	light   frame.Color
}{
	orbit.Mercury: {
		newStamp(map[byte]frame.Color{'a': {R: 214, G: 178, B: 148}}, "aa", "aa"),
		frame.Color{R: 214, G: 178, B: 148},
	},
	orbit.Venus: {
		newStamp(map[byte]frame.Color{'a': {R: 255, G: 214, B: 124}, 'b': {R: 255, G: 240, B: 200}, 'c': {R: 96, G: 78, B: 40}},
			"cac", "aba", "cac"),
		frame.Color{R: 255, G: 218, B: 136},
	},
	orbit.Earth: {
		newStamp(map[byte]frame.Color{'a': {R: 40, G: 128, B: 255}, 'b': {R: 130, G: 220, B: 255}, 'c': {R: 14, G: 54, B: 140}},
			"cac", "aba", "cac"),
		frame.Color{R: 44, G: 124, B: 255},
	},
	orbit.Mars: {
		newStamp(map[byte]frame.Color{'a': {R: 255, G: 52, B: 20}}, "aa", "aa"),
		frame.Color{R: 255, G: 56, B: 24},
	},
	orbit.Jupiter: {
		newStamp(map[byte]frame.Color{'a': {R: 255, G: 190, B: 124}, 'b': {R: 190, G: 84, B: 32}, 'c': {R: 255, G: 60, B: 20}},
			".aaa.", "bbbbb", "aaaaa", "cbbbb", ".aaa."),
		frame.Color{R: 255, G: 146, B: 72},
	},
	orbit.Saturn: {
		newStamp(map[byte]frame.Color{'a': {R: 255, G: 200, B: 96}, 'b': {R: 150, G: 208, B: 230}},
			".....bb", "..aabb.", "..aba..", ".bbaa..", "bb....."),
		frame.Color{R: 236, G: 196, B: 104},
	},
}

// systemPixel is an LED of the sky round the sun.
type systemPixel struct {
	x, y int
	// reach is how far from the sun it lies along the plane of the orbits, and angle which way.
	reach float32
	angle int
	// orbit is the planet whose orbit crosses it, or -1, and cover how much of the LED the line takes, of 255.
	orbit, cover int
}

// sunPixel is an LED of the sun: how much of it the body and the halo cover, of 256.
type sunPixel struct{ x, y, body, halo int }

var systemPixels, sunPixels = laySystem(), laySun()

func laySystem() []systemPixel {
	pixels := make([]systemPixel, 0, systemBottom*frame.Width)
	for y := range systemBottom {
		for x := range frame.Width {
			dx, dy := float64(x)-sunX, (sunY-float64(y))/orbitFlatness
			reach := math.Hypot(dx, dy)
			pixel := systemPixel{x: x, y: y, orbit: -1, reach: float32(reach),
				angle: int(math.Round(math.Atan2(dy, dx)/(2*math.Pi)*wholeTurn)) & (wholeTurn - 1)}
			// Makes the line as thin up and down as it is across
			steepness := math.Hypot(dx/reach, dy/reach/orbitFlatness)
			for index := range planetsShown {
				if cover := 1.1 - math.Abs(reach-float64(orbitReach(index)))/steepness; cover > 0.2 {
					pixel.orbit, pixel.cover = index, int(min(1, cover)*255)
				}
			}
			pixels = append(pixels, pixel)
		}
	}
	return pixels
}

func laySun() []sunPixel {
	const bodyRadius, haloRadius = 3.4, 5
	var pixels []sunPixel
	for y := range systemBottom {
		for x := range frame.Width {
			away := math.Hypot(float64(x)-sunX, float64(y)-sunY)
			cover := func(radius float64) int { return int(256 * min(1, max(0, radius+0.5-away))) }
			if halo := cover(haloRadius); halo > 0 {
				pixels = append(pixels, sunPixel{x, y, cover(bodyRadius), halo})
			}
		}
	}
	return pixels
}

// bareOrbits is the rings alone, as they are where no planet, trail or light lies over them. A visitor to the
// page passes in front of them, and behind everything else.
var bareOrbits = func() *frame.Frame {
	rings := &frame.Frame{}
	for index := range systemPixels {
		if pixel := &systemPixels[index]; pixel.orbit >= 0 {
			glow(rings, pixel.x, pixel.y, orbitColor, pixel.cover)
		}
	}
	return rings
}()

// orbitReach is half the width of a planet's orbit.
func orbitReach(planet int) float32 { return innermostReach + orbitSpacing*float32(planet) }

// planetCorner is where the top left LED of a planet's picture goes when the planet is at an angle.
func planetCorner(planet, angle int) (left, top int) {
	reach, picture := orbitReach(planet), planetLooks[planet].picture
	x, y := sunX+reach*cosTurn(angle), sunY-reach*orbitFlatness*sinTurn(angle)
	return int(x - float32(picture.width-1)/2 + 0.5), int(y - float32(picture.height-1)/2 + 0.5)
}

// draw paints the orbits, the arcs that the planets have just travelled, and the planets.
func (s *standing) draw(f *frame.Frame) {
	f.Clear()
	for index := range systemPixels {
		pixel := &systemPixels[index]
		if pixel.orbit < 0 {
			continue
		}
		var line frame.Color
		if s.orbits {
			line = orbitColor
		}
		if s.trails {
			// The arc takes the place of the orbit it runs along, so that its colour stays its own
			if behind := (s.angles[pixel.orbit] - pixel.angle) & (wholeTurn - 1); behind < trailLength {
				left := float32(trailLength-behind) / trailLength
				line = mixed(line, scaled(planetLooks[pixel.orbit].light, 190), left*left)
			}
			if !s.orbits && int(max(line.R, line.G, line.B))*pixel.cover>>8 < faintestTrail {
				continue
			}
		}
		glow(f, pixel.x, pixel.y, line, pixel.cover)
	}
	for planet, angle := range s.angles {
		left, top := planetCorner(planet, angle)
		planetLooks[planet].picture.draw(f, left, top)
	}
}

// drawSunDisc draws the sun, solid in its halo. The halo breathes, and a flash whitens it all.
func drawSunDisc(f *frame.Frame, breathing, flash float32) {
	haloLevel := int(76 + 26*breathing + 90*flash)
	body := mixed(sunBodyColor, sunWhiteColor, flash)
	for _, pixel := range sunPixels {
		if pixel.body == 256 {
			f.Set(pixel.x, pixel.y, body)
			continue
		}
		glow(f, pixel.x, pixel.y, sunHaloColor, pixel.halo*haloLevel>>8)
		glow(f, pixel.x, pixel.y, body, pixel.body)
	}
}

// drawWave draws the hour going out from the sun, the given number of steps after it left.
func drawWave(f *frame.Frame, angles *planetAngles, since int) {
	front := float32(since) * waveSpeed
	if front <= 0 {
		return
	}
	strength := 150 * clampUnit((40-front)/16)
	var orbitLevels [planetsShown]float32
	for planet := range orbitLevels {
		if after := float32(since) - orbitReach(planet)/waveSpeed; after >= 0 {
			orbitLevels[planet] = 190 * (1 - ease(after/orbitGlowSteps))
		}
	}
	for index := range systemPixels {
		pixel := &systemPixels[index]
		if pixel.reach > front+1 {
			continue
		}
		// Sharp in front and soft behind
		if behind := front - pixel.reach; behind < 4 && strength > 0 {
			glow(f, pixel.x, pixel.y, waveColor, int(strength*(1-max(behind, -behind*4)/4)))
		}
		if pixel.orbit >= 0 && orbitLevels[pixel.orbit] > 0 {
			glow(f, pixel.x, pixel.y, planetLooks[pixel.orbit].light, int(orbitLevels[pixel.orbit])*pixel.cover>>8)
		}
	}
	for planet, angle := range angles {
		after := float32(since) - orbitReach(planet)/waveSpeed
		if after < 0 || after >= planetFlareSteps {
			continue
		}
		left := 1 - after/planetFlareSteps
		look := &planetLooks[planet]
		cornerX, cornerY := planetCorner(planet, angle)
		x, y := float32(cornerX)+float32(look.picture.width-1)/2, float32(cornerY)+float32(look.picture.height-1)/2
		flare(f, x, y, 3+6*left, look.light, 340*left)
		look.picture.draw(f, cornerX, cornerY)
	}
}

package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// Dim enough to sit on a wall all evening without drawing the eye
	restingPlanetLevel = 64
	restingStarLevel   = 64
	starBreathDepth    = 38

	glintIntervalSeconds = 20
	glintSeconds         = 1.2
	// glintReach is how far the glint's light reaches either side of it, as a part of the ring's length
	glintReach = 0.18
)

var glintColor = frame.Color{R: 0x99, G: 0x6c, B: 0x30}

// rest is the logo at rest, for when nothing is playing: each star breathes at its own pace, and a glint
// crosses the ring now and then.
type rest struct{}

func (rest) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	seconds := float64(in.Tick) / float64(in.TicksPerSecond)

	var stars [logoStars]frame.Color
	for star := range stars {
		// A different pace and starting point for each star, so they never all brighten together
		breath := math.Sin(seconds*(0.5+float64(star)*0.13) + float64(star)*2)
		stars[star] = starColor.Scaled(uint8(math.Round(restingStarLevel + starBreathDepth*breath)))
	}
	for _, pixel := range starPixels {
		f.Set(int(pixel.x), int(pixel.y), stars[pixel.star])
	}

	planet := planetColor.Scaled(restingPlanetLevel)
	glint := glintPosition(seconds)
	for _, pixel := range planetPixels {
		strength := 1 - math.Abs(pixel.alongRing-glint)/glintReach
		color := planet
		if strength > 0 {
			color = frame.Mix(planet, glintColor, uint8(math.Round(255*strength)))
		}
		f.Set(int(pixel.x), int(pixel.y), color)
	}
}

// glintPosition returns where along the ring the glint is. It waits past the ring's far tip between
// crossings, where none of its light reaches.
func glintPosition(seconds float64) float64 {
	const waitSeconds = glintIntervalSeconds - glintSeconds
	crossed := max(0, math.Mod(seconds, glintIntervalSeconds)-waitSeconds) / glintSeconds
	return crossed*(1+2*glintReach) - glintReach
}

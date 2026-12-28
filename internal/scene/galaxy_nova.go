package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// A star explodes once in every slot, at a moment of its own among the first steps of it. From one to the next it
// is therefore twenty to thirty seconds, and somebody who looks for ten sees one more often than not.
const (
	galaxyNovaSlotSteps  = 25 * stepsPerSecond
	galaxyNovaLatestStep = 5 * stepsPerSecond

	galaxyNovaRises  = 40
	galaxyNovaBlazes = 60
	galaxyNovaSinks  = 120
	galaxyNovaLasts  = galaxyNovaRises + galaxyNovaBlazes +
		galaxyNovaSinks

	// galaxyNovaFarthest is how far from the centre a star may explode, in LEDs. Everything within
	// it is clear of the corners and the time, whichever way the galaxy has turned.
	galaxyNovaFarthest = 21
)

var (
	galaxyNovaColor = frame.Color{R: 226, G: 238, B: 255}
	galaxyRoseColor = frame.Color{R: 255, G: 52, B: 104}
)

// The salts of what chance decides about an explosion.
const (
	galaxySaltOfMoment uint32 = iota + 1
	galaxySaltOfArm
	galaxySaltOfReach
)

// drawGalaxyNova adds the star that is exploding at a step, if one is. It lies in an arm and turns
// with it.
func drawGalaxyNova(f *frame.Frame, step uint64) {
	slot := uint32(step / galaxyNovaSlotSteps)
	begins := int(chanceOf(slot, galaxySaltOfMoment) * galaxyNovaLatestStep)
	since := int(step%galaxyNovaSlotSteps) - begins
	if since < 0 || since >= galaxyNovaLasts {
		return
	}

	sunk := clampUnit(float32(since-galaxyNovaRises-galaxyNovaBlazes) /
		galaxyNovaSinks)
	light := ease(float32(since+1)/galaxyNovaRises) * (1 - ease(sunk))
	// It is rose before half of its light is gone
	color := mixed(galaxyNovaColor, galaxyRoseColor, ease(sunk*2))

	arm := &galaxyArms[scrambled(slot, galaxySaltOfArm)%uint32(len(galaxyArms))]
	nearest, farthest := arm.from+1, min(arm.to, galaxyNovaFarthest)
	reach := nearest + (farthest-nearest)*float64(chanceOf(slot, galaxySaltOfReach))
	turned := 2 * math.Pi * float64(step%galaxyLoopSteps) / galaxyLoopSteps
	sine, cosine := math.Sincos(arm.angleAt(reach) - turned)
	x, y := galaxyCentreX+reach*cosine, galaxyCentreY-reach*sine

	// Its points stay between four and eight LEDs long, where flare rounds the star off the same way throughout.
	// Beyond either, the diagonals would come and go from one frame to the next.
	flare(f, float32(x), float32(y), 4.1+3.8*light, color, 290*light)
	drawGalaxyHeart(f, x, y, color, 320*light)
}

// drawGalaxyHeart adds a round heart of light. It is wider than an LED, so that it does not dim and
// brighten as it passes from one to the next.
func drawGalaxyHeart(f *frame.Frame, x, y float64, color frame.Color, level float32) {
	const width, reach = 0.6, 2
	column, row := int(math.Round(x)), int(math.Round(y))
	for down := row - reach; down <= row+reach; down++ {
		for across := column - reach; across <= column+reach; across++ {
			away := math.Hypot(float64(across)-x, float64(down)-y)
			glow(f, across, down, color, int(level*float32(galaxyBell(away, width))))
		}
	}
}

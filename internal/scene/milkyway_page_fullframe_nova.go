package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// A star explodes once in every slot, at a moment of its own among the first steps of it. From one to the next it
// is therefore twenty to thirty seconds, and somebody who looks for ten sees one more often than not.
const (
	milkyWayPageFullframeNovaSlotSteps  = 25 * stepsPerSecond
	milkyWayPageFullframeNovaLatestStep = 5 * stepsPerSecond

	milkyWayPageFullframeNovaRises  = 40
	milkyWayPageFullframeNovaBlazes = 60
	milkyWayPageFullframeNovaSinks  = 120
	milkyWayPageFullframeNovaLasts  = milkyWayPageFullframeNovaRises + milkyWayPageFullframeNovaBlazes +
		milkyWayPageFullframeNovaSinks

	// milkyWayPageFullframeNovaFarthest is how far from the centre a star may explode, in LEDs. Everything within
	// it is clear of the corners and the time, whichever way the galaxy has turned.
	milkyWayPageFullframeNovaFarthest = 21
)

var (
	milkyWayPageFullframeNovaColor = frame.Color{R: 226, G: 238, B: 255}
	milkyWayPageFullframeRoseColor = frame.Color{R: 255, G: 52, B: 104}
)

// The salts of what chance decides about an explosion.
const (
	milkyWayPageFullframeSaltOfMoment uint32 = iota + 1
	milkyWayPageFullframeSaltOfArm
	milkyWayPageFullframeSaltOfReach
)

// drawMilkyWayPageFullframeNova adds the star that is exploding at a step, if one is. It lies in an arm and turns
// with it.
func drawMilkyWayPageFullframeNova(f *frame.Frame, step uint64) {
	slot := uint32(step / milkyWayPageFullframeNovaSlotSteps)
	begins := int(chanceOf(slot, milkyWayPageFullframeSaltOfMoment) * milkyWayPageFullframeNovaLatestStep)
	since := int(step%milkyWayPageFullframeNovaSlotSteps) - begins
	if since < 0 || since >= milkyWayPageFullframeNovaLasts {
		return
	}

	sunk := clampUnit(float32(since-milkyWayPageFullframeNovaRises-milkyWayPageFullframeNovaBlazes) /
		milkyWayPageFullframeNovaSinks)
	light := ease(float32(since+1)/milkyWayPageFullframeNovaRises) * (1 - ease(sunk))
	// It is rose before half of its light is gone
	color := mixed(milkyWayPageFullframeNovaColor, milkyWayPageFullframeRoseColor, ease(sunk*2))

	arm := &milkyWayObservatoryArms[scrambled(slot, milkyWayPageFullframeSaltOfArm)%uint32(len(milkyWayObservatoryArms))]
	nearest, farthest := arm.from+1, min(arm.to, milkyWayPageFullframeNovaFarthest)
	reach := nearest + (farthest-nearest)*float64(chanceOf(slot, milkyWayPageFullframeSaltOfReach))
	turned := 2 * math.Pi * float64(step%milkyWayObservatoryLoopSteps) / milkyWayObservatoryLoopSteps
	sine, cosine := math.Sincos(arm.angleAt(reach) - turned)
	x, y := milkyWayPageFullframeCentreX+reach*cosine, milkyWayPageFullframeCentreY-reach*sine

	// Its points stay between four and eight LEDs long, where flare rounds the star off the same way throughout.
	// Beyond either, the diagonals would come and go from one frame to the next.
	flare(f, float32(x), float32(y), 4.1+3.8*light, color, 290*light)
	drawMilkyWayPageFullframeHeart(f, x, y, color, 320*light)
}

// drawMilkyWayPageFullframeHeart adds a round heart of light. It is wider than an LED, so that it does not dim and
// brighten as it passes from one to the next.
func drawMilkyWayPageFullframeHeart(f *frame.Frame, x, y float64, color frame.Color, level float32) {
	const width, reach = 0.6, 2
	column, row := int(math.Round(x)), int(math.Round(y))
	for down := row - reach; down <= row+reach; down++ {
		for across := column - reach; across <= column+reach; across++ {
			away := math.Hypot(float64(across)-x, float64(down)-y)
			glow(f, across, down, color, int(level*float32(milkyWayObservatoryBell(away, width))))
		}
	}
}

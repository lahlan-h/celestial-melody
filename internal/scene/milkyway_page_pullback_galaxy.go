package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayPagePullbackPassingStars is how many stars go by on the journey.
	milkyWayPagePullbackPassingStars = 110
	// milkyWayPagePullbackFlashingStars is how many stars of the arms take turns to flash.
	milkyWayPagePullbackFlashingStars = 64

	// milkyWayPagePullbackLanes picks the light of each colour out of the lanes of a number.
	milkyWayPagePullbackLanes = 0xfff | 0xfff<<milkyWayObservatoryLane | 0xfff<<(2*milkyWayObservatoryLane)
)

// milkyWayPagePullbackGalaxy is what is painted once and never changed: the observatory's long exposure, to be
// seen from any distance.
type milkyWayPagePullbackGalaxy struct {
	// plate holds the light of every dot, red, green and blue in one number as milkyWayObservatory.rings has it.
	plate [milkyWayObservatoryPlateSide * milkyWayObservatoryPlateSide]uint64
	// clear is how much of the galaxy's light an LED keeps, of 256: none beside what is written.
	clear [systemBottom * frame.Width]uint16
	// field is how much of its light an LED keeps, of 256, while the galaxy is larger than the panel: it is seen
	// in a round field that is soft at the edge, where the dark round the corners would otherwise cut it to a star.
	field [systemBottom * frame.Width]uint16
	// kneeOf is how much of its light an LED keeps once it is dimmed, of 256, by the level of its brightest
	// colour: what would be too faint for an LED sinks to black.
	kneeOf [256]uint32

	passing  [milkyWayPagePullbackPassingStars]milkyWayPagePullbackStar
	flashing [milkyWayPagePullbackFlashingStars]milkyWayPagePullbackStar
}

// milkyWayPagePullbackStar is a star of the galaxy, by how far from the sun it lies on the plate.
type milkyWayPagePullbackStar struct {
	right, up float64
	// light is from 0 to 1.
	light float32
}

func newMilkyWayPagePullbackGalaxy() *milkyWayPagePullbackGalaxy {
	const fieldEnds, fieldSoft = 29, 13
	made := &milkyWayPagePullbackGalaxy{}
	exposed := exposeMilkyWayObservatory()
	for row := range exposed {
		for column := range exposed[row] {
			made.plate[row*milkyWayObservatoryPlateSide+column] = exposed[row][column].developed()
		}
	}
	for y := range systemBottom {
		for x := range frame.Width {
			made.clear[y*frame.Width+x] = uint16(256 * milkyWayPagePullbackClearness(x, y))
			away := math.Hypot(float64(x)-milkyWayPagePullbackCentreX, float64(y)-milkyWayPagePullbackCentreY)
			made.field[y*frame.Width+x] = uint16(256 * ease(float32(fieldEnds-away)/fieldSoft))
		}
	}
	for level := range made.kneeOf {
		made.kneeOf[level] = uint32(256 * ease((float32(level)-faintest/2)/faintest))
	}

	random := dice(2601)
	for index := range made.passing {
		// As many at every distance, so that some go by from the beginning of the journey to its end
		away := 0.5 * math.Pow(50, float64(random.roll()))
		sine, cosine := math.Sincos(2 * math.Pi * float64(random.roll()))
		made.passing[index] = milkyWayPagePullbackStar{away * cosine, away * sine, 0.35 + 0.65*random.roll()}
	}
	for index := range made.flashing {
		made.flashing[index] = milkyWayPagePullbackFlashingStar(&random)
	}
	return made
}

// milkyWayPagePullbackClearness is from 0 where the widgets and the time are written to 1 well away from them. The
// dark in the corners is round, so that no box shows while the galaxy still fills the panel.
func milkyWayPagePullbackClearness(x, y int) float32 {
	const cornerDark, cornerSoft, timeDark, timeSoft = 19, 6.5, 1, 5
	fromCorner := math.Hypot(float64(min(x, frame.Width-1-x)), float64(min(y, frame.Height-1-y)))
	return ease(float32(fromCorner-cornerDark)/cornerSoft) * ease(float32(timeTop-y-timeDark)/timeSoft)
}

// milkyWayPagePullbackFlashingStar picks a star in one of the arms, away from the core and from our own sun.
func milkyWayPagePullbackFlashingStar(random *dice) milkyWayPagePullbackStar {
	const nearest, farthest, clearOfSun = 9, 24, 9
	for {
		arm := &milkyWayObservatoryArms[int(random.roll()*float32(len(milkyWayObservatoryArms)))]
		reach := nearest + (farthest-nearest)*float64(random.roll())
		if reach < arm.from || reach > arm.to {
			continue
		}
		sine, cosine := math.Sincos(arm.angleAt(reach))
		right, up := reach*cosine-milkyWayPagePullbackSunRight, reach*sine-milkyWayPagePullbackSunUp
		if math.Hypot(right, up) > clearOfSun {
			return milkyWayPagePullbackStar{right, up, 0.65 + 0.35*random.roll()}
		}
	}
}

// draw paints the galaxy as the view has it. Every LED takes its light from between four dots of the plate,
// which is soft enough that a star hands its light on from one LED to the next and never blinks.
func (g *milkyWayPagePullbackGalaxy) draw(f *frame.Frame, view *milkyWayPagePullbackView) {
	const (
		// Places on the plate are in parts of 65536 of a dot
		one   = 1 << 16
		last  = milkyWayObservatoryPlateSide - 1
		round = 1 << (milkyWayObservatoryFineness - 1)
		// rounds is to round each of the three colours to the nearest level
		rounds = round | round<<milkyWayObservatoryLane | round<<(2*milkyWayObservatoryLane)
	)
	light := uint32(256 * view.between(0.22, 0.8))
	if light == 0 {
		return
	}
	// The field opens as the whole galaxy comes into it
	opened := uint32(256 * view.between(0.7, 1))
	dotsPerLED := milkyWayObservatoryDotsPerLED / view.galaxySize
	acrossStep, upStep := int(dotsPerLED*view.cosine*one), int(dotsPerLED*view.sine*one)
	for y := range systemBottom {
		right, up := -view.sunX*dotsPerLED, (view.sunY-float64(y))*dotsPerLED
		across := int((right*view.cosine - up*view.sine + milkyWayObservatoryPlateMiddle +
			milkyWayPagePullbackSunRight*milkyWayObservatoryDotsPerLED) * one)
		over := int((right*view.sine + up*view.cosine + milkyWayObservatoryPlateMiddle +
			milkyWayPagePullbackSunUp*milkyWayObservatoryDotsPerLED) * one)
		for x := range frame.Width {
			column, row := across>>16, over>>16
			acrossShare, overShare := uint64(across>>8&255), uint64(over>>8&255)
			across += acrossStep
			over += upStep
			at := y*frame.Width + x
			kept := uint32(g.clear[at]) * light >> 8
			if opened < 256 {
				kept = kept * (opened + uint32(g.field[at])*(256-opened)>>8) >> 8
			}
			if uint(column) >= last || uint(row) >= last || kept < faintest {
				continue
			}
			dots := g.plate[row*milkyWayObservatoryPlateSide+column:]
			dots = dots[:milkyWayObservatoryPlateSide+2]
			lower := (dots[0]*(256-acrossShare) + dots[1]*acrossShare) >> 8 & milkyWayPagePullbackLanes
			upper := (dots[milkyWayObservatoryPlateSide]*(256-acrossShare) +
				dots[milkyWayObservatoryPlateSide+1]*acrossShare) >> 8 & milkyWayPagePullbackLanes
			blended := (lower*(256-overShare)+upper*overShare)>>8&milkyWayPagePullbackLanes + rounds
			if kept < 256 {
				blended = blended * uint64(kept) >> 8 & milkyWayPagePullbackLanes
			}
			red := uint32(blended>>milkyWayObservatoryFineness) & 255
			green := uint32(blended>>(milkyWayObservatoryLane+milkyWayObservatoryFineness)) & 255
			blue := uint32(blended>>(2*milkyWayObservatoryLane+milkyWayObservatoryFineness)) & 255
			if kept < 256 {
				knee := g.kneeOf[max(red, green, blue)]
				red, green, blue = red*knee>>8, green*knee>>8, blue*knee>>8
			}
			pixel := f.Pix[at*3 : at*3+3 : at*3+3]
			pixel[0], pixel[1], pixel[2] = uint8(red), uint8(green), uint8(blue)
		}
	}
}

// clearAt is how much of its light something between the LEDs keeps, from 0 beside what is written to 1.
func (g *milkyWayPagePullbackGalaxy) clearAt(x, y float32) float32 {
	if x < 0 || y < 0 || x >= frame.Width || y >= systemBottom {
		return 0
	}
	return float32(g.clear[int(y)*frame.Width+int(x)]) / 256
}

// drawPassingStars draws the stars round the sun, which close in on it as the view draws back and are lost in
// the light of the galaxy. They are what shows that the camera moves.
func (g *milkyWayPagePullbackGalaxy) drawPassingStars(f *frame.Frame, view *milkyWayPagePullbackView) {
	light := 440 * view.between(0.06, 0.3) * (1 - view.between(0.65, 0.95))
	if light == 0 {
		return
	}
	for index := range g.passing {
		star := &g.passing[index]
		x, y := view.onPanel(star.right, star.up)
		away := math.Hypot(star.right, star.up) * view.galaxySize
		glowAt(f, x, y, milkyWayPagePullbackStarColor,
			light*star.light*g.clearAt(x, y)*ease(float32(away-4)/8))
	}
}

// drawFlash lets a star of the arms flash, one at a time and each somewhere else.
func (g *milkyWayPagePullbackGalaxy) drawFlash(f *frame.Frame, view *milkyWayPagePullbackView, step uint64) {
	slot := uint32(step / milkyWayPagePullbackFlashSlotSteps)
	since := int(step%milkyWayPagePullbackFlashSlotSteps) -
		int(scrambled(slot, 1)%(milkyWayPagePullbackFlashSlotSteps-milkyWayPagePullbackFlashSteps))
	if since < 0 || since >= milkyWayPagePullbackFlashSteps {
		return
	}
	star := &g.flashing[scrambled(slot, 2)%milkyWayPagePullbackFlashingStars]
	x, y := view.onPanel(star.right, star.up)
	flash := star.light * g.clearAt(x, y) * view.between(0.85, 1) *
		surge(since, milkyWayPagePullbackFlashRiseSteps, milkyWayPagePullbackFlashSteps)
	if flash == 0 {
		return
	}
	flare(f, x, y, 3+6*flash, milkyWayPagePullbackFlashColor, 460*flash)
	drawMilkyWayPagePullbackHeart(f, x, y, milkyWayPagePullbackFlashColor, flash)
}

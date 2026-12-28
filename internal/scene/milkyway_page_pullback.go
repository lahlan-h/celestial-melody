package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// The rhythm of the page, in steps. Whoever glances at it sees either view within a minute. The whole is no
// round number of minutes, so that the hour does not turn over the same view every time.
const (
	milkyWayPagePullbackPlanetsSteps = 45 * stepsPerSecond
	milkyWayPagePullbackJourneySteps = 7 * stepsPerSecond
	milkyWayPagePullbackGalaxySteps  = 48 * stepsPerSecond

	milkyWayPagePullbackArrivesSteps = milkyWayPagePullbackPlanetsSteps + milkyWayPagePullbackJourneySteps
	milkyWayPagePullbackLeavesSteps  = milkyWayPagePullbackArrivesSteps + milkyWayPagePullbackGalaxySteps
	milkyWayPagePullbackCycleSteps   = milkyWayPagePullbackLeavesSteps + milkyWayPagePullbackJourneySteps
)

const (
	// milkyWayPagePullbackZoom is how much smaller everything is at the end of the journey than at its
	// beginning. It leaves the orbit of Saturn less than an LED wide.
	milkyWayPagePullbackZoom = 48
	// milkyWayPagePullbackSystemGone is how far the view has drawn back, of the whole way, when nothing is left
	// of the solar system but the point that is the sun.
	milkyWayPagePullbackSystemGone = 0.7

	// milkyWayPagePullbackSize is the galaxy's size beside the one that fills the panel. It ends above the time
	// and just reaches the corners' widgets.
	milkyWayPagePullbackSize                                 = 0.85
	milkyWayPagePullbackCentreX, milkyWayPagePullbackCentreY = 31.5, 27.5

	// milkyWayPagePullbackSunReach is how far from the centre of the galaxy the sun lies, in LEDs of the plate:
	// in the Orion Spur, a little over half way out.
	milkyWayPagePullbackSunReach = 17.8

	// A star flashes once in every slot, at a moment of its own.
	milkyWayPagePullbackFlashSlotSteps = 4 * stepsPerSecond
	milkyWayPagePullbackFlashRiseSteps = 12
	milkyWayPagePullbackFlashSteps     = 54
)

var (
	milkyWayPagePullbackSunColor   = frame.Color{R: 255, G: 172, B: 48}
	milkyWayPagePullbackFlashColor = frame.Color{R: 206, G: 228, B: 255}
	milkyWayPagePullbackStarColor  = frame.Color{R: 150, G: 180, B: 230}
)

// milkyWayPagePullback is the solar system as it is today, from which the view draws back every so often until
// the sun is one point of gold in an arm of the galaxy. The galaxy turns for a while with a star flashing here
// and there, and the view falls in again.
type milkyWayPagePullback struct {
	solarSystem *planets
	galaxy      *milkyWayPagePullbackGalaxy
	// system is the sun and its planets at their full size, before they are made smaller.
	system frame.Frame
}

func newMilkyWayPagePullback() Scene {
	return &milkyWayPagePullback{solarSystem: newPlanets().(*planets), galaxy: milkyWayPagePullbackPainted()}
}

// milkyWayPagePullbackDistance is how far the view has drawn back at a step: 0 is among the planets, and 1 is
// where the whole galaxy is seen.
func milkyWayPagePullbackDistance(step uint64) float32 {
	now := int(step % milkyWayPagePullbackCycleSteps)
	return ease(float32(now-milkyWayPagePullbackPlanetsSteps)/milkyWayPagePullbackJourneySteps) -
		ease(float32(now-milkyWayPagePullbackLeavesSteps)/milkyWayPagePullbackJourneySteps)
}

func (s *milkyWayPagePullback) Draw(f *frame.Frame, in *Inputs) {
	step := stepsIn(in.Tick, in)
	distance := milkyWayPagePullbackDistance(step)
	pulse := s.solarSystem.pulseNow(in)
	if distance < milkyWayPagePullbackSystemGone {
		s.solarSystem.drawSystem(&s.system, in, &pulse)
		// A visitor crosses the sky of the planets, and grows small with them. Among the stars there is none
		s.solarSystem.visits.draw(&s.system, in)
	}
	if distance == 0 {
		f.CopyFrom(&s.system)
	} else {
		f.Clear()
		view := milkyWayPagePullbackViewAt(step, distance)
		s.galaxy.draw(f, &view)
		s.galaxy.drawPassingStars(f, &view)
		s.galaxy.drawFlash(f, &view, step)
		if distance < milkyWayPagePullbackSystemGone {
			drawMilkyWayPagePullbackSystem(f, &s.system, &view)
		}
		drawMilkyWayPagePullbackSun(f, &view, step, &pulse)
	}
	drawPlanetsWriting(f, in, pulse.gilding)
}

// milkyWayPagePullbackView is where the camera is.
type milkyWayPagePullbackView struct {
	distance float32
	// systemSize is the size of the solar system beside the one it has on its own page, and galaxySize how many
	// LEDs one LED of the galaxy's plate takes up.
	systemSize, galaxySize float64
	// sine and cosine are of the angle that the galaxy has turned by, clockwise.
	sine, cosine float64
	// sunX and sunY are where the sun is on the panel.
	sunX, sunY float64
}

// milkyWayPagePullbackSunRight and milkyWayPagePullbackSunUp are where the sun lies on the plate.
var milkyWayPagePullbackSunRight, milkyWayPagePullbackSunUp = func() (right, up float64) {
	orionSpur := &milkyWayObservatoryArms[2]
	sine, cosine := math.Sincos(orionSpur.angleAt(milkyWayPagePullbackSunReach))
	return milkyWayPagePullbackSunReach * cosine, milkyWayPagePullbackSunReach * sine
}()

func milkyWayPagePullbackViewAt(step uint64, distance float32) milkyWayPagePullbackView {
	turned := float64(step%milkyWayObservatoryLoopSteps) / milkyWayObservatoryLoopSteps * 2 * math.Pi
	view := milkyWayPagePullbackView{distance: distance}
	view.sine, view.cosine = math.Sincos(turned)
	// The planets and the galaxy grow small at the same rate, for it is one camera that draws back from both
	view.systemSize = math.Pow(milkyWayPagePullbackZoom, -float64(distance))
	view.galaxySize = milkyWayPagePullbackSize * milkyWayPagePullbackZoom * view.systemSize

	right, up := view.turned(milkyWayPagePullbackSunRight, milkyWayPagePullbackSunUp)
	view.sunX = sunX + (milkyWayPagePullbackCentreX+right*milkyWayPagePullbackSize-sunX)*float64(distance)
	view.sunY = sunY + (milkyWayPagePullbackCentreY-up*milkyWayPagePullbackSize-sunY)*float64(distance)
	return view
}

// turned is where a place on the plate lies once the galaxy has turned.
func (v *milkyWayPagePullbackView) turned(right, up float64) (turnedRight, turnedUp float64) {
	return right*v.cosine + up*v.sine, up*v.cosine - right*v.sine
}

// onPanel is where a place that far from the sun on the plate is on the panel.
func (v *milkyWayPagePullbackView) onPanel(fromSunRight, fromSunUp float64) (x, y float32) {
	right, up := v.turned(fromSunRight, fromSunUp)
	return float32(v.sunX + right*v.galaxySize), float32(v.sunY - up*v.galaxySize)
}

// between is how far the journey has come from one distance to another, from 0 to 1.
func (v *milkyWayPagePullbackView) between(from, to float32) float32 {
	return ease((v.distance - from) / (to - from))
}

// milkyWayPagePullbackShare is where an LED of the solar system falls along a row or a column of the panel once it
// is made smaller: on two LEDs beside each other, and how much of each it covers, of 256.
type milkyWayPagePullbackShare struct {
	first      int
	here, next uint64
}

func milkyWayPagePullbackShareOf(fromSun, sunNow, size float64) milkyWayPagePullbackShare {
	begins := sunNow + (fromSun-0.5)*size + 0.5
	first := math.Floor(begins)
	here := min(size, first+1-begins)
	return milkyWayPagePullbackShare{int(first), uint64(here*256 + 0.5), uint64((size-here)*256 + 0.5)}
}

// drawMilkyWayPagePullbackSystem adds the light of the solar system, made smaller round the sun. Every LED of it
// becomes a square that shares its light among the LEDs it falls on, so nothing flickers while it shrinks.
func drawMilkyWayPagePullbackSystem(f, system *frame.Frame, view *milkyWayPagePullbackView) {
	const lane, fineness = milkyWayObservatoryLane, milkyWayObservatoryFineness
	// The rings and the small planets would sink into the dark as they close up, so they gain some light first
	level := uint64(256 * (1 + 0.4*view.between(0.05, 0.35)) *
		(1 - view.between(milkyWayPagePullbackSystemGone-0.2, milkyWayPagePullbackSystemGone)))
	var columns [frame.Width]milkyWayPagePullbackShare
	for x := range columns {
		columns[x] = milkyWayPagePullbackShareOf(float64(x)-sunX, view.sunX, view.systemSize)
	}
	first, last := max(0, columns[0].first), min(frame.Width-1, columns[frame.Width-1].first+1)

	// Red, green and blue are gathered in one number, as the galaxy's are
	var gathered [frame.Width + 1]uint64
	gatheredRow := milkyWayPagePullbackShareOf(-sunY, view.sunY, view.systemSize).first
	put := func() {
		if uint(gatheredRow) >= systemBottom {
			return
		}
		for x := first; x <= last; x++ {
			light := gathered[x]
			if light == 0 {
				continue
			}
			at := (gatheredRow*frame.Width + x) * 3
			pixel := f.Pix[at : at+3 : at+3]
			for channel := range pixel {
				gained := light >> (channel * lane) & (1<<lane - 1) * level >> (16 + fineness)
				pixel[channel] = saturate(int(pixel[channel]) + int(gained))
			}
		}
	}
	var after [frame.Width + 1]uint64
	for y := range systemBottom {
		var row [frame.Width + 1]uint64
		pixels := system.Pix[y*frame.Width*3 : (y+1)*frame.Width*3]
		for x := range columns {
			red, green, blue := pixels[x*3], pixels[x*3+1], pixels[x*3+2]
			column := &columns[x]
			if red|green|blue == 0 || uint(column.first) >= frame.Width {
				continue
			}
			light := uint64(red) | uint64(green)<<lane | uint64(blue)<<(2*lane)
			row[column.first] += light * column.here
			row[column.first+1] += light * column.next
		}
		down := milkyWayPagePullbackShareOf(float64(y)-sunY, view.sunY, view.systemSize)
		for gatheredRow < down.first {
			put()
			gathered, after = after, [frame.Width + 1]uint64{}
			gatheredRow++
		}
		for x := first; x <= last; x++ {
			light := row[x] >> (8 - fineness) & milkyWayPagePullbackLanes
			gathered[x] += light * down.here
			after[x] += light * down.next
		}
	}
	put()
	gathered = after
	gatheredRow++
	put()
}

// drawMilkyWayPagePullbackSun draws our sun as the point of gold that is left of it. The minute and the hour
// pulse in it as they do in the sun among its planets.
func drawMilkyWayPagePullbackSun(f *frame.Frame, view *milkyWayPagePullbackView, step uint64, pulse *sunPulse) {
	x, y, shown := float32(view.sunX), float32(view.sunY), view.between(0.3, 0.65)
	if shown == 0 {
		return
	}
	flare(f, x, y, 3.8+0.42*pulse.reach, milkyWayPagePullbackSunColor,
		shown*(200+40*breath(step, sunBreathSteps)+330*pulse.flash))
	drawMilkyWayPagePullbackHeart(f, x, y, mixed(milkyWayPagePullbackSunColor, sunWhiteColor, 0.7*pulse.flash), shown)
}

// drawMilkyWayPagePullbackHeart covers the LEDs round a place with a small round spot, which keeps its shape as
// it moves from one LED to the next.
func drawMilkyWayPagePullbackHeart(f *frame.Frame, x, y float32, c frame.Color, shown float32) {
	const radius = 1.75
	for row := int(y) - 1; row <= int(y)+2; row++ {
		for column := int(x) - 1; column <= int(x)+2; column++ {
			across, down := float32(column)-x, float32(row)-y
			if within := 1 - (across*across+down*down)/(radius*radius); within > 0 {
				lay(f, column, row, c, int(256*shown*min(1, 1.35*within*within)))
			}
		}
	}
}

// milkyWayPagePullbackPainted paints the galaxy once for every page there is.
var milkyWayPagePullbackPainted = sync.OnceValue(newMilkyWayPagePullbackGalaxy)

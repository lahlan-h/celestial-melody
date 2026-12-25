package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// phenomenonVisitors are what the sky does by itself: shooting stars, comets and the like.
var phenomenonVisitors = []visitor{
	{name: "shooting-star", lasts: shootingStarLasts, weight: 4, draw: drawShootingStar},
	{name: "comet", lasts: cometLasts, weight: 2, draw: drawComet},
	{name: "meteor-shower", lasts: showerLasts, weight: 2, draw: drawMeteorShower},
}

const (
	shootingStarLasts = 5 * stepsPerSecond / 2
	cometLasts        = 24 * stepsPerSecond
	showerLasts       = 12 * stepsPerSecond

	// faintestOfVisitor is the lowest level of an LED's brightest colour: below this it flickers.
	faintestOfVisitor = 12
)

var (
	meteorColor      = frame.Color{R: 255, G: 246, B: 226}
	meteorTrainColor = frame.Color{R: 132, G: 176, B: 255}
	cometComaColor   = frame.Color{R: 150, G: 236, B: 214}
	cometGasColor    = frame.Color{R: 72, G: 138, B: 255}
	cometDustColor   = frame.Color{R: 255, G: 214, B: 150}
)

// Every visitor is worked out as if it went from left to right. One that goes the other way is seen in a mirror.

// isMirrored tells whether a visit goes from right to left.
func isMirrored(way uint32) bool { return way&1 == 1 }

// mirroredColumn is where a column lies on a visit that may go from right to left.
func mirroredColumn(x float32, way uint32) float32 {
	if isMirrored(way) {
		return frame.Width - 1 - x
	}
	return x
}

// chanceOf is a share from 0 to 1 that depends on the way a visitor comes. Each salt gives another.
func chanceOf(way, salt uint32) float32 {
	return float32(scrambled(way, salt)>>8) / (1 << 24)
}

// crossing is the middle of something of that width as it goes from one side to the other, out of sight at both
// ends.
func crossing(since, lasts int, width float32) float32 {
	return -width/2 + float32(since)/float32(lasts-1)*(frame.Width+width)
}

// The salts of what decides a route, which no visitor uses for anything else.
const (
	saltOfLane uint32 = iota + 100
	saltOfHeight
	saltOfComing
	saltOfGoing
)

// passesUnderSun tells whether a visit to the planets goes by below the sun and not above it. Three in four do:
// at the end of 2026 most of the planets stand above the sun, and they and their trails hide a visitor. Over the
// weather there is only the way above the Earth.
func passesUnderSun(way uint32, sky skyBand) bool {
	return sky == planetsSky && scrambled(way, saltOfLane)%4 != 0
}

// besideMiddle is how far a column lies from the middle of the panel, at most to its edge.
func besideMiddle(x float32) float32 {
	const middle = (frame.Width - 1) / 2.0
	return min(middle, max(x-middle, middle-x))
}

// routeTop is the row of the top of a visitor of that height, all of it included, when its middle is at a column.
// The route clears the sun or the Earth in the middle of the page and bends round it, more or less at either side.
func routeTop(x, height float32, way uint32, sky skyBand) float32 {
	const (
		// aboveEarth and besideSun are how many rows are clear between the edge of the sky and what is in the
		// middle of either page
		aboveEarth, besideSun = globeTop - WidgetHeight - 2, 12
		// steepest keeps a visitor clear of the Earth, which falls away twice as fast
		steepest = 0.0055
	)
	clear := float32(aboveEarth)
	if sky == planetsSky {
		clear = besideSun
	}
	bend := steepest * chanceOf(way, saltOfComing)
	if x > frame.Width/2 {
		bend = steepest * chanceOf(way, saltOfGoing)
	}
	aside := besideMiddle(x)
	inward := (clear-height)*chanceOf(way, saltOfHeight) + bend*aside*aside
	if passesUnderSun(way, sky) {
		return float32(sky.bottom+1) - height - inward
	}
	return float32(sky.top) + inward
}

// putOutFaint puts out what is too faint for an LED to hold steady.
func putOutFaint(f *frame.Frame) {
	for y := range frame.Height {
		for x := range frame.Width {
			if c := f.At(x, y); max(c.R, c.G, c.B) < faintestOfVisitor {
				f.Set(x, y, frame.Color{})
			}
		}
	}
}

// meteor is a grain that burns up along a straight line.
type meteor struct {
	// x and y are where it lights up, and heading is how far down from level it goes, of a wholeTurn.
	x, y    float32
	heading int
	// reach is how many LEDs it goes before it is spent, and tail how many of them glow behind it.
	reach, tail float32
}

// at is where the meteor is when it has gone so many LEDs.
func (m *meteor) at(gone float32) (x, y float32) {
	return m.x + cosTurn(m.heading)*gone, m.y + sinTurn(m.heading)*gone
}

// draw paints the meteor when the given share of its flight is over, out of the dark and into it again.
func (m *meteor) draw(f *frame.Frame, share, level float32, way uint32) {
	const apart = 0.5
	level *= sinTurn(int(share * wholeTurn / 2))
	gone := m.reach * share
	x, y := m.at(gone)
	glowAt(f, mirroredColumn(x, way), y, meteorColor, level)
	for behind := float32(apart); behind < min(m.tail, gone); behind += apart {
		left := 1 - behind/m.tail
		x, y := m.at(gone - behind)
		glowAt(f, mirroredColumn(x, way), y, mixed(meteorTrainColor, meteorColor, left*left), level*apart*left)
	}
}

// belowSun is how much lower a meteor falls that passes under the sun of the planets.
const belowSun = 24

// drawShootingStar draws one meteor, over the Earth or on either side of the sun.
func drawShootingStar(f *frame.Frame, since int, way uint32, sky skyBand) {
	star := meteor{x: 10 + 6*chanceOf(way, 2), y: float32(sky.top) + 2*chanceOf(way, 3),
		heading: 8 + int(24*chanceOf(way, 4)), reach: 42, tail: 18}
	if passesUnderSun(way, sky) {
		star.y += belowSun
	}
	star.draw(f, float32(since)/shootingStarLasts, 330, way)
	putOutFaint(f)
}

// drawMeteorShower draws a handful of small meteors, one after the other and all the same way, as those of a
// shower fall.
func drawMeteorShower(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		meteors   = 11
		apart     = 32
		burnsFor  = showerLasts - (meteors-1)*apart
		perMeteor = 3
	)
	for index := range meteors {
		burning := since - index*apart
		if burning < 0 || burning >= burnsFor {
			continue
		}
		salt := uint32(2 + perMeteor*index)
		grain := meteor{x: 8 + 34*chanceOf(way, salt), y: float32(sky.top) + 3*chanceOf(way, salt+2),
			heading: 26 + int(20*chanceOf(way, salt+1)), reach: 20, tail: 10}
		// Every third falls lower down: under the sun, or from the side until it goes out behind the Earth
		if index%3 == 2 {
			if sky == planetsSky {
				grain.y += belowSun
			} else {
				grain.x, grain.y = 3+6*chanceOf(way, salt), grain.y+7
			}
		}
		grain.draw(f, float32(burning)/burnsFor, 280, way)
	}
	putOutFaint(f)
}

// cometTail is how many columns the tails of the comet reach back.
const cometTail = 20

// drawComet draws a comet that bends round the sun, with its two tails: the gas, blown away from the sun, and the
// dust, which stays behind along the way it came. The page of the weather has its sun behind the Earth, at the
// same place.
func drawComet(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		apart = 0.5
		// blown is how much the sun turns the gas away from the dust. Any more and the tails are two needles
		blown = 0.32
	)
	// It leaves with its tails behind it, and so is far outside when it is gone
	x := -2 + float32(since)/(cometLasts-1)*(frame.Width+cometTail+2)
	y := cometRow(x, way, sky)

	away := float32(math.Hypot(float64(x-sunX), float64(y-sunY)))
	for out := float32(apart); out < cometTail; out += apart {
		left := 1 - out/cometTail
		dustX, dustY := x-out, cometRow(x-out, way, sky)
		glowAt(f, mirroredColumn(dustX, way), dustY, cometDustColor, 320*apart*left*left)
		glowAt(f, mirroredColumn(dustX+(x-sunX)/away*out*blown, way), dustY+(y-sunY)/away*out*blown,
			cometGasColor, 380*apart*left)
	}
	for turn := 0; turn < wholeTurn; turn += wholeTurn / 8 {
		glowAt(f, mirroredColumn(x+cosTurn(turn), way), y+sinTurn(turn), cometComaColor, 80)
	}
	glowAt(f, mirroredColumn(x, way), y, meteorColor, 320)
	putOutFaint(f)
}

// cometRow is the row of the comet at a column. Between it and the edge of the sky is the room that its gas needs
// where it is nearest to the sun, which blows the gas straight at that edge.
func cometRow(x float32, way uint32, sky skyBand) float32 {
	const gasRoom, bend = 6, 0.0095
	aside := besideMiddle(x)
	inward := gasRoom + chanceOf(way, saltOfHeight) + bend*aside*aside
	if passesUnderSun(way, sky) {
		return float32(sky.bottom) - inward
	}
	return float32(sky.top) + inward
}

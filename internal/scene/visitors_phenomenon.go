package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// phenomenonVisitors are what the sky does by itself: shooting stars, comets and the like.
var phenomenonVisitors = []visitor{
	{name: "shooting-star", lasts: shootingStarLasts, weight: 4, draw: drawShootingStar},
	{name: "comet", lasts: cometLasts, weight: 2, draw: drawComet},
	{name: "meteor-shower", lasts: showerLasts, weight: 1, draw: drawMeteorShower},
	{name: "fireball", lasts: fireballLasts, weight: 1, draw: drawFireball},
	{name: "nova", lasts: novaLasts, weight: 1, draw: drawNova},
	{name: "asteroid", lasts: asteroidLasts, weight: 1, draw: drawAsteroid},
}

const (
	shootingStarLasts = 5 * stepsPerSecond / 2
	cometLasts        = 26 * stepsPerSecond
	showerLasts       = 12 * stepsPerSecond
	fireballLasts     = 4 * stepsPerSecond
	novaLasts         = 10 * stepsPerSecond
	asteroidLasts     = 26 * stepsPerSecond

	// faintestOfVisitor is the lowest level of an LED's brightest colour: below this it flickers.
	faintestOfVisitor = 12
)

var (
	meteorColor       = frame.Color{R: 255, G: 246, B: 226}
	meteorTrainColor  = frame.Color{R: 132, G: 176, B: 255}
	cometComaColor    = frame.Color{R: 150, G: 236, B: 214}
	cometGasColor     = frame.Color{R: 72, G: 138, B: 255}
	cometDustColor    = frame.Color{R: 255, G: 214, B: 150}
	fireballColor     = frame.Color{R: 255, G: 226, B: 150}
	fireballTailColor = frame.Color{R: 255, G: 112, B: 28}
	novaYoungColor    = frame.Color{R: 206, G: 226, B: 255}
	novaOldColor      = frame.Color{R: 255, G: 92, B: 36}
	asteroidColor     = frame.Color{R: 226, G: 188, B: 150}
)

// chanceOf is a share from 0 to 1 that depends on the way a visitor comes. Each salt gives another.
func chanceOf(way, salt uint32) float32 {
	return float32(scrambled(way, salt)>>8) / (1 << 24)
}

// sideOf is 1 for a visitor that goes to the right and -1 for one that goes to the left.
func sideOf(way uint32) float32 {
	if chanceOf(way, 1) < 0.5 {
		return -1
	}
	return 1
}

// keepToSky puts out what a visitor lit above or below the sky, and what is too faint for an LED to hold steady.
func keepToSky(f *frame.Frame, sky skyBand) {
	for y := range frame.Height {
		for x := range frame.Width {
			c := f.At(x, y)
			if y < sky.top || y > sky.bottom || max(c.R, c.G, c.B) < faintestOfVisitor {
				f.Set(x, y, frame.Color{})
			}
		}
	}
}

// skirting is where a visitor is on a way that bends round the planets, or over the limb of the Earth, and so
// stays where the sky of both pages is open. along goes from -1 at the edge it comes from to 1 at the other, and
// at both of them it is outside by so many LEDs.
func skirting(along, outside float32, way uint32, sky skyBand) (x, y float32) {
	const bend = 0.02
	across := along * ((frame.Width-1)/2.0 + outside)
	highest := float32(sky.top) + 1.5 + 2.5*chanceOf(way, 2)
	return (frame.Width-1)/2.0 + sideOf(way)*across, highest + bend*across*across
}

// meteor is a grain that burns up along a straight line.
type meteor struct {
	// x and y are where it lights up, and side and heading which way it goes: to the right or to the left, and
	// how far down from level, of a wholeTurn.
	x, y, side float32
	heading    int
	// reach is how many LEDs it goes before it is spent, and tail how many of them glow behind it.
	reach, tail float32
	head, train frame.Color
}

// at is where the meteor is when it has gone so many LEDs.
func (m *meteor) at(gone float32) (x, y float32) {
	return m.x + m.side*cosTurn(m.heading)*gone, m.y + sinTurn(m.heading)*gone
}

// draw paints the meteor when the given share of its flight is over, out of the dark and into it again.
func (m *meteor) draw(f *frame.Frame, share, level float32) {
	const apart = 0.5
	level *= sinTurn(int(share * wholeTurn / 2))
	gone := m.reach * share
	x, y := m.at(gone)
	glowAt(f, x, y, m.head, level)
	for behind := float32(apart); behind < min(m.tail, gone); behind += apart {
		left := 1 - behind/m.tail
		x, y := m.at(gone - behind)
		glowAt(f, x, y, mixed(m.train, m.head, left*left), level*apart*left)
	}
}

// drawShootingStar draws one meteor along the top of the sky, where nothing of the planets is in its way.
func drawShootingStar(f *frame.Frame, since int, way uint32, sky skyBand) {
	side := sideOf(way)
	star := meteor{x: frame.Width/2 - side*(16+6*chanceOf(way, 2)), y: float32(sky.top) + 2*chanceOf(way, 3),
		side: side, heading: 8 + int(24*chanceOf(way, 4)),
		reach: 42, tail: 18, head: meteorColor, train: meteorTrainColor}
	star.draw(f, float32(since)/shootingStarLasts, 330)
	keepToSky(f, sky)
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
	side := sideOf(way)
	for index := range meteors {
		burning := since - index*apart
		if burning < 0 || burning >= burnsFor {
			continue
		}
		salt := uint32(2 + perMeteor*index)
		grain := meteor{x: frame.Width/2 - side*(24-34*chanceOf(way, salt)), side: side,
			heading: 26 + int(20*chanceOf(way, salt+1)),
			reach:   20, tail: 10, head: meteorColor, train: meteorTrainColor}
		// Every third falls lower down, where it is seen between the orbits or beside the globe
		grain.y = float32(sky.top) + 3*chanceOf(way, salt+2)
		if index%3 == 2 {
			grain.y += 8
		}
		grain.draw(f, float32(burning)/burnsFor, 280)
	}
	keepToSky(f, sky)
}

// drawFireball draws a slow, heavy meteor that breaks into three, which go on a little and burn out.
func drawFireball(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		breaksAt   = fireballLasts * 11 / 20
		flashLasts = 14
		// speed is how many LEDs it goes in a step
		speed = 0.4
	)
	side := sideOf(way)
	body := meteor{x: frame.Width/2 - side*(20+6*chanceOf(way, 2)), y: float32(sky.top) + chanceOf(way, 3),
		side: side, heading: 10 + int(10*chanceOf(way, 4)),
		// It breaks when it is brightest, half way to where it would have burnt out
		reach: 2 * speed * breaksAt, tail: 13, head: fireballColor, train: fireballTailColor}
	if since < breaksAt {
		body.draw(f, float32(since)/(2*breaksAt), 330)
		keepToSky(f, sky)
		return
	}
	broken := since - breaksAt
	over := float32(broken) / (fireballLasts - breaksAt)
	x, y := body.at(body.reach / 2)
	for piece := range 3 {
		fragment := meteor{x: x, y: y, side: side, heading: body.heading + (piece-1)*50,
			reach: speed * (fireballLasts - breaksAt), tail: 7, head: fireballColor, train: fireballTailColor}
		// It is at its brightest as it breaks away, and so begins half way through a meteor's light
		fragment.draw(f, over, 260*(1-over))
	}
	if broken < flashLasts {
		fading := 1 - float32(broken)/flashLasts
		glowAt(f, x, y, fireballColor, 256*fading)
		flare(f, x, y, 5, fireballColor, 220*fading)
	}
	keepToSky(f, sky)
}

// drawComet draws a comet that bends round the sun, with its two tails: the gas, blown away from the sun, and the
// dust, which stays behind along the way it came. The page of the weather has its sun behind the Earth, at the
// same place.
func drawComet(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		tail  = 17
		apart = 0.5
		// outside is how far past the panel's edge it is when it comes and when it has gone, so that its tails
		// have followed it out
		outside = 14
		// blown is how much the sun turns the gas away from the dust. Any more and the tails are two needles
		blown = 0.55
	)
	along := 2*float32(since)/(cometLasts-1) - 1
	x, y := skirting(along, outside, way, sky)

	away := float32(math.Hypot(float64(x-sunX), float64(y-sunY)))
	for out := float32(apart); out < tail; out += apart {
		left := 1 - out/tail
		dustX, dustY := skirting(along-out*2/(frame.Width-1+2*outside), outside, way, sky)
		glowAt(f, dustX, dustY, cometDustColor, 200*apart*left*left)
		glowAt(f, dustX+(x-sunX)/away*out*blown, dustY+(y-sunY)/away*out*blown, cometGasColor, 230*apart*left)
	}
	for turn := 0; turn < wholeTurn; turn += wholeTurn / 8 {
		glowAt(f, x+cosTurn(turn), y+sinTurn(turn), cometComaColor, 50)
	}
	glowAt(f, x, y, meteorColor, 300)
	keepToSky(f, sky)
}

// drawNova draws a star where there was none, which flares up, reddens as it fades and throws off a shell.
func drawNova(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		flaresUpIn = 2 * stepsPerSecond
		shellReach = 6
	)
	// On whole LEDs, so that the star is a point
	x := float32(int(frame.Width/2 + sideOf(way)*(3+10*chanceOf(way, 2))))
	y := float32(sky.top + 2 + int(3*chanceOf(way, 3)))

	age := clampUnit(float32(since-flaresUpIn) / (novaLasts - 1 - flaresUpIn))
	shine := ease(float32(since)/flaresUpIn) * (1 - ease(age))
	color := mixed(novaYoungColor, novaOldColor, ease(age*2))
	if age > 0 {
		reach := shellReach * ease(age*1.3)
		for turn := 0; turn < wholeTurn; turn += wholeTurn / 32 {
			glowAt(f, x+reach*cosTurn(turn), y+reach*sinTurn(turn), novaOldColor, 70*shine)
		}
	}
	flare(f, x, y, 1+5*shine, color, 220*shine)
	glowAt(f, x, y, color, 256*shine)
	keepToSky(f, sky)
}

// drawAsteroid draws a lump of rock that tumbles past, lit from the side of the sun.
func drawAsteroid(f *frame.Frame, since int, way uint32, sky skyBand) {
	const outside, tumbleLasts = 5, 7 * stepsPerSecond
	x, y := skirting(2*float32(since)/(asteroidLasts-1)-1, outside, way, sky)
	tumbled := float64(since) / tumbleLasts * 2 * math.Pi
	sunward := math.Atan2(float64(sunY-y), float64(sunX-x))
	for row := int(y) - 3; row <= int(y)+4; row++ {
		for column := int(x) - 3; column <= int(x)+4; column++ {
			dx, dy := float64(float32(column)-x), float64(float32(row)-y)
			away, angle := math.Hypot(dx, dy), math.Atan2(dy, dx)
			// Longer than it is wide and with a dent, so that it can be seen to turn
			surface := 1.9 + 0.7*math.Cos(2*(angle-tumbled)) + 0.35*math.Cos(3*(angle-tumbled))
			cover := min(1, max(0, surface+0.5-away))
			lit := 0.6 + 0.4*math.Cos(angle-sunward)*min(1, away/1.5)
			glow(f, column, row, asteroidColor, int(256*cover*lit))
		}
	}
	keepToSky(f, sky)
}

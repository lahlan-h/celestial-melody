package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayLivingLoopSteps is four minutes, in which the galaxy turns once. The period of everything else in
	// it divides them.
	milkyWayLivingLoopSteps = 240 * stepsPerSecond

	// milkyWayLivingTurns is how many pictures of the turning galaxy are painted. From one to the next its rim
	// moves a third of an LED, so that a crossfade between them is seen as movement.
	milkyWayLivingTurns = 512

	milkyWayLivingMiddle = (frame.Width - 1) / 2.0
	milkyWayLivingRim    = 30.0

	// milkyWayLivingBarReach is where the bar ends and the arms begin.
	milkyWayLivingBarReach = 7.0
	// milkyWayLivingPitch is how steeply the arms open, in radians. The real ones are wound a little tighter,
	// which 64 LEDs cannot keep apart.
	milkyWayLivingPitch = 16 * math.Pi / 180

	milkyWayLivingBreathSteps    = 12 * stepsPerSecond
	milkyWayLivingGlintEvery     = 20 * stepsPerSecond
	milkyWayLivingGlintSteps     = 4 * stepsPerSecond
	milkyWayLivingSupernovaSteps = 11 * stepsPerSecond
)

// milkyWayLiving is the Milky Way from above, calm and clear, with small things happening in it: its core
// breathes, clusters twinkle along its arms, the Sun glints, and now and then a star explodes. The Magellanic
// Clouds stand by it.
//
// Angles grow clockwise, which is the way the galaxy turns.
type milkyWayLiving struct {
	// turns is the galaxy at even steps of its turn, with the first again at the end.
	turns      [milkyWayLivingTurns + 1]frame.Frame
	halo       []milkyWayLivingHaloLED
	clusters   []milkyWayLivingCluster
	sun        milkyWayLivingPlace
	supernovae []milkyWayLivingSupernova
}

// milkyWayLivingArm is one spiral arm.
type milkyWayLivingArm struct {
	// angle is where the arm leaves the bar's reach.
	angle float64
	// begins and ends are the distances from the middle between which it is seen.
	begins, ends float64
	width, level float64
	color        milkyWayLivingLight
}

// The two great arms leave the ends of the bar, the two lesser ones run between them, and the spur, where the
// Sun is, lies between Sagittarius and Perseus.
var (
	milkyWayLivingScutum = milkyWayLivingArm{angle: 0, begins: 5, ends: 30, width: 1.45, level: 1,
		color: milkyWayLivingLight{118, 160, 255}}
	milkyWayLivingSagittarius = milkyWayLivingArm{angle: math.Pi / 2, begins: 8, ends: 25, width: 0.95, level: 0.5,
		color: milkyWayLivingLight{84, 124, 255}}
	milkyWayLivingSpur = milkyWayLivingArm{angle: 3 * math.Pi / 4, begins: 13.5, ends: 20, width: 0.85, level: 0.7,
		color: milkyWayLivingLight{84, 124, 255}}
	milkyWayLivingPerseus = milkyWayLivingArm{angle: math.Pi, begins: 5, ends: 30, width: 1.45, level: 1,
		color: milkyWayLivingLight{118, 160, 255}}
	milkyWayLivingNorma = milkyWayLivingArm{angle: 3 * math.Pi / 2, begins: 8, ends: 26, width: 0.95, level: 0.5,
		color: milkyWayLivingLight{84, 124, 255}}
)

var milkyWayLivingArms = []*milkyWayLivingArm{&milkyWayLivingScutum, &milkyWayLivingSagittarius,
	&milkyWayLivingSpur, &milkyWayLivingPerseus, &milkyWayLivingNorma}

// milkyWayLivingWinding is how far an arm has fallen behind the turning, in radians, at a distance from the
// middle.
func milkyWayLivingWinding(distance float64) float64 {
	return math.Log(distance/milkyWayLivingBarReach) / math.Tan(milkyWayLivingPitch)
}

// placeAt is the place on the arm at a distance from the middle.
func (a *milkyWayLivingArm) placeAt(distance float64) milkyWayLivingPlace {
	return milkyWayLivingPlace{distance, a.angle - milkyWayLivingWinding(distance)}
}

// milkyWayLivingPlace is somewhere in the galaxy, which carries it round.
type milkyWayLivingPlace struct {
	distance, angle float64
}

// onPanel is where the place is when the galaxy has turned by some radians.
func (p milkyWayLivingPlace) onPanel(turned float64) (x, y float32) {
	sine, cosine := math.Sincos(p.angle + turned)
	return float32(milkyWayLivingMiddle + p.distance*cosine), float32(milkyWayLivingMiddle + p.distance*sine)
}

// milkyWayLivingCluster is a knot of young stars that twinkles.
type milkyWayLivingCluster struct {
	place          milkyWayLivingPlace
	color          frame.Color
	period, begins int
}

// milkyWayLivingSupernova is a star that outshines its neighbours for a few seconds.
type milkyWayLivingSupernova struct {
	begins int
	place  milkyWayLivingPlace
}

// milkyWayLivingHaloLED is an LED that the core lights as it breathes, by up to a level out of 256.
type milkyWayLivingHaloLED struct {
	x, y  int
	level float32
}

func newMilkyWayLiving() forestBackground {
	made := &milkyWayLiving{}
	random := dice(2609)

	master := paintMilkyWayLivingMaster(&random)
	for index := range made.turns {
		master.paintTurned(&made.turns[index], 2*math.Pi*float64(index%milkyWayLivingTurns)/milkyWayLivingTurns)
		paintMilkyWayLivingCompanions(&made.turns[index])
	}

	for y := range frame.Height {
		for x := range frame.Width {
			away := math.Hypot(float64(x)-milkyWayLivingMiddle, float64(y)-milkyWayLivingMiddle)
			if level := 110 * math.Exp(-away*away/(2*3.4*3.4)); level >= faintest {
				made.halo = append(made.halo, milkyWayLivingHaloLED{x, y, float32(level)})
			}
		}
	}

	twinkleSeconds := [...]int{4, 5, 6, 8}
	twinkleColors := [...]frame.Color{{R: 190, G: 215, B: 255}, {R: 150, G: 190, B: 255}, {R: 255, G: 130, B: 170}}
	// None in the spur, which is the Sun's
	arms := [...]*milkyWayLivingArm{&milkyWayLivingScutum, &milkyWayLivingSagittarius, &milkyWayLivingPerseus,
		&milkyWayLivingNorma}
	const toAnArm = 6
	for index := range toAnArm * len(arms) {
		arm := arms[index%len(arms)]
		within := (float64(index/len(arms)) + float64(random.roll())) / toAnArm
		first, last := max(arm.begins, 10), arm.ends-4
		made.clusters = append(made.clusters, milkyWayLivingCluster{
			place:  arm.placeAt(first + (last-first)*within),
			color:  twinkleColors[index%len(twinkleColors)],
			period: twinkleSeconds[int(random.roll()*float32(len(twinkleSeconds)))] * stepsPerSecond,
			begins: int(random.roll() * milkyWayLivingLoopSteps),
		})
	}

	made.sun = milkyWayLivingSpur.placeAt(16.6)

	// Far apart from one to the next, so that the eye is called to another part of the galaxy each time
	made.supernovae = []milkyWayLivingSupernova{
		{9 * stepsPerSecond, milkyWayLivingPerseus.placeAt(19)},
		{41 * stepsPerSecond, milkyWayLivingScutum.placeAt(24)},
		{69 * stepsPerSecond, milkyWayLivingSagittarius.placeAt(15)},
		{104 * stepsPerSecond, milkyWayLivingPerseus.placeAt(26)},
		{131 * stepsPerSecond, milkyWayLivingNorma.placeAt(18)},
		{166 * stepsPerSecond, milkyWayLivingScutum.placeAt(14)},
		{193 * stepsPerSecond, milkyWayLivingPerseus.placeAt(23)},
		{221 * stepsPerSecond, milkyWayLivingSagittarius.placeAt(21)},
	}
	return made
}

func (g *milkyWayLiving) draw(f *frame.Frame, step int) {
	along := step * milkyWayLivingTurns
	index, between := along/milkyWayLivingLoopSteps, along%milkyWayLivingLoopSteps
	f.Blend(&g.turns[index], &g.turns[index+1], uint8(between*255/milkyWayLivingLoopSteps))
	turned := 2 * math.Pi * float64(step) / milkyWayLivingLoopSteps

	breathing := breath(uint64(step), milkyWayLivingBreathSteps)
	for index := range g.halo {
		led := &g.halo[index]
		glow(f, led.x, led.y, frame.Color{R: 255, G: 176, B: 72}, int(led.level*breathing))
	}

	for index := range g.clusters {
		cluster := &g.clusters[index]
		shining := breath(uint64(step+cluster.begins), cluster.period)
		x, y := cluster.place.onPanel(turned)
		glowMilkyWayLivingSpot(f, x, y, 1.9, cluster.color, 30+190*shining*shining*shining)
	}

	// It stays lit between its glints, for whoever knows where to look
	x, y := g.sun.onPanel(turned)
	glint := surge(step%milkyWayLivingGlintEvery, stepsPerSecond, milkyWayLivingGlintSteps)
	if step%milkyWayLivingGlintEvery >= milkyWayLivingGlintSteps {
		glint = 0
	}
	glowMilkyWayLivingSpot(f, x, y, 1.7+0.8*glint, frame.Color{R: 255, G: 190, B: 40}, 120+190*glint)

	for index := range g.supernovae {
		if since := step - g.supernovae[index].begins; since >= 0 && since < milkyWayLivingSupernovaSteps {
			g.supernovae[index].draw(f, since, turned)
		}
	}
}

// draw adds the exploding star: a white flash with four short points, and a rose glow that spreads as it dies
// away.
func (s *milkyWayLivingSupernova) draw(f *frame.Frame, since int, turned float64) {
	const riseSteps, flashSteps = 3 * stepsPerSecond / 2, 7 * stepsPerSecond
	x, y := s.place.onPanel(turned)
	age := float32(since) / milkyWayLivingSupernovaSteps
	glowMilkyWayLivingSpot(f, x, y, 4+3*ease(age), frame.Color{R: 255, G: 84, B: 120},
		190*surge(since, riseSteps, milkyWayLivingSupernovaSteps))
	if since >= flashSteps {
		return
	}

	white, flash := frame.Color{R: 255, G: 246, B: 232}, surge(since, riseSteps, flashSteps)
	glowMilkyWayLivingSpot(f, x, y, 2.6, white, 480*flash)
	for out := float32(2); out <= 4; out++ {
		level := 250 * flash * (1 - out/5.5)
		glowMilkyWayLivingSpot(f, x+out, y, 1.5, white, level)
		glowMilkyWayLivingSpot(f, x-out, y, 1.5, white, level)
		glowMilkyWayLivingSpot(f, x, y+out, 1.5, white, level)
		glowMilkyWayLivingSpot(f, x, y-out, 1.5, white, level)
	}
}

// glowMilkyWayLivingSpot adds a soft round spot at a position between LEDs. It spreads over enough of them that
// it gives the same light wherever it stands, so that it does not blink as it is carried from one to the next.
func glowMilkyWayLivingSpot(f *frame.Frame, x, y, reach float32, c frame.Color, level float32) {
	left, right := max(int(x-reach)+1, 0), min(int(x+reach), frame.Width-1)
	top, bottom := max(int(y-reach)+1, 0), min(int(y+reach), frame.Height-1)
	for row := top; row <= bottom; row++ {
		for column := left; column <= right; column++ {
			outX, outY := float32(column)-x, float32(row)-y
			near := 1 - (outX*outX+outY*outY)/(reach*reach)
			if near <= 0 {
				continue
			}
			// Without a lowest level, unlike glow, for one would show as a flicker at the edge of the spot
			light := int(level * near * near)
			pixel := f.Pix[(row*frame.Width+column)*3:][:3]
			pixel[0] = saturate(int(pixel[0]) + int(c.R)*light>>8)
			pixel[1] = saturate(int(pixel[1]) + int(c.G)*light>>8)
			pixel[2] = saturate(int(pixel[2]) + int(c.B)*light>>8)
		}
	}
}

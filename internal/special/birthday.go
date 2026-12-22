package special

import (
	"math"
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/orbit"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// The moments of the piece, in steps since it began.
const (
	dateStep, dateSteps   = 20, 20
	climbStep, climbSteps = 42, 62
	windStep              = 92
	// longestWind is how many steps a year or more takes to wind back
	longestWind = 234
	// Steps after the arrival at the day of birth
	sunburstAfter        = 8
	foldAfter, foldSteps = 79, 40
	endAfter             = 124

	orreryX, orreryY = 31.5, 27.0
	// sunburstSpeed is how many LEDs a step the light that leaves the sun covers
	sunburstSpeed = 1.15
)

// circle is how many parts a full turn is divided into for the table of sines.
const circle = 1024

var sines = func() (table [circle]float32) {
	for index := range table {
		table[index] = float32(math.Sin(2 * math.Pi * float64(index) / circle))
	}
	return table
}()

func sine(angle int) float32   { return sines[angle&(circle-1)] }
func cosine(angle int) float32 { return sines[(angle+circle/4)&(circle-1)] }

// orreryPlanet is how one planet is drawn, and its mean motion: its mean longitude at noon on 1 January 2000
// and how far it goes in a day, in degrees.
type orreryPlanet struct {
	meanLongitude, daily float64
	radius               float32
	color                lightColor
	size                 float32
}

// orreryPlanets are the six that can be seen without a telescope, which is also as many as there is room for.
var orreryPlanets = [...]orreryPlanet{
	orbit.Mercury: {252.25, 4.09233445, 7.5, lightColor{225, 190, 160}, 0.7},
	orbit.Venus:   {181.98, 1.60213034, 11.5, lightColor{255, 225, 150}, 1.1},
	orbit.Earth:   {100.46, 0.98560911, 15.8, lightColor{60, 140, 255}, 1.2},
	orbit.Mars:    {355.45, 0.52402068, 20.2, lightColor{255, 62, 28}, 0.9},
	orbit.Jupiter: {34.40, 0.08308529, 24.4, lightColor{255, 158, 84}, 1.9},
	orbit.Saturn:  {49.94, 0.03344414, 28.8, lightColor{240, 208, 120}, 1.4},
}

var noon2000 = time.Date(2000, time.January, 1, 12, 0, 0, 0, time.UTC)

// planetAngle is where a planet is round the sun, in parts of a circle. It counts whole turns too, so that the
// difference between two moments is the way the planet went.
func planetAngle(planet orbit.Planet, moment time.Time) float64 {
	motion := &orreryPlanets[planet]
	mean := motion.meanLongitude + motion.daily*moment.Sub(noon2000).Hours()/24
	// A planet is never as much as half a turn from its mean place, so the nearest turn is the right one
	fromMean := math.Remainder(orbit.PositionOf(planet, moment).Longitude-mean, 360)
	return (mean + fromMean) / 360 * circle
}

// birthday winds the solar system back from today to the day someone was born, and stops there, with every
// planet where it really was.
type birthday struct {
	bornOn time.Time

	started     bool
	firstTick   uint64
	today, born time.Time
	arriveStep  int

	// simulated is the last step that the planets have been moved to
	simulated int
	angles    [len(orreryPlanets)]float64
	// trail is the light the planets leave behind them, which fades from step to step
	trail lightMap
	light lightMap
}

// NewBirthday makes the piece for someone born on the given date. Only its year, month and day count.
func NewBirthday(bornOn time.Time) scene.Finite {
	return &birthday{bornOn: bornOn}
}

func (s *birthday) begin(in *scene.Inputs) {
	s.started, s.firstTick, s.today = true, in.Tick, in.Now
	// The hour of birth is not known, and noon is never more than half a day out
	year, month, day := s.bornOn.Date()
	s.born = time.Date(year, month, day, 12, 0, 0, 0, s.today.Location())

	// A life of less than a year has less to wind back, and one that began today has nothing
	const year365 = 365 * 24 * time.Hour
	lived := max(0, min(1, float64(s.today.Sub(s.born))/float64(year365)))
	s.arriveStep = windStep + int(longestWind*lived)

	for index := range s.angles {
		s.angles[index] = planetAngle(orbit.Planet(index), s.today)
	}
}

// Done reports whether the day of birth has been up for as long as it takes to look at it.
func (s *birthday) Done(in *scene.Inputs) bool {
	return s.started && stepsSince(s.firstTick, in) >= s.arriveStep+endAfter
}

func (s *birthday) Draw(f *frame.Frame, in *scene.Inputs) {
	if !s.started {
		s.begin(in)
	}
	step := stepsSince(s.firstTick, in)
	for s.simulated < step {
		s.simulated++
		s.advance(s.simulated)
	}

	moment, speed := s.momentAt(step)
	climbed := s.climbedAt(step)
	s.light = s.trail
	s.drawOrbits(viewOpening(climbed), clampUnit(climbed*1.6-0.4)*(1-0.6*speed))
	s.drawPlanets(step, speed, climbed, true)
	s.drawSun(step, climbed)
	s.drawPlanets(step, speed, climbed, false)
	s.light.show(f)
	s.drawDate(f, moment, speed, step)
}

// momentAt is the moment the sky shows at a step, and how fast it runs, as a share of its fastest.
func (s *birthday) momentAt(step int) (moment time.Time, speed float32) {
	if step >= s.arriveStep {
		return s.born, 0
	}
	if step <= windStep {
		return s.today, 0
	}
	// The speed goes as sine squared, so it gathers and spends itself smoothly, skewed to a long arrival
	p := float64(step-windStep) / float64(s.arriveStep-windStep)
	q := 1 - math.Pow(1-p, 1.5)
	wound := q - math.Sin(2*math.Pi*q)/(2*math.Pi)
	root := math.Sin(math.Pi * q)
	return s.today.Add(time.Duration(wound * float64(s.born.Sub(s.today)))), float32(root * root)
}

// climbedAt is how far the view has climbed above the planets, 0 to 1. Seen edge-on they are beads on a line;
// the view climbs, and at the end sinks back.
func (s *birthday) climbedAt(step int) float32 {
	return easeInOut(float32(step-climbStep)/climbSteps) -
		easeInOut(float32(step-s.arriveStep-foldAfter)/foldSteps)
}

func easeInOut(share float32) float32 {
	share = clampUnit(share)
	return share * share * (3 - 2*share)
}

// viewOpening is how tall a circle round the sun looks, as a share of its width.
func viewOpening(climbed float32) float32 { return 0.035 + 0.765*climbed }

// awakeAt is how much of the light has come up since the beginning.
func awakeAt(step int) float32 { return clampUnit(float32(step) / 40) }

// planetAwakeAt is the same for a planet: they come up one after another, outwards from the sun.
func planetAwakeAt(step, index int) float32 {
	return clampUnit((awakeAt(step)*float32(len(orreryPlanets)+3) - float32(index)) / 3)
}

// advance moves the planets on to a step, and leaves the arc each one covers in the trail, so that at speed it
// is a ring.
func (s *birthday) advance(step int) {
	moment, speed := s.momentAt(step)
	opening := viewOpening(s.climbedAt(step))
	s.trail.dim(0.80 + 0.08*speed)
	for index := range orreryPlanets {
		planet := &orreryPlanets[index]
		now := planetAngle(orbit.Planet(index), moment)
		arc := now - s.angles[index]
		s.angles[index] = now
		if math.Abs(arc) > circle {
			arc = math.Copysign(circle, arc)
		}

		length := float32(math.Abs(arc)) / circle * 2 * math.Pi * planet.radius
		points := int(length*1.1) + 1
		level := planetAwakeAt(step, index) * max(0.24, min(0.6, 2.4/float32(points)))
		for n := range points {
			angle := int(now - arc*float64(n)/float64(points))
			x, y := orreryPlace(planet.radius, angle, opening)
			s.trail.point(x, y, planet.color, level)
		}
	}
}

// orreryPlace is where on the panel something is at a distance and angle from the sun.
func orreryPlace(radius float32, angle int, opening float32) (x, y float32) {
	return orreryX + radius*cosine(angle), orreryY - radius*sine(angle)*opening
}

func (s *birthday) drawOrbits(opening, level float32) {
	if level <= 0.02 {
		return
	}
	for index := range orreryPlanets {
		s.drawCircle(orreryPlanets[index].radius, opening, lightColor{26, 44, 74}, level)
	}
}

func (s *birthday) drawCircle(radius, opening float32, color lightColor, level float32) {
	points := int(radius * 5)
	for n := range points {
		x, y := orreryPlace(radius, n*circle/points, opening)
		s.light.point(x, y, color, level)
	}
}

// drawPlanets draws the planets that are on the far side of the sun, or the others.
func (s *birthday) drawPlanets(step int, speed, climbed float32, farSide bool) {
	opening := viewOpening(climbed)
	for index := range orreryPlanets {
		planet, angle := &orreryPlanets[index], int(s.angles[index])
		depth := sine(angle)
		if (depth > 0) != farSide {
			continue
		}
		level := planetAwakeAt(step, index) * (1 - 0.7*speed)
		x, y := orreryPlace(planet.radius, angle, opening)
		// Nearer planets are a little larger while the view is low
		size := planet.size * (1 - 0.18*depth*(1-opening))
		color := planet.color

		// The light that leaves the sun on arrival reaches each planet in turn
		sinceReached := float32(step-s.arriveStep-sunburstAfter) - planet.radius/sunburstSpeed
		if sinceReached >= 0 && sinceReached < 40 {
			glow := 1 - sinceReached/40
			size += 1.1 * glow * glow
			color = color.toward(lightColor{255, 255, 255}, 0.6*glow)
			s.light.flare(x, y, 3+7*glow, color, level*0.9*glow)
		}
		s.light.disc(x, y, size, color, level)
		if orbit.Planet(index) == orbit.Saturn {
			for along := float32(-3.4); along <= 3.4; along += 0.8 {
				s.light.point(x+along*0.92, y-along*0.42, lightColor{200, 170, 110}, level*0.6)
			}
		}
	}
}

func (s *birthday) drawSun(step int, climbed float32) {
	awake := awakeAt(step)
	radius := 1 + 2.4*awake
	s.light.disc(orreryX, orreryY, radius+1.6, lightColor{255, 110, 20}, 0.35*awake)
	s.light.blackOut(orreryX, orreryY, radius)
	s.light.disc(orreryX, orreryY, radius, lightColor{255, 205, 110}, 1)

	since := float32(step - s.arriveStep - sunburstAfter)
	if since < -sunburstAfter || since > 60 {
		return
	}
	if since < 20 {
		s.light.flare(orreryX, orreryY, 16, lightColor{255, 225, 170}, 1.3*(1-max(since, -since*2.5)/20))
	}
	if since > 0 {
		reached := since * sunburstSpeed
		s.drawCircle(reached, viewOpening(climbed), lightColor{255, 190, 110}, 0.5*clampUnit(1.15-reached/34))
	}
}

// drawDate writes the date the sky shows. It is the only place that knows the lettering.
func (s *birthday) drawDate(f *frame.Frame, moment time.Time, speed float32, step int) {
	const row, dayRight, monthLeft, yearLeft = 57, 18, 20, 37
	face := font.Small

	shown := clampUnit(float32(step-dateStep) / dateSteps)
	if shown == 0 {
		return
	}
	arrived := easeInOut(float32(step-s.arriveStep) / 12)
	color := lightColor{110, 150, 175}.toward(lightColor{255, 255, 255}, arrived)
	write := func(x int, text string, level float32) {
		face.Draw(f, x, row, text,
			frame.Color{R: uint8(color.r * level), G: uint8(color.g * level), B: uint8(color.b * level)})
	}

	var digits [4]byte
	year, month, day := moment.Date()
	// The day and month would only flicker at speed, so they stand aside until the date can be read
	if steady := shown * clampUnit(1-speed*14); steady > 0.1 {
		number := string(strconv.AppendInt(digits[:0], int64(day), 10))
		write(dayRight-face.Width(number), number, steady)
		write(monthLeft, month.String()[:3], steady)
	}
	write(yearLeft, string(strconv.AppendInt(digits[:0], int64(year), 10)), shown)
}

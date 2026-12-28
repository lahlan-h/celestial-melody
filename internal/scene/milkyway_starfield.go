package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// milkyWayStarfieldLoopSteps is four minutes, in which the galaxy turns once.
const milkyWayStarfieldLoopSteps = 7200

const (
	// The galaxy turns about the middle of the panel, which lies between four LEDs.
	milkyWayStarfieldCentre = 31.5
	// milkyWayStarfieldEdge is how far out the outermost star may be, so that no star is ever shared with an LED
	// beyond the panel.
	milkyWayStarfieldEdge = 30.9
	// milkyWayStarfieldBar is half the length of the bar. The arms begin at its ends.
	milkyWayStarfieldBar = 7.5
)

const (
	// Places are whole numbers, because thousands are worked out for every frame: a star's own is in parts of an
	// LED of 1/1024, and the sine and cosine that turn it in parts of 1/16384. What is left after the shift is in
	// parts of 1/256.
	milkyWayStarfieldPlaceUnit = 1 << 10
	milkyWayStarfieldTurnUnit  = 1 << 14
	milkyWayStarfieldTurnShift = 16

	// The three colours of an LED's light are added up side by side in one number, 21 bits for each, which is
	// done at once and not colour by colour. A star as bright as a full LED has a light of lightUnit, and shares
	// it out in parts of 1/256, so the sum has room for eight full LEDs. The core reaches nearly six.
	milkyWayStarfieldLaneBits  = 21
	milkyWayStarfieldLightUnit = 1 << 10
	milkyWayStarfieldLaneShift = 7
	milkyWayStarfieldFullLED   = milkyWayStarfieldLightUnit * 256 >> milkyWayStarfieldLaneShift
	milkyWayStarfieldLightMask = 1<<(milkyWayStarfieldLaneBits-milkyWayStarfieldLaneShift) - 1
)

// milkyWayStarfield is the Milky Way from above, made of nothing but stars. Its arms are only where the stars
// are crowded, and its core is where they are so crowded that they run together.
type milkyWayStarfield struct {
	stars   []milkyWayStarfieldStar
	beacons []milkyWayStarfieldBeacon
	// levels is the level that makes an LED shine with an amount of light. The stars are added up as light, and
	// only the sum is made a level, so that a star shared among LEDs shines as much as one that is right on one.
	levels [milkyWayStarfieldLightMask + 1]uint8
}

// milkyWayStarfieldStar is one of the thousands that only turn: its place from the centre as the loop begins,
// and its light, the three colours side by side.
type milkyWayStarfieldStar struct {
	x, y  int32
	light uint64
}

// milkyWayStarfieldBeacon is one of the few stars that are seen singly. It twinkles so many times in a loop, and
// loses at most depth of its light, out of 256.
type milkyWayStarfieldBeacon struct {
	milkyWayStarfieldStar
	times, begins, depth int
}

// milkyWayStarfieldArm is a spiral arm, from one distance from the centre to another. It winds back from the end
// of the bar as it goes out, because the galaxy turns clockwise and its arms trail.
type milkyWayStarfieldArm struct {
	// angle is where the arm would stand at the end of the bar, in radians clockwise from the right.
	angle     float64
	from, to  float64
	width     float64
	crowd     int
	beacons   int
	starlight float32
	hasDust   bool
}

// The bar lies from left to right as the loop begins.
var milkyWayStarfieldArms = []milkyWayStarfieldArm{
	// Scutum-Centaurus and Perseus
	{angle: 0, from: 7, to: 30.5, width: 6, crowd: 900, beacons: 40, starlight: 1, hasDust: true},
	{angle: math.Pi, from: 7, to: 30.5, width: 6, crowd: 900, beacons: 40, starlight: 1, hasDust: true},
	// Sagittarius, and Norma with the Outer arm
	{angle: 1.5 * math.Pi, from: 9, to: 28, width: 3.4, crowd: 340, beacons: 14, starlight: 0.7},
	{angle: 0.5 * math.Pi, from: 9, to: 28, width: 3.4, crowd: 340, beacons: 14, starlight: 0.7},
	// The Orion Spur, where the Sun is
	{angle: 1.24 * math.Pi, from: 15.5, to: 20.5, width: 1.2, crowd: 60, beacons: 3, starlight: 0.7},
}

// milkyWayStarfieldWinding is how far an arm winds, in radians, each time it is e times further out. The arms of
// the real one wind tighter, and would run together on so few LEDs.
const milkyWayStarfieldWinding = 2.5

// angleAt is where the arm stands at a distance from the centre.
func (a *milkyWayStarfieldArm) angleAt(distance float64) float64 {
	return a.angle - milkyWayStarfieldWinding*math.Log(distance/milkyWayStarfieldBar)
}

func newMilkyWayStarfield() forestBackground {
	made := &milkyWayStarfield{}
	for light := range made.levels {
		level := lightToLevel[min(light*len(lightToLevel)/milkyWayStarfieldFullLED, len(lightToLevel)-1)]
		if level >= steadiest {
			made.levels[light] = level
		}
	}
	random := dice(8191)
	made.crowdCore(&random)
	made.crowdDisc(&random)
	for index := range milkyWayStarfieldArms {
		made.crowdArm(&random, &milkyWayStarfieldArms[index])
	}
	return made
}

// crowdCore puts the old, golden stars into the bar and the bulge round its middle.
func (g *milkyWayStarfield) crowdCore(random *dice) {
	deep, pale := frame.Color{R: 255, G: 150, B: 40}, frame.Color{R: 255, G: 214, B: 130}
	for range 420 {
		// The bar is a long ellipse, and a little more crowded towards its middle
		angle, out := 2*math.Pi*float64(random.roll()), math.Pow(float64(random.roll()), 0.75)
		g.add(out*math.Cos(angle)*(milkyWayStarfieldBar+1.5), out*math.Sin(angle)*2.5,
			mixed(deep, pale, random.roll()), 0.03+0.08*random.roll())
	}
	for range 300 {
		angle, out := 2*math.Pi*float64(random.roll()), 5*float64(random.roll()*random.roll())
		g.add(out*math.Cos(angle), out*math.Sin(angle), mixed(deep, pale, random.roll()), 0.04+0.12*random.roll())
	}
}

// crowdDisc scatters faint stars between the arms, more thinly the further out, and none where the dust
// hides them.
func (g *milkyWayStarfield) crowdDisc(random *dice) {
	old, plain := frame.Color{R: 255, G: 170, B: 90}, frame.Color{R: 170, G: 180, B: 255}
	for range 320 {
		angle := 2 * math.Pi * float64(random.roll())
		out := 4 + 26*float64(random.roll())
		// Any fainter and a star would go out whenever it is shared among four LEDs
		light := 0.03 + 0.06*random.roll()*random.roll()
		if milkyWayStarfieldIsDusty(angle, out) {
			continue
		}
		g.add(out*math.Cos(angle), out*math.Sin(angle), mixed(old, plain, float32(out/30)), light)
	}
}

// milkyWayStarfieldIsDusty reports whether a place is in the dark lane along the inner edge of a great arm.
func milkyWayStarfieldIsDusty(angle, out float64) bool {
	for index := range milkyWayStarfieldArms {
		arm := &milkyWayStarfieldArms[index]
		if !arm.hasDust {
			continue
		}
		for lane := 0.3; lane < 3; lane += 0.3 {
			if math.Cos(angle-arm.angleAt(out+lane)) > math.Cos(0.3/out) {
				return true
			}
		}
	}
	return false
}

// milkyWayStarfieldKnots is in how many places along an arm the stars are crowded closer, as they are where many
// were born together.
const milkyWayStarfieldKnots = 9

// crowdArm puts young stars along an arm: most of them close to its inner edge, which is sharp, and fewer and
// fewer outwards from there.
func (g *milkyWayStarfield) crowdArm(random *dice, arm *milkyWayStarfieldArm) {
	white, blue, rose := frame.Color{R: 200, G: 216, B: 255}, frame.Color{R: 40, G: 90, B: 255},
		frame.Color{R: 255, G: 70, B: 120}
	var knots [milkyWayStarfieldKnots]float32
	for index := range knots {
		knots[index] = random.roll()
	}
	// A place in the arm, and how bright a star is there: an arm fades towards its end
	place := func() (x, y float64, fade float32) {
		along := random.roll()
		if random.roll() < 0.4 {
			along = clampUnit(knots[int(random.roll()*milkyWayStarfieldKnots)] + 0.03*random.spread())
		}
		distance := arm.from + (arm.to-arm.from)*float64(along)
		angle := arm.angleAt(distance)
		outwards := float64(random.roll()*random.roll()) * arm.width * float64(0.5+0.7*along)
		out := min(distance+outwards, milkyWayStarfieldEdge)
		return out * math.Cos(angle), out * math.Sin(angle), arm.starlight * (1 - 0.8*along*along)
	}
	for range arm.crowd {
		x, y, fade := place()
		color := mixed(blue, white, random.roll()*random.roll())
		shine := random.roll()
		light := fade * (0.02 + 0.4*shine*shine*shine*shine*shine)
		if random.roll() < 0.03 {
			// The clouds that stars are being born in
			color, light = rose, fade*0.2
		}
		g.add(x, y, color, light)
	}
	for range arm.beacons {
		x, y, fade := place()
		star := milkyWayStarfieldStarAt(x, y, mixed(blue, white, 0.3+0.7*random.roll()),
			fade*(0.5+0.9*random.roll()))
		g.beacons = append(g.beacons, milkyWayStarfieldBeacon{star, 30 + int(50*random.roll()),
			int(wholeTurn * random.roll()), int(210 * random.roll())})
	}
}

func (g *milkyWayStarfield) add(x, y float64, color frame.Color, light float32) {
	g.stars = append(g.stars, milkyWayStarfieldStarAt(x, y, color, light))
}

// milkyWayStarfieldStarAt is a star so far from the centre, with so much of the light of a full LED.
func milkyWayStarfieldStarAt(x, y float64, color frame.Color, light float32) milkyWayStarfieldStar {
	lane := func(level uint8) uint64 {
		return uint64(light * float32(level) / 255 * milkyWayStarfieldLightUnit)
	}
	return milkyWayStarfieldStar{
		x: int32(math.Round(x * milkyWayStarfieldPlaceUnit)),
		y: int32(math.Round(y * milkyWayStarfieldPlaceUnit)),
		light: lane(color.R)<<(2*milkyWayStarfieldLaneBits) | lane(color.G)<<milkyWayStarfieldLaneBits |
			lane(color.B),
	}
}

func (g *milkyWayStarfield) draw(f *frame.Frame, step int) {
	sine, cosine := math.Sincos(2 * math.Pi * float64(step) / milkyWayStarfieldLoopSteps)
	turn := milkyWayStarfieldTurn{int32(math.Round(sine * milkyWayStarfieldTurnUnit)),
		int32(math.Round(cosine * milkyWayStarfieldTurnUnit))}

	var sky [frame.Width * frame.Height]uint64
	for index := range g.stars {
		star := &g.stars[index]
		x, y := turn.place(star)
		// Shared among the four LEDs round it, by how near each is
		at := uint(y>>8*frame.Width + x>>8)
		fx, fy := uint64(x&255), uint64(y&255)
		both := fx * fy >> 8
		sky[at%uint(len(sky))] += star.light * (256 - fx - fy + both)
		sky[(at+1)%uint(len(sky))] += star.light * (fx - both)
		sky[(at+frame.Width)%uint(len(sky))] += star.light * (fy - both)
		sky[(at+frame.Width+1)%uint(len(sky))] += star.light * both
	}
	for index := range g.beacons {
		g.beacons[index].shine(&sky, turn, step)
	}

	for index, light := range &sky {
		pixel := f.Pix[index*3 : index*3+3 : index*3+3]
		light >>= milkyWayStarfieldLaneShift
		pixel[0] = g.levels[light>>(2*milkyWayStarfieldLaneBits)&milkyWayStarfieldLightMask]
		pixel[1] = g.levels[light>>milkyWayStarfieldLaneBits&milkyWayStarfieldLightMask]
		pixel[2] = g.levels[light&milkyWayStarfieldLightMask]
	}
}

// milkyWayStarfieldTurn is how far the galaxy has turned.
type milkyWayStarfieldTurn struct{ sine, cosine int32 }

// place is where a star is on the panel, in parts of an LED of 1/256.
func (t milkyWayStarfieldTurn) place(star *milkyWayStarfieldStar) (x, y int32) {
	const centre = milkyWayStarfieldCentre * 256
	return centre + (star.x*t.cosine-star.y*t.sine)>>milkyWayStarfieldTurnShift,
		centre + (star.x*t.sine+star.y*t.cosine)>>milkyWayStarfieldTurnShift
}

// shine adds the beacon's light. It is shared among nine LEDs and not four: a bright star alone would be seen to
// blink each time it passed from one LED to the next.
func (b *milkyWayStarfieldBeacon) shine(sky *[frame.Width * frame.Height]uint64, turn milkyWayStarfieldTurn,
	step int) {
	x, y := turn.place(&b.milkyWayStarfieldStar)
	twinkle := 0.5 - 0.5*cosTurn(b.begins+step*b.times*wholeTurn/milkyWayStarfieldLoopSteps)
	level := 256 - float32(b.depth)*twinkle

	nearestX, nearestY := (x+128)>>8, (y+128)>>8
	across := milkyWayStarfieldShares(float32(x-nearestX<<8) / 256)
	down := milkyWayStarfieldShares(float32(y-nearestY<<8) / 256)
	for row, shareDown := range down {
		for column, shareAcross := range across {
			at := (int(nearestY)+row-1)*frame.Width + int(nearestX) + column - 1
			sky[at] += b.light * uint64(level*shareDown*shareAcross)
		}
	}
}

// milkyWayStarfieldShares is how a star's light falls on an LED and the two beside it, for a star that is up to
// half an LED off the middle one. Each share changes smoothly as the star moves, and together they are 1.
func milkyWayStarfieldShares(off float32) [3]float32 {
	before, after := 0.5-off, 0.5+off
	return [3]float32{before * before / 2, 0.75 - off*off, after * after / 2}
}

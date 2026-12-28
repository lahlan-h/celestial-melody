package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// milkyWayNebulaLoopSteps is four minutes, in which the galaxy turns once.
const milkyWayNebulaLoopSteps = 7200

const (
	milkyWayNebulaCenter = 31.5
	// milkyWayNebulaReach is where the last of the gas ends, in LEDs from the centre.
	milkyWayNebulaReach = 31.5

	// milkyWayNebulaFineness is how many dots of the painting there are to an LED each way.
	milkyWayNebulaFineness = 4
	milkyWayNebulaSide     = frame.Width * milkyWayNebulaFineness
	// milkyWayNebulaSoftness is how far the light of a point is spread, in LEDs. With less of it, something
	// small would blink as it passes from one LED to the next.
	milkyWayNebulaSoftness = 0.52

	// milkyWayNebulaAngles is how many places round a ring are kept: at the rim, more than two to an LED.
	milkyWayNebulaAngles = 512
	// milkyWayNebulaTurn is a whole turn in the units that the galaxy moves by, a part in 256 of the way from one
	// place on a ring to the next.
	milkyWayNebulaTurn = milkyWayNebulaAngles * 256
)

// milkyWayNebula is the galaxy in the false colours of a space telescope: a white-gold heart, and arms of rose
// hydrogen and teal veils that go to violet and deep blue at the rim.
//
// An LED always sees the same ring of the galaxy go by, so the rings are what is kept, already softened to the
// size of an LED. A frame then only has to look up where along its ring each LED is.
type milkyWayNebula struct {
	// rings holds each ring's places one after another, the first of them again at its end.
	rings []milkyWayNebulaLight
	leds  []milkyWayNebulaLED
	stars []twinkling
}

// milkyWayNebulaLED is an LED that the galaxy passes over.
type milkyWayNebulaLED struct {
	// at is where its colour is in the frame, and ring where its ring begins in the rings.
	at, ring int32
	// angle is where on the ring it is before the galaxy has turned, in parts of milkyWayNebulaTurn.
	angle int32
}

// milkyWayNebulaLight is a colour with 16 bits to each of its lights, so that all three are mixed at once.
type milkyWayNebulaLight uint64

// milkyWayNebulaGlow is light before it is fitted to what an LED can show: 1 is as bright as one goes.
type milkyWayNebulaGlow struct{ r, g, b float32 }

func (g *milkyWayNebulaGlow) add(c milkyWayNebulaGlow, level float32) {
	g.r += c.r * level
	g.g += c.g * level
	g.b += c.b * level
}

var (
	milkyWayNebulaHeart    = milkyWayNebulaGlow{1, 0.88, 0.62}
	milkyWayNebulaBulge    = milkyWayNebulaGlow{1, 0.47, 0.08}
	milkyWayNebulaHydrogen = milkyWayNebulaGlow{1, 0.07, 0.36}
	milkyWayNebulaVeil     = milkyWayNebulaGlow{0, 0.8, 0.8}
	milkyWayNebulaNewborn  = milkyWayNebulaGlow{1, 0.7, 0.85}
	// The gas of the arms, from the bar to the rim.
	milkyWayNebulaGas = []milkyWayNebulaGlow{{0.85, 0.12, 0.42}, {0.6, 0.08, 0.72}, {0.34, 0.1, 0.9},
		{0.08, 0.13, 0.85}}
)

const (
	// milkyWayNebulaBarEnd is how far out the bar goes and the arms begin.
	milkyWayNebulaBarEnd = 7.5
	// milkyWayNebulaPitch is how steeply the arms open, in radians. The real ones are wound a little tighter, but
	// then they would close up on so few LEDs.
	milkyWayNebulaPitch = 0.3
)

// milkyWayNebulaArm is an arm that follows a spiral outward against the turning, so that its end trails.
type milkyWayNebulaArm struct {
	// starts is the angle it has where the bar ends, in radians.
	starts float64
	// from and to are how far from the centre it runs, in LEDs.
	from, to float32
	level    float32
	// width is half of it at the middle of the disc, in LEDs.
	width float32
}

var milkyWayNebulaArms = []milkyWayNebulaArm{
	{starts: math.Pi, from: 6.5, to: 32, level: 1, width: 2.1},          // Scutum-Centaurus
	{starts: 0, from: 6.5, to: 32, level: 1, width: 2.1},                // Perseus
	{starts: math.Pi / 2, from: 11, to: 29, level: 0.6, width: 1.3},     // Sagittarius
	{starts: -math.Pi / 2, from: 11, to: 31, level: 0.6, width: 1.3},    // Norma and the Outer arm
	{starts: math.Pi / 4, from: 14.5, to: 19.5, level: 0.5, width: 0.9}, // the Orion Spur, where the sun is
}

func newMilkyWayNebula() forestBackground {
	made := &milkyWayNebula{}
	painting := milkyWayNebulaSoftened(milkyWayNebulaPainting())

	// LEDs equally far from the centre share a ring
	rings := map[int]int32{}
	for y := range frame.Height {
		for x := range frame.Width {
			// Twice the distance from the centre, which is between two LEDs, so that it is a whole number
			acrossTwice, upTwice := 2*x-(frame.Width-1), (frame.Height-1)-2*y
			distance := acrossTwice*acrossTwice + upTwice*upTwice
			away := math.Sqrt(float64(distance)) / 2
			if away > milkyWayNebulaReach {
				continue
			}
			ring, known := rings[distance]
			if !known {
				ring = int32(len(made.rings))
				rings[distance] = ring
				made.rings = append(made.rings, milkyWayNebulaRing(painting, away)...)
			}
			angle := math.Atan2(float64(upTwice), float64(acrossTwice)) / (2 * math.Pi) * milkyWayNebulaTurn
			made.leds = append(made.leds, milkyWayNebulaLED{at: int32((y*frame.Width + x) * 3), ring: ring,
				angle: int32(math.Round(angle)) & (milkyWayNebulaTurn - 1)})
		}
	}
	made.stars = milkyWayNebulaStars()
	return made
}

// milkyWayNebulaStars are the few far stars in the corners, which the galaxy never reaches. They stand still, so
// that it is seen to turn.
func milkyWayNebulaStars() []twinkling {
	const count, clearOfTheGas = 13, 2.5
	random := dice(977)
	var stars []twinkling
	for len(stars) < count {
		x, y := int(random.roll()*frame.Width), int(random.roll()*frame.Height)
		if math.Hypot(float64(x)-milkyWayNebulaCenter, float64(y)-milkyWayNebulaCenter) <
			milkyWayNebulaReach+clearOfTheGas {
			continue
		}
		stars = append(stars, twinkling{x: x, y: y, level: 60 + int(110*random.roll()*random.roll()),
			times: 20 + int(random.roll()*30), begins: int(random.roll() * wholeTurn)})
	}
	return stars
}

func (g *milkyWayNebula) draw(f *frame.Frame, step int) {
	const lights = 0x00ff_00ff_00ff

	f.Clear()
	// Seen from the galaxy's north it turns clockwise, so an LED looks ever further anticlockwise
	turned := int32(step * milkyWayNebulaTurn / milkyWayNebulaLoopSteps)
	for index := range g.leds {
		led := &g.leds[index]
		angle := (led.angle + turned) & (milkyWayNebulaTurn - 1)
		place, share := led.ring+angle>>8, milkyWayNebulaLight(angle&255)
		between := g.rings[place : place+2 : place+2]
		light := (between[0]*(256-share) + between[1]*share) >> 8 & lights
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0], pixel[1], pixel[2] = uint8(light>>32), uint8(light>>16), uint8(light)
	}
	drawTwinkling(f, g.stars, moonlitMoment{step, milkyWayNebulaLoopSteps})
}

// milkyWayNebulaRing is what is at every angle at a distance from the centre, anticlockwise from the right.
func milkyWayNebulaRing(painting []milkyWayNebulaGlow, away float64) []milkyWayNebulaLight {
	ring := make([]milkyWayNebulaLight, milkyWayNebulaAngles+1)
	for index := range ring {
		up, across := math.Sincos(2 * math.Pi * float64(index) / milkyWayNebulaAngles)
		// The middle of the painting is between its dots, as that of the panel is between its LEDs
		x := float32(milkyWayNebulaSide-1)/2 + float32(away*across*milkyWayNebulaFineness)
		y := float32(milkyWayNebulaSide-1)/2 - float32(away*up*milkyWayNebulaFineness)
		left, top := min(int(x), milkyWayNebulaSide-2), min(int(y), milkyWayNebulaSide-2)
		fx, fy := x-float32(left), y-float32(top)

		var seen milkyWayNebulaGlow
		at := top*milkyWayNebulaSide + left
		seen.add(painting[at], (1-fx)*(1-fy))
		seen.add(painting[at+1], fx*(1-fy))
		seen.add(painting[at+milkyWayNebulaSide], (1-fx)*fy)
		seen.add(painting[at+milkyWayNebulaSide+1], fx*fy)
		ring[index] = seen.shown()
	}
	return ring
}

// shown is the light as an LED shows it. What would be too faint to be steady goes out, and does so gradually, so
// that no LED snaps on or off as an arm comes by.
func (g milkyWayNebulaGlow) shown() milkyWayNebulaLight {
	light := func(level float32) milkyWayNebulaLight {
		level *= 255
		return milkyWayNebulaLight(min(level*ease((level-faintest*0.8)/(faintest*0.6)), 255))
	}
	return light(g.r)<<32 | light(g.g)<<16 | light(g.b)
}

// milkyWayNebulaSoftened spreads the light of every dot over its neighbours, first along the rows and then along
// the columns.
func milkyWayNebulaSoftened(painting []milkyWayNebulaGlow) []milkyWayNebulaGlow {
	// Further off than this, in dots, next to nothing arrives
	const reach = 7
	var weights [2*reach + 1]float32
	sum := float32(0)
	for index := range weights {
		away := float64(index-reach) / (milkyWayNebulaSoftness * milkyWayNebulaFineness)
		weights[index] = float32(math.Exp(-away * away / 2))
		sum += weights[index]
	}
	for _, apart := range [...]int{1, milkyWayNebulaSide} {
		softened := make([]milkyWayNebulaGlow, len(painting))
		for at := range painting {
			for index, weight := range weights {
				// What would come from over the edge is black, as everything there is
				if from := at + (index-reach)*apart; from >= 0 && from < len(painting) {
					softened[at].add(painting[from], weight/sum)
				}
			}
		}
		painting = softened
	}
	return painting
}

// milkyWayNebulaPainting is the galaxy before it has turned, finer than the panel can show it.
func milkyWayNebulaPainting() []milkyWayNebulaGlow {
	painting := make([]milkyWayNebulaGlow, milkyWayNebulaSide*milkyWayNebulaSide)
	for row := range milkyWayNebulaSide {
		for column := range milkyWayNebulaSide {
			across := (float32(column) - float32(milkyWayNebulaSide-1)/2) / milkyWayNebulaFineness
			up := (float32(milkyWayNebulaSide-1)/2 - float32(row)) / milkyWayNebulaFineness
			painting[row*milkyWayNebulaSide+column] = milkyWayNebulaAt(across, up)
		}
	}
	return painting
}

// milkyWayNebulaAt is the light of the galaxy at a place, in LEDs from the centre.
func milkyWayNebulaAt(across, up float32) milkyWayNebulaGlow {
	var light milkyWayNebulaGlow
	bell := func(value, width float32) float32 {
		return float32(math.Exp(float64(-value * value / (2 * width * width))))
	}

	away := float32(math.Hypot(float64(across), float64(up)))
	light.add(milkyWayNebulaHeart, 1.5*bell(away, 2.3))
	light.add(milkyWayNebulaBulge, 0.5*bell(away, 3.6))
	light.add(milkyWayNebulaBulge, 1.05*bell(up, 1.2)*(1-ease((max(across, -across)-6)/3.5)))

	// The gas is stirred: what is at a place comes from a little way off, more so far from the centre
	stirred := 3.4 * ease(away/16)
	x := across + stirred*(milkyWayNebulaTurbulence(across+90, up+90, 5, 31)-0.5)
	y := up + stirred*(milkyWayNebulaTurbulence(across+90, up+90, 5, 57)-0.5)
	distance := max(math.Hypot(float64(x), float64(y)), 1)
	wound := math.Atan2(float64(y), float64(x)) -
		math.Log(distance/milkyWayNebulaBarEnd)/math.Tan(milkyWayNebulaPitch)
	reach := float32(distance)

	// Long thin wisps, which lie along the arms
	const wispsRound = 46
	turns := wound / (2 * math.Pi)
	wisps := mistNoise(float32(turns-math.Floor(turns))*wispsRound, float32(math.Log(distance))*5, wispsRound, 71)
	clouds := milkyWayNebulaTurbulence(x+90, y+90, 3.2, 83)
	veils := milkyWayNebulaTurbulence(x+90, y+90, 4.6, 97)

	for _, arm := range milkyWayNebulaArms {
		// How far outside the middle of the arm this is, in LEDs
		aside := -float32(math.Remainder(wound-arm.starts, 2*math.Pi) * distance * math.Sin(milkyWayNebulaPitch))
		width := arm.width * (0.65 + reach/45)
		level := arm.level * ease((reach-arm.from)/2.5) * (1 - ease((reach-arm.to+7)/7))
		if level == 0 {
			continue
		}
		// The dust lies along the inner edge, which it cuts off sharply. The outer one is ragged.
		body := bell(aside, width)
		if aside < 0 {
			body = bell(aside, width*0.6)
		}
		body *= level * (0.4 + 0.9*wisps)

		// Hydrogen glows where the gas is thick, in the middle of the arm, and the veils hang outside it. Where the
		// two meet the hydrogen covers the veil, for together they would be white, as a veil would be on the bar.
		hydrogen := bell(aside, width*0.6) * ease((clouds-0.43)/0.24)
		veil := bell(aside-width*0.7, width*0.8) * ease((veils-0.4)/0.25) * (1 - hydrogen) * (0.55 + 0.6*wisps)
		gas := milkyWayNebulaGasAt((reach - milkyWayNebulaBarEnd) / (27 - milkyWayNebulaBarEnd))
		light.add(gas, 0.85*body*(1-0.6*hydrogen)*(1-0.85*veil))
		light.add(milkyWayNebulaVeil, 1.15*level*veil*ease((reach-milkyWayNebulaBarEnd-1)/4))
		light.add(milkyWayNebulaHydrogen, 0.95*level*hydrogen*(0.6+0.5*wisps))
		light.add(milkyWayNebulaNewborn, 0.5*level*hydrogen*ease((clouds-0.66)/0.1))
	}
	return light
}

// milkyWayNebulaTurbulence is a field from 0 to 1 of billows that size across, with smaller ones on them.
func milkyWayNebulaTurbulence(x, y, size float32, seed int) float32 {
	return 0.6*mistNoise(x/size, y/size, 0, seed) + 0.28*mistNoise(x*2.1/size, y*2.1/size, 0, seed+1) +
		0.12*mistNoise(x*4.3/size, y*4.3/size, 0, seed+2)
}

// milkyWayNebulaGasAt is the colour of the gas a share of the way from the bar to the rim, from 0 to 1.
func milkyWayNebulaGasAt(share float32) milkyWayNebulaGlow {
	along := clampUnit(share) * float32(len(milkyWayNebulaGas)-1)
	from := min(int(along), len(milkyWayNebulaGas)-2)
	var gas milkyWayNebulaGlow
	gas.add(milkyWayNebulaGas[from], 1-(along-float32(from)))
	gas.add(milkyWayNebulaGas[from+1], along-float32(from))
	return gas
}

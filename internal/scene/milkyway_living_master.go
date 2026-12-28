package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayLivingFineness is how many points of the master there are to an LED, each way.
	milkyWayLivingFineness   = 4
	milkyWayLivingMasterSide = 2*(milkyWayLivingRim+1)*milkyWayLivingFineness + 1
)

// milkyWayLivingLight is light before it is put on an LED: red, green and blue, 255 being all an LED has.
type milkyWayLivingLight [3]float64

func (l *milkyWayLivingLight) add(c milkyWayLivingLight, level float64) {
	for channel := range l {
		l[channel] += c[channel] * level
	}
}

// milkyWayLivingMaster is the galaxy before it has turned, finer than the panel. Every turned picture is made
// from it, so that none is a copy of a copy.
type milkyWayLivingMaster [milkyWayLivingMasterSide][milkyWayLivingMasterSide]milkyWayLivingLight

func paintMilkyWayLivingMaster(random *dice) *milkyWayLivingMaster {
	master := &milkyWayLivingMaster{}
	for row := range master {
		for column := range master[row] {
			master[row][column] = milkyWayLivingLightAt(fromMilkyWayLivingMaster(column), fromMilkyWayLivingMaster(row))
		}
	}

	// Knots of stars and of glowing gas, which make the arms look like stars rather than paint
	white, rose := milkyWayLivingLight{190, 210, 255}, milkyWayLivingLight{255, 70, 130}
	for _, arm := range milkyWayLivingArms {
		// None at the very end, where it would stand alone
		first, last := max(arm.begins, milkyWayLivingBarReach+1), arm.ends-4
		for index := range int(2 * (last - first)) {
			place := arm.placeAt(first + (last-first)*float64(random.roll()))
			place.distance += 1.5 * arm.width * float64(random.spread())
			color, level := white, 0.08+0.42*float64(random.roll()*random.roll())
			if index%4 == 0 {
				color = rose
			}
			master.addKnot(place, color, level*(0.4+0.6*arm.level))
		}
	}
	return master
}

// fromMilkyWayLivingMaster is how many LEDs from the galaxy's middle a row or column of the master is.
func fromMilkyWayLivingMaster(index int) float64 {
	return float64(index)/milkyWayLivingFineness - (milkyWayLivingRim + 1)
}

// addKnot adds a small round light.
func (m *milkyWayLivingMaster) addKnot(place milkyWayLivingPlace, color milkyWayLivingLight, level float64) {
	const spread = 0.7
	sine, cosine := math.Sincos(place.angle)
	for row := range m {
		for column := range m[row] {
			outX := fromMilkyWayLivingMaster(column) - place.distance*cosine
			outY := fromMilkyWayLivingMaster(row) - place.distance*sine
			if away := outX*outX + outY*outY; away < 9*spread*spread {
				m[row][column].add(color, level*math.Exp(-away/(2*spread*spread)))
			}
		}
	}
}

// milkyWayLivingLightAt is the light of the galaxy's smooth parts, at some LEDs from its middle.
func milkyWayLivingLightAt(x, y float64) milkyWayLivingLight {
	// The logarithm of nothing is not a number
	distance, angle := max(math.Hypot(x, y), 0.1), math.Atan2(y, x)
	var light milkyWayLivingLight
	light.add(milkyWayLivingLight{120, 100, 120}, math.Exp(-distance/6.5))

	dust := 1.0
	for _, arm := range milkyWayLivingArms {
		// How far outwards of the arm's crest this is, square to the arm
		behind := math.Remainder(angle+milkyWayLivingWinding(distance)-arm.angle, 2*math.Pi)
		outwards := behind * distance * math.Sin(milkyWayLivingPitch)
		seen := smoothMilkyWayLiving(arm.begins, arm.begins+2, distance) *
			(1 - smoothMilkyWayLiving(max(arm.ends-6, (arm.begins+arm.ends)/2), arm.ends, distance))

		width := arm.width
		if outwards < 0 {
			// Stars pile up on the inner edge and trail away from the outer one
			width *= 0.65
		}
		// An arm is patchy along its length, and fainter further out
		patchy := 1 + 0.2*math.Sin(1.1*distance+5*arm.angle) + 0.14*math.Sin(2.3*distance+3*arm.angle)
		crest := 0.68 * arm.level * seen * patchy * (1.15 - distance/60)
		light.add(arm.color, crest*math.Exp(-outwards*outwards/(2*width*width)))
		if outwards > 0 {
			light.add(arm.color, 0.22*crest*math.Exp(-outwards/(2.2*arm.width)))
		} else {
			light.add(arm.color, 0.22*crest*math.Exp(outwards/(0.5*arm.width)))
		}
		lane := outwards + 1.5*arm.width
		dust *= 1 - 0.8*arm.level*seen*math.Exp(-lane*lane/(2*0.5*0.5))
	}
	for channel := range light {
		light[channel] *= dust
	}

	light.add(milkyWayLivingLight{255, 172, 78}, 0.85*math.Exp(-math.Pow(x/7.2, 4)-y*y/(2*1.35*1.35)))
	light.add(milkyWayLivingLight{255, 196, 110}, 0.95*math.Exp(-distance*distance/(2*2.5*2.5)))
	return light
}

// smoothMilkyWayLiving goes from 0 to 1 as the value goes from one to the other.
func smoothMilkyWayLiving(from, to, value float64) float64 {
	return float64(ease(float32((value - from) / (to - from))))
}

// paintTurned paints the galaxy turned clockwise by some radians, on black.
func (m *milkyWayLivingMaster) paintTurned(f *frame.Frame, turned float64) {
	sine, cosine := math.Sincos(turned)
	for y := range frame.Height {
		for x := range frame.Width {
			outX, outY := float64(x)-milkyWayLivingMiddle, float64(y)-milkyWayLivingMiddle
			if outX*outX+outY*outY > milkyWayLivingRim*milkyWayLivingRim {
				continue
			}
			f.Set(x, y, m.at(outX*cosine+outY*sine, outY*cosine-outX*sine).onLED())
		}
	}
}

// at is the light at some LEDs from the middle, shared among the four points of the master round it.
func (m *milkyWayLivingMaster) at(x, y float64) milkyWayLivingLight {
	column, fx := math.Modf((x + milkyWayLivingRim + 1) * milkyWayLivingFineness)
	row, fy := math.Modf((y + milkyWayLivingRim + 1) * milkyWayLivingFineness)
	upper, lower := &m[int(row)], &m[int(row)+1]
	var light milkyWayLivingLight
	light.add(upper[int(column)], (1-fx)*(1-fy))
	light.add(upper[int(column)+1], fx*(1-fy))
	light.add(lower[int(column)], (1-fx)*fy)
	light.add(lower[int(column)+1], fx*fy)
	return light
}

// onLED is the light as an LED gives it. What an LED shows badly is let down to black, gradually, so that
// nothing blinks out as it turns.
func (l milkyWayLivingLight) onLED() frame.Color {
	brightest := max(l[0], l[1], l[2])
	kept := smoothMilkyWayLiving(faintest, 3*faintest, brightest)
	return frame.Color{R: saturate(int(l[0]*kept + 0.5)), G: saturate(int(l[1]*kept + 0.5)),
		B: saturate(int(l[2]*kept + 0.5))}
}

// paintMilkyWayLivingCompanions paints the two Magellanic Clouds, small smudges off the rim. They stand still,
// for they take many turns of the galaxy to go round it.
func paintMilkyWayLivingCompanions(f *frame.Frame) {
	blue, rose := frame.Color{R: 130, G: 150, B: 230}, frame.Color{R: 255, G: 150, B: 170}
	// The Large one is a short bar with a bright nursery of stars at one end
	glowMilkyWayLivingSpot(f, 4.6, 55.8, 3.6, blue, 95)
	glowMilkyWayLivingSpot(f, 6.8, 54.2, 3.8, blue, 95)
	glowMilkyWayLivingSpot(f, 8, 53, 1.8, rose, 80)
	glowMilkyWayLivingSpot(f, 12.4, 60.6, 2.7, blue, 85)
	glowMilkyWayLivingSpot(f, 13.4, 59.8, 2.2, blue, 60)
}

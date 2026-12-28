package scene

import "math"

// Places in the galaxy are in LEDs from its centre, to the right and up, as it lies when the loop begins, with
// its bar level.
const (
	milkyWayObservatoryBarReach = 8.5
	// milkyWayObservatoryPitch is how steeply an arm leaves the circle round the centre, as the logarithm of the
	// distance gained in a radian. The real arms are wound tighter, and would run together on so few LEDs.
	milkyWayObservatoryPitch = 0.25
)

// milkyWayObservatoryContrast is the power that light is raised to the inverse of on its way to a level. An LED's
// own curve is nearer 2.2; less than that deepens the dark between the arms, as printing a photograph does.
const milkyWayObservatoryContrast = 1.7

// milkyWayObservatoryLight is red, green and blue as light adds up, not as levels: 1 is a full LED.
type milkyWayObservatoryLight [3]float64

func (l *milkyWayObservatoryLight) add(color milkyWayObservatoryLight, amount float64) {
	for channel := range l {
		l[channel] += color[channel] * amount
	}
}

// developed is the light as the levels of a frame, in the lanes that milkyWayObservatory.rings has.
func (l milkyWayObservatoryLight) developed() uint64 {
	// Light under the faintest that an LED shows well is let go, and what is over it rises quickly out of black
	const blackBelow, wholeFrom = 0.09, 0.19
	brightest := max(l[0], l[1], l[2])
	if brightest == 0 {
		return 0
	}
	// The shoulder of a film's curve keeps the colour of what is too bright for an LED
	shown := math.Pow(1-math.Exp(-brightest), 1/milkyWayObservatoryContrast)
	shown *= float64(ease(float32((shown - blackBelow) / (wholeFrom - blackBelow))))
	var lanes uint64
	for channel := range l {
		level := shown * math.Pow(l[channel]/brightest, 1/2.2) * 255
		lanes |= uint64(level*(1<<milkyWayObservatoryFineness)) << (channel * milkyWayObservatoryLane)
	}
	return lanes
}

var (
	milkyWayObservatoryCream = milkyWayObservatoryLight{1, 0.92, 0.74}
	milkyWayObservatoryGold  = milkyWayObservatoryLight{1, 0.64, 0.27}
	milkyWayObservatoryAmber = milkyWayObservatoryLight{1, 0.78, 0.48}
	milkyWayObservatoryBlue  = milkyWayObservatoryLight{0.12, 0.36, 1}
	milkyWayObservatoryWhite = milkyWayObservatoryLight{0.60, 0.80, 1}
	milkyWayObservatoryRose  = milkyWayObservatoryLight{1, 0.14, 0.32}
	// milkyWayObservatoryDust is how much of each colour dust takes away: most of the blue, so that what shines
	// through is brown.
	milkyWayObservatoryDust = milkyWayObservatoryLight{0.75, 1.05, 1.45}
)

// milkyWayObservatoryArm is a spiral of stars.
type milkyWayObservatoryArm struct {
	// leaves is the angle at which the arm would leave the end of the bar.
	leaves float64
	// from and to are how far from the centre it begins and ends.
	from, to float64
	// width is that of its light at the bar; it widens outward.
	width, light float64
	// knots is how many places there are in it where stars are being born.
	knots int
}

// The arms in the order that a traveller from the centre through the sun would cross them.
var milkyWayObservatoryArms = []milkyWayObservatoryArm{
	{leaves: math.Pi, from: 7.5, to: 31, width: 1.0, light: 0.4, knots: 15},        // Scutum-Centaurus
	{leaves: math.Pi / 2, from: 10.5, to: 28, width: 0.7, light: 0.22, knots: 7},   // Sagittarius
	{leaves: 0.27 * math.Pi, from: 16, to: 21.5, width: 0.6, light: 0.2, knots: 2}, // the Orion Spur
	{leaves: 0, from: 7.5, to: 31, width: 1.0, light: 0.4, knots: 15},              // Perseus
	{leaves: 1.5 * math.Pi, from: 10.5, to: 29, width: 0.7, light: 0.22, knots: 7}, // Norma and the Outer Arm
}

// reachAt is how far from the centre the arm is at an angle, on the winding nearest to a reach.
func (a *milkyWayObservatoryArm) reachAt(angle, near float64) float64 {
	sought := math.Log(near/milkyWayObservatoryBarReach) / milkyWayObservatoryPitch
	windings := math.Round((sought - (angle - a.leaves)) / (2 * math.Pi))
	return milkyWayObservatoryBarReach * math.Exp((angle-a.leaves+2*math.Pi*windings)*milkyWayObservatoryPitch)
}

// angleAt is the angle of the arm at a reach. It grows outward, against the way the galaxy turns.
func (a *milkyWayObservatoryArm) angleAt(reach float64) float64 {
	return a.leaves + math.Log(reach/milkyWayObservatoryBarReach)/milkyWayObservatoryPitch
}

// widthAt is how wide the arm is at a reach.
func (a *milkyWayObservatoryArm) widthAt(reach float64) float64 { return a.width * (0.55 + reach/36) }

// milkyWayObservatoryThinning is how much of an arm's light is left at a reach: a galaxy's stars thin out from
// its centre, which is what gives a photograph of one its depth. The real one fades faster, and would leave the
// outer arms to LEDs too faint to show.
func milkyWayObservatoryThinning(reach float64) float64 {
	return min(1.3, math.Exp(-(reach-10)/13))
}

// presenceAt fades the arm in and out at its two ends.
func (a *milkyWayObservatoryArm) presenceAt(reach float64) float64 {
	return milkyWayObservatoryRise(reach, a.from-1, a.from+1.5) *
		(1 - milkyWayObservatoryRise(reach, a.to-9*(a.to-a.from)/24, a.to))
}

// milkyWayObservatoryRise goes smoothly from 0 at one value to 1 at another.
func milkyWayObservatoryRise(value, from, to float64) float64 {
	return float64(ease(float32((value - from) / (to - from))))
}

// milkyWayObservatoryBell is 1 in the middle and falls off softly to both sides.
func milkyWayObservatoryBell(away, width float64) float64 {
	return math.Exp(-away * away / (2 * width * width))
}

// milkyWayObservatoryMottle is uneven ground to vary light and dust by.
type milkyWayObservatoryMottle [64][64]float64

func newMilkyWayObservatoryMottle(random *dice) *milkyWayObservatoryMottle {
	made := &milkyWayObservatoryMottle{}
	for row := range made {
		for column := range made[row] {
			made[row][column] = float64(random.roll())
		}
	}
	return made
}

// at is from 0 to 1, in patches as large as the grain and in others half and a quarter as large.
func (m *milkyWayObservatoryMottle) at(right, up, grain float64) float64 {
	sum := 0.0
	for _, weight := range [...]float64{0.5, 0.3, 0.2} {
		// Moving over by many patches keeps every place on the positive side of the lattice
		x, y := right/grain+256, up/grain+256
		left, below := math.Floor(x), math.Floor(y)
		acrossShare, upShare := milkyWayObservatoryRise(x, left, left+1), milkyWayObservatoryRise(y, below, below+1)
		column, row := int(left), int(below)
		corner := func(across, over int) float64 { return m[(row+over)&63][(column+across)&63] }
		sum += weight * ((corner(0, 0)*(1-acrossShare)+corner(1, 0)*acrossShare)*(1-upShare) +
			(corner(0, 1)*(1-acrossShare)+corner(1, 1)*acrossShare)*upShare)
		grain /= 2
	}
	return sum
}

// milkyWayObservatoryPlate is the light of the whole galaxy, row by row from the bottom.
type milkyWayObservatoryPlate [milkyWayObservatoryPlateSide][milkyWayObservatoryPlateSide]milkyWayObservatoryLight

const milkyWayObservatoryPlateMiddle = (milkyWayObservatoryPlateSide - 1) / 2.0

// exposeMilkyWayObservatory paints the galaxy and softens it to what one LED can tell apart.
func exposeMilkyWayObservatory() *milkyWayObservatoryPlate {
	random := dice(7331)
	plate, mottle := &milkyWayObservatoryPlate{}, newMilkyWayObservatoryMottle(&random)
	plate.scatterStars(&random)
	for row := range plate {
		for column := range plate[row] {
			right := (float64(column) - milkyWayObservatoryPlateMiddle) / milkyWayObservatoryDotsPerLED
			up := (float64(row) - milkyWayObservatoryPlateMiddle) / milkyWayObservatoryDotsPerLED
			light := &plate[row][column]
			dust := addMilkyWayObservatoryGlow(light, mottle, right, up)
			for channel := range light {
				light[channel] *= math.Exp(-dust * milkyWayObservatoryDust[channel])
			}
		}
	}
	return plate.softened()
}

// addMilkyWayObservatoryGlow adds the light of the stars too many to tell apart, and returns how thick the dust
// is in front of them.
func addMilkyWayObservatoryGlow(light *milkyWayObservatoryLight, mottle *milkyWayObservatoryMottle,
	right, up float64) (dust float64) {
	reach, angle := math.Hypot(right, up), math.Atan2(up, right)

	bulge := math.Hypot(right*0.8, up)
	light.add(milkyWayObservatoryCream, 6*math.Exp(-bulge/1.0))
	light.add(milkyWayObservatoryAmber, 0.7*math.Exp(-bulge/2.2))
	bar := math.Pow(math.Pow(math.Abs(right)/milkyWayObservatoryBarReach, 3)+math.Pow(math.Abs(up)/1.35, 3), 1.0/3)
	light.add(milkyWayObservatoryGold, 0.9*math.Exp(-bar*bar*1.1))
	// The old stars of the disc, which are crowded towards the centre and thin out quickly
	light.add(milkyWayObservatoryAmber, 0.07*math.Exp(-reach/6))
	light.add(milkyWayObservatoryLight{0.6, 0.7, 1}, 0.012*math.Exp(-reach/12))

	// The two lanes of the bar run along the sides that lead as it turns
	lane := up + math.Copysign(1.25, right) - 0.06*right
	dust = 1.1 * milkyWayObservatoryBell(lane, 0.42) *
		milkyWayObservatoryRise(math.Abs(right), 1.2, 2.6) * (1 - milkyWayObservatoryRise(math.Abs(right), 7, 9))

	if reach < 3 {
		return dust
	}
	patches, clumps := mottle.at(right, up, 5), mottle.at(right+90, up-40, 2.4)
	for index := range milkyWayObservatoryArms {
		arm := &milkyWayObservatoryArms[index]
		presence, width := arm.presenceAt(reach), arm.widthAt(reach)
		if presence == 0 {
			continue
		}
		// Uneven dust and light make the arm wander from a true spiral
		outward := reach - arm.reachAt(angle, reach) + (patches-0.5)*1.6*width
		side := width
		if outward > 0 {
			// The inner edge is sharp, and the outer one dissolves
			side = 1.35 * width
		}
		body := milkyWayObservatoryBell(outward, side) * presence * arm.light * milkyWayObservatoryThinning(reach)
		mottled := 0.06 + 5.5*clumps*clumps*clumps
		light.add(milkyWayObservatoryBlue, body*mottled)
		light.add(milkyWayObservatoryWhite, 1.4*body*mottled*milkyWayObservatoryBell(outward, 0.45*width))
		light.add(milkyWayObservatoryGold, 0.5*body*(1-milkyWayObservatoryRise(reach, 6, 13)))
		dust += 3.2 * presence * math.Sqrt(arm.light) * patches *
			milkyWayObservatoryBell(outward+1.55*width, 0.42*width)
	}
	return dust
}

// scatterStars exposes the stars and the clusters bright enough to be told from the glow, and the knots.
func (p *milkyWayObservatoryPlate) scatterStars(random *dice) {
	const clustersPerArm, strays = 900, 170
	// The stars that belong to no arm lie anywhere in the disc, crowded towards the centre as its old stars are
	for range strays {
		reach := min(22, 4-7*math.Log(1-0.97*float64(random.roll())))
		sine, cosine := math.Sincos(2 * math.Pi * float64(random.roll()))
		color := milkyWayObservatoryAmber
		if reach > 9+6*float64(random.roll()) {
			color = milkyWayObservatoryWhite
		}
		p.expose(reach*cosine, reach*sine, color, 1.5+3.5*math.Pow(float64(random.roll()), 3))
	}
	for index := range milkyWayObservatoryArms {
		arm := &milkyWayObservatoryArms[index]
		place := func(spreadOut float64) (right, up, reach float64) {
			reach = arm.from + float64(random.roll())*(arm.to-arm.from)
			sine, cosine := math.Sincos(arm.angleAt(reach))
			out := reach + float64(random.spread())*spreadOut*arm.widthAt(reach)
			return out * cosine, out * sine, reach
		}
		for range int(clustersPerArm * arm.light / 0.4 * (arm.to - arm.from) / 25) {
			right, up, reach := place(1.9)
			brightness := math.Pow(float64(random.roll()), 6)
			color := milkyWayObservatoryBlue
			if random.roll() < 0.35 {
				color = milkyWayObservatoryWhite
			}
			p.expose(right, up, color, 11*brightness*arm.presenceAt(reach)*math.Sqrt(milkyWayObservatoryThinning(reach)))
		}
		// A few clusters of young stars in each arm outshine everything round them
		for range int(60 * arm.light * (arm.to - arm.from) / 25) {
			right, up, reach := place(0.5)
			p.expose(right, up, milkyWayObservatoryWhite, (7+9*float64(random.roll()))*arm.presenceAt(reach)*
				math.Sqrt(milkyWayObservatoryThinning(reach)))
		}
		for range arm.knots {
			right, up, reach := place(0.9)
			p.expose(right, up, milkyWayObservatoryRose, (6+7*float64(random.roll()))*arm.presenceAt(reach))
		}
	}
}

// expose adds the light of one star to the dot it falls on.
func (p *milkyWayObservatoryPlate) expose(right, up float64, color milkyWayObservatoryLight, amount float64) {
	column := int(math.Round(right*milkyWayObservatoryDotsPerLED + milkyWayObservatoryPlateMiddle))
	row := int(math.Round(up*milkyWayObservatoryDotsPerLED + milkyWayObservatoryPlateMiddle))
	if uint(column) < milkyWayObservatoryPlateSide && uint(row) < milkyWayObservatoryPlateSide {
		p[row][column].add(color, amount)
	}
}

// softened spreads every dot over about an LED. A star then hands its light on from one LED to the next as it
// passes, and never blinks between them.
func (p *milkyWayObservatoryPlate) softened() *milkyWayObservatoryPlate {
	const width, reach = 0.5 * milkyWayObservatoryDotsPerLED, 2 * milkyWayObservatoryDotsPerLED
	var weights [2*reach + 1]float64
	sum := 0.0
	for index := range weights {
		weights[index] = milkyWayObservatoryBell(float64(index-reach), width)
		sum += weights[index]
	}
	along := func(from *milkyWayObservatoryPlate, columnStep, rowStep int) *milkyWayObservatoryPlate {
		to := &milkyWayObservatoryPlate{}
		for row := range to {
			for column := range to[row] {
				for index, weight := range weights {
					nearRow, nearColumn := row+(index-reach)*rowStep, column+(index-reach)*columnStep
					if uint(nearRow) < milkyWayObservatoryPlateSide && uint(nearColumn) < milkyWayObservatoryPlateSide {
						to[row][column].add(from[nearRow][nearColumn], weight/sum)
					}
				}
			}
		}
		return to
	}
	return along(along(p, 1, 0), 0, 1)
}

// at is the light at a place between the dots, shared from the four round it.
func (p *milkyWayObservatoryPlate) at(right, up float64) milkyWayObservatoryLight {
	x := right*milkyWayObservatoryDotsPerLED + milkyWayObservatoryPlateMiddle
	y := up*milkyWayObservatoryDotsPerLED + milkyWayObservatoryPlateMiddle
	column, row := int(x), int(y)
	acrossShare, upShare := x-float64(column), y-float64(row)
	var light milkyWayObservatoryLight
	light.add(p[row][column], (1-acrossShare)*(1-upShare))
	light.add(p[row][column+1], acrossShare*(1-upShare))
	light.add(p[row+1][column], (1-acrossShare)*upShare)
	light.add(p[row+1][column+1], acrossShare*upShare)
	return light
}

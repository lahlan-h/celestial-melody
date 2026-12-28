package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// milkyWayAtlasLoopSteps is one turn of the galaxy: four minutes.
const milkyWayAtlasLoopSteps = 7200

const (
	// The galaxy turns about the middle of the panel, which is between LEDs.
	milkyWayAtlasCentre = (frame.Width - 1) / 2.0
	// milkyWayAtlasReach is how far from the centre the plate is looked up, in LEDs: past the end of every arm.
	milkyWayAtlasReach = 32

	// The plate is the galaxy as it stands before it is turned, with this many texels to an LED.
	milkyWayAtlasTexels = 3
	// milkyWayAtlasPlateSize leaves room for the texels beside the furthest that is looked up.
	milkyWayAtlasPlateSize = 2 * (milkyWayAtlasReach + 1) * milkyWayAtlasTexels
	// The bands are cut this much finer than a texel, so that their edges have no steps in them.
	milkyWayAtlasCutsPerTexel = 2
	// milkyWayAtlasBlend is the spread, in LEDs, of the blend where two bands meet. Any less and an edge is seen
	// to climb from one row of LEDs to the next; any more and the bands are no longer flat.
	milkyWayAtlasBlend = 0.42

	// A place on the plate is counted in parts of 65536 of a texel, and the share a texel has in an LED in
	// parts of 64 each way.
	milkyWayAtlasPlaceBits = 16
	milkyWayAtlasShareBits = 6
)

// The inks of the plate. Every LED is one of these, or on the narrow edge between two.
var (
	milkyWayAtlasBlack  = frame.Color{}
	milkyWayAtlasIndigo = frame.Color{R: 20, G: 14, B: 58}
	milkyWayAtlasDeep   = frame.Color{R: 14, G: 46, B: 150}
	milkyWayAtlasBlue   = frame.Color{R: 36, G: 112, B: 226}
	milkyWayAtlasPale   = frame.Color{R: 150, G: 206, B: 250}
	milkyWayAtlasAmber  = frame.Color{R: 206, G: 92, B: 14}
	milkyWayAtlasGold   = frame.Color{R: 255, G: 186, B: 50}
	milkyWayAtlasCream  = frame.Color{R: 255, G: 240, B: 190}
)

const (
	// Angles are in radians and grow clockwise, the way the galaxy turns, so an arm that trails goes back in
	// angle as it goes out. It crosses every circle at the same slant, the arms' pitch.
	milkyWayAtlasPitch = 15 * math.Pi / 180
	// milkyWayAtlasBarReach is half the length of the bar, from whose ends the two great arms start.
	milkyWayAtlasBarReach = 8.0
	// The near end of the bar is this far ahead of the sun, which is at angle 0.
	milkyWayAtlasBarAngle = 28 * math.Pi / 180

	milkyWayAtlasSunReach = 17.0
)

// milkyWayAtlasArm is a spiral arm, in bands that lie one within another.
type milkyWayAtlasArm struct {
	// begins is the angle at which the arm would leave the circle through the ends of the bar.
	begins float64
	// The arm is drawn between these distances from the centre, and narrows to nothing at the outer.
	inner, outer float64
	// Half the width in LEDs of the whole arm, of the blue within it and of the pale crest within that.
	deep, blue, pale float64
	// lane is the width of the dust along the arm's inner edge.
	lane float64
}

var milkyWayAtlasArms = [...]milkyWayAtlasArm{
	// The Orion Spur, a short piece with the sun in it. It comes first, or the dust of Perseus would cover it.
	{begins: milkyWayAtlasBarAngle + 0.74*math.Pi, inner: 14.4, outer: 20.5, deep: 1.1},
	// Scutum-Centaurus and Perseus
	{begins: milkyWayAtlasBarAngle, inner: 7.6, outer: 31, deep: 2.2, blue: 1.4, pale: 0.5, lane: 1.8},
	{begins: milkyWayAtlasBarAngle + math.Pi, inner: 7.6, outer: 31, deep: 2.2, blue: 1.4, pale: 0.5, lane: 1.8},
	// Sagittarius and Norma
	{begins: milkyWayAtlasBarAngle + math.Pi/2, inner: 8, outer: 29, deep: 1.3, blue: 0.5, lane: 1.4},
	{begins: milkyWayAtlasBarAngle + 3*math.Pi/2, inner: 8, outer: 29, deep: 1.3, blue: 0.5, lane: 1.4},
}

// milkyWayAtlasStars stand still in the corners, which the galaxy never reaches.
var milkyWayAtlasStars = [...][2]int{{3, 4}, {59, 2}, {61, 8}, {5, 59}, {1, 54}, {58, 61}}

// milkyWayAtlas is the galaxy as a plate from an old star atlas: a few flat inks in clear bands. The plate is
// printed once, with its edges already blended, and every frame looks it up turned a little further.
type milkyWayAtlas struct {
	// plate holds the three levels of every texel side by side in one number, so that one multiplication
	// shares out all three.
	plate [milkyWayAtlasPlateSize * milkyWayAtlasPlateSize]uint64
	// still is the sky round the galaxy.
	still frame.Frame
	// chords is the first column of each row that the galaxy can reach. The last is as far from the other side.
	chords [frame.Height]int
}

func newMilkyWayAtlas() forestBackground {
	made := &milkyWayAtlas{}
	for _, star := range milkyWayAtlasStars {
		made.still.Set(star[0], star[1], milkyWayAtlasBlue)
	}
	for y := range made.chords {
		up := float64(y) - milkyWayAtlasCentre
		made.chords[y] = int(math.Ceil(milkyWayAtlasCentre - math.Sqrt(milkyWayAtlasReach*milkyWayAtlasReach-up*up)))
	}
	made.print()
	return made
}

// milkyWayAtlasInkAt is the ink at a place in LEDs from the centre, with the sun to the right.
func milkyWayAtlasInkAt(x, y float64) frame.Color {
	reach, angle := math.Hypot(x, y), math.Atan2(y, x)

	if fromSun := math.Hypot(x-milkyWayAtlasSunReach, y); fromSun < 1.3 {
		return milkyWayAtlasGold
	} else if fromSun < 2.5 {
		return milkyWayAtlasBlack
	}

	sin, cos := math.Sincos(milkyWayAtlasBarAngle)
	along, across := x*cos+y*sin, y*cos-x*sin
	fromBar := math.Hypot(max(math.Abs(along)-5.6, 0), across)
	switch {
	case reach < 3.2:
		return milkyWayAtlasCream
	case fromBar < 2.2 || reach < 4.4:
		return milkyWayAtlasGold
	case fromBar < 3.2 || reach < 5.6:
		return milkyWayAtlasAmber
	}

	ink := milkyWayAtlasBlack
	for index := range milkyWayAtlasArms {
		arm := &milkyWayAtlasArms[index]
		if reach < arm.inner || reach > arm.outer {
			continue
		}
		crest := arm.begins - math.Log(reach/milkyWayAtlasBarReach)/math.Tan(milkyWayAtlasPitch)
		// How far outside the arm's crest the place is, in LEDs
		beyond := math.Remainder(angle-crest, 2*math.Pi) * reach * math.Sin(milkyWayAtlasPitch)
		width := math.Sqrt(min(1, (arm.outer-reach)/8))
		fromCrest := math.Abs(beyond)
		switch {
		case fromCrest < arm.pale*width:
			return milkyWayAtlasPale
		case fromCrest < arm.blue*width:
			return milkyWayAtlasBlue
		case fromCrest < arm.deep*width:
			return milkyWayAtlasDeep
		case beyond < 0 && fromCrest < arm.deep*width+arm.lane:
			return milkyWayAtlasBlack
		case fromCrest < arm.deep*width+2.2*width:
			ink = milkyWayAtlasIndigo
		}
	}
	return ink
}

// print cuts the bands and blends their edges. The blending is of light and not of levels: the panel follows the
// eye's response, and a shape whose halves were shared out by level would dim whenever it stood between LEDs.
func (a *milkyWayAtlas) print() {
	const cuts = milkyWayAtlasPlateSize * milkyWayAtlasCutsPerTexel
	const cutsPerLED = milkyWayAtlasTexels * milkyWayAtlasCutsPerTexel
	const reach = cutsPerLED * 3 / 2

	var weights [2*reach + 1]float64
	sum := 0.0
	for index := range weights {
		away := float64(index-reach) / (cutsPerLED * milkyWayAtlasBlend)
		weights[index] = math.Exp(-away * away / 2)
		sum += weights[index]
	}

	sharp := make([][3]float64, cuts*cuts)
	for at := range sharp {
		// Texels lie on whole places, and every second cut on a texel
		x := float64(at%cuts-cuts/2) / cutsPerLED
		y := float64(at/cuts-cuts/2) / cutsPerLED
		ink := milkyWayAtlasInkAt(x, y)
		sharp[at] = [3]float64{milkyWayAtlasLight(ink.R), milkyWayAtlasLight(ink.G), milkyWayAtlasLight(ink.B)}
	}
	blended := func(from [][3]float64, at, stride int) (light [3]float64) {
		for index, weight := range weights {
			for channel := range light {
				light[channel] += from[at+(index-reach)*stride][channel] * weight / sum
			}
		}
		return light
	}
	alongRows := make([][3]float64, cuts*cuts)
	for y := range cuts {
		for x := reach; x < cuts-reach; x++ {
			alongRows[y*cuts+x] = blended(sharp, y*cuts+x, 1)
		}
	}
	for y := reach; y < cuts-reach; y += milkyWayAtlasCutsPerTexel {
		for x := reach; x < cuts-reach; x += milkyWayAtlasCutsPerTexel {
			light := blended(alongRows, y*cuts+x, cuts)
			texel := y/milkyWayAtlasCutsPerTexel*milkyWayAtlasPlateSize + x/milkyWayAtlasCutsPerTexel
			a.plate[texel] = milkyWayAtlasPacked(light)
		}
	}
}

// milkyWayAtlasLight is how much light the panel gives at a level, from 0 to 1, along the CIE 1931 curve.
func milkyWayAtlasLight(level uint8) float64 {
	lightness := float64(level) * 100 / 255
	if lightness <= 8 {
		return lightness / 903.3
	}
	return math.Pow((lightness+16)/116, 3)
}

// milkyWayAtlasLevel is the level that gives that light.
func milkyWayAtlasLevel(light float64) float64 {
	if light <= 8/903.3 {
		return light * 903.3 * 255 / 100
	}
	return (116*math.Cbrt(light) - 16) * 255 / 100
}

// milkyWayAtlasPacked puts three levels, each in halves, into one number, 21 bits apart: room for each to be
// multiplied by a whole share without running into the next.
func milkyWayAtlasPacked(light [3]float64) uint64 {
	packed := uint64(0)
	for _, one := range light {
		packed = packed<<21 | uint64(math.Round(2*milkyWayAtlasLevel(one)))
	}
	return packed
}

func (a *milkyWayAtlas) draw(f *frame.Frame, step int) {
	const (
		one        = 1 << milkyWayAtlasPlaceBits
		middle     = milkyWayAtlasPlateSize / 2 * one
		toShare    = milkyWayAtlasPlaceBits - milkyWayAtlasShareBits
		whole      = 1 << milkyWayAtlasShareBits
		toLevel    = 2*milkyWayAtlasShareBits + 1
		everyLevel = 1<<42 | 1<<21 | 1
		// Half a level each, so that the levels are rounded and not cut off
		half = everyLevel << (toLevel - 1)
	)
	layGround(f, &a.still)

	// The table of sines is too coarse here: it would turn the galaxy by seven steps at a time
	sin, cos := math.Sincos(2 * math.Pi * float64(step) / milkyWayAtlasLoopSteps)
	acrossX, acrossY := int(cos*milkyWayAtlasTexels*one), int(-sin*milkyWayAtlasTexels*one)
	for y, first := range a.chords {
		right, down := float64(first)-milkyWayAtlasCentre, float64(y)-milkyWayAtlasCentre
		plateX := middle + int((right*cos+down*sin)*milkyWayAtlasTexels*one)
		plateY := middle + int((down*cos-right*sin)*milkyWayAtlasTexels*one)
		row := f.Pix[ledAt(first, y):ledAt(frame.Width-first, y)]
		for len(row) >= 3 {
			at := plateY>>milkyWayAtlasPlaceBits*milkyWayAtlasPlateSize + plateX>>milkyWayAtlasPlaceBits
			upper := a.plate[at : at+2 : at+2]
			lower := a.plate[at+milkyWayAtlasPlateSize : at+milkyWayAtlasPlateSize+2]
			shareX := uint64(plateX>>toShare) & (whole - 1)
			shareY := uint64(plateY>>toShare) & (whole - 1)
			levels := (upper[0]*(whole-shareX)+upper[1]*shareX)*(whole-shareY) +
				(lower[0]*(whole-shareX)+lower[1]*shareX)*shareY + half
			row[0] = uint8(levels >> (42 + toLevel))
			row[1] = uint8(levels >> (21 + toLevel))
			row[2] = uint8(levels >> toLevel)
			row = row[3:]
			plateX += acrossX
			plateY += acrossY
		}
	}
	putOutTheFaintest(f)
}

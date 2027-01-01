package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// The moon gate is a round way through the garden wall.
	gateX, gateY      = 31.5, 36.0
	gateRadius        = 7.6
	gateRing          = 2.1
	wallTop, wallFoot = 33, 42

	pondX, pondY         = 31.5, 52.0
	pondAcross, pondDown = 15.5, 6.2
	// pondTop is the first row of the water.
	pondTop                = 46
	lilyHeartX, lilyHeartY = 32, 51
)

// lilyStage is how far the great lily on the pond has grown.
type lilyStage uint8

const (
	lilyNone lilyStage = iota
	lilyBud
	lilyBudSwollen
	lilyBudTall
	lilyBudParting
	lilyOpen
)

var lilyInks = map[byte]frame.Color{
	'p': {R: 236, G: 196, B: 226}, 'q': {R: 190, G: 112, B: 176}, 'l': {R: 255, G: 240, B: 236},
	'c': {R: 255, G: 190, B: 60}, 'g': {R: 22, G: 110, B: 70}, 'd': {R: 12, G: 70, B: 50},
}

// lilyPictures stand with their lowest row on the pad.
var lilyPictures = [...]*stamp{
	lilyBud:        newStamp(lilyInks, ".q.", "gpg", ".g."),
	lilyBudSwollen: newStamp(lilyInks, ".p.", "qpq", "gpg", ".g."),
	lilyBudTall:    newStamp(lilyInks, "..p..", ".qlq.", ".qpq.", "gqpqg", ".ggg."),
	lilyBudParting: newStamp(lilyInks, "...p...", "..qlq..", ".pqlqp.", ".qplpq.", ".gqpqg.", "..ggg.."),
	lilyOpen: newStamp(lilyInks,
		"........p........",
		"....p..plp..p....",
		"....pp.plp.pp....",
		".p..plpqlqplp..p.",
		".pp.qlpqlqplq.pp.",
		"..plpqlpclqplpp..",
		"pp.qlpqcccqplq.pp",
		".plpqlpcccplqplp.",
		"..qpplqpcpqlppq..",
		"....qqpppppqq...."),
}

// insidePond is how far inside the pond a place is: 1 in its middle and 0 at its edge.
func insidePond(x, y int) float32 {
	across, down := (float32(x)-pondX)/pondAcross, (float32(y)-pondY)/pondDown
	return 1 - squareRoot(across*across+down*down)
}

// paintGardenGround paints everything that stands still whatever has been read: the sky without its stars, the
// wall and its gate, the beds and the pond.
func paintGardenGround(f *frame.Frame) {
	random := dice(5309)
	paintNightSky(f, frame.Color{B: 15}, frame.Color{R: 18, G: 15, B: 60}, 36)

	// The beds run from the foot of the wall to the viewer, darker the nearer they are
	for y := wallFoot; y < frame.Height; y++ {
		for x := range frame.Width {
			near := float32(y-wallFoot) / float32(frame.Height-wallFoot)
			c := mixed(frame.Color{G: 34, B: 34}, frame.Color{G: 18, B: 14}, near)
			f.Set(x, y, scaled(c, 150+int(170*random.roll())))
		}
	}
	paintGardenWall(f, &random)
	for _, fern := range [...][3]int{{7, 47, 3}, {56, 47, 3}, {2, 56, 4}, {61, 57, 4}, {14, 63, 3}, {49, 63, 3}} {
		paintFern(f, fern[0], fern[1], fern[2])
	}
	paintPond(f, &random)
}

// paintFern draws the fronds that arch out of one foot, the same whatever has been read.
func paintFern(f *frame.Frame, x, foot, spread int) {
	for frond := -spread; frond <= spread; frond++ {
		for along := range 2 * spread {
			share := float32(along) / float32(2*spread)
			out := float32(x) + float32(frond)*share*1.5
			up := float32(spread) * 2.2 * share * (1.35 - share) * (1 - 0.1*float32(max(frond, -frond)))
			f.Set(int(out+0.5), foot-int(up+0.5), mixed(frame.Color{G: 40, B: 34}, frame.Color{R: 12, G: 84, B: 62}, share))
		}
	}
}

func paintGardenWall(f *frame.Frame, random *dice) {
	stone, lit := frame.Color{R: 34, G: 34, B: 62}, frame.Color{R: 98, G: 106, B: 160}
	for y := wallTop - 12; y <= wallFoot; y++ {
		for x := range frame.Width {
			out := float32(math.Hypot(float64(x)-gateX, float64(y)-gateY))
			switch {
			case out < gateRadius:
				f.Set(x, y, beyondGate(x, y))
			case out < gateRadius+gateRing:
				shade := clampUnit(0.35 + 0.65*(gateY-float32(y))/gateRadius)
				f.Set(x, y, mixed(stone, lit, shade))
			case y == wallTop:
				f.Set(x, y, scaled(lit, 190))
			case y > wallTop:
				level := 190 + int(60*random.roll())
				// Courses of brick, each shifted by half of one
				if row := y - wallTop; row%3 == 0 || (x+row/3*3)%6 == 0 && row%3 != 0 {
					level = 120
				}
				f.Set(x, y, scaled(stone, level))
			}
		}
	}
}

// beyondGate is what is seen through the gate: a path that goes away between dark trees into a lit mist.
func beyondGate(x, y int) frame.Color {
	const horizon = 38
	away := max(float32(x)-gateX, gateX-float32(x))
	switch {
	case y > horizon && away < 0.8+1.1*float32(y-horizon):
		return frame.Color{R: 84, G: 88, B: 132}
	case y > horizon:
		return frame.Color{R: 6, G: 44, B: 44}
	// A cypress on either side, and lower hedges beyond them
	case away > 2.2 && away < 5 && away-3.5 < 0.3*float32(y-30) && 3.5-away < 0.3*float32(y-30),
		away >= 5 && y > horizon-4:
		return frame.Color{R: 4, G: 20, B: 34}
	}
	return mixed(frame.Color{R: 84, G: 92, B: 176}, frame.Color{R: 26, G: 26, B: 86}, float32(horizon-y)/10)
}

func paintPond(f *frame.Frame, random *dice) {
	rim := frame.Color{R: 70, G: 78, B: 120}
	for y := wallFoot; y < frame.Height; y++ {
		for x := range frame.Width {
			inside := insidePond(x, y)
			switch {
			case inside >= 0:
				// The water holds the sky, darkest where it is nearest
				down := clampUnit((float32(y) - pondY + pondDown) / (2 * pondDown))
				f.Set(x, y, mixed(frame.Color{R: 26, G: 44, B: 120}, frame.Color{R: 4, G: 10, B: 46}, down))
			case inside > -0.13:
				f.Set(x, y, scaled(rim, 130+int(126*random.roll())))
			}
		}
	}
	// Stepping stones from the gate to the water
	f.FillRect(28, 43, 8, 1, scaled(rim, 300))
	f.FillRect(29, 44, 6, 1, scaled(rim, 200))
}

// paintLily draws the pad and what grows on it.
func paintLily(f *frame.Frame, stage lilyStage) {
	pad := frame.Color{R: 14, G: 92, B: 66}
	for _, row := range [...][3]int{{lilyHeartX - 5, 54, 11}, {lilyHeartX - 6, 55, 13}, {lilyHeartX - 4, 56, 9}} {
		f.FillRect(row[0], row[1], row[2], 1, scaled(pad, 256-(row[1]-54)*50))
	}
	if stage == lilyNone {
		return
	}
	picture := lilyPictures[stage]
	picture.draw(f, lilyHeartX-picture.width/2, 55-picture.height+1)
}

package scene

import (
	"fmt"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// whimsyVisitors are what nobody expects to see out there.
var whimsyVisitors = []visitor{
	{name: "rubber-duck", lasts: rubberDuckLasts, weight: 2, draw: drawRubberDuck},
}

// turningCutout is a small picture that can be turned to any angle. It is drawn at twice the fineness of the LEDs, so
// that its slopes stay smooth as it turns.
type turningCutout struct {
	width, height int
	colors        []frame.Color
}

// newTurningCutout makes a cutout of rows of characters, as newStamp makes a stamp.
func newTurningCutout(inks map[byte]frame.Color, rows ...string) *turningCutout {
	made := &turningCutout{width: len(rows[0]), height: len(rows)}
	for _, row := range rows {
		if len(row) != made.width {
			panic(fmt.Sprintf("the picture %q has rows of different widths", rows))
		}
		for x := range len(row) {
			ink, known := inks[row[x]]
			if !known && row[x] != '.' {
				panic(fmt.Sprintf("the picture %q has no ink for %q", rows, row[x]))
			}
			made.colors = append(made.colors, ink)
		}
	}
	return made
}

// at returns the colour of the cutout at a place measured in LEDs from its middle, black outside it.
func (c *turningCutout) at(x, y float32) frame.Color {
	column, row := int(x*2+float32(c.width)/2+1)-1, int(y*2+float32(c.height)/2+1)-1
	if column < 0 || column >= c.width || row < 0 || row >= c.height {
		return frame.Color{}
	}
	return c.colors[row*c.width+column]
}

// drawTurned paints the cutout with its middle at (x, y), turned clockwise by an angle, and as in a mirror if
// it is to face the other way.
func (c *turningCutout) drawTurned(f *frame.Frame, x, y float32, angle int, isFlipped bool) {
	// The corners of the four quarters of an LED that are looked at
	const samples, offCentre = 4, 0.25
	sin, cos := sinTurn(angle), cosTurn(angle)
	reach := (c.width+c.height)/4 + 1
	for row := int(y) - reach; row <= int(y)+reach; row++ {
		for column := int(x) - reach; column <= int(x)+reach; column++ {
			var red, green, blue int
			for sample := range samples {
				dx := float32(column) - x + offCentre*float32(sample&1*2-1)
				dy := float32(row) - y + offCentre*float32(sample&2-1)
				across, down := dx*cos+dy*sin, dy*cos-dx*sin
				if isFlipped {
					across = -across
				}
				ink := c.at(across, down)
				red, green, blue = red+int(ink.R), green+int(ink.G), blue+int(ink.B)
			}
			// An LED that the edge only grazes would flicker, and make the outline ragged
			if max(red, green, blue)/samples >= faintestWhimsy {
				f.Set(column, row, frame.Color{R: steady(red / samples), G: steady(green / samples), B: steady(blue / samples)})
			}
		}
	}
}

// faintestWhimsy is the lowest level at which the edge of a cutout is lit.
const faintestWhimsy = 40

// steady is a level as an LED can show it without flickering: off if it is very low.
func steady(level int) uint8 {
	if level < 12 {
		return 0
	}
	return uint8(level)
}

const rubberDuckLasts = 22 * stepsPerSecond

var duck = newTurningCutout(map[byte]frame.Color{
	'y': {R: 220, G: 160, B: 10}, 'd': {R: 150, G: 88, B: 0}, 'o': {R: 220, G: 62, B: 0}, 'k': {R: 0, G: 0, B: 30}},
	"..........yyyy....",
	".........yyyyyy...",
	"........yyyykkyy..",
	"........yyyykkyyoo",
	"........yyyyyyoooo",
	"........yyyyyyoooo",
	"yy.......yyyyyy...",
	"yyyy.....yyyyyy...",
	"yyyyyyyyyyyyyyyy..",
	"yyyyddddddyyyyyy..",
	"yyyyyddddddyyyyy..",
	".yyyyyyyyyyyyyyy..",
	"..yyyyyyyyyyyyy...",
	"....yyyyyyyyy.....",
)

// drawRubberDuck floats a rubber duck across, bobbing and rocking as if there were water under it. Over the
// weather, where the sky is low, the water is calmer.
func drawRubberDuck(f *frame.Frame, since int, way uint32, sky skyBand) {
	const width, bobSteps, rockSteps = 11, 4 * stepsPerSecond, 3 * stepsPerSecond
	// height is that of the duck with its bobbing and rocking
	height, bob, rock := float32(12), float32(1.4), float32(36)
	if sky == earthSky {
		height, bob, rock = 9, 0.5, 14
	}
	x := crossing(since, rubberDuckLasts, width)
	y := routeTop(x, height, way, sky) + (height-1)/2 + bob*sinTurn(since*wholeTurn/bobSteps)
	duck.drawTurned(f, mirroredColumn(x, way), y, int(rock*sinTurn(since*wholeTurn/rockSteps)), isMirrored(way))
}

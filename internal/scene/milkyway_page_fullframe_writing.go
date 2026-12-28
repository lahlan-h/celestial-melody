package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// milkyWayPageFullframeShadeReach is how many LEDs beyond the writing the shade ends, and
	// milkyWayPageFullframeShadeRim how many of them are in all of it.
	milkyWayPageFullframeShadeReach = 5
	milkyWayPageFullframeShadeRim   = 1.5
	// milkyWayPageFullframeShadeSide is that of the square which the shade of one LED reaches.
	milkyWayPageFullframeShadeSide = 2*milkyWayPageFullframeShadeReach + 1
	// milkyWayPageFullframeShadeCeiling is the level that full shade lets nothing reach.
	milkyWayPageFullframeShadeCeiling = 44
	// milkyWayPageFullframeShadeDepths is how many depths of shade are told apart, from none to full.
	milkyWayPageFullframeShadeDepths = 64
)

// milkyWayPageFullframeShadeRound is how deep the shade is that one LED of the writing casts on those round it, by
// the rows and columns from the top left of the square that it reaches.
var milkyWayPageFullframeShadeRound = func() [milkyWayPageFullframeShadeSide][milkyWayPageFullframeShadeSide]uint16 {
	const reach, rim = milkyWayPageFullframeShadeReach, milkyWayPageFullframeShadeRim
	var depths [milkyWayPageFullframeShadeSide][milkyWayPageFullframeShadeSide]uint16
	for row := range depths {
		for column := range depths[row] {
			away := math.Hypot(float64(column-reach), float64(row-reach))
			depths[row][column] = uint16(ease(float32((reach-away)/(reach-rim))) * (milkyWayPageFullframeShadeDepths - 1))
		}
	}
	return depths
}()

// milkyWayPageFullframeKept is how much of its light an LED keeps in shade, out of 256, by the depth of the shade
// and the level of its brightest colour. The brighter lose more, as in the shade of the forest clock, and what
// would be left at a level that LEDs show badly fades to black.
var milkyWayPageFullframeKept = func() (kept [milkyWayPageFullframeShadeDepths][256]uint16) {
	const blackBelow, wholeFrom = 8, 20
	for depth := range kept {
		for level := range kept[depth] {
			share := float32(depth) / (milkyWayPageFullframeShadeDepths - 1)
			full := float32(milkyWayPageFullframeShadeCeiling) / float32(milkyWayPageFullframeShadeCeiling+level)
			left := 1 - share*(1-full)
			dimmed := ease((float32(level)*left - blackBelow) / (wholeFrom - blackBelow))
			kept[depth][level] = uint16(256 * left * (1 - share*(1-dimmed)))
		}
	}
	return kept
}()

// milkyWayPageFullframeShadedLED is an LED in the shade of the writing: where its colour begins in the frame's
// bytes, and how deep the shade is.
type milkyWayPageFullframeShadedLED struct{ at, depth uint16 }

// milkyWayPageFullframeWriting is what the solar-system page writes in its corners and at its foot, with a shade
// round it that lets it be read over the galaxy.
type milkyWayPageFullframeWriting struct {
	// written is the writing alone, as it was when the shade was cast. It seldom changes, and the shade with it.
	written frame.Frame
	// Only the first shadedCount are in use.
	shaded      [frame.Width * frame.Height]milkyWayPageFullframeShadedLED
	shadedCount int
}

// draw shades the picture round the corners and the time and writes them over it. The time is gilded by a share.
func (w *milkyWayPageFullframeWriting) draw(f *frame.Frame, in *Inputs, gilding float32) {
	var written frame.Frame
	drawMilkyWayPageFullframeCorners(&written, in)
	drawMilkyWayPageFullframeTime(&written, in, 0)
	if !written.Equal(&w.written) {
		w.written = written
		w.castShade()
	}

	for _, led := range w.shaded[:w.shadedCount] {
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		red, green, blue := uint32(pixel[0]), uint32(pixel[1]), uint32(pixel[2])
		kept := uint32(milkyWayPageFullframeKept[led.depth][uint8(max(red, green, blue))])
		pixel[0], pixel[1], pixel[2] = uint8(red*kept>>8), uint8(green*kept>>8), uint8(blue*kept>>8)
	}
	drawMilkyWayPageFullframeCorners(f, in)
	drawMilkyWayPageFullframeTime(f, in, gilding)
}

// castShade works out the shade that every LED of the writing casts round itself. Where several fall, the deepest
// counts.
func (w *milkyWayPageFullframeWriting) castShade() {
	const reach = milkyWayPageFullframeShadeReach
	var depths [frame.Height][frame.Width]uint16
	for y := range frame.Height {
		for x := range frame.Width {
			if w.written.At(x, y) == (frame.Color{}) {
				continue
			}
			for down := max(0, y-reach); down <= min(frame.Height-1, y+reach); down++ {
				for across := max(0, x-reach); across <= min(frame.Width-1, x+reach); across++ {
					depth := milkyWayPageFullframeShadeRound[down-y+reach][across-x+reach]
					depths[down][across] = max(depths[down][across], depth)
				}
			}
		}
	}
	w.shadedCount = 0
	for y := range depths {
		for x, depth := range depths[y] {
			if depth > 0 {
				w.shaded[w.shadedCount] = milkyWayPageFullframeShadedLED{uint16(ledAt(x, y)), depth}
				w.shadedCount++
			}
		}
	}
}

// drawMilkyWayPageFullframeCorners writes what the solar-system page has in its corners.
func drawMilkyWayPageFullframeCorners(f *frame.Frame, in *Inputs) {
	for index, widget := range in.Planets.Corners {
		if in.HasMark && corner(index) == topRight {
			// The mark would cut off a part of it
			continue
		}
		if days, isShown := daysCountedAt(corner(index), in); isShown {
			drawCountdown(f, corner(index), days)
			continue
		}
		drawWidget(f, corner(index), widget, in)
	}
}

// drawMilkyWayPageFullframeTime writes the time where the solar-system page has it.
func drawMilkyWayPageFullframeTime(f *frame.Frame, in *Inputs, gilding float32) {
	now, color := timeNow(in), mixed(timeColor, gildedColor, gilding)
	if !in.ClockSynced {
		color = widgetColor
	}
	now.drawLarge(f, (frame.Width-now.largeWidth()+1)/2, timeTop, color)
}

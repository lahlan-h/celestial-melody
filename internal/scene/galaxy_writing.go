package scene

import (
	"bytes"
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// galaxyShadeReach is how many LEDs beyond the writing the shade ends, and
	// galaxyShadeRim how many of them are in all of it.
	galaxyShadeReach = 5
	galaxyShadeRim   = 1.5
	// galaxyShadeCeiling is the level that full shade lets nothing reach.
	galaxyShadeCeiling = 44
	// galaxyShadeDepths is how many depths of shade are told apart, from none to full.
	galaxyShadeDepths = 64
)

// galaxyShadeDepthAt is how deep the shade is at an LED, by the square of its distance from the nearest LED of
// the writing: full shade right beside it, and none from galaxyShadeReach on.
var galaxyShadeDepthAt = func() (depths [2*(galaxyShadeReach+1)*(galaxyShadeReach+1) + 1]uint16) {
	const reach, rim = galaxyShadeReach, galaxyShadeRim
	for squared := range depths {
		away := math.Sqrt(float64(squared))
		depths[squared] = uint16(ease(float32((reach-away)/(reach-rim))) * (galaxyShadeDepths - 1))
	}
	return depths
}()

// galaxyShadeReachDown is how many rows up and down an LED of the writing still casts shade, by how many columns
// away it is. It is under zero from as many columns as cast none in their own row.
var galaxyShadeReachDown = func() (rows [galaxyShadeReach + 1]int) {
	for across := range rows {
		rows[across] = -1
		for galaxyShadeDepthAt[across*across+(rows[across]+1)*(rows[across]+1)] > 0 {
			rows[across]++
		}
	}
	return rows
}()

// galaxyKept is how much of its light an LED keeps in shade, out of 256, by the depth of the shade
// and the level of its brightest colour. The brighter lose more, as in the shade of the forest clock, and what
// would be left at a level that LEDs show badly fades to black.
var galaxyKept = func() (kept [galaxyShadeDepths][256]uint16) {
	const blackBelow, wholeFrom = 8, 20
	for depth := range kept {
		for level := range kept[depth] {
			share := float32(depth) / (galaxyShadeDepths - 1)
			full := float32(galaxyShadeCeiling) / float32(galaxyShadeCeiling+level)
			left := 1 - share*(1-full)
			dimmed := ease((float32(level)*left - blackBelow) / (wholeFrom - blackBelow))
			kept[depth][level] = uint16(256 * left * (1 - share*(1-dimmed)))
		}
	}
	return kept
}()

// galaxyCovers is whether the galaxy reaches an LED, by its row and column.
var galaxyCovers = func() (covers [frame.Height][frame.Width]bool) {
	for y := range covers {
		for x := range covers[y] {
			covers[y][x] = math.Hypot(float64(x)-galaxyCentreX, galaxyCentreY-float64(y)) <= galaxyRadius
		}
	}
	return covers
}()

// galaxyShadedLED is an LED in the shade of the writing: where its colour begins in the frame's
// bytes, and how deep the shade is.
type galaxyShadedLED struct{ at, depth uint16 }

// galaxyWriting is what the solar-system page writes in its corners and at its foot, with a shade
// round it that lets it be read over the galaxy.
type galaxyWriting struct {
	// written is the writing alone, as it was when the shade was cast. It seldom changes, and the shade with it.
	written frame.Frame
	// depths is how deep the shade is at every LED, by its row and column.
	depths [frame.Height][frame.Width]uint8
	// shaded are the LEDs of the galaxy that are in shade. Only the first shadedCount are in use.
	shaded      [frame.Width * frame.Height]galaxyShadedLED
	shadedCount int
}

// draw shades the picture round the corners and the time and writes them over it. The time is gilded by a share.
func (w *galaxyWriting) draw(f *frame.Frame, in *Inputs, gilding float32) {
	var written frame.Frame
	drawCornersAndTime(&written, in, 0)
	if !written.Equal(&w.written) {
		first, last := rowsThatDiffer(&written, &w.written)
		w.written = written
		w.castShade(first, last)
	}

	for _, led := range w.shaded[:w.shadedCount] {
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		red, green, blue := uint32(pixel[0]), uint32(pixel[1]), uint32(pixel[2])
		kept := uint32(galaxyKept[led.depth][uint8(max(red, green, blue))])
		pixel[0], pixel[1], pixel[2] = uint8(red*kept>>8), uint8(green*kept>>8), uint8(blue*kept>>8)
	}
	drawCornersAndTime(f, in, gilding)
}

// rowsThatDiffer returns the first and the last row in which two frames are not alike.
func rowsThatDiffer(one, other *frame.Frame) (first, last int) {
	const rowLength = frame.Width * 3
	first, last = frame.Height, -1
	for y := range frame.Height {
		row := y * rowLength
		if !bytes.Equal(one.Pix[row:row+rowLength], other.Pix[row:row+rowLength]) {
			first, last = min(first, y), y
		}
	}
	return first, last
}

// castShade works out anew how deep the shade is wherever a change of the writing between two rows can have
// changed it: as deep as the distance from the nearest LED of the writing makes it. Every such LED casts its
// shade no further than it reaches, and only those rows are gone through, for the minute changes while the galaxy
// turns and its frame is to cost no more than any other.
func (w *galaxyWriting) castShade(firstChanged, lastChanged int) {
	const reach, beyond = galaxyShadeReach, galaxyShadeReach + 1
	top, bottom := max(0, firstChanged-reach), min(frame.Height-1, lastChanged+reach)

	// nearest is the square of how far each LED is from the nearest of the writing, or of beyond.
	var nearest [frame.Height][frame.Width]uint8
	for y := top; y <= bottom; y++ {
		for x := range nearest[y] {
			nearest[y][x] = beyond * beyond
		}
	}
	for row := max(0, top-reach); row <= min(frame.Height-1, bottom+reach); row++ {
		// along is how many columns each LED is from the nearest of the writing in this row, or beyond.
		var along [frame.Width]int
		away, isWritten := beyond, false
		for x := range along {
			if w.written.At(x, row) != (frame.Color{}) {
				away, isWritten = 0, true
			} else if away < beyond {
				away++
			}
			along[x] = away
		}
		if !isWritten {
			continue
		}
		away = beyond
		for x := frame.Width - 1; x >= 0; x-- {
			if along[x] == 0 {
				away = 0
			} else if away < beyond {
				away++
			}
			across := min(along[x], away)
			if across > reach {
				continue
			}
			down := galaxyShadeReachDown[across]
			for y := max(top, row-down); y <= min(bottom, row+down); y++ {
				nearest[y][x] = min(nearest[y][x], uint8(across*across+(y-row)*(y-row)))
			}
		}
	}
	for y := top; y <= bottom; y++ {
		for x := range nearest[y] {
			w.depths[y][x] = uint8(galaxyShadeDepthAt[nearest[y][x]])
		}
	}

	// Beyond its rim the galaxy is black, and there is nothing to shade
	w.shadedCount = 0
	for y := range frame.Height {
		for x, depth := range w.depths[y] {
			if depth > 0 && galaxyCovers[y][x] {
				w.shaded[w.shadedCount] = galaxyShadedLED{uint16(ledAt(x, y)), uint16(depth)}
				w.shadedCount++
			}
		}
	}
}

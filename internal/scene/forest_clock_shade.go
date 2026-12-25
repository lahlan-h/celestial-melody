package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// shadeReach is how many LEDs beyond the lettering the shade ends. The first shadeRim of them are as dark as
	// it is behind the figures, because the light right beside a figure is what drowns it.
	shadeReach = 7
	shadeRim   = 1.5
	// shadeCeiling is the level that the shade lets nothing reach, however bright it was.
	shadeCeiling = 40
)

// shadeDepths is how much of the full shade falls on an LED so many columns and rows outside a part of the
// lettering, out of 256.
var shadeDepths = func() (depths [shadeReach][shadeReach]uint16) {
	for down := range depths {
		for across := range depths[down] {
			distance := math.Hypot(float64(across), float64(down))
			depths[down][across] = uint16(256 * ease(float32((shadeReach-distance)/(shadeReach-shadeRim))))
		}
	}
	return depths
}()

// shadeLosses is how much an LED loses in full shade, out of 256, by the level of its brightest colour. A forest
// at night is dark enough to write on and keeps nearly all it has, while sunlight sinks to under the ceiling. In
// between a brighter leaf stays the brighter one, so the forest is still seen through the shade.
var shadeLosses = func() (losses [256]uint32) {
	for level := range losses {
		losses[level] = uint32(256 - 256*shadeCeiling/(shadeCeiling+level))
	}
	return losses
}()

// shadeMap is how much of the full shade falls on every LED of the panel, out of 256.
type shadeMap [frame.Height][frame.Width]uint16

// castBy deepens the shade round every character of a part. Each casts its own, from no more than the rows and
// columns it lights, so that the shade of a dash is as low as the dash. Where two meet, the deeper one counts.
func (m *shadeMap) castBy(part *clockPart) {
	x, before := part.left, rune(0)
	for _, character := range part.text.text() {
		shape := part.face.glyph(character, before)
		first, last := part.face.height, -1
		for row := range part.face.height {
			if shape.rows[row] != 0 {
				first, last = min(first, row), row
			}
		}
		if last >= first {
			m.castRound(x, part.top+first*part.scale, shape.width*part.scale, (last-first+1)*part.scale)
		}
		x += (shape.width + 1) * part.scale
		before = character
	}
}

func (m *shadeMap) castRound(left, top, width, height int) {
	for y := max(0, top-shadeReach+1); y < min(frame.Height, top+height+shadeReach-1); y++ {
		depths := &shadeDepths[beyond(y, top, height)]
		for x := max(0, left-shadeReach+1); x < min(frame.Width, left+width+shadeReach-1); x++ {
			m[y][x] = max(m[y][x], depths[beyond(x, left, width)])
		}
	}
}

// beyond is how many LEDs a place lies outside a stretch of them, and 0 within it.
func beyond(place, first, length int) int {
	return max(first-place, place-(first+length-1), 0)
}

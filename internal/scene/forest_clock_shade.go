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
var shadeDepths = func() (depths [shadeReach][shadeReach]int) {
	for down := range depths {
		for across := range depths[down] {
			distance := math.Hypot(float64(across), float64(down))
			depths[down][across] = int(256 * ease(float32((shadeReach-distance)/(shadeReach-shadeRim))))
		}
	}
	return depths
}()

// shadeLosses is how much an LED loses in full shade, out of 256, by the level of its brightest colour. A forest
// at night is dark enough to write on and keeps nearly all it has, while sunlight sinks to under the ceiling. In
// between a brighter leaf stays the brighter one, so the forest is still seen through the shade.
var shadeLosses = func() (losses [256]int) {
	for level := range losses {
		losses[level] = 256 - 256*shadeCeiling/(shadeCeiling+level)
	}
	return losses
}()

// shadeBehind darkens the picture behind the lettering and closely round it, and fades out from there. Where the
// shade of two parts meets, the deeper one counts.
func shadeBehind(f *frame.Frame, parts []clockPart) {
	for y := range frame.Height {
		var depths [frame.Width]int
		for index := range parts {
			parts[index].castShade(&depths, y)
		}
		for x, depth := range depths {
			if depth > 0 {
				lit := f.At(x, y)
				f.Set(x, y, scaled(lit, 256-shadeLosses[max(lit.R, lit.G, lit.B)]*depth>>8))
			}
		}
	}
}

// castShade deepens a row's shade, out of 256 for every LED, to what this part casts there.
func (p *clockPart) castShade(depths *[frame.Width]int, y int) {
	down := beyond(y, p.top, p.height)
	if down >= shadeReach {
		return
	}
	for x := max(0, p.left-shadeReach+1); x < min(frame.Width, p.left+p.width+shadeReach-1); x++ {
		depths[x] = max(depths[x], shadeDepths[down][beyond(x, p.left, p.width)])
	}
}

// beyond is how many LEDs a place lies outside a stretch of them, and 0 within it.
func beyond(place, first, length int) int {
	return max(first-place, place-(first+length-1), 0)
}

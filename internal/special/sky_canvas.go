package special

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

var starWhite = lightColor{255, 255, 255}

// spot lights a position like point, but leans towards the nearest LED, so that a star at rest is one crisp
// LED and one that moves still glides.
func (l *lightMap) spot(x, y float32, color lightColor, level float32) {
	l.point(lean(x), lean(y), color, level)
}

func lean(v float32) float32 {
	whole := float32(math.Floor(float64(v)))
	return whole + easeInOut((v-whole-0.5)*1.7+0.5)
}

// cross lights a spot and, at a level of their own, the four beside it.
func (l *lightMap) cross(x, y float32, color lightColor, level, beside float32) {
	l.spot(x, y, color, level)
	l.spot(x-1, y, color, beside)
	l.spot(x+1, y, color, beside)
	l.spot(x, y-1, color, beside)
	l.spot(x, y+1, color, beside)
}

// stroke lights a straight stroke from one point towards another, as far as share.
func (l *lightMap) stroke(ax, ay, bx, by, share float32, color lightColor, level float32) {
	dx, dy := bx-ax, by-ay
	steps := int(max(dx, -dx, dy, -dy)) + 1
	each := 1 / float32(steps)
	for n := 0; n <= steps; n++ {
		p := float32(n) * each
		if p > share {
			break
		}
		l.point(ax+dx*p, ay+dy*p, color, level)
	}
}

// showTrueColors is show for light that piles up far past full, as star trails and suns do: it keeps its
// colour, and only the very brightest goes towards white.
func (l *lightMap) showTrueColors(f *frame.Frame) {
	for offset := 0; offset < len(l.levels); offset += 3 {
		p := l.levels[offset : offset+3 : offset+3]
		r, g, b := p[0], p[1], p[2]
		if most := max(r, g, b); most > 255 {
			scale := 255 / most
			whiter := min(0.8, (most-255)*(1.0/9000)) * 255
			keep := 1 - whiter/255
			r, g, b = r*scale*keep+whiter, g*scale*keep+whiter, b*scale*keep+whiter
		}
		f.Pix[offset], f.Pix[offset+1], f.Pix[offset+2] = uint8(r), uint8(g), uint8(b)
	}
}

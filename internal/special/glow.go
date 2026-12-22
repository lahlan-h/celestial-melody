package special

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// lightColor is a colour of light, each channel 255 at the panel's full level.
type lightColor struct{ r, g, b float32 }

func (from lightColor) toward(to lightColor, share float32) lightColor {
	share = clampUnit(share)
	return lightColor{
		from.r + (to.r-from.r)*share,
		from.g + (to.g-from.g)*share,
		from.b + (to.b-from.b)*share,
	}
}

func clampUnit(value float32) float32 { return min(1, max(0, value)) }

func squareRoot(value float32) float32 { return float32(math.Sqrt(float64(value))) }

// lightMap is a picture that light is added into, so that bodies glow over one another and move by fractions
// of an LED.
type lightMap struct {
	levels [frame.Width * frame.Height * 3]float32
}

func (l *lightMap) dim(keep float32) {
	for index := range l.levels {
		l.levels[index] *= keep
	}
}

// add lights one whole LED.
func (l *lightMap) add(x, y int, color lightColor, level float32) {
	if uint(x) >= frame.Width || uint(y) >= frame.Height {
		return
	}
	offset := (y*frame.Width + x) * 3
	pixel := l.levels[offset : offset+3 : offset+3]
	pixel[0] += color.r * level
	pixel[1] += color.g * level
	pixel[2] += color.b * level
}

// point lights the four LEDs round a position, in proportion to how near each is.
func (l *lightMap) point(x, y float32, color lightColor, level float32) {
	if x < -1 || y < -1 || x >= frame.Width || y >= frame.Height {
		return
	}
	// int rounds towards zero, which just outside the left and top edges is the wrong way
	left, top := int(x+1)-1, int(y+1)-1
	fx, fy := x-float32(left), y-float32(top)
	l.add(left, top, color, level*(1-fx)*(1-fy))
	l.add(left+1, top, color, level*fx*(1-fy))
	l.add(left, top+1, color, level*(1-fx)*fy)
	l.add(left+1, top+1, color, level*fx*fy)
}

// disc lights a round body with a soft edge.
func (l *lightMap) disc(x, y, radius float32, color lightColor, level float32) {
	for row := int(y - radius - 1); row <= int(y+radius+1); row++ {
		for column := int(x - radius - 1); column <= int(x+radius+1); column++ {
			dx, dy := float32(column)-x, float32(row)-y
			l.add(column, row, color, level*clampUnit(radius+0.5-squareRoot(dx*dx+dy*dy)))
		}
	}
}

// blackOut puts out every LED inside a circle, for a solid body that what is behind must not shine through.
func (l *lightMap) blackOut(x, y, radius float32) {
	for row := max(0, int(y-radius)); row <= min(frame.Height-1, int(y+radius+1)); row++ {
		for column := max(0, int(x-radius)); column <= min(frame.Width-1, int(x+radius+1)); column++ {
			dx, dy := float32(column)-x, float32(row)-y
			if dx*dx+dy*dy < radius*radius {
				offset := (row*frame.Width + column) * 3
				clear(l.levels[offset : offset+3])
			}
		}
	}
}

// flare lights a four-pointed star, the shape of the ones in the logo.
func (l *lightMap) flare(x, y, reach float32, color lightColor, level float32) {
	l.point(x, y, color, level)
	for out := float32(1); out < reach; out++ {
		falloff := 1 - out/reach
		arm := level * falloff * falloff
		l.point(x+out, y, color, arm)
		l.point(x-out, y, color, arm)
		l.point(x, y+out, color, arm)
		l.point(x, y-out, color, arm)
		if out < reach/4 {
			l.point(x+out, y+out, color, arm*0.6)
			l.point(x-out, y+out, color, arm*0.6)
			l.point(x+out, y-out, color, arm*0.6)
			l.point(x-out, y-out, color, arm*0.6)
		}
	}
}

func (l *lightMap) show(f *frame.Frame) {
	for index, level := range &l.levels {
		f.Pix[index] = uint8(min(level, 255))
	}
}

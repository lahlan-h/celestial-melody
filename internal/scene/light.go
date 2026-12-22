package scene

import (
	"fmt"
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// Levels of light are out of 256 here, so that sharing them out is a shift, and may be higher to make a colour
// brighter than it is. frame.Color's own methods are for levels up to its full one.

// faintest is the lowest level worth sending to an LED; anything under it is left off.
const faintest = 10

func saturate(value int) uint8 { return uint8(min(value, 255)) }

// glow adds light to one LED.
func glow(f *frame.Frame, x, y int, c frame.Color, level int) {
	if uint(x) >= frame.Width || uint(y) >= frame.Height || level < faintest {
		return
	}
	at := (y*frame.Width + x) * 3
	pixel := f.Pix[at : at+3 : at+3]
	pixel[0] = saturate(int(pixel[0]) + int(c.R)*level>>8)
	pixel[1] = saturate(int(pixel[1]) + int(c.G)*level>>8)
	pixel[2] = saturate(int(pixel[2]) + int(c.B)*level>>8)
}

// glowAt adds light at a position between LEDs, shared among the four round it.
func glowAt(f *frame.Frame, x, y float32, c frame.Color, level float32) {
	if x < 0 || y < 0 || x > frame.Width-1 || y > frame.Height-1 {
		return
	}
	left, top := int(x), int(y)
	fx, fy := x-float32(left), y-float32(top)
	glow(f, left, top, c, int(level*(1-fx)*(1-fy)))
	glow(f, left+1, top, c, int(level*fx*(1-fy)))
	glow(f, left, top+1, c, int(level*(1-fx)*fy))
	glow(f, left+1, top+1, c, int(level*fx*fy))
}

// lay covers one LED with a colour, by the share cover out of 256.
func lay(f *frame.Frame, x, y int, c frame.Color, cover int) {
	if uint(x) >= frame.Width || uint(y) >= frame.Height {
		return
	}
	at := (y*frame.Width + x) * 3
	pixel := f.Pix[at : at+3 : at+3]
	keep := 256 - cover
	pixel[0] = uint8((int(pixel[0])*keep + int(c.R)*cover) >> 8)
	pixel[1] = uint8((int(pixel[1])*keep + int(c.G)*cover) >> 8)
	pixel[2] = uint8((int(pixel[2])*keep + int(c.B)*cover) >> 8)
}

// scaled is a colour at a level of 256, or brighter than it is at more.
func scaled(c frame.Color, level int) frame.Color {
	return frame.Color{R: saturate(int(c.R) * level >> 8), G: saturate(int(c.G) * level >> 8), B: saturate(int(c.B) * level >> 8)}
}

// mixed is the colour a share of the way from one to another, from 0 to 1.
func mixed(from, to frame.Color, share float32) frame.Color {
	mix := func(a, b uint8) uint8 { return uint8(float32(a) + (float32(b)-float32(a))*share) }
	return frame.Color{R: mix(from.R, to.R), G: mix(from.G, to.G), B: mix(from.B, to.B)}
}

// flare adds the light of a four-pointed star, the shape of the ones in the logo, reach LEDs from its heart to
// the end of a point. The heart itself is left to whatever flares.
func flare(f *frame.Frame, x, y, reach float32, c frame.Color, level float32) {
	for out := float32(1); out < reach; out++ {
		falloff := 1 - out/reach
		arm := level * falloff * falloff
		glowAt(f, x+out, y, c, arm)
		glowAt(f, x-out, y, c, arm)
		glowAt(f, x, y+out, c, arm)
		glowAt(f, x, y-out, c, arm)
		// The diagonals only round off the heart: any longer and the star has eight points
		if out*4 < reach && out < 3 {
			glowAt(f, x+out, y+out, c, arm*0.6)
			glowAt(f, x-out, y+out, c, arm*0.6)
			glowAt(f, x+out, y-out, c, arm*0.6)
			glowAt(f, x-out, y-out, c, arm*0.6)
		}
	}
}

// ease goes from 0 to 1 with the value, slowly at both ends.
func ease(value float32) float32 {
	value = clampUnit(value)
	return value * value * (3 - 2*value)
}

// surge rises over the first ticks and takes the rest of the whole to die away.
func surge(since, rise, whole int) float32 {
	return ease(float32(since+1)/float32(rise)) * (1 - ease(float32(since-rise)/float32(whole-rise)))
}

// wholeTurn is a turn in the units of angles that change every frame, so that their sines are looked up.
const wholeTurn = 1024

var sines = func() (table [wholeTurn]float32) {
	for index := range table {
		table[index] = float32(math.Sin(2 * math.Pi * float64(index) / wholeTurn))
	}
	return table
}()

func sinTurn(angle int) float32 { return sines[angle&(wholeTurn-1)] }
func cosTurn(angle int) float32 { return sines[(angle+wholeTurn/4)&(wholeTurn-1)] }

// breath swells and sinks between 0 and 1 once in every period of steps.
func breath(step uint64, period int) float32 {
	return 0.5 - 0.5*cosTurn(int(step%uint64(period))*wholeTurn/period)
}

// stamp is a small picture, printed whole and at full level wherever it is wanted.
type stamp struct {
	width, height int
	pixels        []stampPixel
}

type stampPixel struct {
	x, y int8
	c    frame.Color
}

// newStamp makes a stamp of rows of characters, each naming an ink, with '.' for what is left as it was. It
// panics on a mistake in the picture, which is part of the source.
func newStamp(inks map[byte]frame.Color, rows ...string) *stamp {
	made := &stamp{width: len(rows[0]), height: len(rows)}
	for y, row := range rows {
		if len(row) != made.width {
			panic(fmt.Sprintf("the picture %q has rows of different widths", rows))
		}
		for x := range len(row) {
			if row[x] == '.' {
				continue
			}
			ink, known := inks[row[x]]
			if !known {
				panic(fmt.Sprintf("the picture %q has no ink for %q", rows, row[x]))
			}
			made.pixels = append(made.pixels, stampPixel{int8(x), int8(y), ink})
		}
	}
	return made
}

// draw prints the stamp with its top left LED at (x, y).
func (s *stamp) draw(f *frame.Frame, x, y int) {
	for _, pixel := range s.pixels {
		f.Set(x+int(pixel.x), y+int(pixel.y), pixel.c)
	}
}

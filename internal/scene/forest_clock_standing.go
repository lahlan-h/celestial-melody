package scene

import (
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// standingClock is the forest clock as it stands on the panel. The forest behind it moves in every frame, but the
// lettering and where its shade falls change at most once a second, so they are worked out then and kept.
type standingClock struct {
	workedOut bool
	reading   clockReading

	// The LEDs that are lettering, and the ones in its shade that are not. Only the first of each are in use.
	lettering      [frame.Width * frame.Height]letteringLED
	shaded         [frame.Width * frame.Height]shadedLED
	letteringCount int
	shadedCount    int
}

// letteringLED and shadedLED name an LED by where its colour begins in the frame's bytes.
type letteringLED struct {
	at    uint16
	color frame.Color
}

type shadedLED struct {
	at uint16
	// depth is how much of the full shade falls here, out of 256.
	depth uint16
}

// clockReading is everything that the clock's lettering depends on.
type clockReading struct {
	look                   ForestClock
	synced, twentyFourHour bool
	second                 int64
	zone                   *time.Location
}

// draw writes the time over the forest, where and how the owner wants it.
func (c *standingClock) draw(f *frame.Frame, in *Inputs) {
	reading := clockReading{in.Forest.Clock, in.ClockSynced, in.TwentyFourHour, in.Now.Unix(), in.Now.Location()}
	if !c.workedOut || reading != c.reading {
		c.workOut(in)
		c.workedOut, c.reading = true, reading
	}
	for _, led := range c.shaded[:c.shadedCount] {
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		red, green, blue := uint32(pixel[0]), uint32(pixel[1]), uint32(pixel[2])
		left := 256 - shadeLosses[uint8(max(red, green, blue))]*uint32(led.depth)>>8
		pixel[0], pixel[1], pixel[2] = uint8(red*left>>8), uint8(green*left>>8), uint8(blue*left>>8)
	}
	for _, led := range c.lettering[:c.letteringCount] {
		pixel := f.Pix[led.at : led.at+3 : led.at+3]
		pixel[0], pixel[1], pixel[2] = led.color.R, led.color.G, led.color.B
	}
}

func (c *standingClock) workOut(in *Inputs) {
	layout := layOutForestClock(in)
	var written frame.Frame
	var shade shadeMap
	for index := range layout.parts[:layout.count] {
		part := &layout.parts[index]
		part.draw(&written)
		shade.castBy(part)
	}

	c.letteringCount, c.shadedCount = 0, 0
	for y := range frame.Height {
		for x := range frame.Width {
			at := uint16((y*frame.Width + x) * 3)
			if color := written.At(x, y); color != (frame.Color{}) {
				c.lettering[c.letteringCount] = letteringLED{at, color}
				c.letteringCount++
			} else if depth := shade[y][x]; depth > 0 {
				c.shaded[c.shadedCount] = shadedLED{at, depth}
				c.shadedCount++
			}
		}
	}
}

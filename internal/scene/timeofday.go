package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// timeColor is the colour of the time, the warmest and brightest thing that is written.
var timeColor = frame.Color{R: 255, G: 232, B: 200}

// timeOfDay is a time as it is written.
type timeOfDay struct {
	figures phrase
	// half is "AM" or "PM", and empty on a 24-hour clock or while the time is not known.
	half string
}

func writeTime(hour, minute int, twentyFourHour bool) timeOfDay {
	var written timeOfDay
	if twentyFourHour {
		written.figures.addTwoFigures(hour)
	} else {
		written.half = "AM"
		if hour >= 12 {
			written.half = "PM"
		}
		written.figures.addNumber((hour+11)%12 + 1)
	}
	written.figures.add(":")
	written.figures.addTwoFigures(minute)
	return written
}

// timeNow is the time as the owner reads it, and dashes until the clock has been set.
func timeNow(in *Inputs) timeOfDay {
	if !in.ClockSynced {
		var unknown timeOfDay
		unknown.figures.add("==:==")
		return unknown
	}
	return writeTime(in.Now.Hour(), in.Now.Minute(), in.TwentyFourHour)
}

// halfGap is the dark columns between the figures and AM or PM.
const halfGap = 2

// largeWidth is how many columns drawLarge takes.
func (t *timeOfDay) largeWidth() int {
	width := largeFace.width(t.figures.text())
	if t.half != "" {
		width += halfGap + compactFace.width(t.half)
	}
	return width
}

// drawLarge writes the time in large figures, with a small AM or PM after them on the same baseline.
func (t *timeOfDay) drawLarge(f *frame.Frame, x, y int, c frame.Color) {
	largeFace.draw(f, x, y, t.figures.text(), c)
	if t.half != "" {
		compactFace.draw(f, x+largeFace.width(t.figures.text())+halfGap, y+largeHeight-TextHeight, t.half, c)
	}
}

// shownTemperature rounds to the nearest whole degree of the owner's unit, halves away from zero.
func shownTemperature(celsius float64, fahrenheit bool) int {
	if fahrenheit {
		celsius = celsius*9/5 + 32
	}
	return int(math.Round(celsius))
}

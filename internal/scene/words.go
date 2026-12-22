package scene

import (
	"math"
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// The colours of everything that is written, the same on every screen.
var (
	textColor   = frame.Color{R: 255, G: 244, B: 225}
	quietColor  = frame.Color{R: 150, G: 165, B: 200}
	accentColor = frame.Color{R: 255, G: 190, B: 80}
	highColor   = frame.Color{R: 255, G: 150, B: 80}
	lowColor    = frame.Color{R: 100, G: 170, B: 255}
)

// settingClockText stands where the date would, until the time has come from the network.
const settingClockText = "Setting clock"

// shortText is room for a time, a temperature or a date, written without allocating.
type shortText [16]byte

// appendTime writes a time as the owner reads it, or as dashes while it is not known.
func appendTime(text []byte, at time.Time, known, twentyFourHour bool) []byte {
	if !known {
		return append(text, "--:--"...)
	}
	hour, minute := at.Hour(), at.Minute()
	if !twentyFourHour {
		hour = (hour+11)%12 + 1
	}
	if hour >= 10 || twentyFourHour {
		text = append(text, byte('0'+hour/10))
	}
	return append(text, byte('0'+hour%10), ':', byte('0'+minute/10), byte('0'+minute%10))
}

// appendTemperature writes a temperature in whole degrees of the owner's unit, without the degree sign.
func appendTemperature(text []byte, celsius float64, fahrenheit bool) []byte {
	degrees := celsius
	if fahrenheit {
		degrees = celsius*9/5 + 32
	}
	return strconv.AppendInt(text, int64(math.Round(degrees)), 10)
}

// drawCentred writes one line of the reading face in the middle of the panel.
func drawCentred(f *frame.Frame, y int, text string, color frame.Color) {
	inked := font.Reading.Width(text) - font.Gap
	font.Reading.Draw(f, (frame.Width-inked)/2, y, text, color)
}

// drawShortDate writes the date on one line, such as "Tue 22 Dec".
func drawShortDate(f *frame.Frame, y int, in *Inputs) {
	if !in.ClockSynced {
		drawCentred(f, y, settingClockText, quietColor)
		return
	}
	var space shortText
	text := append(space[:0], in.Now.Weekday().String()[:3]...)
	text = append(text, ' ')
	text = strconv.AppendInt(text, int64(in.Now.Day()), 10)
	text = append(text, ' ')
	text = append(text, in.Now.Month().String()[:3]...)
	drawCentred(f, y, string(text), quietColor)
}

// drawHighAndLow writes the day's highest and lowest temperature, each behind an arrow, in the middle of the
// columns from left to right.
func drawHighAndLow(f *frame.Frame, left, right, y int, face *font.Face, in *Inputs) {
	const arrowWidth, arrowGap, between = 5, 2, 5

	var highSpace, lowSpace shortText
	high := appendTemperature(highSpace[:0], in.Weather.High, in.Fahrenheit)
	low := appendTemperature(lowSpace[:0], in.Weather.Low, in.Fahrenheit)

	width := 2*(arrowWidth+arrowGap) + between +
		face.Width(string(high)) + face.Width(string(low)) - 2*font.Gap
	x := left + (right-left-width)/2

	for row := range 3 {
		f.FillRect(x+2-row, y+1+row, 1+2*row, 1, highColor)
	}
	x += arrowWidth + arrowGap
	x += face.Draw(f, x, y, string(high), textColor) - font.Gap + between
	for row := range 3 {
		f.FillRect(x+row, y+1+row, arrowWidth-2*row, 1, lowColor)
	}
	x += arrowWidth + arrowGap
	face.Draw(f, x, y, string(low), textColor)
}

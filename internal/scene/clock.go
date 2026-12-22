package scene

import (
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// clockWeather is the screen the display shows most: the time, the date and the weather at a glance.
type clockWeather struct{}

func (clockWeather) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	if in.Weather == nil {
		drawTime(f, 11, in)
		drawLongDate(f, 40, in)
		return
	}

	drawTime(f, 4, in)
	drawShortDate(f, 30, in)
	WeatherIcon(in.Weather.Condition, in.Weather.IsDay, in.Tick, f, 2, 40)
	drawTemperature(f, 27, 62, 41, smallNumerals, in)
	drawHighAndLow(f, 27, 62, 55, font.Small, in)
}

// clock is the info card of the time, the date and a greeting.
type clock struct{}

func (clock) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	first, second := greeting(in)
	drawCentred(f, 3, first, accentColor)
	drawCentred(f, 13, second, accentColor)
	drawTime(f, 26, in)
	drawShortDate(f, 53, in)
}

// greeting returns the two lines that suit the time of day. Before the time is known it does not guess.
func greeting(in *Inputs) (first, second string) {
	if !in.ClockSynced {
		return "Hello", "there"
	}
	switch hour := in.Now.Hour(); {
	case hour < 5 || hour >= 22:
		return "Good", "night"
	case hour < 12:
		return "Good", "morning"
	case hour < 18:
		return "Good", "afternoon"
	default:
		return "Good", "evening"
	}
}

// drawTime writes the time in the clock's own numerals across the middle of the panel, in the colours of the
// sky at that hour.
func drawTime(f *frame.Frame, y int, in *Inputs) {
	var space shortText
	text := appendTime(space[:0], in.Now, in.ClockSynced, in.TwentyFourHour)

	top, bottom := quietColor, quietColor
	if in.ClockSynced {
		top, bottom = skyColors(in.Now)
	}
	clockNumerals.draw(f, (frame.Width-clockNumerals.width(text))/2, y, text, top, bottom)
}

// drawLongDate writes the weekday, and under it the day and the month.
func drawLongDate(f *frame.Frame, y int, in *Inputs) {
	if !in.ClockSynced {
		drawCentred(f, y, settingClockText, quietColor)
		return
	}
	drawCentred(f, y, in.Now.Weekday().String(), textColor)

	var space shortText
	text := strconv.AppendInt(space[:0], int64(in.Now.Day()), 10)
	text = append(text, ' ')
	text = append(text, in.Now.Month().String()...)
	drawCentred(f, y+11, string(text), quietColor)
}

// skyHours are the colours the numerals take through the day: overhead at their top, the horizon at their
// bottom. Between two hours they change little by little.
var skyHours = [...]struct {
	hour        int
	top, bottom frame.Color
}{
	{0, frame.Color{R: 150, G: 165, B: 255}, frame.Color{R: 90, G: 80, B: 220}},
	{5, frame.Color{R: 150, G: 165, B: 255}, frame.Color{R: 120, G: 80, B: 220}},
	{7, frame.Color{R: 255, G: 225, B: 190}, frame.Color{R: 255, G: 110, B: 120}},
	{10, frame.Color{R: 255, G: 250, B: 235}, frame.Color{R: 255, G: 185, B: 70}},
	{16, frame.Color{R: 255, G: 250, B: 235}, frame.Color{R: 255, G: 185, B: 70}},
	{19, frame.Color{R: 255, G: 205, B: 130}, frame.Color{R: 255, G: 70, B: 90}},
	{21, frame.Color{R: 190, G: 170, B: 255}, frame.Color{R: 130, G: 70, B: 210}},
	{24, frame.Color{R: 150, G: 165, B: 255}, frame.Color{R: 90, G: 80, B: 220}},
}

func skyColors(at time.Time) (top, bottom frame.Color) {
	minutes := at.Hour()*60 + at.Minute()
	next := 1
	for skyHours[next].hour*60 <= minutes {
		next++
	}
	before, after := &skyHours[next-1], &skyHours[next]
	passed := uint8(255 * (minutes - before.hour*60) / ((after.hour - before.hour) * 60))
	return frame.Mix(before.top, after.top, passed), frame.Mix(before.bottom, after.bottom, passed)
}

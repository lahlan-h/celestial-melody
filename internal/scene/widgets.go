package scene

import (
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// Every widget fits a box of this size, whatever it has to say. The box is not filled: its first line may
// be the whole width, but a second line or a picture is narrower, so that a widget nests in the corner that
// the outermost orbit leaves.
const (
	WidgetWidth  = 17
	WidgetHeight = 11
)

// secondLine is the row of the box where the lower of two lines begins.
const secondLine = WidgetHeight - TextHeight

// corner is one of the panel's four, in the order of PlanetsLook.Corners.
type corner uint8

const (
	topLeft corner = iota
	topRight
	bottomLeft
	bottomRight
)

func (c corner) isRight() bool  { return c == topRight || c == bottomRight }
func (c corner) isBottom() bool { return c == bottomLeft || c == bottomRight }

// left is where something of the given width begins, against the panel's edge.
func (c corner) left(width int) int {
	if c.isRight() {
		return frame.Width - width
	}
	return 0
}

// top is where something of the given height begins, against the panel's edge.
func (c corner) top(height int) int {
	if c.isBottom() {
		return frame.Height - height
	}
	return 0
}

// The colours of what is written in the corners.
var (
	widgetColor     = frame.Color{R: 118, G: 162, B: 192}
	widgetHighColor = frame.Color{R: 255, G: 140, B: 40}
	widgetLowColor  = frame.Color{R: 72, G: 150, B: 255}
)

var weekdays = [7]string{"SUN", "MON", "TUE", "WED", "THU", "FRI", "SAT"}

var (
	horizonInks = map[byte]frame.Color{'y': {R: 255, G: 176, B: 56}, 'o': {R: 224, G: 92, B: 20}, 'h': {R: 70, G: 110, B: 150}}
	// An arrow's head goes up from the horizon, or down below it
	risingSun  = newStamp(horizonInks, "..y..", ".yyy.", "yyyyy", ".....", "hhhhh")
	settingSun = newStamp(horizonInks, "hhhhh", ".....", "ooooo", ".ooo.", "..o..")
)

var (
	bookInks = map[byte]frame.Color{'p': {R: 196, G: 176, B: 255}, 'c': {R: 255, G: 190, B: 72}, 'g': {R: 28, G: 130, B: 72},
		'b': {R: 196, G: 172, B: 128}}
	// An open flower for the books that were read, the book itself for how far they have come, and a bud for those
	// that are still to open
	widgetBloom = newStamp(bookInks, ".p.p.", "ppppp", ".pcp.", "ppppp", ".p.p.")
	widgetBook  = newStamp(bookInks, "bbb.bbb", "b..b..b", "b..b..b", "bb.b.bb", "..bbb..")
	widgetBud   = newStamp(bookInks, "..p..", ".ppp.", ".gpg.", "g.g.g", ".ggg.")
)

// DrawWidget draws a widget alone, in the box of WidgetWidth by WidgetHeight at the frame's top left. One that
// has nothing true to say draws nothing.
func DrawWidget(f *frame.Frame, widget Widget, in *Inputs) { drawWidget(f, topLeft, widget, in) }

// drawWidget draws a corner's widget against the panel's edges. One that has nothing true to say is left dark.
func drawWidget(f *frame.Frame, place corner, widget Widget, in *Inputs) {
	switch widget {
	case WidgetDate:
		if in.ClockSynced {
			var day phrase
			day.addNumber(in.Now.Day())
			place.drawLines(f, weekdays[in.Now.Weekday()], widgetColor, day.text(), widgetColor)
		}
	case WidgetMoon:
		if in.ClockSynced {
			drawMoon(f, place.left(moonSize), place.top(moonSize), moonElongation(in.Now), in.Southern)
		}
	case WidgetTemperature:
		if in.Weather != nil {
			temperature := writeTemperature(in.Weather.Temperature, in.Fahrenheit)
			text := temperature.text()
			compactFace.draw(f, place.left(compactFace.width(text)), place.top(TextHeight), text, widgetColor)
		}
	case WidgetWeather:
		if in.Weather != nil {
			DrawSign(f, place.left(SignSize), place.top(SignSize), in.Weather.Condition, in.Weather.IsDay)
		}
	case WidgetHighLow:
		if in.Weather != nil {
			// Without degree signs, which would push the second line into Saturn's way
			var high, low phrase
			high.addNumber(shownTemperature(in.Weather.High, in.Fahrenheit))
			low.addNumber(shownTemperature(in.Weather.Low, in.Fahrenheit))
			place.drawLines(f, high.text(), widgetHighColor, low.text(), widgetLowColor)
		}
	case WidgetSunrise:
		if in.Weather != nil {
			place.drawSunTime(f, in.Weather.Sunrise, risingSun, in)
		}
	case WidgetSunset:
		if in.Weather != nil {
			place.drawSunTime(f, in.Weather.Sunset, settingSun, in)
		}
	case WidgetBooksRead:
		if in.Books != nil {
			place.drawBooks(f, in.Books.Read, "", widgetBloom)
		}
	case WidgetBooksTarget:
		if in.Books != nil && in.Books.Target > 0 {
			// Once the target is met all of it is read, and 200% would not keep clear of the time
			place.drawBooks(f, min(in.Books.Read*100/in.Books.Target, 100), "%", widgetBook)
		}
	case WidgetBooksLeft:
		if in.Books != nil && in.Books.Target > 0 {
			place.drawBooks(f, max(0, in.Books.Target-in.Books.Read), "", widgetBud)
		}
	}
}

func (c corner) drawLines(f *frame.Frame, upper string, upperColor frame.Color, lower string, lowerColor frame.Color) {
	top := c.top(WidgetHeight)
	compactFace.draw(f, c.left(compactFace.width(upper)), top, upper, upperColor)
	compactFace.draw(f, c.left(compactFace.width(lower)), top+secondLine, lower, lowerColor)
}

// drawSunTime writes one of today's times over a picture of what happens then. The picture says which half of
// the day it is, so no AM or PM is needed, and the clock beside it keeps its distance. Until the clock has
// been set nobody knows which day is today.
func (c corner) drawSunTime(f *frame.Frame, when time.Time, picture *stamp, in *Inputs) {
	if when.IsZero() || !in.ClockSynced {
		return
	}
	when = when.In(in.Now.Location())
	written := writeTime(when.Hour(), when.Minute(), in.TwentyFourHour)
	figures, top := written.figures.text(), c.top(WidgetHeight)
	compactFace.draw(f, c.left(compactFace.width(figures)), top, figures, widgetColor)
	picture.draw(f, c.left(picture.width), top+secondLine)
}

// drawBooks writes a number of the year's reading over a picture of what it counts.
func (c corner) drawBooks(f *frame.Frame, number int, unit string, picture *stamp) {
	var written phrase
	written.addNumber(number)
	written.add(unit)
	top := c.top(WidgetHeight)
	compactFace.draw(f, c.left(compactFace.width(written.text())), top, written.text(), widgetColor)
	picture.draw(f, c.left(picture.width), top+secondLine)
}

// writeTemperature writes whole degrees of the owner's unit, with the degree sign.
func writeTemperature(celsius float64, fahrenheit bool) phrase {
	var written phrase
	written.addNumber(shownTemperature(celsius, fahrenheit))
	written.add("°")
	return written
}

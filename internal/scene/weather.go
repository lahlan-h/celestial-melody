package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// weather is the info card of the weather now. Without any it is black, and the app leaves it out.
type weather struct{}

func (weather) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	if in.Weather == nil {
		return
	}
	WeatherIcon(in.Weather.Condition, in.Weather.IsDay, in.Tick, f, 2, 5)

	const left, right = 26, 63
	// Three figures, or two below zero, are too wide for the large numerals
	if temperatureWidth(clockNumerals, in) <= right-left {
		drawTemperature(f, left, right, 5, clockNumerals, in)
	} else {
		drawTemperature(f, left, right, 11, smallNumerals, in)
	}

	drawCentred(f, 34, conditionWords[in.Weather.Condition], textColor)
	drawHighAndLow(f, 0, frame.Width, 50, font.Reading, in)
}

// conditionWords all fit one line of the reading face.
var conditionWords = [...]string{
	sky.Clear:        "Clear",
	sky.PartlyCloudy: "Partly cloudy",
	sky.Cloudy:       "Cloudy",
	sky.Fog:          "Fog",
	sky.Drizzle:      "Drizzle",
	sky.Rain:         "Rain",
	sky.HeavyRain:    "Heavy rain",
	sky.Sleet:        "Sleet",
	sky.Snow:         "Snow",
	sky.Thunderstorm: "Thunderstorm",
}

// drawTemperature writes the temperature now in the middle of the columns from left to right.
func drawTemperature(f *frame.Frame, left, right, y int, face *numerals, in *Inputs) {
	var space shortText
	text := appendTemperatureNow(space[:0], in)
	face.draw(f, left+(right-left-face.width(text))/2, y, text, textColor, textColor)
}

func temperatureWidth(face *numerals, in *Inputs) int {
	var space shortText
	return face.width(appendTemperatureNow(space[:0], in))
}

func appendTemperatureNow(text []byte, in *Inputs) []byte {
	return append(appendTemperature(text, in.Weather.Temperature, in.Fahrenheit), degreeSign)
}

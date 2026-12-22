package scene

import (
	"math"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// melbourne is a fixed zone, so that the tests need no zone files.
var melbourne = time.FixedZone("AEDT", 11*60*60)

func at(hour, minute int) time.Time {
	return time.Date(2026, time.December, 22, hour, minute, 0, 0, melbourne)
}

func weatherOf(condition sky.Condition, isDay bool, now, high, low float64) *Weather {
	return &Weather{
		Condition: condition, IsDay: isDay, Temperature: now, High: high, Low: low,
		// As the weather service's times arrive: the same moments, in another zone
		Sunrise: at(5, 54).UTC(), Sunset: at(20, 42).UTC(),
	}
}

var (
	shortQuote  = Quote{"Be here now.", "Ram Dass"}
	middleQuote = Quote{"The stars don’t look bigger, but they do look brighter.", "Sally Ride"}
	longQuote   = Quote{
		"For small creatures such as we, the vastness is bearable only through love; and what is essential, " +
			"as the fox once said to the little prince, is invisible to the eye forever.",
		"Antoine de Saint-Exupéry",
	}
)

// fixture is a moment that scenes are drawn at.
type fixture struct {
	name   string
	inputs Inputs
}

func (f fixture) at(tick uint64) *Inputs {
	inputs := f.inputs
	inputs.Tick, inputs.TicksPerSecond = tick, testTicksPerSecond
	return &inputs
}

var (
	morningClear = fixture{"morning-clear", Inputs{
		Now: at(9, 41), ClockSynced: true, Weather: weatherOf(sky.Clear, true, 21.4, 28, 14)}}
	nightRain = fixture{"night-rain", Inputs{
		Now: at(23, 58), ClockSynced: true, TwentyFourHour: true,
		Weather: weatherOf(sky.Rain, false, 9.6, 17, 8)}}
	noWeather = fixture{"no-weather", Inputs{
		Now: at(20, 6), ClockSynced: true, TwentyFourHour: true}}
	notSynced = fixture{"not-synced", Inputs{
		Now: time.Unix(0, 0).In(melbourne), Weather: weatherOf(sky.Cloudy, true, 17, 19, 11)}}
	notSyncedNoWeather = fixture{"not-synced-no-weather", Inputs{Now: time.Unix(0, 0).In(melbourne)}}
	fahrenheit         = fixture{"fahrenheit", Inputs{
		Now: at(12, 30), ClockSynced: true, Fahrenheit: true,
		Weather: weatherOf(sky.PartlyCloudy, true, 40, 42, 24)}}
	freezing = fixture{"freezing", Inputs{
		Now: at(7, 11), ClockSynced: true, Weather: weatherOf(sky.Snow, true, -12.2, -4, -18)}}
	storm = fixture{"storm", Inputs{
		Now: at(19, 28), ClockSynced: true, Weather: weatherOf(sky.Thunderstorm, true, 24, 31, 19)}}

	quoteShort  = fixture{"short", Inputs{Quote: shortQuote}}
	quoteMiddle = fixture{"middle", Inputs{Quote: middleQuote}}
	quoteLong   = fixture{"long", Inputs{Quote: longQuote}}

	photoPlain = fixture{"none", Inputs{Photo: demoPhoto()}}
	photoClock = fixture{"clock", Inputs{
		Photo: demoPhoto(), PhotoOverlay: OverlayClock, Now: at(9, 41), ClockSynced: true}}
	photoWeather = fixture{"clock-weather", Inputs{
		Photo: demoPhoto(), PhotoOverlay: OverlayClockWeather, Now: at(12, 34), ClockSynced: true,
		Weather: weatherOf(sky.PartlyCloudy, true, 21.4, 28, 14)}}
	photoWhite = fixture{"clock-weather-on-white", Inputs{
		Photo: whitePhoto(), PhotoOverlay: OverlayClockWeather, Now: at(23, 58), ClockSynced: true,
		TwentyFourHour: true, Weather: weatherOf(sky.Rain, false, -12, 28, 14)}}
	photoMissing = fixture{"missing", Inputs{PhotoOverlay: OverlayClock, Now: at(9, 41), ClockSynced: true}}

	playing   = fixture{"playing", Inputs{Track: &Track{Title: "Song", Playing: true, Cover: demoCover}}}
	paused    = fixture{"paused", Inputs{Track: &Track{Title: "Song", Cover: demoCover}}}
	noCover   = fixture{"no-cover", Inputs{Track: &Track{Title: "Song", Playing: true}}}
	nothingOn = fixture{"nothing", Inputs{}}
)

func whitePhoto() *frame.Frame {
	picture := &frame.Frame{}
	picture.Fill(white)
	return picture
}

// demoPhoto is a sunset over the sea: bright and dark, smooth and busy, behind the overlay.
func demoPhoto() *frame.Frame {
	picture := &frame.Frame{}
	for y := range frame.Height {
		for x := range frame.Width {
			color := frame.Mix(frame.Color{R: 60, G: 50, B: 140}, frame.Color{R: 255, G: 150, B: 90}, uint8(y*6))
			if math.Hypot(float64(x)-40, float64(y)-34) < 9 {
				color = frame.Color{R: 255, G: 240, B: 190}
			}
			if y >= 40 {
				color = frame.Color{R: 30, G: 60, B: 110}
				if (x*7+y*13)%11 < 3 || (x > 34 && x < 46 && y%2 == 0) {
					color = frame.Color{R: 250, G: 200, B: 150}
				}
			}
			picture.Set(x, y, color)
		}
	}
	return picture
}

var demoCover = makeCover(func(x, y int) frame.Color {
	fromCentre := math.Hypot(float64(x)-63.5, float64(y)-63.5)
	switch {
	case y > 84 && y < 94 && x > 20 && x < 108 && x/4%3 != 0:
		return white
	case math.Hypot(float64(x)-84, float64(y)-44) < 18:
		return frame.Color{R: 255, G: 170, B: 60}
	case y > 70:
		return frame.Color{R: 20, G: 90, B: 110}
	case int(fromCentre)%16 < 2:
		return frame.Color{R: 240, G: 90, B: 120}
	default:
		return frame.Color{R: 90, G: 30, B: 110}
	}
})

func makeCover(colorOf func(x, y int) frame.Color) *Cover {
	cover := &Cover{}
	for y := range CoverSize {
		for x := range CoverSize {
			color := colorOf(x, y)
			copy(cover.Pix[(y*CoverSize+x)*3:], []uint8{color.R, color.G, color.B})
		}
	}
	return cover
}

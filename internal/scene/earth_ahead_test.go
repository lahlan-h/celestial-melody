package scene

import (
	"fmt"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// aheadLabels are the shortest and the widest, for an hour and for a day.
var aheadLabels = []string{"+1h", "+2h", "+24h", "+1d", "+6d"}

// aheadMoments are looked at from a clock that says something else than the forecast.
func aheadMoments() []fixture {
	ahead := func(name, label string, weather *Weather, fahrenheit bool) fixture {
		weather.Ahead = label
		return fixture{name, Inputs{Now: at(14, 8), ClockSynced: true, Fahrenheit: fahrenheit, Weather: weather}}
	}
	return []fixture{
		ahead("clear-day-2h", "+2h", weatherOf(sky.Clear, true, 24.3, 31, 17), false),
		ahead("clear-night-24h", "+24h", weatherOf(sky.Clear, false, 9.3, 12, 7), false),
		ahead("partly-cloudy-day-1d", "+1d", weatherOf(sky.PartlyCloudy, true, 31, 31, 17), false),
		ahead("snow-day-2h", "+2h", weatherOf(sky.Snow, true, -22.2, -4, -28), false),
		ahead("snow-night-24h", "+24h", weatherOf(sky.Snow, false, -22.2, -4, -28), false),
		ahead("thunderstorm-day-1d", "+1d", weatherOf(sky.Thunderstorm, true, 42.2, 43, 26), true),
		ahead("thunderstorm-night-24h", "+24h", weatherOf(sky.Thunderstorm, false, 42.2, 43, 26), true),
	}
}

func TestTheEarthWithALabelDrawsItsGoldenFrames(t *testing.T) {
	for _, moment := range aheadMoments() {
		for _, tick := range []uint64{4, 100} {
			name := fmt.Sprintf("earth-ahead-%s-%04d", moment.name, tick)
			t.Run(name, func(t *testing.T) {
				frametest.Golden(t, name, drawMoment(t, "earth", moment, tick))
			})
		}
	}
}

// withoutLabel is the same moment as live weather.
func withoutLabel(moment fixture) fixture {
	weather := *moment.inputs.Weather
	weather.Ahead = ""
	moment.inputs.Weather = &weather
	return moment
}

// The label is all that a forecast adds to the picture, and it stands on nothing that is lit at any time. The
// stars are left out: one that would crowd the label makes way for it, which the stars' own tests cover.
func TestTheLabelCoversNothingAndIsAllThatAForecastAdds(t *testing.T) {
	made := withoutStars(t)
	for _, condition := range sky.All() {
		for _, isDay := range []bool{true, false} {
			for _, text := range aheadLabels {
				// The widest temperatures there are, of either unit
				for _, celsius := range []float64{-28, 48} {
					weather := weatherOf(condition, isDay, celsius, 0, 0)
					weather.Ahead = text
					moment := fixture{condition.String(), Inputs{Now: at(14, 8), ClockSynced: true, Fahrenheit: celsius > 0,
						Weather: weather}}
					var label frame.Frame
					DrawText(&label, 0, secondLine, text, aheadColor)

					var live, ahead frame.Frame
					for tick := uint64(0); tick < 300; tick += 7 {
						made.Draw(&live, withoutLabel(moment).at(tick))
						made.Draw(&ahead, moment.at(tick))
						for y := range frame.Height {
							for x := range frame.Width {
								want := live.At(x, y)
								if lit := label.At(x, y); lit != (frame.Color{}) {
									if want != (frame.Color{}) {
										t.Fatalf("%v, tick %d: %s covers (%d,%d)", condition, tick, text, x, y)
									}
									want = lit
								}
								if got := ahead.At(x, y); got != want {
									t.Fatalf("%v, tick %d: with %s (%d,%d) is %v, want %v", condition, tick, text, x, y, got, want)
								}
							}
						}
					}
				}
			}
		}
	}
}

// What is lit right beside a label could be taken for part of it.
func TestTheLabelStandsClearOfEverythingElse(t *testing.T) {
	made := newEarth()
	for _, moment := range aheadMoments() {
		width := TextWidth(moment.inputs.Weather.Ahead)
		if width > WidgetWidth {
			t.Errorf("%s: the label is %d wide", moment.name, width)
		}
		var picture frame.Frame
		for tick := range uint64(300) {
			made.Draw(&picture, moment.at(tick))
			for y := secondLine - 1; y <= secondLine+TextHeight; y++ {
				for x := range width + 1 {
					if color := picture.At(x, y); color != (frame.Color{}) && color != aheadColor {
						t.Fatalf("%s, tick %d: (%d,%d) beside the label is %v", moment.name, tick, x, y, color)
					}
				}
			}
		}
	}
}

func TestTheEarthWithALabelDoesNotAllocate(t *testing.T) {
	for _, moment := range aheadMoments() {
		t.Run(moment.name, func(t *testing.T) {
			var picture frame.Frame
			frametest.NoAllocations(t, 700, func() func() {
				made, inputs := newEarth(), moment.at(0)
				return func() {
					made.Draw(&picture, inputs)
					inputs.Tick++
				}
			})
		})
	}
}

// TestAheadContactSheet draws nothing unless it is asked to, as TestContactSheets.
func TestAheadContactSheet(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	page := frametest.Sheet{Columns: 4, DotPitch: 6}
	for _, moment := range aheadMoments() {
		page.Add(drawMoment(t, "earth", moment, 4))
	}
	page.Add(drawMoment(t, "earth", withoutLabel(aheadMoments()[0]), 4))
	page.Write(t, "earth-ahead")
}

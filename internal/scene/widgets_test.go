package scene

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

func TestEveryWidgetHasANameThatParsesBack(t *testing.T) {
	names, err := json.Marshal(Widgets())
	const want = `["none","date","temperature","weather","high-low","sunrise","sunset","moon",` +
		`"books-read","books-target","books-left"]`
	if err != nil || string(names) != want {
		t.Fatalf("the widgets are %s (%v), want %s", names, err, want)
	}
	var back []Widget
	if err := json.Unmarshal(names, &back); err != nil {
		t.Fatal(err)
	}
	for index, widget := range Widgets() {
		if back[index] != widget {
			t.Errorf("%v came back as %v", widget, back[index])
		}
	}
	if _, err := ParseWidget("quote"); err == nil {
		t.Error("ParseWidget accepted a name that is no widget")
	}
}

var widgetMoments = []fixture{
	{"evening", Inputs{Now: at(21, 41), ClockSynced: true, Southern: true, Weather: weatherOf(sky.Clear, false, 18.4, 27, 14),
		Books: NewBooks(9, 2, 24)}},
	{"twenty-four-hour", Inputs{Now: at(23, 58), ClockSynced: true, Southern: true, TwentyFourHour: true,
		Weather: weatherOf(sky.Rain, false, 9.6, 17, 8), Books: NewBooks(31, 0, 24)}},
	{"freezing", Inputs{Now: at(7, 11), ClockSynced: true, Southern: true, Weather: weatherOf(sky.Snow, true, -12.2, -4, -28),
		Books: NewBooks(0, 0, 0)}},
	{"heat", Inputs{Now: at(12, 30), ClockSynced: true, Fahrenheit: true, Weather: weatherOf(sky.PartlyCloudy, true, 42.2, 43, 24),
		Books: NewBooks(142, 1, 500)}},
}

// widgetsOf shows every widget but none, two to a row with one against each edge.
func widgetsOf(moment fixture) *frame.Frame {
	picture := &frame.Frame{}
	inputs := moment.at(0)
	for index, widget := range Widgets()[1:] {
		var alone frame.Frame
		DrawWidget(&alone, widget, inputs)
		for y := range WidgetHeight {
			for x := range WidgetWidth {
				picture.Set(2+index%2*32+x, 1+index/2*13+y, alone.At(x, y))
			}
		}
	}
	return picture
}

func TestTheWidgetsAreTheirGoldenPictures(t *testing.T) {
	for _, moment := range widgetMoments {
		t.Run(moment.name, func(t *testing.T) {
			frametest.Golden(t, "widgets-"+moment.name, widgetsOf(moment))
		})
	}
}

// extremes are the moments that make the widgets as wide as they get.
func extremes() []*Inputs {
	var all []*Inputs
	// The most that can be read, a target nobody has begun on and the most that can be left of one
	years := []*Books{NewBooks(999, 0, 1), NewBooks(0, 0, 500), NewBooks(499, 0, 500), NewBooks(500, 0, 500), NewBooks(888, 0, 888)}
	for _, celsius := range []float64{-40, -28.4, -12, -0.4, 0, 9, 18, 42.2, 53} {
		for _, fahrenheit := range []bool{false, true} {
			for _, twentyFourHour := range []bool{false, true} {
				for day := range 31 {
					now := time.Date(2026, time.December, 1+day, 22, 42, 0, 0, melbourne)
					weather := weatherOf(sky.Condition(day%10), day%2 == 0, celsius, celsius, celsius)
					weather.Sunrise, weather.Sunset = at(4+day%4, 28+day).UTC(), at(16+day%6, 28+day).UTC()
					all = append(all, &Inputs{Now: now, ClockSynced: true, Southern: day%3 > 0, Fahrenheit: fahrenheit,
						TwentyFourHour: twentyFourHour, Weather: weather, Books: years[day%len(years)]})
				}
			}
		}
	}
	return all
}

func TestEveryWidgetFitsItsBoxInEveryCorner(t *testing.T) {
	boxes := [...][2]int{
		topLeft: {0, 0}, topRight: {frame.Width - WidgetWidth, 0},
		bottomLeft: {0, frame.Height - WidgetHeight}, bottomRight: {frame.Width - WidgetWidth, frame.Height - WidgetHeight},
	}
	for _, in := range extremes() {
		for place, box := range boxes {
			for _, widget := range Widgets()[1:] {
				var picture frame.Frame
				drawWidget(&picture, corner(place), widget, in)
				if picture.IsBlack() {
					t.Fatalf("%v is blank", widget)
				}
				picture.FillRect(box[0], box[1], WidgetWidth, WidgetHeight, frame.Color{})
				if !picture.IsBlack() {
					t.Fatalf("%v leaves the box of corner %d at %v° (Fahrenheit %v), %s",
						widget, place, in.Weather.Temperature, in.Fahrenheit, in.Now)
				}
			}
		}
	}
}

func TestEveryNumberAndTimeFitsTheBox(t *testing.T) {
	for number := -40; number <= 130; number++ {
		written := writeTemperature(float64(number), false)
		if width := TextWidth(written.text()); width > WidgetWidth {
			t.Errorf("%s is %d wide", written.text(), width)
		}
	}
	for minute := range 24 * 60 {
		for _, twentyFourHour := range []bool{false, true} {
			written := writeTime(minute/60, minute%60, twentyFourHour)
			if width := TextWidth(written.figures.text()); width > WidgetWidth {
				t.Errorf("%s is %d wide", written.figures.text(), width)
			}
		}
	}
}

func TestAWidgetWithNothingTrueToSayStaysDark(t *testing.T) {
	known := map[string]struct {
		inputs Inputs
		lit    []Widget
	}{
		"no weather":               {noWeather.inputs, []Widget{WidgetDate, WidgetMoon}},
		"clock not set":            {notSynced.inputs, []Widget{WidgetTemperature, WidgetWeather, WidgetHighLow}},
		"neither":                  {notSyncedNoWeather.inputs, nil},
		"the sun stays up":         {Inputs{Weather: &Weather{}, Now: at(9, 0), ClockSynced: true}, []Widget{WidgetDate, WidgetTemperature, WidgetWeather, WidgetHighLow, WidgetMoon}},
		"everything but the books": {morningClear.inputs, Widgets()[1:WidgetBooksRead]},
		"no books and no target":   {Inputs{Books: NewBooks(0, 0, 0)}, []Widget{WidgetBooksRead}},
		"a target":                 {Inputs{Books: NewBooks(0, 0, 24)}, []Widget{WidgetBooksRead, WidgetBooksTarget, WidgetBooksLeft}},
	}
	for name, moment := range known {
		var lit []Widget
		for _, widget := range Widgets() {
			var picture frame.Frame
			if DrawWidget(&picture, widget, &moment.inputs); !picture.IsBlack() {
				lit = append(lit, widget)
			}
		}
		if len(lit) != len(moment.lit) {
			t.Errorf("%s: %v show, want %v", name, lit, moment.lit)
			continue
		}
		for index := range lit {
			if lit[index] != moment.lit[index] {
				t.Errorf("%s: %v show, want %v", name, lit, moment.lit)
			}
		}
	}
}

func TestTheBookWidgetsCountTowardsTheTarget(t *testing.T) {
	for _, year := range []struct {
		read, target int
		widget       Widget
		want         string
	}{
		{9, 24, WidgetBooksRead, "9"}, {9, 24, WidgetBooksTarget, "37%"}, {9, 24, WidgetBooksLeft, "15"},
		{24, 24, WidgetBooksTarget, "100%"}, {24, 24, WidgetBooksLeft, "0"},
		{31, 24, WidgetBooksTarget, "100%"}, {31, 24, WidgetBooksLeft, "0"},
		// It is not all of it until it is
		{499, 500, WidgetBooksTarget, "99%"},
	} {
		var drawn, written frame.Frame
		DrawWidget(&drawn, year.widget, &Inputs{Books: NewBooks(year.read, 0, year.target)})
		DrawText(&written, 0, 0, year.want, widgetColor)
		drawn.FillRect(0, secondLine, WidgetWidth, TextHeight, frame.Color{})
		if !drawn.Equal(&written) {
			t.Errorf("%v after %d of %d is not %s", year.widget, year.read, year.target, year.want)
		}
	}
}

// The weather service's times come in a zone of their own.
func TestTheSunsTimesAreInTheZoneOfTheClock(t *testing.T) {
	inputs := morningClear.inputs
	var fromElsewhere, fromHere frame.Frame
	DrawWidget(&fromElsewhere, WidgetSunset, &inputs)

	weather := *inputs.Weather
	weather.Sunset = at(20, 42)
	inputs.Weather = &weather
	DrawWidget(&fromHere, WidgetSunset, &inputs)
	if !fromElsewhere.Equal(&fromHere) {
		t.Error("the same sunset is written differently in another zone")
	}
	var written frame.Frame
	DrawText(&written, 0, 0, "8:42", widgetColor)
	settingSun.draw(&written, 0, secondLine)
	if !fromHere.Equal(&written) {
		t.Error("sunset at 20:42 is not written 8:42")
	}
}

func TestDrawingLetteringSignsAndWidgetsDoesNotAllocate(t *testing.T) {
	var picture frame.Frame
	moments := extremes()
	frametest.NoAllocations(t, len(moments), func() func() {
		index := 0
		return func() {
			inputs := moments[index]
			index++
			for place := topLeft; place <= bottomRight; place++ {
				for widget := WidgetNone; widget <= WidgetBooksLeft; widget++ {
					drawWidget(&picture, place, widget, inputs)
				}
			}
			now := timeNow(inputs)
			now.drawLarge(&picture, (frame.Width-now.largeWidth())/2, 50, timeColor)
			temperature := writeTemperature(inputs.Weather.Temperature, inputs.Fahrenheit)
			largeFace.draw(&picture, 0, 30, temperature.text(), timeColor)
			DrawText(&picture, 0, 20, "a line longer than thirty-two characters, *", timeColor)
		}
	})
}

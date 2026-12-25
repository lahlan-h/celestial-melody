package scene

import (
	"fmt"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

func TestEveryMinuteOfTheDayIsWrittenInBothModes(t *testing.T) {
	for minute := range 24 * 60 {
		// The clock's own way of writing it is the judge
		moment := at(minute/60, minute%60)

		full := writeTime(moment.Hour(), moment.Minute(), true)
		if want := moment.Format("15:04"); full.figures.text() != want || full.half != "" {
			t.Errorf("%s is written %s %s on a 24-hour clock", want, full.figures.text(), full.half)
		}
		halved := writeTime(moment.Hour(), moment.Minute(), false)
		if want := moment.Format("3:04 PM"); halved.figures.text()+" "+halved.half != want {
			t.Errorf("%s is written %s %s", want, halved.figures.text(), halved.half)
		}
		for _, written := range []timeOfDay{full, halved} {
			if width := written.largeWidth(); width > 34 {
				t.Errorf("%s %s is %d columns wide", written.figures.text(), written.half, width)
			}
		}
	}
}

func TestTheLargeTimeEndsWhereItSaysAndStandsOnOneBaseline(t *testing.T) {
	for _, twentyFourHour := range []bool{false, true} {
		written := writeTime(22, 48, twentyFourHour)
		var picture frame.Frame
		written.drawLarge(&picture, 0, 0, timeColor)
		right, bottom := 0, 0
		for y := range frame.Height {
			for x := range frame.Width {
				if picture.At(x, y) != (frame.Color{}) {
					right, bottom = max(right, x+1), max(bottom, y+1)
				}
			}
		}
		if right != written.largeWidth() || bottom != largeHeight {
			t.Errorf("24-hour %v: the time is %d by %d, want %d by %d", twentyFourHour, right, bottom, written.largeWidth(), largeHeight)
		}
	}
}

func TestATimeThatIsNotKnownIsDashes(t *testing.T) {
	for _, twentyFourHour := range []bool{false, true} {
		written := timeNow(&Inputs{Now: at(9, 41), TwentyFourHour: twentyFourHour})
		if written.figures.text() != "==:==" || written.half != "" {
			t.Errorf("a time that is not known is written %s %s", written.figures.text(), written.half)
		}
	}
	if known := timeNow(&Inputs{Now: at(21, 41), ClockSynced: true}); known.figures.text() != "9:41" || known.half != "PM" {
		t.Errorf("21:41 is written %s %s", known.figures.text(), known.half)
	}
}

func TestTemperaturesAreRoundedInTheOwnersUnit(t *testing.T) {
	for _, known := range []struct {
		celsius    float64
		fahrenheit bool
		want       string
	}{
		{21.4, false, "21°"}, {21.5, false, "22°"}, {-0.4, false, "0°"}, {-0.6, false, "-1°"}, {-12.5, false, "-13°"},
		{42.2, true, "108°"}, {0, true, "32°"}, {-18, true, "0°"}, {-40, true, "-40°"},
	} {
		written := writeTemperature(known.celsius, known.fahrenheit)
		if got := written.text(); got != known.want {
			t.Errorf("%s is written %s, want %s", fmt.Sprint(known.celsius), got, known.want)
		}
	}
}

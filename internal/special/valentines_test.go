package special

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

var valentinesMoments = []struct {
	name           string
	from           Place
	year           int
	twentyFourHour bool
}{
	{"south", inTheSouth, 2027, false},
	{"queensland", inQueensland, 2028, true},
}

func playValentines(t testing.TB, from Place, year int, twentyFourHour bool) *played {
	t.Helper()
	piece, err := NewValentines(from)
	showing := play(t, piece, err, time.Date(year, time.February, 14, 20, 0, 0, 0, from.Zone))
	showing.inputs.TwentyFourHour = twentyFourHour
	return showing
}

func TestValentinesDrawsItsGoldenFrames(t *testing.T) {
	for _, moment := range valentinesMoments {
		showing := playValentines(t, moment.from, moment.year, moment.twentyFourHour)
		for tick := range valentinesTicks {
			picture := showing.next()
			if slices.Contains([]int{20, 80, 150, 210, 244, 270, 340, 410}, tick) {
				frametest.Golden(t, fmt.Sprintf("valentines-%s-%04d", moment.name, tick), picture)
			}
		}
	}
}

func TestValentinesPlaysThroughAndEndsOnBlack(t *testing.T) {
	for _, moment := range valentinesMoments {
		checkWholeRun(t, playValentines(t, moment.from, moment.year, moment.twentyFourHour), valentinesTicks)
	}
}

func TestValentinesDoesNotAllocate(t *testing.T) {
	for _, moment := range valentinesMoments {
		frametest.NoAllocations(t, valentinesTicks+2, func() func() {
			showing := playValentines(t, moment.from, moment.year, moment.twentyFourHour)
			finite := showing.piece.(scene.Finite)
			return func() {
				showing.next()
				finite.Done(&showing.inputs)
			}
		})
	}
}

func BenchmarkValentines(b *testing.B) {
	showing := playValentines(b, inTheSouth, 2027, false)
	for b.Loop() {
		if showing.piece.(scene.Finite).Done(&showing.inputs) {
			b.StopTimer()
			showing = playValentines(b, inTheSouth, 2027, false)
			b.StartTimer()
		}
		showing.next()
	}
}

var heartStars = []string{"Betelgeuse", "Rigel", "Sirius", "Aldebaran", "Procyon", "Pollux", "Capella"}

// The seven stars are up at the hour the display names, with the middle of the shape due north.
func TestTheHeartStandsNorthAtTheHourWritten(t *testing.T) {
	inTasmania := Place{Latitude: -42.5, Longitude: 147, Zone: zoneNamed("Australia/Hobart")}
	inTheWest := Place{Latitude: -30, Longitude: 118, Zone: zoneNamed("Australia/Perth")}
	for _, test := range []struct {
		name string
		from Place
		hour int
	}{
		{"south", inTheSouth, 22}, {"Queensland", inQueensland, 21},
		{"Tasmania", inTasmania, 22}, {"west", inTheWest, 21},
	} {
		for _, year := range []int{2027, 2035, 2060} {
			hour := northAt(test.from, year)
			if hour.Hour() != test.hour || hour.Minute() != 0 || hour.YearDay() != 45 {
				t.Errorf("%s in %d: the heart stands north at %s, want %d o'clock on 14 February",
					test.name, year, hour, test.hour)
			}
			over := test.from.overhead(test.from.turned(daysSince2000(hour)))
			middle := azimuthOf(over.see(fromEquatorial(heartAscension, heartDeclination)))
			if middle > 180 {
				middle -= 360
			}
			// Half an hour of turning, seen from below stars that are well up
			if middle < -15 || middle > 15 {
				t.Errorf("%s in %d: the middle of the heart is at azimuth %.1f, want it north", test.name, year, middle)
			}
			for _, name := range heartStars {
				if altitude := altitudeOf(over.see(star(name))); altitude < 0 {
					t.Errorf("%s in %d: %s is at %.1f degrees", test.name, year, name, altitude)
				}
			}
		}
	}
}

func TestTheHeartIsEveryBrightestStarInTheView(t *testing.T) {
	middle, bright := fromEquatorial(heartAscension, heartDeclination), 0
	for _, s := range brightStars {
		if s.magnitude < 1.4 && degreesApart(star(s.name), middle) < 45 {
			bright++
		}
	}
	if bright != 7 {
		t.Errorf("there are %d stars of the first magnitude in the view, want the heart's 7", bright)
	}
}

func TestEveryHourFitsThePanelAndReadsAsTheOwnerReadsIt(t *testing.T) {
	want := map[int][2]string{
		0: {"12am", "00:00"}, 9: {"9am", "09:00"}, 12: {"12pm", "12:00"}, 21: {"9pm", "21:00"}, 22: {"10pm", "22:00"},
	}
	for hour := range 24 {
		twelve, twentyFour := string(appendHour(nil, hour, false)), string(appendHour(nil, hour, true))
		if written, checked := want[hour]; checked && written != [2]string{twelve, twentyFour} {
			t.Errorf("%d o'clock is written %q and %q, want %q", hour, twelve, twentyFour, written)
		}
		for _, text := range []string{twelve, twentyFour} {
			if inked := captionFace.Width("North, "+text) - font.Gap; inked > frame.Width-2 {
				t.Errorf("%q is %d columns wide", "North, "+text, inked)
			}
		}
	}
}

func TestAHeartThatWouldNotStandUprightIsRefused(t *testing.T) {
	for _, latitude := range []float64{51, 0, -46} {
		if _, err := NewValentines(Place{Latitude: latitude, Longitude: 0, Zone: time.UTC}); err == nil {
			t.Errorf("at latitude %v the piece was made", latitude)
		}
	}
}

// TestValentinesContactSheets draws nothing unless it is asked to, as TestAnniversaryContactSheets says.
func TestValentinesContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, moment := range valentinesMoments {
		showing := playValentines(t, moment.from, moment.year, moment.twentyFourHour)
		addWholeRun(showing, valentinesTicks).Write(t, "special-valentines-"+moment.name)
	}
}

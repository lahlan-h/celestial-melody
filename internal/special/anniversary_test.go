package special

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

var anniversaryMoments = []struct {
	name  string
	date  time.Time
	from  Place
	years int
}{
	{"south", anniversaryDate, inTheSouth, 2},
	{"queensland", anniversaryDate, inQueensland, 1},
	{"moonlit", moonlitDate, inTheSouth, 10},
}

func yearsAfter(date time.Time, years int, from Place) time.Time {
	return time.Date(date.Year()+years, date.Month(), date.Day(), 0, 0, 0, 0, from.Zone)
}

func playAnniversary(t testing.TB, date time.Time, from Place, now time.Time) *played {
	t.Helper()
	piece, err := NewAnniversary(date, from)
	return play(t, piece, err, now)
}

func TestAnniversaryDrawsItsGoldenFrames(t *testing.T) {
	for _, moment := range anniversaryMoments {
		showing := playAnniversary(t, moment.date, moment.from, yearsAfter(moment.date, moment.years, moment.from))
		for tick := range anniversaryTicks {
			picture := showing.next()
			if slices.Contains([]int{4, 22, 60, 100, 112, 160, 196, 240, 330, 400, 430}, tick) {
				frametest.Golden(t, fmt.Sprintf("anniversary-%s-%04d", moment.name, tick), picture)
			}
		}
	}
}

func TestAnniversaryPlaysThroughAndEndsOnBlack(t *testing.T) {
	for _, moment := range anniversaryMoments {
		for _, years := range []int{0, 1, 2, 25, 60, 120} {
			t.Run(fmt.Sprintf("%s after %d years", moment.name, years), func(t *testing.T) {
				now := yearsAfter(moment.date, years, moment.from)
				checkWholeRun(t, playAnniversary(t, moment.date, moment.from, now), anniversaryTicks)
			})
		}
	}
}

func TestAnniversaryDoesNotAllocate(t *testing.T) {
	for _, moment := range anniversaryMoments {
		frametest.NoAllocations(t, anniversaryTicks+2, func() func() {
			now := yearsAfter(moment.date, moment.years, moment.from)
			showing := playAnniversary(t, moment.date, moment.from, now)
			finite := showing.piece.(scene.Finite)
			return func() {
				showing.next()
				finite.Done(&showing.inputs)
			}
		})
	}
}

func BenchmarkAnniversary(b *testing.B) {
	for _, years := range []int{2, 60} {
		b.Run(fmt.Sprintf("%d-years", years), func(b *testing.B) {
			now := yearsAfter(moonlitDate, years, inTheSouth)
			showing := playAnniversary(b, moonlitDate, inTheSouth, now)
			for b.Loop() {
				if showing.piece.(scene.Finite).Done(&showing.inputs) {
					b.StopTimer()
					showing = playAnniversary(b, moonlitDate, inTheSouth, now)
					b.StartTimer()
				}
				showing.next()
			}
		})
	}
}

// What the piece tells of: the Cross and Alpha Centauri well up at midnight, and the sun long gone.
func TestTheSouthernCrossIsHighAsTheDayBegins(t *testing.T) {
	for _, from := range []Place{inTheSouth, inQueensland} {
		days := midnightOf(anniversaryDate, from)
		over := from.overhead(from.turned(days))
		for _, name := range []string{"Gacrux", "Acrux", "Mimosa", "Hadar", "AlphaCen"} {
			seen := over.see(star(name))
			if altitudeOf(seen) < 20 {
				t.Errorf("at latitude %v %s is only %.1f degrees up", from.Latitude, name, altitudeOf(seen))
			}
		}
		if sun := altitudeOf(over.see(sunPlace(days))); sun > -18 {
			t.Errorf("at latitude %v the sun is %.1f degrees up, want it past the end of dusk", from.Latitude, sun)
		}
	}
}

func TestTheEveningBeginsAtSunset(t *testing.T) {
	for _, test := range []struct {
		from Place
		// The sunset of 8 March 2024, in hours before midnight, to within a few minutes
		hours float64
	}{
		// Worked out from the sun's declination of -4.8 degrees and the equation of time, 11 minutes
		{inTheSouth, 24 - (12 + 11.0/60 + (157.5-140)/15 + 6.29)},
		{inQueensland, 24 - (12 + 11.0/60 + (150.0-145)/15 + 6.18)},
	} {
		piece, err := NewAnniversary(anniversaryDate, test.from)
		if err != nil {
			t.Fatal(err)
		}
		if got := piece.(*anniversary).night * 24; math.Abs(got-test.hours) > 0.1 {
			t.Errorf("at latitude %v the sun set %.2f hours before midnight, want %.2f",
				test.from.Latitude, got, test.hours)
		}
	}
}

// The same hour of the same night brings every star back to within one LED.
func TestTheStarsComeHomeEveryYear(t *testing.T) {
	// In the south of Australia summer time ends on a different day of early April every year
	inApril := time.Date(2024, time.April, 6, 0, 0, 0, 0, time.UTC)
	for _, date := range []time.Time{anniversaryDate, inApril} {
		for _, years := range []int{1, 2, 3, 11, 40} {
			showing := playAnniversary(t, date, inTheSouth, yearsAfter(date, years, inTheSouth))
			showing.next()
			piece := showing.piece.(*anniversary)
			off := math.Remainder(piece.turnedAt(piece.lastDay)-piece.firstTurn, 360)
			if math.Abs(off) > 1.2 {
				t.Errorf("%d years after %s the stars are %.2f degrees out", years, date.Format(time.DateOnly), off)
			}
			turns := (piece.turnedAt(piece.lastDay) - piece.firstTurn) / 360
			if math.Round(turns) != float64(years) {
				t.Errorf("in %d years the sky turns %.2f times", years, turns)
			}
		}
	}
}

func TestTheYearsAreCountedToTheLastAnniversary(t *testing.T) {
	leapDay := time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		date, now string
		zone      *time.Location
		want      int
	}{
		{"2024-03-09", "2024-03-09T08:00:00", inTheSouth.Zone, 0},
		{"2024-03-09", "2025-03-08T23:59:59", inTheSouth.Zone, 0},
		{"2024-03-09", "2025-03-09T00:00:00", inTheSouth.Zone, 1},
		{"2024-03-09", "2026-12-24T20:00:00", inTheSouth.Zone, 2},
		// Already the 9th at the place
		{"2024-03-09", "2026-03-08T14:00:00", time.UTC, 2},
		{"2024-03-09", "2020-01-01T00:00:00", inTheSouth.Zone, 0},
		{"2024-02-29", "2025-02-27T12:00:00", inTheSouth.Zone, 0},
		{"2024-02-29", "2025-02-28T12:00:00", inTheSouth.Zone, 1},
		{"2024-02-29", "2028-02-28T12:00:00", inTheSouth.Zone, 3},
		{"2024-02-29", "2028-02-29T00:00:00", inTheSouth.Zone, 4},
	} {
		date := anniversaryDate
		if test.date == "2024-02-29" {
			date = leapDay
		}
		now, err := time.ParseInLocation("2006-01-02T15:04:05", test.now, test.zone)
		if err != nil {
			t.Fatal(err)
		}
		showing := playAnniversary(t, date, inTheSouth, now)
		showing.next()
		if got := showing.piece.(*anniversary).years; got != test.want {
			t.Errorf("at %s, %d years have passed since %s, want %d", now, got, test.date, test.want)
		}
	}
}

func TestTheDateTurnsToTheAnniversaryAtMidnight(t *testing.T) {
	for _, moment := range anniversaryMoments {
		inked := func(date time.Time) (columns [frame.Width][frame.Height - captionRow]bool) {
			var picture frame.Frame
			writeDate(&picture, date, yearEndOf(moment.date), starWhite, 1, 1)
			return litCaption(&picture)
		}
		showing := playAnniversary(t, moment.date, moment.from, yearsAfter(moment.date, moment.years, moment.from))
		eve, day := inked(moment.date.AddDate(0, 0, -1)), inked(moment.date)
		home := inked(moment.date.AddDate(moment.years, 0, 0))
		homeTick := wheelTick + min(80+10*moment.years, 130) + 6
		// While the view is at the Cross there are stars between the letters
		for tick := range homeTick + 1 {
			caption := litCaption(showing.next())
			switch {
			case tick >= 40 && tick < midnightTick && caption != eve:
				t.Fatalf("%s: at tick %d the caption is not the day before", moment.name, tick)
			case tick >= midnightTick && tick < crossTick && caption != day:
				t.Fatalf("%s: at tick %d the caption is not the day itself", moment.name, tick)
			case tick == homeTick && caption != home:
				t.Fatalf("%s: at tick %d the caption is not this year's day", moment.name, tick)
			}
		}
	}
}

func litCaption(picture *frame.Frame) (lit [frame.Width][frame.Height - captionRow]bool) {
	for x := range lit {
		for y := range lit[x] {
			lit[x][y] = picture.At(x, captionRow+y) != (frame.Color{})
		}
	}
	return lit
}

func TestAnAnniversaryWithoutTheCrossIsRefused(t *testing.T) {
	// At midnight in October the Cross is below the horizon in Queensland, and never sets in the south
	october := time.Date(2023, time.October, 20, 0, 0, 0, 0, time.UTC)
	north := Place{Latitude: 50, Longitude: 10, Zone: time.UTC}
	if _, err := NewAnniversary(october, inQueensland); err == nil {
		t.Error("the Cross is down in Queensland in October, and the piece was made")
	}
	if _, err := NewAnniversary(anniversaryDate, north); err == nil {
		t.Error("the Cross never rises at 50 degrees north, and the piece was made")
	}
	if _, err := NewAnniversary(october, inTheSouth); err != nil {
		t.Errorf("the Cross never sets at 36 degrees south, but: %v", err)
	}
}

// Every day of the year, from the tropics to Tasmania and beyond, plays or is refused, and never panics.
func TestAnyDateAndSouthernPlacePlays(t *testing.T) {
	for _, latitude := range []float64{-1, -12, -28, -43, -70, -89} {
		from := Place{Latitude: latitude, Longitude: 147, Zone: time.UTC}
		for month := time.January; month <= time.December; month++ {
			date := time.Date(1901, month, 21, 0, 0, 0, 0, time.UTC)
			piece, err := NewAnniversary(date, from)
			if err != nil {
				continue
			}
			checkWholeRun(t, play(t, piece, nil, yearsAfter(date, 3, from)), anniversaryTicks)
		}
	}
}

// TestAnniversaryContactSheets draws nothing unless it is asked to:
//
//	dev/go test ./internal/special -run ContactSheets -look /src/build/look
func TestAnniversaryContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, moment := range anniversaryMoments {
		showing := playAnniversary(t, moment.date, moment.from, yearsAfter(moment.date, moment.years, moment.from))
		addWholeRun(showing, anniversaryTicks).Write(t, "special-anniversary-"+moment.name)
	}
}

// addWholeRun lays out a frame of every 12.
func addWholeRun(showing *played, ticks int) *frametest.Sheet {
	sheet := &frametest.Sheet{Columns: 8, DotPitch: 4}
	for tick := range ticks {
		picture := showing.next()
		if tick%12 == 0 {
			sheet.Add(picture)
		}
	}
	return sheet
}

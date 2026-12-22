package special

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/orbit"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const birthdayTicksPerSecond = 30

// thirtieth is a made-up birthday morning. The others are the same morning in a shorter and a longer life.
var thirtieth = time.Date(2026, time.September, 14, 8, 0, 0, 0, time.FixedZone("ten hours east", 10*3600))

// bornYearsBefore is the date of birth, as the settings hold it, of someone who turns an age on a day.
func bornYearsBefore(birthday time.Time, age int) time.Time {
	return time.Date(birthday.Year()-age, birthday.Month(), birthday.Day(), 0, 0, 0, 0, time.UTC)
}

// playBirthday draws the piece from its beginning to its end and hands over every frame.
func playBirthday(age int, look func(piece *birthday, tick uint64, picture *frame.Frame)) {
	piece := NewBirthday(bornYearsBefore(thirtieth, age)).(*birthday)
	inputs := scene.Inputs{TicksPerSecond: birthdayTicksPerSecond, Now: thirtieth}
	var picture frame.Frame
	for ; !piece.Done(&inputs); inputs.Tick++ {
		piece.Draw(&picture, &inputs)
		look(piece, inputs.Tick, &picture)
	}
}

func TestBirthdayDrawsItsGoldenFrames(t *testing.T) {
	for _, golden := range []struct {
		moment string
		age    int
		ticks  []uint64
	}{
		{"first-day", 0, []uint64{92, 120}},
		{"thirtieth", 30, []uint64{0, 30, 70, 92, 130, 200, 290, 325, 334, 350, 420, 449}},
		{"hundredth", 100, []uint64{200, 300, 449}},
	} {
		frames := map[uint64]frame.Frame{}
		playBirthday(golden.age, func(_ *birthday, tick uint64, picture *frame.Frame) { frames[tick] = *picture })
		for _, tick := range golden.ticks {
			name := fmt.Sprintf("birthday-%s-%04d", golden.moment, tick)
			t.Run(name, func(t *testing.T) {
				drawn, played := frames[tick]
				if !played {
					t.Fatalf("the piece is over before tick %d", tick)
				}
				frametest.Golden(t, name, &drawn)
			})
		}
	}
}

func TestBirthdayContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, age := range []int{0, 1, 30, 100} {
		var frames []frame.Frame
		playBirthday(age, func(_ *birthday, _ uint64, picture *frame.Frame) { frames = append(frames, *picture) })
		sheet := frametest.Sheet{Columns: 6, DotPitch: 4}
		for shown := range 24 {
			sheet.Add(&frames[shown*(len(frames)-1)/23])
		}
		sheet.Write(t, fmt.Sprintf("special-birthday-%d", age))
	}
}

func TestBirthdayDoesNotAllocate(t *testing.T) {
	var picture frame.Frame
	frametest.NoAllocations(t, 460, func() func() {
		piece := NewBirthday(bornYearsBefore(thirtieth, 30))
		inputs := scene.Inputs{TicksPerSecond: birthdayTicksPerSecond, Now: thirtieth}
		return func() {
			piece.Draw(&picture, &inputs)
			inputs.Tick++
		}
	})
}

func TestBirthdayGoesFromTodayToTheDayOfBirthAtEveryAge(t *testing.T) {
	for age := range 101 {
		began, ended := time.Time{}, time.Time{}
		before := thirtieth
		playBirthday(age, func(piece *birthday, tick uint64, picture *frame.Frame) {
			moment, _ := piece.momentAt(int(tick))
			if tick == 0 {
				began = moment
			}
			if age > 0 && moment.After(before) {
				t.Fatalf("age %d: at tick %d the date went forwards", age, tick)
			}
			before, ended = moment, moment

			light := 0
			for _, level := range picture.Pix {
				light += int(level)
			}
			if share := float64(light) / float64(len(picture.Pix)) / 255; share > 0.4 {
				t.Fatalf("age %d: tick %d is lit to %.0f%% of full white", age, tick, share*100)
			}
		})

		if !began.Equal(thirtieth) {
			t.Errorf("age %d: it begins at %v, want today", age, began)
		}
		year, month, day := ended.Date()
		if year != thirtieth.Year()-age || month != thirtieth.Month() || day != thirtieth.Day() {
			t.Errorf("age %d: it ends on %v, want the day of birth", age, ended)
		}
	}
}

func TestBirthdayWindsTheEarthBackOneTurnForEachYear(t *testing.T) {
	for _, age := range []int{1, 30, 100} {
		var first, last float64
		playBirthday(age, func(piece *birthday, tick uint64, _ *frame.Frame) {
			if tick == 0 {
				first = piece.angles[orbit.Earth]
			}
			last = piece.angles[orbit.Earth]
		})
		// The same date is not quite the same place each year, because of the leap days
		if turns := (first - last) / circle; math.Abs(turns-float64(age)) > 0.01 {
			t.Errorf("at %d the Earth goes back %.3f turns", age, turns)
		}
	}
}

func TestBirthdayEndsWithEveryPlanetWhereItWasThatDay(t *testing.T) {
	born := bornYearsBefore(thirtieth, 30)
	noon := time.Date(born.Year(), born.Month(), born.Day(), 12, 0, 0, 0, thirtieth.Location())
	var angles [len(orreryPlanets)]float64
	playBirthday(30, func(piece *birthday, _ uint64, _ *frame.Frame) { angles = piece.angles })

	for index, angle := range angles {
		want := orbit.PositionOf(orbit.Planet(index), noon).Longitude
		if off := math.Remainder(angle/circle*360-want, 360); math.Abs(off) > 1e-6 {
			t.Errorf("planet %d ends %v degrees from where it was", index, off)
		}
	}
}

func TestPlanetAnglesNeverLeap(t *testing.T) {
	for index, planet := range orreryPlanets {
		before := planetAngle(orbit.Planet(index), noon2000)
		for day := 1; day <= 50*365; day++ {
			now := planetAngle(orbit.Planet(index), noon2000.AddDate(0, 0, day))
			// Near the sun a planet goes faster than its mean, Mercury by about half as much again
			if moved := (now - before) / circle * 360; moved <= 0 || moved > 1.6*planet.daily {
				t.Fatalf("planet %d moved %v degrees on day %d", index, moved, day)
			}
			before = now
		}
	}
}

func TestBirthdayEndsWithItsDateSpacedEvenly(t *testing.T) {
	for month := time.January; month <= time.December; month++ {
		for _, year := range []int{1911, 1996, 2008} {
			born := time.Date(year, month, 14, 0, 0, 0, 0, time.UTC)
			piece := NewBirthday(born).(*birthday)
			inputs := scene.Inputs{TicksPerSecond: birthdayTicksPerSecond, Now: born.AddDate(30, 0, 0)}
			var picture frame.Frame
			piece.Draw(&picture, &inputs)
			inputs.Tick = uint64(piece.arriveStep + endAfter - 1)
			piece.Draw(&picture, &inputs)
			if gaps, _, _ := captionGaps(&picture); len(gaps) != 2 || gaps[0] != gaps[1] {
				t.Errorf("%s is held with gaps of %v columns", born.Format("2 Jan 2006"), gaps)
			}
		}
	}
}

func TestBirthdayDatesAreThoseOfTheDisplaysZone(t *testing.T) {
	for _, zone := range []*time.Location{
		time.FixedZone("fourteen hours east", 14*3600), time.UTC, time.FixedZone("eleven hours west", -11*3600),
	} {
		today := time.Date(2024, time.February, 28, 20, 0, 0, 0, zone)
		piece := NewBirthday(time.Date(1996, time.February, 29, 0, 0, 0, 0, time.UTC)).(*birthday)
		piece.begin(&scene.Inputs{TicksPerSecond: birthdayTicksPerSecond, Now: today})

		moment, _ := piece.momentAt(piece.arriveStep)
		if year, month, day := moment.Date(); year != 1996 || month != time.February || day != 29 {
			t.Errorf("%v: it ends on %v, want 29 February 1996", zone, moment)
		}
	}
}

func TestBirthdayLastsAsLongAtAnyFrameRateAndIsNotDoneBeforeItIsDrawn(t *testing.T) {
	for _, ticksPerSecond := range []int{1, 24, 30, 60} {
		piece := NewBirthday(bornYearsBefore(thirtieth, 30)).(*birthday)
		inputs := scene.Inputs{Tick: 1_000_000, TicksPerSecond: ticksPerSecond, Now: thirtieth}
		if piece.Done(&inputs) {
			t.Fatal("it is done before it has begun")
		}

		var picture frame.Frame
		piece.Draw(&picture, &inputs)
		inputs.Tick += uint64(15*ticksPerSecond) - 1
		if piece.Done(&inputs) {
			t.Errorf("at %d ticks a second it is done before fifteen seconds", ticksPerSecond)
		}
		inputs.Tick++
		if !piece.Done(&inputs) {
			t.Errorf("at %d ticks a second it is not done after fifteen seconds", ticksPerSecond)
		}
	}
}

func TestBirthdayKeepsToTheDayItBeganWhenTheClockChanges(t *testing.T) {
	var steady, moved frame.Frame
	first, second := NewBirthday(bornYearsBefore(thirtieth, 30)), NewBirthday(bornYearsBefore(thirtieth, 30))
	for tick := range uint64(130) {
		inputs := scene.Inputs{Tick: tick, TicksPerSecond: birthdayTicksPerSecond, Now: thirtieth}
		first.Draw(&steady, &inputs)
		if tick > 0 {
			inputs.Now = thirtieth.AddDate(0, 3, 0)
		}
		second.Draw(&moved, &inputs)
		if !steady.Equal(&moved) {
			t.Fatalf("tick %d changed with the clock", tick)
		}
	}
}

func BenchmarkBirthday(b *testing.B) {
	for b.Loop() {
		playBirthday(30, func(*birthday, uint64, *frame.Frame) {})
	}
	b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N)/450, "us/frame")
}

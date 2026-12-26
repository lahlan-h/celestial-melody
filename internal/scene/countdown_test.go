package scene

import (
	"fmt"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// countingIn is the planets screen at a moment, counting the days in a corner: 1 to 4, or 0 for none.
func countingIn(countdownCorner int, now time.Time) Inputs {
	inputs := evening(usualLook)
	inputs.Now, inputs.TicksPerSecond = now, testTicksPerSecond
	inputs.Planets.CountdownCorner = countdownCorner
	return inputs
}

func planetsAt(inputs Inputs) *frame.Frame {
	picture := &frame.Frame{}
	newPlanets().Draw(picture, &inputs)
	return picture
}

// withDaysIn is the planets screen at a moment with a number of days drawn over a corner that was left empty.
func withDaysIn(place corner, days int, inputs Inputs) *frame.Frame {
	inputs.Planets.CountdownCorner = 0
	inputs.Planets.Corners[place] = WidgetNone
	picture := planetsAt(inputs)
	drawCountdown(picture, place, days)
	return picture
}

func TestTheDaysAreCountedFromTheThirtiethOfNovemberToChristmasEve(t *testing.T) {
	const justBefore = -time.Nanosecond
	midnight := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 0, 0, 0, 0, melbourne)
	}
	for _, moment := range []struct {
		now time.Time
		// days is 0 when the corner's own widget is to show
		days int
	}{
		{midnight(2026, time.November, 29), 0},
		{midnight(2026, time.November, 30).Add(justBefore), 0},
		{midnight(2026, time.November, 30), 25},
		{midnight(2026, time.December, 1).Add(justBefore), 25},
		{midnight(2026, time.December, 1), 24},
		{midnight(2026, time.December, 15).Add(13 * time.Hour), 10},
		{midnight(2026, time.December, 16).Add(13 * time.Hour), 9},
		{midnight(2026, time.December, 24), 1},
		{midnight(2026, time.December, 25).Add(justBefore), 1},
		{midnight(2026, time.December, 25), 0},
		{midnight(2026, time.December, 26), 0},
		{midnight(2027, time.January, 1).Add(justBefore), 0},
		{midnight(2027, time.January, 1), 0},
		{midnight(2027, time.June, 24), 0},
		{midnight(2027, time.November, 30), 25},
	} {
		for place := topLeft; place <= bottomRight; place++ {
			inputs := countingIn(int(place)+1, moment.now)
			want := planetsAt(countingIn(0, moment.now))
			if moment.days > 0 {
				want = withDaysIn(place, moment.days, inputs)
			}
			if !planetsAt(inputs).Equal(want) {
				t.Errorf("at %s corner %d does not show %d days (0 for its own widget)", moment.now, place, moment.days)
			}
		}
	}
}

// The screen is not opened afresh at midnight: the one that is showing changes by itself.
func TestTheCountdownTurnsAtMidnightOnAScreenThatIsShowing(t *testing.T) {
	for _, night := range []struct {
		midnight time.Time
		// The days are 0 when the corner's own widget is to show
		before, after int
	}{
		{time.Date(2026, time.November, 30, 0, 0, 0, 0, melbourne), 0, 25},
		{time.Date(2026, time.December, 16, 0, 0, 0, 0, melbourne), 10, 9},
		{time.Date(2026, time.December, 25, 0, 0, 0, 0, melbourne), 1, 0},
	} {
		counting, plain := newPlanets(), newPlanets()
		var picture, want frame.Frame
		for tick := range uint64(2 * testTicksPerSecond) {
			days := night.before
			if tick >= testTicksPerSecond {
				days = night.after
			}
			now := night.midnight.Add(time.Duration(tick)*time.Second/testTicksPerSecond - time.Second)
			inputs, without := countingIn(1, now), countingIn(0, now)
			inputs.Tick, without.Tick = tick, tick
			if days > 0 {
				without.Planets.Corners[topLeft] = WidgetNone
			}
			counting.Draw(&picture, &inputs)
			plain.Draw(&want, &without)
			if days > 0 {
				drawCountdown(&want, topLeft, days)
			}
			if !picture.Equal(&want) {
				t.Fatalf("at %s the corner does not show %d days (0 for its own widget)", now, days)
			}
		}
	}
}

func TestTheDaysAreThoseOfTheZoneOfTheClock(t *testing.T) {
	inMelbourne, err := time.LoadLocation("Australia/Melbourne")
	if err != nil {
		t.Fatal(err)
	}
	inLosAngeles, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	for _, moment := range []struct {
		now time.Time
		// The days are 0 when the corner's own widget is to show
		melbourne, utc, losAngeles int
	}{
		{time.Date(2026, time.November, 29, 12, 59, 59, 0, time.UTC), 0, 0, 0},
		{time.Date(2026, time.November, 29, 13, 0, 0, 0, time.UTC), 25, 0, 0},
		{time.Date(2026, time.November, 30, 7, 59, 59, 0, time.UTC), 25, 25, 0},
		{time.Date(2026, time.November, 30, 13, 0, 0, 0, time.UTC), 24, 25, 25},
		{time.Date(2026, time.December, 24, 12, 59, 59, 0, time.UTC), 1, 1, 1},
		{time.Date(2026, time.December, 24, 13, 0, 0, 0, time.UTC), 0, 1, 1},
		{time.Date(2026, time.December, 25, 7, 59, 59, 0, time.UTC), 0, 0, 1},
	} {
		for zone, days := range map[*time.Location]int{
			inMelbourne: moment.melbourne, time.UTC: moment.utc, inLosAngeles: moment.losAngeles,
		} {
			inputs := countingIn(1, moment.now.In(zone))
			want := planetsAt(countingIn(0, inputs.Now))
			if days > 0 {
				want = withDaysIn(topLeft, days, inputs)
			}
			if !planetsAt(inputs).Equal(want) {
				t.Errorf("at %s the corner does not show %d days (0 for its own widget)", inputs.Now, days)
			}
		}
	}
}

// A clock that has not been set may claim any date, a day in December included.
func TestNothingIsCountedUntilTheClockIsSet(t *testing.T) {
	for countdownCorner := 1; countdownCorner <= 4; countdownCorner++ {
		counting, plain := countingIn(countdownCorner, at(21, 41)), countingIn(0, at(21, 41))
		counting.ClockSynced, plain.ClockSynced = false, false
		if !planetsAt(counting).Equal(planetsAt(plain)) {
			t.Errorf("corner %d counts by a clock that is not set", countdownCorner)
		}
	}
}

func TestTheCountdownLeavesEverythingOutsideItsCornerAlone(t *testing.T) {
	for place := topLeft; place <= bottomRight; place++ {
		plain := planetsAt(countingIn(0, at(21, 41)))
		counting := planetsAt(countingIn(int(place)+1, at(21, 41)))
		if counting.Equal(plain) {
			t.Errorf("corner %d shows no countdown", place)
		}
		for _, picture := range []*frame.Frame{plain, counting} {
			picture.FillRect(place.left(WidgetWidth), place.top(WidgetHeight), WidgetWidth, WidgetHeight, frame.Color{})
		}
		if !counting.Equal(plain) {
			t.Errorf("a countdown in corner %d changes something outside its box", place)
		}
	}
}

func TestTheCountdownGivesWayToAMarkAsAWhole(t *testing.T) {
	marked, empty := countingIn(int(topRight)+1, at(21, 41)), countingIn(0, at(21, 41))
	marked.HasMark = true
	empty.Planets.Corners[topRight] = WidgetNone
	if !planetsAt(marked).Equal(planetsAt(empty)) {
		t.Error("some of the countdown shows beside the mark")
	}
}

// Neither the time at any minute of the day, nor an orbit, nor a planet wherever it may come to stand.
func TestTheCountdownStandsClearOfEverythingElse(t *testing.T) {
	const wantGapToTime = 3
	narrowestSide := frame.Width
	for minute := range 24 * 60 {
		for _, twentyFourHour := range []bool{false, true} {
			written := writeTime(minute/60, minute%60, twentyFourHour)
			left := (frame.Width - written.largeWidth() + 1) / 2
			narrowestSide = min(narrowestSide, left, frame.Width-left-written.largeWidth())
		}
	}

	var lines, system frame.Frame
	(&standing{orbits: true}).draw(&lines, &system)
	for planet := range planetsShown {
		for angle := range wholeTurn {
			left, top := planetCorner(planet, angle)
			planetLooks[planet].picture.draw(&system, left, top)
		}
	}

	for place := topLeft; place <= bottomRight; place++ {
		for days := 1; days <= 25; days++ {
			var picture frame.Frame
			drawCountdown(&picture, place, days)
			for y := range frame.Height {
				for x := range frame.Width {
					if picture.At(x, y) == (frame.Color{}) {
						continue
					}
					if system.At(x, y) != (frame.Color{}) {
						t.Fatalf("%d days in corner %d touch an orbit or a planet at (%d,%d)", days, place, x, y)
					}
					if gap := narrowestSide - 1 - min(x, frame.Width-1-x); y >= timeTop && gap < wantGapToTime {
						t.Fatalf("%d days in corner %d leave %d dark LEDs beside the time, want %d", days, place, gap, wantGapToTime)
					}
				}
			}
			picture.FillRect(place.left(WidgetWidth), place.top(WidgetHeight), WidgetWidth, WidgetHeight, frame.Color{})
			if !picture.IsBlack() {
				t.Fatalf("%d days leave the box of corner %d", days, place)
			}
		}
	}
}

var cornerNames = [...]string{topLeft: "top-left", topRight: "top-right", bottomLeft: "bottom-left", bottomRight: "bottom-right"}

func TestTheCountdownsAreTheirGoldenFrames(t *testing.T) {
	for place := topLeft; place <= bottomRight; place++ {
		for _, days := range []int{25, 3} {
			// At the time that takes the most room
			now := time.Date(2026, time.December, 25-days, 22, 48, 0, 0, melbourne)
			name := fmt.Sprintf("planets-countdown-%s-%02d", cornerNames[place], days)
			t.Run(name, func(t *testing.T) {
				frametest.Golden(t, name, planetsAt(countingIn(int(place)+1, now)))
			})
		}
	}
}

// TestCountdownContactSheets draws nothing unless it is asked to: see TestContactSheets.
func TestCountdownContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	corners := frametest.Sheet{Columns: 4, DotPitch: 6}
	for _, days := range []int{25, 3} {
		for place := topLeft; place <= bottomRight; place++ {
			corners.Add(planetsAt(countingIn(int(place)+1, time.Date(2026, time.December, 25-days, 22, 48, 0, 0, melbourne))))
		}
	}
	corners.Write(t, "countdown-corners")

	everyDay := frametest.Sheet{Columns: 5, DotPitch: 6}
	for first := 25; first > 0; first -= 5 {
		var picture frame.Frame
		for index := range 5 {
			var alone frame.Frame
			drawCountdown(&alone, topLeft, first-index)
			for y := range WidgetHeight {
				for x := range WidgetWidth {
					picture.Set(4+index%2*32+x, 4+index/2*18+y, alone.At(x, y))
				}
			}
		}
		everyDay.Add(&picture)
	}
	everyDay.Write(t, "countdown-every-day")
}

func TestDrawingTheCountdownDoesNotAllocate(t *testing.T) {
	var picture frame.Frame
	// Across the midnight on which the counting begins, and in each corner by turns
	moments := make([]Inputs, 120)
	for tick := range moments {
		now := time.Date(2026, time.November, 29, 23, 59, 58, 0, melbourne)
		moments[tick] = countingIn(1+tick%4, now.Add(time.Duration(tick)*time.Second/testTicksPerSecond))
		moments[tick].Tick = uint64(tick)
	}
	frametest.NoAllocations(t, len(moments), func() func() {
		s, tick := newPlanets(), 0
		return func() {
			s.Draw(&picture, &moments[tick])
			tick++
		}
	})
}

package special

import (
	"fmt"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// yearsEndRun draws the piece from ten seconds before the end of a year, frame by frame.
type yearsEndRun struct {
	piece   scene.Scene
	inputs  scene.Inputs
	picture frame.Frame
}

func runYearsEnd(year, ticksPerSecond int) *yearsEndRun {
	return &yearsEndRun{piece: NewYearsEnd(), inputs: scene.Inputs{
		// A piece starts at whatever tick the display has got to
		Tick: 1000, TicksPerSecond: ticksPerSecond,
		Now: time.Date(year, time.December, 31, 23, 59, 50, 0, time.UTC),
	}}
}

func (r *yearsEndRun) draw() {
	r.piece.Draw(&r.picture, &r.inputs)
	r.inputs.Tick++
	r.inputs.Now = r.inputs.Now.Add(time.Second / time.Duration(r.inputs.TicksPerSecond))
}

// drawYearsEndAt returns the frame shown so many ticks after the first. Every pixel starts lit, so one that
// the piece leaves unpainted shows.
func drawYearsEndAt(year, tick int) *frame.Frame {
	run := runYearsEnd(year, 30)
	run.picture.Fill(frame.Color{R: 255, B: 255})
	run.draw()
	run.picture.Fill(frame.Color{R: 255, B: 255})
	run.inputs.Tick += uint64(tick) - 1
	run.draw()
	return &run.picture
}

func TestYearsEndDrawsItsGoldenFrames(t *testing.T) {
	for _, golden := range []struct {
		name  string
		year  int
		ticks []int
	}{
		{"yearsend", 2026, []int{1, 60, 150, 299, 300, 305, 325, 340, 350, 362, 372, 384, 400, 449, 900}},
		{"yearsend-leap", 2028, []int{1, 300, 449}},
	} {
		for _, tick := range golden.ticks {
			name := fmt.Sprintf("%s-%04d", golden.name, tick)
			t.Run(name, func(t *testing.T) {
				frametest.Golden(t, name, drawYearsEndAt(golden.year, tick))
			})
		}
	}
}

func TestYearsEndContactSheet(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	sheet := frametest.Sheet{Columns: 6, DotPitch: 5}
	run := runYearsEnd(2026, 30)
	for tick := range yearsEndOver {
		run.draw()
		if (tick <= yearsEndMidnight && tick%60 == 0) || (tick > yearsEndMidnight && tick < 420 && tick%7 == 0) {
			sheet.Add(&run.picture)
		}
	}
	sheet.Write(t, "special-yearsend")
}

func TestTheLastDayOfAnyYearLandsAsMidnightStrikes(t *testing.T) {
	for _, test := range []struct{ year, days int }{
		{2026, 365}, {2028, 366}, {2100, 365}, {2000, 366},
	} {
		run := runYearsEnd(test.year, 30)
		run.draw()
		glass := run.piece.(*yearsEnd).glass
		if below, above := countGrains(&glass); below != 0 || above != test.days {
			t.Fatalf("%d begins with %d grains above and %d below, want %d above", test.year, above, below,
				test.days)
		}

		landed := 0
		for tick := 1; tick < yearsEndOver; tick++ {
			run.draw()
			after := run.piece.(*yearsEnd).glass
			if after.cells != glass.cells {
				landed = tick
			}
			glass = after
		}
		if below, above := countGrains(&glass); below != test.days || above != 0 {
			t.Errorf("%d ends with %d grains above and %d below, want %d below", test.year, above, below, test.days)
		}
		// Within a fifth of a second, which nobody can tell from midnight
		if landed > yearsEndMidnight || landed < yearsEndMidnight-6 {
			t.Errorf("the last grain of %d lands at tick %d, want it by %d", test.year, landed, yearsEndMidnight)
		}
	}
}

func countGrains(glass *hourglass) (below, above int) {
	for y, row := range glass.cells {
		for _, cell := range row {
			switch {
			case cell == 0:
			case y >= neckRow:
				below++
			default:
				above++
			}
		}
	}
	return below, above
}

func TestTheDaysFallInTheOrderOfTheYear(t *testing.T) {
	year := &sharedYearsEndTables().ordinary
	first, last := year.colors[year.spent.passed[0]], year.colors[year.spent.passed[mostDays-2]]
	if first != seasonColors[0] {
		t.Errorf("the first grain to fall is %v, want January's %v", first, seasonColors[0])
	}
	if last.B < 250 || last.R > 125 {
		t.Errorf("the last grain to fall is %v, want nearly December's %v", last, seasonColors[len(seasonColors)-1])
	}
}

func TestTheDaysBecomeTheNumberOfTheNewYear(t *testing.T) {
	for _, year := range []int{2026, 2027, 2028, 2087} {
		var number frame.Frame
		drawYearNumber(&number, year+1)
		stars := map[sandPlace]bool{}
		for _, star := range sharedYearsEndTables().stars {
			stars[star] = true
		}

		shown := drawYearsEndAt(year, yearsEndOver-1)
		for y := range frame.Height {
			for x := range frame.Width {
				lit := shown.At(x, y) != frame.Color{}
				want := number.At(x, y) != frame.Color{} || stars[sandPlace{int16(x), int16(y)}]
				if lit != want {
					t.Fatalf("after %d the pixel (%d,%d) is lit: %t, want %t", year, x, y, lit, want)
				}
			}
		}
	}
}

func TestYearsEndTakesTenSecondsToMidnightAtAnyFrameRate(t *testing.T) {
	for _, ticksPerSecond := range []int{25, 30, 50} {
		run := runYearsEnd(2026, ticksPerSecond)
		midnight := run.inputs.Now.Add(YearsEndLead)
		for !run.inputs.Now.After(midnight) {
			run.draw()
		}
		if !run.picture.Equal(drawYearsEndAt(2026, yearsEndMidnight)) {
			t.Errorf("at %d frames a second the frame at midnight is another one", ticksPerSecond)
		}
	}
}

func TestYearsEndIsDoneOnceTheNewYearHasBeenReadAndThenHolds(t *testing.T) {
	run := runYearsEnd(2026, 30)
	finite := run.piece.(scene.Finite)
	if finite.Done(&run.inputs) {
		t.Error("it is done before it has begun")
	}
	for tick := range yearsEndOver {
		if tick > 0 && finite.Done(&run.inputs) {
			t.Fatalf("it is done at tick %d, want %d", tick, yearsEndOver)
		}
		run.draw()
	}
	if !finite.Done(&run.inputs) {
		t.Errorf("it is not done at tick %d", yearsEndOver)
	}
	held := run.picture
	run.draw()
	if !run.picture.Equal(&held) {
		t.Error("the picture still changes after the end")
	}
}

func TestYearsEndDoesNotAllocate(t *testing.T) {
	for _, year := range []int{2026, 2028} {
		frametest.NoAllocations(t, yearsEndOver+20, func() func() {
			return runYearsEnd(year, 30).draw
		})
	}
}

func BenchmarkYearsEnd(b *testing.B) {
	for b.Loop() {
		run := runYearsEnd(2026, 30)
		for range yearsEndOver {
			run.draw()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N*yearsEndOver), "µs/frame")
}

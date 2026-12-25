package director

import (
	"fmt"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

func TestTheTipDrawsItsGoldenFrames(t *testing.T) {
	steps := stepsOf(tipSeconds)
	for name, from := range map[string]*frame.Frame{"evening": eveningPicture(), "record": recordPicture()} {
		tipped, picture := newTip(), &frame.Frame{}
		for step := 1; step <= steps; step++ {
			tipped.Draw(picture, from, &black, step, steps)
			switch step {
			case 1, 5, 9, 13, 18, 22, 26, 30, steps:
				frametest.Golden(t, fmt.Sprintf("tip-%s-%04d", name, step), picture)
			}
		}
	}
}

func TestTheTipEndsExactlyOnAnyPicture(t *testing.T) {
	wantItToEndExactly(t, newTip())
}

func TestTheTipDoesNotAllocate(t *testing.T) {
	wantNoAllocations(t, tipSeconds, func() Transition { return newTip() })
}

func TestALampThatIsLetGoOfFallsFasterAndFasterAndNeverRises(t *testing.T) {
	const steps = 200
	for _, start := range [][2]int{{8, 3}, {50, 20}, {31, 40}, {20, 63}} {
		from := &frame.Frame{}
		from.Set(start[0], start[1], frame.Color{R: 255, G: 255, B: 255})
		tipped, picture := newTip(), &frame.Frame{}

		row, landed := start[1], 0
		fellAt := map[int]int{}
		for step := 1; step < steps; step++ {
			tipped.Draw(picture, from, &black, step, steps)
			if picture.IsBlack() {
				break
			}
			at := litRow(picture)
			if at < row {
				t.Fatalf("the lamp from row %d rises from row %d to %d", start[1], row, at)
			}
			if at > row {
				fellAt[at], landed = step, at
			}
			row = at
		}
		if row != frame.Height-1 {
			t.Errorf("the lamp from row %d goes out in row %d, want it on the floor", start[1], row)
		}
		if halfway := (start[1] + landed) / 2; landed-start[1] > 20 {
			firstHalf, secondHalf := fellAt[halfway]-fellAt[start[1]+1], fellAt[landed]-fellAt[halfway]
			if secondHalf >= firstHalf {
				t.Errorf("the lamp from row %d takes %d steps for the first half of its fall and %d for the second",
					start[1], firstHalf, secondHalf)
			}
		}
	}
}

// litRow returns the row of the only lit pixel.
func litRow(picture *frame.Frame) int {
	for y := range frame.Height {
		for x := range frame.Width {
			if picture.At(x, y) != (frame.Color{}) {
				return y
			}
		}
	}
	return -1
}

func TestEveryLampOfAnyPictureLandsInsideThePanelAndIsOutBeforeTheEnd(t *testing.T) {
	for name, from := range awkwardPictures() {
		tipped := newTip()
		tipped.plan(from)
		lamps := 0
		for y := range frame.Height {
			for x := range frame.Width {
				if !isDark(from.At(x, y)) {
					lamps++
				}
			}
		}
		if tipped.loose != lamps {
			t.Errorf("%s: %d lamps fall, want %d", name, tipped.loose, lamps)
		}
		for _, lamp := range tipped.lamps[:tipped.loose] {
			x, y := lamp.x+lamp.across, lamp.y+lamp.down
			if x < 0 || x >= frame.Width || y >= frame.Height || lamp.down < 0 {
				t.Fatalf("%s: a lamp goes from (%v,%v) to (%v,%v)", name, lamp.x, lamp.y, x, y)
			}
			if landed := lamp.leaves + lamp.travel; landed > lamp.dies {
				t.Fatalf("%s: a lamp lands at %v ms and has begun to go out at %v", name, landed, lamp.dies)
			}
			if out := lamp.dies + emberDiesLasts; out >= tipSeconds*1000 {
				t.Fatalf("%s: a lamp is out at %v ms, want it before the end", name, out)
			}
		}
	}
}

func TestTheHeapGrowsFromTheFloorUp(t *testing.T) {
	const oneFrame = 1000.0 / ticksPerSecond
	for _, name := range []string{"white", "evening", "record"} {
		tipped := newTip()
		tipped.plan(awkwardPictures()[name])
		// When the first lamp comes to rest in each place of the heap
		var landed [frame.Height][frame.Width]float32
		for _, lamp := range tipped.lamps[:tipped.loose] {
			place := &landed[int(lamp.y+lamp.down)][int(lamp.x+lamp.across)]
			if at := lamp.leaves + lamp.travel; *place == 0 || at < *place {
				*place = at
			}
		}
		early := 0
		for y := range frame.Height - 1 {
			for x := range frame.Width {
				if landed[y][x] != 0 && (landed[y+1][x] == 0 || landed[y+1][x] > landed[y][x]+2*oneFrame) {
					early++
				}
			}
		}
		if early > 20 {
			t.Errorf("%s: %d lamps hang in the air for more than two frames", name, early)
		}
	}
}

func TestATipLeavesNothingBehindForTheNext(t *testing.T) {
	const steps = 33
	used, fresh := newTip(), newTip()
	var first, second frame.Frame
	for step := 1; step <= steps/2; step++ {
		used.Draw(&first, awkwardPictures()["white"], &black, step, steps)
	}
	for step := 1; step <= steps; step++ {
		used.Draw(&first, recordPicture(), &black, step, steps)
		fresh.Draw(&second, recordPicture(), &black, step, steps)
		if !first.Equal(&second) {
			t.Fatalf("step %d differs after another picture was tipped", step)
		}
	}
}

func BenchmarkTip(b *testing.B) {
	benchmarkTransition(b, newTip(), tipSeconds)
}

func BenchmarkTipSettingOut(b *testing.B) {
	from := awkwardPictures()["white"]
	tipped := newTip()
	var picture frame.Frame
	for b.Loop() {
		tipped.Draw(&picture, from, &black, 1, 33)
	}
}

package scene

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// gardenInputs are those of the garden on a clear morning, with nothing in them that came from the internet.
func gardenInputs(read, reading, target int) Inputs {
	return Inputs{TicksPerSecond: testTicksPerSecond, Now: at(9, 41), ClockSynced: true, Southern: true,
		Books: NewBooks(read, reading, target)}
}

// gardenStates are the years of reading that the limits are held in: nothing, on the way, there, and far past it.
var gardenStates = []struct {
	name                  string
	read, reading, target int
}{
	{"zero-no-target", 0, 0, 0}, {"zero-of-24", 0, 1, 24}, {"1-of-24", 1, 1, 24}, {"12-of-24", 12, 2, 24},
	{"23-of-24", 23, 1, 24}, {"24-of-24", 24, 0, 24}, {"31-of-24", 31, 1, 24}, {"48-of-24", 48, 4, 24},
	{"999-of-24", 999, 4, 24}, {"9-no-target", 9, 2, 0}, {"48-no-target", 48, 1, 0}, {"24-of-12", 24, 4, 12},
	{"60-of-100", 60, 2, 100}, {"500-of-500", 500, 4, 500}, {"5-of-5", 5, 0, 5}, {"1-of-1", 1, 0, 1},
}

// goldenGardens are the moments kept under testdata.
func goldenGardens() []fixture {
	var moments []fixture
	for _, state := range gardenStates {
		moments = append(moments, fixture{state.name, gardenInputs(state.read, state.reading, state.target)})
	}
	unread, crescent := gardenInputs(0, 0, 0), gardenInputs(18, 2, 24)
	unread.Books = nil
	crescent.Now, crescent.Southern = crescent.Now.AddDate(0, 0, -9), false
	marked, notSet := gardenInputs(6, 1, 24), gardenInputs(6, 1, 24)
	marked.HasMark, notSet.ClockSynced, notSet.Now = true, false, time.Unix(0, 0).In(melbourne)
	return append(moments, fixture{"before-the-books-are-known", unread}, fixture{"crescent-in-the-north", crescent},
		fixture{"mark", marked}, fixture{"clock-not-set", notSet})
}

// gardenLevel is the mean level of a garden over its loop on the night of a full moon, which gives the most light.
func gardenLevel(in Inputs, every uint64, draw func(f *frame.Frame, in *Inputs)) float64 {
	in.Now = time.Date(2026, time.December, 24, 20, 8, 0, 0, melbourne)
	var picture frame.Frame
	sum, drawn := 0.0, 0.0
	for ; in.Tick < gardenLoopSteps; in.Tick += every {
		draw(&picture, &in)
		sum, drawn = sum+meanLevel(&picture), drawn+1
	}
	return sum / drawn
}

func TestTheGardenGivesNoMoreLightThanTheBrightestWeather(t *testing.T) {
	for _, state := range gardenStates {
		t.Run(state.name, func(t *testing.T) {
			in := gardenInputs(state.read, state.reading, state.target)
			alone := gardenLevel(in, stepsPerSecond/3, new(garden).Draw)
			counted := gardenLevel(in, stepsPerSecond/3, newGarden().Draw)
			t.Logf("mean level %.1f over the loop, %.1f with the count", alone, counted)
			if alone > brightestForestLevel || counted > brightestRecordLevel {
				t.Errorf("want at most %d and %d", brightestForestLevel, brightestRecordLevel)
			}
		})
	}
	t.Run("every-book", func(t *testing.T) {
		brightest, brightestAt := 0.0, 0
		for read := range lastBooksSeen[24] + 1 {
			if level := gardenLevel(gardenInputs(read, 4, 24), 10*stepsPerSecond, new(garden).Draw); level > brightest {
				brightest, brightestAt = level, read
			}
		}
		t.Logf("the brightest is that of %d books, at %.1f", brightestAt, brightest)
		if brightest > brightestForestLevel {
			t.Errorf("mean level %.1f, want at most %d", brightest, brightestForestLevel)
		}
	})
}

// lastBooksSeen are how many books in a year each still change the garden, for some targets. After them only the
// count goes on.
var lastBooksSeen = map[int]int{0: 224, 1: 178, 5: 186, 12: 200, 24: 224, 52: 280, 100: 376, 365: 376, 500: 369}

// Every book is to be seen in the garden, and none may take away from what the ones before it have grown.
func TestEveryBookGrowsTheGardenAndNoneMakesItPoorer(t *testing.T) {
	for target, lastSeen := range lastBooksSeen {
		t.Run(fmt.Sprintf("target-%d", target), func(t *testing.T) {
			var before, now frame.Frame
			drop := 0.0
			grown := growthOf(0, 1, target)
			in := gardenInputs(0, 1, target)
			DrawGarden(&before, &in)
			for read := 1; read <= lastSeen+1; read++ {
				in = gardenInputs(read, 1, target)
				DrawGarden(&now, &in)
				if change := changeBetween(&before, &now); (change >= 8) != (read <= lastSeen) {
					t.Errorf("book %d changes the picture by %d, and the last to be seen is to be %d", read, change, lastSeen)
				}
				drop = max(drop, meanLevel(&before)-meanLevel(&now))
				next := growthOf(read, 1, target)
				if next.blooms <= grown.blooms || next.figureStars < grown.figureStars || next.strayStars < grown.strayStars ||
					next.lily < grown.lily || next.motes < grown.motes {
					t.Errorf("book %d turns %+v into %+v", read, grown, next)
				}
				before, grown = now, next
			}
			t.Logf("no book takes more than %.2f from the mean level", drop)
		})
	}
}

// At twice the target the garden is as lavish as it gets, in even steps from what the target had grown.
func TestAtTwiceTheTargetTheWholeGardenIsInFlower(t *testing.T) {
	for _, target := range []int{1, 5, 12, 24, 52, 100} {
		grown, before := growthOf(2*target, 0, target), growthOf(target, 0, target)
		want := gardenGrowth{blooms: lavishGarden, figureStars: fullGarden, strayStars: lavishGarden - fullGarden,
			lily: lilyOpen, motes: mostMotesShown}
		if grown != want {
			t.Errorf("twice a target of %d grows %+v, want %+v", target, grown, want)
		}
		even := (lavishGarden - before.blooms) / target
		for read := target + 1; read <= 2*target; read++ {
			now := growthOf(read, 0, target)
			if more := now.blooms - before.blooms; more < even || more > even+1 {
				t.Errorf("book %d of %d brings %d, want %d or one more", read, target, more, even)
			}
			if now.motes == 0 {
				t.Errorf("no light rises at %d of %d", read, target)
			}
			before = now
		}
	}
	if len(gardenPlaces()) > lavishGarden || len(strayStars) > lavishGarden-fullGarden {
		t.Errorf("%d places and %d stars do not all show in the lavish garden", len(gardenPlaces()), len(strayStars))
	}

	lavish := growthOf(2*usualTarget, 0, usualTarget)
	lavish.lily, lavish.motes = lilyNone, 0
	if grown := growthOf(2*usualTarget, 0, 0); grown != lavish {
		t.Errorf("without a target the lavish garden is %+v, want %+v", grown, lavish)
	}
}

// steepestInGarden is the most that a colour of an LED may change by from one frame to the next, as in the galaxy.
const steepestInGarden = 32

// steepestChange is the most that any colour of an LED differs by between two frames.
func steepestChange(one, other *frame.Frame) int {
	steepest := 0
	for index, level := range one.Pix {
		steepest = max(steepest, int(level)-int(other.Pix[index]), int(other.Pix[index])-int(level))
	}
	return steepest
}

func TestTheGardenLoopsWithoutAJump(t *testing.T) {
	if gardenLoopSteps < 20*stepsPerSecond {
		t.Errorf("a loop of %d steps is seen to repeat, want at least twenty seconds", gardenLoopSteps)
	}
	for _, state := range gardenStates {
		t.Run(state.name, func(t *testing.T) {
			scene, in := newGarden(), gardenInputs(state.read, state.reading, state.target)
			var first, before, now frame.Frame
			scene.Draw(&first, &in)
			before = first
			steepest, greatest, still := 0, 0, 0
			for in.Tick = 1; in.Tick < gardenLoopSteps; in.Tick++ {
				scene.Draw(&now, &in)
				change := changeBetween(&before, &now)
				if change == 0 {
					still++
				}
				steepest, greatest = max(steepest, steepestChange(&before, &now)), max(greatest, change)
				before = now
			}
			scene.Draw(&now, &in)
			if !now.Equal(&first) {
				t.Error("the loop does not end where it began")
			}
			if wrap := changeBetween(&before, &first); wrap > greatest {
				t.Errorf("from the last step to the first the picture changes by %d, more than within the loop (%d)", wrap, greatest)
			}
			t.Logf("no colour of an LED changes by more than %d from one frame to the next, %d frames change nothing",
				steepest, still)
			if steepest > steepestInGarden {
				t.Errorf("a colour of an LED changes by %d in one frame, want at most %d", steepest, steepestInGarden)
			}
			if greatest == 0 {
				t.Error("nothing ever moves")
			}
		})
	}
}

// What another book brings opens slowly, and so does the new year's empty garden, whatever comes in the middle of it.
func TestAnotherBookOpensWithoutAJump(t *testing.T) {
	for _, change := range []struct {
		name     string
		from, to *Books
	}{
		{"the first book", NewBooks(0, 1, 24), NewBooks(1, 0, 24)},
		{"the last before the target", NewBooks(23, 1, 24), NewBooks(24, 0, 24)},
		{"one that brings seven flowers", NewBooks(30, 1, 24), NewBooks(31, 0, 24)},
		{"one that brings all of them", NewBooks(1, 1, 1), NewBooks(2, 0, 1)},
		{"a higher target", NewBooks(48, 2, 24), NewBooks(48, 2, 100)},
		{"a new year", NewBooks(48, 2, 24), NewBooks(0, 2, 0)},
	} {
		t.Run(change.name, func(t *testing.T) {
			scene, in := newGarden(), gardenInputs(0, 0, 0)
			var before, now, settledOn frame.Frame
			in.Books = change.from
			scene.Draw(&before, &in)
			steepest := 0
			for in.Tick = 1; in.Tick < 2*gardenOpeningSteps+30; in.Tick++ {
				switch in.Tick {
				case 10:
					in.Books = change.to
				case 60:
					// One more comes while the last is opening
					in.Books = NewBooks(change.to.Read+1, 0, change.to.Target)
				}
				scene.Draw(&now, &in)
				steepest = max(steepest, steepestChange(&before, &now))
				before = now
			}
			t.Logf("no colour of an LED changes by more than %d from one frame to the next", steepest)
			if steepest > steepestInGarden {
				t.Errorf("a colour of an LED changes by %d in one frame, want at most %d", steepest, steepestInGarden)
			}
			in.Tick--
			newGarden().Draw(&settledOn, &in)
			if !now.Equal(&settledOn) {
				t.Error("the garden does not come to what the last book makes of it")
			}
		})
	}
}

// A display runs for years, and its loop is to close as well at the end of them as on the first day.
func TestTheGardenIsTheSamePictureAfterYears(t *testing.T) {
	const tenYears = 10 * 366 * 24 * 60 * 60 * testTicksPerSecond
	onShow, in := newGarden(), gardenInputs(31, 2, 24)
	for _, begins := range []uint64{1<<31 - 60, 1<<32 - 60, tenYears} {
		for tick := begins; tick < begins+120; tick++ {
			var shown, expected frame.Frame
			in.Tick = tick
			onShow.Draw(&shown, &in)
			in.Tick = tick % gardenLoopSteps
			newGarden().Draw(&expected, &in)
			if !shown.Equal(&expected) {
				t.Fatalf("tick %d is not the picture of its step", tick)
			}
		}
	}
}

// The count keeps its own LEDs, and nothing that grows or moves comes right beside it.
func TestNothingInTheGardenCrowdsTheCount(t *testing.T) {
	in := gardenInputs(888, 4, 24)
	scene, brightest := newGarden(), 0
	var count, picture frame.Frame
	(&garden{isCounted: true}).writeCount(&count, in.Books, &in)
	for ; in.Tick < gardenLoopSteps; in.Tick++ {
		scene.Draw(&picture, &in)
		for y := range countHeight {
			for x := frame.Width - countWidth; x < frame.Width; x++ {
				if ink := count.At(x, y); ink != (frame.Color{}) {
					if picture.At(x, y) != ink {
						t.Fatalf("at tick %d the count at %d,%d is covered", in.Tick, x, y)
					}
					continue
				}
				behind := picture.At(x, y)
				brightest = max(brightest, int(max(behind.R, behind.G, behind.B)))
			}
		}
	}
	t.Logf("nothing round the count is brighter than level %d", brightest)
	if brightest >= 64 {
		t.Errorf("an LED round the count is at level %d, want under 64", brightest)
	}
}

func TestTheGardenCountsTheBooksInItsCornerAndWritesNothingElse(t *testing.T) {
	plain := gardenInputs(6, 0, 24)
	marked, unread := plain, plain
	marked.HasMark, unread.Books = true, nil
	for what, moment := range map[string]struct {
		in        Inputs
		isCounted bool
	}{
		"six books": {plain, true}, "before the books are known": {unread, false}, "under the mark": {marked, false},
	} {
		var behind, picture frame.Frame
		DrawGarden(&behind, &moment.in)
		newGarden().Draw(&picture, &moment.in)
		isCounted := false
		for y := range frame.Height {
			for x := range frame.Width {
				if picture.At(x, y) == behind.At(x, y) {
					continue
				}
				isCounted = true
				if x < frame.Width-countWidth || y >= countHeight {
					t.Errorf("%s: something is written at %d,%d", what, x, y)
				}
			}
		}
		if isCounted != moment.isCounted {
			t.Errorf("%s: the count is there: %t, want %t", what, isCounted, moment.isCounted)
		}
	}
}

func TestDrawingTheGardenDoesNotAllocate(t *testing.T) {
	// The fullest garden, with one that is opening over it at the start
	fullest, before := gardenInputs(224, 4, 24), NewBooks(223, 4, 24)
	var picture frame.Frame
	frametest.NoAllocations(t, gardenLoopSteps, func() func() {
		scene, in := newGarden(), fullest
		in.Books = before
		return func() {
			scene.Draw(&picture, &in)
			in.Books = fullest.Books
			in.Tick++
		}
	})
}

// The render loop is handed a garden that is painted already, and its first frame is to cost no more than any other.
func TestTheFirstFrameOfAGardenDoesNotAllocate(t *testing.T) {
	var picture frame.Frame
	frametest.NoAllocations(t, 1, func() func() {
		gardenMist, unreadGarden = sync.OnceValue(newGardenMist), sync.OnceValue(newUnreadGarden)
		scene, in := newGarden(), gardenInputs(31, 4, 24)
		return func() { scene.Draw(&picture, &in) }
	})
}

// BenchmarkGarden is what a frame of the garden costs in its fullest state, beside the dearest screen there is,
// which it may not cost more than:
//
//	dev/go test -run '^$' -bench Garden ./internal/scene/
func BenchmarkGarden(b *testing.B) {
	b.Run("the-weather-to-compare", func(b *testing.B) {
		scene, inputs := newEarth(), heavyRainByDay.at(0)
		var picture frame.Frame
		for b.Loop() {
			inputs.Tick++
			scene.Draw(&picture, inputs)
		}
	})
	fullest, before := gardenInputs(224, 4, 24), NewBooks(223, 4, 24)
	b.Run("garden", func(b *testing.B) {
		scene, in := newGarden(), fullest
		var picture frame.Frame
		b.ReportAllocs()
		for b.Loop() {
			in.Tick++
			scene.Draw(&picture, &in)
		}
	})
	b.Run("another-book-opening", func(b *testing.B) {
		scene, in := newGarden(), fullest
		var picture frame.Frame
		b.ReportAllocs()
		for b.Loop() {
			if in.Tick%gardenOpeningSteps == 0 {
				in.Books, before = before, in.Books
			}
			scene.Draw(&picture, &in)
			in.Tick++
		}
	})
	b.Run("painting-one", func(b *testing.B) {
		for b.Loop() {
			NewBooks(200, 4, 24)
		}
	})
}

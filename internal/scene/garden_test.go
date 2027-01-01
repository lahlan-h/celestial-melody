package scene

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// gardenWriting is everything that the owner can have written over the garden.
var gardenWriting = GardenLook{Clock: true, Count: true}

// gardenInputs are those of the garden on a clear morning, with nothing in them that came from the internet.
func gardenInputs(read, reading, target int, look GardenLook) Inputs {
	return Inputs{TicksPerSecond: testTicksPerSecond, Now: at(9, 41), ClockSynced: true, Southern: true,
		Garden: look, Books: NewBooks(read, reading, target)}
}

// gardenStates are the years of reading that the limits are held in: nothing, on the way, there, and far past it.
var gardenStates = []struct {
	name                  string
	read, reading, target int
}{
	{"zero-no-target", 0, 0, 0}, {"zero-of-24", 0, 1, 24}, {"1-of-24", 1, 1, 24}, {"12-of-24", 12, 2, 24},
	{"23-of-24", 23, 1, 24}, {"24-of-24", 24, 0, 24}, {"31-of-24", 31, 1, 24}, {"200-of-24", 200, 4, 24},
	{"999-of-24", 999, 4, 24}, {"9-no-target", 9, 2, 0}, {"40-no-target", 40, 1, 0}, {"200-no-target", 200, 4, 0},
	{"60-of-100", 60, 2, 100}, {"500-of-500", 500, 4, 500}, {"5-of-5", 5, 0, 5}, {"1-of-1", 1, 0, 1},
}

// goldenGardens are the moments kept under testdata.
func goldenGardens() []fixture {
	var moments []fixture
	for _, state := range gardenStates {
		moments = append(moments, fixture{state.name, gardenInputs(state.read, state.reading, state.target, gardenWriting)})
	}
	unread, crescent := gardenInputs(0, 0, 0, gardenWriting), gardenInputs(18, 2, 24, GardenLook{})
	unread.Books = nil
	crescent.Now, crescent.Southern = crescent.Now.AddDate(0, 0, -9), false
	marked, notSet := gardenInputs(6, 1, 24, gardenWriting), gardenInputs(6, 1, 24, gardenWriting)
	marked.HasMark, notSet.ClockSynced, notSet.Now = true, false, time.Unix(0, 0).In(melbourne)
	return append(moments, fixture{"before-the-books-are-known", unread}, fixture{"crescent-in-the-north", crescent},
		fixture{"mark", marked}, fixture{"clock-not-set", notSet})
}

func TestTheGardenGivesNoMoreLightThanTheBrightestWeather(t *testing.T) {
	for _, state := range gardenStates {
		t.Run(state.name, func(t *testing.T) {
			for _, look := range []struct {
				GardenLook
				limit float64
			}{{GardenLook{}, brightestForestLevel}, {gardenWriting, brightestRecordLevel}} {
				scene, in := newGarden(), gardenInputs(state.read, state.reading, state.target, look.GardenLook)
				// The full moon gives the most, and eights light the most dots
				in.Now, in.TwentyFourHour = time.Date(2026, time.December, 24, 20, 8, 0, 0, melbourne), true
				var picture frame.Frame
				sum, drawn := 0.0, 0.0
				for ; in.Tick < gardenLoopSteps; in.Tick += stepsPerSecond / 3 {
					scene.Draw(&picture, &in)
					sum, drawn = sum+meanLevel(&picture), drawn+1
				}
				t.Logf("mean level %.1f over the loop, written on: %t", sum/drawn, look.Clock)
				if sum/drawn > look.limit {
					t.Errorf("mean level %.1f over the loop, want at most %.0f", sum/drawn, look.limit)
				}
			}
		})
	}
}

// mostBooksToTellApart is how many books in a year each still change the garden. After them only the count goes on.
const mostBooksToTellApart = 300

// Every book is to be seen in the garden, and none may take away from what the ones before it have grown.
func TestEveryBookGrowsTheGardenAndNoneMakesItPoorer(t *testing.T) {
	for _, target := range []int{0, 1, 5, 12, 24, 52, 100, 365, 500} {
		t.Run(fmt.Sprintf("target-%d", target), func(t *testing.T) {
			var before, now frame.Frame
			drop := 0.0
			grown := growthOf(0, 1, target)
			in := gardenInputs(0, 1, target, GardenLook{})
			newGarden().Draw(&before, &in)
			for read := 1; read <= mostBooksToTellApart; read++ {
				in = gardenInputs(read, 1, target, GardenLook{})
				newGarden().Draw(&now, &in)
				if changeBetween(&before, &now) < 8 {
					t.Errorf("book %d changes the picture by %d", read, changeBetween(&before, &now))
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
			scene, in := newGarden(), gardenInputs(state.read, state.reading, state.target, GardenLook{})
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
		{"a new year", NewBooks(200, 2, 24), NewBooks(0, 2, 0)},
	} {
		t.Run(change.name, func(t *testing.T) {
			scene, in := newGarden(), gardenInputs(0, 0, 0, GardenLook{})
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
	onShow, in := newGarden(), gardenInputs(31, 2, 24, gardenWriting)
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

// What is written keeps its own LEDs, and nothing that grows or moves comes right beside it.
func TestNothingInTheGardenCrowdsTheWriting(t *testing.T) {
	in := gardenInputs(999, 4, 24, gardenWriting)
	in.Now, in.TwentyFourHour = at(20, 48), true
	scene, brightest := newGarden(), 0
	var written, picture frame.Frame
	writeOnGarden(&written, &in)
	for ; in.Tick < gardenLoopSteps; in.Tick++ {
		scene.Draw(&picture, &in)
		for y := range writingHeight {
			for x := range frame.Width {
				if x >= writingWidth && x < frame.Width-writingWidth {
					continue
				}
				if ink := written.At(x, y); ink != (frame.Color{}) {
					if picture.At(x, y) != ink {
						t.Fatalf("at tick %d the writing at %d,%d is covered", in.Tick, x, y)
					}
					continue
				}
				behind := picture.At(x, y)
				brightest = max(brightest, int(max(behind.R, behind.G, behind.B)))
			}
		}
	}
	t.Logf("nothing round the writing is brighter than level %d", brightest)
	if brightest >= 64 {
		t.Errorf("an LED round the writing is at level %d, want under 64", brightest)
	}
}

func TestTheGardenWritesOnlyWhatItKnowsAndIsAskedFor(t *testing.T) {
	lit := func(in Inputs) (left, right bool) {
		var written frame.Frame
		writeOnGarden(&written, &in)
		for index := range written.Pix {
			if written.Pix[index] > 0 {
				if index/3%frame.Width < frame.Width/2 {
					left = true
				} else {
					right = true
				}
			}
		}
		return left, right
	}
	plain := gardenInputs(6, 0, 24, gardenWriting)
	marked, unread := plain, plain
	marked.HasMark, unread.Books = true, nil
	clockOnly, countOnly := plain, plain
	clockOnly.Garden.Count, countOnly.Garden.Clock = false, false
	for what, moment := range map[string]struct {
		in          Inputs
		left, right bool
	}{
		"both":                       {plain, true, true},
		"the clock":                  {clockOnly, true, false},
		"the count":                  {countOnly, false, true},
		"before the books are known": {unread, true, false},
		"under the mark":             {marked, true, false},
	} {
		if left, right := lit(moment.in); left != moment.left || right != moment.right {
			t.Errorf("%s: time %t, count %t; want %t, %t", what, left, right, moment.left, moment.right)
		}
	}
}

func TestDrawingTheGardenDoesNotAllocate(t *testing.T) {
	// The fullest garden, with one that is opening over it at the start
	fullest, before := gardenInputs(376, 4, 24, gardenWriting), NewBooks(375, 4, 24)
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
		gardenMist = sync.OnceValue(newGardenMist)
		scene, in := newGarden(), gardenInputs(31, 4, 24, gardenWriting)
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
	fullest, before := gardenInputs(376, 4, 24, gardenWriting), NewBooks(375, 4, 24)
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

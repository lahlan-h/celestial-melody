package scene

import (
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// brightestForestLevel is the most light a forest may give on average over its loop, as the mean level of
// every LED's three colours. The LEDs are what heats the housing, so a forest is to give no more than the
// brightest weather does: the Earth under cloud by day, which gives 61. The planets give 24 and a record 71.
const brightestForestLevel = 60

// meanLevel is the average of every LED's red, green and blue.
func meanLevel(picture *frame.Frame) float64 {
	sum := 0
	for _, level := range picture.Pix {
		sum += int(level)
	}
	return float64(sum) / float64(len(picture.Pix))
}

// changeBetween is how much light changes from one frame to another, summed over every LED.
func changeBetween(one, other *frame.Frame) int {
	change := 0
	for index, level := range one.Pix {
		change += max(int(level)-int(other.Pix[index]), int(other.Pix[index])-int(level))
	}
	return change
}

func TestEveryForestHasAName(t *testing.T) {
	seen := map[string]bool{}
	for _, entry := range forestBackgrounds {
		if entry.name == "" || seen[entry.name] {
			t.Errorf("the forest %q has no name of its own", entry.name)
		}
		seen[entry.name] = true
		if entry.loopSteps < 20*stepsPerSecond {
			t.Errorf("%s: a loop of %d steps is seen to repeat, want at least twenty seconds", entry.name, entry.loopSteps)
		}
	}
}

func TestAForestIsTheSamePictureWheneverAStepIsDrawn(t *testing.T) {
	for _, entry := range forestBackgrounds {
		t.Run(entry.name, func(t *testing.T) {
			background := entry.painted()
			moments := []int{0, entry.loopSteps / 3, entry.loopSteps / 2, entry.loopSteps - 1}
			inOrder := make([]frame.Frame, len(moments))
			var picture frame.Frame
			for step := range entry.loopSteps {
				background.draw(&picture, step)
				for index, moment := range moments {
					if step == moment {
						inOrder[index] = picture
					}
				}
			}
			for index := len(moments) - 1; index >= 0; index-- {
				// Unlike anything a forest draws, so an LED that it leaves unpainted shows
				picture.Fill(frame.Color{R: 255, B: 255})
				background.draw(&picture, moments[index])
				if !picture.Equal(&inOrder[index]) {
					t.Errorf("step %d is another picture when it is drawn out of turn", moments[index])
				}
			}
		})
	}
}

// A forest that is on show follows the owner's choices, as if it had only just begun with them.
func TestAForestOnShowIsTheOneThatWouldBeDrawnAfresh(t *testing.T) {
	onShow, in := newForest(), forestClockInputs(at(9, 41), false, ForestClock{Position: ClockMiddle})
	var before frame.Frame
	for _, change := range []struct {
		what string
		make func()
	}{
		{"nothing yet", func() {}},
		{"another forest", func() { in.Forest.Background = forestBackgrounds[len(forestBackgrounds)-1].name }},
		{"no clock", func() { in.Forest.Clock.Shown = false }},
		{"a clock again, a minute later", func() { in.Forest.Clock.Shown, in.Now = true, at(9, 42) }},
		{"a forest that this version does not know", func() { in.Forest.Background = "coral reef" }},
	} {
		change.make()
		var shown, afresh frame.Frame
		onShow.Draw(&shown, &in)
		newForest().Draw(&afresh, &in)
		if !shown.Equal(&afresh) {
			t.Errorf("after a change to %s the forest is not the one that was asked for", change.what)
		}
		if shown.Equal(&before) {
			t.Errorf("a change to %s changes nothing", change.what)
		}
		before = shown
	}
}

// The display and the pictures for the dashboard draw the same forest at the same time.
func TestAForestIsTheSamePictureWhileOthersDrawIt(t *testing.T) {
	const drawers, stepsEach = 4, 100
	for _, entry := range forestBackgrounds {
		t.Run(entry.name, func(t *testing.T) {
			background := entry.painted()
			stepOf := func(drawer, nth int) int { return (drawer*entry.loopSteps/drawers + nth) % entry.loopSteps }
			var alone, together [drawers][stepsEach]frame.Frame
			var drawing sync.WaitGroup
			for drawer := range drawers {
				for nth := range stepsEach {
					background.draw(&alone[drawer][nth], stepOf(drawer, nth))
				}
			}
			for drawer := range drawers {
				drawing.Go(func() {
					for nth := range stepsEach {
						background.draw(&together[drawer][nth], stepOf(drawer, nth))
					}
				})
			}
			drawing.Wait()
			if together != alone {
				t.Error("a forest that several draw at once is another picture")
			}
		})
	}
}

func TestAForestLoopsWithoutAJump(t *testing.T) {
	for _, entry := range forestBackgrounds {
		t.Run(entry.name, func(t *testing.T) {
			background := entry.painted()
			var first, before, now frame.Frame
			background.draw(&first, 0)
			before = first
			greatest := 0
			for step := 1; step < entry.loopSteps; step++ {
				background.draw(&now, step)
				greatest = max(greatest, changeBetween(&before, &now))
				before = now
			}
			if greatest == 0 {
				t.Fatal("nothing ever moves")
			}
			if wrap := changeBetween(&before, &first); wrap > greatest {
				t.Errorf("from the last step to the first the picture changes by %d, more than between any two "+
					"steps within the loop (%d)", wrap, greatest)
			}
		})
	}
}

func TestAForestGivesNoMoreLightThanTheBrightestWeather(t *testing.T) {
	for _, entry := range forestBackgrounds {
		t.Run(entry.name, func(t *testing.T) {
			background := entry.painted()
			var picture frame.Frame
			sum, brightest := 0.0, 0.0
			for step := range entry.loopSteps {
				background.draw(&picture, step)
				level := meanLevel(&picture)
				sum, brightest = sum+level, max(brightest, level)
			}
			average := sum / float64(entry.loopSteps)
			t.Logf("mean level %.1f over the loop, %.1f at its brightest", average, brightest)
			if average > brightestForestLevel {
				t.Errorf("mean level %.1f over the loop, want at most %d", average, brightestForestLevel)
			}
		})
	}
}

// brightestRecordLevel is what a record gives on average, the most of any screen that nobody has added a photo to. A
// clock is lighter than the forest it stands over: the largest one takes a forest past brightestForestLevel.
const brightestRecordLevel = 71

func TestAForestWithTheBrightestClockGivesNoMoreLightThanARecord(t *testing.T) {
	// Eights light the most dots
	mostLit := at(8, 8).Add(38 * time.Second)
	for _, entry := range forestBackgrounds {
		t.Run(entry.name, func(t *testing.T) {
			scene, brightest := newForest(), 0.0
			var picture frame.Frame
			for position := range clockPositionNames {
				inputs := forestClockInputs(mostLit, true, ForestClock{Position: ClockPosition(position), Size: ClockLarge,
					Color: ClockWhite, Seconds: true, Date: true})
				inputs.Forest.Background = entry.name
				sum, drawn := 0.0, 0.0
				for step := 0; step < entry.loopSteps; step += stepsPerSecond / 3 {
					inputs.Tick = uint64(step) * uint64(inputs.TicksPerSecond) / stepsPerSecond
					scene.Draw(&picture, &inputs)
					sum, drawn = sum+meanLevel(&picture), drawn+1
				}
				brightest = max(brightest, sum/drawn)
			}
			t.Logf("mean level %.1f over the loop with the clock where it gives the most", brightest)
			if brightest > brightestRecordLevel {
				t.Errorf("mean level %.1f over the loop, want at most %d", brightest, brightestRecordLevel)
			}
		})
	}
}

// A display runs for years, and its loop is to close as well at the end of them as on the first day.
func TestAForestIsTheSamePictureAfterYears(t *testing.T) {
	const tenYears = 10 * 366 * 24 * 60 * 60 * testTicksPerSecond
	for _, entry := range forestBackgrounds {
		scene, background := newForest(), entry.painted()
		var shown, expected frame.Frame
		inputs := Inputs{TicksPerSecond: testTicksPerSecond, Forest: ForestLook{Background: entry.name}}
		for _, begins := range []uint64{1<<31 - 60, 1<<32 - 60, tenYears} {
			for inputs.Tick = begins; inputs.Tick < begins+120; inputs.Tick++ {
				scene.Draw(&shown, &inputs)
				background.draw(&expected, int(stepsIn(inputs.Tick, &inputs)%uint64(entry.loopSteps)))
				if !shown.Equal(&expected) {
					t.Fatalf("%s: tick %d is not the picture of its step", entry.name, inputs.Tick)
				}
			}
		}
	}
}

func TestDrawingAForestDoesNotAllocate(t *testing.T) {
	for _, entry := range forestBackgrounds {
		t.Run(entry.name, func(t *testing.T) {
			var picture frame.Frame
			frametest.NoAllocations(t, entry.loopSteps, func() func() {
				scene, inputs := newForest(), Inputs{TicksPerSecond: testTicksPerSecond,
					Forest: ForestLook{Background: entry.name}}
				return func() {
					scene.Draw(&picture, &inputs)
					inputs.Tick++
				}
			})
		})
	}
}

// The render loop draws a forest that PrepareForest has painted, and its first frame is to cost no more than any other.
// Every attempt begins with forests that have yet to be painted, for the one before would hide what it left to do.
func TestTheFirstFrameOfAPreparedForestDoesNotAllocate(t *testing.T) {
	for _, name := range ForestBackgrounds() {
		t.Run(name, func(t *testing.T) {
			var picture frame.Frame
			frametest.NoAllocations(t, 1, func() func() {
				forestBackgrounds = listForests()
				PrepareForest(name)
				scene, inputs := newForest(), forestClockInputs(at(9, 41), false, ForestClock{})
				inputs.Forest.Background = name
				return func() { scene.Draw(&picture, &inputs) }
			})
		})
	}
}

// BenchmarkForest is what a frame of each forest costs, beside the dearest screen there was before them:
//
//	dev/go test -run '^$' -bench Forest ./internal/scene/
func BenchmarkForest(b *testing.B) {
	b.Run("the-weather-to-compare", func(b *testing.B) {
		scene, inputs := newEarth(), heavyRainByDay.at(0)
		var picture frame.Frame
		for b.Loop() {
			inputs.Tick++
			scene.Draw(&picture, inputs)
		}
	})
	for _, entry := range forestBackgrounds {
		b.Run(entry.name, func(b *testing.B) {
			background := entry.painted()
			var picture frame.Frame
			step := 0
			b.ReportAllocs()
			for b.Loop() {
				background.draw(&picture, step)
				step = (step + 1) % entry.loopSteps
			}
		})
	}
}

var heavyRainByDay = fixture{"heavy-rain-day", Inputs{
	Now: at(9, 41), ClockSynced: true, Weather: weatherOf(sky.HeavyRain, true, 21, 28, 14)}}

// firstForest is the one that the clock is tested over, where any would do.
var firstForest = ForestBackgrounds()[0]

var forestAlone = fixture{"alone", Inputs{Now: at(9, 41), ClockSynced: true,
	Forest: ForestLook{Background: firstForest}}}

package scene

import (
	"sync"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

const (
	// A turn of the galaxy that took less than a minute would not be slow, and one of more than ten would not be
	// seen to turn at all.
	fastestMilkyWayTurnSteps = 60 * stepsPerSecond
	slowestMilkyWayTurnSteps = 10 * 60 * stepsPerSecond

	// milkyWayClipSteps is how much of a loop is kept at its own speed for the page that plays it: half from the
	// end of the loop and half from its beginning, so that the place where it closes is in the middle.
	milkyWayClipSteps = 20 * stepsPerSecond
	// milkyWayLapseFrames is how many frames show the whole loop, quickened.
	milkyWayLapseFrames = 600
)

func TestEveryMilkyWayHasANameAndTurnsSlowly(t *testing.T) {
	seen := map[string]bool{}
	for _, entry := range milkyWayContenders {
		if entry.name == "" || seen[entry.name] {
			t.Errorf("the Milky Way %q has no name of its own", entry.name)
		}
		seen[entry.name] = true
		if entry.loopSteps < fastestMilkyWayTurnSteps || entry.loopSteps > slowestMilkyWayTurnSteps {
			t.Errorf("%s: a loop of %d steps, want from %d to %d", entry.name, entry.loopSteps,
				fastestMilkyWayTurnSteps, slowestMilkyWayTurnSteps)
		}
	}
}

func TestAMilkyWayIsTheSamePictureWheneverAStepIsDrawn(t *testing.T) {
	for _, entry := range milkyWayContenders {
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
				// Unlike anything a galaxy draws, so an LED that it leaves unpainted shows
				picture.Fill(frame.Color{G: 255})
				background.draw(&picture, moments[index])
				if !picture.Equal(&inOrder[index]) {
					t.Errorf("step %d is another picture when it is drawn out of turn", moments[index])
				}
			}
		})
	}
}

// The loop closes without a jump, and nothing within it jumps either: the picture never changes much more from
// one step to the next than it usually does.
func TestAMilkyWayTurnsSmoothlyAndLoopsWithoutAJump(t *testing.T) {
	for _, entry := range milkyWayContenders {
		t.Run(entry.name, func(t *testing.T) {
			background := entry.painted()
			var first, before, now frame.Frame
			background.draw(&first, 0)
			before = first
			greatest, sum, still, longestStill, stillNow, greatestOfOneLevel := 0, 0, 0, 0, 0, 0
			for step := 1; step < entry.loopSteps; step++ {
				background.draw(&now, step)
				change := changeBetween(&before, &now)
				for index, level := range now.Pix {
					greatestOfOneLevel = max(greatestOfOneLevel, int(level)-int(before.Pix[index]),
						int(before.Pix[index])-int(level))
				}
				greatest, sum = max(greatest, change), sum+change
				if change == 0 {
					still, stillNow = still+1, stillNow+1
					longestStill = max(longestStill, stillNow)
				} else {
					stillNow = 0
				}
				before = now
			}
			wrap := changeBetween(&before, &first)
			usual := sum / (entry.loopSteps - 1)
			t.Logf("change between two steps: usually %d, at most %d, %d across the end of the loop; %d steps "+
				"change nothing, at most %d in a row; no colour of an LED changes by more than %d", usual, greatest, wrap, still,
				longestStill, greatestOfOneLevel)
			if greatest == 0 {
				t.Fatal("nothing ever moves")
			}
			if wrap > greatest {
				t.Errorf("from the last step to the first the picture changes by %d, more than between any two "+
					"steps within the loop (%d)", wrap, greatest)
			}
			if longestStill >= stepsPerSecond/2 {
				t.Errorf("the picture stands still for %d steps in a row, which is seen as a halt", longestStill)
			}
		})
	}
}

// The display and the pictures for the dashboard may draw the same galaxy at the same time.
func TestAMilkyWayIsTheSamePictureWhileOthersDrawIt(t *testing.T) {
	const drawers, stepsEach = 4, 100
	for _, entry := range milkyWayContenders {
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
				t.Error("a galaxy that several draw at once is another picture")
			}
		})
	}
}

func TestAMilkyWayGivesNoMoreLightThanTheBrightestWeather(t *testing.T) {
	for _, entry := range milkyWayContenders {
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

func TestAMilkyWayWithTheBrightestClockGivesNoMoreLightThanARecord(t *testing.T) {
	for _, entry := range milkyWayContenders {
		t.Run(entry.name, func(t *testing.T) {
			background, brightest := entry.painted(), 0.0
			var picture frame.Frame
			for position := range clockPositionNames {
				// Eights light the most dots
				inputs := forestClockInputs(at(8, 8), true, ForestClock{Position: ClockPosition(position),
					Size: ClockLarge, Color: ClockWhite, Seconds: true, Date: true})
				var clock standingClock
				sum, drawn := 0.0, 0.0
				for step := 0; step < entry.loopSteps; step += stepsPerSecond / 3 {
					background.draw(&picture, step)
					clock.draw(&picture, &inputs)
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

func TestDrawingAMilkyWayDoesNotAllocate(t *testing.T) {
	for _, entry := range milkyWayContenders {
		t.Run(entry.name, func(t *testing.T) {
			background := entry.painted()
			var picture frame.Frame
			frametest.NoAllocations(t, entry.loopSteps, func() func() {
				step := 0
				return func() {
					background.draw(&picture, step)
					step = (step + 1) % entry.loopSteps
				}
			})
		})
	}
}

// BenchmarkMilkyWay is what a frame of each design costs, beside the dearest screen there is, which none of them
// may cost more than:
//
//	dev/go test -run '^$' -bench MilkyWay ./internal/scene/
func BenchmarkMilkyWay(b *testing.B) {
	b.Run("the-weather-to-compare", func(b *testing.B) {
		scene, inputs := newEarth(), heavyRainByDay.at(0)
		var picture frame.Frame
		for b.Loop() {
			inputs.Tick++
			scene.Draw(&picture, inputs)
		}
	})
	for _, entry := range milkyWayContenders {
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

// milkyWayClocksToLookAt are the clocks that every design is shown under: small and large, in a corner, along an
// edge and over the core.
var milkyWayClocksToLookAt = []ForestClock{
	{Position: ClockBottom, Size: ClockMedium, Color: ClockCream},
	{Position: ClockMiddle, Size: ClockLarge, Color: ClockWhite},
	{Position: ClockTopLeft, Size: ClockSmall, Color: ClockGold, Date: true},
	{Position: ClockBottomRight, Size: ClockMedium, Color: ClockAqua, Seconds: true},
}

// TestMilkyWayLooks draws nothing unless it is asked to. For every design it writes a contact sheet,
// milkyway-<name>.png: twelve moments spread evenly over the loop, then four of them under a clock. For the page
// that plays the designs it also writes those four as milkyway-<name>-clocks.frames.gz, twenty seconds at their own
// speed with the end of the loop in the middle as milkyway-<name>-clip.frames.gz, and the whole loop quickened as
// milkyway-<name>-lapse.frames.gz.
//
//	dev/go test ./internal/scene/ -run TestMilkyWayLooks -look /src/build/look
func TestMilkyWayLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)

	for _, entry := range milkyWayContenders {
		background := entry.painted()
		var picture frame.Frame

		sheet := frametest.Sheet{Columns: 4, DotPitch: 6}
		for nth := range 12 {
			background.draw(&picture, nth*entry.loopSteps/12)
			sheet.Add(&picture)
		}
		underClock := func(nth int) *frame.Frame {
			inputs := forestClockInputs(at(9, 41), false, milkyWayClocksToLookAt[nth])
			var clock standingClock
			background.draw(&picture, nth*entry.loopSteps/len(milkyWayClocksToLookAt))
			clock.draw(&picture, &inputs)
			return &picture
		}
		for nth := range milkyWayClocksToLookAt {
			sheet.Add(underClock(nth))
		}
		sheet.Write(t, "milkyway-"+entry.name)

		writePackedFrames(t, "milkyway-"+entry.name+"-clocks", len(milkyWayClocksToLookAt), underClock)
		writePackedFrames(t, "milkyway-"+entry.name+"-clip", milkyWayClipSteps, func(nth int) *frame.Frame {
			background.draw(&picture, (entry.loopSteps-milkyWayClipSteps/2+nth)%entry.loopSteps)
			return &picture
		})
		writePackedFrames(t, "milkyway-"+entry.name+"-lapse", milkyWayLapseFrames, func(nth int) *frame.Frame {
			background.draw(&picture, nth*entry.loopSteps/milkyWayLapseFrames)
			return &picture
		})
	}
}

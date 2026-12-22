package director

import (
	"fmt"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// eveningPicture is a sun low over dark hills: bright, smooth and with a part too dark to matter.
func eveningPicture() *frame.Frame {
	picture := &frame.Frame{}
	for y := range frame.Height {
		for x := range frame.Width {
			color := frame.Mix(frame.Color{R: 40, G: 20, B: 90}, frame.Color{R: 255, G: 130, B: 40}, uint8(y*4))
			if (x-40)*(x-40)+(y-34)*(y-34) < 81 {
				color = frame.Color{R: 255, G: 236, B: 170}
			}
			if y > 46+(x/8)%5 {
				color = frame.Color{R: 18, G: 10, B: 28}
			}
			picture.Set(x, y, color)
		}
	}
	return picture
}

// recordPicture is a disc in quarters on black, so that how far it has turned can be seen.
func recordPicture() *frame.Frame {
	picture := &frame.Frame{}
	quarters := [4]frame.Color{{R: 230, G: 60, B: 90}, {R: 250, G: 190, B: 60}, {R: 40, G: 150, B: 200},
		{R: 90, G: 200, B: 110}}
	for y := range frame.Height {
		for x := range frame.Width {
			fromCentreX, fromCentreY := 2*x-63, 2*y-63
			if squared := fromCentreX*fromCentreX + fromCentreY*fromCentreY; squared > 62*62 || squared < 16 {
				continue
			}
			picture.Set(x, y, quarters[y/32*2+x/32])
		}
	}
	return picture
}

// awkwardPictures are the ones a transition is likeliest to trip over.
func awkwardPictures() map[string]*frame.Frame {
	white, noise, dot := &frame.Frame{}, &frame.Frame{}, &frame.Frame{}
	white.Fill(frame.Color{R: 255, G: 255, B: 255})
	level := uint32(9)
	for index := range noise.Pix {
		level = level*1664525 + 1013904223
		noise.Pix[index] = uint8(level >> 24)
	}
	dot.Set(63, 0, frame.Color{B: 255})
	return map[string]*frame.Frame{"black": {}, "white": white, "noise": noise, "dot": dot,
		"evening": eveningPicture(), "record": recordPicture()}
}

// stepsOf is how many frames a transition of that length takes on the panel.
func stepsOf(seconds float64) int { return int(seconds * ticksPerSecond) }

func wantItToEndExactly(t *testing.T, transition Transition) {
	t.Helper()
	pictures := awkwardPictures()
	for fromName, from := range pictures {
		for toName, to := range pictures {
			before, after := *from, *to
			for _, steps := range []int{1, 2, 15, 33, 50, 90} {
				var got frame.Frame
				for step := 1; step <= steps; step++ {
					transition.Draw(&got, from, to, step, steps)
				}
				if !got.Equal(to) {
					t.Errorf("from %s to %s in %d frames does not end on the new picture", fromName, toName, steps)
				}
			}
			if !from.Equal(&before) || !to.Equal(&after) {
				t.Fatalf("from %s to %s changed a picture it was given", fromName, toName)
			}
		}
	}
}

func wantNoAllocations(t *testing.T, seconds float64, begin func() Transition) {
	t.Helper()
	from, to, steps := eveningPicture(), recordPicture(), stepsOf(seconds)
	frametest.NoAllocations(t, 2*steps, func() func() {
		var picture frame.Frame
		transition, step := begin(), 0
		return func() {
			// Twice through, because a transition is used again
			step = step%steps + 1
			transition.Draw(&picture, from, to, step, steps)
		}
	})
}

func TestTheNeedleDropDrawsItsGoldenFrames(t *testing.T) {
	from, to, steps := eveningPicture(), recordPicture(), stepsOf(needleDropSeconds)
	if steps != 50 {
		t.Fatalf("it takes %d frames, want 50", steps)
	}
	needle := newNeedleDrop()
	for _, step := range []int{1, 6, 14, 20, 27, 35, 42, 49, 50} {
		picture := &frame.Frame{}
		needle.Draw(picture, from, to, step, steps)
		frametest.Golden(t, fmt.Sprintf("needle-%04d", step), picture)
	}
}

func TestTheNeedleDropEndsExactlyOnAnyPicture(t *testing.T) {
	wantItToEndExactly(t, newNeedleDrop())
}

func TestTheNeedleDropDoesNotAllocate(t *testing.T) {
	wantNoAllocations(t, needleDropSeconds, func() Transition { return newNeedleDrop() })
}

func TestTheNeedleCutsTheNextPictureFromTheRimInwards(t *testing.T) {
	var from, to frame.Frame
	from.Fill(frame.Color{R: 200})
	to.Fill(frame.Color{G: 200})
	needle := newNeedleDrop()
	const steps = 50

	// On the left, away from the arm, and between the walls of the grooves
	const rim, nearLabel = 2, 27
	cutAt := func(x int) int {
		for step := 1; step <= steps; step++ {
			var picture frame.Frame
			needle.Draw(&picture, &from, &to, step, steps)
			if color := picture.At(x, 32); color.G > color.R {
				return step
			}
		}
		return steps + 1
	}
	if atRim, inside := cutAt(rim), cutAt(nearLabel); atRim >= inside || inside > steps {
		t.Errorf("the rim changes at step %d and the middle at %d, want the rim first", atRim, inside)
	}
}

func TestTheRecordTurnsOnceAndComesToRest(t *testing.T) {
	if start, end := recordTurns(0), recordTurns(1); start != 0 || end != 1 {
		t.Errorf("it turns from %v to %v, want from 0 to 1", start, end)
	}
	for t32 := float32(0); t32 < 0.74; t32 += 0.01 {
		if recordTurns(t32+0.005) <= recordTurns(t32) {
			t.Fatalf("it does not turn on at %v", t32)
		}
	}
}

func TestTransitionContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, piece := range []struct {
		name       string
		transition Transition
		seconds    float64
		from, to   *frame.Frame
	}{
		{"transition-needle", newNeedleDrop(), needleDropSeconds, eveningPicture(), recordPicture()},
		{"transition-tip-photo", newTip(), tipSeconds, eveningPicture(), &frame.Frame{}},
		{"transition-tip-record", newTip(), tipSeconds, recordPicture(), &frame.Frame{}},
	} {
		sheet := frametest.Sheet{Columns: 6, DotPitch: 5}
		steps := stepsOf(piece.seconds)
		var picture frame.Frame
		for step := 1; step <= steps; step++ {
			piece.transition.Draw(&picture, piece.from, piece.to, step, steps)
			if step%2 == 1 || step == steps {
				sheet.Add(&picture)
			}
		}
		sheet.Write(t, piece.name)
	}
}

func BenchmarkNeedleDrop(b *testing.B) {
	benchmarkTransition(b, newNeedleDrop(), needleDropSeconds)
}

func benchmarkTransition(b *testing.B, transition Transition, seconds float64) {
	from, to, steps := eveningPicture(), recordPicture(), stepsOf(seconds)
	var picture frame.Frame
	for b.Loop() {
		for step := 1; step <= steps; step++ {
			transition.Draw(&picture, from, to, step, steps)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Microseconds())/float64(b.N*steps), "µs/frame")
}

package occasion_test

import (
	"fmt"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
)

var black frame.Color

func forEachOccasion(t *testing.T, test func(t *testing.T, day occasion.Occasion)) {
	for _, dressed := range occasions {
		t.Run(dressed.name, func(t *testing.T) { test(t, dressed.day) })
	}
}

// onBlack is what an occasion draws over nothing.
func onBlack(day occasion.Occasion, tick uint64, ticksPerSecond int) *frame.Frame {
	picture := &frame.Frame{}
	occasion.Draw(picture, day, tick, ticksPerSecond)
	return picture
}

func litPixels(picture *frame.Frame) (lit int) {
	for y := range frame.Height {
		for x := range frame.Width {
			if picture.At(x, y) != black {
				lit++
			}
		}
	}
	return lit
}

func TestTheOccasionsDrawTheirGoldenFrames(t *testing.T) {
	for _, dressed := range occasions {
		for _, tick := range []uint64{0, 90, 450} {
			frametest.Golden(t, fmt.Sprintf("%s-on-black-%04d", dressed.name, tick), onBlack(dressed.day, tick, 30))
		}
	}
}

func TestNoOccasionLeavesThePictureAlone(t *testing.T) {
	for tick := range uint64(100) {
		picture := *sunset()
		occasion.Draw(&picture, occasion.None, tick, 30)
		if !picture.Equal(sunset()) {
			t.Fatalf("at tick %d the picture has changed", tick)
		}
	}
}

func TestTheOverlayLooksTheSameAtAnyFrameRate(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		for tick := range uint64(900) {
			if !onBlack(day, tick, 30).Equal(onBlack(day, 2*tick, 60)) {
				t.Fatalf("tick %d of 60 a second is not tick %d of 30", 2*tick, tick)
			}
		}
	})
}

func TestTheOverlayDoesNotAllocate(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		frametest.NoAllocations(t, 25*30, func() func() {
			var picture frame.Frame
			tick := uint64(0)
			return func() {
				occasion.Draw(&picture, day, tick, 30)
				tick++
			}
		})
	})
}

// The faintest light anywhere near the edge is enough to keep every trimming off it and off the pixels around it.
func TestNoTrimmingCoversOrCrowdsALitPixel(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		for y := range frame.Height {
			for x := range frame.Width {
				if min(x, y, frame.Width-1-x, frame.Height-1-y) > 3 {
					continue
				}
				var picture frame.Frame
				lit := frame.Color{B: 1}
				picture.Set(x, y, lit)
				occasion.DrawGarlands(&picture, day, 0)

				if got := picture.At(x, y); got != lit {
					t.Fatalf("the lit pixel (%d,%d) is covered with %v", x, y, got)
				}
				picture.Set(x, y, black)
				for beside := range 9 {
					if picture.At(x-1+beside%3, y-1+beside/3) != black {
						t.Fatalf("a trimming touches the lit pixel (%d,%d)", x, y)
					}
				}
			}
		}
	})
}

func TestTheTrimmingsStayWithinTwoPixelsOfTheEdge(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		var picture frame.Frame
		occasion.DrawGarlands(&picture, day, 0)
		if picture.IsBlack() {
			t.Fatal("there are no trimmings")
		}
		picture.FillRect(0, 0, frame.Width, 2, black)
		picture.FillRect(0, frame.Height-2, frame.Width, 2, black)
		picture.FillRect(0, 0, 2, frame.Height, black)
		picture.FillRect(frame.Width-2, 0, 2, frame.Height, black)
		if !picture.IsBlack() {
			t.Error("a trimming reaches further in")
		}
	})
}

func TestTheOverlayNeverTakesLightFromThePicture(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		under := sunset()
		for tick := range uint64(900) {
			picture := *under
			occasion.Draw(&picture, day, tick, 30)
			for index, level := range picture.Pix {
				if level < under.Pix[index] {
					t.Fatalf("at tick %d the overlay makes pixel %d darker", tick, index/3)
				}
			}
		}
	})
}

// longRun visits a quarter of an hour from the start, and as long again after a year of running.
func longRun(visit func(tick uint64)) {
	const quarterHour, year = 15 * 60 * 30, 365 * 24 * 60 * 60 * 30
	for tick := range uint64(quarterHour) {
		visit(tick)
		visit(year + tick)
	}
}

func TestTheOverlayLightsFewPixels(t *testing.T) {
	const wantFalling = 32
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		mostLit, mostFalling := 0, 0
		longRun(func(tick uint64) {
			mostLit = max(mostLit, litPixels(onBlack(day, tick, 30)))
			var falling frame.Frame
			occasion.DrawFalling(&falling, day, tick)
			mostFalling = max(mostFalling, litPixels(&falling))
		})
		if mostLit >= 120 || mostFalling > wantFalling {
			t.Errorf("up to %d pixels are lit, %d of them falling, want under 120 and at most %d", mostLit,
				mostFalling, wantFalling)
		}
		t.Logf("up to %d pixels lit, %d of them falling", mostLit, mostFalling)
	})
}

func TestWhatFallsComesDownEverywhere(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		var seen [frame.Height][frame.Width]bool
		for tick := range uint64(60 * 60 * 30) {
			var falling frame.Frame
			occasion.DrawFalling(&falling, day, tick)
			for y := range frame.Height {
				for x := range frame.Width {
					seen[y][x] = seen[y][x] || falling.At(x, y) != black
				}
			}
		}
		for y := range frame.Height {
			for x := range frame.Width {
				if !seen[y][x] {
					t.Errorf("nothing passed (%d,%d) in an hour", x, y)
				}
			}
		}
	})
}

func TestWhatFallsMovesDownSmoothly(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		// A piece of confetti turns as well, which shows its other pixel
		reach := map[occasion.Occasion]int{occasion.Christmas: 1, occasion.Birthday: 2}[day]
		var before, now frame.Frame
		occasion.DrawFalling(&before, day, 0)
		changes := 0
		for tick := uint64(1); tick < 1800; tick++ {
			now.Clear()
			occasion.DrawFalling(&now, day, tick)
			if !now.Equal(&before) {
				changes++
			}
			for y := reach; y < frame.Height; y++ {
				for x := range frame.Width {
					if now.At(x, y) != black && !isLitNear(&before, x, y, reach) {
						t.Fatalf("at tick %d a piece appears out of nowhere at (%d,%d)", tick, x, y)
					}
				}
			}
			before = now
		}
		if changes < 900 {
			t.Errorf("the picture changed in %d of 1800 frames, want it to keep moving", changes)
		}
	})
}

// isLitNear reports whether a piece was within reach of a place, and not below it.
func isLitNear(picture *frame.Frame, x, y, reach int) bool {
	for fromY := y - reach; fromY <= y+reach-1; fromY++ {
		for fromX := x - reach; fromX <= x+reach; fromX++ {
			if picture.At(fromX, fromY) != black {
				return true
			}
		}
	}
	return false
}

func TestNoLightFlashesAndTheyNeverChangeTogether(t *testing.T) {
	forEachOccasion(t, func(t *testing.T, day occasion.Occasion) {
		var before, now frame.Frame
		occasion.DrawGarlands(&before, day, 0)
		all := litPixels(&before)
		var lastChange [frame.Height][frame.Width]uint64
		for tick := uint64(1); tick < 60*30; tick++ {
			now.Clear()
			occasion.DrawGarlands(&now, day, tick)
			changed := 0
			for y := range frame.Height {
				for x := range frame.Width {
					if now.At(x, y) == before.At(x, y) {
						continue
					}
					changed++
					if last := lastChange[y][x]; last > 0 && tick-last < 15 {
						t.Fatalf("(%d,%d) changes at ticks %d and %d", x, y, last, tick)
					}
					lastChange[y][x] = tick
				}
			}
			if changed*10 > all {
				t.Fatalf("at tick %d %d of %d pixels change at once", tick, changed, all)
			}
			before = now
		}
	})
}

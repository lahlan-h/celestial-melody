package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

func markAt(mark Mark, tick uint64) *frame.Frame {
	picture := &frame.Frame{}
	picture.Fill(white)
	DrawMark(picture, mark, tick, testTicksPerSecond)
	return picture
}

func TestMarksTouchOnlyTheTopRightCorner(t *testing.T) {
	for mark := MarkNone; mark <= MarkUpdateFailed; mark++ {
		picture := markAt(mark, 0)
		for y := range frame.Height {
			for x := range frame.Width {
				inCorner := x >= frame.Width-3 && y < 3
				painted := picture.At(x, y) != white
				if painted != (inCorner && mark != MarkNone) {
					t.Fatalf("mark %d: pixel (%d,%d) painted = %v", mark, x, y, painted)
				}
			}
		}
	}
}

func TestSteadyMarksHoldAndTheWifiMarkBlinksTwiceASecondHalfOnHalfOff(t *testing.T) {
	cases := []struct {
		name  string
		mark  Mark
		color func(tick uint64) frame.Color
	}{
		{"updated", MarkUpdated, func(uint64) frame.Color { return frame.Color{G: 0xdc, B: 0x5a} }},
		{"update failed", MarkUpdateFailed, func(uint64) frame.Color { return frame.Color{R: 0xff} }},
		{"wifi details wrong", MarkWifiDetailsWrong, func(tick uint64) frame.Color {
			if tick/15%2 == 1 {
				return frame.Color{}
			}
			return frame.Color{R: 0xff}
		}},
	}
	for _, test := range cases {
		for tick := range uint64(90) {
			if got, want := markAt(test.mark, tick).At(frame.Width-1, 0), test.color(tick); got != want {
				t.Fatalf("%s at tick %d is %v, want %v", test.name, tick, got, want)
			}
		}
	}
}

func TestTheUpdatingMarkCirclesClockwiseOnceASecond(t *testing.T) {
	headAt := func(tick uint64) (x, y int) {
		picture := markAt(MarkUpdating, tick)
		for y := range 3 {
			for x := range 3 {
				if picture.At(frame.Width-3+x, y) == updatingColor {
					return x, y
				}
			}
		}
		t.Fatalf("tick %d has no head", tick)
		return 0, 0
	}

	var path [][2]int
	for tick := range uint64(testTicksPerSecond) {
		x, y := headAt(tick)
		if len(path) == 0 || path[len(path)-1] != [2]int{x, y} {
			path = append(path, [2]int{x, y})
		}
	}
	want := [][2]int{{0, 0}, {1, 0}, {2, 0}, {2, 1}, {2, 2}, {1, 2}, {0, 2}, {0, 1}}
	if len(path) != len(want) {
		t.Fatalf("the head went %v, want %v", path, want)
	}
	for step := range want {
		if path[step] != want[step] {
			t.Fatalf("the head went %v, want %v", path, want)
		}
	}
	if x, y := headAt(testTicksPerSecond); x != 0 || y != 0 {
		t.Fatalf("after a second the head is at (%d,%d), want where it began", x, y)
	}
}

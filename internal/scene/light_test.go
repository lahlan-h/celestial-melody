package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

func TestLightIsAddedAndNeverRunsOver(t *testing.T) {
	c := frame.Color{R: 200, G: 100, B: 8}
	var picture frame.Frame
	glow(&picture, 3, 3, c, 128)
	if got := picture.At(3, 3); got != (frame.Color{R: 100, G: 50, B: 4}) {
		t.Errorf("half the light is %v", got)
	}
	glow(&picture, 3, 3, c, 512)
	if got := picture.At(3, 3); got != (frame.Color{R: 255, G: 250, B: 20}) {
		t.Errorf("two and a half times the light is %v", got)
	}

	picture.Clear()
	glow(&picture, 3, 3, c, faintest-1)
	for _, outside := range [][2]int{{-1, 0}, {0, -1}, {frame.Width, 0}, {0, frame.Height}} {
		glow(&picture, outside[0], outside[1], c, 256)
		lay(&picture, outside[0], outside[1], c, 256)
		glowAt(&picture, float32(outside[0]), float32(outside[1]), c, 256)
	}
	if !picture.IsBlack() {
		t.Error("light too faint to show, or off the panel, was drawn")
	}
}

func TestLightBetweenLEDsIsSharedAmongThem(t *testing.T) {
	var picture frame.Frame
	glowAt(&picture, 10.25, 20, frame.Color{R: 200}, 256)
	if near, far := picture.At(10, 20).R, picture.At(11, 20).R; near != 150 || far != 50 {
		t.Errorf("a quarter of the way the LEDs are at %d and %d, want 150 and 50", near, far)
	}
}

func TestAColourIsLaidOverAnotherByItsShare(t *testing.T) {
	under, over := frame.Color{R: 200, B: 40}, frame.Color{G: 100, B: 40}
	for cover, want := range map[int]frame.Color{0: under, 128: {R: 100, G: 50, B: 40}, 256: over} {
		var picture frame.Frame
		picture.Fill(under)
		if lay(&picture, 5, 5, over, cover); picture.At(5, 5) != want {
			t.Errorf("a cover of %d gives %v, want %v", cover, picture.At(5, 5), want)
		}
	}
	if from, to := mixed(under, over, 0), mixed(under, over, 1); from != under || to != over {
		t.Errorf("a mixture ends at %v and %v", from, to)
	}
}

func TestWhatSwellsBeginsAndEndsAtRest(t *testing.T) {
	const period, rise, whole = 180, 10, 90
	if low, high := breath(period*7, period), breath(period*7+period/2, period); low != 0 || high != 1 {
		t.Errorf("a breath goes from %v to %v", low, high)
	}
	if peak, end := surge(rise, rise, whole), surge(whole, rise, whole); peak != 1 || end != 0 {
		t.Errorf("a surge peaks at %v and ends at %v", peak, end)
	}
}

func TestAFlareHasFourPoints(t *testing.T) {
	var picture frame.Frame
	flare(&picture, 32, 32, 12, frame.Color{R: 200, G: 200, B: 200}, 256)
	for _, way := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if picture.At(32+6*way[0], 32+6*way[1]) == (frame.Color{}) {
			t.Errorf("there is no point towards %v", way)
		}
	}
	if picture.At(36, 36) != (frame.Color{}) {
		t.Error("the diagonals are points as well")
	}
}

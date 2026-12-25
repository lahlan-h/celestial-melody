package scene

import (
	"math"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// Dates of new and full moons are from published tables of eclipses, when they are exact by nature.
func TestTheMoonIsTheRealMoon(t *testing.T) {
	for _, known := range []struct {
		moment time.Time
		want   float64
	}{
		{time.Date(2025, 9, 7, 18, 12, 0, 0, time.UTC), 180},
		{time.Date(2026, 3, 3, 11, 34, 0, 0, time.UTC), 180},
		{time.Date(2026, 8, 12, 17, 46, 0, 0, time.UTC), 0},
		{time.Date(2027, 8, 2, 10, 7, 0, 0, time.UTC), 0},
		{time.Date(2028, 7, 22, 2, 56, 0, 0, time.UTC), 0},
	} {
		if off := math.Abs(math.Remainder(moonElongation(known.moment)-known.want, 360)); off > 1.5 {
			t.Errorf("%s: %.2f degrees out", known.moment, off)
		}
	}
}

// moonsOf shows sixteen moons from new to new, in reading order.
func moonsOf(southern bool) *frame.Frame {
	picture := &frame.Frame{}
	for phase := range 16 {
		drawMoon(picture, 3+phase%4*16, 3+phase/4*16, float64(phase)*22.5, southern)
	}
	return picture
}

func TestThePhasesAreTheirGoldenPictures(t *testing.T) {
	frametest.Golden(t, "moon-south", moonsOf(true))
	frametest.Golden(t, "moon-north", moonsOf(false))
}

func TestTheGrowingMoonIsLitOnTheLeftInTheSouthAndOnTheRightInTheNorth(t *testing.T) {
	for _, known := range []struct {
		elongation        float64
		southern, leftLit bool
	}{{90, true, true}, {90, false, false}, {270, true, false}, {270, false, true}} {
		var picture frame.Frame
		drawMoon(&picture, 0, 0, known.elongation, known.southern)
		left, right := picture.At(1, 4) != moonShadow, picture.At(7, 4) != moonShadow
		if left != known.leftLit || right == known.leftLit {
			t.Errorf("at %v degrees, southern %v, the left is lit: %v, the right: %v", known.elongation, known.southern, left, right)
		}
	}
}

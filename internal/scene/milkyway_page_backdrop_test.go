package scene

import (
	"math"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// A star that flashed beside a planet would be taken for another one.
func TestAStarBehindThePlanetsFlashesOftenAndNeverBesideAPlanet(t *testing.T) {
	scene := newMilkyWayPageBackdrop().(*milkyWayPageBackdrop)
	var picture frame.Frame
	found, stretches := 0, 0
	for tick := range uint64(milkyWayRunTicks) {
		scene.Draw(&picture, milkyWayRunAt(tick))
		since := int(tick%milkyWayPageBackdropFlashEvery) - scene.flash.begins
		if since == 0 {
			stretches++
			if scene.flash.isFound {
				found++
			}
		}
		if !scene.flash.isFound || since < 0 || since >= milkyWayPageBackdropFlashSteps {
			continue
		}
		x, y := scene.flash.at(milkyWayPageBackdropTurnedAt(tick))
		for planet, angle := range scene.system.standing.angles {
			left, top := planetCorner(planet, angle)
			picture := planetLooks[planet].picture
			across := beyond(int(math.Round(float64(x))), left, picture.width)
			down := beyond(int(math.Round(float64(y))), top, picture.height)
			if max(across, down) < 2 {
				t.Fatalf("tick %d: a star flashes at (%.0f, %.0f), beside planet %d", tick, x, y, planet)
			}
		}
	}
	if found*10 < stretches*9 {
		t.Errorf("a star flashed in %d of %d stretches, want nearly all", found, stretches)
	}
}

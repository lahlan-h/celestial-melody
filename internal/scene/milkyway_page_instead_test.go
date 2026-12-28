package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// Every star that flashes is seen to: it stands out from the arm it is in, and comes and goes without popping.
func TestMilkyWayPageInsteadFlashesRiseAndFade(t *testing.T) {
	const steepest, plainlySeen = 90, 90
	photograph := milkyWayPageInsteadPhotographed()
	for index := range photograph.flashes {
		before, highest := 0, 0
		for since := range milkyWayPageInsteadFlashEverySteps {
			var picture frame.Frame
			photograph.drawFlash(&picture, uint64(index*milkyWayPageInsteadFlashEverySteps+since))
			brightest := 0
			for _, level := range picture.Pix {
				brightest = max(brightest, int(level))
			}
			if change := max(brightest-before, before-brightest); change > steepest {
				t.Errorf("flash %d changes by %d levels in a step, want at most %d", index, change, steepest)
			}
			before, highest = brightest, max(highest, brightest)
		}
		if before != 0 {
			t.Errorf("flash %d is still at level %d when its five seconds end", index, before)
		}

		flash := &photograph.flashes[index]
		brightestAt := uint64(index*milkyWayPageInsteadFlashEverySteps + flash.begins + milkyWayPageInsteadFlashRiseSteps)
		var galaxy, flashing frame.Frame
		photograph.galaxy.draw(&galaxy, int(brightestAt%milkyWayObservatoryLoopSteps))
		flashing = galaxy
		photograph.drawFlash(&flashing, brightestAt)
		greatest := 0
		for at := range galaxy.Pix {
			greatest = max(greatest, int(flashing.Pix[at])-int(galaxy.Pix[at]))
		}
		if highest < 250 || greatest < plainlySeen {
			t.Errorf("flash %d reaches level %d, %d over the galaxy round it", index, highest, greatest)
		}
	}
}

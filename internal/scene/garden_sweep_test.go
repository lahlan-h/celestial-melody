package scene

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// The moon is drawn anew about once an hour, and the night it is full or new is to be no different from the others.
func TestTheGardensMoonTurnsWithoutAJump(t *testing.T) {
	onShow, in := newGarden(), gardenInputs(0, 0, 24)
	in.Now = time.Date(2027, time.January, 1, 0, 0, 0, 0, melbourne)
	var before, now frame.Frame
	onShow.Draw(&before, &in)
	for range 30 * 24 * 60 {
		in.Now = in.Now.Add(time.Minute)
		onShow.Draw(&now, &in)
		if steepest := steepestChange(&before, &now); steepest > steepestInGarden {
			t.Errorf("on %s a colour of an LED changes by %d in one frame, want at most %d",
				in.Now.Format("2 January 15:04"), steepest, steepestInGarden)
		}
		before = now
	}
}

// After a power cut the garden is on show before the time has come from the network.
func TestTheGardensMoonComesUpWithoutAJumpOnceTheClockIsSet(t *testing.T) {
	onShow, in := newGarden(), gardenInputs(6, 1, 24)
	in.ClockSynced = false
	var before, now frame.Frame
	onShow.Draw(&before, &in)
	in.Tick, in.ClockSynced = 1, true
	onShow.Draw(&now, &in)
	if steepest := steepestChange(&before, &now); steepest > steepestInGarden {
		t.Errorf("a colour of an LED changes by %d in one frame, want at most %d", steepest, steepestInGarden)
	}
}

package app

import (
	"net/http"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
)

// dimEvenings has the photos at 20% in the evening and across midnight, and then nothing until seven.
const dimEvenings = `{"brightness":70,"schedule":{"enabled":true,"entries":[
	{"from":"18:00","to":"01:00","show":"photos","brightness":20},
	{"from":"00:00","to":"07:00","show":"off","brightness":5}]}}`

// dimAllDay asks for 20% at any time of day.
const dimAllDay = `{"schedule":{"enabled":true,"entries":[
	{"from":"00:00","to":"12:00","show":"weather","brightness":20},
	{"from":"12:00","to":"00:00","show":"weather","brightness":20}]}}`

// dimmedApp is an idle app whose clock is set, after these changes.
func dimmedApp(t *testing.T, changes ...string) *App {
	t.Helper()
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory, changes...)
	a.display.clockSynced.Store(true)
	return a
}

func (a *App) expectBrightness(t *testing.T, when string, now time.Time, want int) {
	t.Helper()
	if got := a.display.brightness(now); got != want {
		t.Errorf("%s: the brightness is %d, want %d", when, got, want)
	}
}

func TestAnEntryOfTheScheduleHasItsOwnBrightness(t *testing.T) {
	a := dimmedApp(t, dimEvenings)
	a.expectBrightness(t, "before the entry", june(1, 17, 59, 59), 70)
	a.expectBrightness(t, "from its first second", june(1, 18, 0, 0), 20)
	a.expectBrightness(t, "after midnight, where the first entry wins", june(2, 0, 59, 59), 20)
	a.expectBrightness(t, "in an entry that shows nothing", june(2, 1, 0, 0), 70)
	a.expectBrightness(t, "after them all", june(2, 7, 0, 0), 70)

	a.display.clockSynced.Store(false)
	a.expectBrightness(t, "while the clock is not set", june(1, 20, 0, 0), 70)
	a.display.clockSynced.Store(true)
	a.choose(t, `{"schedule":{"enabled":false}}`)
	a.expectBrightness(t, "with the schedule switched off", june(1, 20, 0, 0), 70)
}

func TestAnOffThatIsBeatenByHandLeavesTheBrightnessToTheEntryBelow(t *testing.T) {
	a := dimmedApp(t, `{"brightness":70,"schedule":{"enabled":true,"entries":[
		{"from":"22:00","to":"07:00","show":"off","brightness":5},
		{"from":"18:00","to":"23:00","show":"photos","brightness":20}]}}`)
	a.expectBrightness(t, "while it is off", june(1, 22, 30, 0), 70)
	a.choose(t, `{"power":"on"}`)
	a.expectBrightness(t, "switched on by hand", june(1, 22, 30, 0), 20)
}

func TestABrightnessSetByHandHoldsUntilTheSchedulesNextChange(t *testing.T) {
	a := dimmedApp(t, dimEvenings, `{"brightness":45}`)
	a.followSchedule(june(1, 20, 0, 0))
	a.expectBrightness(t, "set by hand", june(1, 20, 0, 0), 45)
	a.choose(t, `{"photos":{"order":"shuffled"}}`)
	a.choose(t, `{"power":"off"}`)
	a.choose(t, `{"power":"on"}`)
	a.followSchedule(june(1, 23, 59, 59))
	a.expectBrightness(t, "after other changes", june(1, 23, 59, 59), 45)
	// The entry that begins here is covered by the first one, and is a change of the schedule all the same
	a.followSchedule(june(2, 0, 0, 0))
	a.expectBrightness(t, "after the schedule's next change", june(2, 0, 0, 0), 20)
	a.expectBrightness(t, "outside the entries", june(2, 12, 0, 0), 45)
}

func TestTheSameBrightnessSetAgainByHandBeatsTheSchedule(t *testing.T) {
	a := dimmedApp(t, dimEvenings, `{"brightness":70}`)
	a.expectBrightness(t, "set to what it is outside the entry", june(1, 20, 0, 0), 70)
}

func TestANewScheduleEndsABrightnessSetByHand(t *testing.T) {
	a := dimmedApp(t, dimEvenings, `{"brightness":45}`)
	a.choose(t, `{"schedule":{"entries":[{"from":"18:00","to":"01:00","show":"photos","brightness":10}]}}`)
	a.expectBrightness(t, "with a new schedule", june(1, 20, 0, 0), 10)
	a.choose(t, `{"brightness":45}`)
	a.choose(t, `{"brightness":50,"schedule":{"enabled":true}}`)
	a.expectBrightness(t, "with both in one change", june(1, 20, 0, 0), 10)
}

func TestALayoutChosenByHandKeepsTheBrightnessOfTheEntryUntilThatIsSetByHandToo(t *testing.T) {
	a := dimmedApp(t, dimEvenings)
	expectShown := func(when string, now time.Time, want string) {
		t.Helper()
		if got := a.shownAt(now); got != want {
			t.Errorf("%s: %s shows, want %s", when, got, want)
		}
	}
	evening, change := june(1, 20, 0, 0), june(2, 0, 0, 0)
	a.show(t, "weather")
	a.followSchedule(evening)
	expectShown("chosen by hand", evening, "weather")
	a.expectBrightness(t, "with a layout chosen by hand", evening, 20)

	a.choose(t, `{"brightness":45}`)
	expectShown("with the brightness set by hand too", evening, "weather")
	a.expectBrightness(t, "set by hand too", evening, 45)

	a.followSchedule(change)
	expectShown("after the schedule's next change", change, "photos")
	a.expectBrightness(t, "after the schedule's next change", change, 20)
}

func TestALayoutChosenByHandDuringAnOffShowsAtTheDisplaysOwnBrightness(t *testing.T) {
	a := dimmedApp(t, dimEvenings)
	a.show(t, "weather")
	a.expectBrightness(t, "with nothing else to follow", june(1, 3, 0, 0), 70)
}

func TestABrightnessSetByHandDoesNotEndWhatElseWasDoneByHand(t *testing.T) {
	a := dimmedApp(t, "{"+offEveryNight+"}")
	a.show(t, "weather")
	a.followSchedule(june(1, 23, 0, 0))
	a.choose(t, `{"brightness":45}`)
	if got := a.shownAt(june(1, 23, 0, 0)); got != "weather" {
		t.Errorf("%s shows, want the layout that was chosen by hand", got)
	}
}

func TestTheHeatLimitsTheBrightnessOfAnEntryToo(t *testing.T) {
	a := dimmedApp(t, dimAllDay)
	a.display.isTrialJudged.Store(true)
	for limit, want := range map[int]uint8{100: 20, 50: 20, 8: 8} {
		a.display.governed.Store(&thermal.Output{BrightnessCapPercent: limit, Stage: thermal.StageDimming})
		var picture frame.Frame
		if brightness, off := a.display.render(&picture); off || brightness != want {
			t.Errorf("limited to %d%%: render gave brightness %d, off %t; want %d, on", limit, brightness, off, want)
		}
	}
}

func TestTheStatusTellsTheBrightnessInForce(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	told := func() any { return r.status()["display"].(map[string]any)["brightness"] }
	r.set(dimAllDay)
	r.shows("weather", "schedule")
	if got := told(); got != 20.0 {
		t.Errorf("in an entry the status tells %v, want 20", got)
	}
	code, display := r.post("/api/display", `{"brightness":45}`)
	if code != http.StatusOK || display["brightness"] != 45.0 {
		t.Errorf("setting it by hand answered %d %v", code, display)
	}
	if got := told(); got != 45.0 {
		t.Errorf("set by hand the status tells %v, want 45", got)
	}
}

package director

import (
	"slices"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// What the display can be showing. The first six are the layouts the owner chooses from; the names are
// the ones the settings and the API use.
const (
	Planets    = "planets"
	Weather    = "weather"
	Forest     = "forest"
	Garden     = "garden"
	Photos     = "photos"
	NowPlaying = "now-playing"

	Off     = "off"
	Setup   = "setup"
	Test    = "test"
	Special = "special"
)

// Why the display is showing it. Test, Setup and Special are reasons too.
const (
	BecauseChosen   = "chosen"
	BecauseSchedule = "schedule"
	BecauseMusic    = "music"
	BecauseNoPhotos = "no-photos"
	// BecauseForecast is for the weather of a coming hour or day, while somebody looks through the forecast.
	BecauseForecast = "forecast"
	// BecausePower is for a display that was switched off by hand.
	BecausePower = "power"
)

// Plan is what the owner chose, as the display follows it.
type Plan struct {
	// TestPattern is the scene that overrides everything, empty for none.
	TestPattern string
	// SwitchedOff keeps the panel dark, whatever is chosen, scheduled or playing.
	SwitchedOff bool
	// StaysLit puts SwitchedOff off until later: the panel has to be lit for now.
	StaysLit bool
	// Layout is Planets, Weather, Forest, Garden, Photos or NowPlaying.
	Layout string

	PhotoOverlay scene.Overlay
	// PhotoInterval is how long each photo is shown.
	PhotoInterval time.Duration
	Shuffled      bool
	// PhotoTransition is "crossfade", "fade" or "cut".
	PhotoTransition string
	// InfoEvery is after how many photos the other screens come between them, or 0 for never.
	InfoEvery int

	MusicTakesOver bool
	// Schedule is empty when the schedule is switched off. The first entry that matches wins.
	Schedule []ScheduleEntry

	TwentyFourHour bool
	Fahrenheit     bool
	Planets        scene.PlanetsLook
	Forest         scene.ForestLook
	Garden         scene.GardenLook
	// Southern is whether the place lies south of the equator.
	Southern bool
	// Occasions are the days on which every layout is dressed up.
	Occasions occasion.Kept
}

// ScheduleEntry shows something else for a part of every day: from From until just before To. When To is
// not after From the entry crosses midnight, and when they are equal it lasts the whole day.
type ScheduleEntry struct {
	// From and To are minutes after midnight, 0 to 1439.
	From, To int
	// Show is a layout, or Off, or empty for an entry that leaves the layout to the chosen one.
	Show string
	// Brightness is in percent, or 0 for the one that the display has without a schedule.
	Brightness int
}

func (entry ScheduleEntry) covers(minute int) bool {
	if entry.From < entry.To {
		return entry.From <= minute && minute < entry.To
	}
	return minute >= entry.From || minute < entry.To
}

// entryAt returns the entry in force at that time of day, or one that asks for nothing outside every entry.
func (plan *Plan) entryAt(now time.Time) ScheduleEntry {
	minute := now.Hour()*60 + now.Minute()
	for _, entry := range plan.Schedule {
		if entry.covers(minute) {
			return entry
		}
	}
	return ScheduleEntry{}
}

// Scheduled returns what the schedule asks for at that time of day, or "" outside every entry.
func (plan *Plan) Scheduled(now time.Time) string { return plan.entryAt(now).Show }

// LayoutAt returns what the schedule shows at that time of day, and the chosen layout outside every entry.
func (plan *Plan) LayoutAt(now time.Time) string {
	if scheduled := plan.Scheduled(now); scheduled != "" {
		return scheduled
	}
	return plan.Layout
}

func isLayout(name string) bool {
	return name == Planets || name == Weather || name == Forest || name == Garden || name == Photos || name == NowPlaying
}

// understood returns the plan without what this version cannot show. Settings written by a newer version
// can name such things after a rollback, and the display must still show something.
func (plan Plan) understood(newScene func(name string) (scene.Scene, error)) Plan {
	if plan.TestPattern != "" {
		if _, err := newScene(plan.TestPattern); err != nil {
			plan.TestPattern = ""
		}
	}
	if !isLayout(plan.Layout) {
		plan.Layout = Planets
	}
	// The clone also keeps the caller from changing a plan that is in use
	plan.Schedule = slices.DeleteFunc(slices.Clone(plan.Schedule), func(entry ScheduleEntry) bool {
		return entry.Show != "" && entry.Show != Off && !isLayout(entry.Show)
	})
	return plan
}

// fill gives a scene what the owner chose about the pictures.
func (plan *Plan) fill(in *scene.Inputs) {
	in.TwentyFourHour = plan.TwentyFourHour
	in.Fahrenheit = plan.Fahrenheit
	in.PhotoOverlay = plan.PhotoOverlay
	in.Planets = plan.Planets
	in.Forest = plan.Forest
	in.Garden = plan.Garden
	in.Southern = plan.Southern
}

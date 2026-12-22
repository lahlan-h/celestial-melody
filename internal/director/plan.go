package director

import (
	"slices"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// What the display can be showing. The first four are the layouts the owner chooses from; the names are
// the ones the settings and the API use.
const (
	Photos       = "photos"
	PhotosInfo   = "photos-info"
	ClockWeather = "clock-weather"
	NowPlaying   = "now-playing"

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
	// Layout is Photos, PhotosInfo, ClockWeather or NowPlaying.
	Layout string

	PhotoOverlay scene.Overlay
	// PhotoInterval is how long each photo is shown.
	PhotoInterval time.Duration
	Shuffled      bool
	// PhotoTransition is "crossfade", "fade" or "cut".
	PhotoTransition string
	// InfoEvery is how many photos PhotosInfo shows between two rounds of info cards.
	InfoEvery int

	MusicTakesOver bool
	// Schedule is empty when the schedule is switched off. The first entry that matches wins.
	Schedule []ScheduleEntry

	TwentyFourHour bool
	Fahrenheit     bool
}

// ScheduleEntry shows something else for a part of every day: from From until just before To. When To is
// not after From the entry crosses midnight, and when they are equal it lasts the whole day.
type ScheduleEntry struct {
	// From and To are minutes after midnight, 0 to 1439.
	From, To int
	// Show is a layout, or Off.
	Show string
}

func (entry ScheduleEntry) covers(minute int) bool {
	if entry.From < entry.To {
		return entry.From <= minute && minute < entry.To
	}
	return minute >= entry.From || minute < entry.To
}

// Scheduled returns what the schedule asks for at that time of day, or "" outside every entry.
func (plan *Plan) Scheduled(now time.Time) string {
	minute := now.Hour()*60 + now.Minute()
	for _, entry := range plan.Schedule {
		if entry.covers(minute) {
			return entry.Show
		}
	}
	return ""
}

func isLayout(name string) bool {
	return name == Photos || name == PhotosInfo || name == ClockWeather || name == NowPlaying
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
		plan.Layout = ClockWeather
	}
	// The clone also keeps the caller from changing a plan that is in use
	plan.Schedule = slices.DeleteFunc(slices.Clone(plan.Schedule), func(entry ScheduleEntry) bool {
		return entry.Show != Off && !isLayout(entry.Show)
	})
	return plan
}

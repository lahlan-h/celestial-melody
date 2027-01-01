package app

import (
	"context"
	"slices"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/qr"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
	"github.com/lahlan-h/celestial-melody/internal/updater"
	"github.com/lahlan-h/celestial-melody/internal/weather"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	housekeepingInterval = time.Second

	// How long the display waits for the updater's first word before it takes it that no release is on trial
	updaterPatience = 15 * time.Second
)

var overlays = map[string]scene.Overlay{
	"none": scene.OverlayNone, "clock": scene.OverlayClock, "clock-weather": scene.OverlayClockWeather,
}

// keepHouse does once a second what the render loop must not do itself: read files, take locks and
// allocate. What it finds reaches the render loop through the director and through atomic values.
func (a *App) keepHouse(ctx context.Context) {
	ticker := time.NewTicker(housekeepingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-a.library.PlaylistChanged():
			a.director.SetPlaylist(a.library.Playlist())
		case <-ticker.C:
			a.tidy()
		}
	}
}

// tidy is one round of housekeeping. The thermal governor counts on one a second.
func (a *App) tidy() {
	a.observeTemperature()
	a.display.clockSynced.Store(a.isClockSet())

	network := a.setup.Status()
	a.director.HoldStartup(network.Starting)
	a.showNotice(network.Notice)
	if underWay := a.setup.IsUnderWay(); underWay != a.wasUnderWay {
		a.wasUnderWay = underWay
		a.applySettings()
	}

	report := a.updaterSeen.Load()
	a.judgeTrial(report)
	if mark, lasting, isNew := a.marks.next(network.DetailsWrong, report, time.Now()); isNew {
		a.director.ShowMark(mark, lasting)
	}

	a.director.SetTrack(a.spotify.Track())
	a.director.SetWeather(a.panelWeather())
	a.handOverBooks()
	if a.display.clockSynced.Load() {
		now := a.display.now()
		a.followSchedule(now)
		a.offerSpecial(now)
	}
}

// observeTemperature gives the thermal governor its reading and hands the result to the render loop.
func (a *App) observeTemperature() {
	var governed thermal.Output
	if reading := a.source.Temperature(); reading.Available {
		governed = a.governor.Observe(reading.Value)
	} else {
		governed = a.governor.ObserveFailure()
	}

	previous := a.display.governed.Swap(&governed)
	if previous.Stage != governed.Stage {
		a.config.Log.Printf("thermal stage is now %s (brightness cap %d%%, panel off: %t)",
			governed.Stage, governed.BrightnessCapPercent, governed.PanelOff)
	}
}

// showNotice puts what somebody needs to set the display up on it, or takes the last such picture off.
func (a *App) showNotice(wanted wifi.Notice) {
	if wanted == a.shownNotice {
		return
	}
	a.shownNotice = wanted
	if picture := a.noticePicture(wanted); picture != nil {
		a.director.SetNotice(&director.Notice{Picture: picture, LightsOffDisplay: wanted.LightsOffDisplay})
	} else {
		a.director.SetNotice(nil)
	}
}

func (a *App) noticePicture(wanted wifi.Notice) *frame.Frame {
	switch {
	case wanted.Password != "":
		return scene.HotspotPassword(wanted.HotspotName, wanted.Password, wanted.PageAddress)
	case wanted.QRText != "":
		picture, err := qr.Frame(wanted.QRText)
		if err != nil {
			// Without the text, which can hold the hotspot's password
			a.config.Log.Printf("a QR code cannot be shown: %v", err)
		}
		return picture
	case wanted.Message != "":
		return scene.Message(wanted.Message)
	}
	return nil
}

// isForecastDated is false while nobody can tell the age of the forecast: it is from the card, and the clock is not set.
func (a *App) isForecastDated() bool { return a.display.clockSynced.Load() || a.weather.HasFetched() }

func (a *App) panelWeather() *scene.Weather {
	if !a.isForecastDated() {
		return nil
	}
	return a.weather.Panel()
}

// judgeTrial keeps up with whether this release is on trial.
func (a *App) judgeTrial(report *updater.Status) {
	onTrial := time.Since(a.started) < updaterPatience
	if report != nil {
		onTrial = report.Phase == updater.PhaseConfirming
	}

	a.planning.Lock()
	hasChanged := onTrial != a.onTrial
	a.onTrial = onTrial
	a.planning.Unlock()
	if hasChanged {
		a.applySettings()
	}
	if report != nil || !onTrial {
		a.display.isTrialJudged.Store(true)
	}
}

// applySettings makes the display and the weather follow the settings as they are now. The next frame
// already does.
func (a *App) applySettings() {
	a.planning.Lock()
	defer a.planning.Unlock()

	chosen := a.settings.Current()
	zone := time.Local
	if place := chosen.Weather.Place; place != nil {
		wanted := weather.Place(*place)
		a.weather.SetPlace(&wanted)
		// The settings take no place whose zone cannot be loaded
		if loaded, err := time.LoadLocation(place.Timezone); err == nil {
			zone = loaded
		}
	} else {
		a.weather.SetPlace(nil)
	}
	a.display.zone.Store(zone)
	plan := a.planOf(chosen)
	if a.setup.IsUnderWay() {
		// It would hide the code without which no phone gets in to end it
		plan.TestPattern = ""
	}
	// Whichever screen is chosen: the forest can come up from the schedule, or be chosen, at any time, and the
	// solar-system clock comes up between photos and wherever nothing else can be shown
	scene.PrepareForest(plan.Forest.Background)
	if plan.Planets.Galaxy {
		scene.PrepareGalaxy()
	}
	a.director.SetPlan(plan)
}

// planOf puts the settings in the director's terms.
//
// While a release is on trial neither the owner nor the schedule can switch the panel off. The updater keeps
// a release only after a minute in which the panel is lit and shows its frames in time, and a panel that is
// off proves neither: a good release installed late in the evening would be thrown away. So the display stays
// lit for the minute or so of the trial, showing what it would otherwise, and goes dark when it is over.
func (a *App) planOf(chosen settings.Settings) director.Plan {
	corners := chosen.Planets.Corners
	for index, widget := range chosen.Planets.BookCorners {
		if widget != scene.WidgetNone {
			corners[index] = widget
		}
	}
	plan := director.Plan{
		SwitchedOff:     chosen.Power == "off",
		StaysLit:        a.onTrial,
		TestPattern:     chosen.TestPattern,
		Layout:          chosen.Layout,
		PhotoOverlay:    overlays[chosen.Photos.Overlay],
		PhotoInterval:   time.Duration(chosen.Photos.IntervalSeconds) * time.Second,
		Shuffled:        chosen.Photos.Order == "shuffled",
		PhotoTransition: chosen.Photos.Transition,
		InfoEvery:       chosen.Photos.InfoEvery,
		MusicTakesOver:  chosen.Music.TakesOver,
		TwentyFourHour:  chosen.Clock.TwentyFourHour,
		Fahrenheit:      chosen.Weather.Units == "fahrenheit",
		Planets: scene.PlanetsLook{
			Galaxy: chosen.Planets.View == "galaxy",
			Orbits: chosen.Planets.Orbits, Trails: chosen.Planets.Trails, Corners: corners,
			CountdownCorner: slices.Index(settings.CountdownCorners, chosen.Planets.ChristmasCountdown),
		},
		Forest: scene.ForestLook{
			Background: chosen.Forest.Background,
			Clock: scene.ForestClock{
				Shown: chosen.Forest.ClockShown, Position: chosen.Forest.ClockPosition, Size: chosen.Forest.ClockSize,
				Color: chosen.Forest.ClockColor, Seconds: chosen.Forest.ClockSeconds, Date: chosen.Forest.ClockDate,
			},
		},
		Garden:    scene.GardenLook{Clock: chosen.Garden.ClockShown, Count: chosen.Garden.CountShown},
		Southern:  chosen.Weather.Place != nil && chosen.Weather.Place.Latitude < 0,
		Occasions: occasionsOf(chosen.SpecialDays),
	}
	plan.Schedule = scheduleOf(chosen.Schedule)
	if a.onTrial || a.litByHand {
		plan.Schedule = slices.DeleteFunc(plan.Schedule, func(entry director.ScheduleEntry) bool {
			return entry.Show == director.Off
		})
	}
	for index := range plan.Schedule {
		// Each beats only its own part of the entries: a night that is dimmed stays dim under another layout
		if a.layoutByHand {
			plan.Schedule[index].Show = ""
		}
		if a.brightnessByHand {
			plan.Schedule[index].Brightness = 0
		}
	}
	return plan
}

// occasionsOf puts the days that are dressed up in the director's terms.
func occasionsOf(days settings.SpecialDays) occasion.Kept {
	kept := occasion.Kept{Christmas: days.ChristmasDecorations, BirthdayDecorations: days.BirthdayDecorations}
	if date := days.Birthday; date != nil {
		kept.Birthday = occasion.Day{Month: date.Month(), Day: date.Day()}
	}
	return kept
}

// scheduleOf puts the schedule in the director's terms. One that is switched off has no entries.
func scheduleOf(chosen settings.Schedule) []director.ScheduleEntry {
	if !chosen.Enabled {
		return nil
	}
	entries := make([]director.ScheduleEntry, len(chosen.Entries))
	for index, entry := range chosen.Entries {
		entries[index] = director.ScheduleEntry{
			From: minuteOfDay(entry.From), To: minuteOfDay(entry.To), Show: entry.Show, Brightness: entry.Brightness,
		}
		if entry.Show == director.Off {
			// What lights the panel all the same, such as a code for the setup, is none of the entry's business
			entries[index].Brightness = 0
		}
	}
	return entries
}

// minuteOfDay reads an HH:MM that the settings have already checked.
func minuteOfDay(clock string) int {
	parsed, err := time.Parse("15:04", clock)
	if err != nil {
		panic(err)
	}
	return parsed.Hour()*60 + parsed.Minute()
}

package app

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

// noteByHand follows what somebody did by hand in a change of the settings that has just been made: it holds
// until the schedule's next change. isLayoutShown is true when they asked for the change's layout to be shown now,
// and not only when the schedule leaves it to be. A new schedule is what the owner wants now, so it ends an earlier
// "on", an earlier layout and a brightness, also one in the same change, while an "off" goes on until that schedule's
// first change.
func (a *App) noteByHand(change []byte, isLayoutShown bool) {
	var made struct {
		Power      string          `json:"power"`
		Brightness *int            `json:"brightness"`
		Schedule   json.RawMessage `json:"schedule"`
	}
	// The settings have read the change already
	if json.Unmarshal(change, &made) != nil {
		return
	}
	a.planning.Lock()
	defer a.planning.Unlock()
	a.brightnessByHand = made.Schedule == nil && (made.Brightness != nil || a.brightnessByHand)
	if made.Power == "" && made.Schedule == nil {
		return
	}
	a.litByHand = made.Power == "on"
	// Switched off and on again, the display comes back with the layout it had
	a.layoutByHand = isLayoutShown || a.layoutByHand && made.Schedule == nil
	a.heldSince = time.Time{}
}

// followSchedule ends what was chosen by hand once a change of the schedule has passed since. Of a display that
// was switched off it also sees the changes that passed while the device was unplugged. Called once a second,
// once the clock has been set.
func (a *App) followSchedule(now time.Time) {
	a.planning.Lock()
	chosen := a.settings.Current()
	isOff := chosen.Power == "off"
	isHeld := isOff || a.litByHand || a.layoutByHand || a.brightnessByHand
	// A moment that is still to come was noted with a wrong clock
	isNew := isHeld && (a.heldSince.IsZero() || a.heldSince.After(now))
	if isNew {
		a.heldSince = now
	}
	isOver := isHeld && passesChange(chosen.Schedule, a.heldSince, now)
	if isOver {
		a.litByHand, a.layoutByHand, a.brightnessByHand, a.heldSince = false, false, false, time.Time{}
	}
	a.planning.Unlock()

	switch {
	case isOver:
		if err := a.settings.Patch([]byte(`{"power":"on"}`)); err != nil {
			a.config.Log.Printf("the schedule switched the display on, which could not be kept: %v", err)
		}
		a.applySettings()
	case isNew && isOff:
		noted := fmt.Appendf(nil, `{"switched_off_at":%q}`, now.UTC().Format(time.RFC3339))
		if err := a.settings.Patch(noted); err != nil {
			a.config.Log.Printf("when the display was switched off could not be kept: %v", err)
		}
	}
}

// passesChange reports whether an entry of the schedule begins or ends after one moment and no later than
// the other.
func passesChange(schedule settings.Schedule, since, now time.Time) bool {
	next, isComing := nextChange(schedule, since.In(now.Location()))
	return isComing && !next.After(now)
}

// nextChange returns the first moment after the given one at which an entry of the schedule begins or ends, in
// that moment's zone. It is false when there is no schedule to follow.
func nextChange(schedule settings.Schedule, after time.Time) (next time.Time, isComing bool) {
	if !schedule.Enabled {
		return time.Time{}, false
	}
	year, month, today := after.Date()
	for _, entry := range schedule.Entries {
		for _, change := range []string{entry.From, entry.To} {
			// Every change comes each day, so the next one is tomorrow at the latest
			for _, day := range []int{today, today + 1} {
				at := time.Date(year, month, day, 0, minuteOfDay(change), 0, 0, after.Location())
				if at.After(after) && (!isComing || at.Before(next)) {
					next, isComing = at, true
				}
			}
		}
	}
	return next, isComing
}

// outlook is what the schedule has to do with what is showing, as the status tells it.
type outlook struct {
	// Until is when the schedule next changes what is seen, and Then the layout that it shows from then on, or
	// "off". Both are nil when no such change is coming.
	Until *time.Time `json:"until"`
	Then  *string    `json:"then"`
	// ByHand is true while something chosen by hand is seen although the schedule asks for something else.
	ByHand bool `json:"by_hand"`
}

// outlookAt works out what the schedule has to do with what the display shows at that moment. isMusicOver is
// whether there is music that takes over from every layout. The clock has to be set.
func (a *App) outlookAt(now time.Time, isMusicOver bool) outlook {
	a.planning.Lock()
	chosen, onTrial := a.settings.Current(), a.onTrial
	current := a.planOf(chosen)
	a.planning.Unlock()
	if onTrial {
		// For this minute or so the display keeps to neither the schedule nor the switch
		return outlook{}
	}

	hasPhotos := len(a.library.Playlist()) > 0
	// Two layouts that look the same, because something else shows in their place, are no change
	seen := func(show string) string {
		switch {
		case show == director.Off:
			return director.Off
		case isMusicOver:
			return director.NowPlaying
		case show == director.Photos && !hasPhotos:
			return director.Planets
		}
		return show
	}

	showing := director.Off
	if !current.SwitchedOff {
		showing = seen(current.LayoutAt(now))
	}
	// The next change ends whatever was chosen by hand
	byItself := director.Plan{Layout: chosen.Layout, Schedule: scheduleOf(chosen.Schedule)}
	report := outlook{ByHand: byItself.Scheduled(now) != "" && seen(byItself.Scheduled(now)) != showing}

	at, isComing := nextChange(chosen.Schedule, now)
	// One day holds every change there is
	for end := now.AddDate(0, 0, 1); isComing && !at.After(end); at, isComing = nextChange(chosen.Schedule, at) {
		if then := seen(byItself.LayoutAt(at)); then != showing {
			report.Until, report.Then = &at, &then
			break
		}
	}
	return report
}

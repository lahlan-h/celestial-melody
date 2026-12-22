package app

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/settings"
)

// noteSwitching follows the on/off switch in a change of the settings that has just been made: what is switched
// by hand holds until the schedule's next change. A new schedule is what the owner wants now, so it ends an
// earlier "on", while an "off" goes on until that schedule's first change.
func (a *App) noteSwitching(change []byte) {
	var made struct {
		Power    string          `json:"power"`
		Schedule json.RawMessage `json:"schedule"`
	}
	// The settings have read the change already
	if json.Unmarshal(change, &made) != nil || made.Power == "" && made.Schedule == nil {
		return
	}
	a.planning.Lock()
	defer a.planning.Unlock()
	a.litByHand = made.Power == "on"
	a.heldSince = time.Time{}
}

// followSchedule ends what the on/off switch did once a change of the schedule has passed since, also while
// the device was unplugged. Called once a second, once the clock has been set.
func (a *App) followSchedule(now time.Time) {
	a.planning.Lock()
	chosen := a.settings.Current()
	isOff := chosen.Power == "off"
	isHeld := isOff || a.litByHand
	// A moment that is still to come was noted with a wrong clock
	isNew := isHeld && (a.heldSince.IsZero() || a.heldSince.After(now))
	if isNew {
		a.heldSince = now
	}
	isOver := isHeld && passesChange(chosen.Schedule, a.heldSince, now)
	if isOver {
		a.litByHand, a.heldSince = false, time.Time{}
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
	if !schedule.Enabled || len(schedule.Entries) == 0 {
		return false
	}
	// Every entry has its changes each day, so this ends on the second day at the latest
	year, month, day := since.In(now.Location()).Date()
	for ; ; day++ {
		if time.Date(year, month, day, 0, 0, 0, 0, now.Location()).After(now) {
			return false
		}
		for _, entry := range schedule.Entries {
			for _, change := range []string{entry.From, entry.To} {
				at := time.Date(year, month, day, 0, minuteOfDay(change), 0, 0, now.Location())
				if at.After(since) && !at.After(now) {
					return true
				}
			}
		}
	}
}

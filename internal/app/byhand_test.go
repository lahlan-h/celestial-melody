package app

import (
	"encoding/json"
	"fmt"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

// show does what a tap on a picture of the dashboard's Home does.
func (a *App) show(t *testing.T, layout string) {
	t.Helper()
	answer := httptest.NewRecorder()
	a.changeDisplay(answer, httptest.NewRequest(http.MethodPost, "/api/display",
		strings.NewReader(fmt.Sprintf(`{"layout":%q}`, layout))))
	if answer.Code != http.StatusOK {
		t.Fatalf("showing %s answered %d %s", layout, answer.Code, answer.Body)
	}
}

// shownAt is what the switch, the choice by hand and the schedule leave on the display at that moment.
func (a *App) shownAt(now time.Time) string {
	if a.isDark(now) {
		return director.Off
	}
	plan := a.planOf(a.settings.Current())
	return plan.LayoutAt(now)
}

func entryOf(from, to, show string) settings.ScheduleEntry {
	return settings.ScheduleEntry{From: from, To: to, Show: show, Brightness: 20}
}

// schedules are the kinds of schedule there are, all with their changes on the half hour.
var schedules = map[string]settings.Schedule{
	"none":              {Entries: []settings.ScheduleEntry{}},
	"one that is off":   {Entries: []settings.ScheduleEntry{entryOf("22:30", "07:00", "off")}},
	"off at night":      {Enabled: true, Entries: []settings.ScheduleEntry{entryOf("22:30", "07:00", "off")}},
	"a layout by night": {Enabled: true, Entries: []settings.ScheduleEntry{entryOf("22:30", "07:00", "photos")}},
	"one after another": {Enabled: true, Entries: []settings.ScheduleEntry{entryOf("07:00", "12:00", "weather"),
		entryOf("12:00", "22:30", "weather"), entryOf("22:30", "07:00", "off")}},
	"overlapping": {Enabled: true, Entries: []settings.ScheduleEntry{entryOf("22:30", "07:00", "off"),
		entryOf("20:00", "09:00", "now-playing")}},
}

// scheduledAt is what a schedule asks for, worked out without the code under test. isLit passes over what would
// have the display off.
func scheduledAt(schedule settings.Schedule, now time.Time, isLit bool) string {
	clock := now.Format("15:04")
	for _, entry := range schedule.Entries {
		isInside := entry.From <= clock && clock < entry.To
		if entry.From > entry.To {
			isInside = clock >= entry.From || clock < entry.To
		}
		if schedule.Enabled && isInside && !(isLit && entry.Show == "off") {
			return entry.Show
		}
	}
	return ""
}

func isChange(schedule settings.Schedule, now time.Time) bool {
	return schedule.Enabled && slices.ContainsFunc(schedule.Entries, func(entry settings.ScheduleEntry) bool {
		return entry.From == now.Format("15:04") || entry.To == now.Format("15:04")
	})
}

// sequences are all the ways to press up to that many of the buttons, one after another.
func sequences(buttons []string, longest int) [][]string {
	all := [][]string{nil}
	for from := 0; longest > 0; longest-- {
		upTo := len(all)
		for _, before := range all[from:upTo] {
			for _, button := range buttons {
				all = append(all, append(slices.Clone(before), button))
			}
		}
		from = upTo
	}
	return all
}

// Every layout that can be chosen, under every kind of schedule, in and out of its entries, with everything that
// can be pressed in up to three goes, and the plug pulled afterwards or not. Each is followed for more than a day,
// and what the status foretells is compared with what then happens.
func TestWhatIsChosenByHandHoldsUntilTheSchedulesNextChange(t *testing.T) {
	for _, chosen := range []string{"planets", "weather", "forest", "photos", "now-playing"} {
		for kind, schedule := range schedules {
			t.Run(chosen+" with the schedule "+kind, func(t *testing.T) {
				t.Parallel()
				directory := t.TempDir()
				notNew(t, directory)
				a := idleApp(t, directory)
				withPhoto(t, a)
				start := settings.Defaults()
				start.Layout, start.Schedule = chosen, schedule

				for _, pressedAt := range []time.Time{
					june(1, 6, 45, 0), june(1, 15, 0, 0), june(1, 22, 29, 58), june(1, 23, 0, 0),
				} {
					for _, pressed := range sequences([]string{"photos", "off", "on"}, 3) {
						for _, isRestarted := range []bool{false, true} {
							// Starting an app takes longer than everything that is asked of it here
							writeSettings(t, directory, start)
							a.settings = settings.Load(directory)
							a.litByHand, a.layoutByHand, a.heldSince = false, false, time.Time{}

							name := fmt.Sprintf("%v at %s, restarted %t", pressed, pressedAt.Format("15:04:05"), isRestarted)
							follow(t, name, a, schedule, chosen, pressed, pressedAt, isRestarted)
							if t.Failed() {
								return
							}
						}
					}
				}
			})
		}
	}
}

func writeSettings(t *testing.T, directory string, chosen settings.Settings) {
	t.Helper()
	content, err := json.Marshal(chosen)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, settings.FileName), content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func withPhoto(t *testing.T, a *App) {
	t.Helper()
	album, err := a.library.CreateAlbum("One")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.library.AddPhoto(album.ID, pngOf(t, 64, 64, color.NRGBA{R: 200, A: 255})); err != nil {
		t.Fatal(err)
	}
}

func follow(t *testing.T, name string, a *App, schedule settings.Schedule, chosen string, pressed []string,
	pressedAt time.Time, isRestarted bool) {
	t.Helper()
	now := pressedAt
	a.followSchedule(now)
	isOff, isLit, isShown := false, false, false
	for _, button := range pressed {
		switch button {
		case "off", "on":
			a.choose(t, fmt.Sprintf(`{"power":%q}`, button))
			isOff, isLit = button == "off", button == "on"
		default:
			a.show(t, button)
			chosen = button
			isOff, isLit, isShown = false, true, true
		}
		now = now.Add(100 * time.Millisecond)
		a.followSchedule(now)
	}
	if isRestarted {
		// Of what was done by hand only the switch's "off" is kept
		isLit, isShown = false, false
		a = idleApp(t, a.config.DataDirectory)
		a.followSchedule(now)
	}

	wanted := func(now time.Time) string {
		scheduled := scheduledAt(schedule, now, isLit)
		switch {
		case isOff:
			return "off"
		case isShown, scheduled == "":
			return chosen
		}
		return scheduled
	}
	first := wanted(now)
	foretold := a.outlookAt(now, false)
	scheduled := scheduledAt(schedule, now, false)
	if want := scheduled != "" && scheduled != first; foretold.ByHand != want {
		t.Errorf("%s: by hand is %t, want %t", name, foretold.ByHand, want)
	}

	var changed *time.Time
	for at := now; !at.After(now.Add(26 * time.Hour)); at = at.Truncate(30 * time.Minute).Add(30 * time.Minute) {
		if at != now {
			// The last second of the half hour before
			before := at.Add(-time.Second)
			if before.After(now) {
				a.followSchedule(before)
				if got := a.shownAt(before); got != wanted(before) {
					t.Errorf("%s: %s shows at %s, want %s", name, got, before, wanted(before))
				}
			}
			if isChange(schedule, at) {
				isOff, isLit, isShown = false, false, false
			}
			a.followSchedule(at)
		}
		got := a.shownAt(at)
		if got != wanted(at) {
			t.Errorf("%s: %s shows at %s, want %s", name, got, at, wanted(at))
		}
		if changed == nil && got != first {
			changed = &at
			if foretold.Until == nil || !foretold.Until.Equal(at) || *foretold.Then != got {
				t.Errorf("%s: %s follows at %s, but the status foretold %s", name, got, at, foretold)
			}
		}
	}
	if changed == nil && (foretold.Until != nil || foretold.Then != nil) {
		t.Errorf("%s: nothing changed, but the status foretold %s", name, foretold)
	}
}

func (o outlook) String() string {
	content, _ := json.Marshal(o)
	return string(content)
}

func TestTheOutlookCountsOnlyWhatWouldBeSeen(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory, `{"schedule":{"enabled":true,"entries":[{"from":"08:00","to":"10:00","show":"photos"},
		{"from":"12:00","to":"14:00","show":"weather"},{"from":"22:30","to":"07:00","show":"off"}]}}`)
	want := func(moment string, now time.Time, isMusicOver bool, until time.Time, then string, byHand bool) {
		t.Helper()
		got := a.outlookAt(now, isMusicOver)
		isRight := got.ByHand == byHand && (got.Until == nil) == until.IsZero() && (got.Then == nil) == (then == "")
		if isRight && then != "" {
			isRight = got.Until.Equal(until) && *got.Then == then
		}
		if !isRight {
			t.Errorf("%s: %s, want %s at %s, by hand %t", moment, got, then, until, byHand)
		}
	}
	want("without photos the planets go on at eight", june(1, 7, 30, 0), false, june(1, 12, 0, 0), "weather", false)
	want("music plays on until the display goes off", june(1, 7, 30, 0), true, june(1, 22, 30, 0), "off", false)
	want("music in an entry is nobody's choice", june(1, 12, 30, 0), true, june(1, 22, 30, 0), "off", false)
	want("music comes when the dark is over", june(1, 23, 0, 0), false, june(2, 7, 0, 0), "planets", false)
	withPhoto(t, a)
	want("with photos they are a change", june(1, 7, 30, 0), false, june(1, 8, 0, 0), "photos", false)

	a.onTrial = true
	want("during a trial", june(1, 23, 0, 0), false, time.Time{}, "", false)
	a.onTrial = false
	a.show(t, "photos")
	a.followSchedule(june(1, 23, 0, 0))
	want("chosen by hand at night, and what comes in the morning", june(1, 23, 0, 0), false, june(2, 12, 0, 0),
		"weather", true)
}

func TestTheOutlookIsRightWhenTheClocksChange(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory, "{"+offEveryNight+"}")
	for _, day := range []time.Time{
		time.Date(2026, 3, 28, 23, 0, 0, 0, london), time.Date(2026, 10, 24, 23, 0, 0, 0, london),
	} {
		got := a.outlookAt(day, false)
		if want := time.Date(day.Year(), day.Month(), day.Day()+1, 7, 0, 0, 0, london); got.Until == nil ||
			!got.Until.Equal(want) {
			t.Errorf("at %s: %s, want until %s", day, got, want)
		}
	}
}

func TestANewScheduleEndsALayoutChosenByHand(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory)
	a.show(t, "weather")
	a.followSchedule(june(1, 12, 0, 0))
	a.choose(t, "{"+offEveryNight+"}")
	if got := a.shownAt(june(3, 23, 0, 0)); got != "off" {
		t.Errorf("a choice of days ago beats the schedule that was made a moment ago: %s shows", got)
	}
}

func TestALayoutThatCannotBeSavedStillShows(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	notNew(t, directory)
	a := idleApp(t, directory, `{"power":"off"}`)
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	answer := httptest.NewRecorder()
	a.changeDisplay(answer, httptest.NewRequest(http.MethodPost, "/api/display",
		strings.NewReader(`{"layout":"weather"}`)))
	if answer.Code != http.StatusInsufficientStorage {
		t.Errorf("answered %d, want 507", answer.Code)
	}
	if got := a.shownAt(june(1, 12, 0, 0)); got != "weather" {
		t.Errorf("%s shows, want the layout that was asked for", got)
	}
}

func TestATapShowsALayoutAndSwitchesTheDisplayOn(t *testing.T) {
	directory := t.TempDir()
	r := startAppIn(t, directory, false, clockIsSet)
	r.connectPanel()
	r.set(offAllDay)
	r.shows("off", "schedule")
	r.set(`{"power":"off"}`)
	r.shows("off", "power")

	code, display := r.post("/api/display", `{"layout":"weather"}`)
	if code != http.StatusOK || display["layout"] != "weather" || display["by_hand"] != true ||
		display["then"] != "off" || display["until"] == nil {
		t.Errorf("the tap answered %d %v", code, display)
	}
	if until, err := time.Parse(time.RFC3339, fmt.Sprint(display["until"])); err != nil || !until.After(time.Now()) ||
		until.Minute() != 0 {
		t.Errorf("until is %v (%v)", display["until"], err)
	}
	r.shows("weather", "chosen")
	if kept := settings.Load(directory).Current(); kept.Layout != "weather" || kept.Power != "on" {
		t.Errorf("the card holds %s, %s", kept.Layout, kept.Power)
	}

	r.set(`{"test_pattern":"grey"}`)
	r.shows("test", "test")
	if display := r.status()["display"].(map[string]any); display["until"] != nil || display["by_hand"] != false {
		t.Errorf("behind a test pattern the status is %v", display)
	}
}

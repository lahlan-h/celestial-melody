package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

func TestTheSwitchTurnsThePanelOffAndOnAgain(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()
	r.shows("planets", "chosen")
	r.set(`{"power":"off"}`)
	r.shows("off", "power")
	r.set(`{"power":"on"}`)
	r.shows("planets", "chosen")
	if code, _ := r.change(http.MethodPatch, "/api/settings", `{"power":"maybe"}`); code != http.StatusBadRequest {
		t.Errorf("an unknown power answered %d", code)
	}
}

func TestSwitchingOnBeatsAScheduledOffUntilItIsSwitchedOffAgain(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.set(offAllDay)
	r.shows("off", "schedule")
	// It is "on" already: the schedule is what keeps it dark
	r.set(`{"power":"on"}`)
	r.shows("planets", "chosen")
	r.set(`{"brightness":44}`)
	time.Sleep(200 * time.Millisecond)
	r.shows("planets", "chosen")
	r.set(`{"power":"off"}`)
	r.shows("off", "power")
	r.set(`{"power":"on"}`)
	r.shows("planets", "chosen")
}

func TestAReleaseOnTrialProvesItselfOnADisplayThatIsSwitchedOff(t *testing.T) {
	directory := t.TempDir()
	if err := settings.Load(directory).Patch([]byte(`{"power":"off"}`)); err != nil {
		t.Fatal(err)
	}
	r := startAppIn(t, directory, false, func(a *App) {
		a.updaterSeen.Store(&updater.Status{Phase: updater.PhaseConfirming})
	})
	r.updater.answer(http.StatusOK, `{"version":"9.8.7","phase":"confirming"}`)
	r.connectPanel()
	time.Sleep(3 * time.Second)
	r.shows("planets", "chosen")

	r.updater.answer(http.StatusOK, `{"version":"9.8.7","phase":"idle"}`)
	r.shows("off", "power")
}

func nightlySchedule(show string) settings.Schedule {
	return settings.Schedule{Enabled: true, Entries: []settings.ScheduleEntry{{From: "22:30", To: "07:00", Show: show}}}
}

func TestAChangeOfTheScheduleIsSeenHoweverTheClockGetsThere(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		since, now string
		want       bool
	}{
		{"2026-06-01 22:29:59", "2026-06-01 22:30:00", true},
		{"2026-06-01 22:30:00", "2026-06-01 22:30:01", false},
		{"2026-06-01 06:59:59", "2026-06-01 07:00:00", true},
		{"2026-06-01 06:59:58", "2026-06-01 06:59:59", false},
		{"2026-06-01 23:59:59", "2026-06-02 00:00:00", false},
		{"2026-06-01 08:00:00", "2026-06-01 22:29:59", false},
		// The device was unplugged
		{"2026-06-01 23:00:00", "2026-06-02 07:30:00", true},
		{"2026-06-01 21:00:00", "2026-06-02 08:00:00", true},
		{"2026-06-01 12:00:00", "2026-06-02 12:00:00", true},
		{"2024-06-01 12:00:00", "2026-06-02 12:00:00", true},
		// Summer time begins, and ends
		{"2026-03-29 00:59:59", "2026-03-29 02:00:00", false},
		{"2026-10-25 01:59:59", "2026-10-25 06:59:59", false},
	} {
		at := func(clock string) time.Time {
			parsed, err := time.ParseInLocation(time.DateTime, clock, london)
			if err != nil {
				t.Fatal(err)
			}
			return parsed
		}
		schedule := nightlySchedule("photos")
		if got := passesChange(schedule, at(test.since), at(test.now)); got != test.want {
			t.Errorf("from %s to %s: %t, want %t", test.since, test.now, got, test.want)
		}
		if passesChange(settings.Schedule{Enabled: true}, at(test.since), at(test.now)) {
			t.Errorf("from %s to %s an empty schedule changed something", test.since, test.now)
		}
		schedule.Enabled = false
		if passesChange(schedule, at(test.since), at(test.now)) {
			t.Errorf("from %s to %s a schedule that is off changed something", test.since, test.now)
		}
	}
}

const offEveryNight = `"schedule":{"enabled":true,"entries":[{"from":"22:30","to":"07:00","show":"off"}]}`

// idleApp is an app that nothing runs, so that a test can do its housekeeping at any time of day. It follows
// the changes as if they had come from the dashboard.
func idleApp(t *testing.T, directory string, changes ...string) *App {
	t.Helper()
	a, err := New(Config{Dev: true, DataDirectory: directory, Transport: noInternet,
		Getenv: func(string) string { return "" }, Log: discardLog})
	if err != nil {
		t.Fatal(err)
	}
	a.onTrial = false
	for _, change := range changes {
		a.choose(t, change)
	}
	a.applySettings()
	return a
}

func (a *App) choose(t *testing.T, change string) {
	t.Helper()
	if answer := httptest.NewRecorder(); !a.patchSettings(answer, []byte(change), false) {
		t.Fatalf("%s answered %d %s", change, answer.Code, answer.Body)
	}
}

// isDark is whether the switch or the schedule has the panel off at that moment.
func (a *App) isDark(now time.Time) bool {
	plan := a.planOf(a.settings.Current())
	return !plan.StaysLit && (plan.SwitchedOff || plan.Scheduled(now) == director.Off)
}

// june is a moment of June 2026.
func june(day, hour, minute, second int) time.Time {
	return time.Date(2026, time.June, day, hour, minute, second, 0, time.UTC)
}

func TestASwitchByHandHoldsUntilTheSchedulesNextChange(t *testing.T) {
	newApp := func(t *testing.T, changes ...string) *App {
		t.Helper()
		directory := t.TempDir()
		notNew(t, directory)
		return idleApp(t, directory, changes...)
	}

	for _, show := range []string{"off", "photos"} {
		t.Run("off by hand, with a schedule for "+show, func(t *testing.T) {
			a := newApp(t, fmt.Sprintf(`{"power":"off","schedule":{"enabled":true,"entries":[
				{"from":"22:30","to":"07:00","show":%q}]}}`, show))
			a.followSchedule(june(1, 21, 0, 0))
			a.followSchedule(june(1, 22, 29, 59))
			if power := a.settings.Current().Power; power != "off" {
				t.Fatalf("before the change the power is %q", power)
			}
			a.followSchedule(june(1, 22, 30, 0))
			if power := a.settings.Current().Power; power != "on" {
				t.Errorf("after the change the power is %q", power)
			}
			if kept := settings.Load(a.config.DataDirectory).Current().Power; kept != "on" {
				t.Errorf("the card holds %q", kept)
			}
		})
	}
	t.Run("on by hand during a scheduled off", func(t *testing.T) {
		a := newApp(t, "{"+offEveryNight+"}", `{"power":"on"}`)
		a.followSchedule(june(1, 23, 0, 0))
		a.followSchedule(june(1, 23, 0, 1))
		if a.isDark(june(1, 23, 0, 1)) {
			t.Error("the schedule wins at once")
		}
		a.followSchedule(june(2, 7, 0, 0))
		if !a.isDark(june(2, 23, 0, 0)) {
			t.Error("the switch still wins after the schedule's next change")
		}
	})
	t.Run("without a schedule it holds for good", func(t *testing.T) {
		a := newApp(t, `{"power":"off"}`)
		a.followSchedule(june(1, 1, 0, 0))
		a.followSchedule(june(3, 23, 0, 0))
		if power := a.settings.Current().Power; power != "off" {
			t.Errorf("the power is %q", power)
		}
	})
	t.Run("off by hand, and a schedule made days later", func(t *testing.T) {
		a := newApp(t, `{"power":"off"}`)
		a.followSchedule(june(1, 12, 0, 0))
		a.choose(t, "{"+offEveryNight+"}")
		a.followSchedule(june(3, 12, 0, 0))
		if !a.isDark(june(3, 12, 0, 0)) {
			t.Error("a new schedule switched the display on before its first change")
		}
		a.followSchedule(june(3, 22, 30, 0))
		if power := a.settings.Current().Power; power != "on" {
			t.Errorf("after the new schedule's first change the power is %q", power)
		}
	})
	t.Run("on by hand, and a schedule made later that night", func(t *testing.T) {
		a := newApp(t, "{"+offEveryNight+"}", `{"power":"on"}`)
		a.followSchedule(june(1, 23, 0, 0))
		a.choose(t, `{"schedule":{"enabled":false}}`)
		a.followSchedule(june(3, 12, 0, 0))
		a.choose(t, `{"schedule":{"enabled":true}}`)
		if !a.isDark(june(3, 23, 0, 0)) {
			t.Error("a switch of days ago beats the schedule that was switched on a moment ago")
		}
	})
}

func TestAChangeOfTheScheduleCountsAlsoWhenTheDeviceWasUnplugged(t *testing.T) {
	for _, test := range []struct {
		name           string
		returns        time.Time
		wantPower      string
		isSwitchedOnAt time.Time
	}{
		{"before it", june(1, 22, 0, 0), "off", june(1, 22, 30, 0)},
		{"after both changes", june(2, 8, 0, 0), "on", time.Time{}},
		{"a year later", june(1, 21, 30, 0).AddDate(1, 0, 0), "on", time.Time{}},
		// A clock that was wrong when the display was switched off
		{"in the past", june(1, 12, 0, 0), "off", june(1, 22, 30, 0)},
	} {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			notNew(t, directory)
			idleApp(t, directory, "{"+offEveryNight+"}", `{"power":"off"}`).followSchedule(june(1, 21, 0, 0))

			a := idleApp(t, directory)
			a.followSchedule(test.returns)
			if power := a.settings.Current().Power; power != test.wantPower {
				t.Fatalf("the power is %q, want %q", power, test.wantPower)
			}
			if !test.isSwitchedOnAt.IsZero() {
				a.followSchedule(test.isSwitchedOnAt)
				if power := a.settings.Current().Power; power != "on" {
					t.Errorf("after the next change the power is %q", power)
				}
			}
		})
	}
}

func TestSwitchingOnDuringATrialOutlastsIt(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory, "{"+offEveryNight+"}", `{"power":"off"}`)
	a.onTrial = true
	a.choose(t, `{"power":"on"}`)
	a.onTrial = false
	if a.isDark(june(1, 23, 0, 0)) {
		t.Error("the display goes dark when the trial is over")
	}
}

func TestACardThatFailsWhileTheDisplayIsOffDoesNotKeepItDark(t *testing.T) {
	newApp := func(t *testing.T) *App {
		t.Helper()
		directory := filepath.Join(t.TempDir(), "data")
		if err := os.Mkdir(directory, 0o755); err != nil {
			t.Fatal(err)
		}
		notNew(t, directory)
		a := idleApp(t, directory, "{"+offEveryNight+"}", `{"power":"off"}`)
		a.followSchedule(june(1, 23, 0, 0))
		if err := os.RemoveAll(directory); err != nil {
			t.Fatal(err)
		}
		return a
	}
	t.Run("the schedule switches it on", func(t *testing.T) {
		a := newApp(t)
		a.followSchedule(june(2, 7, 0, 0))
		if a.isDark(june(2, 7, 0, 0)) {
			t.Error("it is still dark after the schedule's change")
		}
	})
	t.Run("the dashboard switches it on", func(t *testing.T) {
		a := newApp(t)
		answer := httptest.NewRecorder()
		if a.patchSettings(answer, []byte(`{"power":"on"}`), false); answer.Code != http.StatusInsufficientStorage {
			t.Errorf("answered %d, want 507", answer.Code)
		}
		if a.isDark(june(1, 23, 0, 1)) {
			t.Error("it is still dark")
		}
	})
}

// The plug is pulled before the app has noted when the display was switched off the second time.
func TestASecondTimeOffIsNotTakenForTheFirstAfterARestart(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory, "{"+offEveryNight+"}", `{"power":"off"}`)
	a.followSchedule(june(1, 21, 0, 0))
	a.followSchedule(june(2, 7, 0, 0))
	if a.isDark(june(2, 7, 0, 0)) {
		t.Fatal("the schedule did not switch the display on in the morning")
	}
	a.choose(t, `{"power":"off"}`)

	a = idleApp(t, directory)
	a.followSchedule(june(2, 21, 0, 5))
	if !a.isDark(june(2, 21, 0, 5)) {
		t.Error("the display came on although it was switched off by hand")
	}
}

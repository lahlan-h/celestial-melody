package app

import (
	"fmt"
	"image/color"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/library"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

func (r *running) shows(showing, because string) {
	r.t.Helper()
	r.statusBecomes(showing+" because "+because, "display", func(display map[string]any) bool {
		return display["showing"] == showing && display["because"] == because
	})
}

func (r *running) set(patch string) {
	r.t.Helper()
	if code, body := r.change(http.MethodPatch, "/api/settings", patch); code != http.StatusOK {
		r.t.Fatalf("PATCH %s answered %d %v", patch, code, body)
	}
}

func TestSettingsAreReadAndPatchedAndRefusedByName(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()
	r.set(`{"layout":"photos","clock":{"twenty_four_hour":true}}`)
	if code, body := r.get("/api/settings"); code != http.StatusOK ||
		!strings.Contains(string(body), `"layout":"photos"`) || !strings.Contains(string(body), `"twenty_four_hour":true`) {
		t.Errorf("the settings are %d %s", code, body)
	}
	for _, bad := range []string{`{"brightness":0}`, `{"layout":"party"}`, `{"colour":1}`, `nonsense`} {
		code, body := r.change(http.MethodPatch, "/api/settings", bad)
		if reason, _ := body["error"].(string); code != http.StatusBadRequest || reason == "" {
			t.Errorf("%s answered %d %v", bad, code, body)
		}
	}
	oversized := `{"layout":"` + strings.Repeat("x", maxRequestBody) + `"}`
	if code, _ := r.change(http.MethodPatch, "/api/settings", oversized); code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized settings answered %d", code)
	}
}

func TestAnUploadedPhotoComesToThePanelAndCanBeSteered(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()
	r.set(`{"layout":"photos"}`)

	album := decode[library.Album](t, r.jsonFrom(http.MethodPost, "/api/albums", `{"name":"Two"}`, nil),
		http.StatusCreated)
	r.upload(album.ID, "image/png", pngOf(t, 64, 64, color.NRGBA{R: 200, A: 255}))
	r.upload(album.ID, "image/png", pngOf(t, 64, 64, color.NRGBA{B: 200, A: 255}))
	photoOf := func(display map[string]any) string {
		photo, _ := display["photo"].(map[string]any)
		if photo["album_name"] != "Two" {
			return ""
		}
		return photo["id"].(string)
	}
	var first string
	r.statusBecomes("a photo of the album", "display", func(display map[string]any) bool {
		first = photoOf(display)
		return display["showing"] == "photos" && first != ""
	})

	if code, display := r.post("/api/display/slideshow", `{"action":"next"}`); code != http.StatusOK ||
		display["layout"] != "photos" {
		t.Errorf("next answered %d %v", code, display)
	}
	r.statusBecomes("the other photo", "display", func(display map[string]any) bool {
		return photoOf(display) != "" && photoOf(display) != first
	})
	// A test pattern ends the start-up, which would hold the first photo for nine seconds more
	r.set(`{"test_pattern":"grey","photos":{"interval_seconds":5,"info_every":1}}`)
	r.shows("test", "test")
	r.set(`{"test_pattern":""}`)
	r.statusBecomes("the planets between two photos", "display", func(display map[string]any) bool {
		return display["showing"] == "photos" && display["between"] == "planets"
	})
	r.post("/api/display/slideshow", `{"action":"pause"}`)
	r.statusBecomes("a pause", "display", func(display map[string]any) bool { return display["paused"] == true })
	if code, _ := r.post("/api/display/slideshow", `{"action":"explode"}`); code != http.StatusBadRequest {
		t.Errorf("an unknown action answered %d", code)
	}
}

func TestMusicTakesOverAndGivesBack(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()
	r.app.spotify.SetDemo(true)
	r.shows("now-playing", "music")
	r.set(`{"music":{"takes_over":false}}`)
	r.shows("planets", "chosen")
	r.set(`{"music":{"takes_over":true}}`)
	r.shows("now-playing", "music")
	r.app.spotify.SetDemo(false)
	// The director holds on through the gap between two tracks
	deadline := time.Now().Add(2 * time.Minute)
	for r.app.director.Status().Showing != "planets" {
		if time.Now().After(deadline) {
			t.Fatal("the music never gave the display back")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Music would take over the next layout as well, so while it plays no change of the schedule can be seen.
func TestNothingIsForetoldThatMusicWillHide(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.app.spotify.SetDemo(true)
	r.set(`{"music":{"takes_over":false},"layout":"now-playing","schedule":{"enabled":true,"entries":[{"from":"00:00","to":"12:00","show":"now-playing"},` +
		`{"from":"12:00","to":"00:00","show":"weather"}]}}`)
	r.post("/api/display", `{"layout":"now-playing"}`)
	foretells := func(name string, isForetold bool) {
		t.Helper()
		r.statusBecomes(name, "display", func(display map[string]any) bool {
			return display["showing"] == "now-playing" && (display["until"] != nil) == isForetold
		})
	}
	r.shows("now-playing", "chosen")
	foretells("a change", true)
	r.set(`{"music":{"takes_over":true}}`)
	foretells("no change", false)
}

// offAllDay switches the display off at any time of day.
const offAllDay = `{"schedule":{"enabled":true,"entries":[{"from":"00:00","to":"12:00","show":"off"},` +
	`{"from":"12:00","to":"00:00","show":"off"}]}}`

// clockIsSet stands in for the file systemd leaves once the time is right; without it there is no schedule.
func clockIsSet(a *App) { a.isClockSet = func() bool { return true } }

func TestTheScheduleSwitchesThePanelOffAndTheHealthCheckStaysLit(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.set(offAllDay)
	r.shows("off", "schedule")
	if !r.health().Panel.Lit {
		t.Error("the health check forgot that the panel was lit")
	}
	r.set(`{"schedule":{"enabled":false}}`)
	r.shows("planets", "chosen")
}

func TestAReleaseOnTrialAtNightProvesItselfBeforeItGoesDark(t *testing.T) {
	directory := t.TempDir()
	if err := settings.Load(directory).Patch([]byte(offAllDay)); err != nil {
		t.Fatal(err)
	}
	r := startAppIn(t, directory, false, func(a *App) {
		clockIsSet(a)
		// The new release starts under an updater that is still deciding
		a.updaterSeen.Store(&updater.Status{Phase: updater.PhaseConfirming})
	})
	r.updater.answer(http.StatusOK, `{"version":"9.8.7","phase":"confirming"}`)
	r.connectPanel()
	time.Sleep(3 * time.Second)
	r.shows("planets", "chosen")

	r.updater.answer(http.StatusOK, `{"version":"9.8.7","phase":"idle"}`)
	r.shows("off", "schedule")
}

func TestPlanLeavesOutOnlyTheDarkHoursOfARelease(t *testing.T) {
	chosen := settings.Defaults()
	chosen.Schedule = settings.Schedule{Enabled: true, Entries: []settings.ScheduleEntry{
		{From: "22:30", To: "06:15", Show: "off"}, {From: "07:00", To: "09:00", Show: "photos"},
	}}
	night := director.ScheduleEntry{From: 22*60 + 30, To: 6*60 + 15, Show: "off"}
	morning := director.ScheduleEntry{From: 7 * 60, To: 9 * 60, Show: "photos"}

	a := &App{settings: settings.Load(t.TempDir())}
	if got := a.planOf(chosen).Schedule; !slices.Equal(got, []director.ScheduleEntry{night, morning}) {
		t.Errorf("the schedule is %v", got)
	}
	a.onTrial = true
	if got := a.planOf(chosen).Schedule; !slices.Equal(got, []director.ScheduleEntry{morning}) {
		t.Errorf("on trial the schedule is %v", got)
	}
	a.onTrial, chosen.Schedule.Enabled = false, false
	if got := a.planOf(chosen).Schedule; len(got) != 0 {
		t.Errorf("a schedule that is off is %v", got)
	}
}

func TestMarksBeginOncePerCause(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	report := func(phase updater.Phase, result string, age time.Duration) *updater.Status {
		status := &updater.Status{Phase: phase}
		if result != "" {
			status.LastResult = &updater.LastResult{At: now.Add(-age).Format(time.RFC3339), Result: result}
		}
		return status
	}
	type step struct {
		detailsWrong bool
		report       *updater.Status
		want         string
	}
	nothing, updating := "", fmt.Sprint(scene.MarkUpdating, time.Duration(0))
	cleared := fmt.Sprint(scene.MarkNone, time.Duration(0))
	wrong := fmt.Sprint(scene.MarkWifiDetailsWrong, time.Duration(0))
	updated := fmt.Sprint(scene.MarkUpdated, updatedMarkLength)
	failed := fmt.Sprint(scene.MarkUpdateFailed, failedMarkLength)

	for name, steps := range map[string][]step{
		"an install seen from its start": {
			{false, report("idle", "", 0), nothing}, {false, report("checking", "", 0), nothing},
			{false, report("preparing", "", 0), updating}, {false, report("downloading", "", 0), nothing}, {false, report("testing", "", 0), nothing},
			{false, report("idle", "refused", 0), failed}, {false, report("idle", "refused", 0), nothing},
		},
		"the new release's own view": {
			{false, nil, nothing}, {false, report("confirming", "", 0), updating},
			{false, report("idle", "installed", 0), updated}, {false, report("idle", "installed", 0), nothing},
		},
		"the old release after going back": {{false, report("idle", "rolled_back", time.Minute), failed}},
		"an old result after a restart":    {{false, report("idle", "rolled_back", time.Hour), nothing}},
		"wrong Wi-Fi details": {
			{true, nil, wrong}, {true, report("downloading", "", 0), nothing}, {false, nil, cleared},
		},
	} {
		var m marks
		for number, step := range steps {
			got := nothing
			if mark, lasting, isNew := m.next(step.detailsWrong, step.report, now); isNew {
				got = fmt.Sprint(mark, lasting)
			}
			if got != step.want {
				t.Errorf("%s, step %d: mark %q, want %q", name, number+1, got, step.want)
			}
		}
	}
}

func TestThePlanCarriesTheForestLook(t *testing.T) {
	a := &App{settings: settings.Load(t.TempDir())}
	chosen := settings.Defaults()
	want := scene.ForestLook{Background: scene.ForestBackgrounds()[0], Clock: scene.ForestClock{
		Shown: true, Position: scene.ClockBottom, Size: scene.ClockMedium, Color: scene.ClockCream}}
	if got := a.planOf(chosen).Forest; got != want {
		t.Errorf("a display nobody has configured gives the scene %+v, want %+v", got, want)
	}

	chosen.Forest = settings.Forest{Background: "another", ClockPosition: scene.ClockTopRight,
		ClockSize: scene.ClockLarge, ClockColor: scene.ClockRose, ClockSeconds: true, ClockDate: true}
	want = scene.ForestLook{Background: "another", Clock: scene.ForestClock{Position: scene.ClockTopRight,
		Size: scene.ClockLarge, Color: scene.ClockRose, Seconds: true, Date: true}}
	if got := a.planOf(chosen).Forest; got != want {
		t.Errorf("the scene is given %+v, want %+v", got, want)
	}
}

func TestThePlanCarriesTheGardenLookAndPutsTheWidgetsOfTheBooksInTheirCorners(t *testing.T) {
	a := &App{settings: settings.Load(t.TempDir())}
	chosen := settings.Defaults()
	if got, want := a.planOf(chosen).Garden, (scene.GardenLook{Clock: true, Count: true}); got != want {
		t.Errorf("a display nobody has configured gives the scene %+v, want %+v", got, want)
	}

	chosen.Garden.CountShown = false
	chosen.Planets.BookCorners = [4]scene.Widget{1: scene.WidgetBooksRead, 2: scene.WidgetBooksTarget}
	plan := a.planOf(chosen)
	if want := (scene.GardenLook{Clock: true}); plan.Garden != want {
		t.Errorf("the scene is given %+v, want %+v", plan.Garden, want)
	}
	if want := [4]scene.Widget{scene.WidgetDate, scene.WidgetBooksRead, scene.WidgetBooksTarget, scene.WidgetMoon}; plan.Planets.Corners != want {
		t.Errorf("the corners are %v, want %v", plan.Planets.Corners, want)
	}
}

func TestThePlanCarriesThePlanetsLookAndTheDaysThatAreDressedUp(t *testing.T) {
	a := &App{settings: settings.Load(t.TempDir())}
	chosen := settings.Defaults()

	plan := a.planOf(chosen)
	wantLook := scene.PlanetsLook{Orbits: true, Corners: [4]scene.Widget{
		scene.WidgetDate, scene.WidgetTemperature, scene.WidgetWeather, scene.WidgetMoon}}
	if plan.Planets != wantLook {
		t.Errorf("the scene is given %+v, want %+v", plan.Planets, wantLook)
	}
	// Christmas needs no date, and without a date there is no birthday to dress up for
	if want := (occasion.Kept{Christmas: true, BirthdayDecorations: true}); plan.Occasions != want {
		t.Errorf("a display nobody has configured keeps %+v, want %+v", plan.Occasions, want)
	}

	chosen.Planets.ChristmasCountdown, chosen.Planets.View = "bottom-left", "galaxy"
	chosen.SpecialDays.Birthday = &settings.Date{Time: time.Date(1996, time.February, 29, 0, 0, 0, 0, time.UTC)}
	chosen.SpecialDays.ChristmasDecorations = false
	plan = a.planOf(chosen)
	if plan.Planets.CountdownCorner != 3 {
		t.Errorf("the countdown at the bottom left is corner %d, want 3", plan.Planets.CountdownCorner)
	}
	if !plan.Planets.Galaxy {
		t.Error("the galaxy was chosen, and the scene is given the planets")
	}
	want := occasion.Kept{Birthday: occasion.Day{Month: time.February, Day: 29}, BirthdayDecorations: true}
	if plan.Occasions != want {
		t.Errorf("the plan keeps %+v, want %+v", plan.Occasions, want)
	}
}

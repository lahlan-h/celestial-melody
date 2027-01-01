package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

func writeSettingsFile(t testing.TB, directory string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(directory, FileName), content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFields(t testing.TB, directory string) map[string]any {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(directory, FileName))
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(content, &fields); err != nil {
		t.Fatalf("the saved file is not a JSON object: %v\n%s", err, content)
	}
	return fields
}

func entryNames(t testing.TB, directory string) []string {
	t.Helper()

	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// patch changes settings that must be accepted.
func patch(t testing.TB, store *Store, change string) {
	t.Helper()
	if err := store.Patch([]byte(change)); err != nil {
		t.Fatalf("Patch(%s): %v", change, err)
	}
}

// with returns the defaults after a change made in Go.
func with(change func(settings *Settings)) Settings {
	settings := Defaults()
	change(&settings)
	return settings
}

func expect(t testing.TB, got, want Settings) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("settings = %+v\nwant       %+v", got, want)
	}
}

var melbourne = Place{Name: "Melbourne", Region: "Victoria", Country: "Australia",
	Latitude: -37.81, Longitude: 144.96, Timezone: "Australia/Melbourne"}

// lastForest is another forest than the default, once there are several.
var lastForest = scene.ForestBackgrounds()[len(scene.ForestBackgrounds())-1]

// everything is a change of every setting there is.
var everything = `{
	"brightness": 35,
	"layout": "weather",
	"power": "off",
	"switched_off_at": "2026-06-01T21:00:00Z",
	"planets": {"view": "galaxy", "orbits": false, "trails": true, "corners": ["high-low", "none", "sunrise", "sunrise"],
		"christmas_countdown": "bottom-right", "book_corners": ["none", "books-left", "none", "books-target"]},
	"forest": {"background": "` + lastForest + `", "clock_shown": false, "clock_position": "top-left",
		"clock_size": "large", "clock_color": "aqua", "clock_seconds": true, "clock_date": true},
	"garden": {"clock_shown": false, "count_shown": false},
	"photos": {"overlay": "clock", "interval_seconds": 5, "order": "shuffled", "transition": "fade", "info_every": 2},
	"clock": {"twenty_four_hour": true},
	"weather": {"place": {"name": "Melbourne", "region": "Victoria", "country": "Australia", "latitude": -37.81,
		"longitude": 144.96, "timezone": "Australia/Melbourne"}, "units": "fahrenheit"},
	"music": {"takes_over": false},
	"schedule": {"enabled": true, "entries": [{"from": "22:30", "to": "07:00", "show": "off", "brightness": 20}]},
	"special_days": {"birthday": "2001-02-28", "anniversary": "2011-11-11", "valentines": false, "new_year": false,
		"christmas_decorations": false, "birthday_decorations": false},
	"test_pattern": "sweep"
}`

func day(year int, month time.Month, day int) *Date {
	return &Date{time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

func everythingChanged() Settings {
	switchedOffAt := time.Date(2026, time.June, 1, 21, 0, 0, 0, time.UTC)
	return Settings{
		Brightness: 35, Layout: "weather", Power: "off", SwitchedOffAt: &switchedOffAt,
		Planets: Planets{View: "galaxy", Trails: true, ChristmasCountdown: "bottom-right", Corners: [4]scene.Widget{
			scene.WidgetHighLow, scene.WidgetNone, scene.WidgetSunrise, scene.WidgetSunrise},
			BookCorners: [4]scene.Widget{1: scene.WidgetBooksLeft, 3: scene.WidgetBooksTarget}},
		Forest: Forest{Background: lastForest, ClockPosition: scene.ClockTopLeft, ClockSize: scene.ClockLarge,
			ClockColor: scene.ClockAqua, ClockSeconds: true, ClockDate: true},
		Photos: Photos{Overlay: "clock", IntervalSeconds: 5, Order: "shuffled", Transition: "fade", InfoEvery: 2},
		Clock:  Clock{TwentyFourHour: true}, Weather: Weather{Place: &melbourne, Units: "fahrenheit"},
		Schedule:    Schedule{true, []ScheduleEntry{{From: "22:30", To: "07:00", Show: "off", Brightness: 20}}},
		SpecialDays: SpecialDays{Birthday: day(2001, 2, 28), Anniversary: day(2011, 11, 11)},
		TestPattern: "sweep",
	}
}

func TestAMissingFileGivesTheDefaultsAndWritesNothing(t *testing.T) {
	directory := t.TempDir()

	store := Load(directory)

	content, err := json.Marshal(store.Current())
	want := `{"brightness":60,"layout":"planets","power":"on","switched_off_at":null,` +
		`"planets":{"view":"planets","orbits":true,"trails":false,"corners":["date","temperature","weather","moon"],` +
		`"christmas_countdown":"none","book_corners":["none","none","none","none"]},` +
		`"forest":{"background":"` + scene.ForestBackgrounds()[0] + `","clock_shown":true,"clock_position":"bottom",` +
		`"clock_size":"medium","clock_color":"cream","clock_seconds":false,"clock_date":false},` +
		`"garden":{"clock_shown":true,"count_shown":true},` +
		`"photos":{"overlay":"none","interval_seconds":30,"order":"ordered","transition":"crossfade","info_every":0},` +
		`"clock":{"twenty_four_hour":false},"weather":{"place":null,"units":"celsius"},` +
		`"music":{"takes_over":true},"schedule":{"enabled":false,"entries":[]},` +
		`"special_days":{"birthday":null,"anniversary":null,"valentines":true,"new_year":true,` +
		`"christmas_decorations":true,"birthday_decorations":true},"test_pattern":""}`
	if err != nil || string(content) != want {
		t.Fatalf("the defaults are %s (%v)\nwant %s", content, err, want)
	}
	if store.ReadOnly() || len(store.Warnings()) != 0 {
		t.Fatalf("a first start reported ReadOnly=%v, warnings=%v", store.ReadOnly(), store.Warnings())
	}
	if names := entryNames(t, directory); len(names) != 0 {
		t.Fatalf("Load left %v in the directory", names)
	}
}

func TestEverySettingIsSavedAndReadBackByTheNextStart(t *testing.T) {
	directory := t.TempDir()
	patch(t, Load(directory), everything)

	store := Load(directory)
	expect(t, store.Current(), everythingChanged())
	if len(store.Warnings()) != 0 {
		t.Fatalf("reading back a saved file gave warnings: %v", store.Warnings())
	}
	if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName}) {
		t.Fatalf("directory holds %v, want only %s", names, FileName)
	}
}

func TestTheFileHasTheShapeOfTheAPI(t *testing.T) {
	directory := t.TempDir()
	patch(t, Load(directory), everything)

	var want map[string]any
	if err := json.Unmarshal([]byte(everything), &want); err != nil {
		t.Fatal(err)
	}
	if got := readFields(t, directory); !reflect.DeepEqual(got, want) {
		t.Fatalf("the file holds\n%v\nwant\n%v", got, want)
	}
}

func TestTheSettingsOfV030AreLoadedAndItsSceneIsKeptForGoingBack(t *testing.T) {
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{"brightness": 35, "scene": "scroll"}`))

	store := Load(directory)
	if len(store.Warnings()) != 0 {
		t.Fatalf("the file of v0.3.0 gave warnings: %v", store.Warnings())
	}
	// All of its scenes were test patterns, which nobody wants to see after the update
	expect(t, store.Current(), with(func(settings *Settings) { settings.Brightness = 35 }))

	patch(t, store, `{"layout": "photos"}`)
	if saved := readFields(t, directory); saved["scene"] != "scroll" || saved["brightness"] != 35.0 {
		t.Fatalf("after a save the file holds %v, want the scene v0.3.0 stored", saved)
	}
}

func TestTheSettingsOfV052AreLoadedWholeAndTheForestBeginsWithItsDefaults(t *testing.T) {
	directory := t.TempDir()
	var stored map[string]any
	if err := json.Unmarshal([]byte(everything), &stored); err != nil {
		t.Fatal(err)
	}
	delete(stored, "forest")
	content, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	writeSettingsFile(t, directory, content)

	store := Load(directory)
	if len(store.Warnings()) != 0 {
		t.Fatalf("the file of v0.5.2 gave warnings: %v", store.Warnings())
	}
	want := everythingChanged()
	want.Forest = Defaults().Forest
	expect(t, store.Current(), want)
}

func TestAFileThatCannotBeUnderstoodIsMovedAsideAndTheDefaultsAreUsed(t *testing.T) {
	cases := map[string][]byte{
		"an empty file":                    {},
		"a file cut short by a power loss": []byte(`{"brightness": 4`),
		"bytes that are not text":          {0x00, 0xff, 0xfe, 0x89, 'P', 'N', 'G'},
		"a JSON list":                      []byte(`[60, "startup"]`),
		"a JSON null":                      []byte(`null`),
		"a JSON string":                    []byte(`"startup"`),
		"a JSON number":                    []byte(`60`),
		"an object followed by rubbish":    []byte(`{"brightness": 40} trailing`),
		"two objects":                      []byte(`{"brightness": 40}{"scene": "clock"}`),
		"a file grown past the size limit": bytes.Repeat([]byte(" "), maximumFileBytes+1),
	}

	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			writeSettingsFile(t, directory, content)

			store := Load(directory)

			if got := store.Current(); !reflect.DeepEqual(got, Defaults()) {
				t.Fatalf("settings = %+v, want the defaults", got)
			}
			if store.ReadOnly() {
				t.Fatal("a corrupt file made the store read-only")
			}
			if len(store.Warnings()) == 0 {
				t.Fatal("the corrupt file was replaced without a warning")
			}
			if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName + ".corrupt-1"}) {
				t.Fatalf("directory holds %v, want only the file moved aside", names)
			}
			aside, err := os.ReadFile(filepath.Join(directory, FileName+".corrupt-1"))
			if err != nil || !bytes.Equal(aside, content) {
				t.Fatalf("the file moved aside does not hold the original content (%v)", err)
			}

			if err := store.Patch([]byte(`{"brightness": 20}`)); err != nil {
				t.Fatalf("saving after the corrupt file was moved aside: %v", err)
			}
			expect(t, Load(directory).Current(), with(func(settings *Settings) { settings.Brightness = 20 }))
		})
	}
}

func TestAFileThatCannotBeReadIsMovedAsideAndTheDefaultsAreUsed(t *testing.T) {
	directory := t.TempDir()
	// A directory where the file should be fails to read whoever runs the test, root included
	if err := os.Mkdir(filepath.Join(directory, FileName), 0o755); err != nil {
		t.Fatal(err)
	}

	store := Load(directory)

	if got := store.Current(); !reflect.DeepEqual(got, Defaults()) {
		t.Fatalf("settings = %+v, want the defaults", got)
	}
	if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName + ".corrupt-1"}) {
		t.Fatalf("directory holds %v, want only the unreadable entry moved aside", names)
	}
	if err := store.Patch([]byte(`{"layout": "photos"}`)); err != nil {
		t.Fatalf("saving after the unreadable entry was moved aside: %v", err)
	}
}

func TestEachCorruptFileIsKeptUnderItsOwnNumber(t *testing.T) {
	directory := t.TempDir()

	for _, content := range []string{"first damage", "second damage", "third damage"} {
		writeSettingsFile(t, directory, []byte(content))
		Load(directory)
	}

	for number, want := range []string{"first damage", "second damage", "third damage"} {
		name := fmt.Sprintf("%s.corrupt-%d", FileName, number+1)
		got, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s holds %q (%v), want %q", name, got, err, want)
		}
	}
}

func TestAnInvalidFieldFallsBackToItsOwnDefaultAndValidFieldsAreKept(t *testing.T) {
	entry := ScheduleEntry{From: "22:30", To: "07:00", Show: "off", Brightness: 60}
	cases := []struct {
		name         string
		content      string
		change       func(settings *Settings)
		wantWarnings int
	}{
		{"an empty object", `{}`, func(*Settings) {}, 0},
		{"one setting", `{"brightness": 35}`, func(s *Settings) { s.Brightness = 35 }, 0},
		{"part of a group", `{"photos": {"overlay": "clock"}}`, func(s *Settings) { s.Photos.Overlay = "clock" }, 0},
		{"brightness as text", `{"brightness": "bright", "layout": "photos"}`,
			func(s *Settings) { s.Layout = "photos" }, 1},
		{"brightness as a fraction", `{"brightness": 35.5}`, func(*Settings) {}, 1},
		{"brightness as null", `{"brightness": null}`, func(*Settings) {}, 1},
		{"brightness beyond any number", `{"brightness": 1e400}`, func(*Settings) {}, 1},
		{"numbers above the range are clamped", `{"brightness": 500, "photos": {"interval_seconds": 99999}}`,
			func(s *Settings) { s.Brightness, s.Photos.IntervalSeconds = 100, 3600 }, 0},
		{"numbers below the range are clamped", `{"brightness": -20, "photos": {"interval_seconds": 1}}`,
			func(s *Settings) { s.Brightness, s.Photos.IntervalSeconds = 1, 5 }, 0},
		{"a layout of a newer version", `{"layout": "aurora", "brightness": 35}`,
			func(s *Settings) { s.Brightness = 35 }, 1},
		{"one bad member of a group", `{"photos": {"order": 7, "transition": "cut"}}`,
			func(s *Settings) { s.Photos.Transition = "cut" }, 1},
		{"a group that is no group", `{"photos": "all", "clock": {"twenty_four_hour": true}}`,
			func(s *Settings) { s.Clock.TwentyFourHour = true }, 1},
		{"a date that is none", `{"special_days": {"birthday": "2001-02-30", "new_year": false}}`,
			func(s *Settings) { s.SpecialDays.NewYear = false }, 1},
		{"a date the clock has not reached yet", `{"special_days": {"birthday": "2999-01-31"}}`,
			func(s *Settings) { s.SpecialDays.Birthday = day(2999, 1, 31) }, 0},
		{"a widget of a newer version", `{"planets": {"trails": true, "corners": ["date", "tides", "none", "none"]}}`,
			func(s *Settings) { s.Planets.Trails = true }, 1},
		{"a view of the planets of a newer version", `{"planets": {"view": "nebula", "trails": true}}`,
			func(s *Settings) { s.Planets.Trails = true }, 1},
		{"a view of the planets that is no text", `{"planets": {"view": 2, "orbits": false}}`,
			func(s *Settings) { s.Planets.Orbits = false }, 1},
		{"a forest of a newer version", `{"layout": "forest", "forest": {"background": "coral reef", "clock_date": true}}`,
			func(s *Settings) { s.Layout, s.Forest.ClockDate = "forest", true }, 1},
		{"a forest that was tried and taken out again", `{"layout": "forest", "brightness": 35, "forest": {
			"background": "moon-pond", "clock_position": "top-left", "clock_size": "large", "clock_seconds": true}}`,
			func(s *Settings) {
				s.Layout, s.Brightness = "forest", 35
				s.Forest = Forest{Background: "fern-hollow", ClockShown: true, ClockPosition: scene.ClockTopLeft,
					ClockSize: scene.ClockLarge, ClockColor: scene.ClockCream, ClockSeconds: true}
			}, 1},
		{"a forest clock with a place, a size and a colour of a newer version", `{"forest": {"clock_shown": false,
			"clock_position": "outside", "clock_size": "huge", "clock_color": 3, "clock_seconds": true}}`,
			func(s *Settings) { s.Forest.ClockShown, s.Forest.ClockSeconds = false, true }, 3},
		{"no photos before the other screens", `{"photos": {"info_every": -3}}`, func(*Settings) {}, 0},
		{"a power of a newer version", `{"power": "dimmed"}`, func(*Settings) {}, 1},
		{"a switch as text", `{"music": {"takes_over": "no"}}`, func(*Settings) {}, 1},
		{"a place without coordinates", `{"weather": {"place": {"name": "Here"}, "units": "fahrenheit"}}`,
			func(s *Settings) { s.Weather.Units = "fahrenheit" }, 1},
		{"no place", `{"weather": {"place": null}}`, func(*Settings) {}, 0},
		{"one bad schedule entry among good ones", `{"schedule": {"enabled": true, "entries": [
			{"from": "22:30", "to": "07:00", "show": "off"}, {"from": "9", "to": "10:00", "show": "photos"}]}}`,
			func(s *Settings) { s.Schedule = Schedule{true, []ScheduleEntry{entry}} }, 1},
		{"a schedule entry with a field of a newer version", `{"schedule": {"entries": [
			{"from": "22:30", "to": "07:00", "show": "off", "days": ["monday"]}]}}`,
			func(s *Settings) { s.Schedule.Entries = []ScheduleEntry{entry} }, 0},
		{"one entry whose brightness is none among good ones", `{"schedule": {"entries": [
			{"from": "22:30", "to": "07:00", "show": "off"},
			{"from": "09:00", "to": "10:00", "show": "photos", "brightness": "dim"}]}}`,
			func(s *Settings) { s.Schedule.Entries = []ScheduleEntry{entry} }, 1},
		{"a pattern this version does not have", `{"test_pattern": "plasma"}`, func(*Settings) {}, 1},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			writeSettingsFile(t, directory, []byte(test.content))

			store := Load(directory)

			expect(t, store.Current(), with(test.change))
			if len(store.Warnings()) != test.wantWarnings {
				t.Fatalf("warnings = %q, want %d of them", store.Warnings(), test.wantWarnings)
			}
			if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName}) {
				t.Fatalf("directory holds %v: a file with one bad field must not be moved aside", names)
			}
			patch(t, store, `{"brightness": 77}`)
			if warnings := Load(directory).Warnings(); len(warnings) != 0 {
				t.Fatalf("the file this version saved gave warnings: %q", warnings)
			}
		})
	}
}

func TestFieldsWrittenByANewerVersionSurviveASaveByThisOne(t *testing.T) {
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{
		"brightness": 40,
		"photos": {"overlay": "clock", "zoom": {"slow": true}},
		"night": {"from": "22:00", "dim": true, "levels": [1, 2, 3]},
		"schema": 2,
		"nothing": null
	}`))

	store := Load(directory)
	if len(store.Warnings()) != 0 {
		t.Fatalf("fields of a newer version caused warnings: %v", store.Warnings())
	}
	patch(t, store, `{"brightness": 41}`)
	// A second start and save, as after rolling back and running for a while
	patch(t, Load(directory), `{"photos": {"overlay": "none"}}`)

	got := readFields(t, directory)
	want := map[string]any{
		"brightness": 41.0,
		"night":      map[string]any{"from": "22:00", "dim": true, "levels": []any{1.0, 2.0, 3.0}},
		"schema":     2.0,
		"nothing":    nil,
	}
	for name, value := range want {
		if stored, present := got[name]; !present || !reflect.DeepEqual(stored, value) {
			t.Errorf("%s is %v (present %t), want %v", name, stored, present, value)
		}
	}
	photos := got["photos"].(map[string]any)
	if photos["overlay"] != "none" || !reflect.DeepEqual(photos["zoom"], map[string]any{"slow": true}) {
		t.Errorf("photos are %v, want the new overlay beside the newer version's zoom", photos)
	}
}

func TestTheForestCanBeChosenAndScheduled(t *testing.T) {
	directory := t.TempDir()
	patch(t, Load(directory), `{"layout": "forest", "schedule": {"enabled": true, "entries": [
		{"from": "20:00", "to": "22:00", "show": "forest", "brightness": 30}]}}`)

	store := Load(directory)
	expect(t, store.Current(), with(func(settings *Settings) {
		settings.Layout = "forest"
		settings.Schedule = Schedule{true, []ScheduleEntry{{"20:00", "22:00", "forest", 30}}}
	}))
	if len(store.Warnings()) != 0 {
		t.Errorf("reading it back gave warnings: %v", store.Warnings())
	}
}

func TestTheQuotesSwitchOfAnOldFileIsDroppedAtTheNextSaveWithoutAWord(t *testing.T) {
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{"clock": {"twenty_four_hour": true, "quote": false, "faces": 2}}`))

	store := Load(directory)
	if len(store.Warnings()) != 0 {
		t.Fatalf("the old file gave warnings: %v", store.Warnings())
	}
	expect(t, store.Current(), with(func(settings *Settings) { settings.Clock.TwentyFourHour = true }))

	patch(t, store, `{"brightness": 41}`)
	want := map[string]any{"twenty_four_hour": true, "faces": 2.0}
	if clock := readFields(t, directory)["clock"]; !reflect.DeepEqual(clock, want) {
		t.Errorf("after a save the clock is %v, want %v", clock, want)
	}
}

func TestTheLayoutsOfAnOldFileTakeTheirNewNamesWithoutAWord(t *testing.T) {
	for stored, want := range map[string]string{"clock-weather": "planets", "photos-info": "photos", "photos": "photos",
		"now-playing": "now-playing"} {
		directory := t.TempDir()
		writeSettingsFile(t, directory, []byte(`{"layout": "`+stored+`", "photos": {"info_every": 7},
			"schedule": {"enabled": true, "entries": [{"from": "07:00", "to": "09:00", "show": "`+stored+`"},
				{"from": "22:30", "to": "07:00", "show": "off"}]}}`))

		store := Load(directory)
		if len(store.Warnings()) != 0 {
			t.Fatalf("the old file gave warnings: %v", store.Warnings())
		}
		expect(t, store.Current(), with(func(settings *Settings) {
			settings.Layout = want
			// Only the layout photos-info heeded the number that every old file holds
			if stored == "photos-info" {
				settings.Photos.InfoEvery = 7
			}
			settings.Schedule = Schedule{true, []ScheduleEntry{{"07:00", "09:00", want, 60}, {"22:30", "07:00", "off", 60}}}
		}))

		patch(t, store, `{"brightness": 41}`)
		if saved := readFields(t, directory); saved["layout"] != want {
			t.Errorf("after a save the file holds the layout %v, want %s", saved["layout"], want)
		}
	}
}

func TestTheEntriesOfAnOldFileGetTheBrightnessTheDisplayHadAndKeepIt(t *testing.T) {
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{"brightness": 35, "schedule": {"enabled": true, "entries": [
		{"from": "07:00", "to": "09:00", "show": "weather"}, {"from": "22:30", "to": "07:00", "show": "off"}]}}`))
	want := with(func(settings *Settings) {
		settings.Brightness = 35
		settings.Schedule = Schedule{true, []ScheduleEntry{
			{"07:00", "09:00", "weather", 35}, {"22:30", "07:00", "off", 35}}}
	})

	store := Load(directory)
	if len(store.Warnings()) != 0 {
		t.Fatalf("the old file gave warnings: %v", store.Warnings())
	}
	expect(t, store.Current(), want)

	patch(t, store, `{"brightness": 80}`)
	want.Brightness = 80
	expect(t, store.Current(), want)
	expect(t, Load(directory).Current(), want)
}

func TestAnEntryThatIsGivenNoBrightnessGetsTheDisplaysOwn(t *testing.T) {
	const morning = `{"from": "07:00", "to": "09:00", "show": "weather"}`
	store := Load(t.TempDir())
	patch(t, store, `{"schedule": {"entries": [`+morning+`]}, "brightness": 25}`)
	want := with(func(settings *Settings) {
		settings.Brightness = 25
		settings.Schedule.Entries = []ScheduleEntry{{"07:00", "09:00", "weather", 25}}
	})
	expect(t, store.Current(), want)
}

func TestTheScreensBetweenThePhotosAreKeptWhereTheOwnerHasThem(t *testing.T) {
	for name, content := range map[string]string{
		"an old schedule that shows them": `{"layout": "clock-weather", "photos": {"info_every": 7},
			"schedule": {"entries": [{"from": "07:00", "to": "09:00", "show": "photos-info"}]}}`,
		"a file of this version": `{"layout": "photos", "planets": {"trails": false}, "photos": {"info_every": 7}}`,
	} {
		directory := t.TempDir()
		writeSettingsFile(t, directory, []byte(content))
		if got := Load(directory).Current().Photos.InfoEvery; got != 7 {
			t.Errorf("%s: they come after %d photos, want 7", name, got)
		}
	}
}

func TestTheMomentOfAnEarlierTimeOffIsForgottenAtTheNext(t *testing.T) {
	directory := t.TempDir()
	store := Load(directory)
	patch(t, store, `{"power": "off"}`)
	patch(t, store, `{"switched_off_at": "2026-06-01T21:00:00Z"}`)
	patch(t, store, `{"brightness": 41}`)
	if store.Current().SwitchedOffAt == nil {
		t.Error("the moment is gone while the panel is still off")
	}
	patch(t, store, `{"power": "on"}`)
	patch(t, store, `{"power": "off"}`)
	if kept := Load(directory).Current(); kept.Power != "off" || kept.SwitchedOffAt != nil {
		t.Errorf("switched off again, the card holds %s since %v", kept.Power, kept.SwitchedOffAt)
	}
}

func TestADateIsAcceptedUpToTodayAnywhereAndTakenAwayWithNull(t *testing.T) {
	store := Load(t.TempDir())
	for _, accepted := range []string{"1900-01-01", "2000-02-29", time.Now().UTC().Format(time.DateOnly)} {
		patch(t, store, `{"special_days": {"birthday": "`+accepted+`"}}`)
		if got := store.Current().SpecialDays.Birthday; got.Format(time.DateOnly) != accepted {
			t.Errorf("%s was kept as %v", accepted, got)
		}
	}
	patch(t, store, `{"special_days": {"birthday": null}}`)
	if got := store.Current().SpecialDays.Birthday; got != nil {
		t.Errorf("the birthday is %v after it was taken away", got)
	}
}

func TestWhatIsWrongWithADateIsSaidWithoutRepeatingIt(t *testing.T) {
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{"special_days": {"birthday": "1234-05-06", "anniversary": "2001-02-30"}}`))
	warnings := strings.Join(Load(directory).Warnings(), " ")
	if warnings == "" || strings.Contains(warnings, "05-06") || strings.Contains(warnings, "02-30") {
		t.Errorf("the log says %q", warnings)
	}
}

func TestAPatchMergesGroupsAndReplacesListsAndThePlaceWhole(t *testing.T) {
	store := Load(t.TempDir())
	patch(t, store, everything)
	before := store.Current()

	patch(t, store, `{"photos": {"order": "ordered"}, "schedule": {"entries": []}, "weather": {"place":
		{"name": "Null", "latitude": 0, "longitude": 0, "timezone": "UTC"}}}`)

	want := everythingChanged()
	want.Photos.Order = "ordered"
	want.Schedule.Entries = []ScheduleEntry{}
	want.Weather.Place = &Place{Name: "Null", Timezone: "UTC"}
	expect(t, store.Current(), want)
	// Whoever still holds the settings from before must not see them change
	expect(t, before, everythingChanged())

	patch(t, store, `{"weather": {"place": null}}`)
	if place := store.Current().Weather.Place; place != nil {
		t.Errorf("the place is %+v after it was taken away", place)
	}
}

func TestAnInvalidPatchIsRefusedNamingTheFieldAndChangesNothing(t *testing.T) {
	entries := func(list string) string { return `{"schedule": {"entries": ` + list + `}}` }
	dimmed := func(brightness string) string {
		return entries(`[{"from": "01:00", "to": "02:00", "show": "photos", "brightness": ` + brightness + `}]`)
	}
	place := func(rest string) string {
		return `{"weather": {"place": {"name": "Here", "latitude": 1, "longitude": 2` + rest + `}}}`
	}
	cases := []struct{ name, patch, wantNamed string }{
		{"no JSON", `brightness=5`, "JSON"},
		{"a list", `[1]`, "JSON"},
		{"null", `null`, "JSON"},
		{"brightness of zero", `{"brightness": 0}`, "brightness"},
		{"brightness above 100", `{"brightness": 101}`, "brightness"},
		{"brightness as text", `{"brightness": "50"}`, "brightness"},
		{"brightness of null", `{"brightness": null}`, "brightness"},
		{"one valid, one invalid", `{"layout": "photos", "brightness": 0}`, "brightness"},
		{"an unknown layout", `{"layout": "aurora"}`, "layout"},
		{"a layout of an older version", `{"layout": "clock-weather"}`, "layout"},
		{"off as the layout", `{"layout": "off"}`, "layout"},
		{"an unknown setting", `{"colour": "red"}`, `"colour"`},
		{"an unknown member of a group", `{"photos": {"zoom": 2}}`, `"photos.zoom"`},
		{"a group named like a member", `{"photos.order": "shuffled"}`, `"photos.order"`},
		{"a group that is a number", `{"photos": 3}`, "photos"},
		{"a group of null", `{"photos": null}`, "photos"},
		{"an interval too short", `{"photos": {"interval_seconds": 4}}`, "photos.interval_seconds"},
		{"an interval too long", `{"photos": {"interval_seconds": 3601}}`, "photos.interval_seconds"},
		{"photos before the other screens below none", `{"photos": {"info_every": -1}}`, "photos.info_every"},
		{"photos before the other screens above 100", `{"photos": {"info_every": 101}}`, "photos.info_every"},
		{"three corners", `{"planets": {"corners": ["date", "none", "none"]}}`, "planets.corners"},
		{"five corners", `{"planets": {"corners": ["date", "none", "none", "none", "none"]}}`, "planets.corners"},
		{"a widget of the books that 0.5.4 would trip over", `{"planets": {"corners": ["date", "books-read", "none", "none"]}}`,
			"planets.corners"},
		{"another widget among those of the books", `{"planets": {"book_corners": ["date", "books-read", "none", "none"]}}`,
			"planets.book_corners"},
		{"a count that is not a yes or a no", `{"garden": {"count_shown": 12}}`, "garden.count_shown"},
		{"corners of null", `{"planets": {"corners": null}}`, "planets.corners"},
		{"a corner of null", `{"planets": {"corners": ["date", null, "none", "none"]}}`, "planets.corners"},
		{"a corner by number", `{"planets": {"corners": [1, 2, 3, 4]}}`, "planets.corners"},
		{"an unknown widget", `{"planets": {"corners": ["date", "tides", "none", "none"]}}`, `"high-low"`},
		{"an unknown view of the planets", `{"planets": {"view": "nebula"}}`, "planets.view"},
		{"a view of the planets in capitals", `{"planets": {"view": "Galaxy"}}`, "planets.view"},
		{"a view of the planets by number", `{"planets": {"view": 1}}`, "planets.view"},
		{"a view of the planets of null", `{"planets": {"view": null}}`, "planets.view"},
		{"a valid switch beside an invalid view", `{"planets": {"trails": true, "view": "nebula"}}`, "planets.view"},
		{"orbits as text", `{"planets": {"orbits": "yes"}}`, "planets.orbits"},
		{"a switch of null", `{"clock": {"twenty_four_hour": null}}`, "clock.twenty_four_hour"},
		{"an unknown forest", `{"forest": {"background": "coral reef"}}`, "forest.background"},
		{"a forest clock outside the panel", `{"forest": {"clock_position": "outside"}}`, `"bottom-right"`},
		{"a forest clock at a place by number", `{"forest": {"clock_position": 1}}`, "forest.clock_position"},
		{"a forest clock of no size", `{"forest": {"clock_size": null}}`, "forest.clock_size"},
		{"a forest clock of an unknown colour", `{"forest": {"clock_color": "Cream"}}`, "forest.clock_color"},
		{"a forest clock shown as text", `{"forest": {"clock_shown": "yes"}}`, "forest.clock_shown"},
		{"seconds as a number", `{"forest": {"clock_seconds": 1}}`, "forest.clock_seconds"},
		{"a date of null", `{"forest": {"clock_date": null}}`, "forest.clock_date"},
		{"the quote of the day", `{"clock": {"quote": true}}`, `"clock.quote"`},
		{"half power", `{"power": "half"}`, "power"},
		{"power of null", `{"power": null}`, "power"},
		{"a day no month has", `{"special_days": {"birthday": "2001-02-29"}}`, "special_days.birthday"},
		{"a date the other way round", `{"special_days": {"birthday": "28-02-2001"}}`, "special_days.birthday"},
		{"a date with a time", `{"special_days": {"anniversary": "2001-02-28T00:00:00Z"}}`, "special_days.anniversary"},
		{"a date as a number", `{"special_days": {"anniversary": 20010228}}`, "special_days.anniversary"},
		{"an empty date", `{"special_days": {"birthday": ""}}`, "special_days.birthday"},
		{"a date before 1900", `{"special_days": {"birthday": "1899-12-31"}}`, "1900"},
		{"a date in the future", `{"special_days": {"anniversary": "2999-01-31"}}`, "future"},
		{"unknown units", `{"weather": {"units": "kelvin"}}`, "weather.units"},
		{"a place without a zone", place(``), "weather.place"},
		{"a place in this computer's zone", place(`, "timezone": "Local"`), "weather.place"},
		{"a place in no zone", place(`, "timezone": "Moon/Tranquility"`), "weather.place"},
		{"a zone that is a path", place(`, "timezone": "../../etc/passwd"`), "weather.place"},
		{"a place off the map", `{"weather": {"place": {"name": "X", "latitude": 91, "longitude": 0, "timezone": "UTC"}}}`,
			"weather.place"},
		{"entries that are no list", entries(`{}`), "schedule.entries"},
		{"an entry at no time", entries(`[{"from": "24:00", "to": "07:00", "show": "off"}]`), "number 1"},
		{"an entry without an end", entries(`[{"from": "22:00", "show": "off"}]`), "number 1"},
		{"an entry of no length", entries(`[{"from": "07:00", "to": "07:00", "show": "off"}]`), "number 1"},
		{"an entry that shows nothing known", entries(`[{"from": "01:00", "to": "02:00", "show": "off"},
			{"from": "07:00", "to": "08:00", "show": "test"}]`), "number 2"},
		{"an entry that shows a layout of an older version", entries(`[{"from": "01:00", "to": "02:00",
			"show": "photos-info"}]`), "number 1"},
		{"an entry with a brightness of zero", dimmed(`0`), "brightness must be a whole number from 1 to 100"},
		{"an entry with a brightness above 100", dimmed(`101`), "number 1: brightness"},
		{"an entry with a brightness as text", dimmed(`"50"`), "number 1: brightness"},
		{"an entry with a brightness that is a fraction", dimmed(`20.5`), "number 1: brightness"},
		{"an entry with a brightness of null", dimmed(`null`), "number 1: brightness"},
		{"thirteen entries", entries(`[` + strings.Repeat(`{"from": "01:00", "to": "02:00", "show": "off"},`, 12) +
			`{"from": "01:00", "to": "02:00", "show": "off"}]`), "schedule.entries"},
		{"a scene that is no pattern", `{"test_pattern": "quote"}`, "test_pattern"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			store := Load(directory)

			err := store.Patch([]byte(test.patch))

			var refused *InvalidError
			if !errors.As(err, &refused) || !strings.Contains(err.Error(), test.wantNamed) {
				t.Fatalf("Patch gave %v, want an InvalidError naming %s", err, test.wantNamed)
			}
			expect(t, store.Current(), Defaults())
			if names := entryNames(t, directory); len(names) != 0 {
				t.Fatalf("a refused change wrote %v", names)
			}
		})
	}
}

func TestAPatchThatChangesNothingDoesNotWriteToTheDisk(t *testing.T) {
	directory := t.TempDir()
	store := Load(directory)

	if err := store.Patch([]byte(`{"brightness": 60}`)); err != nil {
		t.Fatal(err)
	}
	if names := entryNames(t, directory); len(names) != 0 {
		t.Fatalf("a change to the same values wrote %v", names)
	}
}

func TestAFailedSaveLeavesTheOldSettingsCurrent(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	store := Load(directory)
	if err := store.Patch([]byte(`{"clock": {"twenty_four_hour": true}}`)); err != nil {
		t.Fatal(err)
	}

	// The storage goes away underneath the running app
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	err := store.Patch([]byte(`{"music": {"takes_over": false}}`))

	if err == nil {
		t.Fatal("Update reported success although nothing could be written")
	}
	expect(t, store.Current(), with(func(settings *Settings) { settings.Clock.TwentyFourHour = true }))

	// Once the storage is back the same update goes through
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.Patch([]byte(`{"music": {"takes_over": false}}`)); err != nil {
		t.Fatal(err)
	}
	expect(t, Load(directory).Current(), with(func(settings *Settings) {
		settings.Clock.TwentyFourHour, settings.Music.TakesOver = true, false
	}))
}

func TestADirectoryThatCannotBeWrittenStillLoadsAndReportsReadOnly(t *testing.T) {
	notADirectory := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADirectory, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"the directory does not exist":        filepath.Join(t.TempDir(), "absent"),
		"the path is a file, not a directory": notADirectory,
	}

	for name, directory := range cases {
		t.Run(name, func(t *testing.T) {
			store := Load(directory)

			if got := store.Current(); !reflect.DeepEqual(got, Defaults()) {
				t.Fatalf("settings = %+v, want the defaults", got)
			}
			if !store.ReadOnly() {
				t.Fatal("ReadOnly() = false for a directory that cannot take a file")
			}
			if len(store.Warnings()) == 0 {
				t.Fatal("no warning says that settings cannot be saved")
			}
			if err := store.Patch([]byte(`{"music": {"takes_over": false}}`)); err == nil {
				t.Fatal("Update reported success although nothing could be written")
			}
			if got := store.Current(); !reflect.DeepEqual(got, Defaults()) {
				t.Fatalf("settings = %+v after a failed save, want the defaults", got)
			}
		})
	}
}

func TestAReadOnlyDirectoryStillGivesItsStoredSettings(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to a directory whatever its permissions")
	}
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{"brightness": 35, "layout": "photos"}`))
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(directory, 0o755) })

	store := Load(directory)

	stored := with(func(settings *Settings) { settings.Brightness, settings.Layout = 35, "photos" })
	expect(t, store.Current(), stored)
	if !store.ReadOnly() {
		t.Fatal("ReadOnly() = false for a directory without write permission")
	}
	if err := store.Patch([]byte(`{"music": {"takes_over": false}}`)); err == nil {
		t.Fatal("Update reported success although nothing could be written")
	}
	expect(t, store.Current(), stored)
}

func TestACorruptFileInAReadOnlyDirectoryStillGivesTheDefaults(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes to a directory whatever its permissions")
	}
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{"brightness": 4`))
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(directory, 0o755) })

	store := Load(directory)

	if got := store.Current(); !reflect.DeepEqual(got, Defaults()) {
		t.Fatalf("settings = %+v, want the defaults", got)
	}
	if !store.ReadOnly() {
		t.Fatal("ReadOnly() = false for a directory without write permission")
	}
	if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName}) {
		t.Fatalf("directory holds %v, want the corrupt file left where it is", names)
	}
}

func TestReadersSeeOnlyWholeSettingsWhileChangesAreMade(t *testing.T) {
	store := Load(t.TempDir())
	// Both settings carry the same number, so half a change shows
	both := func(number int) string {
		return fmt.Sprintf(`{"brightness": %d, "photos": {"info_every": %d}}`, number, number)
	}
	patch(t, store, both(1))

	stop := make(chan struct{})
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				if got := store.Current(); got.Brightness != got.Photos.InfoEvery {
					t.Errorf("a reader saw half of a change: %+v", got)
					return
				}
			}
		})
	}

	var writers sync.WaitGroup
	for writer := range 2 {
		writers.Go(func() {
			for change := range 25 {
				if err := store.Patch([]byte(both(1 + writer*25 + change))); err != nil {
					t.Errorf("change: %v", err)
					return
				}
			}
		})
	}
	writers.Wait()
	close(stop)
	readers.Wait()

	expect(t, Load(filepath.Dir(store.path)).Current(), store.Current())
}

func TestAReaderIsNotHeldUpByAChangeInProgress(t *testing.T) {
	store := Load(t.TempDir())
	store.updating.Lock()
	defer store.updating.Unlock()

	read := make(chan Settings, 1)
	go func() { read <- store.Current() }()
	select {
	case <-read:
	case <-time.After(5 * time.Second):
		t.Error("Current() waited for the change to finish")
	}
}

func FuzzLoadNeverFailsWhateverTheFileHolds(f *testing.F) {
	for _, seed := range []string{
		``,
		`{}`,
		everything,
		`{"brightness": "35", "scene": 7, "later": {"a": [1, 2, {"b": null}]}}`,
		`{"brightness": 1e9, "layout": "\ud83d", "photos": {"order": null}}`,
		`{"brightness": 4`,
		`[]`,
		`null`,
		"\x00\xff",
		`{"layout": "photos-info", "planets": {"corners": ["moon", 3]}, "schedule": {"entries": [{"show": "clock-weather"}]}}`,
		`{"photos": {"a": 1}, "photos": [], "Photos": "c", "": 0}`,
		`{"schedule": {"entries": [null, 3, {"from": "01:00"}]}, "weather": {"place": []}}`,
		strings.Repeat(`{"a":`, 200),
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, content []byte) {
		directory := t.TempDir()
		writeSettingsFile(t, directory, content)

		store := Load(directory)

		loaded := store.Current()
		if store.ReadOnly() {
			t.Fatal("file content made the store read-only")
		}
		// What was loaded must be acceptable as a change, savable, and read back clean
		loaded.Brightness = loaded.Brightness%100 + 1
		change, err := json.Marshal(loaded)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Patch(change); err != nil {
			t.Fatalf("Load gave settings that Patch refuses: %v", err)
		}
		reloaded := Load(directory)
		expect(t, reloaded.Current(), loaded)
		if len(reloaded.Warnings()) != 0 {
			t.Fatalf("the file this version saved gave warnings: %v", reloaded.Warnings())
		}
	})
}

func TestWhatThePanelShowsChangesOnACardThatHasStoppedTakingWrites(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	store := Load(directory)
	patch(t, store, `{"power": "off"}`)
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}

	want := with(func(settings *Settings) { settings.Power = "off" })
	for _, step := range []struct {
		change string
		follow func()
	}{
		{`{"power": "on"}`, func() { want.Power = "on" }},
		{`{"brightness": 20}`, func() { want.Brightness = 20 }},
		{`{"layout": "weather", "power": "on"}`, func() { want.Layout = "weather" }},
		{`{"test_pattern": "grey"}`, func() { want.TestPattern = "grey" }},
		{`{"power": "off"}`, func() { want.Power = "off" }},
		{`{"clock": {"twenty_four_hour": true}}`, func() {}},
	} {
		// Twice, because the second time nothing changes and it is still not saved
		for range 2 {
			if err := store.Patch([]byte(step.change)); err == nil {
				t.Fatalf("%s: Patch reported success although nothing could be written", step.change)
			}
		}
		step.follow()
		expect(t, store.Current(), want)
	}
}

func TestACardThatTakesNoChangesDoesNotKeepThePanelDarkAtEveryStart(t *testing.T) {
	directory := t.TempDir()
	patch(t, Load(directory), `{"power": "off", "brightness": 35}`)
	expect(t, loadWithoutWriting(t, directory).Current(), with(func(settings *Settings) { settings.Brightness = 35 }))
}

func TestSwitchingOnAStoredOffIsSavedOnceTheCardTakesWritesAgain(t *testing.T) {
	directory := t.TempDir()
	patch(t, Load(directory), `{"power": "off"}`)
	store := loadWithoutWriting(t, directory)

	patch(t, store, `{"power": "on"}`)
	expect(t, Load(directory).Current(), Defaults())
}

func TestSwitchingOnAgainSavesWhatCouldNotBeSavedTheFirstTime(t *testing.T) {
	parent := t.TempDir()
	directory, elsewhere := filepath.Join(parent, "data"), filepath.Join(parent, "elsewhere")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	store := Load(directory)
	patch(t, store, `{"power": "off"}`)

	if err := os.Rename(directory, elsewhere); err != nil {
		t.Fatal(err)
	}
	if err := store.Patch([]byte(`{"power": "on"}`)); err == nil {
		t.Fatal("Patch reported success although nothing could be written")
	}
	if err := os.Rename(elsewhere, directory); err != nil {
		t.Fatal(err)
	}
	patch(t, store, `{"power": "on"}`)
	expect(t, Load(directory).Current(), Defaults())
}

func TestAScheduleThatChangedMeanwhileIsNotReplaced(t *testing.T) {
	const night = `{"from": "22:30", "to": "07:00", "show": "off"}`
	const noon = `{"from": "12:00", "to": "13:00", "show": "photos"}`
	directory := t.TempDir()
	store := Load(directory)
	patch(t, store, `{"schedule": {"was": [], "entries": [`+night+`]}}`)

	err := store.Patch([]byte(`{"brightness": 20, "schedule": {"was": [], "entries": [` + noon + `]}}`))
	if !errors.Is(err, ErrScheduleChanged) {
		t.Errorf("a change made before another was seen gave %v", err)
	}
	kept := with(func(settings *Settings) {
		settings.Schedule.Entries = []ScheduleEntry{{From: "22:30", To: "07:00", Show: "off", Brightness: 60}}
	})
	expect(t, store.Current(), kept)

	patch(t, store, `{"schedule": {"was": [`+night+`], "entries": [`+night+`,`+noon+`]}}`)
	kept.Schedule.Entries = append(kept.Schedule.Entries,
		ScheduleEntry{From: "12:00", To: "13:00", Show: "photos", Brightness: 60})
	expect(t, Load(directory).Current(), kept)
	if schedule := readFields(t, directory)["schedule"].(map[string]any); len(schedule) != 2 {
		t.Errorf("the file holds the schedule as %v", schedule)
	}
	var refused *InvalidError
	if err := store.Patch([]byte(`{"schedule": {"was": "nothing"}}`)); !errors.As(err, &refused) {
		t.Errorf("a list that is none gave %v", err)
	}
}

// loadWithoutWriting loads the settings while a limit on the size of files stands in for a full disk: a new file can be
// made, and nothing written to it. That stops root as well.
func loadWithoutWriting(t *testing.T, directory string) *Store {
	t.Helper()
	var usual syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &usual); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	defer signal.Reset(syscall.SIGXFSZ)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 0, Max: usual.Max}); err != nil {
		t.Fatal(err)
	}
	store := Load(directory)
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &usual); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestADirectoryThatOnlyTakesEmptyFilesIsReportedReadOnly(t *testing.T) {
	directory := t.TempDir()
	store := loadWithoutWriting(t, directory)

	if !store.ReadOnly() {
		t.Error("ReadOnly() = false for a directory that takes nothing but empty files")
	}
	if names := entryNames(t, directory); len(names) != 0 {
		t.Errorf("the probe left %v behind", names)
	}
}

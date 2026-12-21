package settings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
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

func TestAMissingFileGivesTheDefaultsAndWritesNothing(t *testing.T) {
	directory := t.TempDir()

	store := Load(directory)

	if got := store.Current(); got != (Settings{Brightness: 60, Scene: "startup"}) {
		t.Fatalf("settings = %+v, want brightness 60 and the startup scene", got)
	}
	if store.ReadOnly() || len(store.Warnings()) != 0 {
		t.Fatalf("a first start reported ReadOnly=%v, warnings=%v", store.ReadOnly(), store.Warnings())
	}
	if names := entryNames(t, directory); len(names) != 0 {
		t.Fatalf("Load left %v in the directory", names)
	}
}

func TestAnUpdateIsSavedAndReadBackByTheNextStart(t *testing.T) {
	directory := t.TempDir()

	err := Load(directory).Update(func(settings *Settings) {
		settings.Brightness = 35
		settings.Scene = "clock"
	})
	if err != nil {
		t.Fatal(err)
	}

	store := Load(directory)
	if got := store.Current(); got != (Settings{Brightness: 35, Scene: "clock"}) {
		t.Fatalf("settings after a restart = %+v, want brightness 35 and the clock scene", got)
	}
	if len(store.Warnings()) != 0 {
		t.Fatalf("reading back a saved file gave warnings: %v", store.Warnings())
	}
	if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName}) {
		t.Fatalf("directory holds %v, want only %s", names, FileName)
	}
}

func TestTheFileUsesTheSameFieldNamesAsTheSettingsType(t *testing.T) {
	directory := t.TempDir()
	want := Settings{Brightness: 35, Scene: "clock"}

	if err := Load(directory).Update(func(settings *Settings) { *settings = want }); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(filepath.Join(directory, FileName))
	if err != nil {
		t.Fatal(err)
	}
	var got Settings
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&got); err != nil || got != want {
		t.Fatalf("the file decodes into Settings as %+v (%v), want %+v\n%s", got, err, want, content)
	}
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

			if got := store.Current(); got != Defaults() {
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

			if err := store.Update(func(settings *Settings) { settings.Brightness = 20 }); err != nil {
				t.Fatalf("saving after the corrupt file was moved aside: %v", err)
			}
			if got := Load(directory).Current(); got != (Settings{Brightness: 20, Scene: DefaultScene}) {
				t.Fatalf("settings after saving and restarting = %+v", got)
			}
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

	if got := store.Current(); got != Defaults() {
		t.Fatalf("settings = %+v, want the defaults", got)
	}
	if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName + ".corrupt-1"}) {
		t.Fatalf("directory holds %v, want only the unreadable entry moved aside", names)
	}
	if err := store.Update(func(settings *Settings) { settings.Scene = "clock" }); err != nil {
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
	cases := []struct {
		name         string
		content      string
		want         Settings
		wantWarnings int
	}{
		{"both fields valid", `{"brightness": 35, "scene": "clock"}`, Settings{35, "clock"}, 0},
		{"an empty object", `{}`, Settings{60, "startup"}, 0},
		{"only a brightness", `{"brightness": 35}`, Settings{35, "startup"}, 0},
		{"only a scene", `{"scene": "clock"}`, Settings{60, "clock"}, 0},
		{"brightness as text", `{"brightness": "bright", "scene": "clock"}`, Settings{60, "clock"}, 1},
		{"brightness as a fraction", `{"brightness": 35.5, "scene": "clock"}`, Settings{60, "clock"}, 1},
		{"brightness as null", `{"brightness": null, "scene": "clock"}`, Settings{60, "clock"}, 1},
		{"brightness as an object", `{"brightness": {"day": 80}, "scene": "clock"}`, Settings{60, "clock"}, 1},
		{"brightness beyond any number", `{"brightness": 1e400, "scene": "clock"}`, Settings{60, "clock"}, 1},
		{"brightness above the range is clamped", `{"brightness": 500, "scene": "x"}`, Settings{100, "x"}, 0},
		{"brightness of zero is clamped", `{"brightness": 0, "scene": "clock"}`, Settings{1, "clock"}, 0},
		{"negative brightness is clamped", `{"brightness": -20, "scene": "clock"}`, Settings{1, "clock"}, 0},
		{"scene as a number", `{"brightness": 35, "scene": 7}`, Settings{35, "startup"}, 1},
		{"scene as null", `{"brightness": 35, "scene": null}`, Settings{35, "startup"}, 1},
		{"an empty scene name", `{"brightness": 35, "scene": ""}`, Settings{35, "startup"}, 1},
		{"both fields invalid", `{"brightness": [], "scene": []}`, Settings{60, "startup"}, 2},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			writeSettingsFile(t, directory, []byte(test.content))

			store := Load(directory)

			if got := store.Current(); got != test.want {
				t.Fatalf("settings = %+v, want %+v", got, test.want)
			}
			if len(store.Warnings()) != test.wantWarnings {
				t.Fatalf("warnings = %q, want %d of them", store.Warnings(), test.wantWarnings)
			}
			if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName}) {
				t.Fatalf("directory holds %v: a file with one bad field must not be moved aside", names)
			}
		})
	}
}

func TestFieldsWrittenByANewerVersionSurviveASaveByThisOne(t *testing.T) {
	directory := t.TempDir()
	writeSettingsFile(t, directory, []byte(`{
		"brightness": 40,
		"scene": "clock",
		"location": {"latitude": 51.5, "longitude": -0.12, "zone": "Europe/London"},
		"night": {"from": "22:00", "dim": true, "levels": [1, 2, 3]},
		"schema": 2,
		"nothing": null
	}`))

	store := Load(directory)
	if len(store.Warnings()) != 0 {
		t.Fatalf("fields of a newer version caused warnings: %v", store.Warnings())
	}
	if err := store.Update(func(settings *Settings) { settings.Brightness = 41 }); err != nil {
		t.Fatal(err)
	}
	// A second start and save, as after rolling back and running for a while
	if err := Load(directory).Update(func(settings *Settings) { settings.Scene = "weather" }); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"brightness": 41.0,
		"scene":      "weather",
		"location":   map[string]any{"latitude": 51.5, "longitude": -0.12, "zone": "Europe/London"},
		"night":      map[string]any{"from": "22:00", "dim": true, "levels": []any{1.0, 2.0, 3.0}},
		"schema":     2.0,
		"nothing":    nil,
	}
	if got := readFields(t, directory); !reflect.DeepEqual(got, want) {
		t.Fatalf("file holds\n%v\nwant\n%v", got, want)
	}
}

func TestAnInvalidUpdateIsRefusedAndChangesNothing(t *testing.T) {
	cases := map[string]func(settings *Settings){
		"brightness of zero":       func(settings *Settings) { settings.Brightness = 0 },
		"brightness above 100":     func(settings *Settings) { settings.Brightness = 101 },
		"negative brightness":      func(settings *Settings) { settings.Brightness = -5 },
		"a scene with no name":     func(settings *Settings) { settings.Scene = "" },
		"one valid, one invalid":   func(settings *Settings) { *settings = Settings{0, "clock"} },
		"everything set to zeroes": func(settings *Settings) { *settings = Settings{} },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			store := Load(directory)

			if err := store.Update(change); err == nil {
				t.Fatal("Update accepted the change")
			}
			if got := store.Current(); got != Defaults() {
				t.Fatalf("settings = %+v after a refused update, want the defaults untouched", got)
			}
			if names := entryNames(t, directory); len(names) != 0 {
				t.Fatalf("a refused update wrote %v", names)
			}
		})
	}
}

func TestAnUpdateThatChangesNothingDoesNotWriteToTheDisk(t *testing.T) {
	directory := t.TempDir()
	store := Load(directory)

	if err := store.Update(func(settings *Settings) { settings.Brightness = DefaultBrightness }); err != nil {
		t.Fatal(err)
	}
	if names := entryNames(t, directory); len(names) != 0 {
		t.Fatalf("an update to the same values wrote %v", names)
	}
}

func TestAFailedSaveLeavesTheOldSettingsCurrent(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "app")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	store := Load(directory)
	if err := store.Update(func(settings *Settings) { settings.Brightness = 35 }); err != nil {
		t.Fatal(err)
	}

	// The storage goes away underneath the running app
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	err := store.Update(func(settings *Settings) { settings.Brightness = 90 })

	if err == nil {
		t.Fatal("Update reported success although nothing could be written")
	}
	if got := store.Current(); got != (Settings{Brightness: 35, Scene: DefaultScene}) {
		t.Fatalf("settings = %+v after a failed save, want the last saved ones", got)
	}

	// Once the storage is back the same update goes through
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(settings *Settings) { settings.Brightness = 90 }); err != nil {
		t.Fatal(err)
	}
	if got := Load(directory).Current(); got != (Settings{Brightness: 90, Scene: DefaultScene}) {
		t.Fatalf("settings after the storage returned = %+v", got)
	}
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

			if got := store.Current(); got != Defaults() {
				t.Fatalf("settings = %+v, want the defaults", got)
			}
			if !store.ReadOnly() {
				t.Fatal("ReadOnly() = false for a directory that cannot take a file")
			}
			if len(store.Warnings()) == 0 {
				t.Fatal("no warning says that settings cannot be saved")
			}
			if err := store.Update(func(settings *Settings) { settings.Brightness = 20 }); err == nil {
				t.Fatal("Update reported success although nothing could be written")
			}
			if got := store.Current(); got != Defaults() {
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
	writeSettingsFile(t, directory, []byte(`{"brightness": 35, "scene": "clock"}`))
	if err := os.Chmod(directory, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(directory, 0o755) })

	store := Load(directory)

	if got := store.Current(); got != (Settings{Brightness: 35, Scene: "clock"}) {
		t.Fatalf("settings = %+v, want the stored ones", got)
	}
	if !store.ReadOnly() {
		t.Fatal("ReadOnly() = false for a directory without write permission")
	}
	if err := store.Update(func(settings *Settings) { settings.Brightness = 20 }); err == nil {
		t.Fatal("Update reported success although nothing could be written")
	}
	if got := store.Current(); got != (Settings{Brightness: 35, Scene: "clock"}) {
		t.Fatalf("settings = %+v after a failed save, want the stored ones", got)
	}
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

	if got := store.Current(); got != Defaults() {
		t.Fatalf("settings = %+v, want the defaults", got)
	}
	if !store.ReadOnly() {
		t.Fatal("ReadOnly() = false for a directory without write permission")
	}
	if names := entryNames(t, directory); !reflect.DeepEqual(names, []string{FileName}) {
		t.Fatalf("directory holds %v, want the corrupt file left where it is", names)
	}
}

func TestReadersSeeOnlyWholeSettingsWhileUpdatesRun(t *testing.T) {
	store := Load(t.TempDir())
	sceneFor := func(brightness int) string { return fmt.Sprintf("scene-%d", brightness) }
	err := store.Update(func(settings *Settings) { settings.Scene = sceneFor(settings.Brightness) })
	if err != nil {
		t.Fatal(err)
	}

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
				if got := store.Current(); got.Scene != sceneFor(got.Brightness) {
					t.Errorf("a reader saw half of an update: %+v", got)
					return
				}
			}
		})
	}

	var writers sync.WaitGroup
	for writer := range 2 {
		writers.Go(func() {
			for update := range 25 {
				brightness := 1 + writer*25 + update
				err := store.Update(func(settings *Settings) {
					settings.Brightness = brightness
					settings.Scene = sceneFor(brightness)
				})
				if err != nil {
					t.Errorf("update: %v", err)
					return
				}
			}
		})
	}
	writers.Wait()
	close(stop)
	readers.Wait()

	if got := store.Current(); got.Scene != sceneFor(got.Brightness) {
		t.Fatalf("final settings are torn: %+v", got)
	}
	if got := Load(filepath.Dir(store.path)).Current(); got != store.Current() {
		t.Fatalf("the file holds %+v but the store holds %+v", got, store.Current())
	}
}

func TestAReaderIsNotHeldUpByAnUpdateInProgress(t *testing.T) {
	store := Load(t.TempDir())
	inside := make(chan struct{})
	release := make(chan struct{})

	finished := make(chan error, 1)
	go func() {
		finished <- store.Update(func(settings *Settings) {
			close(inside)
			<-release
			settings.Brightness = 20
		})
	}()
	<-inside

	read := make(chan Settings, 1)
	go func() { read <- store.Current() }()

	select {
	case got := <-read:
		if got != Defaults() {
			t.Errorf("settings during an unfinished update = %+v, want the old ones", got)
		}
	case <-time.After(5 * time.Second):
		t.Error("Current() waited for the update to finish")
	}

	close(release)
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
	if got := store.Current(); got.Brightness != 20 {
		t.Fatalf("settings after the update = %+v, want brightness 20", got)
	}
}

func FuzzLoadNeverFailsWhateverTheFileHolds(f *testing.F) {
	for _, seed := range []string{
		``,
		`{}`,
		`{"brightness": 35, "scene": "clock"}`,
		`{"brightness": "35", "scene": 7, "later": {"a": [1, 2, {"b": null}]}}`,
		`{"brightness": 1e9, "scene": "\ud83d"}`,
		`{"brightness": 4`,
		`[]`,
		`null`,
		"\x00\xff",
		`{"scene": "a", "scene": "b", "Scene": "c", "": 0}`,
		strings.Repeat(`{"a":`, 200),
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, content []byte) {
		directory := t.TempDir()
		writeSettingsFile(t, directory, content)

		store := Load(directory)

		loaded := store.Current()
		if err := loaded.validate(); err != nil {
			t.Fatalf("Load gave settings it would itself refuse: %v", err)
		}
		if store.ReadOnly() {
			t.Fatal("file content made the store read-only")
		}

		// What was loaded must be savable, and what was saved must read back clean
		want := Settings{Brightness: loaded.Brightness%100 + 1, Scene: loaded.Scene + "!"}
		if err := store.Update(func(settings *Settings) { *settings = want }); err != nil {
			t.Fatalf("Update after loading: %v", err)
		}
		reloaded := Load(directory)
		if got := reloaded.Current(); got != want {
			t.Fatalf("settings after saving and reloading = %+v, want %+v", got, want)
		}
		if len(reloaded.Warnings()) != 0 {
			t.Fatalf("the file this version saved gave warnings: %v", reloaded.Warnings())
		}
	})
}

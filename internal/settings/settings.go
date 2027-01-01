// Package settings keeps what the owner chose, in settings.json in the app's data directory.
//
// The device cannot be opened up or logged into, so nothing stored there may ever stop the app from
// starting: whatever the file holds, Load answers with usable settings.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	// FileName is the settings file inside the data directory.
	FileName = "settings.json"

	// A real settings file is a few kilobytes. The limit keeps a file that damage has made enormous
	// from being read into the little memory the device has.
	maximumFileBytes = 1 << 20

	// More than the settings take with a full schedule
	probeBytes = 16 << 10
)

// Settings is everything the owner can choose, in the shape of the API and of the file. Readers share what
// the place and the entries point at, so a value is never modified.
type Settings struct {
	// Brightness is the panel brightness in percent, 1 to 100.
	Brightness int `json:"brightness"`
	// Layout is what the display shows: "planets", "weather", "forest", "garden", "photos" or "now-playing".
	Layout string `json:"layout"`
	// Power is "on", or "off" for a panel that was switched off by hand. The app switches it back on at the
	// schedule's next change.
	Power string `json:"power"`
	// SwitchedOffAt is when the app noted that the panel had been switched off by hand, for the changes of the
	// schedule that pass while the app is not running. It means nothing while Power is "on".
	SwitchedOffAt *time.Time `json:"switched_off_at"`

	Planets     Planets     `json:"planets"`
	Forest      Forest      `json:"forest"`
	Garden      Garden      `json:"garden"`
	Photos      Photos      `json:"photos"`
	Clock       Clock       `json:"clock"`
	Weather     Weather     `json:"weather"`
	Music       Music       `json:"music"`
	Schedule    Schedule    `json:"schedule"`
	SpecialDays SpecialDays `json:"special_days"`
	// TestPattern is the scene that overrides everything during the hardware acceptance run, or empty.
	TestPattern string `json:"test_pattern"`
}

// Planets is how the solar-system clock looks.
type Planets struct {
	// View is what turns in the middle of it, one of PlanetsViews. The galaxy has neither orbits nor trails.
	View   string `json:"view"`
	Orbits bool   `json:"orbits"`
	Trails bool   `json:"trails"`
	// Corners is the widget at the top left, the top right, the bottom left and the bottom right.
	Corners [4]scene.Widget `json:"corners"`
	// ChristmasCountdown is the corner that counts the days until Christmas from 30 November to 24 December, one
	// of CountdownCorners. It is kept apart from Corners, which a version that knows no countdown could not read.
	ChristmasCountdown string `json:"christmas_countdown"`
	// BookCorners are the widgets of the books, each in place of the one that Corners has in the same corner. They are
	// kept apart for the same reason: 0.5.4 would lose all four corners over one widget that it does not know.
	BookCorners [4]scene.Widget `json:"book_corners"`
}

// PlanetsViews are what the solar-system clock can show in its middle: the sun and its planets as they stand
// today, or the Milky Way from above.
var PlanetsViews = []string{"planets", "galaxy"}

// CountdownCorners are the places of the Christmas countdown: nowhere, then the corners in the order of
// Planets.Corners.
var CountdownCorners = []string{"none", "top-left", "top-right", "bottom-left", "bottom-right"}

// Forest is how the forest clock looks. Whether its time is in 24 hours is Clock's to say, as everywhere.
type Forest struct {
	// Background is one of scene.ForestBackgrounds.
	Background string `json:"background"`
	// ClockShown is false for the forest alone.
	ClockShown    bool                `json:"clock_shown"`
	ClockPosition scene.ClockPosition `json:"clock_position"`
	ClockSize     scene.ClockSize     `json:"clock_size"`
	ClockColor    scene.ClockColor    `json:"clock_color"`
	ClockSeconds  bool                `json:"clock_seconds"`
	ClockDate     bool                `json:"clock_date"`
}

// Garden is what is written over the garden of the books. The books themselves are in a file of their own.
type Garden struct {
	ClockShown bool `json:"clock_shown"`
	// CountShown writes how many books were finished this year.
	CountShown bool `json:"count_shown"`
}

// Photos is how the slideshow runs.
type Photos struct {
	Overlay         string `json:"overlay"`
	IntervalSeconds int    `json:"interval_seconds"`
	Order           string `json:"order"`
	Transition      string `json:"transition"`
	// InfoEvery is after how many photos the planets and the weather are shown between them, or 0 for never.
	InfoEvery int `json:"info_every"`
}

// Clock is how the time is written.
type Clock struct {
	TwentyFourHour bool `json:"twenty_four_hour"`
}

// Weather is where the weather is for and how it is measured.
type Weather struct {
	// Place is nil until one has been chosen. Its time zone is the display's.
	Place *Place `json:"place"`
	Units string `json:"units"`
}

// Place is somewhere the weather can be shown for.
type Place struct {
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// Music is what music does to the display.
type Music struct {
	TakesOver bool `json:"takes_over"`
}

// Schedule is what the display shows at certain times of day.
type Schedule struct {
	Enabled bool            `json:"enabled"`
	Entries []ScheduleEntry `json:"entries"`
}

// ScheduleEntry shows a layout, or "off", from one HH:MM to another in the display's zone.
type ScheduleEntry struct {
	From string `json:"from"`
	To   string `json:"to"`
	Show string `json:"show"`
	// Brightness is the panel brightness in percent, 1 to 100, while the entry is in force. One that shows "off"
	// has no use for it.
	Brightness int `json:"brightness"`
}

// SpecialDays is which days have a piece of their own. The dates are personal, so nothing may log them.
type SpecialDays struct {
	// Birthday and Anniversary are nil until they have been set.
	Birthday    *Date `json:"birthday"`
	Anniversary *Date `json:"anniversary"`
	Valentines  bool  `json:"valentines"`
	NewYear     bool  `json:"new_year"`
	// ChristmasDecorations is the snow and the lights over every screen on 25 December, and BirthdayDecorations
	// the confetti and the bunting on the day of Birthday.
	ChristmasDecorations bool `json:"christmas_decorations"`
	BirthdayDecorations  bool `json:"birthday_decorations"`
}

// Date is a day of the calendar, at midnight UTC. In JSON it is written like "2006-01-02".
type Date struct{ time.Time }

func (date Date) MarshalJSON() ([]byte, error) { return json.Marshal(date.Format(time.DateOnly)) }

// Defaults returns the settings of a device nobody has configured.
func Defaults() Settings {
	return Settings{
		Brightness: 60,
		Layout:     "planets",
		Power:      "on",
		Planets: Planets{View: "planets", Orbits: true, ChristmasCountdown: "none", Corners: [4]scene.Widget{
			scene.WidgetDate, scene.WidgetTemperature, scene.WidgetWeather, scene.WidgetMoon,
		}},
		Forest: Forest{Background: scene.ForestBackgrounds()[0], ClockShown: true, ClockPosition: scene.ClockBottom,
			ClockSize: scene.ClockMedium, ClockColor: scene.ClockCream},
		Garden:   Garden{ClockShown: true, CountShown: true},
		Photos:   Photos{Overlay: "none", IntervalSeconds: 30, Order: "ordered", Transition: "crossfade"},
		Weather:  Weather{Units: "celsius"},
		Music:    Music{TakesOver: true},
		Schedule: Schedule{Entries: []ScheduleEntry{}},
		SpecialDays: SpecialDays{
			Valentines: true, NewYear: true, ChristmasDecorations: true, BirthdayDecorations: true,
		},
	}
}

// ErrScheduleChanged refuses a change of the schedule that was made from entries which are no longer the current ones.
var ErrScheduleChanged = errors.New("the schedule has changed since")

// scheduleWas is a member that a change may have and that is no setting: the schedule's entries as they were when the
// change was made. The entries are replaced whole, so one phone would otherwise undo what another has just added.
const scheduleWas = "schedule.was"

// InvalidError refuses a change. Its text names the setting that is wrong, as a sentence for the owner.
type InvalidError struct{ reason string }

func (err *InvalidError) Error() string { return err.reason }

func invalid(format string, arguments ...any) error {
	return &InvalidError{fmt.Sprintf(format, arguments...)}
}

// document is a JSON object whose values have not been read yet.
type document map[string]json.RawMessage

func parseDocument(content []byte) (document, error) {
	var parsed document
	if err := json.Unmarshal(content, &parsed); err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, errors.New("it does not hold a JSON object")
	}
	return parsed, nil
}

// Store holds the current settings and writes changes to the disk. Any number of goroutines may read
// while one updates.
type Store struct {
	path     string
	readOnly bool
	warnings []string

	// Readers load this pointer and never take the lock, so a slow write to the SD card cannot hold up
	// the render loop. What it points at is never modified.
	current atomic.Pointer[Settings]

	// updating serialises Patch and guards unsaved and stored.
	updating sync.Mutex
	// unsaved is true while the disk may say something else than the current settings, after a save that failed.
	unsaved bool
	// stored is the file as it was read, with the fields this version does not know. A newer version wrote
	// those, and they are written back so that rolling back and updating again loses nothing.
	stored document
}

// Load reads the settings in the directory. It always succeeds: a missing file gives the defaults, a
// file that cannot be read or understood is moved aside and gives the defaults, and a single bad field
// gives that field's default. Warnings says what, if anything, had to be put right.
func Load(directory string) *Store {
	store := &Store{path: filepath.Join(directory, FileName), stored: document{}}

	settings := store.read()
	store.current.Store(&settings)

	if err := ProbeWritable(directory); err != nil {
		store.readOnly = true
		store.warn("settings cannot be saved: %v", err)
		if settings.Power == "off" {
			// Nobody could change what the card says, so it would keep the panel dark at every start
			settings.Power = "on"
			store.current.Store(&settings)
			// The card still says off, so switching on has to be written once it takes writes again
			store.unsaved = true
		}
	}
	return store
}

// Current returns the settings as of the last successful change. It never blocks.
func (store *Store) Current() Settings {
	return *store.current.Load()
}

// ReadOnly reports whether the data directory refused a write when the settings were loaded, which
// means changes will not be kept.
func (store *Store) ReadOnly() bool {
	return store.readOnly
}

// Warnings lists what Load had to put right or could not do, for the log.
func (store *Store) Warnings() []string {
	return store.warnings
}

// Patch changes the settings that the JSON object names and saves the result. Groups are merged; the place
// and the schedule's entries are replaced whole. A change becomes current only once it is safely on the
// disk: an *InvalidError says which setting is wrong, ErrScheduleChanged that "schedule.was" is not what the entries
// are, any other error that the change could not be saved, and the settings stay as they were. Only what the panel shows
// needs no disk: the power, the brightness, the layout and the test pattern are current until the next start even when
// they could not be saved, or a card that fails would keep a bedroom bright, or the panel dark, for good.
func (store *Store) Patch(patch []byte) error {
	changes, err := parseDocument(patch)
	if err != nil {
		return invalid("The change must be a JSON object holding settings.")
	}

	store.updating.Lock()
	defer store.updating.Unlock()

	previous := store.Current()
	next := previous
	if previous.Power == "on" {
		// It was noted for an earlier time off, and must not pass for the one that this change may begin
		next.SwitchedOffAt = nil
	}
	// In a fixed order, so that a request with two mistakes always names the same one. The brightness comes before the
	// schedule, whose entries take it where they have none of their own.
	for _, name := range slices.Sorted(maps.Keys(changes)) {
		// "photos.order" is how a path is written here, and no name that a request can use
		if strings.Contains(name, ".") {
			return unknown(name)
		}
		if !isGroup(name) {
			if err := change(&next, name, changes[name]); err != nil {
				return err
			}
			continue
		}
		group, err := parseDocument(changes[name])
		if err != nil {
			return invalid("%s must be a group of settings.", name)
		}
		for _, member := range slices.Sorted(maps.Keys(group)) {
			path := name + "." + member
			if path == scheduleWas {
				err = checkSchedule(previous, group[member])
			} else {
				err = change(&next, path, group[member])
			}
			if err != nil {
				return err
			}
		}
	}

	// Saving what is already saved would only wear the SD card
	if !store.unsaved && reflect.DeepEqual(next, previous) {
		return nil
	}
	if err := store.save(next); err != nil {
		shown := previous
		shown.Power, shown.SwitchedOffAt = next.Power, next.SwitchedOffAt
		shown.Brightness, shown.Layout, shown.TestPattern = next.Brightness, next.Layout, next.TestPattern
		store.current.Store(&shown)
		store.unsaved = true
		return fmt.Errorf("settings not saved: %w", err)
	}
	store.current.Store(&next)
	store.unsaved = false
	return nil
}

func checkSchedule(current Settings, was json.RawMessage) error {
	before := Settings{Brightness: current.Brightness}
	if err := change(&before, scheduleEntriesPath, was); err != nil {
		return err
	}
	if !slices.Equal(before.Schedule.Entries, current.Schedule.Entries) {
		return ErrScheduleChanged
	}
	return nil
}

func change(settings *Settings, path string, raw json.RawMessage) error {
	for _, field := range fields {
		if field.path != path {
			continue
		}
		if err := field.set(settings, raw); err != nil {
			return invalid("%s %v.", path, err)
		}
		return nil
	}
	return unknown(path)
}

func unknown(path string) error { return invalid("There is no setting named %q.", path) }

func (store *Store) warn(format string, arguments ...any) {
	store.warnings = append(store.warnings, fmt.Sprintf(format, arguments...))
}

func (store *Store) save(settings Settings) error {
	next := maps.Clone(store.stored)
	for _, field := range fields {
		raw, err := json.Marshal(field.value(&settings))
		if err != nil {
			return err
		}
		if err := next.put(field.path, raw); err != nil {
			return err
		}
	}

	content, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	if err := atomicfile.Write(store.path, append(content, '\n'), 0o644); err != nil {
		return err
	}
	store.stored = next
	return nil
}

// put stores a value under a path of one name, or of a group and a name.
func (stored document) put(path string, raw json.RawMessage) error {
	groupName, name, isGrouped := strings.Cut(path, ".")
	if !isGrouped {
		stored[path] = raw
		return nil
	}
	// read has thrown away every group that is not an object
	group := document{}
	if existing, present := stored[groupName]; present {
		var err error
		if group, err = parseDocument(existing); err != nil {
			return err
		}
	}
	group[name] = raw
	merged, err := json.Marshal(group)
	stored[groupName] = merged
	return err
}

// removedPath is the switch for the quote of the day, which the display no longer has. Unlike a field of a
// newer version it is not written back.
const removedPath = "clock.quote"

// infoEveryPath is after how many photos the other screens come between them.
const infoEveryPath = "photos.info_every"

// hasUnusedInfoEvery reports whether the stored number is only the 5 that earlier versions wrote into every file.
// They heeded it for the layout photos-info alone, and for other owners it would now bring screens between the photos
// that nobody asked for. Every file of this version has the group planets, which theirs lack.
func (stored document) hasUnusedInfoEvery() bool {
	_, isRecent := stored["planets"]
	photosInfo := []byte(`"photos-info"`)
	return !isRecent && !bytes.Contains(stored["layout"], photosInfo) && !bytes.Contains(stored["schedule"], photosInfo)
}

// remove takes out what is stored under the path of a group and a name.
func (stored document) remove(path string) {
	groupName, name, _ := strings.Cut(path, ".")
	group, err := parseDocument(stored[groupName])
	if err != nil {
		// Not there, or no group: read deals with that
		return
	}
	delete(group, name)
	// What was read from JSON can be written as JSON
	stored[groupName], _ = json.Marshal(group)
}

// read returns the stored settings, or the defaults where the file gives none.
func (store *Store) read() Settings {
	settings := Defaults()

	content, err := readLimited(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return settings
	}
	var stored document
	if err == nil {
		stored, err = parseDocument(content)
	}
	if err != nil {
		store.warn("%s is unusable, so the default settings are in use: %v", store.path, err)
		store.moveAside()
		return settings
	}

	stored.remove(removedPath)
	if stored.hasUnusedInfoEvery() {
		stored.remove(infoEveryPath)
	}
	groups := map[string]document{}
	for _, name := range groupNames {
		raw, present := stored[name]
		if !present {
			continue
		}
		group, err := parseDocument(raw)
		if err != nil {
			store.warn("stored %s is not a group of settings; using its defaults", name)
			delete(stored, name)
			continue
		}
		groups[name] = group
	}

	for _, field := range fields {
		from, name := stored, field.path
		if groupName, member, isGrouped := strings.Cut(field.path, "."); isGrouped {
			from, name = groups[groupName], member
		}
		if raw, present := from[name]; present {
			if err := field.recover(&settings, raw); err != nil {
				store.warn("stored %s %v; using %v", field.path, err, describe(field.value(&settings)))
			}
		}
	}
	store.stored = stored
	return settings
}

func describe(value any) string {
	// Every setting can be written as JSON, or save could not work
	text, _ := json.Marshal(value)
	return string(text)
}

func readLimited(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maximumFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maximumFileBytes {
		return nil, fmt.Errorf("it is larger than %d bytes", maximumFileBytes)
	}
	return content, nil
}

// moveAside renames an unusable settings file to settings.json.corrupt-<n>, so that the evidence is
// kept and the next save starts clean.
func (store *Store) moveAside() {
	for number := 1; ; number++ {
		aside := fmt.Sprintf("%s.corrupt-%d", store.path, number)

		if _, err := os.Lstat(aside); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			store.warn("could not move %s aside: %v", store.path, err)
			return
		}

		if err := os.Rename(store.path, aside); err != nil {
			store.warn("could not move %s aside: %v", store.path, err)
			return
		}
		store.warn("moved %s aside to %s", store.path, aside)
		return
	}
}

// ProbeWritable proves the directory takes a new file as large as the settings may be. A full disk still takes
// an empty one.
func ProbeWritable(directory string) error {
	probe, err := os.CreateTemp(directory, ".write-probe-*")
	if err != nil {
		return err
	}
	_, err = probe.Write(make([]byte, probeBytes))
	return errors.Join(err, probe.Close(), os.Remove(probe.Name()))
}

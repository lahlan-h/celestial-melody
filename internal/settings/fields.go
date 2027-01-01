package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	// MaximumScheduleEntries is how many entries the schedule holds.
	MaximumScheduleEntries = 12

	scheduleEntriesPath = "schedule.entries"

	minimumBrightness, maximumBrightness = 1, 100

	maximumPlaceText = 200

	earliestYear = 1900
)

// field is one setting: where it is in the JSON, and what it may be. The errors complete a sentence that
// begins with the path.
type field struct {
	path string
	// set takes a new value, or refuses it and changes nothing.
	set func(settings *Settings, raw json.RawMessage) error
	// recover takes what it can of a stored value, and says what was wrong with the rest.
	recover func(settings *Settings, raw json.RawMessage) error
	value   func(settings *Settings) any
}

var layouts = []string{"planets", "weather", "forest", "garden", "photos", "now-playing"}

// renamedLayouts are the names that files of earlier versions hold, and what took their place. A change has to
// use the new names.
var renamedLayouts = map[string]string{"clock-weather": "planets", "photos-info": "photos"}

var fields = []field{
	// Before the schedule, whose stored entries take it where they have none of their own
	number("brightness", minimumBrightness, maximumBrightness, func(s *Settings) *int { return &s.Brightness }),
	layout(),
	choice("power", []string{"on", "off"}, func(s *Settings) *string { return &s.Power }),
	whole("switched_off_at", func(s *Settings) **time.Time { return &s.SwitchedOffAt }, readMoment),
	choice("planets.view", PlanetsViews, func(s *Settings) *string { return &s.Planets.View }),
	toggle("planets.orbits", func(s *Settings) *bool { return &s.Planets.Orbits }),
	toggle("planets.trails", func(s *Settings) *bool { return &s.Planets.Trails }),
	whole("planets.corners", func(s *Settings) *[4]scene.Widget { return &s.Planets.Corners },
		readCorners(func(widget scene.Widget) bool { return !widget.IsOfBooks() })),
	whole("planets.book_corners", func(s *Settings) *[4]scene.Widget { return &s.Planets.BookCorners },
		readCorners(func(widget scene.Widget) bool { return widget == scene.WidgetNone || widget.IsOfBooks() })),
	choice("planets.christmas_countdown", CountdownCorners,
		func(s *Settings) *string { return &s.Planets.ChristmasCountdown }),
	choice("forest.background", scene.ForestBackgrounds(), func(s *Settings) *string { return &s.Forest.Background }),
	toggle("forest.clock_shown", func(s *Settings) *bool { return &s.Forest.ClockShown }),
	named("forest.clock_position", scene.ClockPositions(),
		func(s *Settings) *scene.ClockPosition { return &s.Forest.ClockPosition }),
	named("forest.clock_size", scene.ClockSizes(), func(s *Settings) *scene.ClockSize { return &s.Forest.ClockSize }),
	named("forest.clock_color", scene.ClockColors(), func(s *Settings) *scene.ClockColor { return &s.Forest.ClockColor }),
	toggle("forest.clock_seconds", func(s *Settings) *bool { return &s.Forest.ClockSeconds }),
	toggle("forest.clock_date", func(s *Settings) *bool { return &s.Forest.ClockDate }),
	toggle("garden.clock_shown", func(s *Settings) *bool { return &s.Garden.ClockShown }),
	toggle("garden.count_shown", func(s *Settings) *bool { return &s.Garden.CountShown }),
	choice("photos.overlay", []string{"none", "clock", "clock-weather"},
		func(s *Settings) *string { return &s.Photos.Overlay }),
	number("photos.interval_seconds", 5, 3600, func(s *Settings) *int { return &s.Photos.IntervalSeconds }),
	choice("photos.order", []string{"ordered", "shuffled"}, func(s *Settings) *string { return &s.Photos.Order }),
	choice("photos.transition", []string{"crossfade", "fade", "cut"},
		func(s *Settings) *string { return &s.Photos.Transition }),
	number(infoEveryPath, 0, 100, func(s *Settings) *int { return &s.Photos.InfoEvery }),
	toggle("clock.twenty_four_hour", func(s *Settings) *bool { return &s.Clock.TwentyFourHour }),
	whole("weather.place", func(s *Settings) **Place { return &s.Weather.Place }, readPlace),
	choice("weather.units", []string{"celsius", "fahrenheit"},
		func(s *Settings) *string { return &s.Weather.Units }),
	toggle("music.takes_over", func(s *Settings) *bool { return &s.Music.TakesOver }),
	toggle("schedule.enabled", func(s *Settings) *bool { return &s.Schedule.Enabled }),
	scheduleEntries(),
	date("special_days.birthday", func(s *Settings) **Date { return &s.SpecialDays.Birthday }),
	date("special_days.anniversary", func(s *Settings) **Date { return &s.SpecialDays.Anniversary }),
	toggle("special_days.valentines", func(s *Settings) *bool { return &s.SpecialDays.Valentines }),
	toggle("special_days.new_year", func(s *Settings) *bool { return &s.SpecialDays.NewYear }),
	toggle("special_days.christmas_decorations",
		func(s *Settings) *bool { return &s.SpecialDays.ChristmasDecorations }),
	toggle("special_days.birthday_decorations",
		func(s *Settings) *bool { return &s.SpecialDays.BirthdayDecorations }),
	choice("test_pattern", append([]string{""}, scene.TestPatterns()...),
		func(s *Settings) *string { return &s.TestPattern }),
}

// groupNames are the settings that hold others.
var groupNames = func() []string {
	var names []string
	for _, field := range fields {
		if name, _, isGrouped := strings.Cut(field.path, "."); isGrouped && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}()

func isGroup(name string) bool { return slices.Contains(groupNames, name) }

// whole is a setting that is either taken as it is or not at all.
func whole[T any](path string, at func(*Settings) *T, read func(raw json.RawMessage) (T, error)) field {
	set := func(settings *Settings, raw json.RawMessage) error {
		value, err := read(raw)
		if err == nil {
			*at(settings) = value
		}
		return err
	}
	return field{path: path, set: set, recover: set, value: func(settings *Settings) any { return *at(settings) }}
}

func errNotWithin(minimum, maximum int) error {
	return fmt.Errorf("must be a whole number from %d to %d", minimum, maximum)
}

func readNumber(raw json.RawMessage, minimum, maximum int) (int, error) {
	value, err := parse[int](raw)
	if err != nil || value < minimum || value > maximum {
		return 0, errNotWithin(minimum, maximum)
	}
	return value, nil
}

func number(path string, minimum, maximum int, at func(*Settings) *int) field {
	setting := whole(path, at, func(raw json.RawMessage) (int, error) { return readNumber(raw, minimum, maximum) })
	setting.recover = func(settings *Settings, raw json.RawMessage) error {
		value, err := parse[int](raw)
		if err != nil {
			return errNotWithin(minimum, maximum)
		}
		// A number outside the range still says which way the owner leant, so it is clamped
		*at(settings) = min(max(value, minimum), maximum)
		return nil
	}
	return setting
}

func errNotAmong(options []string) error { return fmt.Errorf("must be one of %s", quoted(options)) }

func choice(path string, options []string, at func(*Settings) *string) field {
	return whole(path, at, func(raw json.RawMessage) (string, error) {
		value, err := parse[string](raw)
		if err != nil || !slices.Contains(options, value) {
			return "", errNotAmong(options)
		}
		return value, nil
	})
}

// named is a choice whose type reads its own name and refuses any that is not among the options.
func named[T any](path string, options []string, at func(*Settings) *T) field {
	return whole(path, at, func(raw json.RawMessage) (T, error) {
		value, err := parse[T](raw)
		if err != nil {
			return value, errNotAmong(options)
		}
		return value, nil
	})
}

func layout() field {
	at := func(settings *Settings) *string { return &settings.Layout }
	setting := choice("layout", layouts, at)
	setting.recover = func(settings *Settings, raw json.RawMessage) error {
		if stored, err := parse[string](raw); err == nil && renamedLayouts[stored] != "" {
			*at(settings) = renamedLayouts[stored]
			return nil
		}
		return setting.set(settings, raw)
	}
	return setting
}

// readCorners reads four widgets, each of which has to be one that may stand there.
func readCorners(mayStand func(widget scene.Widget) bool) func(raw json.RawMessage) ([4]scene.Widget, error) {
	// Made from the list of widgets, so that it cannot leave one out
	var names []string
	for _, widget := range scene.Widgets() {
		if mayStand(widget) {
			names = append(names, widget.String())
		}
	}
	errNoCorners := fmt.Errorf("must be a list of four, each one of %s", quoted(names))

	return func(raw json.RawMessage) (corners [4]scene.Widget, err error) {
		// Read straight into the four, a list that is too short or too long would pass
		given, err := parse[[]json.RawMessage](raw)
		if err != nil || len(given) != len(corners) {
			return corners, errNoCorners
		}
		for index, raw := range given {
			if corners[index], err = parse[scene.Widget](raw); err != nil || !mayStand(corners[index]) {
				return corners, errNoCorners
			}
		}
		return corners, nil
	}
}

func quoted(options []string) string {
	texts := make([]string, len(options))
	for index, option := range options {
		texts[index] = fmt.Sprintf("%q", option)
	}
	return strings.Join(texts, ", ")
}

func toggle(path string, at func(*Settings) *bool) field {
	return whole(path, at, func(raw json.RawMessage) (bool, error) {
		value, err := parse[bool](raw)
		if err != nil {
			return false, errors.New("must be true or false")
		}
		return value, nil
	})
}

// date is a day that has been, or null for none.
func date(path string, at func(*Settings) **Date) field {
	setting := whole(path, at, func(raw json.RawMessage) (*Date, error) {
		value, err := readDate(raw)
		// Where the day begins first it is up to fourteen hours ahead of UTC
		if err == nil && value != nil && value.After(time.Now().UTC().Add(14*time.Hour)) {
			return nil, errors.New("must not be in the future")
		}
		return value, err
	})
	// The clock may not have been set yet when the file is read, and a date that was accepted once has been
	setting.recover = whole(path, at, readDate).set
	return setting
}

func readDate(raw json.RawMessage) (*Date, error) {
	if string(raw) == "null" {
		return nil, nil
	}
	text, err := parse[string](raw)
	if err != nil {
		return nil, errNoDate
	}
	day, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return nil, errNoDate
	}
	if day.Year() < earliestYear {
		return nil, fmt.Errorf("must be in the year %d or later", earliestYear)
	}
	return &Date{day}, nil
}

func readMoment(raw json.RawMessage) (*time.Time, error) {
	var moment *time.Time
	if err := json.Unmarshal(raw, &moment); err != nil {
		return nil, errors.New("must be a moment such as 2001-02-28T21:00:00Z, or null")
	}
	return moment, nil
}

// errNoDate does not repeat what was given, because these errors reach the log.
var errNoDate = errors.New("must be a date such as 2001-02-28, or null")

// parse reads a value that must be there: null is no value of any setting but the place, the dates and
// the moment of switching off.
func parse[T any](raw json.RawMessage) (value T, err error) {
	var pointer *T
	if err := json.Unmarshal(raw, &pointer); err != nil {
		return value, err
	}
	if pointer == nil {
		return value, errors.New("is null")
	}
	return *pointer, nil
}

func readPlace(raw json.RawMessage) (*Place, error) {
	if string(raw) == "null" {
		return nil, nil
	}
	// Without its coordinates a place would quietly be the one in the sea at 0, 0
	given, err := parse[struct {
		Name      string   `json:"name"`
		Region    string   `json:"region"`
		Country   string   `json:"country"`
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
		Timezone  string   `json:"timezone"`
	}](raw)
	if err != nil || given.Latitude == nil || given.Longitude == nil {
		return nil, errors.New("must be a place with a name, a latitude, a longitude and a timezone")
	}
	if given.Name == "" {
		return nil, errors.New("needs a name")
	}
	for _, text := range []string{given.Name, given.Region, given.Country} {
		if utf8.RuneCountInString(text) > maximumPlaceText {
			return nil, errors.New("has a name that is too long")
		}
	}
	if *given.Latitude < -90 || *given.Latitude > 90 || *given.Longitude < -180 || *given.Longitude > 180 {
		return nil, errors.New("has coordinates that are not on Earth")
	}
	// "" and "Local" are names Go gives to zones that depend on the computer
	if given.Timezone == "" || given.Timezone == "Local" {
		return nil, errors.New("needs a timezone")
	}
	if _, err := time.LoadLocation(given.Timezone); err != nil {
		return nil, errors.New("has a timezone the display doesn't know")
	}
	return &Place{
		Name: given.Name, Region: given.Region, Country: given.Country,
		Latitude: *given.Latitude, Longitude: *given.Longitude, Timezone: given.Timezone,
	}, nil
}

func scheduleEntries() field {
	at := func(settings *Settings) *[]ScheduleEntry { return &settings.Schedule.Entries }
	tooMany := fmt.Errorf("can hold at most %d", MaximumScheduleEntries)

	readAll := func(raw json.RawMessage) ([]json.RawMessage, error) {
		all, err := parse[[]json.RawMessage](raw)
		if err != nil {
			return nil, errors.New("must be a list")
		}
		return all, nil
	}
	set := func(settings *Settings, raw json.RawMessage) error {
		all, err := readAll(raw)
		if err != nil {
			return err
		}
		if len(all) > MaximumScheduleEntries {
			return tooMany
		}
		entries := make([]ScheduleEntry, len(all))
		for index, raw := range all {
			if entries[index], err = readEntry(raw, nil, settings.Brightness); err != nil {
				return fmt.Errorf("has a mistake in number %d: %w", index+1, err)
			}
		}
		*at(settings) = entries
		return nil
	}
	// One entry that cannot be used is no reason to lose the others
	recoverUsable := func(settings *Settings, raw json.RawMessage) error {
		all, err := readAll(raw)
		if err != nil {
			return err
		}
		entries := []ScheduleEntry{}
		var problem error
		for index, raw := range all {
			entry, err := readEntry(raw, renamedLayouts, settings.Brightness)
			switch {
			case err != nil:
				problem = errors.Join(problem, fmt.Errorf("has a mistake in number %d: %w", index+1, err))
			case len(entries) == MaximumScheduleEntries:
				problem = tooMany
			default:
				entries = append(entries, entry)
			}
		}
		*at(settings) = entries
		return problem
	}
	return field{path: scheduleEntriesPath, set: set, recover: recoverUsable,
		value: func(settings *Settings) any { return *at(settings) }}
}

var timeOfDay = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// readEntry reads an entry, in which a layout may have one of the renamed names. An entry without a brightness is
// from a version whose entries had none, or from a page of its dashboard that is still open. It gets the display's
// own, at which it was shown there.
func readEntry(raw json.RawMessage, renamed map[string]string, displayBrightness int) (ScheduleEntry, error) {
	given, err := parse[struct {
		ScheduleEntry
		Brightness json.RawMessage `json:"brightness"`
	}](raw)
	entry := given.ScheduleEntry
	if name, isRenamed := renamed[entry.Show]; isRenamed {
		entry.Show = name
	}
	switch {
	case err != nil:
		return entry, errors.New("it must have a from, a to and a show")
	case !timeOfDay.MatchString(entry.From):
		return entry, errors.New("from must be a time such as 22:30")
	case !timeOfDay.MatchString(entry.To):
		return entry, errors.New("to must be a time such as 07:00")
	case entry.From == entry.To:
		// It would mean the whole day, which with "off" is a display that never comes on again
		return entry, errors.New("from and to must be different times")
	case entry.Show != "off" && !slices.Contains(layouts, entry.Show):
		return entry, fmt.Errorf("show must be one of %s", quoted(append([]string{"off"}, layouts...)))
	}
	if given.Brightness == nil {
		entry.Brightness = displayBrightness
		return entry, nil
	}
	if entry.Brightness, err = readNumber(given.Brightness, minimumBrightness, maximumBrightness); err != nil {
		return entry, fmt.Errorf("brightness %w", err)
	}
	return entry, nil
}

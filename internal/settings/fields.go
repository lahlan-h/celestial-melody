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

	maximumPlaceText = 200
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

var layouts = []string{"photos", "photos-info", "clock-weather", "now-playing"}

var fields = []field{
	number("brightness", 1, 100, func(s *Settings) *int { return &s.Brightness }),
	choice("layout", layouts, func(s *Settings) *string { return &s.Layout }),
	choice("photos.overlay", []string{"none", "clock", "clock-weather"},
		func(s *Settings) *string { return &s.Photos.Overlay }),
	number("photos.interval_seconds", 5, 3600, func(s *Settings) *int { return &s.Photos.IntervalSeconds }),
	choice("photos.order", []string{"ordered", "shuffled"}, func(s *Settings) *string { return &s.Photos.Order }),
	choice("photos.transition", []string{"crossfade", "fade", "cut"},
		func(s *Settings) *string { return &s.Photos.Transition }),
	number("photos.info_every", 1, 100, func(s *Settings) *int { return &s.Photos.InfoEvery }),
	toggle("clock.twenty_four_hour", func(s *Settings) *bool { return &s.Clock.TwentyFourHour }),
	toggle("clock.quote", func(s *Settings) *bool { return &s.Clock.Quote }),
	whole("weather.place", func(s *Settings) **Place { return &s.Weather.Place }, readPlace),
	choice("weather.units", []string{"celsius", "fahrenheit"},
		func(s *Settings) *string { return &s.Weather.Units }),
	toggle("music.takes_over", func(s *Settings) *bool { return &s.Music.TakesOver }),
	toggle("schedule.enabled", func(s *Settings) *bool { return &s.Schedule.Enabled }),
	scheduleEntries(),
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

func number(path string, minimum, maximum int, at func(*Settings) *int) field {
	problem := fmt.Errorf("must be a whole number from %d to %d", minimum, maximum)
	setting := whole(path, at, func(raw json.RawMessage) (int, error) {
		value, err := parse[int](raw)
		if err != nil || value < minimum || value > maximum {
			return 0, problem
		}
		return value, nil
	})
	setting.recover = func(settings *Settings, raw json.RawMessage) error {
		value, err := parse[int](raw)
		if err != nil {
			return problem
		}
		// A number outside the range still says which way the owner leant, so it is clamped
		*at(settings) = min(max(value, minimum), maximum)
		return nil
	}
	return setting
}

func choice(path string, options []string, at func(*Settings) *string) field {
	return whole(path, at, func(raw json.RawMessage) (string, error) {
		value, err := parse[string](raw)
		if err != nil || !slices.Contains(options, value) {
			return "", fmt.Errorf("must be one of %s", quoted(options))
		}
		return value, nil
	})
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

// parse reads a value that must be there: null is no value of any setting but the place.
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
	setting := whole("schedule.entries", at, func(raw json.RawMessage) ([]ScheduleEntry, error) {
		all, err := readAll(raw)
		if err != nil {
			return nil, err
		}
		if len(all) > MaximumScheduleEntries {
			return nil, tooMany
		}
		entries := make([]ScheduleEntry, len(all))
		for index, raw := range all {
			if entries[index], err = readEntry(raw); err != nil {
				return nil, fmt.Errorf("has a mistake in number %d: %w", index+1, err)
			}
		}
		return entries, nil
	})
	// One entry that cannot be used is no reason to lose the others
	setting.recover = func(settings *Settings, raw json.RawMessage) error {
		all, err := readAll(raw)
		if err != nil {
			return err
		}
		entries := []ScheduleEntry{}
		var problem error
		for index, raw := range all {
			entry, err := readEntry(raw)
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
	return setting
}

var timeOfDay = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

func readEntry(raw json.RawMessage) (ScheduleEntry, error) {
	entry, err := parse[ScheduleEntry](raw)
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
	return entry, nil
}

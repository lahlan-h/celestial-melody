// Package sky names the kinds of weather the display can show. The weather service's codes are
// turned into these, the panel draws one picture for each, and the dashboard asks for them by name.
package sky

import "fmt"

// Condition is one kind of weather.
type Condition uint8

const (
	Clear Condition = iota
	PartlyCloudy
	Cloudy
	Fog
	Drizzle
	Rain
	HeavyRain
	Sleet
	Snow
	Thunderstorm
)

var names = [...]string{
	Clear:        "clear",
	PartlyCloudy: "partly-cloudy",
	Cloudy:       "cloudy",
	Fog:          "fog",
	Drizzle:      "drizzle",
	Rain:         "rain",
	HeavyRain:    "heavy-rain",
	Sleet:        "sleet",
	Snow:         "snow",
	Thunderstorm: "thunderstorm",
}

// All lists every condition, in the order above.
func All() []Condition {
	all := make([]Condition, len(names))
	for index := range names {
		all[index] = Condition(index)
	}
	return all
}

// String returns the name used in the API and in file names, such as "partly-cloudy".
func (condition Condition) String() string {
	if int(condition) < len(names) {
		return names[condition]
	}
	return fmt.Sprintf("condition-%d", condition)
}

// Parse returns the condition of that name.
func Parse(name string) (Condition, error) {
	for index, known := range names {
		if known == name {
			return Condition(index), nil
		}
	}
	return 0, fmt.Errorf("there is no weather condition named %q", name)
}

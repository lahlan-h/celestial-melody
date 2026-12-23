package weather

import (
	"fmt"
	"math"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	// staleAfter is the age from which the dashboard says that the forecast is old, and from which the
	// current weather is read from the hourly forecast.
	staleAfter = 90 * time.Minute
	// tooOldAfter is the age from which the panel shows no weather.
	tooOldAfter = 12 * time.Hour

	// hoursShown is the present hour and a whole day after it.
	hoursShown = 25

	kilometresPerMile = 1.609344
)

// View is the weather as the dashboard is given it, in the units the owner chose.
type View struct {
	Place     *Place       `json:"place"`
	Units     string       `json:"units"`
	WindUnit  string       `json:"wind_unit"`
	FetchedAt *time.Time   `json:"fetched_at"`
	Stale     bool         `json:"stale"`
	Error     string       `json:"error"`
	Current   *CurrentView `json:"current"`
	Hourly    []HourView   `json:"hourly"`
	Daily     []DayView    `json:"daily"`
}

// CurrentView is the weather now.
type CurrentView struct {
	Condition   string  `json:"condition"`
	IsDay       bool    `json:"is_day"`
	Description string  `json:"description"`
	Temperature float64 `json:"temperature"`
	FeelsLike   float64 `json:"feels_like"`
	Humidity    int     `json:"humidity"`
	WindSpeed   int     `json:"wind_speed"`
}

// HourView is one of the coming hours.
type HourView struct {
	Time                time.Time `json:"time"`
	Condition           string    `json:"condition"`
	IsDay               bool      `json:"is_day"`
	Temperature         float64   `json:"temperature"`
	PrecipitationChance int       `json:"precipitation_chance"`
}

// DayView is today or one of the coming days. Sunrise and Sunset are nil while the sun stays up or down.
type DayView struct {
	Date                string     `json:"date"`
	Condition           string     `json:"condition"`
	High                float64    `json:"high"`
	Low                 float64    `json:"low"`
	PrecipitationChance int        `json:"precipitation_chance"`
	Sunrise             *time.Time `json:"sunrise"`
	Sunset              *time.Time `json:"sunset"`
}

// snapshot is a forecast and the moment it is looked at.
type snapshot struct {
	*forecast
	// moment is the time now, as well as it is known.
	moment time.Time
	age    time.Duration
}

// isStale also holds for a forecast from the future: the clock has not been set yet, so its age is
// unknown.
func (s snapshot) isStale() bool { return s.age < 0 || s.age >= staleAfter }

func (s snapshot) isTooOld() bool { return s.age < 0 || s.age >= tooOldAfter }

// now returns the current weather. The service's own reading serves while it is fresh; after that the
// forecast made for this hour is nearer the truth. It is false once the forecast has run out.
func (s snapshot) now() (conditions, bool) {
	if !s.isStale() {
		return s.current, true
	}
	hours := s.hoursFrom(s.moment)
	if len(hours) == 0 {
		return conditions{}, false
	}
	return hours[0].conditions, true
}

// panel returns the weather for the panel, or nil when there is none worth showing.
func (s snapshot) panel() *scene.Weather {
	current, known := s.now()
	days := s.daysFrom(s.moment)
	if s.isTooOld() || !known || len(days) == 0 {
		return nil
	}

	return days[0].panel(current.code, s.isDay(s.moment), current.temperature)
}

// hourAhead returns the weather of the coming hour that begins at the moment given, or nil when the dashboard is
// given no such hour.
func (s snapshot) hourAhead(start time.Time) *scene.Weather {
	hours := s.hoursFrom(s.moment)
	for ahead, next := range hours[:min(len(hours), hoursShown)] {
		if ahead == 0 || !next.start.Equal(start) {
			continue
		}
		days := s.daysFrom(start)
		if len(days) == 0 {
			return nil
		}
		weather := days[0].panel(next.code, s.isDay(start), next.temperature)
		weather.Ahead = fmt.Sprintf("+%dh", ahead)
		return weather
	}
	return nil
}

// dayAhead returns the weather of the coming day of that date at its warmest, or nil when there is none.
func (s snapshot) dayAhead(date string) *scene.Weather {
	days := s.daysFrom(s.moment)
	for index, next := range days {
		if index == 0 || next.date != date {
			continue
		}
		weather := next.panel(next.code, true, next.high)
		weather.Ahead = fmt.Sprintf("+%dd", daysBetween(days[0].date, date))
		return weather
	}
	return nil
}

// daysBetween counts by the calendar, because a day the service has no numbers for is left out of the forecast.
func daysBetween(from, to string) int {
	// The dates are the forecast's own, so they can be read
	first, _ := time.Parse(dateLayout, from)
	last, _ := time.Parse(dateLayout, to)
	return int(last.Sub(first) / (24 * time.Hour))
}

// panel puts weather of this day in the panel's terms.
func (d day) panel(code int, isDay bool, temperature float64) *scene.Weather {
	weather := &scene.Weather{
		Condition:   kindOf(code).condition,
		IsDay:       isDay,
		Temperature: temperature,
		High:        d.high,
		Low:         d.low,
	}
	if d.sunRisesAndSets() {
		weather.Sunrise, weather.Sunset = d.sunrise, d.sunset
	}
	return weather
}

// fill puts the forecast into the dashboard's view.
func (s snapshot) fill(view *View, fahrenheit bool) {
	fetchedAt := s.fetchedAt.In(s.zone).Truncate(time.Second)
	view.FetchedAt = &fetchedAt
	view.Stale = s.isStale()

	temperature, speed := metric, metric
	if fahrenheit {
		temperature, speed = toFahrenheit, toMiles
	}

	if current, known := s.now(); known {
		kind := kindOf(current.code)
		view.Current = &CurrentView{
			Condition:   kind.condition.String(),
			IsDay:       s.isDay(s.moment),
			Description: kind.words,
			Temperature: tenths(temperature(current.temperature)),
			FeelsLike:   tenths(temperature(current.feelsLike)),
			Humidity:    whole(current.humidity),
			WindSpeed:   whole(speed(current.windSpeed)),
		}
	}
	hours := s.hoursFrom(s.moment)
	for _, next := range hours[:min(len(hours), hoursShown)] {
		view.Hourly = append(view.Hourly, HourView{
			Time:                next.start,
			Condition:           kindOf(next.code).condition.String(),
			IsDay:               s.isDay(next.start),
			Temperature:         tenths(temperature(next.temperature)),
			PrecipitationChance: next.precipitationChance,
		})
	}
	for _, next := range s.daysFrom(s.moment) {
		shown := DayView{
			Date:                next.date,
			Condition:           kindOf(next.code).condition.String(),
			High:                tenths(temperature(next.high)),
			Low:                 tenths(temperature(next.low)),
			PrecipitationChance: next.precipitationChance,
		}
		if next.sunRisesAndSets() {
			shown.Sunrise, shown.Sunset = &next.sunrise, &next.sunset
		}
		view.Daily = append(view.Daily, shown)
	}
}

func metric(value float64) float64 { return value }

func toFahrenheit(celsius float64) float64 { return celsius*9/5 + 32 }

func toMiles(kilometres float64) float64 { return kilometres / kilometresPerMile }

func tenths(value float64) float64 { return math.Round(value*10) / 10 }

func whole(value float64) int { return int(math.Round(value)) }

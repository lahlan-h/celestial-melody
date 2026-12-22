package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

const dateLayout = "2006-01-02"

// forecast is one answer of the service, in Celsius and km/h. It is never changed once it is shared.
type forecast struct {
	fetchedAt time.Time
	zone      *time.Location
	current   conditions
	// hours and days are in order of time; hours are one hour apart except where the service left a gap.
	hours []hour
	days  []day
}

// conditions is the weather at one moment.
type conditions struct {
	code          int
	temperature   float64
	feelsLike     float64
	humidity      float64
	windSpeed     float64
	windDirection float64
}

type hour struct {
	conditions
	start time.Time
	// precipitationChance is for the hour that follows start, in percent.
	precipitationChance int
}

type day struct {
	// date is the calendar date at the place, as 2006-01-02.
	date                string
	code                int
	high, low           float64
	precipitationChance int
	sunrise, sunset     time.Time
}

// sunRisesAndSets is false in the polar night and the polar day. The service gives those as a day of no
// length and as one from midnight to midnight.
func (d day) sunRisesAndSets() bool {
	length := d.sunset.Sub(d.sunrise)
	return length > 0 && length < 24*time.Hour
}

// answer is the service's JSON. A pointer is a value the service may leave null.
type answer struct {
	UTCOffsetSeconds int    `json:"utc_offset_seconds"`
	Timezone         string `json:"timezone"`

	Current struct {
		Code          *float64 `json:"weather_code"`
		Temperature   *float64 `json:"temperature_2m"`
		FeelsLike     *float64 `json:"apparent_temperature"`
		Humidity      *float64 `json:"relative_humidity_2m"`
		WindSpeed     *float64 `json:"wind_speed_10m"`
		WindDirection *float64 `json:"wind_direction_10m"`
	} `json:"current"`

	Hourly struct {
		Time                []int64    `json:"time"`
		Code                []*float64 `json:"weather_code"`
		Temperature         []*float64 `json:"temperature_2m"`
		FeelsLike           []*float64 `json:"apparent_temperature"`
		Humidity            []*float64 `json:"relative_humidity_2m"`
		WindSpeed           []*float64 `json:"wind_speed_10m"`
		WindDirection       []*float64 `json:"wind_direction_10m"`
		PrecipitationChance []*float64 `json:"precipitation_probability"`
	} `json:"hourly"`

	Daily struct {
		Time                []int64    `json:"time"`
		Code                []*float64 `json:"weather_code"`
		High                []*float64 `json:"temperature_2m_max"`
		Low                 []*float64 `json:"temperature_2m_min"`
		PrecipitationChance []*float64 `json:"precipitation_probability_max"`
		Sunrise             []int64    `json:"sunrise"`
		Sunset              []int64    `json:"sunset"`
	} `json:"daily"`
}

// decodeForecast reads an answer of the service, fresh or from the cache. An hour or a day the service
// has no numbers for is left out; anything else that is missing makes the whole answer an error.
func decodeForecast(content []byte) (*forecast, error) {
	var raw answer
	if err := json.Unmarshal(content, &raw); err != nil {
		return nil, err
	}
	decoded := &forecast{zone: zoneOf(raw)}

	current := raw.Current
	now, complete := conditionsOf(current.Code, current.Temperature, current.FeelsLike, current.Humidity,
		current.WindSpeed, current.WindDirection)
	if !complete {
		return nil, errors.New("the current weather is incomplete")
	}
	decoded.current = now

	if err := decoded.readHours(raw); err != nil {
		return nil, err
	}
	if err := decoded.readDays(raw); err != nil {
		return nil, err
	}
	return decoded, nil
}

func (f *forecast) readHours(raw answer) error {
	hourly := raw.Hourly
	count := len(hourly.Time)
	for _, column := range [][]*float64{hourly.Code, hourly.Temperature, hourly.FeelsLike, hourly.Humidity,
		hourly.WindSpeed, hourly.WindDirection, hourly.PrecipitationChance} {
		if len(column) != count {
			return fmt.Errorf("an hourly list has %d values for %d hours", len(column), count)
		}
	}
	if !slices.IsSorted(hourly.Time) {
		return errors.New("the hours are out of order")
	}

	for index, start := range hourly.Time {
		weather, complete := conditionsOf(hourly.Code[index], hourly.Temperature[index],
			hourly.FeelsLike[index], hourly.Humidity[index], hourly.WindSpeed[index],
			hourly.WindDirection[index])
		if !complete {
			continue
		}
		next := hour{conditions: weather, start: time.Unix(start, 0).In(f.zone)}
		// The service gives the chance for the hour before each time
		if index+1 < count {
			next.precipitationChance = percentage(hourly.PrecipitationChance[index+1])
		}
		f.hours = append(f.hours, next)
	}
	if len(f.hours) == 0 {
		return errors.New("there are no hours")
	}
	return nil
}

func (f *forecast) readDays(raw answer) error {
	daily := raw.Daily
	count := len(daily.Time)
	for _, length := range []int{len(daily.Code), len(daily.High), len(daily.Low),
		len(daily.PrecipitationChance), len(daily.Sunrise), len(daily.Sunset)} {
		if length != count {
			return fmt.Errorf("a daily list has %d values for %d days", length, count)
		}
	}

	// A day starts at midnight by the answer's one fixed offset, which after a daylight-saving change is
	// 11 in the evening of the day before by the place's own clock
	offset := time.FixedZone("", raw.UTCOffsetSeconds)
	for index, start := range daily.Time {
		if daily.Code[index] == nil || daily.High[index] == nil || daily.Low[index] == nil {
			continue
		}
		f.days = append(f.days, day{
			date:                time.Unix(start, 0).In(offset).Format(dateLayout),
			code:                int(*daily.Code[index]),
			high:                *daily.High[index],
			low:                 *daily.Low[index],
			precipitationChance: percentage(daily.PrecipitationChance[index]),
			sunrise:             time.Unix(daily.Sunrise[index], 0).In(f.zone),
			sunset:              time.Unix(daily.Sunset[index], 0).In(f.zone),
		})
	}
	if len(f.days) == 0 {
		return errors.New("there are no days")
	}
	return nil
}

func conditionsOf(
	code, temperature, feelsLike, humidity, windSpeed, windDirection *float64,
) (conditions, bool) {
	for _, value := range []*float64{code, temperature, feelsLike, humidity, windSpeed, windDirection} {
		if value == nil {
			return conditions{}, false
		}
	}
	return conditions{int(*code), *temperature, *feelsLike, *humidity, *windSpeed, *windDirection}, true
}

func percentage(value *float64) int {
	if value == nil {
		return 0
	}
	return min(max(int(*value), 0), 100)
}

// zoneOf falls back on the answer's offset, right until the next daylight-saving change, for a zone that
// this device's list does not have.
func zoneOf(raw answer) *time.Location {
	zone, err := time.LoadLocation(raw.Timezone)
	if err != nil || raw.Timezone == "" {
		return time.FixedZone("", raw.UTCOffsetSeconds)
	}
	return zone
}

// hoursFrom returns the hour that holds the moment and those after it. It is empty when the forecast
// does not cover the moment.
func (f *forecast) hoursFrom(moment time.Time) []hour {
	for index, candidate := range f.hours {
		if !moment.Before(candidate.start) && moment.Before(candidate.start.Add(time.Hour)) {
			return f.hours[index:]
		}
	}
	return nil
}

// daysFrom returns the day the moment falls on at the place, and those after it. It is empty when the
// forecast does not cover that day.
func (f *forecast) daysFrom(moment time.Time) []day {
	today := moment.In(f.zone).Format(dateLayout)
	for index, candidate := range f.days {
		if candidate.date == today {
			return f.days[index:]
		}
	}
	return nil
}

// isDay looks at every day and not only today's, because in the far north the sun of one date can set
// after midnight.
func (f *forecast) isDay(moment time.Time) bool {
	return slices.ContainsFunc(f.days, func(d day) bool {
		return !moment.Before(d.sunrise) && moment.Before(d.sunset)
	})
}

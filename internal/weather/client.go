// Package weather keeps the forecast for the place the owner chose. It asks Open-Meteo
// (https://open-meteo.com), which needs no key: the free service is for non-commercial use, under
// 10,000 calls a day, and its data is CC BY 4.0, so whatever shows it to a person must credit it.
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// DefaultForecastURL and DefaultPlacesURL are Open-Meteo's own addresses.
	DefaultForecastURL = "https://api.open-meteo.com/v1/forecast"
	DefaultPlacesURL   = "https://geocoding-api.open-meteo.com/v1/search"

	requestTimeout = 20 * time.Second
	// A week's forecast is 8 KB and eight places are 3 KB
	maximumAnswerBytes = 256 << 10

	forecastDays  = 7
	maximumPlaces = 8
	// The service finds nothing for a single character, and no place has a name this long
	minimumQueryLength = 2
	maximumQueryLength = 100

	currentFields = "temperature_2m,relative_humidity_2m,apparent_temperature,weather_code," +
		"wind_speed_10m,wind_direction_10m"
	hourlyFields = currentFields + ",precipitation_probability"
	dailyFields  = "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max," +
		"sunrise,sunset"
)

// Place is somewhere the weather can be shown for.
type Place struct {
	Name      string  `json:"name"`
	Region    string  `json:"region"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

func (place Place) sameSpot(other Place) bool {
	return place.Latitude == other.Latitude && place.Longitude == other.Longitude
}

// ClientConfig is what a client needs. All of it is required.
type ClientConfig struct {
	ForecastURL string
	PlacesURL   string
	Transport   http.RoundTripper
}

// Client asks Open-Meteo. It may be used by any number of goroutines.
type Client struct {
	config ClientConfig
	http   *http.Client
}

// NewClient returns a client for the service at the configured addresses.
func NewClient(config ClientConfig) *Client {
	return &Client{config: config, http: &http.Client{
		Transport: config.Transport,
		Timeout:   requestTimeout,
		// The service does not redirect; a hotel's or a router's sign-in page does
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// SearchPlaces finds up to eight places whose name starts with the query. It may take as long as the
// request timeout, and a name nobody has is an empty list, not an error.
func (client *Client) SearchPlaces(ctx context.Context, query string) ([]Place, error) {
	places := []Place{}
	query = strings.TrimSpace(query)
	if length := utf8.RuneCountInString(query); length < minimumQueryLength || length > maximumQueryLength {
		return places, nil
	}

	content, _, err := client.get(ctx, client.config.PlacesURL, url.Values{
		"name":     {query},
		"count":    {strconv.Itoa(maximumPlaces)},
		"language": {"en"},
		"format":   {"json"},
	})
	if err != nil {
		return nil, err
	}

	// The service leaves out every field it has nothing for, "results" included
	var answer struct {
		Results []struct {
			Name      string   `json:"name"`
			Region    string   `json:"admin1"`
			Country   string   `json:"country"`
			Latitude  *float64 `json:"latitude"`
			Longitude *float64 `json:"longitude"`
			Timezone  string   `json:"timezone"`
		} `json:"results"`
	}
	if err := json.Unmarshal(content, &answer); err != nil {
		return nil, &Error{Kind: Malformed, Cause: err}
	}
	for _, result := range answer.Results {
		// The display takes its clock from the place, so a place without a zone is no use to it
		if result.Name == "" || result.Latitude == nil || result.Longitude == nil || result.Timezone == "" {
			continue
		}
		places = append(places, Place{
			Name:      result.Name,
			Region:    result.Region,
			Country:   result.Country,
			Latitude:  *result.Latitude,
			Longitude: *result.Longitude,
			Timezone:  result.Timezone,
		})
	}
	return places[:min(len(places), maximumPlaces)], nil
}

// forecast fetches the week's forecast, and the answer it was read from. The answer is asked for in
// Celsius and km/h whatever the owner prefers, so that changing the units needs no request.
func (client *Client) forecast(ctx context.Context, place Place) (*forecast, json.RawMessage, error) {
	content, answeredAt, err := client.get(ctx, client.config.ForecastURL, url.Values{
		"latitude":  {strconv.FormatFloat(place.Latitude, 'f', -1, 64)},
		"longitude": {strconv.FormatFloat(place.Longitude, 'f', -1, 64)},
		"current":   {currentFields},
		"hourly":    {hourlyFields},
		"daily":     {dailyFields},
		"timezone":  {"auto"},
		// Local times come with one fixed offset for the whole week, wrong after a daylight-saving change
		"timeformat":    {"unixtime"},
		"forecast_days": {strconv.Itoa(forecastDays)},
	})
	if err != nil {
		return nil, nil, err
	}
	decoded, err := decodeForecast(content)
	if err != nil {
		return nil, nil, &Error{Kind: Malformed, Cause: err}
	}
	decoded.fetchedAt = answeredAt
	return decoded, content, nil
}

// get returns the body of an answer, and when the service says it gave it (zero when it does not say).
func (client *Client) get(ctx context.Context, address string, query url.Values) ([]byte, time.Time, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"?"+query.Encode(), nil)
	if err != nil {
		return nil, time.Time{}, &Error{Kind: Refused, Cause: err}
	}
	request.Header.Set("User-Agent", "celestial-melody")

	response, err := client.http.Do(request)
	if err != nil {
		return nil, time.Time{}, transportError(err)
	}
	defer response.Body.Close()

	content, err := io.ReadAll(io.LimitReader(response.Body, maximumAnswerBytes+1))
	if err != nil {
		return nil, time.Time{}, transportError(err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, time.Time{}, statusError(response.StatusCode, content)
	}
	if len(content) > maximumAnswerBytes {
		return nil, time.Time{}, &Error{Kind: Malformed, Cause: errors.New("the answer is too large")}
	}
	answeredAt, err := http.ParseTime(response.Header.Get("Date"))
	if err != nil {
		answeredAt = time.Time{}
	}
	return content, answeredAt, nil
}

func statusError(status int, content []byte) error {
	const longestExcerpt = 200
	cause := fmt.Errorf("status %d: %q", status, content[:min(len(content), longestExcerpt)])

	switch {
	case status == http.StatusTooManyRequests:
		return &Error{Kind: RateLimited, Cause: cause}
	case status >= http.StatusInternalServerError:
		return &Error{Kind: ServerError, Cause: cause}
	default:
		return &Error{Kind: Refused, Cause: cause}
	}
}

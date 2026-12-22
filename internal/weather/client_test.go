package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var melbourne = Place{
	Name: "Melbourne", Region: "Victoria", Country: "Australia",
	Latitude: -37.814, Longitude: 144.96332, Timezone: "Australia/Melbourne",
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func clientFor(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient(ClientConfig{
		ForecastURL: server.URL + "/v1/forecast",
		PlacesURL:   server.URL + "/v1/search",
		Transport:   http.DefaultTransport,
	})
}

func answering(content []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write(content) }
}

func TestTheForecastIsAskedForAsDocumentedAndRead(t *testing.T) {
	var asked *http.Request
	client := clientFor(t, func(w http.ResponseWriter, request *http.Request) {
		asked = request
		w.Header().Set("Date", "Tue, 22 Dec 2026 00:08:41 GMT")
		w.Write(fixture(t, "melbourne.json"))
	})
	got, _, err := client.forecast(t.Context(), melbourne)
	if err != nil {
		t.Fatal(err)
	}

	query := asked.URL.Query()
	for name, want := range map[string]string{
		"latitude": "-37.814", "longitude": "144.96332", "timezone": "auto", "timeformat": "unixtime",
		"forecast_days": "7",
	} {
		if query.Get(name) != want {
			t.Errorf("%s = %q, want %q", name, query.Get(name), want)
		}
	}
	if want := (conditions{0, 34.6, 33.2, 21, 19.4, 359}); got.current != want {
		t.Errorf("current = %v, want %v", got.current, want)
	}
	if len(got.hours) != 7*24 || len(got.days) != 7 {
		t.Errorf("read %d hours and %d days", len(got.hours), len(got.days))
	}
	if today := got.days[0]; today.date != "2026-12-22" || today.high != 38.8 || today.low != 27.1 ||
		today.sunrise.Format("15:04") != "05:55" || today.sunset.Format("15:04") != "20:42" {
		t.Errorf("today = %+v", today)
	}
	if !got.fetchedAt.Equal(time.Date(2026, 12, 22, 0, 8, 41, 0, time.UTC)) {
		t.Errorf("fetched at %v, want the service's own time", got.fetchedAt)
	}
}

func TestPlacesAreFoundByName(t *testing.T) {
	var asked string
	client := clientFor(t, func(w http.ResponseWriter, request *http.Request) {
		asked = request.URL.Query().Get("name")
		w.Write(fixture(t, "places.json"))
	})
	places, err := client.SearchPlaces(t.Context(), "  melb & co ")
	if err != nil {
		t.Fatal(err)
	}
	if asked != "melb & co" {
		t.Errorf("asked for %q", asked)
	}
	if len(places) == 0 || len(places) > 8 || places[0] != melbourne {
		t.Errorf("places = %+v", places)
	}
}

func TestPlacesWithoutATimeZoneAreLeftOut(t *testing.T) {
	client := clientFor(t, answering([]byte(`{"results":[{"name":"Null Island","latitude":0,"longitude":0}]}`)))
	if places, err := client.SearchPlaces(t.Context(), "null"); err != nil || len(places) != 0 {
		t.Errorf("places = %v, %v", places, err)
	}
}

func TestANameNobodyHasIsAnEmptyList(t *testing.T) {
	client := clientFor(t, answering(fixture(t, "places-none.json")))
	places, err := client.SearchPlaces(t.Context(), "zzxqzzq")
	if err != nil || places == nil || len(places) != 0 {
		t.Errorf("places = %#v, %v", places, err)
	}
}

func TestAQueryTooShortOrTooLongIsNotSent(t *testing.T) {
	client := clientFor(t, func(http.ResponseWriter, *http.Request) { t.Error("a request was made") })
	for _, query := range []string{"", " m ", strings.Repeat("m", 101)} {
		places, err := client.SearchPlaces(t.Context(), query)
		if err != nil || places == nil || len(places) != 0 {
			t.Errorf("%q: %v, %v", query, places, err)
		}
	}
}

func TestAnswersThatCannotBeUsedAreTypedErrors(t *testing.T) {
	good := string(fixture(t, "melbourne.json"))
	replaced := func(old, new string) http.HandlerFunc {
		return answering([]byte(strings.Replace(good, old, new, 1)))
	}
	hangUp := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	status := func(code int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			w.Write([]byte(body))
		}
	}
	for name, test := range map[string]struct {
		handler http.HandlerFunc
		want    ErrorKind
	}{
		"not JSON":            {answering([]byte("<html>Sign in to the Wi-Fi</html>")), Malformed},
		"cut off":             {answering([]byte(good[:len(good)/2])), Malformed},
		"empty object":        {answering([]byte("{}")), Malformed},
		"lists of two sizes":  {replaced(`"temperature_2m":[`, `"temperature_2m":[1,`), Malformed},
		"no current weather":  {replaced(`"current":`, `"other":`), Malformed},
		"too large":           {answering([]byte(good + strings.Repeat(" ", maximumAnswerBytes))), Malformed},
		"refused":             {status(400, string(fixture(t, "refused.json"))), Refused},
		"redirected":          {status(302, ""), Refused},
		"too many requests":   {status(429, "{}"), RateLimited},
		"the service is down": {status(503, ""), ServerError},
		"connection lost":     {hangUp, Unreachable},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := clientFor(t, test.handler).forecast(t.Context(), melbourne)
			if KindOf(err) != test.want {
				t.Errorf("error %v (%#v), want kind %d", err, err, test.want)
			}
			if err != nil && err.Error() == "" {
				t.Error("the error has no sentence for the owner")
			}
		})
	}
}

func TestASilentServiceIsATimeout(t *testing.T) {
	client := clientFor(t, func(_ http.ResponseWriter, request *http.Request) {
		<-request.Context().Done()
	})
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := client.SearchPlaces(ctx, "melb"); KindOf(err) != Timeout {
		t.Errorf("error = %v, want a timeout", err)
	}
}

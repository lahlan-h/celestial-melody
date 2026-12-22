package app

import (
	"encoding/json"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/weather"
)

const melbourne = `{"weather":{"place":{"name":"Melbourne","region":"Victoria","country":"Australia",` +
	`"latitude":-37.81,"longitude":144.96,"timezone":"Australia/Melbourne"}}}`

func answerWith(status int, body []byte) (*http.Response, error) {
	return &http.Response{StatusCode: status, Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(string(body)))}, nil
}

func TestTheWeatherFollowsTheChosenPlaceAndItsZone(t *testing.T) {
	places, err := os.ReadFile("../weather/testdata/places.json")
	if err != nil {
		t.Fatal(err)
	}
	forecast, err := os.ReadFile("../weather/testdata/melbourne.json")
	if err != nil {
		t.Fatal(err)
	}
	r := startConfigured(t, Config{DataDirectory: t.TempDir(), Transport: roundTripper(
		func(request *http.Request) (*http.Response, error) {
			if strings.Contains(request.URL.Host, "geocoding") {
				return answerWith(http.StatusOK, places)
			}
			return answerWith(http.StatusOK, forecast)
		})}, nil)

	found := decode[[]weather.Place](t, r.jsonFrom(http.MethodGet, "/api/weather/places?q=Melb", "", nil),
		http.StatusOK)
	if len(found) == 0 || found[0].Timezone == "" {
		t.Fatalf("the places are %+v", found)
	}
	currentWeather := func() weather.View {
		return decode[weather.View](t, r.jsonFrom(http.MethodGet, "/api/weather", "", nil), http.StatusOK)
	}
	if view := currentWeather(); view.Place != nil {
		t.Errorf("with no place the weather is %+v", view)
	}

	if answer := r.jsonFrom(http.MethodPatch, "/api/settings", melbourne, nil); answer.Code != http.StatusOK {
		t.Fatalf("choosing the place answered %d %s", answer.Code, answer.Body)
	}
	r.statusBecomes("the place's zone", "time", func(time map[string]any) bool {
		return time["zone"] == "Australia/Melbourne"
	})
	r.eventually("the forecast", func(health) bool { return r.app.weather.HasFetched() })
	r.jsonFrom(http.MethodPatch, "/api/settings", `{"weather":{"units":"fahrenheit"}}`, nil)
	if view := currentWeather(); view.Place == nil || view.Place.Name != "Melbourne" || view.TemperatureUnit != "°F" {
		t.Errorf("the weather is %+v", view)
	}
}

func TestAPlaceSearchWithoutTheInternetSaysSo(t *testing.T) {
	r := startApp(t, false, nil)
	answer := r.jsonFrom(http.MethodGet, "/api/weather/places?q=Melb", "", nil)
	if refusal := decode[map[string]string](t, answer, http.StatusBadGateway); refusal["error"] == "" {
		t.Error("no reason was given")
	}
}

func TestWeatherArtIsThePanelsIconOnNothing(t *testing.T) {
	r := startApp(t, false, nil)
	for _, name := range []string{"clear-day", "clear-night", "partly-cloudy-day", "rain-night", "thunderstorm-day"} {
		answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/art/weather/"+name+".png", nil))
		picture, err := png.Decode(answer.Body)
		if err != nil {
			t.Errorf("%s answered %d (%v)", name, answer.Code, err)
			continue
		}
		lit := 0
		for y := range 22 {
			for x := range 22 {
				if _, _, _, alpha := picture.At(x, y).RGBA(); alpha != 0 {
					lit++
				}
			}
		}
		if size := picture.Bounds().Size(); size.X != 22 || size.Y != 22 || lit < 40 || lit == 22*22 {
			t.Errorf("%s is %v with %d lit pixels", name, size, lit)
		}
	}
	for _, name := range []string{"clear-day", "clear.png", "hail-day.png", "-day.png", "clear-noon.png"} {
		if answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/art/weather/"+name, nil)); answer.Code != 404 {
			t.Errorf("%s answered %d", name, answer.Code)
		}
	}
}

func TestTheQuoteOfTheDayHasAnAuthor(t *testing.T) {
	r := startApp(t, false, nil)
	quote := decode[map[string]string](t, r.jsonFrom(http.MethodGet, "/api/quote", "", nil), http.StatusOK)
	if quote["text"] == "" || quote["author"] == "" {
		t.Errorf("the quote is %v", quote)
	}
}

func spotifyApp(name string) string {
	return map[string]string{"SPOTIFY_CLIENT_ID": "test-id", "SPOTIFY_CLIENT_SECRET": "test-secret",
		"SPOTIFY_REDIRECT_URI": "https://relay.test/callback"}[name]
}

func TestSpotifyIsLinkedThroughTheRelayPage(t *testing.T) {
	r := startConfigured(t, Config{DataDirectory: t.TempDir(), Getenv: spotifyApp, Transport: roundTripper(
		func(request *http.Request) (*http.Response, error) {
			if request.URL.Path == "/api/token" {
				return answerWith(http.StatusOK,
					[]byte(`{"access_token":"a","refresh_token":"r","expires_in":3600,"token_type":"Bearer"}`))
			}
			return answerWith(http.StatusNoContent, nil)
		})}, nil)

	finish := func(query url.Values) string {
		answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/spotify/callback?"+query.Encode(), nil))
		if answer.Code != http.StatusFound {
			t.Errorf("the callback answered %d", answer.Code)
		}
		return answer.Header().Get("Location")
	}
	const failed, linked = "/#/settings/spotify?linked=0", "/#/settings/spotify?linked=1"
	if got := finish(url.Values{"error": {"access_denied"}}); got != failed {
		t.Errorf("a refusal leads to %s", got)
	}
	if got := finish(url.Values{"code": {"c"}, "state": {"made up"}}); got != failed {
		t.Errorf("a login nobody started leads to %s", got)
	}

	login := decode[map[string]string](t, r.jsonFrom(http.MethodPost, "/api/spotify/login", `{}`, nil), http.StatusOK)
	page, err := url.Parse(login["url"])
	if err != nil || page.Host != "accounts.spotify.com" {
		t.Fatalf("the login page is %q", login["url"])
	}
	if got := finish(url.Values{"code": {"c"}, "state": {page.Query().Get("state")}}); got != linked {
		t.Errorf("a login leads to %s; the log is %s", got, r.log)
	}
	view := func() map[string]any {
		return decode[map[string]any](t, r.jsonFrom(http.MethodGet, "/api/spotify", "", nil), http.StatusOK)
	}
	if view()["linked"] != true {
		t.Errorf("Spotify is %v", view())
	}
	r.want(r.jsonFrom(http.MethodPost, "/api/spotify/unlink", `{}`, nil), http.StatusOK, "{}")
	if view()["linked"] != false {
		t.Errorf("after unlinking Spotify is %v", view())
	}
}

func TestThePhoneComesBackFromSpotifyByNumber(t *testing.T) {
	r := startConfigured(t, Config{DataDirectory: t.TempDir(), Getenv: spotifyApp}, nil)
	for host, want := range map[string]string{
		"192.168.1.20":      "http://192.168.1.20",
		"192.168.1.20:8080": "http://192.168.1.20:8080",
		"localhost:8080":    "http://localhost:8080",
		// By name: the address this connection arrived on
		"celestial.local": "http://127.0.0.1",
	} {
		request := changing(t, http.MethodPost, "http://"+r.address+"/api/spotify/login", `{}`)
		request.Host = host
		code, body := r.send(request)
		address, _ := body["url"].(string)
		page, _ := url.Parse(address)
		var state struct{ DeviceOrigin string }
		json.Unmarshal([]byte(page.Query().Get("state")), &state)
		if code != http.StatusOK || state.DeviceOrigin != want {
			t.Errorf("asked as %s: %d, back to %q, want %q", host, code, state.DeviceOrigin, want)
		}
	}
}

func TestSpotifyWithoutItsAppOrACoverSaysSo(t *testing.T) {
	r := startApp(t, false, nil)
	r.want(r.jsonFrom(http.MethodPost, "/api/spotify/login", `{}`, nil), http.StatusConflict,
		`{"error":"Spotify isn't set up on this display."}`)
	if answer := r.jsonFrom(http.MethodGet, "/api/spotify/cover", "", nil); answer.Code != http.StatusNotFound {
		t.Errorf("a missing cover answered %d", answer.Code)
	}
}

package weather

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/sky"
)

var hobart = Place{Name: "Hobart", Latitude: -42.88, Longitude: 147.33, Timezone: "Australia/Hobart"}

// asked is one request and when it was made.
type asked struct {
	at       time.Time
	latitude string
}

// world is a service inside a synctest bubble, where time passes at once. The real time there runs from
// begin; the device's own clock is off from it by skew.
type world struct {
	t         *testing.T
	service   *Service
	directory string
	log       bytes.Buffer
	begin     time.Time
	started   time.Time
	skew      time.Duration

	mutex sync.Mutex
	made  []asked
	// answers replies to a request; respond replaces it.
	answers func(request *http.Request) (*http.Response, error)
}

func (w *world) now() time.Time { return w.begin.Add(time.Since(w.started)) }

func (w *world) RoundTrip(request *http.Request) (*http.Response, error) {
	w.mutex.Lock()
	w.made = append(w.made, asked{w.now(), request.URL.Query().Get("latitude")})
	answers := w.answers
	w.mutex.Unlock()
	return answers(request)
}

// requests returns those made so far.
func (w *world) requests() []asked {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return slices.Clone(w.made)
}

func (w *world) respond(answers func(request *http.Request) (*http.Response, error)) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.answers = answers
}

func (w *world) answer(status int, content []byte) (*http.Response, error) {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Date": {w.now().UTC().Format(http.TimeFormat)}},
		Body:       io.NopCloser(bytes.NewReader(content)),
	}, nil
}

// inWorld runs a test at 11:08 on 22 December 2026 in Melbourne, when the fixture was captured, with a
// service that works.
func inWorld(t *testing.T, test func(t *testing.T, w *world)) {
	synctest.Test(t, func(t *testing.T) {
		w := &world{t: t, directory: t.TempDir(), started: time.Now()}
		w.begin = moment(t, "2026-12-22T11:08:41+11:00")
		w.recover()
		w.restart()
		test(t, w)
	})
}

func (w *world) recover() {
	content := fixture(w.t, "melbourne.json")
	w.respond(func(*http.Request) (*http.Response, error) { return w.answer(http.StatusOK, content) })
}

func (w *world) fail() {
	w.respond(func(*http.Request) (*http.Response, error) {
		return w.answer(http.StatusServiceUnavailable, nil)
	})
}

// restart makes a new service on the same card. It does nothing by itself until run.
func (w *world) restart() {
	w.service = NewService(Config{
		Directory: w.directory,
		Client:    NewClient(ClientConfig{ForecastURL: "https://weather.test/forecast", Transport: w}),
		Now:       func() time.Time { return w.now().Add(w.skew) },
		Log:       log.New(&w.log, "", 0),
	})
}

func (w *world) run() {
	go w.service.Run(w.t.Context())
	synctest.Wait()
}

func (w *world) wait(duration time.Duration) {
	time.Sleep(duration)
	synctest.Wait()
}

func (w *world) choose(place *Place) {
	w.service.SetPlace(place)
	synctest.Wait()
}

func TestNoRequestIsMadeWhenNoPlaceIsChosen(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(nil)
		w.wait(48 * time.Hour)

		if len(w.requests()) != 0 {
			t.Errorf("made %d requests", len(w.requests()))
		}
		if w.service.Panel() != nil {
			t.Error("the panel has weather")
		}
		got, _ := json.Marshal(w.service.View(false))
		want := `{"place":null,"units":"celsius","temperature_unit":"°C","wind_unit":"km/h","fetched_at":null,` +
			`"stale":false,"error":"","current":null,"hourly":[],"daily":[]}`
		if string(got) != want {
			t.Errorf("view = %s\nwant   %s", got, want)
		}
	})
}

func TestAChosenPlaceIsFetchedAtOnceAndThenAboutEveryTwentyMinutes(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		if len(w.requests()) != 1 {
			t.Fatalf("made %d requests at once, want 1", len(w.requests()))
		}
		w.wait(24 * time.Hour)
		if count := len(w.requests()); count < 65 || count > 81 {
			t.Errorf("made %d requests in a day, want about 73", count)
		}
		for index := 1; index < len(w.requests()); index++ {
			gap := w.requests()[index].at.Sub(w.requests()[index-1].at)
			if gap < 18*time.Minute || gap > 22*time.Minute {
				t.Errorf("two requests are %v apart", gap)
			}
		}
	})
}

func TestTheDashboardGetsTheDocumentedShape(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		view := w.service.View(false)

		if len(view.Hourly) != 24 || len(view.Daily) != 7 {
			t.Fatalf("%d hours and %d days", len(view.Hourly), len(view.Daily))
		}
		view.Hourly, view.Daily = view.Hourly[:1], view.Daily[:1]
		got, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		want := `{"place":{"name":"Melbourne","region":"Victoria","country":"Australia","latitude":-37.814,` +
			`"longitude":144.96332,"timezone":"Australia/Melbourne"},"units":"celsius","temperature_unit":"°C",` +
			`"wind_unit":"km/h","fetched_at":"2026-12-22T11:08:41+11:00","stale":false,"error":"",` +
			`"current":{"condition":"clear","is_day":true,"description":"Clear sky","temperature":34.6,` +
			`"feels_like":33.2,"humidity":21,"wind_speed":19,"wind_direction":359},` +
			`"hourly":[{"time":"2026-12-22T11:00:00+11:00","condition":"clear","is_day":true,` +
			`"temperature":34.6,"precipitation_chance":0}],` +
			`"daily":[{"date":"2026-12-22","condition":"partly-cloudy","high":38.8,"low":27.1,` +
			`"precipitation_chance":0,"sunrise":"2026-12-22T05:55:06+11:00","sunset":"2026-12-22T20:42:13+11:00"}]}`
		if string(got) != want {
			t.Errorf("view = %s\nwant   %s", got, want)
		}
	})
}

func TestFahrenheitComesWithMiles(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		view := w.service.View(true)

		if view.Units != "fahrenheit" || view.TemperatureUnit != "°F" || view.WindUnit != "mph" {
			t.Errorf("units = %s, %s, %s", view.Units, view.TemperatureUnit, view.WindUnit)
		}
		// 34.6 C, 33.2 C, 19.4 km/h, 38.8 C, 27.1 C
		if view.Current.Temperature != 94.3 || view.Current.FeelsLike != 91.8 || view.Current.WindSpeed != 12 ||
			view.Daily[0].High != 101.8 || view.Daily[0].Low != 80.8 || view.Hourly[0].Temperature != 94.3 {
			t.Errorf("current = %+v, today = %+v", *view.Current, view.Daily[0])
		}
		if len(w.requests()) != 1 {
			t.Error("another unit needed another request")
		}
	})
}

func TestThePanelGetsCelsiusAndTodaysSun(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		got := w.service.Panel()
		if got == nil {
			t.Fatal("no weather")
		}
		if got.Condition != sky.Clear || !got.IsDay || got.Temperature != 34.6 || got.High != 38.8 ||
			got.Low != 27.1 {
			t.Errorf("weather = %+v", *got)
		}
		if got.Sunrise.Format("15:04") != "05:55" || got.Sunset.Format("15:04") != "20:42" {
			t.Errorf("sun = %v, %v", got.Sunrise, got.Sunset)
		}
	})
}

func TestOldWeatherIsMarkedStaleAndLaterLeavesThePanel(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		w.fail()

		w.wait(90*time.Minute - time.Second)
		if view := w.service.View(false); view.Stale || view.Current.Temperature != 34.6 {
			t.Errorf("before 90 minutes: stale %v, %v degrees", view.Stale, view.Current.Temperature)
		}

		// 12:38, when the forecast for 12:00 said 36.5
		w.wait(time.Second)
		view := w.service.View(false)
		if !view.Stale || view.Current.Temperature != 36.5 || view.Error == "" {
			t.Errorf("at 90 minutes: stale %v, %v degrees, error %q", view.Stale, view.Current.Temperature, view.Error)
		}
		if first := view.Hourly[0].Time.Hour(); first != 12 {
			t.Errorf("the hours start at %d, want 12", first)
		}

		w.wait(10*time.Hour + 30*time.Minute - time.Second)
		if got := w.service.Panel(); got == nil || got.IsDay || got.Temperature != 33.4 {
			t.Errorf("just under 12 hours the panel has %+v, want 33.4 at night", got)
		}
		w.wait(time.Second)
		if w.service.Panel() != nil {
			t.Error("the panel still shows weather from 12 hours ago")
		}
		if view := w.service.View(false); view.Current == nil {
			t.Error("the dashboard lost the weather at 12 hours")
		}

		w.wait(8 * 24 * time.Hour)
		view = w.service.View(false)
		if view.Current != nil || len(view.Hourly) != 0 || len(view.Daily) != 0 || !view.Stale {
			t.Errorf("after the forecast ran out: %+v", view)
		}
	})
}

func TestFailuresBackOffAndRecoveryKeepsTheForecast(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		w.fail()
		w.wait(5 * time.Hour)

		var gaps []time.Duration
		for index := 2; index < len(w.requests()); index++ {
			gaps = append(gaps, w.requests()[index].at.Sub(w.requests()[index-1].at))
		}
		minutes := []float64{0.5, 1, 2, 4, 8, 16, 20, 20}
		if len(gaps) < len(minutes) {
			t.Fatalf("only %d tries", len(gaps))
		}
		for index, want := range minutes {
			if got := gaps[index].Minutes(); got < want*0.89 || got > want*1.11 {
				t.Errorf("wait %d was %.1f minutes, want about %v", index+1, got, want)
			}
		}
		view := w.service.View(false)
		if view.Error != "The weather service isn't working at the moment." || view.Current == nil {
			t.Errorf("while failing: error %q, current %v", view.Error, view.Current)
		}
		if lines := strings.Count(w.log.String(), "\n"); lines != 1 {
			t.Errorf("the log has %d lines for one lasting failure:\n%s", lines, w.log.String())
		}

		w.recover()
		w.wait(22 * time.Minute)
		if view := w.service.View(false); view.Error != "" || view.Stale {
			t.Errorf("after recovery: error %q, stale %v", view.Error, view.Stale)
		}
	})
}

func TestARefreshIsMadeWhenAskedForInsteadOfWhenItIsDue(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		if w.service.HasFetched() {
			t.Error("a forecast has arrived before any was asked for")
		}
		w.choose(&melbourne)
		if !w.service.HasFetched() {
			t.Error("no forecast has arrived")
		}
		w.wait(minimumGap)
		w.service.Refresh()
		w.wait(0)
		if made := len(w.requests()); made != 2 {
			t.Errorf("%d requests were made, want the second at once", made)
		}
	})
}

func TestAMissingNetworkIsTriedAgainEveryFiveMinutes(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.respond(func(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF })
		w.run()
		w.choose(&melbourne)
		w.wait(3 * time.Hour)
		if got := w.service.View(false).Error; got != "Couldn't reach the weather service." {
			t.Errorf("error = %q", got)
		}
		w.recover()
		w.wait(5*time.Minute + 30*time.Second)
		if w.service.Panel() == nil {
			t.Error("no weather five and a half minutes after the network came back")
		}
	})
}

func TestBeingRateLimitedWaitsTheWholeInterval(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.respond(func(*http.Request) (*http.Response, error) { return w.answer(http.StatusTooManyRequests, nil) })
		w.run()
		w.choose(&melbourne)
		w.wait(17 * time.Minute)
		if len(w.requests()) != 1 {
			t.Errorf("made %d requests, want 1", len(w.requests()))
		}
	})
}

func TestTheForecastSurvivesARestartWithoutANetwork(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		w.fail()
		w.wait(3 * time.Hour)

		w.restart()
		w.choose(&melbourne)
		view := w.service.View(false)
		// 14:08, when the forecast for 14:00 said 38.2
		if !view.Stale || view.Current == nil || view.Current.Temperature != 38.2 {
			t.Errorf("after a restart: stale %v, current %+v", view.Stale, view.Current)
		}
		if got := view.FetchedAt.Format(time.RFC3339); got != "2026-12-22T11:08:41+11:00" {
			t.Errorf("fetched at %s", got)
		}
		if w.service.Panel() == nil {
			t.Error("the panel lost the weather")
		}
	})
}

func TestAStoredForecastForAnotherPlaceIsNotShown(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		w.restart()
		w.choose(&hobart)
		view := w.service.View(false)
		if view.Current != nil || view.FetchedAt != nil || view.Place.Name != "Hobart" {
			t.Errorf("view = %+v", view)
		}
	})
}

func TestACacheThatCannotBeUsedIsNoWeather(t *testing.T) {
	good := string(fixture(t, "melbourne.json"))
	wrap := func(forecast string) string {
		return `{"version":1,"place":{"latitude":-37.814,"longitude":144.96332},` +
			`"fetched_at":"2026-12-22T00:00:00Z","forecast":` + forecast + `}`
	}
	for name, test := range map[string]struct {
		content string
		aside   bool
	}{
		"empty":                {"", true},
		"not JSON":             {"\x00\x00\x00", true},
		"null":                 {"null", true},
		"cut off":              {wrap(good)[:3000], true},
		"no fetching time":     {strings.Replace(wrap(good), "fetched_at", "other", 1), true},
		"a wrong forecast":     {wrap(`{"hourly":{}}`), true},
		"enormous":             {`{"version":"` + strings.Repeat("x", maximumCacheBytes) + `"}`, true},
		"from a newer version": {`{"version":2,"forecast":"something else"}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			inWorld(t, func(t *testing.T, w *world) {
				path := filepath.Join(w.directory, CacheFileName)
				if err := os.WriteFile(path, []byte(test.content), 0o644); err != nil {
					t.Fatal(err)
				}
				w.restart()
				w.service.SetPlace(&melbourne)
				if w.service.Panel() != nil || w.log.Len() == 0 {
					t.Errorf("panel = %v, log = %q", w.service.Panel(), w.log.String())
				}
				if _, err := os.Stat(path + ".corrupt"); (err == nil) != test.aside {
					t.Errorf("moved aside: %v, want %v", err == nil, test.aside)
				}
				w.run()
				if w.service.Panel() == nil {
					t.Error("no weather after a refresh")
				}
				w.restart()
				w.service.SetPlace(&melbourne)
				if w.service.Panel() == nil {
					t.Error("the refresh did not replace the file")
				}
			})
		})
	}
}

func TestACardThatRefusesWritesCostsOnlyTheCache(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.directory = filepath.Join(w.directory, "missing")
		w.restart()
		w.run()
		w.choose(&melbourne)
		w.wait(2 * time.Hour)
		if w.service.Panel() == nil || w.service.View(false).Error != "" {
			t.Error("the weather is not shown")
		}
		if lines := strings.Count(w.log.String(), "\n"); lines != 1 {
			t.Errorf("the log has %d lines:\n%s", lines, w.log.String())
		}
	})
}

func TestAPlaceChangedMidRefreshDropsTheOldAnswer(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		content := fixture(t, "melbourne.json")
		w.respond(func(request *http.Request) (*http.Response, error) {
			if request.URL.Query().Get("latitude") == "-37.814" {
				<-request.Context().Done()
				return nil, request.Context().Err()
			}
			return w.answer(http.StatusOK, content)
		})
		w.run()
		w.choose(&melbourne)
		w.wait(3 * time.Second)
		w.choose(&hobart)
		w.wait(minimumGap)

		if len(w.requests()) != 2 || w.requests()[1].latitude != "-42.88" {
			t.Fatalf("requests = %v", w.requests())
		}
		view := w.service.View(false)
		if view.Place.Name != "Hobart" || view.Current == nil || view.Error != "" {
			t.Errorf("view = %+v", view)
		}
		stored, place, err := readCache(filepath.Join(w.directory, CacheFileName))
		if err != nil || stored == nil || place.Name != "Hobart" {
			t.Errorf("the card holds the weather of %q (%v)", place.Name, err)
		}
	})
}

func TestARunOfPlaceChangesIsSpacedOut(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		for step := range 100 {
			w.choose(&Place{Name: "Somewhere", Latitude: float64(step) / 10, Longitude: 1, Timezone: "UTC"})
			w.wait(time.Second)
		}
		if len(w.requests()) > 11 {
			t.Errorf("made %d requests in 100 seconds, want one every ten", len(w.requests()))
		}
	})
}

func TestTheSamePlaceAgainAsksForNothing(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		w.choose(&hobart)
		w.wait(time.Minute)
		count := len(w.requests())
		renamed := hobart
		renamed.Name = "Home"
		w.choose(&renamed)
		w.wait(time.Minute)
		if len(w.requests()) != count {
			t.Error("the same place was fetched again")
		}
		if got := w.service.View(false).Place.Name; got != "Home" {
			t.Errorf("the place is called %q", got)
		}
	})
}

func TestTheWeatherIsRightWhileTheDevicesClockIsWrong(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.skew = -9 * time.Hour
		w.run()
		w.choose(&melbourne)
		check := func(when string) {
			t.Helper()
			view := w.service.View(false)
			if view.Stale || view.Hourly[0].Time.Hour() != 11 || !view.Current.IsDay {
				t.Errorf("%s: stale %v, hours from %v", when, view.Stale, view.Hourly[0].Time)
			}
			if w.service.Panel() == nil {
				t.Errorf("%s: the panel has no weather", when)
			}
		}
		check("with the clock nine hours slow")
		w.skew = 0
		check("once it has been set")
	})
}

func TestAStoredForecastFromTheFutureIsOfUnknownAge(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		w.skew = -48 * time.Hour
		w.restart()
		w.choose(&melbourne)
		if w.service.Panel() != nil || !w.service.View(false).Stale {
			t.Error("weather of unknown age is shown as if it were fresh")
		}
	})
}

func TestThePanelsChanceOfRainCoversTheComingHours(t *testing.T) {
	f := decodeFixture(t, "melbourne-clock-change.json")
	// The next six hours have 0, 0, 0, 0, 2 and 5 percent
	at := f.hours[25].start
	got := snapshot{f, at, 2 * time.Hour}.panel()
	if got == nil || got.PrecipitationChance != 5 {
		t.Errorf("weather = %+v, want a chance of 5", got)
	}
}

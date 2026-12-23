package app

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/weather"
)

const forecastPreview = "/api/display/forecast-preview"

// storeForecast leaves the forecast of the fixture on the card as an app before this one would have, with Melbourne
// chosen and everything in it moved on by some days. It was fetched at 11:08 on 22 December 2026.
func storeForecast(t *testing.T, directory string, days int) {
	t.Helper()
	content, err := os.ReadFile("../weather/testdata/melbourne.json")
	if err != nil {
		t.Fatal(err)
	}
	var forecast map[string]any
	if err := json.Unmarshal(content, &forecast); err != nil {
		t.Fatal(err)
	}
	for section, columns := range map[string][]string{"hourly": {"time"}, "daily": {"time", "sunrise", "sunset"}} {
		for _, column := range columns {
			times := forecast[section].(map[string]any)[column].([]any)
			for index := range times {
				times[index] = int64(times[index].(float64)) + int64(days)*24*60*60
			}
		}
	}
	stored, err := json.Marshal(map[string]any{
		"version": 1, "place": map[string]any{"name": "Melbourne", "latitude": -37.81, "longitude": 144.96},
		"fetched_at": fixtureFetchedAt.AddDate(0, 0, days), "forecast": forecast,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, weather.CacheFileName), stored, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := settings.Load(directory).Patch([]byte(melbourne)); err != nil {
		t.Fatal(err)
	}
}

var fixtureFetchedAt = time.Date(2026, 12, 22, 0, 8, 41, 0, time.UTC)

// forecastDisplay is an app without its goroutines and its sockets, so that it can live in a synctest bubble, where the
// 20 seconds of a preview pass at once. Requests go to its real routes and frames come from its real render loop.
type forecastDisplay struct {
	*running
	picture frame.Frame
}

// onDisplay runs a test at 14:08 on 22 December 2026 in Melbourne, three hours after the last forecast, with a
// display that has been started again since and reaches nothing on the internet.
func onDisplay(t *testing.T, adjust func(a *App), test func(t *testing.T, d *forecastDisplay)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(time.Until(fixtureFetchedAt.Add(3 * time.Hour)))
		directory := t.TempDir()
		storeForecast(t, directory, 0)
		app, err := New(Config{Version: testVersion, DataDirectory: directory, UpdaterURL: "http://updater.test", Port: 80,
			Getenv: func(string) string { return "" }, Transport: noInternet, Log: log.New(io.Discard, "", 0)})
		if err != nil {
			t.Fatal(err)
		}
		clockIsSet(app)
		if adjust != nil {
			adjust(app)
		}
		app.applySettings()
		app.tidy()
		go app.weather.Run(t.Context())
		synctest.Wait()

		d := &forecastDisplay{running: &running{t: t, app: app}}
		d.after(0)
		d.after(startupLength)
		d.wantShowing("to begin with", "planets", "chosen")
		test(t, d)
	})
}

// after lets time pass and draws the frame at its end.
func (d *forecastDisplay) after(passed time.Duration) {
	time.Sleep(passed)
	d.app.display.render(&d.picture)
}

func (d *forecastDisplay) wantShowing(moment, showing, because string) {
	d.t.Helper()
	// Not through its route, which also asks the updater, over a socket
	if display := d.app.displayStatus(); display.Showing != showing || display.Because != because {
		d.t.Errorf("%s: showing %s because %s, want %s because %s", moment, display.Showing, display.Because,
			showing, because)
	}
}

func (d *forecastDisplay) put(body string) *httptest.ResponseRecorder {
	d.t.Helper()
	return d.jsonFrom(http.MethodPut, forecastPreview, body, nil)
}

func (d *forecastDisplay) wantRefused(what, body string, code int) {
	d.t.Helper()
	refusal := decode[map[string]string](d.t, d.put(body), code)
	if refusal["error"] == "" {
		d.t.Errorf("%s is refused without a reason", what)
	}
	d.after(time.Second)
	d.wantShowing(what, "planets", "chosen")
}

func TestTheForecastIsLookedThroughOffline(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		view := decode[weather.View](t, d.jsonFrom(http.MethodGet, "/api/weather", "", nil), http.StatusOK)
		if view.Error == "" || !view.Stale || len(view.Hourly) != 25 {
			t.Fatalf("the weather is %+v, want an old forecast and no internet", view)
		}

		d.want(d.put(`{"hour":"2026-12-22T16:00:00+11:00"}`), http.StatusOK, "{}")
		d.after(time.Second)
		d.wantShowing("with an hour", "weather", "forecast")
		hour := d.picture
		d.want(d.put(`{"day":"2026-12-23"}`), http.StatusOK, "{}")
		d.after(time.Second)
		d.after(time.Second)
		d.wantShowing("with a day", "weather", "forecast")
		if d.picture == hour {
			t.Error("the panel still shows the entry before")
		}

		d.want(d.jsonFrom(http.MethodDelete, forecastPreview, "", nil), http.StatusOK, "{}")
		d.after(time.Second)
		d.wantShowing("after the end", "planets", "chosen")
		d.want(d.jsonFrom(http.MethodDelete, forecastPreview, "", nil), http.StatusOK, "{}")
	})
}

func TestEveryEntryTheDashboardIsGivenCanBePreviewedAsItIsWritten(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		view := decode[map[string]any](t, d.jsonFrom(http.MethodGet, "/api/weather", "", nil), http.StatusOK)
		for list, member := range map[string][2]string{"hourly": {"time", "hour"}, "daily": {"date", "day"}} {
			for index, entry := range view[list].([]any) {
				body := fmt.Sprintf(`{%q:%q}`, member[1], entry.(map[string]any)[member[0]])
				want := http.StatusOK
				if index == 0 {
					want = http.StatusConflict
				}
				if answer := d.put(body); answer.Code != want {
					t.Errorf("%s answered %d %s, want %d", body, answer.Code, answer.Body, want)
				}
			}
		}
	})
}

func TestAPreviewRunsOutUnlessItIsAskedForAgain(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		for range 5 {
			d.want(d.put(`{"hour":"2026-12-22T16:00:00+11:00"}`), http.StatusOK, "{}")
			d.after(8 * time.Second)
			d.wantShowing("while it is asked for", "weather", "forecast")
		}
		d.after(12*time.Second - time.Millisecond)
		d.wantShowing("just before 20 seconds", "weather", "forecast")
		d.after(time.Millisecond)
		d.wantShowing("after 20 seconds", "planets", "chosen")
	})
}

// The dashboard's own preview can pretend that it is Christmas, while the forecast keeps to the real time.
func TestAPreviewLastsAsLongUnderAPretendedClock(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		for _, ahead := range []time.Duration{3 * 24 * time.Hour, -3 * 24 * time.Hour} {
			d.app.display.clockAhead.Store(int64(ahead))
			d.want(d.put(`{"hour":"2026-12-22T16:00:00+11:00"}`), http.StatusOK, "{}")
			d.after(forecastPreviewLength - time.Second)
			d.wantShowing("just before its time is up", "weather", "forecast")
			d.after(time.Second)
			d.wantShowing("when its time is up", "planets", "chosen")
		}
	})
}

func TestAPreviewThatIsNoEntryAheadIsRefused(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		for what, body := range map[string]string{
			"nothing": ``, "neither": `{}`, "null": `null`, "two nulls": `{"hour":null,"day":null}`,
			"both":        `{"hour":"2026-12-22T16:00:00+11:00","day":"2026-12-23"}`,
			"no time":     `{"hour":"soon"}`,
			"no zone":     `{"hour":"2026-12-22T16:00:00"}`,
			"a number":    `{"hour":16}`,
			"no date":     `{"day":"tomorrow"}`,
			"no such day": `{"day":"2026-02-30"}`,
			"a time":      `{"day":"2026-12-23T00:00:00+11:00"}`,
			"more":        `{"day":"2026-12-23","length":3600}`,
			"a list":      `["2026-12-23"]`,
		} {
			d.wantRefused(what, body, http.StatusBadRequest)
		}
		if answer := d.put(`{"day":"` + strings.Repeat("2", maxRequestBody) + `"}`); answer.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("an enormous day answered %d", answer.Code)
		}
		for what, body := range map[string]string{
			"the present hour":  `{"hour":"2026-12-22T14:00:00+11:00"}`,
			"an hour ago":       `{"hour":"2026-12-22T13:00:00+11:00"}`,
			"half an hour":      `{"hour":"2026-12-22T16:30:00+11:00"}`,
			"an hour next week": `{"hour":"2026-12-30T16:00:00+11:00"}`,
			"today":             `{"day":"2026-12-22"}`,
			"yesterday":         `{"day":"2026-12-21"}`,
			"next month":        `{"day":"2027-01-22"}`,
		} {
			d.wantRefused(what, body, http.StatusConflict)
		}
	})
}

func TestThereIsNothingToPreviewWithoutADatedForecast(t *testing.T) {
	const body = `{"hour":"2026-12-22T16:00:00+11:00"}`
	t.Run("while the clock is not set", func(t *testing.T) {
		onDisplay(t, func(a *App) { a.isClockSet = func() bool { return false } }, func(t *testing.T, d *forecastDisplay) {
			d.wantRefused("an hour", body, http.StatusConflict)
			d.wantRefused("a day", `{"day":"2026-12-23"}`, http.StatusConflict)
		})
	})
	t.Run("without a place", func(t *testing.T) {
		onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
			if answer := d.jsonFrom(http.MethodPatch, "/api/settings", `{"weather":{"place":null}}`, nil); answer.Code != http.StatusOK {
				t.Fatalf("taking the place away answered %d %s", answer.Code, answer.Body)
			}
			d.wantRefused("an hour", body, http.StatusConflict)
		})
	})
	t.Run("once it has run out", func(t *testing.T) {
		onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
			d.after(7 * 24 * time.Hour)
			d.wantRefused("a day", `{"day":"2026-12-28"}`, http.StatusConflict)
		})
	})
}

func TestAForecastTooOldForTheLiveWeatherIsStillPreviewed(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		d.after(30 * time.Hour)
		if d.app.panelWeather() != nil {
			t.Fatal("the live weather still shows")
		}
		d.want(d.put(`{"hour":"2026-12-23T22:00:00+11:00"}`), http.StatusOK, "{}")
		d.after(time.Second)
		d.wantShowing("then", "weather", "forecast")
	})
}

func TestOnlyTheDashboardOfAPhoneThatIsLetInPreviews(t *testing.T) {
	onDisplay(t, nil, func(t *testing.T, d *forecastDisplay) {
		const body = `{"hour":"2026-12-22T16:00:00+11:00"}`
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			request := changing(t, method, forecastPreview, body)
			request.Header.Del("X-Celestial")
			if answer := d.ask(request); answer.Code != http.StatusForbidden {
				t.Errorf("%s without the header answered %d", method, answer.Code)
			}
		}
		session := d.lock()
		d.want(d.put(body), http.StatusUnauthorized, `{"error":"locked"}`)
		d.want(d.jsonFrom(http.MethodDelete, forecastPreview, "", nil), http.StatusUnauthorized, `{"error":"locked"}`)
		if d.app.director.Status().Because == "forecast" {
			t.Error("a preview shows all the same")
		}
		d.want(d.jsonFrom(http.MethodPut, forecastPreview, body, session), http.StatusOK, "{}")
	})
}

// The same over a real connection, with a panel that asks for the frames and every goroutine of the app.
func TestAnAppThatStartsOfflineOverAStoredForecastPreviewsIt(t *testing.T) {
	directory := t.TempDir()
	// A day of the forecast has passed, so that today is in it by any clock
	storeForecast(t, directory, int(time.Since(fixtureFetchedAt)/(24*time.Hour))-1)
	r := startAppIn(t, directory, false, clockIsSet)
	r.connectPanel()
	r.shows("planets", "chosen")

	_, body := r.get("/api/weather")
	var view weather.View
	if err := json.Unmarshal(body, &view); err != nil || len(view.Hourly) < 4 || len(view.Daily) < 2 {
		t.Fatalf("the weather is %s (%v)", body, err)
	}
	for _, entry := range []string{
		`{"hour":"` + view.Hourly[3].Time.Format(time.RFC3339) + `"}`, `{"day":"` + view.Daily[1].Date + `"}`,
	} {
		if code, answer := r.change(http.MethodPut, forecastPreview, entry); code != http.StatusOK {
			t.Fatalf("%s answered %d %v", entry, code, answer)
		}
		r.shows("weather", "forecast")
	}
	if code, answer := r.change(http.MethodDelete, forecastPreview, ""); code != http.StatusOK {
		t.Errorf("the end answered %d %v", code, answer)
	}
	r.shows("planets", "chosen")
}

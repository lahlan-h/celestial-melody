package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/library"
	"github.com/lahlan-h/celestial-melody/internal/updater"
	"github.com/lahlan-h/celestial-melody/internal/weather"
)

// What the status and the dashboard's answers must not claim.

func isThere(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestACardThatCannotBeUsedIsSaidToKeepNothingAlthoughChangesAreTaken(t *testing.T) {
	// device/helpers/start-app gives the app a directory in /run when the card's own cannot be used
	directory, err := os.MkdirTemp("/run", "celestial-test-*")
	if err != nil {
		t.Skipf("only root can write there: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(directory) })

	r := startAppIn(t, directory, false, nil)
	r.connectPanel()
	if storage := r.status()["storage"].(map[string]any); storage["read_only"] != true {
		t.Errorf("storage = %v, want read_only", storage)
	}
	// Until it is unplugged the switch works all the same
	r.set(`{"power":"off"}`)
	r.shows("off", "power")
}

func TestACardThatStopsTakingWritesIsSaidToKeepNothing(t *testing.T) {
	a := idleApp(t, t.TempDir())
	for _, test := range []struct {
		what   string
		report *updater.Status
		want   bool
	}{
		{"before the updater has spoken", nil, false},
		{"on a good card", &updater.Status{DataUsable: true}, false},
		{"once the card has failed", &updater.Status{DataUsable: false}, true},
	} {
		a.updaterSeen.Store(test.report)
		if storage := a.storageStatus(device.Reading[device.Disk]{}); storage.ReadOnly != test.want {
			t.Errorf("%s: storage = %+v", test.what, storage)
		}
	}
}

func TestADisplayWhoseCardHasFailedStillGoesDarkAndShowsAnotherScreen(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	r := startAppIn(t, directory, false, clockIsSet)
	r.connectPanel()
	r.shows("planets", "chosen")
	r.set(`{"schedule":{"enabled":true,"entries":[{"from":"00:00","to":"23:59","show":"photos"},` +
		`{"from":"23:59","to":"00:00","show":"photos"}]}}`)
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct{ method, path, change, showing, because string }{
		{http.MethodPost, "/api/display", `{"layout":"weather"}`, "weather", "chosen"},
		{http.MethodPatch, "/api/settings", `{"power":"off"}`, "off", "power"},
		{http.MethodPatch, "/api/settings", `{"power":"on"}`, "weather", "chosen"},
	} {
		if code, _ := r.change(test.method, test.path, test.change); code != http.StatusInsufficientStorage {
			t.Errorf("%s answered %d, want to hear that it is not kept", test.change, code)
		}
		r.shows(test.showing, test.because)
	}
}

func TestAChangeTheCardRefusesIsNoticedWithoutTheUpdater(t *testing.T) {
	for _, test := range []struct {
		what   string
		cause  error
		refuse func(a *App, response http.ResponseWriter, cause error)
		want   bool
	}{
		{"a setting on a failed card", syscall.EROFS, (*App).refuseUnsaved, true},
		{"an album on a failed card", fmt.Errorf("%w (%w)", library.ErrCannotSave, syscall.EIO), (*App).refuse, true},
		{"a setting on a full card", syscall.ENOSPC, (*App).refuseUnsaved, false},
		{"a photo on a full card", fmt.Errorf("%w (%w)", library.ErrStorageFull, syscall.ENOSPC), (*App).refuse, false},
	} {
		a := idleApp(t, t.TempDir())
		a.updaterSeen.Store(&updater.Status{DataUsable: true})
		answer := httptest.NewRecorder()
		test.refuse(a, answer, test.cause)
		if storage := a.storageStatus(device.Reading[device.Disk]{}); answer.Code != http.StatusInsufficientStorage ||
			storage.ReadOnly != test.want {
			t.Errorf("%s: answered %d, storage = %+v", test.what, answer.Code, storage)
		}
	}

	// By the way that a change of the settings takes
	directory := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	a := idleApp(t, directory)
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	if a.patchSettings(httptest.NewRecorder(), []byte(`{"brightness":35}`), false) || a.keepsChanges() {
		t.Error("a setting that could not be saved left the card looking well")
	}
}

func TestAForecastFromTheCardIsNotTheWeatherNowWhileTheClockIsNotSet(t *testing.T) {
	forecast, err := os.ReadFile("../weather/testdata/melbourne.json")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	r := startConfigured(t, Config{DataDirectory: directory, Transport: roundTripper(
		func(*http.Request) (*http.Response, error) { return answerWith(http.StatusOK, forecast) })}, nil)
	r.set(melbourne)
	deadline := time.Now().Add(patience)
	for !isThere(filepath.Join(directory, weather.CacheFileName)) {
		if time.Now().After(deadline) {
			t.Fatal("the forecast never reached the card")
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Without a battery the clock goes on where it stopped, so the forecast looks minutes old after a month too
	a := idleApp(t, directory)
	currentWeather := func() weather.View {
		answer := httptest.NewRecorder()
		a.serveWeather(answer, nil)
		return decode[weather.View](t, answer, http.StatusOK)
	}
	a.display.clockSynced.Store(false)
	if view := currentWeather(); !view.Stale || view.FetchedAt == nil || view.Current != nil ||
		len(view.Hourly)+len(view.Daily) != 0 {
		t.Errorf("before the clock is set the weather is %+v", view)
	}
	a.display.clockSynced.Store(true)
	if view := currentWeather(); view.Stale || view.Current == nil {
		t.Errorf("once it is set the weather is %+v", view)
	}
}

func TestTheInternetIsNotTakenForReachableBecauseTheWiFiIs(t *testing.T) {
	a := idleApp(t, t.TempDir())
	isConnected := true
	a.internet.next = roundTripper(func(request *http.Request) (*http.Response, error) {
		if !isConnected {
			return noInternet(request)
		}
		// A server that is out of order is an answer too
		return answerWith(http.StatusServiceUnavailable, nil)
	})
	ask := func() {
		request := httptest.NewRequest(http.MethodGet, "https://weather.example/", nil)
		if response, err := a.internet.RoundTrip(request); err == nil {
			response.Body.Close()
		}
	}
	expect := func(what string, want bool) {
		t.Helper()
		if got := a.internet.isReachable(); got != want {
			t.Errorf("%s: the internet is reachable: %t", what, got)
		}
	}

	expect("before anything was asked", true)
	ask()
	isConnected = false
	ask()
	expect("after one request without an answer", true)
	ask()
	expect("after two", false)
	isConnected = true
	ask()
	expect("after an answer", true)
}

func TestTheStatusTellsTheInternetFromTheWiFi(t *testing.T) {
	r := startApp(t, true, nil)
	r.statusBecomes("a display that is online", "network", func(network map[string]any) bool {
		return network["online"] == true && network["internet"] == true
	})
	r.app.internet.misses.Store(missesBeforeOffline)
	if network := r.status()["network"].(map[string]any); network["online"] != true || network["internet"] != false {
		t.Errorf("without the internet the network is %v", network)
	}
}

func TestAScheduleThatAnotherPhoneChangedIsNotReplaced(t *testing.T) {
	r := startApp(t, false, nil)
	r.set(`{"schedule":{"was":[],"entries":[{"from":"22:30","to":"07:00","show":"off"}]}}`)
	code, body := r.change(http.MethodPatch, "/api/settings",
		`{"schedule":{"was":[],"entries":[{"from":"12:00","to":"13:00","show":"photos"}]}}`)
	if code != http.StatusConflict || body["error"] == "" {
		t.Errorf("a change made from an old list answered %d %v, want 409", code, body)
	}
	if entries := r.app.settings.Current().Schedule.Entries; len(entries) != 1 || entries[0].Show != "off" {
		t.Errorf("the schedule is %v", entries)
	}
}

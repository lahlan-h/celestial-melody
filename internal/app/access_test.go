package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/pin"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

// jsonFrom puts a request with a body to the app as a phone does, with the cookie it may have.
func (r *running) jsonFrom(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r.t.Helper()
	request := changing(r.t, method, path, body)
	if cookie != nil {
		request.AddCookie(cookie)
	}
	return r.ask(request)
}

func (r *running) want(answer *httptest.ResponseRecorder, code int, body string) {
	r.t.Helper()
	if got := strings.TrimSpace(answer.Body.String()); answer.Code != code || got != body {
		r.t.Errorf("answered %d %s, want %d %s", answer.Code, got, code, body)
	}
}

func sessionOf(t *testing.T, answer *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookies := answer.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookie || !cookies[0].HttpOnly ||
		cookies[0].SameSite != http.SameSiteLaxMode || cookies[0].Path != "/" || cookies[0].MaxAge <= 0 {
		t.Fatalf("the answer sets the cookies %v, want one lasting session", cookies)
	}
	return cookies[0]
}

// lock sets the PIN 1234 and returns the session of the phone that did.
func (r *running) lock() *http.Cookie {
	r.t.Helper()
	answer := r.jsonFrom(http.MethodPut, "/api/pin", `{"new":"1234"}`, nil)
	r.want(answer, http.StatusOK, "{}")
	return sessionOf(r.t, answer)
}

// Every route there is, so that a new one cannot be left out of the lock by accident.
var lockedRoutes = []string{
	"PUT /api/pin", "DELETE /api/pin", "POST /api/device/reset", "GET /api/status", "GET /api/release-notes",
	"GET /api/preview", "POST /api/display",
	"POST /api/display/slideshow", "GET /api/special-days", "GET /api/settings", "PATCH /api/settings", "GET /api/albums",
	"POST /api/albums", "GET /api/albums/x", "PATCH /api/albums/x", "DELETE /api/albums/x",
	"POST /api/albums/x/photos", "DELETE /api/albums/x/photos/y", "PUT /api/albums/x/order",
	"GET /api/photos/x/image", "GET /api/photos/x/thumb", "GET /api/weather", "GET /api/weather/places",
	"GET /api/art/weather/clear-day.png", "GET /api/art/screens/planets", "GET /api/art/widgets/moon",
	"GET /api/art/forests/x", "GET /api/forests",
	"POST /api/display/special", "DELETE /api/display/special", "PUT /api/display/forecast-preview",
	"DELETE /api/display/forecast-preview", "GET /api/spotify", "POST /api/spotify/login",
	"POST /api/spotify/unlink", "GET /api/spotify/cover", "POST /api/update/check", "POST /api/update/install",
	"POST /api/update/revert", "GET /api/anything-else",
}

func TestEveryRouteIsBehindThePINExceptThoseThatLeadToIt(t *testing.T) {
	r := startApp(t, true, nil)
	r.lock()

	for _, route := range lockedRoutes {
		method, path, _ := strings.Cut(route, " ")
		r.want(r.jsonFrom(method, path, `{}`, nil), http.StatusUnauthorized, `{"error":"locked"}`)
	}
	for _, path := range []string{"/", "/console", "/healthz", "/api/session", "/api/spotify/callback"} {
		if answer := r.ask(httptest.NewRequest(http.MethodGet, path, nil)); answer.Code == http.StatusUnauthorized {
			t.Errorf("GET %s is locked", path)
		}
	}
	forged := &http.Cookie{Name: sessionCookie, Value: "forged"}
	r.want(r.jsonFrom(http.MethodGet, "/api/settings", "", forged), http.StatusUnauthorized, `{"error":"locked"}`)

	// The updater asks about a phone's session from the device itself, and must hear about the session
	asked := httptest.NewRequest(http.MethodGet, "http://127.0.0.1/api/session", nil)
	asked.RemoteAddr = "127.0.0.1:40000"
	asked.AddCookie(forged)
	answer := httptest.NewRecorder()
	r.app.Handler().ServeHTTP(answer, asked)
	if !strings.Contains(answer.Body.String(), `"locked":true`) {
		t.Errorf("the device itself was told of a forged session: %s", answer.Body)
	}

	// The updater and the acceptance scripts ask from the device itself
	if code, _ := r.get("/api/status"); code != http.StatusOK {
		t.Errorf("the status answered the device itself %d", code)
	}
}

func TestEveryChangingRouteIsGuarded(t *testing.T) {
	r := startApp(t, true, nil)
	routes := append(slices.Clone(lockedRoutes), "POST /api/setup/wifi", "POST /api/unlock", "PATCH /api/dev")
	for _, route := range routes {
		method, path, _ := strings.Cut(route, " ")
		if method == http.MethodGet {
			continue
		}
		request := changing(t, method, path, `{}`)
		request.Header.Del("X-Celestial")
		if answer := r.ask(request); answer.Code != http.StatusForbidden {
			t.Errorf("%s without the header answered %d, want 403", route, answer.Code)
		}
	}
}

func TestAPINIsSetEnteredAndChanged(t *testing.T) {
	r := startApp(t, false, nil)
	r.want(r.jsonFrom(http.MethodPost, "/api/unlock", `{"pin":"1234"}`, nil), http.StatusOK, "{}")
	for _, bad := range []string{"", "123", "12345", "12a4"} {
		r.want(r.jsonFrom(http.MethodPut, "/api/pin", `{"new":"`+bad+`"}`, nil), http.StatusBadRequest,
			`{"error":"The PIN must be 4 digits."}`)
	}
	first := r.lock()

	session := func(cookie *http.Cookie) string {
		return strings.TrimSpace(r.jsonFrom(http.MethodGet, "/api/session", "", cookie).Body.String())
	}
	want := `{"version":"9.8.7","dev":false,"setup":"done","locked":true,"pin_set":true}`
	if got := session(nil); got != want {
		t.Errorf("the session of a stranger is %s, want %s", got, want)
	}
	if got := session(first); !strings.Contains(got, `"locked":false`) {
		t.Errorf("the session of the phone that set the PIN is %s", got)
	}

	r.want(r.jsonFrom(http.MethodPost, "/api/unlock", `{"pin":"9999"}`, nil), http.StatusUnauthorized,
		`{"error":"That PIN isn't right. Try again."}`)
	second := sessionOf(t, r.jsonFrom(http.MethodPost, "/api/unlock", `{"pin":"1234"}`, nil))
	if answer := r.jsonFrom(http.MethodGet, "/api/settings", "", second); answer.Code != http.StatusOK {
		t.Errorf("an unlocked phone was answered %d", answer.Code)
	}

	r.want(r.jsonFrom(http.MethodPut, "/api/pin", `{"current":"0000","new":"5678"}`, second),
		http.StatusUnauthorized, `{"error":"That PIN isn't right. Try again."}`)
	third := sessionOf(t, r.jsonFrom(http.MethodPut, "/api/pin", `{"current":"1234","new":"5678"}`, second))
	r.want(r.jsonFrom(http.MethodGet, "/api/settings", "", first), http.StatusUnauthorized, `{"error":"locked"}`)
	if answer := r.jsonFrom(http.MethodGet, "/api/settings", "", third); answer.Code != http.StatusOK {
		t.Errorf("the phone that changed the PIN was answered %d", answer.Code)
	}
}

func TestThePINIsRemovedByWhoKnowsIt(t *testing.T) {
	r := startApp(t, false, nil)
	phone := r.lock()

	r.want(r.jsonFrom(http.MethodDelete, "/api/pin", `{"current":"0000"}`, phone), http.StatusUnauthorized,
		`{"error":"That PIN isn't right. Try again."}`)
	r.want(r.jsonFrom(http.MethodGet, "/api/settings", "", nil), http.StatusUnauthorized, `{"error":"locked"}`)

	r.want(r.jsonFrom(http.MethodDelete, "/api/pin", `{"current":"1234"}`, phone), http.StatusOK, "{}")
	if answer := r.jsonFrom(http.MethodGet, "/api/settings", "", nil); answer.Code != http.StatusOK {
		t.Errorf("without a PIN a stranger was answered %d", answer.Code)
	}
	// Asked for again, as when the first answer was lost on the way
	r.want(r.jsonFrom(http.MethodDelete, "/api/pin", `{"current":"1234"}`, nil), http.StatusOK, "{}")
}

func TestTooManyWrongPINsSayHowLongToWait(t *testing.T) {
	r := startApp(t, false, nil)
	r.lock()
	for range 20 {
		answer := r.jsonFrom(http.MethodPost, "/api/unlock", `{"pin":"0000"}`, nil)
		if answer.Code == http.StatusUnauthorized {
			continue
		}
		body := answer.Body.String()
		if answer.Code != http.StatusTooManyRequests || !strings.Contains(body, "Wait a minute") ||
			!strings.Contains(body, `"retry_after_seconds":60`) && !strings.Contains(body, `"retry_after_seconds":59`) {
			t.Errorf("the lockout answered %d %s", answer.Code, body)
		}
		return
	}
	t.Error("nobody was locked out after 20 wrong PINs")
}

func TestSetupShowsItsCodeTakesTheDetailsAndEnds(t *testing.T) {
	var network *wifi.Fake
	r := startApp(t, false, func(a *App) {
		network = wifi.NewFake("")
		a.setup = wifi.New(network, 80, a.config.DataDirectory, time.Now(), a.config.Log)
	})
	r.connectPanel()
	r.statusBecomes("the setup's QR code", "display", func(display map[string]any) bool {
		return display["showing"] == "setup"
	})
	if answer := r.jsonFrom(http.MethodGet, "/api/session", "", nil); !strings.Contains(answer.Body.String(),
		`"setup":"needed"`) {
		t.Fatalf("the session is %s", answer.Body)
	}

	r.want(r.jsonFrom(http.MethodPost, "/api/setup/wifi", `{"ssid":"Home","password":"long enough","pin":"12"}`, nil),
		http.StatusBadRequest, `{"error":"The PIN must be 4 digits."}`)
	for _, body := range []string{`{"ssid":"","password":"long enough","pin":"1234"}`,
		`{"ssid":"Home","password":"short","pin":"1234"}`, `{"ssid":"Home","pass":"x"}`} {
		if answer := r.jsonFrom(http.MethodPost, "/api/setup/wifi", body, nil); answer.Code != http.StatusBadRequest {
			t.Errorf("%s answered %d %s", body, answer.Code, answer.Body)
		}
	}
	if r.app.guard.IsSet() {
		t.Error("refused details set a PIN")
	}

	answer := r.jsonFrom(http.MethodPost, "/api/setup/wifi",
		`{"ssid":"Home","password":"long enough","pin":"1234"}`, nil)
	r.want(answer, http.StatusAccepted, "{}")
	r.want(r.jsonFrom(http.MethodPost, "/api/setup/wifi", `{"ssid":"Home","password":"long enough","pin":"1234"}`,
		nil), http.StatusConflict, `{"error":"The display isn't waiting for Wi-Fi details."}`)

	r.statusBecomes("the home network", "network", func(network map[string]any) bool {
		return network["online"] == true && network["address"] == "192.168.1.20"
	})
	// The code of the new address stays until a phone has followed it
	r.statusBecomes("the code of the new address", "display", func(display map[string]any) bool {
		return display["showing"] == "setup"
	})
	if !r.app.guard.IsSet() {
		t.Error("the chosen PIN is not set")
	}
	r.jsonFrom(http.MethodGet, "/api/session", "", nil)
	r.statusBecomes("the chosen layout", "display", func(display map[string]any) bool {
		return display["showing"] == "planets"
	})
}

func TestNothingButSetupIsOpenWhileTheDisplayIsBeingSetUp(t *testing.T) {
	// A display without a PIN, as a reset leaves it
	r := startApp(t, false, func(a *App) {
		a.setup = wifi.New(wifi.NewFake(""), 80, a.config.DataDirectory, time.Now(), a.config.Log)
	})
	r.waitForSetup()
	for _, route := range lockedRoutes {
		method, path, _ := strings.Cut(route, " ")
		r.want(r.jsonFrom(method, path, `{}`, nil), http.StatusUnauthorized, `{"error":"locked"}`)
	}
	if code, _ := r.get("/api/status"); code != http.StatusOK {
		t.Errorf("the status answered the device itself %d", code)
	}
}

func TestAPINIsReplacedOverTheHotspotOnlyOnceTheNewNetworkIsJoined(t *testing.T) {
	r := startApp(t, false, func(a *App) {
		if err := a.guard.Set("1234"); err != nil {
			t.Fatal(err)
		}
		a.setup = wifi.New(wifi.NewFake(""), 80, a.config.DataDirectory, time.Now(), a.config.Log)
	})
	submit := func(password string) {
		t.Helper()
		answer := r.jsonFrom(http.MethodPost, "/api/setup/wifi",
			`{"ssid":"Home","password":"`+password+`","pin":"5678"}`, nil)
		r.want(answer, http.StatusAccepted, "{}")
		if cookies := answer.Result().Cookies(); len(cookies) != 0 {
			t.Errorf("a phone was let in with %v before the network was joined", cookies)
		}
	}
	isPIN := func(entered string) bool {
		_, err := r.app.guard.Unlock(netip.MustParseAddr("192.168.1.50"), entered)
		return err == nil
	}

	r.waitForSetup()
	submit("wrong")
	r.waitForSetup()
	if !isPIN("1234") {
		t.Error("details that did not work replaced the PIN")
	}
	submit("long enough")
	for deadline := time.Now().Add(patience); r.app.setup.IsUnderWay(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("setup never ended")
		}
	}
	if !isPIN("5678") {
		t.Error("the new PIN does not work")
	}
}

func TestAPhoneInUseIsGivenItsSessionAnew(t *testing.T) {
	r := startApp(t, false, nil)
	cookie := r.lock()
	if renewed := sessionOf(t, r.jsonFrom(http.MethodGet, "/api/session", "", cookie)); renewed.Value != cookie.Value {
		t.Error("the session is another one")
	}
	forged := &http.Cookie{Name: sessionCookie, Value: "forged"}
	for _, stranger := range []*http.Cookie{nil, forged} {
		if cookies := r.jsonFrom(http.MethodGet, "/api/session", "", stranger).Result().Cookies(); len(cookies) != 0 {
			t.Errorf("a stranger was given %v", cookies)
		}
	}
}

func TestAChangedPINEndsThePreviewsThatAreOpen(t *testing.T) {
	r := startApp(t, false, nil)
	cookie := r.lock()
	request := httptest.NewRequest(http.MethodGet, "http://192.168.1.20/api/preview", nil)
	request.RemoteAddr = "192.168.1.50:40000"
	request.AddCookie(cookie)
	ended := make(chan struct{})
	go func() {
		r.app.Handler().ServeHTTP(&streamRecorder{httptest.NewRecorder()}, request)
		close(ended)
	}()
	select {
	case <-ended:
		t.Fatal("the preview ended by itself")
	case <-time.After(200 * time.Millisecond):
	}

	r.want(r.jsonFrom(http.MethodPut, "/api/pin", `{"current":"1234","new":"5678"}`, cookie), http.StatusOK, "{}")
	select {
	case <-ended:
	case <-time.After(patience):
		t.Error("the preview goes on after the PIN has changed")
	}
}

// streamRecorder is a recorder that takes the deadlines a stream sets.
type streamRecorder struct{ *httptest.ResponseRecorder }

func (*streamRecorder) SetWriteDeadline(time.Time) error { return nil }

func TestAWebsitePointedAtTheDisplayCanReadNothing(t *testing.T) {
	r := startApp(t, false, nil) // without a PIN
	for host, want := range map[string]int{
		"evil.test": http.StatusForbidden, "192.168.1.20": http.StatusOK, "celestial.local": http.StatusOK,
	} {
		for _, path := range []string{"/api/settings", "/api/albums", "/api/status"} {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Host = host
			if answer := r.ask(request); answer.Code != want {
				t.Errorf("%s answered %s %d, want %d", path, host, answer.Code, want)
			}
		}
	}
}

func (r *running) waitForSetup() {
	r.t.Helper()
	for deadline := time.Now().Add(patience); r.app.setup.Status().Setup != wifi.SetupNeeded; {
		if time.Now().After(deadline) {
			r.t.Fatal("setup never began")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAResetForgetsWhatIsPersonalAndStartsSetupAgain(t *testing.T) {
	r := startApp(t, true, nil)
	r.set(`{"brightness":35,"test_pattern":"grey",
		"special_days":{"birthday":"2024-03-09","anniversary":"2024-03-10","new_year":false}}`)
	cookie := r.lock()
	r.want(r.jsonFrom(http.MethodPost, "/api/device/reset", `{}`, cookie), http.StatusAccepted, "{}")
	if r.app.guard.IsSet() {
		t.Error("the PIN is still set")
	}
	// From the card, as after the next power cut
	kept := settings.Load(r.app.config.DataDirectory).Current()
	if days := kept.SpecialDays; days.Birthday != nil || days.Anniversary != nil {
		t.Error("the dates are still on the card")
	}
	if kept.TestPattern != "" {
		t.Error("a test pattern is left on")
	}
	if kept.Brightness != 35 || kept.SpecialDays.NewYear {
		t.Errorf("the reset changed other settings too: %+v", kept)
	}
	// Between the answer and the hotspot the display is still on the home Wi-Fi, without a PIN
	r.want(r.jsonFrom(http.MethodGet, "/api/settings", "", nil), http.StatusUnauthorized, `{"error":"locked"}`)
	r.waitForSetup()
}

func TestATestPatternDoesNotHideTheSetupsCode(t *testing.T) {
	r := startApp(t, true, nil)
	r.set(`{"test_pattern":"grey"}`)
	r.shows("test", "test")
	r.app.setup.Reset()
	r.waitForSetup()
	r.shows("setup", "setup")
	r.app.preview.network.Connect(previewNetwork)
	r.shows("test", "test")
}

func TestThePreviewsSwitchEndsTheSetupItBegan(t *testing.T) {
	r := startApp(t, true, nil)
	for _, state := range []string{"needed", "done"} {
		answer := r.jsonFrom(http.MethodPatch, "/api/dev", `{"setup":"`+state+`"}`, nil)
		if answer.Code != http.StatusOK || !strings.Contains(answer.Body.String(), `"setup":"`+state+`"`) {
			t.Errorf("switching setup to %s answered %d %s", state, answer.Code, answer.Body)
		}
	}
}

func TestSetupIsRefusedWhileThePINCouldNotBeSaved(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(directory, 0o750); err != nil {
		t.Fatal(err)
	}
	r := startAppIn(t, directory, false, func(a *App) {
		a.setup = wifi.New(wifi.NewFake(""), 80, a.config.DataDirectory, time.Now(), a.config.Log)
	})
	r.waitForSetup()
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}
	r.want(r.jsonFrom(http.MethodPost, "/api/setup/wifi", `{"ssid":"Home","password":"long enough","pin":"1234"}`,
		nil), http.StatusInsufficientStorage, `{"error":"`+cannotSetUp+`"}`)
	if state := r.app.setup.Status().Setup; state != wifi.SetupNeeded {
		t.Errorf("setup is %q, want it to go on waiting", state)
	}
}

func TestAPINThatCouldNotBeSavedAfterAllIsNotPassedOver(t *testing.T) {
	r := startApp(t, false, func(a *App) {
		a.setup = wifi.New(wifi.NewFake(""), 80, a.config.DataDirectory, time.Now(), a.config.Log)
	})
	r.waitForSetup()
	// Nothing can be renamed onto a directory that holds something, whoever tries
	if err := os.MkdirAll(filepath.Join(r.app.config.DataDirectory, pin.FileName, "in-the-way"), 0o750); err != nil {
		t.Fatal(err)
	}
	r.want(r.jsonFrom(http.MethodPost, "/api/setup/wifi", `{"ssid":"Home","password":"long enough","pin":"1234"}`,
		nil), http.StatusAccepted, "{}")
	r.statusBecomes("a card that is said to keep nothing", "storage", func(storage map[string]any) bool {
		return storage["read_only"] == true
	})
}

func TestAResetDoesNotKeepTheSetupsCodeWaitingForAPiece(t *testing.T) {
	r := startApp(t, true, nil)
	// Before that a visit does not count, and the code of the dashboard's address would cover the piece
	for deadline := time.Now().Add(patience); !r.app.setup.Status().Online; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the display never came online")
		}
	}
	r.jsonFrom(http.MethodGet, "/api/session", "", nil)
	r.shows("planets", "chosen")
	if code, body := r.post("/api/display/special", `{"piece":"new-year"}`); code != http.StatusOK {
		t.Fatalf("the piece was refused: %d %v", code, body)
	}
	r.shows("special", "special")
	r.want(r.jsonFrom(http.MethodPost, "/api/device/reset", `{}`, nil), http.StatusAccepted, "{}")
	began := time.Now()
	r.shows("setup", "setup")
	if waited := time.Since(began); waited > 5*time.Second {
		t.Errorf("the code came after %v", waited)
	}
}

// A link or an image on any website can send a GET to the display from a browser at home, but not the dashboard's
// header with it.
func TestAnotherWebsiteCannotMakeTheDisplaySearchNorManyPhonesAtOnce(t *testing.T) {
	for _, search := range []struct {
		name, path, service, nothingFound string
		atOnce                            int32
	}{
		{"for a book", "/api/books/search?q=anything", "openlibrary.org", `{"docs":[]}`, simultaneousBookSearches},
		{"for a place", "/api/weather/places?q=anything", "geocoding-api.open-meteo.com", `{}`,
			simultaneousPlaceSearches},
	} {
		t.Run(search.name, func(t *testing.T) {
			var now, most, asked atomic.Int32
			r := startConfigured(t, Config{DataDirectory: t.TempDir(), Transport: roundTripper(
				func(request *http.Request) (*http.Response, error) {
					if request.URL.Host != search.service {
						return noInternet(request)
					}
					asked.Add(1)
					if at := now.Add(1); at > most.Load() {
						most.Store(at)
					}
					defer now.Add(-1)
					select {
					case <-time.After(300 * time.Millisecond):
					case <-request.Context().Done():
						return nil, request.Context().Err()
					}
					return answerWith(http.StatusOK, []byte(search.nothingFound))
				})}, nil)

			foreign := r.ask(httptest.NewRequest(http.MethodGet, search.path, nil))
			if foreign.Code != http.StatusForbidden || asked.Load() != 0 {
				t.Errorf("another website's request answered %d and made the display ask the service %d times",
					foreign.Code, asked.Load())
			}

			var phones sync.WaitGroup
			for range 60 {
				phones.Go(func() { r.ask(asking(search.path)) })
			}
			phones.Wait()
			if most.Load() > search.atOnce {
				t.Errorf("%d searches were under way at the service at once", most.Load())
			}
			if asked.Load() == 0 {
				t.Error("no phone's search reached the service")
			}

			// A phone that hangs up ends its search
			ctx, hangUp := context.WithTimeout(t.Context(), 20*time.Millisecond)
			defer hangUp()
			began := time.Now()
			r.ask(asking(search.path).WithContext(ctx))
			if time.Since(began) > 200*time.Millisecond {
				t.Error("a search went on without its phone")
			}
		})
	}
}

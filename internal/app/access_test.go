package app

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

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
	"PUT /api/pin", "DELETE /api/pin", "POST /api/device/reset", "GET /api/status", "GET /api/preview", "POST /api/display",
	"POST /api/display/slideshow", "GET /api/settings", "PATCH /api/settings", "GET /api/albums",
	"POST /api/albums", "GET /api/albums/x", "PATCH /api/albums/x", "DELETE /api/albums/x",
	"POST /api/albums/x/photos", "DELETE /api/albums/x/photos/y", "PUT /api/albums/x/order",
	"GET /api/photos/x/image", "GET /api/photos/x/thumb", "GET /api/weather", "GET /api/weather/places",
	"GET /api/art/weather/clear-day.png", "GET /api/art/screens/planets", "GET /api/art/widgets/moon",
	"POST /api/display/special", "DELETE /api/display/special", "GET /api/spotify", "POST /api/spotify/login",
	"POST /api/spotify/unlink", "GET /api/spotify/cover", "POST /api/update/check", "POST /api/update/install",
	"POST /api/update/revert", "GET /api/dev", "PATCH /api/dev", "GET /api/anything-else",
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

	// The updater and the acceptance scripts ask from the device itself
	if code, _ := r.get("/api/status"); code != http.StatusOK {
		t.Errorf("the status answered the device itself %d", code)
	}
}

func TestEveryChangingRouteIsGuarded(t *testing.T) {
	r := startApp(t, true, nil)
	routes := append(slices.Clone(lockedRoutes), "POST /api/setup/wifi", "POST /api/unlock")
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
		a.setup = wifi.New(network, 80, a.config.DataDirectory, a.config.Log)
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
	cookie := sessionOf(t, answer)
	r.want(r.jsonFrom(http.MethodPost, "/api/setup/wifi", `{"ssid":"Home","password":"long enough","pin":"1234"}`,
		cookie), http.StatusConflict, `{"error":"The display isn't waiting for Wi-Fi details."}`)

	r.statusBecomes("the home network", "network", func(network map[string]any) bool {
		return network["online"] == true && network["address"] == "192.168.1.20"
	})
	// The code of the new address stays until a phone has followed it
	r.statusBecomes("the code of the new address", "display", func(display map[string]any) bool {
		return display["showing"] == "setup"
	})
	r.jsonFrom(http.MethodGet, "/api/session", "", cookie)
	r.statusBecomes("the chosen layout", "display", func(display map[string]any) bool {
		return display["showing"] == "planets"
	})
}

func TestAResetForgetsTheLoginsAndStartsSetupAgain(t *testing.T) {
	r := startApp(t, true, nil)
	cookie := r.lock()
	r.want(r.jsonFrom(http.MethodPost, "/api/device/reset", `{}`, cookie), http.StatusAccepted, "{}")
	if r.app.guard.IsSet() {
		t.Error("the PIN is still set")
	}
	deadline := time.Now().Add(patience)
	for r.app.setup.Status().Setup != wifi.SetupNeeded {
		if time.Now().After(deadline) {
			t.Fatal("setup never started again")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

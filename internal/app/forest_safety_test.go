package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

func TestNoSpellingOfAForestsAddressGetsRoundThePIN(t *testing.T) {
	r := startApp(t, false, nil)
	r.lock()
	for _, route := range []string{
		"GET /api/forests", "HEAD /api/forests", "POST /api/forests", "GET /api/forests/", "GET //api/forests",
		"GET /api/./forests", "GET /x/../api/forests", "GET /api/art/forests/moon-ring", "HEAD /api/art/forests/moon-ring",
		"GET /api/art/forests/", "GET /api/art//forests/moon-ring", "GET /api/art/forests/..%2F..%2Fsession",
		"DELETE /api/art/forests/moon-ring",
	} {
		method, path, _ := strings.Cut(route, " ")
		answer := r.ask(httptest.NewRequest(method, "http://192.168.1.20"+path, nil))
		// A path that is not in its shortest form is sent on to the one that is, which is locked
		isSentOn := answer.Code >= 300 && answer.Code < 400
		if answer.Code != http.StatusUnauthorized && !isSentOn ||
			strings.Contains(answer.Body.String(), "backgrounds") || strings.Contains(answer.Body.String(), "PNG") {
			t.Errorf("%s answered %d %.80q", route, answer.Code, answer.Body)
		}
	}
}

func TestAForestIsNotDrawnForAnotherWebsite(t *testing.T) {
	r := startApp(t, false, nil)
	for _, path := range []string{"/api/forests", "/api/art/forests/moon-ring"} {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Host = "rebound.example.org"
		if answer := r.ask(request); answer.Code != http.StatusForbidden {
			t.Errorf("%s answered %d under another name", path, answer.Code)
		}
	}
}

func TestWhatIsWrongWithAForestIsNeitherRepeatedNorLogged(t *testing.T) {
	r := startApp(t, false, nil)
	const marker = "INJECTED"
	for _, value := range []string{
		`"<script>` + marker + `</script>"`, `"` + marker + `\nfake line"`, `"../../` + marker + `"`, `"` + marker + `\u0000"`,
		`"` + strings.Repeat(marker, 3000) + `"`, `{"` + marker + `":1}`, `["` + marker + `"]`, `1e400`, `-1`, `255`, `256`, `null`,
	} {
		for _, name := range []string{"background", "clock_position", "clock_size", "clock_color", "clock_shown"} {
			answer := r.jsonFrom(http.MethodPatch, "/api/settings", `{"forest":{"`+name+`":`+value+`}}`, nil)
			if answer.Code != http.StatusBadRequest || strings.Contains(answer.Body.String(), marker) {
				t.Errorf("forest.%s of %.40s answered %d %.200s", name, value, answer.Code, answer.Body)
			}
		}
	}
	for _, name := range []string{marker, marker + "%0Afake", "%3Cscript%3E" + marker} {
		if answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/art/forests/"+name, nil)); answer.Code !=
			http.StatusNotFound || strings.Contains(answer.Body.String(), marker) {
			t.Errorf("%s answered %d %s", name, answer.Code, answer.Body)
		}
	}
	if got, want := r.app.settings.Current().Forest, settings.Defaults().Forest; got != want {
		t.Errorf("the forest is %+v after changes that were refused, want %+v", got, want)
	}
	if strings.Contains(r.log.String(), marker) {
		t.Errorf("the log repeats it: %s", r.log)
	}
}

// Only worth its time under the race detector: the pictures share the painted forests with the render loop.
func TestForestsAreDrawnForManyPhonesWhileTheDisplayShowsThem(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.post("/api/display", `{"layout":"forest"}`)
	r.shows("forest", "chosen")

	var phones sync.WaitGroup
	for range 4 {
		phones.Go(func() {
			for _, background := range scene.ForestBackgrounds() {
				for _, path := range []string{"forests/" + background, "screens/forest", "screens/weather", "screens/planets"} {
					if answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/art/"+path, nil)); answer.Code != http.StatusOK {
						t.Errorf("%s answered %d", path, answer.Code)
					}
				}
			}
		})
	}
	for _, background := range scene.ForestBackgrounds() {
		r.set(`{"forest":{"background":"` + background + `","clock_size":"large","clock_seconds":true}}`)
	}
	phones.Wait()
	r.shows("forest", "chosen")
}

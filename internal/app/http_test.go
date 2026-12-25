package app

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

func keysOf(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func TestHealthHasTheShapeTheUpdaterReads(t *testing.T) {
	r := startApp(t, false, nil)

	code, body := r.get("/healthz")
	if code != http.StatusOK {
		t.Fatalf("/healthz answered %d: %s", code, body)
	}
	var report map[string]any
	if err := json.Unmarshal(body, &report); err != nil {
		t.Fatalf("/healthz answered %s: %v", body, err)
	}
	want := map[string]any{
		"version": testVersion,
		"ready":   false,
		"panel":   map[string]any{"connected": false, "answered_ratio": 0.0, "lit": false},
	}
	if !reflect.DeepEqual(report, want) {
		t.Errorf("/healthz = %s\nwant %v", body, want)
	}
}

func TestTheAppIsReadyOnceThePanelIsConnectedAndStaysReadyWhenItGoes(t *testing.T) {
	r := startApp(t, false, nil)

	// The listener is bound and the settings are loaded, but there is no panel yet
	time.Sleep(200 * time.Millisecond)
	if report := r.health(); report.Ready || report.Panel.Connected || report.Panel.Lit {
		t.Fatalf("without a panel the health check says %+v, want not ready, not connected, not lit", report)
	}

	r.connectPanel()
	for _, shown := range []int{30, 30} {
		if err := r.panel.SendStats(panelclient.Stats{Ticks: 30, FramesShown: shown}); err != nil {
			t.Fatal(err)
		}
	}
	r.eventually("an answering app", func(report health) bool { return report.Panel.AnsweredRatio == 1 })

	r.panel.Stop()
	report := r.eventually("the panel gone", func(report health) bool { return !report.Panel.Connected })
	if !report.Ready {
		t.Error("ready went back to false when the panel left; it says start-up has finished, which it has")
	}
	if report.Panel.AnsweredRatio != 0 {
		t.Errorf("answered ratio is %v with no panel, want 0", report.Panel.AnsweredRatio)
	}

	if err := r.panel.Start(); err != nil {
		t.Fatal(err)
	}
	r.eventually("the panel back", func(report health) bool { return report.Panel.Connected })
}

func TestAnsweredRatioComesFromThePanelsLastFullReportWhileLit(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()

	send := func(stats panelclient.Stats) {
		t.Helper()
		if err := r.panel.SendStats(stats); err != nil {
			t.Fatal(err)
		}
	}
	ratioBecomes := func(want float64) {
		t.Helper()
		r.eventually("the answered ratio", func(report health) bool {
			return math.Abs(report.Panel.AnsweredRatio-want) < 0.001
		})
	}
	// received waits until the app has taken in the report that carries this many major faults,
	// which marks a report here, and returns the ratio it then gives
	received := func(majorFaults int) float64 {
		t.Helper()
		deadline := time.Now().Add(patience)
		for {
			panel := r.status()["panel"].(map[string]any)
			if stats, _ := panel["stats"].(map[string]any); stats["major_faults"] == float64(majorFaults) {
				return r.health().Panel.AnsweredRatio
			}
			if time.Now().After(deadline) {
				t.Fatalf("the app never took in report %d; its panel status is %v", majorFaults, panel)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	// The first report on a connection covers time from before the app connected
	send(panelclient.Stats{Ticks: 30, FramesShown: 3, MajorFaults: 1})
	if ratio := received(1); ratio != 0 {
		t.Errorf("after the first report on a connection the ratio is %v, want it left at 0", ratio)
	}
	send(panelclient.Stats{Ticks: 30, FramesShown: 29})
	ratioBecomes(29.0 / 30)

	// The period in which the app switched the panel off has ticks it answered with OFF, not a frame,
	// and a period with no ticks says nothing at all: both leave the ratio alone
	send(panelclient.Stats{Ticks: 12, FramesShown: 3, State: panelclient.StateOffByRequest, MajorFaults: 2})
	if ratio := received(2); math.Abs(ratio-29.0/30) > 0.001 {
		t.Errorf("after a report from a panel that is off the ratio is %v, want it left at 29/30", ratio)
	}
	send(panelclient.Stats{MajorFaults: 3})
	if ratio := received(3); math.Abs(ratio-29.0/30) > 0.001 {
		t.Errorf("after a report of a period without ticks the ratio is %v, want it left at 29/30", ratio)
	}
	send(panelclient.Stats{Ticks: 30, FramesShown: 15})
	ratioBecomes(0.5)
}

func TestInDevTheTickerStandsInForAConnectedPanel(t *testing.T) {
	r := startApp(t, true, nil)

	report := r.eventually("a ready app", func(report health) bool { return report.Ready && report.Panel.Lit })
	if !report.Panel.Connected || report.Panel.AnsweredRatio != 1 {
		t.Errorf("health in --dev = %+v, want connected with every frame answered", report)
	}
	if panel := r.status()["panel"].(map[string]any); panel["simulated"] != true || panel["stats"] != nil {
		t.Errorf("panel in --dev = %v, want simulated with no statistics", panel)
	}
}

func TestStatusHasEverySectionAndThePanelsOwnFieldNames(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()
	sent := panelclient.Stats{
		Ticks: 30, FramesShown: 29, LateTicks: 2, WorstOverrunMicroseconds: 1250, OverrunSumMicroseconds: 1900,
		LongestRepeatRun: 1, MajorFaults: 7, TemperatureMillidegrees: 48312, State: panelclient.StateRunning,
	}
	if err := r.panel.SendStats(sent); err != nil {
		t.Fatal(err)
	}

	var report map[string]any
	deadline := time.Now().Add(patience)
	for {
		report = r.status()
		if report["panel"].(map[string]any)["stats"] != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the panel's statistics never showed up in the status")
		}
		time.Sleep(10 * time.Millisecond)
	}

	wantKeys := []string{"device", "display", "network", "panel", "ready", "storage", "thermal", "time",
		"updater", "uptime_seconds", "version"}
	if keys := keysOf(report); !reflect.DeepEqual(keys, wantKeys) {
		t.Errorf("status has the sections %v, want %v", keys, wantKeys)
	}
	if report["version"] != testVersion {
		t.Errorf("version = %v", report["version"])
	}

	panel := report["panel"].(map[string]any)
	wantStats := map[string]any{
		"ticks": 30.0, "frames_shown": 29.0, "late_ticks": 2.0, "worst_overrun_us": 1250.0,
		"overrun_sum_us": 1900.0, "longest_repeat_run": 1.0, "major_faults": 7.0, "temperature_mc": 48312.0,
		"state": 0.0,
	}
	if !reflect.DeepEqual(panel["stats"], wantStats) {
		t.Errorf("panel.stats = %v\nwant %v", panel["stats"], wantStats)
	}
	wantHello := map[string]any{"refresh_hz": 150.0, "refreshes_per_frame": 5.0, "width": 64.0, "height": 64.0}
	if !reflect.DeepEqual(panel["hello"], wantHello) {
		t.Errorf("panel.hello = %v, want %v", panel["hello"], wantHello)
	}

	display := report["display"].(map[string]any)
	delete(display, "scenes")
	// It follows the calendar: see TestThePreviewsClockCanBeSetToAnyDay
	delete(display, "christmas_countdown_offered")
	wantDisplay := map[string]any{"showing": "planets", "because": "chosen", "layout": "planets",
		"paused": false, "photo": nil, "between": "", "brightness": 60.0, "scene": "", "piece": "",
		"until": nil, "then": nil, "by_hand": false}
	if !reflect.DeepEqual(display, wantDisplay) {
		t.Errorf("display = %v\nwant %v", display, wantDisplay)
	}
	if thermal := report["thermal"].(map[string]any); thermal["brightness_cap_percent"] != 100.0 ||
		thermal["panel_off"] != false {
		t.Errorf("thermal = %v, want no cap and the panel on", thermal)
	}
	if storage := report["storage"].(map[string]any); storage["read_only"] != false ||
		storage["total_bytes"].(float64) <= 0 || storage["photo_count"] != 0.0 {
		t.Errorf("storage = %v, want writable, with a size", storage)
	}
	// Real values from this machine's /proc: memory is one every Linux has
	memory := report["device"].(map[string]any)["memory"].(map[string]any)
	value, isMeasured := memory["value"].(map[string]any)
	if !isMeasured || value["total_bytes"].(float64) <= 0 {
		t.Errorf("device.memory = %v, want a real reading", memory)
	}
}

// The acceptance scripts in device/acceptance pick the panel's numbers out of the status with a
// pattern, taking the first match of each name.
func TestTheAppTellsWhatItsVersionBrought(t *testing.T) {
	encoded := base64.StdEncoding.EncodeToString([]byte("It sings.\nIt dances."))
	for name, test := range map[string]struct{ encoded, want, logged string }{
		"notes":        {encoded, `["It sings.","It dances."]`, ""},
		"no notes":     {"", `[]`, "cannot say what is new"},
		"broken notes": {"It sings.", `[]`, "cannot say what is new"},
	} {
		t.Run(name, func(t *testing.T) {
			var logged bytes.Buffer
			r := startConfigured(t, Config{DataDirectory: t.TempDir(), Notes: test.encoded}, func(a *App) {
				logged.Write(a.config.Log.Writer().(*lockedWriter).buffer.Bytes())
			})
			code, body := r.get("/api/release-notes")
			want := `{"version":"` + testVersion + `","notes":` + test.want + "}\n"
			if code != http.StatusOK || string(body) != want {
				t.Errorf("answered %d %s, want %s", code, body, want)
			}
			if said := logged.String(); !strings.Contains(said, test.logged) || (test.logged == "" && said != "") {
				t.Errorf("logged %q, want %q", said, test.logged)
			}
		})
	}
}

func TestTheFirstNumberUnderEachPanelFieldNameIsThePanels(t *testing.T) {
	r := startApp(t, false, nil)
	r.connectPanel()
	sent := map[string]int{
		"ticks": 31, "frames_shown": 32, "late_ticks": 33, "worst_overrun_us": 34, "overrun_sum_us": 35,
		"longest_repeat_run": 36, "major_faults": 37, "temperature_mc": 38,
	}
	stats := panelclient.Stats{
		Ticks: 31, FramesShown: 32, LateTicks: 33, WorstOverrunMicroseconds: 34, OverrunSumMicroseconds: 35,
		LongestRepeatRun: 36, MajorFaults: 37, TemperatureMillidegrees: 38,
	}
	if err := r.panel.SendStats(stats); err != nil {
		t.Fatal(err)
	}

	var body []byte
	deadline := time.Now().Add(patience)
	for !strings.Contains(string(body), `"ticks"`) {
		if time.Now().After(deadline) {
			t.Fatalf("the panel's statistics never showed up in %s", body)
		}
		time.Sleep(10 * time.Millisecond)
		_, body = r.get("/api/status")
	}

	for name, want := range sent {
		found := regexp.MustCompile(`"` + name + `"\s*:\s*(-?[0-9]+)`).FindSubmatch(body)
		if found == nil || string(found[1]) != strconv.Itoa(want) {
			t.Errorf("the first %q in the status is %q, want %d", name, found, want)
		}
	}
}

func TestStatusReportsTheUpdaterWhetherItIsUpDownOrTalkingNonsense(t *testing.T) {
	r := startApp(t, false, nil)
	updaterOf := func() map[string]any {
		t.Helper()
		return r.status()["updater"].(map[string]any)
	}

	r.updater.answer(http.StatusOK, `{"version":"9.8.7","phase":"idle","available":null}`)
	got := updaterOf()
	wantStatus := map[string]any{"version": "9.8.7", "phase": "idle", "available": nil}
	if !reflect.DeepEqual(got["status"], wantStatus) || got["error"] != "" {
		t.Errorf("with the updater up: %v, want its status passed on and no error", got)
	}

	for name, answer := range map[string]struct {
		code int
		body string
	}{
		"a page instead of JSON": {http.StatusOK, "<html>hello</html>"},
		"JSON that is no object": {http.StatusOK, `[1, 2, 3]`},
		"half an answer":         {http.StatusOK, `{"version":"9.8`},
		"a server error":         {http.StatusInternalServerError, `{"error":"broken"}`},
	} {
		r.updater.answer(answer.code, answer.body)
		if got := updaterOf(); got["status"] != nil || got["error"] == "" {
			t.Errorf("with the updater answering %s: %v, want no status and a reason", name, got)
		}
	}

	r.updater.Close()
	got = updaterOf()
	if got["status"] != nil || !strings.HasPrefix(got["error"].(string), "the updater did not answer") {
		t.Errorf("with the updater down: %v, want no status and \"the updater did not answer\"", got)
	}
}

func TestADisplayChangeIsKeptAndShownOnTheNextFrame(t *testing.T) {
	directory := t.TempDir()
	r := startAppIn(t, directory, false, nil)
	r.connectPanel()

	code, body := r.post("/api/display", `{"scene":"white","brightness":40}`)
	if code != http.StatusOK || body["scene"] != "white" || body["brightness"] != 40.0 {
		t.Fatalf("POST /api/display answered %d %v, want 200 with the new settings", code, body)
	}

	if kept := settings.Load(directory).Current(); kept.Brightness != 40 || kept.TestPattern != "white" {
		t.Errorf("settings on disk are %+v, want white at 40", kept)
	}
	if display := r.status()["display"].(map[string]any); display["scene"] != "white" ||
		display["brightness"] != 40.0 {
		t.Errorf("status shows %v, want white at 40", display)
	}

	var white frame.Frame
	white.Fill(frame.Color{R: 255, G: 255, B: 255})
	deadline := time.Now().Add(patience)
	for {
		received, arrived := r.panel.Next(patience)
		if !arrived || time.Now().After(deadline) {
			t.Fatal("the panel was never sent a white frame at brightness 40")
		}
		if received.Brightness == 40 && received.Frame.Equal(&white) {
			break
		}
	}

	// One field alone changes only that field
	code, body = r.post("/api/display", `{"brightness":7}`)
	if code != http.StatusOK || body["scene"] != "white" || body["brightness"] != 7.0 {
		t.Errorf("brightness alone answered %d %v, want white at 7", code, body)
	}
}

func TestAnInvalidDisplayChangeIsRefusedAndChangesNothing(t *testing.T) {
	directory := t.TempDir()
	r := startAppIn(t, directory, false, nil)

	for name, body := range map[string]string{
		"an unknown scene":        `{"scene":"fireworks","brightness":50}`,
		"brightness 0":            `{"brightness":0}`,
		"brightness 101":          `{"brightness":101}`,
		"a negative brightness":   `{"brightness":-5}`,
		"brightness as text":      `{"brightness":"50"}`,
		"a fractional brightness": `{"brightness":50.5}`,
		"an unknown layout":       `{"layout":"party","brightness":50}`,
		"nothing to change":       `{}`,
		"an unknown field":        `{"scene":"white","colour":"red"}`,
		"no JSON at all":          `scene=white`,
	} {
		code, answer := r.post("/api/display", body)
		if code != http.StatusBadRequest || answer["error"] == nil || answer["error"] == "" {
			t.Errorf("%s answered %d %v, want 400 with a reason", name, code, answer)
		}
	}

	if chosen := r.app.settings.Current(); !reflect.DeepEqual(chosen, settings.Defaults()) {
		t.Errorf("settings are %+v after only refused requests, want the defaults", chosen)
	}
	if _, err := os.Stat(filepath.Join(directory, settings.FileName)); !os.IsNotExist(err) {
		t.Errorf("a settings file was written for refused requests (stat: %v)", err)
	}
}

func TestTheConsoleSaysThatItNeedsThePIN(t *testing.T) {
	page := string(consolePage)
	for _, needed := range []string{"response.status === 401", `id="locked"`, `<a href="/">Open the dashboard</a>`} {
		if !strings.Contains(page, needed) {
			t.Errorf("the page lacks %s", needed)
		}
	}
}

func TestWithoutAUsableDataDirectoryTheAppRunsOnDefaultsAndSaysSo(t *testing.T) {
	// A directory cannot be made inside a file, whoever tries: this works as root too
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r := startAppIn(t, filepath.Join(blocker, "data"), true, nil)

	r.eventually("a ready app", func(report health) bool { return report.Ready && report.Panel.Lit })
	report := r.status()
	if storage := report["storage"].(map[string]any); storage["read_only"] != true {
		t.Errorf("storage = %v, want read_only", storage)
	}
	if display := report["display"].(map[string]any); display["layout"] != "planets" {
		t.Errorf("display = %v, want the defaults", display)
	}

	code, answer := r.post("/api/display", `{"scene":"white"}`)
	if code != http.StatusInsufficientStorage || answer["error"] != cannotSave {
		t.Errorf("a change that cannot be kept answered %d %v, want 507 saying so", code, answer)
	}
}

func TestStateChangingRoutesRefuseARequestABrowserOnAnotherSiteCouldSend(t *testing.T) {
	r := startApp(t, false, nil)

	routes := []string{"/api/display", "/api/update/check", "/api/update/install", "/api/update/revert"}
	spoil := map[string]func(request *http.Request){
		"without the X-Celestial header": func(request *http.Request) { request.Header.Del("X-Celestial") },
		"as a form": func(request *http.Request) {
			request.Header.Set("Content-Type", "text/plain")
		},
		"under a public host name": func(request *http.Request) { request.Host = "celestial.example.com" },
	}
	for _, route := range routes {
		for name, spoilRequest := range spoil {
			request, err := http.NewRequest(http.MethodPost, "http://"+r.address+route,
				strings.NewReader(`{"scene":"white"}`))
			if err != nil {
				t.Fatal(err)
			}
			request.Header.Set("X-Celestial", "1")
			request.Header.Set("Content-Type", "application/json")
			spoilRequest(request)

			if code, _ := r.send(request); code != http.StatusForbidden {
				t.Errorf("POST %s %s answered %d, want 403", route, name, code)
			}
		}
	}

	if chosen := r.app.settings.Current(); !reflect.DeepEqual(chosen, settings.Defaults()) {
		t.Errorf("a refused request changed the settings to %+v", chosen)
	}
	for _, request := range r.updater.asked() {
		if request.Method != http.MethodGet {
			t.Errorf("a refused request reached the updater: %s %s", request.Method, request.URL.Path)
		}
	}

	// A page may read; only changes are guarded
	if code, _ := r.get("/api/status"); code != http.StatusOK {
		t.Errorf("GET /api/status answered %d, want 200", code)
	}
}

func TestTheUpdateButtonsArePassedOnToTheUpdaterAndItsAnswerBack(t *testing.T) {
	r := startApp(t, false, nil)

	for _, action := range []string{"check", "install", "revert"} {
		r.updater.answer(http.StatusAccepted, `{"phase":"checking","doing":"`+action+`"}`)
		code, body := r.post("/api/update/"+action, `{}`)
		if code != http.StatusAccepted || body["doing"] != action {
			t.Errorf("%s answered %d %v, want the updater's 202 and body", action, code, body)
		}

		last := r.updater.lastPost()
		if last == nil || last.URL.Path != "/v1/"+action {
			t.Fatalf("%s did not reach the updater as a POST to /v1/%s: %v", action, action, last)
		}
		// Without these the updater's own guard would refuse the app
		if last.Header.Get("X-Celestial") != "1" || last.Header.Get("Content-Type") != "application/json" ||
			!strings.HasPrefix(last.Host, "127.0.0.1:") {
			t.Errorf("%s reached the updater with headers %v and host %s", action, last.Header, last.Host)
		}
	}

	r.updater.answer(http.StatusConflict, `{"error":"there is no previous version to go back to"}`)
	if code, body := r.post("/api/update/revert", `{}`); code != http.StatusConflict ||
		body["error"] != "there is no previous version to go back to" {
		t.Errorf("a refusal came back as %d %v, want the updater's 409 and reason", code, body)
	}

	r.updater.answer(http.StatusForbidden, "missing X-Celestial header\n")
	if code, body := r.post("/api/update/check", `{}`); code != http.StatusBadGateway || body["error"] == nil {
		t.Errorf("an answer that is not JSON came back as %d %v, want 502 with a reason", code, body)
	}

	r.updater.Close()
	code, body := r.post("/api/update/check", `{}`)
	reason, _ := body["error"].(string)
	if code != http.StatusBadGateway || !strings.HasPrefix(reason, "the updater did not answer") {
		t.Errorf("with the updater down: %d %v, want 502 \"the updater did not answer\"", code, body)
	}
}

func TestThePreviewStreamDeliversTheFrameOnThePanel(t *testing.T) {
	r := startApp(t, true, nil)
	if code, _ := r.post("/api/display", `{"scene":"white"}`); code != http.StatusOK {
		t.Fatalf("choosing the scene answered %d", code)
	}

	response, err := http.Get("http://" + r.address + "/api/preview")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if contentType := response.Header.Get("Content-Type"); contentType != "text/event-stream" {
		t.Fatalf("the preview is served as %q, want text/event-stream", contentType)
	}

	// The change is a crossfade, so the white frame is not the first
	sawWhite := make(chan bool, 1)
	white := strings.Repeat("/", base64.StdEncoding.EncodedLen(frame.Width*frame.Height*3))
	go func() {
		lines := bufio.NewReaderSize(response.Body, 32<<10)
		for {
			line, err := lines.ReadString('\n')
			if err != nil || strings.TrimSpace(strings.TrimPrefix(line, "data: ")) == white {
				sawWhite <- err == nil
				return
			}
		}
	}()
	select {
	case isThere := <-sawWhite:
		if !isThere {
			t.Error("the stream ended without a white frame")
		}
	case <-time.After(patience):
		t.Error("the white scene never arrived on the preview stream")
	}
}

func TestTheConsolePageMovedAsideForTheDashboard(t *testing.T) {
	r := startApp(t, false, nil)

	page := r.ask(httptest.NewRequest(http.MethodGet, "/console", nil))
	if page.Code != http.StatusOK || !strings.HasPrefix(page.Header().Get("Content-Type"), "text/html") ||
		page.Header().Get("Content-Security-Policy") != consolePagePolicy ||
		!strings.Contains(page.Body.String(), "/api/preview") {
		t.Errorf("GET /console answered %d with %v", page.Code, page.Header())
	}
	// The dashboard is only in a build that came after its own, so either it is there or this says how
	if code, body := r.get("/"); strings.Contains(string(body), "<title>Celestial Melody: test console") ||
		code != http.StatusOK && code != http.StatusServiceUnavailable {
		t.Errorf("GET / answered %d", code)
	}
	for path, want := range map[string]string{
		"/api/nothing": `{"error":"The display has nothing at this address."}`, "/api/dev": "",
	} {
		code, body := r.get(path)
		if code != http.StatusNotFound || want != "" && strings.TrimSpace(string(body)) != want {
			t.Errorf("GET %s answered %d %s, want 404", path, code, body)
		}
	}
}

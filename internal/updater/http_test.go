package updater

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

// call sends one request to the updater's handler, guarded like the dashboard's unless bare.
func call(t *testing.T, u *Updater, method, path string, bare bool) (int, map[string]any, string) {
	t.Helper()
	request := httptest.NewRequest(method, "http://celestial.local:8081"+path, strings.NewReader("{}"))
	if !bare {
		request.Header.Set("X-Celestial", "1")
		request.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	u.Handler().ServeHTTP(recorder, request)

	raw, _ := io.ReadAll(recorder.Body)
	var body map[string]any
	json.Unmarshal(raw, &body)
	return recorder.Code, body, string(raw)
}

func TestStatusHasTheDocumentedShape(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	u := d.start()

	code, body, raw := call(t, u, http.MethodGet, "/v1/status", true)
	if code != http.StatusOK {
		t.Fatalf("status %d: %s", code, raw)
	}
	want := map[string]any{
		"version": runningVersion, "running": map[string]any{"id": "factory", "slot": "factory"},
		"current": "", "previous": "", "pending": "", "data_usable": true, "phase": "idle",
		"available": nil, "checked_at": "", "last_result": nil, "error": "",
	}
	if !reflect.DeepEqual(body, want) {
		t.Errorf("status = %s\nwant %v", raw, want)
	}

	// After a check and a refused install every field has its filled-in form
	call(t, u, http.MethodPost, "/v1/check", false)
	u.Wait()
	d.free = 0
	call(t, u, http.MethodPost, "/v1/install", false)
	u.Wait()
	_, body, raw = call(t, u, http.MethodGet, "/v1/status", true)

	if !reflect.DeepEqual(body["available"], map[string]any{"id": published.ID, "version": newVersion}) {
		t.Errorf("available = %v in %s", body["available"], raw)
	}
	if body["checked_at"] != "2026-12-21T10:00:00Z" {
		t.Errorf("checked_at = %v", body["checked_at"])
	}
	last, _ := body["last_result"].(map[string]any)
	var keys []string
	for key := range last {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if !reflect.DeepEqual(keys, []string{"at", "from_version", "reason", "result", "to_version"}) ||
		last["result"] != "refused" || last["to_version"] != newVersion {
		t.Errorf("last_result = %v in %s", last, raw)
	}
}

func TestEveryActionRefusesARequestWithoutTheGuardHeader(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	d.selector.status.Previous = idPrevious
	d.selector.status.DataUsable = false
	u := d.start()

	for _, path := range []string{"/v1/check", "/v1/install", "/v1/revert", "/v1/erase-data"} {
		if code, _, raw := call(t, u, http.MethodPost, path, true); code != http.StatusForbidden {
			t.Errorf("POST %s without the header answered %d: %s", path, code, raw)
		}
		// A page on another site can send a form, but not this header with this content type
		request := httptest.NewRequest(http.MethodPost, "http://evil.example"+path, strings.NewReader("{}"))
		request.Header.Set("X-Celestial", "1")
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		u.Handler().ServeHTTP(recorder, request)
		if recorder.Code != http.StatusForbidden {
			t.Errorf("POST %s under another host name answered %d", path, recorder.Code)
		}
		if code, _, _ := call(t, u, http.MethodGet, path, false); code != http.StatusMethodNotAllowed {
			t.Errorf("GET %s answered %d, want 405", path, code)
		}
	}
	u.Wait()

	if len(d.selector.called("")) != 0 || d.erased != 0 || len(d.registry.Requests()) != 0 || u.Status().CheckedAt != "" {
		t.Errorf("a refused request still did something: selector %v, erased %d, registry %v",
			d.selector.called(""), d.erased, d.registry.Requests())
	}
}

func TestCheckAndInstallAnswerWithTheStatusOfTheJob(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	u := d.start()

	code, body, raw := call(t, u, http.MethodPost, "/v1/check", false)
	if code != http.StatusAccepted || body["phase"] != "checking" {
		t.Errorf("check answered %d %s", code, raw)
	}
	u.Wait()
	code, body, raw = call(t, u, http.MethodPost, "/v1/install", false)
	if code != http.StatusAccepted || body["phase"] == "idle" {
		t.Errorf("install answered %d %s", code, raw)
	}
	u.Wait()

	if calls := d.selector.called("switch " + published.ID); len(calls) != 1 {
		t.Errorf("the install did not switch: %+v", u.Status().LastResult)
	}
}

func TestEraseDataIsRefusedWhileStorageIsUsable(t *testing.T) {
	d := newDevice(t)
	u := d.start()

	code, body, _ := call(t, u, http.MethodPost, "/v1/erase-data", false)
	if code != http.StatusConflict || body["error"] != "the storage is usable; nothing was erased" || d.erased != 0 {
		t.Errorf("answered %d %v, erased %d times", code, body, d.erased)
	}

	d.selector.status.DataUsable = false
	code, body, _ = call(t, u, http.MethodPost, "/v1/erase-data", false)
	if code != http.StatusAccepted || d.erased != 1 || body["data_usable"] != false {
		t.Errorf("with unusable storage: answered %d %v, erased %d times", code, body, d.erased)
	}
}

func TestRevertGoesBackThroughTheSelector(t *testing.T) {
	d := newDevice(t)
	d.selector.status.Current, d.selector.status.Previous = idCurrent, idPrevious
	d.selector.status.Running = &Running{ID: idCurrent, Slot: "current", Directory: d.factory}
	u := d.start()

	code, _, raw := call(t, u, http.MethodPost, "/v1/revert", false)
	u.Wait()

	if code != http.StatusAccepted || !reflect.DeepEqual(d.selector.called(""), []string{"revert"}) {
		t.Errorf("answered %d %s; selector calls %v", code, raw, d.selector.called(""))
	}
}

func TestRevertIsRefusedWhenItCannotBeDone(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(d *device, u *Updater)
		reason  string
	}{
		{"a release is pending", func(d *device, _ *Updater) {
			d.selector.status.Previous, d.selector.status.Pending = idPrevious, idTarget
		}, "a new version is still being confirmed"},
		{"the factory release runs", func(*device, *Updater) {},
			"the device already runs the version it was made with; there is nothing to go back to"},
		{"a job is running", func(d *device, u *Updater) {
			d.selector.status.Previous = idPrevious
			u.begin(PhaseDownloading)
			t.Cleanup(u.end)
		}, "the updater is busy; try again when it is idle"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			d := newDevice(t)
			u := d.start()
			test.arrange(d, u)

			code, body, _ := call(t, u, http.MethodPost, "/v1/revert", false)

			if code != http.StatusConflict || body["error"] != test.reason {
				t.Errorf("answered %d %v, want 409 %q", code, body, test.reason)
			}
			if calls := d.selector.called("revert"); len(calls) != 0 {
				t.Errorf("the selector was asked to revert")
			}
		})
	}
}

func TestAnActionThatFailsSaysSo(t *testing.T) {
	d := newDevice(t)
	u := d.start()
	d.selector.statusErr = errors.New("exec format error")

	code, body, _ := call(t, u, http.MethodPost, "/v1/erase-data", false)
	if code != http.StatusInternalServerError || body["error"] != "the selector did not answer: exec format error" {
		t.Errorf("answered %d %v", code, body)
	}
}

func TestTheRecoveryPageIsServedWholeAndLockedDown(t *testing.T) {
	d := newDevice(t)
	u := d.start()

	request := httptest.NewRequest(http.MethodGet, "http://celestial.local:8081/", nil)
	recorder := httptest.NewRecorder()
	u.Handler().ServeHTTP(recorder, request)

	page := recorder.Body.String()
	if recorder.Code != http.StatusOK || !strings.HasPrefix(recorder.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("answered %d as %s", recorder.Code, recorder.Header().Get("Content-Type"))
	}
	if policy := recorder.Header().Get("Content-Security-Policy"); !strings.Contains(policy, "default-src 'none'") {
		t.Errorf("content security policy = %q", policy)
	}
	for _, needed := range []string{`"X-Celestial": "1"`, "/v1/status", "/v1/check", "/v1/install", "/v1/revert",
		"/v1/erase-data", "location.reload()", "confirm(", `name="viewport"`} {
		if !strings.Contains(page, needed) {
			t.Errorf("the page lacks %s", needed)
		}
	}
	// One file with nothing to fetch: it must work when everything else is down
	for _, forbidden := range []string{"<link", "src=", "http://", "https://"} {
		if strings.Contains(page, forbidden) {
			t.Errorf("the page refers to something outside itself: %s", forbidden)
		}
	}

	if code, _, _ := call(t, u, http.MethodGet, "/anything-else", true); code != http.StatusNotFound {
		t.Errorf("an unknown path answered %d", code)
	}
}

func TestServeAnswersOverTheNetworkUntilItIsStopped(t *testing.T) {
	d := newDevice(t)
	u, err := New(Config{
		Version: runningVersion, Data: d.data, AppURL: d.appURL, Registry: d.registry.Settings("stable"),
		Selector: d.selector, Clock: d.clock, Log: log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- u.Serve(ctx, listener) }()

	response, err := http.Get("http://" + listener.Addr().String() + "/v1/status")
	if err != nil {
		t.Fatal(err)
	}
	var status Status
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil || status.Version != runningVersion {
		t.Errorf("status over the network = %+v, %v", status, err)
	}
	response.Body.Close()

	stop()
	if err := <-served; err != nil {
		t.Errorf("Serve ended with %v, want a clean stop", err)
	}
}

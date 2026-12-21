package updater

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeApp is the app of the release on trial, as far as the updater can see it.
type fakeApp struct {
	mutex  sync.Mutex
	health map[string]any
	// raw, when set, is sent in place of the health JSON.
	raw   string
	index string
	// change, when set, is called with the number of the health request about to be answered.
	change func(request int, app *fakeApp)
	asked  int
}

func healthyApp() *fakeApp {
	return &fakeApp{
		health: map[string]any{
			"version": runningVersion, "ready": true,
			"panel": map[string]any{"connected": true, "answered_ratio": 0.99, "lit": true},
		},
		index: "<!doctype html><title>console</title>",
	}
}

func (app *fakeApp) panel() map[string]any { return app.health["panel"].(map[string]any) }

func (app *fakeApp) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	app.mutex.Lock()
	defer app.mutex.Unlock()
	switch request.URL.Path {
	case "/healthz":
		app.asked++
		if app.change != nil {
			app.change(app.asked, app)
		}
		if app.raw != "" {
			response.Write([]byte(app.raw))
			return
		}
		json.NewEncoder(response).Encode(app.health)
	case "/":
		response.Write([]byte(app.index))
	default:
		http.NotFound(response, request)
	}
}

// onTrial returns a device whose running release is the pending one, with the given app.
func onTrial(t *testing.T, app http.Handler) (*device, string) {
	t.Helper()
	d := newDevice(t)
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	d.appURL = server.URL

	pending, old := strings.Repeat("c", 64), strings.Repeat("a", 64)
	d.selector.status.Current = old
	d.selector.status.Pending = pending
	d.selector.status.Running = &Running{ID: pending, Directory: d.factory, Slot: "pending"}
	return d, pending
}

func TestAPendingReleaseIsCommittedAfterAFullHealthyMinute(t *testing.T) {
	app := healthyApp()
	d, pending := onTrial(t, app)
	started := d.clock.Now()

	u := d.start()
	if phase := u.Status().Phase; phase != PhaseConfirming && len(d.selector.called("commit")) == 0 {
		t.Errorf("phase = %s, want confirming", phase)
	}
	u.Wait()

	if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"commit"}) {
		t.Fatalf("selector calls = %v, want one commit", calls)
	}
	if waited := d.clock.Now().Sub(started); waited != confirmWindow {
		t.Errorf("committed after %v, want exactly the window of %v", waited, confirmWindow)
	}
	status := u.Status()
	if status.Phase != PhaseIdle || status.Current != pending || status.Pending != "" {
		t.Errorf("status after the commit = %+v", status)
	}
	last := status.LastResult
	if last == nil || last.Result != "installed" || last.ToVersion != runningVersion {
		t.Errorf("last result = %+v, want installed to %s", last, runningVersion)
	}
}

func TestAReleaseKeptDarkByHeatIsCommitted(t *testing.T) {
	app := healthyApp()
	app.panel()["answered_ratio"], app.panel()["lit"], app.panel()["off_for_heat"] = 0, false, true
	d, _ := onTrial(t, app)

	d.start().Wait()

	if calls := d.selector.called("commit"); len(calls) != 1 {
		t.Fatalf("commits = %v, rollbacks = %v; want one commit", calls, d.selector.called("rollback"))
	}
}

func TestAConfirmedInstallIsNotLaterTakenForAnInterruptedOne(t *testing.T) {
	d, pending := onTrial(t, healthyApp())
	content, err := json.Marshal(Attempt{StartedAt: "2026-12-21T09:00:00Z", TargetID: pending,
		TargetVersion: runningVersion, Phase: PhaseSwitching})
	if err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(d.data, "state", "attempt.json"), string(content))

	d.start().Wait()

	if attempt := d.attempt(); attempt.Result != resultInstalled {
		t.Fatalf("attempt = %+v, want it closed as installed", attempt)
	}
}

func TestOneBadAnswerStartsTheHealthyMinuteAgain(t *testing.T) {
	app := healthyApp()
	const badRequest = 11 // 20 s in, at one request every 2 s
	app.change = func(request int, app *fakeApp) { app.health["ready"] = request != badRequest }
	d, _ := onTrial(t, app)
	started := d.clock.Now()

	u := d.start()
	u.Wait()

	if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"commit"}) {
		t.Fatalf("selector calls = %v, want one commit", calls)
	}
	want := time.Duration(badRequest)*confirmPoll + confirmWindow
	if waited := d.clock.Now().Sub(started); waited != want {
		t.Errorf("committed after %v, want %v: a full minute after the bad answer", waited, want)
	}
}

func TestAPendingReleaseThatIsNotHealthyIsRolledBackWithWhatWasMissing(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(app *fakeApp)
		reason string
	}{
		{"another version answers", func(app *fakeApp) { app.health["version"] = "0.9.0" },
			`the app is version "0.9.0", not 1.0.0`},
		{"the app is not ready", func(app *fakeApp) { app.health["ready"] = false }, "the app was not ready"},
		{"the panel is not connected", func(app *fakeApp) { app.panel()["connected"] = false },
			"the panel was not connected to the app"},
		{"the panel is not lit", func(app *fakeApp) { app.panel()["lit"] = false }, "the panel never lit up"},
		{"the panel misses frames", func(app *fakeApp) { app.panel()["answered_ratio"] = 0.9 },
			"the panel showed only 90% of its frames in time"},
		{"the dashboard page is empty", func(app *fakeApp) { app.index = "" }, "the dashboard page was empty"},
		{"the health check is not JSON", func(app *fakeApp) { app.raw = "<html>starting</html>" },
			"the app's health check did not answer with JSON"},
		{"it gets well too late to fill a minute", func(app *fakeApp) {
			app.change = func(request int, app *fakeApp) { app.health["ready"] = request > 50 }
		}, "the app was not ready"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			app := healthyApp()
			test.break_(app)
			d, _ := onTrial(t, app)
			started := d.clock.Now()

			u := d.start()
			u.Wait()

			calls := d.selector.called("")
			want := "rollback it did not stay healthy for a minute: " + test.reason
			if len(calls) != 1 || !strings.HasPrefix(calls[0], want) {
				t.Fatalf("selector calls = %q, want one %q", calls, want)
			}
			// The grace for the restart that follows a rollback is part of what the clock shows
			if waited := d.clock.Now().Sub(started) - restartGrace; waited != confirmDeadline {
				t.Errorf("rolled back after %v, want %v", waited, confirmDeadline)
			}
		})
	}
}

func TestAPendingReleaseWhoseAppIsDeadIsRolledBack(t *testing.T) {
	d, _ := onTrial(t, http.NotFoundHandler())
	d.appURL = "http://127.0.0.1:1"

	u := d.start()
	u.Wait()

	calls := d.selector.called("")
	want := "rollback it did not stay healthy for a minute: the app did not answer its health check"
	if !reflect.DeepEqual(calls, []string{want}) {
		t.Fatalf("selector calls = %q, want %q", calls, want)
	}
}

func TestAReleaseThatIsNotPendingIsNeitherCommittedNorRolledBack(t *testing.T) {
	slots := map[string]func(d *device, pending string){
		"it runs as current": func(d *device, pending string) {
			d.selector.status.Running.Slot = "current"
			d.selector.status.Current, d.selector.status.Pending = pending, ""
		},
		"another release is the pending one": func(d *device, _ string) {
			d.selector.status.Pending = strings.Repeat("d", 64)
		},
		"the factory release runs while one is pending": func(d *device, _ string) {
			d.selector.status.Running = &Running{ID: "factory", Directory: d.factory, Slot: "factory"}
		},
	}
	for name, arrange := range slots {
		t.Run(name, func(t *testing.T) {
			app := healthyApp()
			d, pending := onTrial(t, app)
			arrange(d, pending)

			u := d.start()
			u.Wait()

			if calls := d.selector.called(""); len(calls) != 0 {
				t.Errorf("selector calls = %v, want none", calls)
			}
			if app.asked != 0 || u.Status().Phase != PhaseIdle {
				t.Errorf("the app was asked %d times and the phase is %s", app.asked, u.Status().Phase)
			}
		})
	}
}

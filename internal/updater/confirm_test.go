package updater

import (
	"encoding/json"
	"errors"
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
	const badRequest = 21 // 20 s in, at one request a second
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

func TestShortStuttersDoNotCostAHealthyRelease(t *testing.T) {
	stutters := map[string]func(request int) bool{
		"two late frames in a second, every five seconds": func(request int) bool { return request%5 == 0 },
		"a rough start": func(request int) bool { return request <= 10 },
	}
	for name, isRough := range stutters {
		t.Run(name, func(t *testing.T) {
			app := healthyApp()
			app.change = func(request int, app *fakeApp) {
				app.panel()["answered_ratio"] = 1.0
				if isRough(request) {
					app.panel()["answered_ratio"] = 28.0 / 30
				}
			}
			d, _ := onTrial(t, app)
			started := d.clock.Now()

			d.start().Wait()

			if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"commit"}) {
				t.Fatalf("selector calls = %v, want one commit", calls)
			}
			if waited := d.clock.Now().Sub(started); waited != confirmWindow {
				t.Errorf("committed after %v, want %v", waited, confirmWindow)
			}
		})
	}
}

func TestABadStretchIsForgottenOnceAGoodMinuteFollowsIt(t *testing.T) {
	app := healthyApp()
	app.change = func(request int, app *fakeApp) {
		app.panel()["answered_ratio"] = 1.0
		if request <= 20 {
			app.panel()["answered_ratio"] = 0.5
		}
	}
	d, _ := onTrial(t, app)

	d.start().Wait()

	if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"commit"}) {
		t.Fatalf("selector calls = %v, want one commit", calls)
	}
}

func TestACommitThatFailsIsTriedAgain(t *testing.T) {
	d, pending := onTrial(t, healthyApp())
	d.selector.commitErr = func(call int) error {
		if call <= 3 {
			return errors.New("input/output error")
		}
		return nil
	}

	status := func() Status { u := d.start(); u.Wait(); return u.Status() }()

	if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"commit", "commit", "commit", "commit"}) {
		t.Fatalf("selector calls = %v, want the commit repeated until it worked", calls)
	}
	if status.Current != pending || status.LastResult == nil || status.LastResult.Result != resultInstalled {
		t.Errorf("status = %+v, want the release installed", status)
	}
}

func TestACommitThatWasRecordedAlthoughItFailedIsNotRepeated(t *testing.T) {
	d, pending := onTrial(t, healthyApp())
	d.selector.commitErr = func(int) error {
		d.selector.status.Current, d.selector.status.Pending = pending, ""
		return errors.New("signal: killed")
	}

	d.start().Wait()

	if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"commit"}) {
		t.Fatalf("selector calls = %v, want one commit and nothing after it", calls)
	}
}

func TestACommitThatNeverWorksEndsInARollbackAtTheDeadline(t *testing.T) {
	d, _ := onTrial(t, healthyApp())
	d.selector.commitErr = func(int) error { return errors.New("read-only file system") }
	started := d.clock.Now()

	d.start().Wait()

	calls := d.selector.called("rollback")
	want := "rollback it was healthy, but the device could not record that: read-only file system"
	if !reflect.DeepEqual(calls, []string{want}) {
		t.Fatalf("selector calls = %q, want %q", calls, want)
	}
	if waited := d.clock.Now().Sub(started) - restartGrace; waited != confirmDeadline {
		t.Errorf("rolled back after %v, want %v", waited, confirmDeadline)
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
		{"the panel shows no frames at all", func(app *fakeApp) { app.panel()["answered_ratio"] = 0 },
			"the panel showed none of the app's frames"},
		{"every other frame is late", func(app *fakeApp) { app.panel()["answered_ratio"] = 0.5 },
			"the panel showed only 50% of its frames in time"},
		{"every other second stutters", func(app *fakeApp) {
			app.change = func(request int, app *fakeApp) {
				app.panel()["answered_ratio"] = []float64{1, 0.5}[request%2]
			}
		}, "the panel showed only 7"},
		{"the dashboard page is empty", func(app *fakeApp) { app.index = "" }, "the dashboard page was empty"},
		{"the health check is not JSON", func(app *fakeApp) { app.raw = "<html>starting</html>" },
			"the app's health check did not answer with JSON"},
		{"it gets well too late to fill a minute", func(app *fakeApp) {
			app.change = func(request int, app *fakeApp) { app.health["ready"] = request > 100 }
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

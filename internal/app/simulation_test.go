package app

import (
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/updater"
)

func (r *running) flip(patch string) map[string]any {
	r.t.Helper()
	code, body := r.change(http.MethodPatch, "/api/dev", patch)
	if code != http.StatusOK {
		r.t.Fatalf("PATCH /api/dev %s answered %d %v", patch, code, body)
	}
	return body
}

func TestThePreviewsSwitchesStandInForTheDevice(t *testing.T) {
	r := startApp(t, true, nil)
	if code, body := r.get("/api/dev"); code != http.StatusOK || string(body) != `{"music":false,"offline":false,`+
		`"temperature_c":48,"clock_synced":true,"storage_full":false,"setup":"done","update":"none"}`+"\n" {
		t.Errorf("the switches are %d %s", code, body)
	}

	// The code of the display's own address goes when the dashboard is opened
	r.get("/api/session")
	r.flip(`{"music":true}`)
	r.shows("now-playing", "music")
	r.flip(`{"music":false,"temperature_c":95}`)
	r.shows("off", "heat")
	r.flip(`{"temperature_c":48,"clock_synced":false}`)
	r.statusBecomes("a clock that is not set", "time", func(time map[string]any) bool {
		return time["synced"] == false
	})

	r.flip(`{"storage_full":true}`)
	if code, body := r.change(http.MethodPatch, "/api/settings", `{"brightness":5}`); code !=
		http.StatusInsufficientStorage || body["error"] != cannotSave {
		t.Errorf("saving to a full card answered %d %v", code, body)
	}
	r.flip(`{"storage_full":false}`)
	r.set(`{"brightness":5}`)

	if body := r.flip(`{"setup":"needed"}`); body["setup"] != "needed" {
		t.Errorf("the switch answered before setup had started: %v", body)
	}
	r.shows("setup", "setup")
	if body := r.flip(`{"setup":"done"}`); body["setup"] != "done" {
		t.Errorf("the switch answered before setup had ended: %v", body)
	}

	for _, bad := range []string{`{"temperature_c":500}`, `{"setup":"maybe"}`, `{"update":"soon"}`, `{"x":1}`} {
		if code, _ := r.change(http.MethodPatch, "/api/dev", bad); code != http.StatusBadRequest {
			t.Errorf("%s answered %d", bad, code)
		}
	}
}

func TestOfflineCutsThePreviewOffFromTheInternet(t *testing.T) {
	var asked atomic.Int64
	directory := t.TempDir()
	notNew(t, directory)
	r := startConfigured(t, Config{Dev: true, DataDirectory: directory, Transport: roundTripper(
		func(*http.Request) (*http.Response, error) {
			asked.Add(1)
			return answerWith(http.StatusOK, []byte(`{}`))
		})}, nil)
	r.flip(`{"offline":true}`)
	if code, _ := r.get("/api/weather/places?q=Melb"); code != http.StatusBadGateway || asked.Load() != 0 {
		t.Errorf("offline, a search answered %d after %d requests", code, asked.Load())
	}
	r.flip(`{"offline":false}`)
	if code, _ := r.get("/api/weather/places?q=Melb"); code != http.StatusOK || asked.Load() != 1 {
		t.Errorf("online again, a search answered %d after %d requests", code, asked.Load())
	}
}

func TestANewPreviewHasPhotosAndIsNotFurnishedTwice(t *testing.T) {
	directory := t.TempDir()
	first := startConfigured(t, Config{Dev: true, DataDirectory: directory}, nil)
	if used := first.app.library.Usage(); used.PhotoCount != 4 {
		t.Errorf("a new preview has %d photos", used.PhotoCount)
	}
	first.shows("photos-info", "chosen")
	again := startConfigured(t, Config{Dev: true, DataDirectory: directory}, nil)
	if used := again.app.library.Usage(); used.PhotoCount != 4 {
		t.Errorf("a preview that is started again has %d photos", used.PhotoCount)
	}
}

func TestThePretendedUpdateGoesThroughItsPhasesAndBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		u := &simulatedUpdater{version: "0.4.0", offline: &atomic.Bool{}}
		do := func(action string) int {
			t.Helper()
			code, _, err := u.call(t.Context(), http.MethodPost, "/v1/"+action, time.Second)
			if err != nil {
				t.Fatal(err)
			}
			return code
		}
		if code := do("revert"); code != http.StatusConflict {
			t.Errorf("going back from the first version answered %d", code)
		}
		u.pretend(updateAvailable)
		if u.state() != updateAvailable {
			t.Errorf("the switch is at %s", u.state())
		}
		do("install")
		seen := []updater.Phase{}
		for u.state() == updateInstalling {
			if phase := u.phase(); len(seen) == 0 || seen[len(seen)-1] != phase {
				seen = append(seen, phase)
			}
			time.Sleep(time.Second)
		}
		if len(seen) != len(simulatedInstall) || u.runningVersion() != "0.4.1" || u.state() != updateNone {
			t.Errorf("went through %v to %s", seen, u.runningVersion())
		}
		do("revert")
		time.Sleep(time.Minute)
		if u.runningVersion() != "0.4.0" {
			t.Errorf("went back to %s", u.runningVersion())
		}
		u.pretend(updateFailed)
		if u.state() != updateFailed {
			t.Errorf("the switch is at %s", u.state())
		}
	})
}

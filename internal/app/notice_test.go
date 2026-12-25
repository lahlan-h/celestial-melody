package app

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

func TestTheHotspotsPasswordIsShownInLettersOnTheDisplay(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory, `{"power":"off"}`)
	name, password, address := "celestial-melody-setup", "ABGJLMNPSTWYZABG", "10.42.0.1"
	a.showNotice(wifi.Notice{HotspotName: name, Password: password, PageAddress: address, LightsOffDisplay: true})
	a.display.ticksPerSecond = DevTicksPerSecond
	a.display.isTrialJudged.Store(true)

	var picture frame.Frame
	// Heat comes before everything. It also ends the start-up picture, which would come first
	a.display.governed.Store(&thermal.Output{PanelOff: true})
	if _, off := a.display.render(&picture); !off {
		t.Error("the password lights a panel that has to cool down")
	}

	a.display.governed.Store(&thermal.Output{BrightnessCapPercent: 100})
	for range 5 * DevTicksPerSecond {
		if _, off := a.display.render(&picture); off {
			t.Fatal("the display is off")
		}
	}
	if !picture.Equal(scene.HotspotPassword(name, password, address)) {
		t.Error("the display shows another picture than the password")
	}

	a.showNotice(wifi.Notice{Message: "JOINING", LightsOffDisplay: true})
	for range DevTicksPerSecond {
		a.display.render(&picture)
	}
	if !picture.Equal(scene.Message("JOINING")) {
		t.Error("the display shows another picture than the message")
	}

	for _, dark := range []wifi.Notice{{HotspotName: name, Password: password, PageAddress: address}, {}} {
		a.showNotice(dark)
		_, off := a.display.render(&picture)
		if status := a.director.Status(); status.Showing != director.Off || !off && !picture.IsBlack() {
			t.Errorf("with %+v the display shows %s", dark, status.Showing)
		}
	}
}

func TestADisplayThatWasNeverSetUpShowsItsCodesWhateverAStaleSettingSays(t *testing.T) {
	r := startApp(t, false, func(a *App) {
		a.choose(t, `{"power":"off"}`)
		a.setup = wifi.New(wifi.NewFake(""), 80, a.config.DataDirectory, time.Now().Add(-24*time.Hour), a.config.Log)
	})
	r.connectPanel()
	r.waitForSetup()
	r.shows("setup", "setup")
}

func TestTheHotspotsPasswordLeavesTheDisplayByNoOtherWay(t *testing.T) {
	r := startApp(t, false, func(a *App) {
		a.setup = wifi.New(wifi.NewFake(""), 80, a.config.DataDirectory, time.Now(), a.config.Log)
	})
	r.waitForSetup()
	var code string
	for deadline := time.Now().Add(patience); code == "" && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
		code = r.app.setup.Status().Notice.QRText
	}
	_, rest, _ := strings.Cut(code, ";P:")
	password := strings.TrimSuffix(rest, ";;")
	if len(password) != wifi.PasswordLength {
		t.Fatalf("no password in the code")
	}
	for _, path := range []string{"/api/status", "/api/session", "/healthz"} {
		if code, body := r.get(path); code != http.StatusOK || strings.Contains(string(body), password) {
			t.Errorf("%s answered %d %s", path, code, body)
		}
	}
}

// upFor is a device that says how long it has been powered.
type upFor struct {
	device.Source
	uptime device.Reading[float64]
}

func (source upFor) Snapshot() device.Snapshot { return device.Snapshot{UptimeSeconds: source.uptime} }

func TestTheHalfHourCountsFromPowerOnAndNotFromTheStartOfTheApp(t *testing.T) {
	for _, test := range []struct {
		uptime device.Reading[float64]
		want   time.Duration
	}{
		{device.Of(3 * 3600.0), 3 * time.Hour},
		{device.Of(20.5), 20500 * time.Millisecond},
		{device.Missing[float64]("no /proc/uptime"), 0},
	} {
		if got := time.Since(poweredOn(upFor{uptime: test.uptime})); got < test.want || got > test.want+time.Second {
			t.Errorf("powered on %v ago, want %v", got, test.want)
		}
	}
}

package app

import (
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

// systemd stands in for systemd's notification socket and hands on what the app sends it.
type systemd struct {
	notifications chan string
}

// listenAsSystemd makes the app believe it runs under systemd with the given watchdog interval.
func listenAsSystemd(t *testing.T, watchdog time.Duration) *systemd {
	t.Helper()
	// Not under the test's own temporary directory: a socket path may only be about 100 bytes long
	directory, err := os.MkdirTemp("", "notify-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(directory) })

	address := &net.UnixAddr{Name: filepath.Join(directory, "notify.sock"), Net: "unixgram"}
	socket, err := net.ListenUnixgram("unixgram", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { socket.Close() })

	t.Setenv("NOTIFY_SOCKET", address.Name)
	t.Setenv("WATCHDOG_USEC", strconv.FormatInt(watchdog.Microseconds(), 10))
	t.Setenv("WATCHDOG_PID", "")

	fake := &systemd{notifications: make(chan string, 1024)}
	go func() {
		buffer := make([]byte, 256)
		for {
			length, err := socket.Read(buffer)
			if err != nil {
				return
			}
			fake.notifications <- string(buffer[:length])
		}
	}()
	return fake
}

// saw reports whether the notification arrives within the wait, discarding others.
func (fake *systemd) saw(want string, wait time.Duration) bool {
	deadline := time.After(wait)
	for {
		select {
		case got := <-fake.notifications:
			if got == want {
				return true
			}
		case <-deadline:
			return false
		}
	}
}

// keepsSaying reports whether the notification arrives again and again. One arrival is not enough
// for the watchdog: a single event, such as the panel leaving, must not be what fed it.
func (fake *systemd) keepsSaying(want string, wait time.Duration) bool {
	for range 5 {
		if !fake.saw(want, wait) {
			return false
		}
	}
	return true
}

func (fake *systemd) forget() {
	for {
		select {
		case <-fake.notifications:
		default:
			return
		}
	}
}

func TestSystemdIsToldReadyOnlyOnceThePanelIsConnected(t *testing.T) {
	fake := listenAsSystemd(t, time.Hour)
	r := startApp(t, false, nil)

	if fake.saw("READY=1", 400*time.Millisecond) {
		t.Fatal("READY=1 was sent with no panel connected")
	}
	r.connectPanel()
	if !fake.saw("READY=1", patience) {
		t.Fatal("READY=1 never came after the panel connected")
	}
}

// A panel whose hardware is dead sends nothing, and that is no fault of the release.
func TestWithoutAPanelSystemdIsToldReadyAfterAWhileAndTheHealthCheckIsNot(t *testing.T) {
	fake := listenAsSystemd(t, time.Hour)
	synctest.Test(t, func(t *testing.T) {
		a := &App{display: newDisplay(nil, nil, nil), config: Config{Log: log.New(io.Discard, "", 0)}}
		go a.announceReady(t.Context())

		time.Sleep(absentPanelPatience - time.Second)
		synctest.Wait()
		if len(fake.notifications) > 0 || a.ready.Load() {
			t.Error("the app was ready before the panel had its time")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if a.ready.Load() {
			t.Error("the health check calls an app without a panel ready")
		}
		a.display.markStarted()
		synctest.Wait()
		if !a.ready.Load() {
			t.Error("the health check does not notice a panel that comes late")
		}
	})
	if !fake.saw("READY=1", patience) {
		t.Error("systemd was never told, and would stop the app")
	}
	if fake.saw("READY=1", 100*time.Millisecond) {
		t.Error("systemd was told twice")
	}
}

func TestInDevSystemdIsToldReadyOnceTheTickerRuns(t *testing.T) {
	fake := listenAsSystemd(t, time.Hour)
	startApp(t, true, nil)
	if !fake.saw("READY=1", patience) {
		t.Fatal("READY=1 never came in --dev")
	}
}

func TestTheWatchdogIsFedWhileTheRenderLoopLivesAndNotWhenItStops(t *testing.T) {
	const interval = 200 * time.Millisecond
	fake := listenAsSystemd(t, interval)
	// The reports below say that the panel is off, and the app leaves it so until it knows that no release is on trial
	r := startApp(t, false, func(a *App) { a.updaterSeen.Store(&updater.Status{Phase: updater.PhaseIdle}) })

	// No panel yet: there is nothing for the loop to do, and that must not get the app killed
	if !fake.keepsSaying("WATCHDOG=1", 4*interval) {
		t.Fatal("the watchdog was not kept fed while the panel was absent")
	}

	r.connectPanel()
	fake.forget()
	if !fake.saw("WATCHDOG=1", patience) {
		t.Fatal("the watchdog was not fed while frames were being drawn")
	}

	// A panel that is off asks for no frames but still reports once a second
	r.panel.StopTicks()
	stopReports := make(chan struct{})
	reportsStopped := make(chan struct{})
	go func() {
		defer close(reportsStopped)
		for {
			select {
			case <-stopReports:
				return
			case <-time.After(interval / 4):
				r.panel.SendStats(panelclient.Stats{State: panelclient.StateOffByRequest})
			}
		}
	}()
	time.Sleep(2 * interval)
	fake.forget()
	if !fake.saw("WATCHDOG=1", patience) {
		t.Fatal("the watchdog was not fed while the panel only sent its reports")
	}

	// Connected and silent: the loop is stuck waiting on a panel that has frozen, or is frozen itself
	close(stopReports)
	<-reportsStopped
	time.Sleep(2 * interval)
	fake.forget()
	if fake.saw("WATCHDOG=1", 4*interval) {
		t.Fatal("the watchdog was fed although the render loop showed no sign of life")
	}

	// And once the panel is gone altogether the app is not to blame again
	r.panel.Stop()
	if !fake.keepsSaying("WATCHDOG=1", 4*interval) {
		t.Fatal("the watchdog was not kept fed after the panel went away")
	}
}

func TestAHotPiStartsWithThePanelOff(t *testing.T) {
	r := startApp(t, false, func(a *App) { a.source = hotDevice{} })
	if err := r.panel.Start(); err != nil {
		t.Fatal(err)
	}
	if err := r.panel.StartTicks(30); err != nil {
		t.Fatal(err)
	}

	first, arrived := r.panel.Next(patience)
	if !arrived || !first.Off {
		t.Fatalf("the first message to the panel was %+v (arrived %t), want OFF", first.Brightness, arrived)
	}
	thermal := r.status()["thermal"].(map[string]any)
	if thermal["stage"] != "off" || thermal["panel_off"] != true {
		t.Errorf("thermal = %v, want stage off", thermal)
	}
	if r.health().Panel.Lit {
		t.Error("the health check says lit although no frame was sent")
	}
}

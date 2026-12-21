// Package panel_test runs the app's panel client against the real panel program in its simulate
// mode. The two sides are written in different languages from one document (panel/PROTOCOL.md);
// this is where they first meet, without a Pi.
//
// What it cannot show: anything about the LED matrix, its refresh thread or real timers. Simulate
// mode keeps the frame boundaries with a timer and draws nowhere.
package panel_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
)

var requirePanel = flag.Bool("require-panel", false,
	"fail instead of skipping when panel/build/panel has not been built")

const (
	// The panel as the test starts it: 30 frames a second, at a refresh rate other than the default
	// so that the HELLO is seen to carry what the flags said
	refreshHz         = 120
	refreshesPerFrame = 4
	framesPerSecond   = refreshHz / refreshesPerFrame

	patience = 10 * time.Second
)

// simulatedPanel is one run of the real panel program with --simulate.
type simulatedPanel struct {
	t       *testing.T
	binary  string
	socket  string
	process *exec.Cmd
	stderr  *bytes.Buffer
	// exited is closed when the process has ended, and exitError then says how
	exited    chan struct{}
	exitError error
}

func panelBinary(t *testing.T) string {
	t.Helper()
	binary, err := filepath.Abs("../../panel/build/panel")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(binary); err != nil {
		message := "the panel program has not been built (" + binary + "): run `make test-panel`, " +
			"which builds it in a Debian container first"
		if *requirePanel {
			t.Fatal(message)
		}
		t.Skip(message)
	}
	return binary
}

func startPanel(t *testing.T) *simulatedPanel {
	t.Helper()
	// Not under the test's own temporary directory: a socket path may only be about 100 bytes long
	directory, err := os.MkdirTemp("", "panel-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(directory) })

	panel := &simulatedPanel{t: t, binary: panelBinary(t), socket: filepath.Join(directory, "panel.sock")}
	panel.start()
	t.Cleanup(func() {
		panel.process.Process.Kill()
		<-panel.exited
		if t.Failed() {
			t.Logf("the panel said:\n%s", panel.stderr)
		}
	})
	return panel
}

func (panel *simulatedPanel) start() {
	panel.t.Helper()
	panel.stderr = &bytes.Buffer{}
	panel.process = exec.Command(panel.binary, "--simulate", "--socket="+panel.socket,
		"--refresh-hz="+strconv.Itoa(refreshHz), "--refreshes-per-frame="+strconv.Itoa(refreshesPerFrame))
	panel.process.Stderr = panel.stderr
	if err := panel.process.Start(); err != nil {
		panel.t.Fatalf("start the panel: %v", err)
	}
	exited, process := make(chan struct{}), panel.process
	panel.exited = exited
	go func() {
		panel.exitError = process.Wait()
		close(exited)
	}()
}

// client is the app's side: panelclient.Run with a renderer the test controls. Everything it records
// is written on Run's goroutine and read under the mutex.
type client struct {
	mutex    sync.Mutex
	renders  int
	off      bool
	stall    time.Duration
	hellos   []panelclient.Hello
	gone     []string
	reports  []report
	stopped  chan struct{}
	stopOnce func()
}

// report is one STATS from the panel, with how many frames the app had drawn when it arrived.
type report struct {
	stats   panelclient.Stats
	renders int
}

func runClient(t *testing.T, socket string) *client {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	c := &client{stopped: make(chan struct{}), stopOnce: stop}

	render := func(f *frame.Frame) (uint8, bool) {
		c.mutex.Lock()
		off, stall := c.off, c.stall
		c.stall = 0
		if !off {
			c.renders++
		}
		step := c.renders
		c.mutex.Unlock()

		if off {
			return 0, true
		}
		time.Sleep(stall)
		// Every frame differs from the last, as an animation's would
		f.Fill(frame.Color{R: uint8(step), G: 64, B: 128})
		return 50, false
	}
	events := func(event panelclient.Event) {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		switch event.Kind {
		case panelclient.Connected:
			c.hellos = append(c.hellos, event.Hello)
		case panelclient.Disconnected:
			c.gone = append(c.gone, event.Reason)
		case panelclient.StatsReceived:
			c.reports = append(c.reports, report{event.Stats, c.renders})
		}
	}

	go func() {
		defer close(c.stopped)
		if err := panelclient.Run(ctx, socket, render, events); !errors.Is(err, context.Canceled) {
			t.Errorf("the panel client stopped with %v", err)
		}
	}()
	t.Cleanup(func() {
		stop()
		<-c.stopped
	})
	return c
}

func (c *client) snapshot() (hellos []panelclient.Hello, gone []string, reports []report) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return append([]panelclient.Hello(nil), c.hellos...), append([]string(nil), c.gone...),
		append([]report(nil), c.reports...)
}

// waitFor polls until the condition holds.
func waitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// waitForReports waits until the panel has sent that many more STATS and returns all of them.
func (c *client) waitForReports(t *testing.T, more int) []report {
	t.Helper()
	_, _, before := c.snapshot()
	var reports []report
	waitFor(t, "the panel's reports", func() bool {
		_, _, reports = c.snapshot()
		return len(reports) >= len(before)+more
	})
	return reports
}

func TestThePanelGreetsTheAppWithWhatItsFlagsSaid(t *testing.T) {
	panel := startPanel(t)
	c := runClient(t, panel.socket)

	var hellos []panelclient.Hello
	waitFor(t, "the panel's HELLO", func() bool {
		hellos, _, _ = c.snapshot()
		return len(hellos) > 0
	})
	want := panelclient.Hello{
		RefreshHz: refreshHz, RefreshesPerFrame: refreshesPerFrame, Width: frame.Width, Height: frame.Height,
	}
	if hellos[0] != want {
		t.Errorf("HELLO = %+v, want %+v", hellos[0], want)
	}
}

func TestEveryFrameTheAppSendsIsShown(t *testing.T) {
	panel := startPanel(t)
	c := runClient(t, panel.socket)

	// The first report covers time from before the app connected, so it is left out
	reports := c.waitForReports(t, 4)[1:]
	for _, report := range reports {
		stats := report.stats
		if stats.State != panelclient.StateRunning {
			t.Errorf("the panel reports state %d, want running", stats.State)
		}
		// A timer in a virtual machine is not exact, so the period may hold a boundary more or fewer
		if stats.Ticks < framesPerSecond-5 || stats.Ticks > framesPerSecond+5 {
			t.Errorf("the panel counted %d boundaries in a second, want about %d", stats.Ticks,
				framesPerSecond)
		}
		if stats.FramesShown < stats.Ticks-1 || stats.FramesShown > stats.Ticks {
			t.Errorf("the panel showed %d new frames at %d boundaries, want one at each", stats.FramesShown,
				stats.Ticks)
		}
		if stats.LongestRepeatRun > 1 {
			t.Errorf("the panel repeated a frame %d times in a row with an app that answers at once",
				stats.LongestRepeatRun)
		}
	}
}

// A stall in the app must show as a pause: the panel repeats the last frame, and afterwards the app
// goes on one frame per boundary. If the app answered every request that queued up meanwhile, it
// would send a burst of frames of which the panel shows only the newest: a jump in the animation,
// and frames drawn that are never shown.
func TestAStallInTheAppIsRepeatedFramesAndNeverAJumpAhead(t *testing.T) {
	panel := startPanel(t)
	c := runClient(t, panel.socket)
	c.waitForReports(t, 2)

	const stall = 600 * time.Millisecond
	c.mutex.Lock()
	c.stall = stall
	c.mutex.Unlock()
	reports := c.waitForReports(t, 4)

	longestRun, shown := 0, 0
	for index, report := range reports {
		longestRun = max(longestRun, report.stats.LongestRepeatRun)
		shown += report.stats.FramesShown
		// Frames drawn and frames shown are counted at the same moment, on the client's goroutine.
		// A frame takes up to two boundaries to reach the panel, so a few are always on their way.
		if unseen := report.renders - shown; index > 0 && (unseen < 0 || unseen > 4) {
			t.Errorf("at report %d the app had drawn %d frames and the panel had shown %d: "+
				"%d drawn frames were never shown", index, report.renders, shown, unseen)
		}
	}

	stalledBoundaries := int(stall * framesPerSecond / time.Second)
	if longestRun < stalledBoundaries-3 {
		t.Errorf("the longest run of repeats was %d boundaries, want about %d for a stall of %v", longestRun,
			stalledBoundaries, stall)
	}
}

func TestOffDarkensThePanelAndTheNextFrameMakesItExitForACleanStart(t *testing.T) {
	panel := startPanel(t)
	c := runClient(t, panel.socket)
	c.waitForReports(t, 2)

	c.mutex.Lock()
	c.off = true
	c.mutex.Unlock()

	var last panelclient.Stats
	waitFor(t, "the panel to report that it is off", func() bool {
		_, _, reports := c.snapshot()
		last = reports[len(reports)-1].stats
		return last.State == panelclient.StateOffByRequest && last.Ticks == 0
	})
	select {
	case <-panel.exited:
		t.Fatalf("the panel exited (%v) on OFF; it must stay to be woken", panel.exitError)
	default:
	}

	c.mutex.Lock()
	c.off = false
	c.mutex.Unlock()

	select {
	case <-panel.exited:
		if panel.exitError != nil {
			t.Fatalf("the panel exited with %v after the waking frame, want status 0", panel.exitError)
		}
	case <-time.After(patience):
		t.Fatal("the panel did not exit after a frame arrived while it was off")
	}
	waitFor(t, "the app to notice the panel has gone", func() bool {
		_, gone, _ := c.snapshot()
		return len(gone) > 0
	})

	// systemd starts the panel again; the app must find it without help
	panel.start()
	waitFor(t, "the app to reconnect to the restarted panel", func() bool {
		hellos, _, _ := c.snapshot()
		return len(hellos) == 2
	})
	_, _, before := c.snapshot()
	waitFor(t, "frames on the restarted panel", func() bool {
		_, _, reports := c.snapshot()
		latest := reports[len(reports)-1].stats
		return len(reports) >= len(before)+2 && latest.State == panelclient.StateRunning &&
			latest.FramesShown > 0
	})
}

func TestThePanelStopsWithStatusZeroOnSIGTERM(t *testing.T) {
	panel := startPanel(t)
	c := runClient(t, panel.socket)
	c.waitForReports(t, 1)

	if err := panel.process.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case <-panel.exited:
		if panel.exitError != nil {
			t.Errorf("the panel exited with %v on SIGTERM, want status 0", panel.exitError)
		}
	case <-time.After(patience):
		t.Fatal("the panel did not stop on SIGTERM")
	}
	if _, err := os.Stat(panel.socket); !os.IsNotExist(err) {
		t.Errorf("the panel left its socket behind (stat: %v)", err)
	}
}

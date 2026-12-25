package app

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
)

// panelOffAfter is how long the display is dark before the panel is switched off for it. Until then it is given
// black frames, which look the same.
//
// Only a restart lights a panel that is off, and systemd takes one that is started ten times in two minutes for
// broken, for which the selector gives up a good release for ever. This keeps such restarts so far apart that
// nobody who plays with the on/off switch can cause that.
const panelOffAfter = 30 * time.Second

// display is the render loop. render and panelEvent run on the one goroutine that feeds the panel,
// and that goroutine must never wait for another: a frame that is late is a visible pause. So nothing
// here opens a file or a socket or takes a lock. What other goroutines hand in or read out goes
// through atomic values, and the two messages worth a line in the journal go to a channel that is
// allowed to be full.
type display struct {
	settings *settings.Store
	director *director.Director
	hub      *preview.Hub

	// Handed in by the housekeeping goroutine
	governed    atomic.Pointer[thermal.Output]
	clockSynced atomic.Bool
	zone        atomic.Pointer[time.Location]
	// clockAhead is how far the clock that the preview pretends to have is ahead of the real one, in
	// nanoseconds. On the device it is always 0.
	clockAhead atomic.Int64
	// isTrialJudged is true once it is known, and no longer guessed, whether this release is on trial
	isTrialJudged atomic.Bool

	// Used by the render goroutine alone
	ticksPerSecond int
	hasStarted     bool
	statsToSkip    int
	dark           frame.Frame
	// darkSince is when the panel last went dark, and zero while it is lit
	darkSince time.Time
	// isPanelOff is true once the panel has been told to switch off, also by an app before this one, until it is
	// lit again
	isPanelOff bool

	// Read out by the HTTP handlers and the watchdog
	signsOfLife   atomic.Uint64
	connected     atomic.Bool
	lit           atomic.Bool
	hello         atomic.Pointer[panelclient.Hello]
	stats         atomic.Pointer[panelclient.Stats]
	answeredRatio atomic.Uint64
	lastReason    atomic.Pointer[string]

	// started is closed at the first sign that frames have somewhere to go
	started chan struct{}
	// journal carries the panel's comings and goings to the goroutine that logs them
	journal chan panelclient.Event
}

func newDisplay(store *settings.Store, director *director.Director, hub *preview.Hub) *display {
	d := &display{
		settings: store,
		director: director,
		hub:      hub,
		started:  make(chan struct{}),
		journal:  make(chan panelclient.Event, 16),
	}
	// Nothing is known about the temperature yet, and a display that waited for it would start dark
	d.governed.Store(&thermal.Output{BrightnessCapPercent: 100, Stage: thermal.StageUnknown})
	d.zone.Store(time.Local)
	return d
}

// render draws the next frame. It is the panelclient.Renderer: called once each time the panel asks,
// however many requests were waiting, so the animation moves on by exactly one step.
func (d *display) render(f *frame.Frame) (brightness uint8, off bool) {
	d.signsOfLife.Add(1)

	now := d.now()
	governed := d.governed.Load()
	if governed.PanelOff {
		d.director.GoDark()
	}
	isDark := governed.PanelOff || d.director.Render(f, now, d.clockSynced.Load(), d.ticksPerSecond)
	// An app that starts beside a panel that is off has itself been restarted alone, which nobody is to notice. A new
	// release starts its panel with it.
	if isDark || d.isPanelOff && !d.isTrialJudged.Load() {
		// The preview would otherwise go on showing the last picture the panel had
		d.hub.Publish(&d.dark)
		if d.darkSince.IsZero() {
			d.darkSince = now
		}
		// Heat does not wait: black frames keep a processor core busy
		if governed.PanelOff || now.Sub(d.darkSince) >= panelOffAfter {
			d.isPanelOff = true
		}
		if d.isPanelOff {
			return 0, true
		}
		f.Clear()
		return 1, false
	}
	d.darkSince, d.isPanelOff = time.Time{}, false

	if !d.lit.Load() && !f.IsBlack() {
		d.lit.Store(true)
	}
	d.hub.Publish(f)
	return uint8(governed.EffectiveBrightness(d.brightness(now))), false
}

// brightness is the one in force at that time, in percent, before the heat has its say: the schedule's while it asks
// for one, and otherwise the display's own.
func (d *display) brightness(now time.Time) int {
	if scheduled := d.director.ScheduledBrightness(now, d.clockSynced.Load()); scheduled != 0 {
		return scheduled
	}
	return d.settings.Current().Brightness
}

// now is the time in the display's zone. Adding to the time keeps its monotonic reading.
func (d *display) now() time.Time {
	return time.Now().Add(time.Duration(d.clockAhead.Load())).In(d.zone.Load())
}

// runsOnTicker says that frames are paced by the app's own ticker, which stands in for a panel that
// is connected and shows every frame.
func (d *display) runsOnTicker(ticksPerSecond int) {
	d.ticksPerSecond = ticksPerSecond
	d.connected.Store(true)
	d.setAnsweredRatio(1)
	d.markStarted()
}

// panelEvent takes what panelclient.Run reports about the panel.
func (d *display) panelEvent(event panelclient.Event) {
	d.signsOfLife.Add(1)

	switch event.Kind {
	case panelclient.Connected:
		hello := event.Hello
		d.hello.Store(&hello)
		// Never 0, which would be no animation at all
		d.ticksPerSecond = max(hello.RefreshHz/hello.RefreshesPerFrame, 1)
		// The panel's first report on a connection covers time from before the app was there
		d.statsToSkip = 1
		d.connected.Store(true)
		d.markStarted()
		d.report(event)

	case panelclient.Disconnected:
		// In this order, so that nobody reads "no panel" next to the ratio of the panel that left
		d.setAnsweredRatio(0)
		d.connected.Store(false)
		reason := event.Reason
		d.lastReason.Store(&reason)
		d.report(event)

	case panelclient.StatsReceived:
		stats := event.Stats
		d.stats.Store(&stats)
		if stats.State == panelclient.StateOffByRequest {
			d.isPanelOff = true
		}
		if d.statsToSkip > 0 {
			d.statsToSkip--
			return
		}
		// In the period the panel went off, the app answered a tick with OFF instead of a frame; that
		// is not a frame it failed to draw. And while off the panel asks for no frames at all.
		if stats.State == panelclient.StateRunning && stats.Ticks > 0 {
			d.setAnsweredRatio(min(float64(stats.FramesShown)/float64(stats.Ticks), 1))
		}
	}
}

func (d *display) markStarted() {
	if !d.hasStarted {
		d.hasStarted = true
		close(d.started)
	}
}

// report hands an event to the journal, or drops it: a full journal must not hold up a frame.
func (d *display) report(event panelclient.Event) {
	select {
	case d.journal <- event:
	default:
	}
}

func (d *display) setAnsweredRatio(ratio float64) {
	d.answeredRatio.Store(math.Float64bits(ratio))
}

func (d *display) answered() float64 {
	return math.Float64frombits(d.answeredRatio.Load())
}

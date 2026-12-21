package app

import (
	"math"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
)

// display is the render loop. render and panelEvent run on the one goroutine that feeds the panel,
// and that goroutine must never wait for another: a frame that is late is a visible pause. So nothing
// here opens a file or a socket or takes a lock. What other goroutines hand in or read out goes
// through atomic values, and the two messages worth a line in the journal go to a channel that is
// allowed to be full.
type display struct {
	settings *settings.Store
	hub      *preview.Hub

	// Handed in by the housekeeping goroutine
	governed    atomic.Pointer[thermal.Output]
	clockSynced atomic.Bool

	// Used by the render goroutine alone
	sceneName   string
	scene       scene.Scene
	inputs      scene.Inputs
	hasStarted  bool
	statsToSkip int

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

func newDisplay(store *settings.Store, hub *preview.Hub) *display {
	d := &display{
		settings: store,
		hub:      hub,
		started:  make(chan struct{}),
		journal:  make(chan panelclient.Event, 16),
	}
	// Nothing is known about the temperature yet, and a display that waited for it would start dark
	d.governed.Store(&thermal.Output{BrightnessCapPercent: 100, Stage: thermal.StageUnknown})
	return d
}

// render draws the next frame. It is the panelclient.Renderer: called once each time the panel asks,
// however many requests were waiting, so the animation moves on by exactly one step.
func (d *display) render(f *frame.Frame) (brightness uint8, off bool) {
	d.signsOfLife.Add(1)

	governed := d.governed.Load()
	if governed.PanelOff {
		return 0, true
	}

	chosen := d.settings.Current()
	if chosen.Scene != d.sceneName || d.scene == nil {
		// The next frame after a change of settings already shows the new scene, from its beginning
		d.sceneName = chosen.Scene
		d.scene = sceneOrDefault(chosen.Scene)
	}

	d.inputs.Now = time.Now()
	d.inputs.ClockSynced = d.clockSynced.Load()
	d.scene.Draw(f, &d.inputs)
	d.inputs.Tick++

	if !d.lit.Load() && !f.IsBlack() {
		d.lit.Store(true)
	}
	d.hub.Publish(f)
	return uint8(governed.EffectiveBrightness(chosen.Brightness)), false
}

// runsOnTicker says that frames are paced by the app's own ticker, which stands in for a panel that
// is connected and shows every frame.
func (d *display) runsOnTicker(ticksPerSecond int) {
	d.inputs.TicksPerSecond = ticksPerSecond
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
		// Never 0, which a scene would divide by
		d.inputs.TicksPerSecond = max(hello.RefreshHz/hello.RefreshesPerFrame, 1)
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

// sceneOrDefault makes the scene of that name. Settings written by a newer version can name a scene
// this version does not have (after a rollback), and the display must still show something.
func sceneOrDefault(name string) scene.Scene {
	if chosen, err := scene.New(name); err == nil {
		return chosen
	}
	fallback, err := scene.New(settings.DefaultScene)
	if err != nil {
		// New refuses to start without the default scene, so this cannot be reached
		panic(err)
	}
	return fallback
}

// Package app is the program that draws the display and serves the device's pages. It joins the
// render loop to the panel, the settings, the thermal governor and the HTTP routes.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sdnotify"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
)

const (
	// DevTicksPerSecond is the frame rate of the ticker that stands in for the panel in --dev.
	DevTicksPerSecond = 30

	// The preview travels over the same Wi-Fi chip whose interrupts compete with the panel
	devicePreviewFramesPerSecond = 10

	housekeepingInterval = time.Second
	shutdownGrace        = 3 * time.Second

	// The file systemd-timesyncd creates once it has set the clock from the network
	clockSyncedFlag = "/run/systemd/timesync/synchronized"
)

// Config is everything the app is told at start. All of it is required.
type Config struct {
	// Version is the version of the release this app belongs to.
	Version string
	// Dev runs the app without a panel and without a Pi: a ticker asks for the frames and the
	// device's metrics are made up.
	Dev bool
	// DataDirectory is where the settings are kept.
	DataDirectory string
	// PanelSocket is the panel's socket. Unused in Dev.
	PanelSocket string
	// UpdaterURL is where the updater of the same release answers, for example http://127.0.0.1:8081.
	UpdaterURL string
	Log        *log.Logger
}

// App is the running app.
type App struct {
	config   Config
	started  time.Time
	settings *settings.Store
	source   device.Source
	governor *thermal.Governor
	hub      *preview.Hub
	display  *display
	updater  *http.Client

	// ready is true once start-up has finished: the moment systemd is told READY=1
	ready atomic.Bool
}

// New loads the settings and prepares everything, without drawing or serving anything yet.
func New(config Config) (*App, error) {
	if !strings.HasPrefix(config.UpdaterURL, "http://") {
		return nil, fmt.Errorf("updater address %q is not an http:// address", config.UpdaterURL)
	}
	if _, err := scene.New(settings.DefaultScene); err != nil {
		return nil, fmt.Errorf("the default scene is missing: %w", err)
	}
	governor, err := thermal.New(thermal.DefaultConfig())
	if err != nil {
		return nil, err
	}

	// A data directory that cannot be made is not a reason to stay dark: the settings store then
	// answers with the defaults and says that nothing can be kept
	if err := os.MkdirAll(config.DataDirectory, 0o750); err != nil {
		config.Log.Printf("the data directory cannot be created: %v", err)
	}
	store := settings.Load(config.DataDirectory)
	for _, warning := range store.Warnings() {
		config.Log.Print(warning)
	}
	if chosen := store.Current().Scene; !slices.Contains(scene.Names(), chosen) {
		config.Log.Printf("the stored scene %q is not one this version has; showing %q until another is chosen",
			chosen, settings.DefaultScene)
	}

	app := &App{
		config:   config,
		started:  time.Now(),
		settings: store,
		governor: governor,
		// The updater is on this device: a proxy from the environment has no business in between
		updater: &http.Client{Transport: &http.Transport{}},
	}
	if config.Dev {
		app.source = device.NewFake()
		app.hub = preview.NewHub(0)
	} else {
		app.source = device.NewSystem("/proc", "/sys", config.DataDirectory)
		app.hub = preview.NewHub(devicePreviewFramesPerSecond)
	}
	app.display = newDisplay(store, app.hub)
	return app, nil
}

// Run draws frames and answers HTTP on the listener until the context ends, which is the ordinary
// way to stop and returns nil.
func (a *App) Run(ctx context.Context, listener net.Listener) error {
	watchdogInterval, err := sdnotify.WatchdogInterval()
	if err != nil {
		listener.Close()
		return err
	}

	ctx, stop := context.WithCancel(ctx)
	defer stop()

	// The first reading comes before the first frame, so a Pi that starts hot starts dimmed
	a.observeTemperature()
	go a.keepHouse(ctx)
	go a.writeJournal(ctx)
	if watchdogInterval > 0 {
		go a.feedWatchdog(ctx, watchdogInterval)
	}

	failed := make(chan error, 2)
	go func() { failed <- a.feedPanel(ctx) }()

	server := &http.Server{
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// The preview stream sets a deadline of its own for every write
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    time.Minute,
		MaxHeaderBytes: 16 << 10,
		// A request's context ends with the app, which is what ends the preview streams
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	go func() { failed <- server.Serve(listener) }()

	go a.announceReady(ctx)

	var cause error
	select {
	case <-ctx.Done():
	case cause = <-failed:
	}
	stop()

	// The context that just ended cannot bound the shutdown it started
	grace, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	server.Shutdown(grace)

	if cause == nil || errors.Is(cause, context.Canceled) || errors.Is(cause, http.ErrServerClosed) {
		return nil
	}
	return cause
}

// feedPanel runs the render loop until the context ends.
func (a *App) feedPanel(ctx context.Context) error {
	if a.config.Dev {
		a.display.runsOnTicker(DevTicksPerSecond)
		return panelclient.RunTicker(ctx, DevTicksPerSecond, a.display.render)
	}
	return panelclient.Run(ctx, a.config.PanelSocket, a.display.render, a.display.panelEvent)
}

// announceReady tells systemd that start-up has finished. By then the settings are loaded and the
// listener is bound, because both come before Run; what is waited for here is the panel.
func (a *App) announceReady(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	case <-a.display.started:
	}
	a.ready.Store(true)
	if err := sdnotify.Ready(); err != nil {
		a.config.Log.Printf("systemd was not told the app is ready: %v", err)
	}
}

// feedWatchdog tells systemd the app is alive, twice per watchdog interval, for as long as the
// render loop is.
//
// The notification is a write to a socket, which has no place in the render loop itself. So the loop
// only counts its signs of life (a frame drawn, or anything heard from the panel) and this goroutine
// vouches for it when the count has moved. A healthy panel is heard from at least once a second in
// every state, lit or off, so a count that stands still while the panel is connected means the loop
// is frozen or the panel is: no notification is sent and systemd restarts the app.
//
// While the panel is absent there is nothing to count, and that must not get the app killed: the
// panel restarts on purpose each time the display is switched back on, and a panel that cannot run
// is its own unit's failure. In that state the notification is sent regardless.
func (a *App) feedWatchdog(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval / 2)
	defer ticker.Stop()

	seen := a.display.signsOfLife.Load()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		now := a.display.signsOfLife.Load()
		if now == seen && a.display.connected.Load() {
			a.config.Log.Printf("the render loop has shown no sign of life for %v; not feeding the watchdog",
				interval/2)
			continue
		}
		seen = now
		if err := sdnotify.Watchdog(); err != nil {
			a.config.Log.Printf("the watchdog was not fed: %v", err)
		}
	}
}

// keepHouse does once a second what the render loop must not do itself: read files.
func (a *App) keepHouse(ctx context.Context) {
	ticker := time.NewTicker(housekeepingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.observeTemperature()
		}
	}
}

// observeTemperature gives the thermal governor its reading and hands the result to the render loop.
// The governor counts on one call a second.
func (a *App) observeTemperature() {
	var governed thermal.Output
	if reading := a.source.Temperature(); reading.Available {
		governed = a.governor.Observe(reading.Value)
	} else {
		governed = a.governor.ObserveFailure()
	}

	previous := a.display.governed.Swap(&governed)
	if previous.Stage != governed.Stage {
		a.config.Log.Printf("thermal stage is now %s (brightness cap %d%%, panel off: %t)",
			governed.Stage, governed.BrightnessCapPercent, governed.PanelOff)
	}

	if a.config.Dev {
		a.display.clockSynced.Store(true)
	} else if _, err := os.Stat(clockSyncedFlag); err == nil {
		a.display.clockSynced.Store(true)
	}
}

// writeJournal logs the panel's comings and goings, which the render loop only puts in a channel.
func (a *App) writeJournal(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-a.display.journal:
			switch event.Kind {
			case panelclient.Connected:
				a.config.Log.Printf("the panel is connected: %d Hz, a frame every %d refreshes",
					event.Hello.RefreshHz, event.Hello.RefreshesPerFrame)
			case panelclient.Disconnected:
				a.config.Log.Printf("no panel: %s", event.Reason)
			}
		}
	}
}

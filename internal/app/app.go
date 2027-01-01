// Package app is the program that draws the display and serves the device's pages. It joins the
// render loop to the panel, the settings, the thermal governor, everything the display shows and the
// HTTP routes.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/books"
	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/library"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/pin"
	"github.com/lahlan-h/celestial-melody/internal/preview"
	"github.com/lahlan-h/celestial-melody/internal/releasenotes"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sdnotify"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/special"
	"github.com/lahlan-h/celestial-melody/internal/spotify"
	"github.com/lahlan-h/celestial-melody/internal/thermal"
	"github.com/lahlan-h/celestial-melody/internal/updater"
	"github.com/lahlan-h/celestial-melody/internal/weather"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	// DevTicksPerSecond is the frame rate of the ticker that stands in for the panel in --dev.
	DevTicksPerSecond = 30

	// The preview travels over the same Wi-Fi chip whose interrupts compete with the panel
	devicePreviewFramesPerSecond = 10

	shutdownGrace = 3 * time.Second

	// The start-up picture is complete after scene.StartupSeconds and stays for a moment
	startupLength = (scene.StartupSeconds + 1) * time.Second

	// Unpacking takes one photo at a time; a second one may be on its way over the network meanwhile
	simultaneousUploads = 2
	// As many books as there can be make an answer of 10 MB, which takes twice that while it is written
	simultaneousBookLists = 2
	// What the display asks of the book search at once, however many phones look for a book, and of the weather's
	// search for a place
	simultaneousBookSearches  = 2
	simultaneousPlaceSearches = 2

	// How long systemd waits for the panel before it is told that the app has started without one. A panel that is
	// there answers within seconds. This has to stay well under TimeoutStartSec= in celestial-app.service.
	absentPanelPatience = 30 * time.Second

	// The file systemd-timesyncd creates once it has set the clock from the network
	clockSyncedFlag = "/run/systemd/timesync/synchronized"
)

// Config is everything the app is told at start. All of it is required.
type Config struct {
	// Version is the version of the release this app belongs to.
	Version string
	// Notes are the notes of that release as dev/release-notes prints them. Without them the app only says less.
	Notes string
	// Dev runs the app without a panel and without a Pi: a ticker asks for the frames, and everything only
	// the device can do is simulated.
	Dev bool
	// DataDirectory is where everything is kept: settings, photos, logins and the last forecast.
	DataDirectory string
	// PanelSocket is the panel's socket. Unused in Dev.
	PanelSocket string
	// UpdaterURL is where the updater of the same release answers, for example http://127.0.0.1:8081.
	// Unused in Dev.
	UpdaterURL string
	// Port is the port the pages are served on, for the addresses the display tells people.
	Port int
	// Getenv reads the environment, which holds the Spotify app's credentials and the hotspot's name: os.Getenv.
	Getenv func(name string) string
	// Transport carries the requests to the weather service and to Spotify: http.DefaultTransport.
	Transport http.RoundTripper
	Log       *log.Logger
}

// App is the running app.
type App struct {
	config   Config
	notes    []string
	started  time.Time
	settings *settings.Store
	source   device.Source
	governor *thermal.Governor
	hub      *preview.Hub
	director *director.Director
	display  *display
	library  *library.Library
	books    *books.Store
	places   *weather.Client
	weather  *weather.Service
	spotify  *spotify.Service
	guard    *pin.Guard
	setup    *wifi.Setup
	updater  updaterLink
	// bookSearch is asked only when a phone looks for a book
	bookSearch *books.SearchClient
	internet   *internet
	// preview is what stands in for the device in --dev, nil on the device
	preview *simulation
	// isClockSet reports whether the wall clock has been set from the network
	isClockSet func() bool

	// uploads holds a place for each photo being received, bookLists one for each answer with a list of books,
	// and bookSearches and placeSearches one for each question to the book search and to the weather's for a place
	uploads       chan struct{}
	bookLists     chan struct{}
	bookSearches  chan struct{}
	placeSearches chan struct{}

	// ready is true once the panel has been there, without which no new release is kept
	ready atomic.Bool

	// updaterSeen is the updater's last answer, nil until it has given one
	updaterSeen atomic.Pointer[updater.Status]

	// hasRefusedSave is true once the card has turned down a change. The updater looks at the card only now and then.
	hasRefusedSave atomic.Bool

	// planning keeps two changes of the settings from being handed to the display in the wrong order. It
	// guards onTrial, litByHand, layoutByHand, brightnessByHand and heldSince.
	planning sync.Mutex
	// onTrial is true while the updater has yet to decide whether this release works. See planOf.
	onTrial bool
	// litByHand is true once somebody has switched the display on, which beats a schedule that has it off. The
	// schedule's next change ends that, and so do a new schedule and a restart.
	litByHand bool
	// layoutByHand is true once somebody has asked for a layout to be shown now, which beats that of every entry of
	// the schedule, but not its brightness. It ends as litByHand does, except that it outlasts switching the display
	// off and on.
	layoutByHand bool
	// brightnessByHand is true once somebody has set the display's own brightness, which beats that of every entry
	// of the schedule. It ends as layoutByHand does.
	brightnessByHand bool
	// heldSince is the moment after which a change of the schedule ends what was chosen by hand. It is zero
	// until housekeeping has seen the choice and knows the time.
	heldSince time.Time

	// Used by the housekeeping goroutine alone
	shownNotice wifi.Notice
	shownBooks  *scene.Books
	wasUnderWay bool
	marks       marks
	agenda      special.Agenda
	offered     offer
}

// New loads what is stored and prepares everything, without drawing or serving anything yet.
func New(config Config) (*App, error) {
	if !config.Dev && !strings.HasPrefix(config.UpdaterURL, "http://") {
		return nil, fmt.Errorf("updater address %q is not an http:// address", config.UpdaterURL)
	}
	governor, err := thermal.New(thermal.DefaultConfig())
	if err != nil {
		return nil, err
	}

	// A data directory that cannot be made is not a reason to stay dark: whatever is kept there then
	// starts from its defaults and says that nothing can be kept
	if err := os.MkdirAll(config.DataDirectory, 0o750); err != nil {
		config.Log.Printf("the data directory cannot be created: %v", err)
	}

	notes, err := releasenotes.Decode(config.Notes)
	if err != nil {
		config.Log.Printf("the dashboard cannot say what is new in this version: %v", err)
	}

	app := &App{
		config:        config,
		notes:         notes,
		started:       time.Now(),
		governor:      governor,
		uploads:       make(chan struct{}, simultaneousUploads),
		bookLists:     make(chan struct{}, simultaneousBookLists),
		bookSearches:  make(chan struct{}, simultaneousBookSearches),
		placeSearches: make(chan struct{}, simultaneousPlaceSearches),
		onTrial:       true,
	}
	transport := config.Transport
	if config.Dev {
		app.preview = newSimulation(config.Version, notes)
		app.source = app.preview.device
		app.hub = preview.NewHub(0)
		app.updater = app.preview.updater
		app.setup = wifi.New(app.preview.network, config.Port, config.DataDirectory, poweredOn(app.source), config.Log)
		app.isClockSet = app.preview.clockSynced.Load
		transport = app.preview.interrupt(transport)
		app.library = library.Open(config.DataDirectory, app.preview.freeBytes)
	} else {
		app.source = device.NewSystem("/proc", "/sys", config.DataDirectory)
		app.hub = preview.NewHub(devicePreviewFramesPerSecond)
		app.updater = newUpdaterClient(config.UpdaterURL)
		manager := wifi.NewNMCLI(config.Getenv("HOTSPOT_SSID"), config.Log)
		app.setup = wifi.New(manager, config.Port, config.DataDirectory, poweredOn(app.source), config.Log)
		app.isClockSet = isClockSynced
		app.library = library.Open(config.DataDirectory, nil)
	}

	app.internet = &internet{next: transport}
	app.places = weather.NewClient(weather.ClientConfig{
		ForecastURL: weather.DefaultForecastURL, PlacesURL: weather.DefaultPlacesURL, Transport: app.internet,
	})
	// Not through app.internet: a library that is slow to answer does not mean that the home has lost its connection
	app.bookSearch = books.NewSearchClient(books.DefaultSearchURL, transport)
	app.weather = weather.NewService(weather.Config{
		Directory: config.DataDirectory, Client: app.places, Now: time.Now, Log: config.Log,
	})
	app.spotify = spotify.New(spotify.Config{
		Credentials:   spotify.CredentialsFromEnvironment(config.Getenv),
		DataDirectory: config.DataDirectory, Transport: app.internet, Log: config.Log,
	})
	app.guard = pin.Load(config.DataDirectory, config.Log)
	app.settings = settings.Load(config.DataDirectory)
	app.books = books.Open(config.DataDirectory)
	for _, warning := range slices.Concat(app.settings.Warnings(), app.library.Warnings(), app.books.Warnings()) {
		config.Log.Print(warning)
	}
	if stored := app.settings.Current(); stored.Power == "off" && stored.SwitchedOffAt != nil {
		app.heldSince = *stored.SwitchedOffAt
	}
	if config.Dev {
		app.furnishPreview()
	}

	app.director, err = director.New(director.Config{
		NewScene: scene.New, LoadPhoto: app.loadPhoto, StartupLength: startupLength, Seed: rand.Uint64(),
	})
	if err != nil {
		return nil, err
	}
	app.display = newDisplay(app.settings, app.director, app.hub)
	// The first of these works out tables that the last one of the year must not have to wait for
	special.NewYearsEnd()
	return app, nil
}

// poweredOn is when the device was started, or this app if nobody can tell. The clock is no help, for the Pi has none
// that runs while it is unplugged.
func poweredOn(source device.Source) time.Time {
	uptime := source.Snapshot().UptimeSeconds
	if !uptime.Available {
		return time.Now()
	}
	return time.Now().Add(-time.Duration(uptime.Value * float64(time.Second)))
}

// loadPhoto is the library's Frame with a line in the journal, because the director passes over a photo
// that cannot be read without a word.
func (a *App) loadPhoto(id string) (*frame.Frame, error) {
	picture, err := a.library.Frame(id)
	// A photo deleted a moment ago is no news
	if err != nil && !errors.Is(err, library.ErrPhotoNotFound) {
		a.config.Log.Printf("a photo cannot be shown: %v", err)
	}
	return picture, err
}

func isClockSynced() bool {
	_, err := os.Stat(clockSyncedFlag)
	return err == nil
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

	// The first round comes before the first frame, so a Pi that starts hot starts dimmed, and the display
	// never shows a moment of what was not chosen
	a.director.SetPlaylist(a.library.Playlist())
	a.applySettings()
	a.tidy()

	var services sync.WaitGroup
	for _, run := range []func(ctx context.Context){
		a.keepHouse, a.writeJournal, a.followUpdater, a.director.Run, a.weather.Run, a.spotify.Run, a.setup.Run,
	} {
		services.Go(func() { run(ctx) })
	}
	if a.config.Dev {
		services.Go(func() { a.placePreview(ctx) })
	}
	if watchdogInterval > 0 {
		services.Go(func() { a.feedWatchdog(ctx, watchdogInterval) })
	}
	services.Go(func() { a.announceReady(ctx) })

	failed := make(chan error, 2)
	go func() { failed <- a.feedPanel(ctx) }()

	server := &http.Server{
		Handler:           a.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		// The preview stream and the uploads set deadlines of their own
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    time.Minute,
		MaxHeaderBytes: 16 << 10,
		// A request's context ends with the app, which is what ends the preview streams
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	go func() { failed <- server.Serve(listener) }()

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
	stopped := make(chan struct{})
	go func() {
		services.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-grace.Done():
		a.config.Log.Print("something was still running when the time to stop was over")
	}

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
//
// Without a panel systemd is told all the same after a while. It would otherwise stop the app every minute, which
// takes the dashboard away, and after five times the selector would give the release up for a fault of the hardware.
// The health check goes on saying that the app is not ready, so a new release that cannot run its panel is not kept.
func (a *App) announceReady(ctx context.Context) {
	tellSystemd := func() {
		if err := sdnotify.Ready(); err != nil {
			a.config.Log.Printf("systemd was not told the app is ready: %v", err)
		}
	}
	select {
	case <-ctx.Done():
		return
	case <-a.display.started:
		a.ready.Store(true)
		tellSystemd()
		return
	case <-time.After(absentPanelPatience):
		a.config.Log.Printf("no panel after %v; the dashboard runs without it", absentPanelPatience)
		tellSystemd()
	}
	select {
	case <-ctx.Done():
	case <-a.display.started:
		a.ready.Store(true)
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
// panel restarts on purpose when the display is lit again after some time in the dark, and a panel that
// cannot run is its own unit's failure. In that state the notification is sent regardless.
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

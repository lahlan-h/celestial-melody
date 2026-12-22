package wifi

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

// State is how far the first-time setup has come, in the words of the API.
type State string

const (
	// SetupDone means that there is nothing to set up, whether or not the Wi-Fi is there right now.
	SetupDone State = "done"
	// SetupNeeded means that the hotspot is on and waits for a phone with the Wi-Fi details.
	SetupNeeded State = "needed"
	// SetupJoining means that the details have arrived and are being tried.
	SetupJoining State = "joining"
)

const (
	// openedFile exists once the dashboard has been opened from a phone.
	openedFile = "dashboard-opened"

	// How often the state of the link is read, which costs two small files and no process
	pollInterval = 2 * time.Second

	// How long the display goes on starting while NetworkManager does not answer
	networkManagerPatience = time.Minute
	// How long a saved network has to appear after power on before the hotspot starts
	savedNetworkPatience = 5 * time.Minute

	// While the hotspot is on, how often it makes way for the saved network, and for how long
	retryInterval = 5 * time.Minute
	retryLength   = 45 * time.Second
	// A phone that asked for something this recently is in the middle of setup and is not to lose the hotspot
	phonePatience = 5 * time.Minute

	// The answer to the request that asked for it travels over the very network that is about to go
	answerFirst = time.Second

	// A hotspot that could not be started is tried again after this long, and one that has been gone for this
	// long is started again
	hotspotPatience = 20 * time.Second

	// NetworkManager calls a network joined as soon as it has an address of either kind
	addressPatience = 30 * time.Second

	forgetAttempts = 3
	forgetPause    = 5 * time.Second
	namePause      = time.Minute
)

// ErrNotWaiting refuses Wi-Fi details while the hotspot is not waiting for any.
var ErrNotWaiting = errors.New("the display isn't waiting for Wi-Fi details")

// Status is what the rest of the app needs to know about the network, as one moment's immutable value.
type Status struct {
	Setup State
	// Starting is true until the device knows whether it has a saved network. Until then there is nothing
	// better to show than the start-up picture.
	Starting bool
	// DetailsWrong is true from the moment that the details from the setup page failed until others are sent.
	DetailsWrong bool
	// QRURL is the address the panel shows as a QR code instead of anything else, or "" for none.
	QRURL string
	// Online is true while the device is on the home Wi-Fi. Address and SignalDBm are only set then, the
	// signal being 0 when it is not known, and Name follows a moment later.
	Online    bool
	Address   string
	Name      string
	SignalDBm int
}

// Setup gets the device onto the home Wi-Fi and keeps track of it.
type Setup struct {
	manager NetworkManager
	port    int
	opened  string // the path of openedFile
	log     *log.Logger

	status atomic.Pointer[Status]
	// dashboardOpened stands for openedFile, so that telling the display again costs nothing.
	dashboardOpened atomic.Bool

	resets chan struct{}
	// details holds at most one submission, because accepting one ends the waiting for more.
	details chan Credentials

	// mutex guards the fields below it.
	mutex     sync.Mutex
	waiting   bool
	phoneSeen time.Time

	// The rest belongs to the goroutine of Run.

	// forgetting is true while a reset has not managed to forget every network.
	forgetting bool
}

// New returns the setup of a device whose pages are served on the port. The directory keeps whether the
// dashboard has ever been opened. Nothing happens before Run.
func New(manager NetworkManager, port int, dataDirectory string, logger *log.Logger) *Setup {
	setup := &Setup{
		manager: manager,
		port:    port,
		opened:  filepath.Join(dataDirectory, openedFile),
		log:     logger,
		resets:  make(chan struct{}, 1),
		details: make(chan Credentials, 1),
	}
	_, err := os.Stat(setup.opened)
	setup.dashboardOpened.Store(err == nil)
	setup.status.Store(&Status{Setup: SetupDone, Starting: true})
	return setup
}

// Status returns the current state. It never blocks, so the render loop may call it.
func (setup *Setup) Status() Status {
	status := *setup.status.Load()
	status.QRURL = setup.qrURL(status)
	return status
}

func (setup *Setup) qrURL(status Status) string {
	switch {
	case status.Setup != SetupDone:
		return setup.url(hotspotAddress.String())
	case status.Online && !setup.dashboardOpened.Load():
		return setup.url(status.Address)
	default:
		return ""
	}
}

func (setup *Setup) url(host string) string {
	if setup.port != 80 {
		host = net.JoinHostPort(host, strconv.Itoa(setup.port))
	}
	return "http://" + host
}

// Check says whether Submit would take these details, for a caller that has something else to do in between.
// The error is ErrNotWaiting, or a sentence for the owner about the details.
func (setup *Setup) Check(network Credentials) error {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	return setup.checkLocked(network)
}

func (setup *Setup) checkLocked(network Credentials) error {
	if !setup.waiting {
		return ErrNotWaiting
	}
	return setup.manager.Check(network)
}

// Submit takes the home Wi-Fi's details from the setup page. The hotspot stays up for another second, for the
// answer to reach the phone. The errors are those of Check.
func (setup *Setup) Submit(network Credentials) error {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	if err := setup.checkLocked(network); err != nil {
		return err
	}
	setup.waiting = false
	setup.publish(func(status *Status) {
		status.Setup = SetupJoining
		status.DetailsWrong = false
	})
	setup.details <- network
	return nil
}

// PhoneSeen says that a phone is using the setup page, which keeps the hotspot up for a while.
func (setup *Setup) PhoneSeen() {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	setup.phoneSeen = time.Now()
}

// DashboardOpened says that a phone has opened the dashboard over the home Wi-Fi, which is what the QR code of
// the device's own address was for. Only the first call after a setup writes anything.
func (setup *Setup) DashboardOpened() {
	status := setup.status.Load()
	if status.Setup != SetupDone || !status.Online || setup.dashboardOpened.Swap(true) {
		return
	}
	if err := atomicfile.Write(setup.opened, nil, 0o644); err != nil {
		setup.log.Printf("the QR code of the dashboard will be back after a restart: %v", err)
	}
}

// Reset forgets the home Wi-Fi and starts setup again, a second from now so that the answer to the request
// still reaches the phone.
func (setup *Setup) Reset() {
	select {
	case setup.resets <- struct{}{}:
	default: // one is already on its way
	}
}

// Run does the work until the context ends.
func (setup *Setup) Run(ctx context.Context) {
	joined := setup.start(ctx)
	for ctx.Err() == nil {
		if !joined {
			setup.runHotspot(ctx)
		}
		setup.watchHomeNetwork(ctx)
		joined = false
	}
}

// start finds out how the device begins, and returns true when it is on the home Wi-Fi.
func (setup *Setup) start(ctx context.Context) bool {
	setup.awaitNetworkManager(ctx)

	link := setup.manager.Link()
	if link.isHome() {
		return true
	}
	// The app was restarted in the middle of setup, and a hotspot that is on keeps the saved network off
	if link.isHotspot() {
		return false
	}
	saved, err := setup.manager.SavedNetworks(ctx)
	if err != nil {
		// Whoever has a saved network must not be asked for it again because a program failed
		setup.log.Printf("assuming that a network is saved: %v", err)
	} else if len(saved) == 0 {
		return false
	}
	setup.publish(func(status *Status) { status.Starting = false })
	return setup.awaitHome(ctx, savedNetworkPatience)
}

func (setup *Setup) awaitNetworkManager(ctx context.Context) {
	patience := time.Now().Add(networkManagerPatience)
	for ctx.Err() == nil && !setup.manager.Link().isHome() && !setup.manager.IsRunning(ctx) {
		if setup.status.Load().Starting && time.Now().After(patience) {
			setup.log.Print("NetworkManager does not answer; the display goes on without a network")
			setup.publish(func(status *Status) { status.Starting = false })
		}
		sleep(ctx, pollInterval)
	}
}

// awaitHome waits for the device to be on the home Wi-Fi and says whether it is.
func (setup *Setup) awaitHome(ctx context.Context, patience time.Duration) bool {
	deadline := time.Now().Add(patience)
	for !setup.manager.Link().isHome() {
		if ctx.Err() != nil || !time.Now().Before(deadline) {
			return false
		}
		sleep(ctx, pollInterval)
	}
	return true
}

// watchHomeNetwork reports on the home Wi-Fi until a reset. A connection that drops needs nothing done:
// NetworkManager joins again by itself.
func (setup *Setup) watchHomeNetwork(ctx context.Context) {
	defer setup.publish(func(status *Status) { status.goOffline() })

	var nextNameLookup time.Time
	for {
		link := setup.manager.Link()
		if !link.isHome() {
			nextNameLookup = time.Time{}
		}
		setup.publish(func(status *Status) {
			status.Setup, status.Starting, status.DetailsWrong = SetupDone, false, false
			if !link.isHome() {
				status.goOffline()
				return
			}
			status.Online, status.Address, status.SignalDBm = true, link.Address.String(), link.SignalDBm
		})

		if link.isHome() && setup.status.Load().Name == "" && !time.Now().Before(nextNameLookup) {
			nextNameLookup = time.Now().Add(namePause)
			if name, err := setup.manager.NetworkName(ctx); err != nil {
				setup.log.Printf("the name of the Wi-Fi is not known: %v", err)
			} else {
				setup.publish(func(status *Status) { status.Name = name })
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-setup.resets:
			setup.forgetEverything(ctx)
			return
		case <-time.After(pollInterval):
		}
	}
}

func (status *Status) goOffline() {
	status.Online, status.Address, status.Name, status.SignalDBm = false, "", "", 0
}

// runHotspot keeps the setup hotspot going until the device is on a home network, or the context ends.
func (setup *Setup) runHotspot(ctx context.Context) {
	nextRetry := time.Now().Add(retryInterval)
	for ctx.Err() == nil {
		if err := setup.manager.StartHotspot(ctx); err != nil {
			setup.log.Printf("the setup hotspot did not start: %v", err)
			setup.publish(func(status *Status) { status.Starting = false })
			if setup.awaitHome(ctx, hotspotPatience) {
				return
			}
			continue
		}

		switch setup.waitOnHotspot(ctx, nextRetry) {
		case homeReached:
			return
		case detailsArrived:
			if setup.joinSubmitted(ctx) {
				return
			}
			nextRetry = time.Now().Add(retryInterval)
		case retryDue:
			if setup.retrySavedNetworks(ctx) {
				return
			}
			nextRetry = time.Now().Add(retryInterval)
		case hotspotGone:
			setup.log.Print("the setup hotspot has gone; starting it again")
		case stopped:
		}
	}
}

type hotspotEvent int

const (
	stopped hotspotEvent = iota
	hotspotGone
	homeReached
	detailsArrived
	retryDue
)

// waitOnHotspot returns when something happens that ends the present run of the hotspot. From then on no
// details are accepted.
func (setup *Setup) waitOnHotspot(ctx context.Context, nextRetry time.Time) hotspotEvent {
	setup.startWaiting()
	lastUp := time.Now()

	for {
		select {
		case <-ctx.Done():
			setup.stopWaiting()
			return stopped
		case <-setup.resets:
			setup.forgetEverything(ctx)
		case <-time.After(pollInterval):
		}

		link := setup.manager.Link()
		if link.isHotspot() {
			lastUp = time.Now()
		}
		event := hotspotGone
		switch {
		case len(setup.details) > 0:
			return detailsArrived
		case link.isHome():
			event = homeReached
		case time.Since(lastUp) >= hotspotPatience:
		case !time.Now().Before(nextRetry) && !setup.phoneIsBusy():
			event = retryDue
		default:
			continue
		}
		// The details may have arrived since they were looked for, and then they come first
		if !setup.stopWaiting() {
			return detailsArrived
		}
		return event
	}
}

func (setup *Setup) startWaiting() {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	setup.waiting = true
	setup.publish(func(status *Status) { status.Setup, status.Starting = SetupNeeded, false })
}

// stopWaiting refuses details from now on, and returns false when some were accepted before.
func (setup *Setup) stopWaiting() bool {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	wasWaiting := setup.waiting
	setup.waiting = false
	return wasWaiting
}

func (setup *Setup) phoneIsBusy() bool {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	return !setup.phoneSeen.IsZero() && time.Since(setup.phoneSeen) < phonePatience
}

// joinSubmitted tries the details from the setup page and says whether they worked.
func (setup *Setup) joinSubmitted(ctx context.Context) bool {
	network := <-setup.details
	sleep(ctx, answerFirst)
	setup.stopHotspot(ctx)

	if err := setup.manager.Join(ctx, network); err != nil {
		if ctx.Err() == nil {
			setup.log.Printf("could not join %q: %v", network.SSID, err)
			setup.publish(func(status *Status) { status.DetailsWrong = true })
		}
		return false
	}
	setup.forgetting = false
	setup.awaitDashboard()
	// The panel goes from the one QR code straight to the other
	setup.awaitHome(ctx, addressPatience)
	return true
}

// retrySavedNetworks takes the hotspot down to see whether a saved network has come back, and says whether it
// has. It never removes one: the router may only be off.
func (setup *Setup) retrySavedNetworks(ctx context.Context) bool {
	if setup.forgetting {
		setup.forget(ctx)
		return false
	}
	saved, err := setup.manager.SavedNetworks(ctx)
	if err != nil {
		setup.log.Printf("could not look for a saved network: %v", err)
	}
	if len(saved) == 0 {
		return false
	}

	deadline := time.Now().Add(retryLength)
	retry, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	setup.stopHotspot(retry)
	for _, id := range saved {
		if err := setup.manager.JoinSaved(retry, id); err != nil {
			setup.log.Printf("the saved network is still out of reach: %v", err)
		}
		if setup.manager.Link().isHome() {
			return true
		}
	}
	return setup.awaitHome(ctx, time.Until(deadline))
}

func (setup *Setup) stopHotspot(ctx context.Context) {
	if err := setup.manager.StopHotspot(ctx); err != nil {
		setup.log.Printf("could not stop the setup hotspot: %v", err)
	}
}

// forgetEverything does what a reset asks for.
func (setup *Setup) forgetEverything(ctx context.Context) {
	sleep(ctx, answerFirst)
	setup.awaitDashboard()
	setup.forgetting = true
	for attempt := range forgetAttempts {
		if attempt > 0 {
			sleep(ctx, forgetPause)
		}
		if setup.forget(ctx) || ctx.Err() != nil {
			return
		}
	}
}

func (setup *Setup) forget(ctx context.Context) bool {
	if err := setup.manager.Forget(ctx); err != nil {
		setup.log.Printf("the home Wi-Fi is not forgotten yet: %v", err)
		return false
	}
	setup.forgetting = false
	return true
}

// awaitDashboard brings back the QR code of the device's own address, for whoever is setting it up now.
func (setup *Setup) awaitDashboard() {
	setup.dashboardOpened.Store(false)
	if err := os.Remove(setup.opened); err != nil && !errors.Is(err, fs.ErrNotExist) {
		setup.log.Printf("the QR code of the dashboard will be gone after a restart: %v", err)
	}
}

// publish replaces the status with a changed copy. Submit does so from another goroutine than Run.
func (setup *Setup) publish(change func(status *Status)) {
	for {
		previous := setup.status.Load()
		next := *previous
		change(&next)
		if setup.status.CompareAndSwap(previous, &next) {
			return
		}
	}
}

func sleep(ctx context.Context, duration time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(duration):
	}
}

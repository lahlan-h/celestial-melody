package wifi

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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
	// How long NetworkManager is left to bring back a network that has gone before the app asks for it. It does
	// so by itself, except after a router has refused the saved password: then it never tries again unasked.
	rejoinPatience = 10 * time.Minute

	// How often the saved network is asked for, once it has to be. The hotspot makes way for it for this long
	retryInterval = 5 * time.Minute
	retryLength   = 45 * time.Second
	// A phone that joined the hotspot or asked for something this recently is in the middle of setup and is not to
	// lose the hotspot
	phonePatience = 5 * time.Minute
	// A page that is left open asks for ever, and is not to keep the display off its own Wi-Fi for longer than this
	longestPostponement = 10 * time.Minute

	// How long each of the setup's QR codes stays before the next has its turn
	codeLength = 20 * time.Second
	// How long the hotspot's password in letters stays: typing its sixteen takes longer than scanning
	lettersLength = 45 * time.Second
	// How often a display that has been set up before shows them between the usual pictures. The hotspot makes way
	// for a retry sooner than that, and they begin again with it, so in practice each hotspot shows them once
	codeInterval = 6 * time.Minute
	// How long after power on the codes light a display that has been set up before and is off. Later they would
	// light a bedroom every few minutes all night because the router is off
	offDisplayPatience = 30 * time.Minute
	// How long after power on a phone that has only joined the hotspot counts as somebody in the middle of setup, on a
	// display that has been set up before. It may have been scanned in at the last moment. After that only the setup
	// page in use counts, for a phone that remembers the hotspot joins it by itself every time it comes back
	joinedPhonePatience = offDisplayPatience + phonePatience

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
	// Notice is what the panel shows instead of the usual pictures. It can hold the hotspot's password, so it is for
	// the panel alone.
	Notice Notice
	// Online is true while the device is on the home Wi-Fi. Address and SignalDBm are only set then, the
	// signal being 0 when it is not known, and Name follows a moment later.
	Online    bool
	Address   string
	Name      string
	SignalDBm int
}

// What the panel says while there is no code to scan, a line of it to a line
const (
	joiningMessage   = "JOINING\nYOUR WI-FI"
	notJoinedMessage = "COULD NOT JOIN\nYOUR WI-FI"
)

// Notice is a picture for somebody who is setting the display up: a QR code, the way in without one, or a message. The
// zero Notice is none.
type Notice struct {
	// QRText is what the QR code says: a page's address, or what a phone needs to join the hotspot.
	QRText string
	// Password is the hotspot's, to be written out in letters, HotspotName the network it is for, and PageAddress where
	// the setup page is then found. They are set when it is the letters' turn, and QRText is not.
	Password, HotspotName, PageAddress string
	// Message is a few words, set while the details are tried: the hotspot's codes lead nowhere then, and the display's
	// own address is not known yet.
	Message string
	// LightsOffDisplay is whether it is shown although the display is off, by hand or by the schedule.
	LightsOffDisplay bool
}

// state is the status and what the notice depends on besides.
type state struct {
	Status
	// isResetting is true from the moment a reset is asked for until setup begins again.
	isResetting bool
	// wasSetUp is true on a display that had a home when the app started, though that may be out of reach. One that is
	// set up for the first time, or after a reset, has it false until the next start.
	wasSetUp bool

	// password is that of the hotspot, "" while that is off.
	password string
	// codesSince is when the codes began their turns, and phones how many have joined the hotspot since.
	codesSince time.Time
	phones     int
	// phoneAt is when a phone last joined the hotspot or used the setup page.
	phoneAt time.Time
	// pageAt is when a phone last used the setup page.
	pageAt time.Time
}

// isPageInUse reports whether somebody is in the middle of setup for certain.
func (current *state) isPageInUse() bool { return isRecent(current.pageAt) }

func isRecent(phoneAt time.Time) bool {
	return !phoneAt.IsZero() && time.Since(phoneAt) < phonePatience
}

// submission is what the setup page sends.
type submission struct {
	network Credentials
	// joined is called once the network has been joined.
	joined func()
}

// Setup gets the device onto the home Wi-Fi and keeps track of it.
type Setup struct {
	manager   NetworkManager
	port      int
	directory string
	opened    string // the path of openedFile
	poweredOn time.Time
	log       *log.Logger

	state atomic.Pointer[state]
	// dashboardOpened stands for openedFile, so that telling the display again costs nothing.
	dashboardOpened atomic.Bool

	resets chan struct{}
	// details holds at most one submission, because accepting one ends the waiting for more.
	details chan submission

	// mutex guards waiting.
	mutex   sync.Mutex
	waiting bool

	// The rest belongs to the goroutine of Run.

	// forgetting is true while a reset has not managed to forget every network.
	forgetting bool
}

// New returns the setup of a device whose pages are served on the port. The directory keeps the hotspot's
// password and whether the dashboard has ever been opened. poweredOn is when the device, and not only the app, was
// started, with a monotonic reading because the clock is set later. Nothing happens before Run.
func New(manager NetworkManager, port int, dataDirectory string, poweredOn time.Time, logger *log.Logger) *Setup {
	setup := &Setup{
		manager:   manager,
		port:      port,
		directory: dataDirectory,
		opened:    filepath.Join(dataDirectory, openedFile),
		poweredOn: poweredOn,
		log:       logger,
		resets:    make(chan struct{}, 1),
		details:   make(chan submission, 1),
	}
	_, err := os.Stat(setup.opened)
	setup.dashboardOpened.Store(err == nil)
	setup.state.Store(&state{Status: Status{Setup: SetupDone, Starting: true}})
	return setup
}

// Status returns the current state. It never blocks, so the render loop may call it.
func (setup *Setup) Status() Status {
	current := *setup.state.Load()
	current.Notice = setup.notice(&current)
	return current.Status
}

// isAttended reports whether somebody is in the middle of setup, as far as can be told.
func (setup *Setup) isAttended(current *state) bool {
	joiningCounts := !current.wasSetUp || time.Since(setup.poweredOn) < joinedPhonePatience
	return current.isPageInUse() || joiningCounts && isRecent(current.phoneAt)
}

// IsUnderWay reports whether the display is being set up, or is about to be after a reset.
func (setup *Setup) IsUnderWay() bool {
	current := setup.state.Load()
	return current.Setup != SetupDone || current.isResetting
}

// notice returns what the panel shows now for somebody who is setting the display up.
func (setup *Setup) notice(current *state) Notice {
	var shown Notice
	began := time.Now()
	switch {
	case current.Setup == SetupNeeded && current.password != "":
		shown, began = setup.hotspotNotice(current)
	case current.Setup == SetupJoining && current.DetailsWrong:
		// The hotspot is on its way back
		shown.Message = notJoinedMessage
	case current.Setup == SetupJoining:
		shown.Message = joiningMessage
	case current.Setup == SetupDone && current.Online && !setup.dashboardOpened.Load():
		shown.QRText = setup.url(current.Address)
	}
	if shown == (Notice{}) {
		return shown
	}
	// Whoever is in the middle of setup keeps the codes, and a round of them that has begun is shown to its end
	shown.LightsOffDisplay = !current.wasSetUp || setup.isAttended(current) ||
		began.Sub(setup.poweredOn) < offDisplayPatience
	return shown
}

// hotspotNotice returns the notice whose turn it is while the hotspot is on, and when this round of them began. First
// come the two ways to join the hotspot: its code, and its password in letters, for a phone that cannot join from a
// code. As soon as a phone has joined, the setup page's code takes turns with them, for the next phone may have yet to
// join. A display that has been set up before shows its usual pictures too, unless somebody is at it.
func (setup *Setup) hotspotNotice(current *state) (shown Notice, began time.Time) {
	page, name := setup.url(HotspotAddress.String()), setup.manager.HotspotName()
	type turn struct {
		notice Notice
		length time.Duration
	}
	turns := []turn{
		{Notice{QRText: joinCode(name, current.password)}, codeLength},
		{Notice{
			Password: current.password, HotspotName: name, PageAddress: strings.TrimPrefix(page, "http://"),
		}, lettersLength},
	}
	isAttended := setup.isAttended(current)
	if current.phones > 0 || isAttended {
		turns = slices.Insert(turns, 0, turn{Notice{QRText: page}, codeLength})
	}
	var round time.Duration
	for _, turn := range turns {
		round += turn.length
	}
	interval := round
	if current.wasSetUp && !isAttended {
		interval = codeInterval
	}

	elapsed := time.Since(current.codesSince) % interval
	began = time.Now().Add(-elapsed)
	for _, turn := range turns {
		if elapsed < turn.length {
			return turn.notice, began
		}
		elapsed -= turn.length
	}
	return Notice{}, began
}

func (setup *Setup) url(host string) string {
	if setup.port != 80 {
		host = net.JoinHostPort(host, strconv.Itoa(setup.port))
	}
	return "http://" + host
}

// Submit takes the home Wi-Fi's details from the setup page, and calls joined once they have worked, before the
// status says so. The hotspot stays up for another second, for the answer to reach the phone. The error is
// ErrNotWaiting, or a sentence for the owner about the details.
func (setup *Setup) Submit(network Credentials, joined func()) error {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	if !setup.waiting {
		return ErrNotWaiting
	}
	if err := setup.manager.Check(network); err != nil {
		return err
	}
	setup.waiting = false
	setup.publish(func(next *state) {
		next.Setup = SetupJoining
		next.DetailsWrong = false
	})
	setup.details <- submission{network, joined}
	return nil
}

// PhoneSeen says that a phone has asked for something. During setup that keeps the hotspot up for a while.
func (setup *Setup) PhoneSeen() {
	if setup.state.Load().Setup == SetupDone {
		return
	}
	setup.publish(func(next *state) {
		next.phoneAt = time.Now()
		next.pageAt = next.phoneAt
	})
}

// DashboardOpened says that a phone has opened the dashboard over the home Wi-Fi, which is what the QR code of
// the device's own address was for. Only the first call after a setup writes anything.
func (setup *Setup) DashboardOpened() {
	current := setup.state.Load()
	if current.Setup != SetupDone || !current.Online || setup.dashboardOpened.Swap(true) {
		return
	}
	if err := atomicfile.Write(setup.opened, nil, 0o644); err != nil {
		setup.log.Printf("the QR code of the dashboard will be back after a restart: %v", err)
	}
}

// Reset forgets the home Wi-Fi and starts setup again, a second from now so that the answer to the request
// still reaches the phone.
func (setup *Setup) Reset() {
	setup.publish(func(next *state) { next.isResetting = true })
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
	// The app was restarted in the middle of setup, and a hotspot that is on keeps the saved network off
	wasOnHotspot := setup.manager.Link().isHotspot()
	if wasOnHotspot {
		setup.publish(func(next *state) { next.Setup = SetupNeeded })
	}
	setup.awaitNetworkManager(ctx)
	if setup.manager.Link().isHome() {
		setup.publish(func(next *state) { next.wasSetUp = true })
		return true
	}

	saved, err := setup.manager.SavedNetworks(ctx)
	if err != nil {
		// Whoever has a saved network must not be asked for it again because a program failed
		setup.log.Printf("assuming that a network is saved: %v", err)
	}
	wasSetUp := err != nil || len(saved) > 0
	setup.publish(func(next *state) { next.wasSetUp = wasSetUp })
	if wasOnHotspot || !wasSetUp {
		return false
	}
	setup.publish(func(next *state) { next.Starting = false })
	return setup.awaitHome(ctx, savedNetworkPatience)
}

func (setup *Setup) awaitNetworkManager(ctx context.Context) {
	patience := time.Now().Add(networkManagerPatience)
	for ctx.Err() == nil && !setup.manager.Link().isHome() && !setup.manager.IsRunning(ctx) {
		if setup.state.Load().Starting && time.Now().After(patience) {
			setup.log.Print("NetworkManager does not answer; the display goes on without a network")
			setup.publish(func(next *state) { next.Starting = false })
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

// watchHomeNetwork reports on the home Wi-Fi until a reset, and asks for it when it has been away for long.
func (setup *Setup) watchHomeNetwork(ctx context.Context) {
	defer setup.publish(func(next *state) { next.goOffline() })
	setup.publish(func(next *state) { next.isResetting, next.password = false, "" })

	var nextNameLookup time.Time
	nextRejoin := time.Now().Add(rejoinPatience)
	for {
		link := setup.manager.Link()
		if link.isHome() {
			nextRejoin = time.Now().Add(rejoinPatience)
		} else {
			nextNameLookup = time.Time{}
		}
		setup.publish(func(next *state) {
			next.Setup, next.Starting, next.DetailsWrong = SetupDone, false, false
			if !link.isHome() {
				next.goOffline()
				return
			}
			next.Online, next.Address, next.SignalDBm = true, link.Address.String(), link.SignalDBm
		})

		if !time.Now().Before(nextRejoin) {
			setup.joinSaved(ctx, setup.savedNetworks(ctx))
			nextRejoin = time.Now().Add(retryInterval)
		}

		if link.isHome() && setup.state.Load().Name == "" && !time.Now().Before(nextNameLookup) {
			nextNameLookup = time.Now().Add(namePause)
			if name, err := setup.manager.NetworkName(ctx); err != nil {
				setup.log.Printf("the name of the Wi-Fi is not known: %v", err)
			} else {
				setup.publish(func(next *state) { next.Name = name })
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
	password := loadHotspotPassword(setup.directory, setup.log)
	nextRetry := time.Now().Add(retryInterval)
	isOn := false
	for ctx.Err() == nil {
		if !isOn {
			if err := setup.manager.StartHotspot(ctx, password); err != nil {
				setup.log.Printf("the setup hotspot did not start: %v", err)
				setup.publish(func(next *state) { next.Starting, next.password = false, "" })
				if setup.awaitHome(ctx, hotspotPatience) {
					return
				}
				continue
			}
			setup.publish(func(next *state) { next.password, next.codesSince, next.phones = password, time.Now(), 0 })
		}

		isOn = false
		switch setup.waitOnHotspot(ctx, nextRetry) {
		case homeReached:
			return
		case detailsArrived:
			if setup.joinSubmitted(ctx) {
				return
			}
			nextRetry = time.Now().Add(retryInterval)
		case retryDue:
			if saved := setup.networksToRetry(ctx); len(saved) == 0 {
				// Starting it afresh would throw off the phones that are on it
				isOn = true
			} else if setup.retrySavedNetworks(ctx, saved) {
				return
			}
			nextRetry = time.Now().Add(retryInterval)
		case resetAsked:
			// The hotspot starts afresh too, with another password
			setup.publish(func(next *state) { next.password = "" })
			setup.forgetEverything(ctx)
			password = loadHotspotPassword(setup.directory, setup.log)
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
	resetAsked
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
			if !setup.stopWaiting() {
				// Details that were accepted before the reset are forgotten like the rest
				<-setup.details
			}
			return resetAsked
		case <-time.After(pollInterval):
		}

		link := setup.manager.Link()
		if link.isHotspot() {
			lastUp = time.Now()
			setup.countPhones()
		}
		event := hotspotGone
		switch {
		case len(setup.details) > 0:
			return detailsArrived
		case link.isHome():
			event = homeReached
		case time.Since(lastUp) >= hotspotPatience:
		case setup.isRetryDue(nextRetry):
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
	setup.publish(func(next *state) { next.Setup, next.Starting, next.isResetting = SetupNeeded, false, false })
}

// stopWaiting refuses details from now on, and returns false when some were accepted before.
func (setup *Setup) stopWaiting() bool {
	setup.mutex.Lock()
	defer setup.mutex.Unlock()
	wasWaiting := setup.waiting
	setup.waiting = false
	return wasWaiting
}

// countPhones notices a phone that joins the hotspot, for which the setup page's address is shown at once.
func (setup *Setup) countPhones() {
	phones := setup.manager.PhonesOnHotspot()
	setup.publish(func(next *state) {
		if phones > next.phones {
			next.phoneAt, next.codesSince = time.Now(), time.Now()
		}
		next.phones = phones
	})
}

func (setup *Setup) isRetryDue(nextRetry time.Time) bool {
	late := time.Since(nextRetry)
	return late >= longestPostponement || late >= 0 && !setup.isAttended(setup.state.Load())
}

// joinSubmitted tries the details from the setup page and says whether they worked.
func (setup *Setup) joinSubmitted(ctx context.Context) bool {
	submitted := <-setup.details
	sleep(ctx, answerFirst)
	setup.stopHotspot(ctx)

	if err := setup.manager.Join(ctx, submitted.network); err != nil {
		if ctx.Err() == nil {
			setup.log.Printf("could not join %q: %v", submitted.network.SSID, err)
			setup.publish(func(next *state) { next.DetailsWrong = true })
		}
		return false
	}
	setup.forgetting = false
	submitted.joined()
	setup.awaitDashboard()
	setup.awaitHome(ctx, addressPatience)
	return true
}

// networksToRetry returns the saved networks, except those that a reset has yet to forget, which it tries again.
func (setup *Setup) networksToRetry(ctx context.Context) []string {
	if setup.forgetting {
		setup.forget(ctx)
		return nil
	}
	return setup.savedNetworks(ctx)
}

// retrySavedNetworks takes the hotspot down to see whether a saved network has come back, and says whether it
// has. It never removes one: the router may only be off.
func (setup *Setup) retrySavedNetworks(ctx context.Context, saved []string) bool {
	deadline := time.Now().Add(retryLength)
	retry, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	setup.publish(func(next *state) { next.password = "" })
	setup.stopHotspot(retry)
	return setup.joinSaved(retry, saved) || setup.awaitHome(ctx, time.Until(deadline))
}

func (setup *Setup) savedNetworks(ctx context.Context) []string {
	saved, err := setup.manager.SavedNetworks(ctx)
	if err != nil {
		setup.log.Printf("could not look for a saved network: %v", err)
	}
	return saved
}

// joinSaved asks for the saved networks in turn and says whether the device is on one of them.
func (setup *Setup) joinSaved(ctx context.Context, saved []string) bool {
	for _, id := range saved {
		if err := setup.manager.JoinSaved(ctx, id); err != nil {
			setup.log.Printf("the saved network is still out of reach: %v", err)
		}
		if setup.manager.Link().isHome() {
			return true
		}
	}
	return false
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
	setup.publish(func(next *state) { next.wasSetUp, next.phoneAt, next.pageAt = false, time.Time{}, time.Time{} })
	forgetHotspotPassword(setup.directory, setup.log)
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

// publish replaces the state with a changed copy. Other goroutines than Run's do so too.
func (setup *Setup) publish(change func(next *state)) {
	for {
		previous := setup.state.Load()
		next := *previous
		change(&next)
		if setup.state.CompareAndSwap(previous, &next) {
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

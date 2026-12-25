package app

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/pin"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	sessionCookie = "celestial_session"
	// Without an age the cookie would go when the phone closes its browser. Browsers keep none longer.
	sessionLength = 400 * 24 * time.Hour

	cannotSetUp = "The display can't save anything to its memory card. Unplug it, wait ten seconds, plug it in again " +
		"and then set it up."
)

type session struct {
	Version string     `json:"version"`
	Dev     bool       `json:"dev"`
	Setup   wifi.State `json:"setup"`
	Locked  bool       `json:"locked"`
	PINSet  bool       `json:"pin_set"`
}

// serveSession tells a page what to show first. Every page asks for it, so this is also how the display
// notices that somebody has arrived. The updater asks from the device itself on behalf of a phone, so "locked" is
// about the session alone and never about where the request comes from.
func (a *App) serveSession(response http.ResponseWriter, request *http.Request) {
	// In the preview the computer it runs on is also the phone
	if a.config.Dev || !isFromThisDevice(request) {
		a.setup.PhoneSeen()
		a.setup.DashboardOpened()
	}
	// A phone in use is given its session anew, or it would be asked for the PIN once the cookie's time is over
	if session := sessionOfRequest(request); session != "" && a.guard.IsSet() && a.guard.IsUnlocked(session) {
		setSession(response, session)
	}
	writeJSON(response, http.StatusOK, session{
		Version: a.version(), Dev: a.config.Dev, Setup: a.setup.Status().Setup,
		Locked: a.isLocked(sessionOfRequest(request)), PINSet: a.guard.IsSet(),
	})
}

func (a *App) setUpWiFi(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		SSID     string `json:"ssid"`
		Password string `json:"password"`
		PIN      string `json:"pin"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	a.setup.PhoneSeen()

	if err := pin.Check(wanted.PIN); err != nil {
		a.refusePIN(response, err)
		return
	}
	// Once the display has left the hotspot, nobody would hear that the PIN could not be saved
	if err := settings.ProbeWritable(a.config.DataDirectory); err != nil {
		a.config.Log.Printf("setup was refused, as the PIN could not be saved: %v", err)
		writeError(response, http.StatusInsufficientStorage, cannotSetUp)
		return
	}
	// The PIN counts only once the network has been joined: until then the last one, if there is one, stays. The
	// phone gets no session, which would be of no use to it: it finds the display at another address afterwards.
	details := wifi.Credentials{SSID: wanted.SSID, Password: wanted.Password}
	savePIN := func() {
		if err := a.guard.Set(wanted.PIN); err != nil {
			a.config.Log.Printf("the display is on its new Wi-Fi without the PIN chosen for it: %v", err)
			a.noteUnsaved(err)
		}
	}
	if err := a.setup.Submit(details, savePIN); err != nil {
		refuseWiFi(response, err)
		return
	}
	writeJSON(response, http.StatusAccepted, nothing{})
}

func refuseWiFi(response http.ResponseWriter, err error) {
	if errors.Is(err, wifi.ErrNotWaiting) {
		writeError(response, http.StatusConflict, "The display isn't waiting for Wi-Fi details.")
		return
	}
	writeError(response, http.StatusBadRequest, err.Error())
}

func (a *App) unlock(response http.ResponseWriter, request *http.Request) {
	var entered struct {
		PIN string `json:"pin"`
	}
	if !readJSON(response, request, &entered) {
		return
	}
	session, err := a.guard.Unlock(addressOf(request), entered.PIN)
	switch {
	case errors.Is(err, pin.ErrNotSet):
		// Everything is open, so there is nothing to refuse and no session to give
	case err != nil:
		a.refusePIN(response, err)
		return
	default:
		setSession(response, session)
	}
	writeJSON(response, http.StatusOK, nothing{})
}

func (a *App) changePIN(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		Current string `json:"current"`
		New     string `json:"new"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	session, err := a.guard.Change(addressOf(request), wanted.Current, wanted.New)
	if err != nil {
		a.refusePIN(response, err)
		return
	}
	// A new PIN ends every session, and this phone has just proved that it knows it
	setSession(response, session)
	writeJSON(response, http.StatusOK, nothing{})
}

func (a *App) removePIN(response http.ResponseWriter, request *http.Request) {
	var entered struct {
		Current string `json:"current"`
	}
	if !readJSON(response, request, &entered) {
		return
	}
	// Without a PIN the dashboard is already as open as was asked for
	if err := a.guard.Remove(addressOf(request), entered.Current); err != nil && !errors.Is(err, pin.ErrNotSet) {
		a.refusePIN(response, err)
		return
	}
	writeJSON(response, http.StatusOK, nothing{})
}

func (a *App) refusePIN(response http.ResponseWriter, err error) {
	var lockedOut *pin.LockedOutError
	switch {
	case errors.As(err, &lockedOut):
		writeJSON(response, http.StatusTooManyRequests, struct {
			Error             string `json:"error"`
			RetryAfterSeconds int    `json:"retry_after_seconds"`
		}{"Too many wrong PINs. Wait " + inWords(lockedOut.RetryAfter) + ", then try again.", lockedOut.RetryAfterSeconds()})
	case errors.Is(err, pin.ErrWrongPIN):
		writeError(response, http.StatusUnauthorized, "That PIN isn't right. Try again.")
	case errors.Is(err, pin.ErrNotFourDigits):
		writeError(response, http.StatusBadRequest, "The PIN must be 4 digits.")
	case errors.Is(err, pin.ErrAlreadySet):
		writeError(response, http.StatusConflict, "Another phone has just changed the PIN. Try again.")
	default:
		a.refuseUnsaved(response, err)
	}
}

// inWords gives a wait in whole minutes, rounded up.
func inWords(wait time.Duration) string {
	if minutes := int((wait + time.Minute - 1) / time.Minute); minutes > 1 {
		return fmt.Sprintf("%d minutes", minutes)
	}
	return "a minute"
}

func setSession(response http.ResponseWriter, session string) {
	http.SetCookie(response, &http.Cookie{
		Name: sessionCookie, Value: session, Path: "/", MaxAge: int(sessionLength.Seconds()),
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// resetDevice forgets what is personal: the dates first, while the PIN still guards them, and the Wi-Fi last,
// because the answer needs it. A test pattern or a piece that is playing makes way for the setup's code.
func (a *App) resetDevice(response http.ResponseWriter, _ *http.Request) {
	forgotten := []byte(`{"special_days":{"birthday":null,"anniversary":null},"test_pattern":""}`)
	if !a.patchSettings(response, forgotten, false) {
		return
	}
	if err := a.spotify.Unlink(); err != nil {
		a.noteUnsaved(err)
		writeError(response, http.StatusInsufficientStorage, err.Error())
		return
	}
	if err := a.guard.Forget(); err != nil {
		a.refuseUnsaved(response, err)
		return
	}
	a.director.StopSpecial()
	a.director.PreviewForecast(nil)
	a.setup.Reset()
	writeJSON(response, http.StatusAccepted, nothing{})
}

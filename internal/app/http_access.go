package app

import (
	"errors"
	"net/http"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/pin"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	sessionCookie = "celestial_session"
	// Without an age the cookie would go when the phone closes its browser. Browsers keep none longer.
	sessionLength = 400 * 24 * time.Hour
)

type session struct {
	Version string     `json:"version"`
	Dev     bool       `json:"dev"`
	Setup   wifi.State `json:"setup"`
	Locked  bool       `json:"locked"`
	PINSet  bool       `json:"pin_set"`
}

// serveSession tells a page what to show first. Every page asks for it, so this is also how the display
// notices that somebody has arrived.
func (a *App) serveSession(response http.ResponseWriter, request *http.Request) {
	// In the preview the computer it runs on is also the phone
	if a.config.Dev || !isFromThisDevice(request) {
		a.setup.PhoneSeen()
		a.setup.DashboardOpened()
	}
	writeJSON(response, http.StatusOK, session{
		Version: a.version(), Dev: a.config.Dev, Setup: a.setup.Status().Setup,
		Locked: a.isLockedFor(request), PINSet: a.guard.IsSet(),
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

	// Checked first, so that a PIN is not replaced by a request that comes to nothing
	details := wifi.Credentials{SSID: wanted.SSID, Password: wanted.Password}
	if err := a.setup.Check(details); err != nil {
		refuseWiFi(response, err)
		return
	}
	session, err := a.guard.Set(wanted.PIN)
	if err != nil {
		a.refusePIN(response, err)
		return
	}
	if err := a.setup.Submit(details); err != nil {
		refuseWiFi(response, err)
		return
	}
	setSession(response, session)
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
	session, err := a.guard.Unlock(entered.PIN)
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
	session, err := a.guard.Change(wanted.Current, wanted.New)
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
	if err := a.guard.Remove(entered.Current); err != nil && !errors.Is(err, pin.ErrNotSet) {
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
		}{"Too many wrong PINs. Wait a minute, then try again.", lockedOut.RetryAfterSeconds()})
	case errors.Is(err, pin.ErrWrongPIN):
		writeError(response, http.StatusUnauthorized, "That PIN isn't right. Try again.")
	case errors.Is(err, pin.ErrNotFourDigits):
		writeError(response, http.StatusBadRequest, "The PIN must be 4 digits.")
	case errors.Is(err, pin.ErrAlreadySet):
		writeError(response, http.StatusConflict, "Another phone has just changed the PIN. Try again.")
	default:
		a.config.Log.Print(err)
		writeError(response, http.StatusInsufficientStorage, cannotSave)
	}
}

func setSession(response http.ResponseWriter, session string) {
	http.SetCookie(response, &http.Cookie{
		Name: sessionCookie, Value: session, Path: "/", MaxAge: int(sessionLength.Seconds()),
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

// resetDevice forgets the logins first and the Wi-Fi last, because the answer needs the Wi-Fi.
func (a *App) resetDevice(response http.ResponseWriter, _ *http.Request) {
	if err := a.spotify.Unlink(); err != nil {
		writeError(response, http.StatusInsufficientStorage, err.Error())
		return
	}
	if err := a.guard.Forget(); err != nil {
		a.config.Log.Print(err)
		writeError(response, http.StatusInsufficientStorage, cannotSave)
		return
	}
	a.setup.Reset()
	writeJSON(response, http.StatusAccepted, nothing{})
}

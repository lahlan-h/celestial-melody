package updater

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/httpguard"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

//go:embed recovery.html
var recoveryPage []byte

// The page loads nothing from anywhere and talks only to this updater.
const recoveryPagePolicy = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// Handler serves the status, the four actions and the recovery page.
func (u *Updater) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/status", func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusOK, u.Status())
	})
	changing := func(pattern string, next http.Handler) {
		mux.Handle(pattern, httpguard.StateChanging(u.behindPIN(next)))
	}
	changing("POST /v1/check", http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusAccepted, u.RequestCheck())
	}))
	changing("POST /v1/install", http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		writeJSON(response, http.StatusAccepted, u.RequestInstall())
	}))
	changing("POST /v1/revert", u.action(u.Revert))
	changing("POST /v1/erase-data", u.action(u.EraseData))
	mux.HandleFunc("GET /{$}", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		response.Header().Set("Content-Security-Policy", recoveryPagePolicy)
		response.Header().Set("Cache-Control", "no-store")
		response.Write(recoveryPage)
	})
	return mux
}

// Serve starts the updater and answers HTTP on the listener until the context ends.
func (u *Updater) Serve(ctx context.Context, listener net.Listener) error {
	if err := u.Start(ctx); err != nil {
		listener.Close()
		return err
	}

	server := &http.Server{
		Handler:           u.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		// The context that just ended cannot bound the shutdown it started
		grace, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		server.Shutdown(grace)
	}()

	err := server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		<-stopped
		return nil
	}
	return err
}

// sessionCookie is the cookie by which the app knows a phone that has entered the PIN. Browsers send the
// cookies of a host to all of its ports, so it comes to this one too.
const sessionCookie = "celestial_session"

// A session is a hundred characters. The app refuses a request with too long a cookie in it, which must not pass
// for an app that is broken.
const maxSessionLength = 256

const needsPIN = "This needs the PIN. Open the dashboard, enter the PIN there, then come back to this page " +
	"and press the button again."

// behindPIN lets a phone change something only when the app would.
func (u *Updater) behindPIN(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if u.isLockedFor(request) {
			writeJSON(response, http.StatusUnauthorized, map[string]string{"error": needsPIN})
			return
		}
		next.ServeHTTP(response, request)
	})
}

// isLockedFor asks the app, which has the PIN. An app that does not answer leaves everything open: this is
// then the only way to mend the device. So nothing about the phone's request may keep the app from answering.
func (u *Updater) isLockedFor(request *http.Request) bool {
	if isFromThisDevice(request) {
		// The app itself, which has asked for the PIN before it passes a request on
		return false
	}
	if isOverHotspot(request) {
		// Whoever has joined the hotspot has scanned the code on the display, and the dashboard asks for no PIN there
		return false
	}
	cookie, _ := request.Cookie(sessionCookie)
	if cookie != nil && len(cookie.Value) > maxSessionLength {
		cookie = nil
	}
	// Bound to the updater, not to the request: a phone that hangs up would otherwise end the question, and with it
	// the lock
	code, body, err := u.getFromApp(u.base, "/api/session", cookie)
	if err != nil || code != http.StatusOK {
		return false
	}
	var session struct {
		Locked bool `json:"locked"`
		PINSet bool `json:"pin_set"`
	}
	if err := json.Unmarshal(body, &session); err != nil {
		return false
	}
	return session.PINSet && (cookie == nil || session.Locked)
}

func isFromThisDevice(request *http.Request) bool {
	address, err := netip.ParseAddrPort(request.RemoteAddr)
	return err == nil && address.Addr().Unmap().IsLoopback()
}

// isOverHotspot reports whether a request came to the address that the device has only on its own setup hotspot.
func isOverHotspot(request *http.Request) bool {
	local, isKnown := request.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr)
	return isKnown && local.AddrPort().Addr().Unmap() == wifi.HotspotAddress
}

// refusal is an action that was not carried out, with the reason to show.
type refusal struct{ reason string }

func (r refusal) Error() string { return r.reason }

// action serves a request that is carried out, or refused, before it is answered.
func (u *Updater) action(act func(ctx context.Context) error) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		// Bound to the updater, not to the request: a phone that walks away must not stop the
		// selector half-way through a verb
		err := act(u.base)
		var refused refusal
		switch {
		case errors.As(err, &refused):
			writeJSON(response, http.StatusConflict, map[string]string{"error": refused.reason})
		case err != nil:
			writeJSON(response, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		default:
			writeJSON(response, http.StatusAccepted, u.Status())
		}
	})
}

// Revert goes back to the previous release, or to the factory release when there is none, by the selector's verb of that name.
func (u *Updater) Revert(ctx context.Context) error {
	if !u.begin(PhaseSwitching) {
		return refusal{"the updater is busy; try again when it is idle"}
	}
	status, err := u.refreshSelector(ctx)
	switch {
	case err != nil:
		u.end()
		return fmt.Errorf("the selector did not answer: %w", err)
	case status.Pending != "":
		u.end()
		return refusal{"a new version is still being confirmed"}
	case status.Running != nil && status.Running.Slot == "factory":
		u.end()
		return refusal{"the device already runs the version it was made with; there is nothing to go back to"}
	}

	if err := u.config.Selector.Revert(ctx); err != nil {
		u.end()
		return refusal{"the selector did not go back: " + err.Error()}
	}
	go func() {
		defer u.end()
		u.awaitRestart(ctx)
	}()
	return nil
}

// EraseData recreates the data filesystem. It is the way out when that filesystem could not be repaired at
// boot, and it is refused whenever there is something left to lose.
func (u *Updater) EraseData(ctx context.Context) error {
	status, err := u.refreshSelector(ctx)
	if err != nil {
		return fmt.Errorf("the selector did not answer: %w", err)
	}
	if status.DataUsable {
		return refusal{"the storage is usable; nothing was erased"}
	}
	if u.Status().DataMounted {
		return refusal{"Nothing was erased. Unplug the display, wait ten seconds and plug it in again: " +
			"it repairs the storage as it starts, and your photos and settings are kept."}
	}
	if err := u.config.EraseData(ctx); err != nil {
		return fmt.Errorf("could not start erasing the storage: %w", err)
	}
	return nil
}

func writeJSON(response http.ResponseWriter, status int, body any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(status)
	json.NewEncoder(response).Encode(body)
}

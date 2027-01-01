package app

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/netip"

	"github.com/lahlan-h/celestial-melody/internal/books"
	"github.com/lahlan-h/celestial-melody/internal/httpguard"
	"github.com/lahlan-h/celestial-melody/internal/weather"
	"github.com/lahlan-h/celestial-melody/internal/webui"
)

//go:embed console.html
var consolePage []byte

// The page loads nothing from anywhere and talks only to this app.
const consolePagePolicy = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

const (
	// maxRequestBody bounds every request but a photo. The largest is the order of a full album, 10 KB.
	maxRequestBody = 32 << 10

	cannotSave = "The display couldn't save this to its storage."
)

// Handler serves the app's routes. Everything under /api is behind the PIN unless it is registered as open.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	locked := func(pattern string, handler http.HandlerFunc) { mux.Handle(pattern, a.behindPIN(handler)) }
	changing := func(pattern string, handler http.HandlerFunc) {
		mux.Handle(pattern, a.behindPIN(httpguard.StateChanging(handler)))
	}
	openChanging := func(pattern string, handler http.HandlerFunc) {
		mux.Handle(pattern, httpguard.StateChanging(handler))
	}
	// A search sends the display to the internet for whoever asks: only the dashboard may, so many at a time
	searching := func(pattern string, places chan struct{}, busy string, handler http.HandlerFunc) {
		mux.Handle(pattern, a.behindPIN(httpguard.Asking(inTurn(places, busy, handler))))
	}

	mux.Handle("/", webui.Handler())
	mux.HandleFunc("GET /console", serveConsole)
	mux.HandleFunc("GET /healthz", a.serveHealth)

	mux.HandleFunc("GET /api/session", a.serveSession)
	openChanging("POST /api/setup/wifi", a.setUpWiFi)
	openChanging("POST /api/unlock", a.unlock)
	changing("PUT /api/pin", a.saving(a.changePIN))
	changing("DELETE /api/pin", a.removePIN)
	changing("POST /api/device/reset", a.resetDevice)

	locked("GET /api/status", a.serveStatus)
	locked("GET /api/release-notes", a.serveReleaseNotes)
	locked("GET /api/preview", a.servePreview)
	changing("POST /api/display", a.saving(a.changeDisplay))
	changing("POST /api/display/slideshow", a.controlSlideshow)
	changing("POST /api/display/special", a.playSpecial)
	changing("DELETE /api/display/special", a.stopSpecial)
	changing("PUT /api/display/forecast-preview", a.previewForecast)
	changing("DELETE /api/display/forecast-preview", a.endForecastPreview)
	locked("GET /api/special-days", a.serveSpecialDays)
	locked("GET /api/settings", a.serveSettings)
	changing("PATCH /api/settings", a.saving(a.changeSettings))

	locked("GET /api/albums", a.serveAlbums)
	changing("POST /api/albums", a.saving(a.createAlbum))
	locked("GET /api/albums/{album}", a.serveAlbum)
	changing("PATCH /api/albums/{album}", a.saving(a.changeAlbum))
	changing("DELETE /api/albums/{album}", a.deleteAlbum)
	mux.Handle("POST /api/albums/{album}/photos",
		a.behindPIN(httpguard.Upload(inTurn(a.uploads, busySentence, a.addPhoto))))
	changing("DELETE /api/albums/{album}/photos/{photo}", a.removePhoto)
	changing("PUT /api/albums/{album}/order", a.saving(a.reorderAlbum))
	locked("GET /api/photos/{photo}/image", a.servePhoto(a.library.OpenImage))
	locked("GET /api/photos/{photo}/thumb", a.servePhoto(a.library.OpenThumbnail))

	locked("GET /api/books", inTurn(a.bookLists, busyWithBooks, a.serveBooks))
	changing("POST /api/books", a.saving(a.addBook))
	changing("PATCH /api/books/{book}", a.saving(a.changeBook))
	changing("DELETE /api/books/{book}", a.removeBook)
	changing("PUT /api/books/target", a.saving(a.setReadingTarget))
	searching("GET /api/books/search", a.bookSearches, books.SearchIsBusy, a.searchBooks)
	locked("GET /api/books/years/{year}", inTurn(a.bookLists, busyWithBooks, a.serveYearOfBooks))
	locked("GET /api/art/gardens/{year}", a.serveGardenOfYear)

	locked("GET /api/weather", a.serveWeather)
	searching("GET /api/weather/places", a.placeSearches, weather.ServiceIsBusy, a.searchPlaces)
	locked("GET /api/art/weather/{picture}", serveWeatherArt)
	locked("GET /api/art/screens/{layout}", a.serveScreenArt)
	locked("GET /api/art/widgets/{widget}", a.serveWidgetArt)
	locked("GET /api/art/forests/{background}", serveForestArt)
	locked("GET /api/forests", serveForests)

	locked("GET /api/spotify", a.serveSpotify)
	changing("POST /api/spotify/login", a.startSpotifyLogin)
	mux.HandleFunc("GET /api/spotify/callback", a.finishSpotifyLogin)
	changing("POST /api/spotify/unlink", a.unlinkSpotify)
	locked("GET /api/spotify/cover", a.serveCover)

	for _, action := range []string{"check", "install", "revert"} {
		changing("POST /api/update/"+action, a.forwardToUpdater(action))
	}
	if a.preview != nil {
		// Open, or the switch that starts setup, which locks everything, could not end it again
		mux.HandleFunc("GET /api/dev", a.serveSwitches)
		openChanging("PATCH /api/dev", a.changeSwitches)
	}
	locked("/api/", func(response http.ResponseWriter, _ *http.Request) {
		writeError(response, http.StatusNotFound, "The display has nothing at this address.")
	})
	return mux
}

func serveConsole(response http.ResponseWriter, _ *http.Request) {
	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("Content-Security-Policy", consolePagePolicy)
	response.Header().Set("Cache-Control", "no-store")
	response.Write(consolePage)
}

// behindPIN lets a request through from a phone that has entered the PIN, or from anywhere while none is
// set. The device's own programs have no PIN to enter: the updater and the acceptance scripts read the
// status from here.
//
// Nor does it answer under a name that is not the device's. While no PIN is set, a website whose name has been
// pointed at the device could otherwise read everything through a browser at home.
func (a *App) behindPIN(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if !httpguard.IsLocalHost(request.Host) {
			writeError(response, http.StatusForbidden,
				"Open this page as http://celestial.local or by the display's IP address.")
			return
		}
		if a.isLockedFor(request) {
			// One word, by which the dashboard tells this from a PIN that is wrong
			writeError(response, http.StatusUnauthorized, "locked")
			return
		}
		next.ServeHTTP(response, request)
	})
}

// isLockedFor reports whether a request is to be refused. While the display is being set up everything is locked, PIN
// or no PIN: a phone on the setup hotspot has no business with the photos and settings that a reset leaves.
func (a *App) isLockedFor(request *http.Request) bool {
	return !isFromThisDevice(request) && a.isLocked(sessionOfRequest(request))
}

func (a *App) isLocked(session string) bool {
	return a.setup.IsUnderWay() || !a.guard.IsUnlocked(session)
}

// sessionOfRequest returns "" for a phone that has none.
func sessionOfRequest(request *http.Request) string {
	cookie, err := request.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func isFromThisDevice(request *http.Request) bool { return addressOf(request).IsLoopback() }

// addressOf returns the address a request came from, which is not valid when it cannot be told.
func addressOf(request *http.Request) netip.Addr {
	address, _ := netip.ParseAddrPort(request.RemoteAddr)
	return address.Addr().Unmap()
}

// servePreview ends the stream when the PIN changes. The phone that changed it opens another with its new session.
func (a *App) servePreview(response http.ResponseWriter, request *http.Request) {
	replaced := a.guard.Replaced()
	// Once more, for a PIN that changed after behindPIN had let the request through
	if a.isLockedFor(request) {
		writeError(response, http.StatusUnauthorized, "locked")
		return
	}

	ctx, end := context.WithCancel(request.Context())
	defer end()
	go func() {
		select {
		case <-replaced:
			end()
		case <-ctx.Done():
		}
	}()
	a.hub.ServeHTTP(response, request.WithContext(ctx))
}

// inTurn stands before a handler of which the device can do only so many at once: as many as there are places. The
// others wait for one, and are told that the display is busy when none comes free in time.
func inTurn(places chan struct{}, busy string, next http.HandlerFunc) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		waiting, stopWaiting := context.WithTimeout(request.Context(), placeLimit)
		defer stopWaiting()
		select {
		case places <- struct{}{}:
			defer func() { <-places }()
		case <-waiting.Done():
			writeError(response, http.StatusServiceUnavailable, busy)
			return
		}
		next(response, request)
	}
}

// saving stands before a handler that writes to the card, for the preview's switch that makes that fail.
// Deleting is not among them: it is what makes room.
func (a *App) saving(next http.HandlerFunc) http.HandlerFunc {
	if a.preview == nil {
		return next
	}
	return func(response http.ResponseWriter, request *http.Request) {
		if a.preview.storageFull.Load() {
			writeError(response, http.StatusInsufficientStorage, cannotSave)
			return
		}
		next(response, request)
	}
}

// readBody reads the whole body of a request, or answers it and returns false.
func readBody(response http.ResponseWriter, request *http.Request, limit int64) ([]byte, bool) {
	content, err := io.ReadAll(http.MaxBytesReader(response, request.Body, limit))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeError(response, http.StatusRequestEntityTooLarge, "This is more than the display takes at once.")
	case err != nil:
		writeError(response, http.StatusBadRequest, "The request was cut short. Try again.")
	}
	return content, err == nil
}

// readJSON reads the body of a request into the value, or answers it and returns false.
func readJSON(response http.ResponseWriter, request *http.Request, into any) bool {
	content, isRead := readBody(response, request, maxRequestBody)
	if !isRead {
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(into)
	if err == nil && decoder.InputOffset() != int64(len(bytes.TrimRight(content, " \t\r\n"))) {
		err = errors.New("something follows it")
	}
	if err != nil {
		writeError(response, http.StatusBadRequest, "The request is not the expected JSON: "+err.Error()+".")
	}
	return err == nil
}

func writeJSON(response http.ResponseWriter, code int, body any) {
	response.Header().Set("Content-Type", "application/json")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(code)
	json.NewEncoder(response).Encode(body)
}

func writeError(response http.ResponseWriter, code int, reason string) {
	writeJSON(response, code, map[string]string{"error": reason})
}

// nothing is the body of an answer that only says that it worked.
type nothing struct{}

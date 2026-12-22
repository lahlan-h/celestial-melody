package app

import (
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/spotify"
	"github.com/lahlan-h/celestial-melody/internal/weather"
)

func (a *App) serveWeather(response http.ResponseWriter, _ *http.Request) {
	view := a.weather.View(a.settings.Current().Weather.Units == "fahrenheit")
	if view.FetchedAt != nil && !a.isForecastDated() {
		// Its hours cannot be told from the present one, so all there is to say is when it came
		view.Stale, view.Current, view.Hourly, view.Daily = true, nil, []weather.HourView{}, []weather.DayView{}
	}
	writeJSON(response, http.StatusOK, view)
}

func (a *App) searchPlaces(response http.ResponseWriter, request *http.Request) {
	places, err := a.places.SearchPlaces(request.Context(), request.URL.Query().Get("q"))
	if err != nil {
		writeError(response, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(response, http.StatusOK, places)
}

func (a *App) serveSpotify(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, a.spotify.View())
}

func (a *App) startSpotifyLogin(response http.ResponseWriter, request *http.Request) {
	address, err := a.spotify.LoginURL(a.originFor(request))
	switch err {
	case nil:
		writeJSON(response, http.StatusOK, map[string]string{"url": address})
	case spotify.ErrNotConfigured:
		writeError(response, http.StatusConflict, err.Error())
	default:
		writeError(response, http.StatusBadRequest, err.Error())
	}
}

// originFor returns the address at which this phone reaches the display by number. Spotify's answer comes
// back through a page that passes it on to nothing else, and a phone on the way back from the internet may
// not find celestial.local.
func (a *App) originFor(request *http.Request) string {
	host := request.Host
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	if _, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil || host == "localhost" {
		return "http://" + request.Host
	}

	address := a.setup.Status().Address
	if local, ok := request.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok {
		// Over IPv6 the relay page would turn the address down, and the one from the Wi-Fi serves as well
		if arrivedOn := local.AddrPort().Addr().Unmap(); arrivedOn.Is4() {
			address = arrivedOn.String()
		}
	}
	if a.config.Port != 80 {
		address = net.JoinHostPort(address, strconv.Itoa(a.config.Port))
	}
	return "http://" + address
}

// finishSpotifyLogin is where the relay page sends the phone. It is open, because the phone may come back
// by another address than the one its session is for; the login's own state is what guards it.
func (a *App) finishSpotifyLogin(response http.ResponseWriter, request *http.Request) {
	answer := request.URL.Query()
	linked := "0"
	if code := answer.Get("code"); code == "" {
		a.config.Log.Printf("the Spotify login was not approved: %q", answer.Get("error"))
	} else if err := a.spotify.Complete(request.Context(), code, answer.Get("state")); err != nil {
		a.config.Log.Print(err)
	} else {
		linked = "1"
	}
	response.Header().Set("Cache-Control", "no-store")
	http.Redirect(response, request, "/#/settings/spotify?linked="+linked, http.StatusFound)
}

func (a *App) unlinkSpotify(response http.ResponseWriter, _ *http.Request) {
	if err := a.spotify.Unlink(); err != nil {
		a.noteUnsaved(err)
		writeError(response, http.StatusInsufficientStorage, err.Error())
		return
	}
	writeJSON(response, http.StatusOK, nothing{})
}

func (a *App) serveCover(response http.ResponseWriter, _ *http.Request) {
	cover := a.spotify.Cover()
	if cover == nil {
		writeError(response, http.StatusNotFound, "There is no cover.")
		return
	}
	response.Header().Set("Content-Type", "image/jpeg")
	// The address is the same for every track
	response.Header().Set("Cache-Control", "no-store")
	response.Write(cover)
}

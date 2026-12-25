package app

import (
	"net/http"
	"slices"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/special"
)

// askedPieceWaits is how long a piece that was asked for may wait for the start-up to end.
const askedPieceWaits = time.Minute

// offer is a piece in the director's hands, with everything it was made from.
type offer struct {
	due   special.Due
	days  special.Days
	place *settings.Place
}

// offerSpecial keeps the next piece for a special day ready for the director, which begins it on time.
// Called once a second, once the clock has been set.
func (a *App) offerSpecial(now time.Time) {
	if a.offered != (offer{}) && !a.director.HasOffer() {
		a.agenda = a.agenda.Without(a.offered.due.Piece)
		a.offered = offer{}
	}

	chosen := a.settings.Current()
	next := offer{days: specialDays(chosen), place: chosen.Weather.Place}
	a.agenda = a.agenda.At(now, next.days, next.place != nil)
	var isDue bool
	next.due, isDue = a.agenda.Next()
	if !isDue {
		if a.offered != (offer{}) {
			a.director.OfferSpecial(nil)
			a.offered = offer{}
		}
		return
	}
	if next == a.offered {
		return
	}

	made, err := special.New(next.due.Piece, next.days, a.skyPlace(chosen))
	if err != nil {
		a.config.Log.Printf("a piece for a special day is left out: %v", err)
		a.agenda = a.agenda.Without(next.due.Piece)
		return
	}
	a.director.OfferSpecial(&director.SpecialPiece{
		Name: string(next.due.Piece), Scene: made, From: next.due.From, Until: next.due.Until,
		CannotWait: next.due.Piece == special.NewYear,
	})
	a.offered = next
}

func specialDays(chosen settings.Settings) special.Days {
	days := special.Days{Valentines: chosen.SpecialDays.Valentines, NewYear: chosen.SpecialDays.NewYear}
	if date := chosen.SpecialDays.Birthday; date != nil {
		days.Birthday = date.Time
	}
	if date := chosen.SpecialDays.Anniversary; date != nil {
		days.Anniversary = date.Time
	}
	return days
}

// skyPlace is where the display is, or nil while no place has been chosen.
func (a *App) skyPlace(chosen settings.Settings) *special.Place {
	place := chosen.Weather.Place
	if place == nil {
		return nil
	}
	return &special.Place{Latitude: place.Latitude, Longitude: place.Longitude, Zone: a.display.zone.Load()}
}

// serveSpecialDays says which of the days that the owner keeps have no piece, and why, by the name of the piece. The other
// two pieces can always be played.
func (a *App) serveSpecialDays(response http.ResponseWriter, _ *http.Request) {
	chosen := a.settings.Current()
	days, place := specialDays(chosen), a.skyPlace(chosen)
	report := struct {
		Refusals map[special.Piece]string `json:"refusals"`
	}{map[special.Piece]string{}}
	for piece, isKept := range map[special.Piece]bool{
		special.Anniversary: !days.Anniversary.IsZero(), special.Valentines: days.Valentines,
	} {
		if !isKept {
			continue
		}
		if _, err := special.New(piece, days, place); err != nil {
			report.Refusals[piece] = err.Error()
		}
	}
	writeJSON(response, http.StatusOK, report)
}

// playSpecial plays a piece now, whatever day it is.
func (a *App) playSpecial(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		Piece special.Piece `json:"piece"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	if !slices.Contains(special.Pieces, wanted.Piece) {
		writeError(response, http.StatusBadRequest,
			"piece must be one of birthday, anniversary, valentines or new-year.")
		return
	}

	if reason := a.whyNoPiece(); reason != "" {
		writeError(response, http.StatusConflict, reason)
		return
	}
	chosen := a.settings.Current()
	made, err := special.New(wanted.Piece, specialDays(chosen), a.skyPlace(chosen))
	if err != nil {
		writeError(response, http.StatusConflict, err.Error())
		return
	}
	a.director.PlaySpecial(&director.SpecialPiece{
		Name: string(wanted.Piece), Scene: made, Until: a.display.now().Add(askedPieceWaits),
	})
	writeJSON(response, http.StatusOK, a.displayStatus())
}

// stopSpecial ends the piece that is playing, if one is.
func (a *App) stopSpecial(response http.ResponseWriter, _ *http.Request) {
	a.director.StopSpecial()
	writeJSON(response, http.StatusOK, a.displayStatus())
}

// whyNoPiece says why no piece can be played at all just now, or nothing when one can.
func (a *App) whyNoPiece() string {
	shown := a.displayStatus()
	switch {
	case shown.Because == becauseHeat:
		return "The display is off to cool down. Try again in a while."
	case shown.Showing == director.Off:
		return "The display is off. Switch it on first."
	case shown.Showing == director.Test:
		return "The display is showing a test pattern. End that first."
	case shown.Showing == director.Setup:
		return "The display is being set up. Finish that first."
	case !a.display.clockSynced.Load():
		return "The display doesn't know the date yet. It asks the internet for it."
	}
	return ""
}

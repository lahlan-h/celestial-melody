package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"slices"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

const noSuchPicture = "There is no such picture."

// How an LED that is off looks in a picture: dark in one of the whole panel, and no part of any other.
var (
	darkLED = color.NRGBA{A: 255}
	noLED   = color.NRGBA{}
)

// serveWeatherArt draws the panel's own sign for a condition, such as rain-night.png.
func serveWeatherArt(response http.ResponseWriter, request *http.Request) {
	name, isPNG := strings.CutSuffix(request.PathValue("picture"), ".png")
	name, isDay := strings.CutSuffix(name, "-day")
	isNight := false
	if !isDay {
		name, isNight = strings.CutSuffix(name, "-night")
	}
	condition, err := sky.Parse(name)
	if !isPNG || !isDay && !isNight || err != nil {
		writeError(response, http.StatusNotFound, noSuchPicture)
		return
	}

	var canvas frame.Frame
	scene.DrawSign(&canvas, 0, 0, condition, isDay)
	// An update can bring new art under the same name
	writePNG(response, "private, max-age=3600", &canvas, scene.SignSize, scene.SignSize, noLED)
}

// serveScreenArt draws a layout as the display would show it now.
func (a *App) serveScreenArt(response http.ResponseWriter, request *http.Request) {
	layout := request.PathValue("layout")
	var photo *frame.Frame
	if layout == director.Photos {
		if photo = a.photoOnShow(); photo == nil {
			writeError(response, http.StatusNotFound, "There are no photos to show.")
			return
		}
	}
	picture, err := a.director.Picture(layout, photo, a.display.now(), a.display.clockSynced.Load())
	if err != nil {
		writeError(response, http.StatusNotFound, noSuchPicture)
		return
	}
	writePNG(response, "no-store", picture, frame.Width, frame.Height, darkLED)
}

// photoOnShow is the photo on the display, or the first one that would be, or nil when there is none.
func (a *App) photoOnShow() *frame.Frame {
	candidates := a.library.Playlist()
	if current := a.director.Status().PhotoID; current != "" {
		candidates = slices.Insert(slices.Clone(candidates), 0, current)
	}
	for _, id := range candidates {
		// The display passes over a photo that cannot be read as well
		if picture, err := a.library.Frame(id); err == nil {
			return picture
		}
	}
	return nil
}

// serveWidgetArt draws alone what a corner of the planets can hold, with what it has to say now.
func (a *App) serveWidgetArt(response http.ResponseWriter, request *http.Request) {
	widget, err := scene.ParseWidget(request.PathValue("widget"))
	if err != nil {
		writeError(response, http.StatusNotFound, noSuchPicture)
		return
	}
	inputs := a.director.InputsNow(a.display.now(), a.display.clockSynced.Load())
	var canvas frame.Frame
	scene.DrawWidget(&canvas, widget, &inputs)
	writePNG(response, "no-store", &canvas, scene.WidgetWidth, scene.WidgetHeight, noLED)
}

// serveForests lists the forests that the forest clock can stand in.
func serveForests(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, map[string][]string{"backgrounds": scene.ForestBackgrounds()})
}

// serveForestArt draws one forest without the clock, for the owner to choose from.
func serveForestArt(response http.ResponseWriter, request *http.Request) {
	var canvas frame.Frame
	if err := scene.DrawForestBackground(&canvas, request.PathValue("background")); err != nil {
		writeError(response, http.StatusNotFound, noSuchPicture)
		return
	}
	// The same picture every time it is asked for, until an update brings another under the same name
	writePNG(response, "private, max-age=3600", &canvas, frame.Width, frame.Height, darkLED)
}

// writePNG answers with the top left part of a frame.
func writePNG(response http.ResponseWriter, caching string, drawn *frame.Frame, width, height int, unlit color.NRGBA) {
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			shown := unlit
			if lit := drawn.At(x, y); lit != (frame.Color{}) {
				shown = color.NRGBA{R: lit.R, G: lit.G, B: lit.B, A: 255}
			}
			picture.SetNRGBA(x, y, shown)
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		writeError(response, http.StatusInternalServerError, "The picture could not be drawn.")
		return
	}
	response.Header().Set("Content-Type", "image/png")
	response.Header().Set("Cache-Control", caching)
	// Like writeJSON, no word of a phone that has gone away
	response.Write(encoded.Bytes())
}

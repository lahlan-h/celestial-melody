package app

import (
	"net/http"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// forecastPreviewLength is how long a preview stays up. The dashboard asks again every 8 seconds, so one request
// may be lost.
const forecastPreviewLength = 20 * time.Second

// forecastPreviewRequest is the body of PUT /api/display/forecast-preview. It has one of the two.
type forecastPreviewRequest struct {
	// Hour is the time of an hour as GET /api/weather gives it, and Day the date of a day.
	Hour *time.Time `json:"hour"`
	Day  *string    `json:"day"`
}

// previewForecast shows the weather of a coming hour or day on the panel while somebody looks through the
// forecast.
func (a *App) previewForecast(response http.ResponseWriter, request *http.Request) {
	var wanted forecastPreviewRequest
	if !readJSON(response, request, &wanted) {
		return
	}
	if (wanted.Hour == nil) == (wanted.Day == nil) {
		writeError(response, http.StatusBadRequest, "Give either an hour or a day.")
		return
	}

	var ahead *scene.Weather
	if wanted.Hour != nil {
		ahead = a.weather.HourAhead(*wanted.Hour)
	} else {
		if _, err := time.Parse(time.DateOnly, *wanted.Day); err != nil {
			writeError(response, http.StatusBadRequest, "The day must be a date such as 2026-12-25.")
			return
		}
		ahead = a.weather.DayAhead(*wanted.Day)
	}
	if ahead == nil || !a.isForecastDated() {
		writeError(response, http.StatusConflict, "The display has no forecast for that time.")
		return
	}
	// By the display's clock, which the preview of the device may have set to another day
	until := a.display.now().Add(forecastPreviewLength)
	a.director.PreviewForecast(&director.ForecastPreview{Weather: ahead, Until: until})
	writeJSON(response, http.StatusOK, nothing{})
}

// endForecastPreview gives the panel back to what it was showing.
func (a *App) endForecastPreview(response http.ResponseWriter, _ *http.Request) {
	a.director.PreviewForecast(nil)
	writeJSON(response, http.StatusOK, nothing{})
}

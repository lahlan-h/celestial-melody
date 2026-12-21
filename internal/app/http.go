package app

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/httpguard"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

//go:embed console.html
var consolePage []byte

// The page loads nothing from anywhere and talks only to this app.
const consolePagePolicy = "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

const (
	// The status page is polled, and tools read it with a five-second limit: a slow updater must
	// cost it far less than that
	updaterStatusLimit = 2 * time.Second
	// Going back runs the selector before it answers
	updaterActionLimit = 30 * time.Second
	// The updater's status is a few hundred bytes
	maxUpdaterBody = 64 << 10
	maxDisplayBody = 4 << 10
)

// Handler serves the app's routes.
func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.serveHealth)
	mux.HandleFunc("GET /api/status", a.serveStatus)
	mux.Handle("GET /api/preview", a.hub)
	mux.Handle("POST /api/display", httpguard.StateChanging(http.HandlerFunc(a.serveDisplay)))
	for _, action := range []string{"check", "install", "revert"} {
		mux.Handle("POST /api/update/"+action, httpguard.StateChanging(a.forwardToUpdater(action)))
	}
	mux.HandleFunc("GET /{$}", func(response http.ResponseWriter, _ *http.Request) {
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		response.Header().Set("Content-Security-Policy", consolePagePolicy)
		response.Header().Set("Cache-Control", "no-store")
		response.Write(consolePage)
	})
	return mux
}

// panelHealth is what the updater needs to know about the panel to keep or give up a new release.
type panelHealth struct {
	Connected bool `json:"connected"`
	// AnsweredRatio is the share of the panel's requests in its last full report that got a new frame.
	AnsweredRatio float64 `json:"answered_ratio"`
	// Lit is true once a frame with any light in it has been sent.
	Lit bool `json:"lit"`
	// OffForHeat is true while the app keeps the panel off because the device is too hot.
	OffForHeat bool `json:"off_for_heat"`
}

type health struct {
	Version string      `json:"version"`
	Ready   bool        `json:"ready"`
	Panel   panelHealth `json:"panel"`
}

func (a *App) panelHealth() panelHealth {
	return panelHealth{
		Connected:     a.display.connected.Load(),
		AnsweredRatio: a.display.answered(),
		Lit:           a.display.lit.Load(),
		OffForHeat:    a.display.governed.Load().PanelOff,
	}
}

func (a *App) serveHealth(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, health{
		Version: a.config.Version, Ready: a.ready.Load(), Panel: a.panelHealth(),
	})
}

type storageStatus struct {
	Directory string `json:"directory"`
	// ReadOnly means changes to the settings cannot be kept.
	ReadOnly bool `json:"read_only"`
}

type displayStatus struct {
	Scene      string   `json:"scene"`
	Brightness int      `json:"brightness"`
	Scenes     []string `json:"scenes"`
}

type thermalStatus struct {
	Stage                string `json:"stage"`
	BrightnessCapPercent int    `json:"brightness_cap_percent"`
	PanelOff             bool   `json:"panel_off"`
}

// panelStatus is the panel as the app sees it. Stats keeps the field names of the panel protocol,
// which the acceptance scripts look for by name.
type panelStatus struct {
	panelHealth
	// Simulated is true when the app's own ticker stands in for the panel.
	Simulated bool `json:"simulated"`
	// LastDisconnect is why the panel was last unreachable.
	LastDisconnect string             `json:"last_disconnect"`
	Hello          *panelclient.Hello `json:"hello"`
	Stats          *panelclient.Stats `json:"stats"`
}

// updaterStatus is the updater's own status, or the reason there is none.
type updaterStatus struct {
	Status json.RawMessage `json:"status"`
	Error  string          `json:"error"`
}

type status struct {
	Version       string          `json:"version"`
	UptimeSeconds float64         `json:"uptime_seconds"`
	Ready         bool            `json:"ready"`
	Storage       storageStatus   `json:"storage"`
	Display       displayStatus   `json:"display"`
	Thermal       thermalStatus   `json:"thermal"`
	Device        device.Snapshot `json:"device"`
	Panel         panelStatus     `json:"panel"`
	Updater       updaterStatus   `json:"updater"`
}

func (a *App) serveStatus(response http.ResponseWriter, request *http.Request) {
	chosen := a.settings.Current()
	governed := a.display.governed.Load()

	report := status{
		Version:       a.config.Version,
		UptimeSeconds: time.Since(a.started).Seconds(),
		Ready:         a.ready.Load(),
		Storage:       storageStatus{Directory: a.config.DataDirectory, ReadOnly: a.settings.ReadOnly()},
		Display:       displayStatus{Scene: chosen.Scene, Brightness: chosen.Brightness, Scenes: scene.Names()},
		Thermal: thermalStatus{
			Stage:                governed.Stage,
			BrightnessCapPercent: governed.BrightnessCapPercent,
			PanelOff:             governed.PanelOff,
		},
		Device: a.source.Snapshot(),
		Panel: panelStatus{
			panelHealth: a.panelHealth(),
			Simulated:   a.config.Dev,
			Hello:       a.display.hello.Load(),
			Stats:       a.display.stats.Load(),
		},
		Updater: a.askUpdater(request.Context()),
	}
	if reason := a.display.lastReason.Load(); reason != nil {
		report.Panel.LastDisconnect = *reason
	}
	writeJSON(response, http.StatusOK, report)
}

// askUpdater fetches the updater's status. An updater that is down or talks nonsense is a fact to
// report, not a failure of this app's own status.
func (a *App) askUpdater(ctx context.Context) updaterStatus {
	code, body, err := a.callUpdater(ctx, http.MethodGet, "/v1/status", updaterStatusLimit)
	switch {
	case err != nil:
		return updaterStatus{Error: "the updater did not answer: " + err.Error()}
	case code != http.StatusOK:
		return updaterStatus{Error: fmt.Sprintf("the updater answered %d", code)}
	case !isJSONObject(body):
		return updaterStatus{Error: "the updater answered with something that is not its status"}
	}
	return updaterStatus{Status: body}
}

// forwardToUpdater passes one of the update buttons on to the updater and its answer back.
func (a *App) forwardToUpdater(action string) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		// Not the request's context: a phone that walks away must not cut the updater off mid-answer
		ctx := context.WithoutCancel(request.Context())
		code, body, err := a.callUpdater(ctx, http.MethodPost, "/v1/"+action, updaterActionLimit)
		switch {
		case err != nil:
			writeError(response, http.StatusBadGateway, "the updater did not answer: "+err.Error())
		case !isJSONObject(body):
			writeError(response, http.StatusBadGateway,
				fmt.Sprintf("the updater answered %d with something that is not JSON", code))
		default:
			response.Header().Set("Content-Type", "application/json")
			response.Header().Set("Cache-Control", "no-store")
			response.WriteHeader(code)
			response.Write(body)
		}
	})
}

func (a *App) callUpdater(
	ctx context.Context, method, path string, limit time.Duration,
) (code int, body []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	var payload io.Reader
	if method == http.MethodPost {
		payload = strings.NewReader("{}")
	}
	request, err := http.NewRequestWithContext(ctx, method, a.config.UpdaterURL+path, payload)
	if err != nil {
		return 0, nil, err
	}
	if method == http.MethodPost {
		// The updater applies the same guard as this app does
		request.Header.Set(httpguard.HeaderName, "1")
		request.Header.Set("Content-Type", "application/json")
	}

	answer, err := a.updater.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer answer.Body.Close()

	body, err = io.ReadAll(io.LimitReader(answer.Body, maxUpdaterBody+1))
	if err != nil {
		return 0, nil, err
	}
	if len(body) > maxUpdaterBody {
		return 0, nil, fmt.Errorf("its answer is larger than %d bytes", maxUpdaterBody)
	}
	return answer.StatusCode, body, nil
}

func isJSONObject(body []byte) bool {
	var object map[string]json.RawMessage
	return json.Unmarshal(body, &object) == nil && object != nil
}

// displayRequest is the body of POST /api/display. A field left out stays as it is.
type displayRequest struct {
	Scene      *string `json:"scene"`
	Brightness *int    `json:"brightness"`
}

func (a *App) serveDisplay(response http.ResponseWriter, request *http.Request) {
	var wanted displayRequest
	decoder := json.NewDecoder(http.MaxBytesReader(response, request.Body, maxDisplayBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&wanted); err != nil {
		writeError(response, http.StatusBadRequest, "the request is not the expected JSON: "+err.Error())
		return
	}
	if err := wanted.validate(); err != nil {
		writeError(response, http.StatusBadRequest, err.Error())
		return
	}

	err := a.settings.Update(func(chosen *settings.Settings) {
		if wanted.Scene != nil {
			chosen.Scene = *wanted.Scene
		}
		if wanted.Brightness != nil {
			chosen.Brightness = *wanted.Brightness
		}
	})
	if err != nil {
		// The request was valid, so what failed is the save
		writeError(response, http.StatusInternalServerError, err.Error())
		return
	}

	chosen := a.settings.Current()
	writeJSON(response, http.StatusOK, displayStatus{
		Scene: chosen.Scene, Brightness: chosen.Brightness, Scenes: scene.Names(),
	})
}

func (wanted displayRequest) validate() error {
	if wanted.Scene == nil && wanted.Brightness == nil {
		return errors.New("give a scene, a brightness or both")
	}
	if wanted.Scene != nil && !slices.Contains(scene.Names(), *wanted.Scene) {
		return fmt.Errorf("there is no scene named %q", *wanted.Scene)
	}
	if wanted.Brightness != nil && (*wanted.Brightness < 1 || *wanted.Brightness > 100) {
		return fmt.Errorf("brightness %d is outside 1..100", *wanted.Brightness)
	}
	return nil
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

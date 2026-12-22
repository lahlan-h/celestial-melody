package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

// becauseHeat is why the panel is off when the thermal governor, and not the owner, wants it so.
const becauseHeat = "heat"

// panelHealth is what the updater needs to know about the panel to keep or give up a new release.
type panelHealth struct {
	Connected bool `json:"connected"`
	// AnsweredRatio is the share of the panel's requests in its last full report that got a new frame.
	AnsweredRatio float64 `json:"answered_ratio"`
	// Lit is true once a frame with any light in it has been sent.
	Lit bool `json:"lit"`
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
	}
}

func (a *App) serveHealth(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, health{
		Version: a.config.Version, Ready: a.ready.Load(), Panel: a.panelHealth(),
	})
}

// version is the version the pages are told, which the preview pretends to change.
func (a *App) version() string {
	if a.preview != nil {
		return a.preview.updater.runningVersion()
	}
	return a.config.Version
}

type networkStatus struct {
	Online  bool   `json:"online"`
	Address string `json:"address"`
	// WiFi is nil while the device is not on a Wi-Fi network.
	WiFi *wifiStatus `json:"wifi"`
}

type wifiStatus struct {
	SSID      string `json:"ssid"`
	SignalDBm int    `json:"signal_dbm"`
}

type timeStatus struct {
	Now    string `json:"now"`
	Zone   string `json:"zone"`
	Synced bool   `json:"synced"`
}

type storageStatus struct {
	Directory string `json:"directory"`
	// ReadOnly means changes cannot be kept.
	ReadOnly bool `json:"read_only"`
	// TotalBytes and FreeBytes are 0 when they are not known.
	TotalBytes  uint64 `json:"total_bytes"`
	FreeBytes   uint64 `json:"free_bytes"`
	PhotosBytes int64  `json:"photos_bytes"`
	PhotoCount  int    `json:"photo_count"`
}

type displayStatus struct {
	Showing string `json:"showing"`
	Because string `json:"because"`
	// Layout is the chosen one, whatever is showing instead of it.
	Layout string       `json:"layout"`
	Paused bool         `json:"paused"`
	Photo  *photoStatus `json:"photo"`
	// Piece is the piece for a special day that is playing, or empty.
	Piece string `json:"piece"`
	outlook
	Brightness int `json:"brightness"`
	// Scene is the test pattern, or empty, and Scenes are the ones there are.
	Scene  string   `json:"scene"`
	Scenes []string `json:"scenes"`
}

type photoStatus struct {
	ID        string `json:"id"`
	AlbumID   string `json:"album_id"`
	AlbumName string `json:"album_name"`
}

type thermalStatus struct {
	Stage                string `json:"stage"`
	BrightnessCapPercent int    `json:"brightness_cap_percent"`
	PanelOff             bool   `json:"panel_off"`
}

// panelStatus is the panel as the app sees it. Stats keeps the field names of the panel protocol,
// which the acceptance scripts look for by name, so nothing else in the status may use one of them.
type panelStatus struct {
	panelHealth
	// Simulated is true when the app's own ticker stands in for the panel.
	Simulated bool `json:"simulated"`
	// LastDisconnect is why the panel was last unreachable.
	LastDisconnect string             `json:"last_disconnect"`
	Hello          *panelclient.Hello `json:"hello"`
	Stats          *panelclient.Stats `json:"stats"`
}

type status struct {
	Version       string          `json:"version"`
	UptimeSeconds float64         `json:"uptime_seconds"`
	Ready         bool            `json:"ready"`
	Network       networkStatus   `json:"network"`
	Time          timeStatus      `json:"time"`
	Storage       storageStatus   `json:"storage"`
	Display       displayStatus   `json:"display"`
	Thermal       thermalStatus   `json:"thermal"`
	Device        device.Snapshot `json:"device"`
	Panel         panelStatus     `json:"panel"`
	Updater       updaterStatus   `json:"updater"`
}

func (a *App) serveStatus(response http.ResponseWriter, request *http.Request) {
	governed := a.display.governed.Load()
	metrics := a.source.Snapshot()

	report := status{
		Version:       a.version(),
		UptimeSeconds: time.Since(a.started).Seconds(),
		Ready:         a.ready.Load(),
		Network:       a.networkStatus(),
		Time:          a.timeStatus(),
		Storage:       a.storageStatus(metrics.Disk),
		Display:       a.displayStatus(),
		Thermal: thermalStatus{
			Stage:                governed.Stage,
			BrightnessCapPercent: governed.BrightnessCapPercent,
			PanelOff:             governed.PanelOff,
		},
		Device: metrics,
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

func (a *App) networkStatus() networkStatus {
	network := a.setup.Status()
	report := networkStatus{Online: network.Online, Address: network.Address}
	if network.Online {
		report.WiFi = &wifiStatus{SSID: network.Name, SignalDBm: network.SignalDBm}
	}
	return report
}

func (a *App) timeStatus() timeStatus {
	now := a.display.now()
	zone := now.Location().String()
	if now.Location() == time.Local {
		zone = localZoneName(now)
	}
	return timeStatus{Now: now.Format(time.RFC3339), Zone: zone, Synced: a.display.clockSynced.Load()}
}

// localZoneName finds the name behind Go's "Local", such as Europe/London, or at least its abbreviation.
func localZoneName(now time.Time) string {
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		if _, name, isZone := strings.Cut(target, "zoneinfo/"); isZone {
			return name
		}
	}
	abbreviation, _ := now.Zone()
	return abbreviation
}

func (a *App) storageStatus(disk device.Reading[device.Disk]) storageStatus {
	photos := a.library.Usage()
	// An unknown size has the zero value, which is what stands for unknown here
	return storageStatus{
		Directory: a.config.DataDirectory, ReadOnly: a.settings.ReadOnly(),
		TotalBytes: disk.Value.TotalBytes, FreeBytes: disk.Value.FreeBytes,
		PhotosBytes: photos.Bytes, PhotoCount: photos.PhotoCount,
	}
}

func (a *App) displayStatus() displayStatus {
	shown := a.director.Status()
	chosen := a.settings.Current()
	report := displayStatus{
		Showing: shown.Showing, Because: shown.Because, Layout: shown.Layout, Paused: shown.Paused,
		Brightness: chosen.Brightness, Scene: chosen.TestPattern, Scenes: scene.TestPatterns(),
	}
	if a.display.governed.Load().PanelOff {
		report.Showing, report.Because = director.Off, becauseHeat
		return report
	}
	report.Piece = shown.Piece
	isBehind := shown.Showing == director.Test || shown.Showing == director.Setup
	if !isBehind && a.display.clockSynced.Load() {
		// Music that is there now is no reason to expect it when a display that is off comes back
		isMusicOver := shown.MusicPresent && chosen.Music.TakesOver && shown.Showing != director.Off
		report.outlook = a.outlookAt(a.display.now(), isMusicOver)
	}
	if shown.PhotoID != "" {
		// A photo deleted a moment ago has no album any more
		if album, err := a.library.AlbumOf(shown.PhotoID); err == nil {
			report.Photo = &photoStatus{ID: shown.PhotoID, AlbumID: album.ID, AlbumName: album.Name}
		}
	}
	return report
}

// displayRequest is the body of POST /api/display. A field left out stays as it is.
type displayRequest struct {
	// Layout is shown now, whatever the schedule says and also when the display is off.
	Layout     *string `json:"layout"`
	Scene      *string `json:"scene"`
	Brightness *int    `json:"brightness"`
}

func (a *App) changeDisplay(response http.ResponseWriter, request *http.Request) {
	var wanted displayRequest
	if !readJSON(response, request, &wanted) {
		return
	}
	if wanted == (displayRequest{}) {
		writeError(response, http.StatusBadRequest, "Give a layout, a scene or a brightness.")
		return
	}
	power := ""
	if wanted.Layout != nil {
		power = "on"
	}
	change, err := json.Marshal(struct {
		Layout      *string `json:"layout,omitempty"`
		Power       string  `json:"power,omitempty"`
		TestPattern *string `json:"test_pattern,omitempty"`
		Brightness  *int    `json:"brightness,omitempty"`
	}{wanted.Layout, power, wanted.Scene, wanted.Brightness})
	if err != nil {
		writeError(response, http.StatusInternalServerError, err.Error())
		return
	}
	if a.patchSettings(response, change, wanted.Layout != nil) {
		if wanted.Layout != nil {
			a.director.StopSpecial()
		}
		writeJSON(response, http.StatusOK, a.displayStatus())
	}
}

func (a *App) controlSlideshow(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		Action string `json:"action"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	actions := map[string]func(){
		"pause": a.director.Pause, "resume": a.director.Resume,
		"next": a.director.Next, "previous": a.director.Previous,
	}
	act, isKnown := actions[wanted.Action]
	if !isKnown {
		writeError(response, http.StatusBadRequest, "action must be one of pause, resume, next or previous.")
		return
	}
	act()
	writeJSON(response, http.StatusOK, a.displayStatus())
}

func (a *App) serveSettings(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, a.settings.Current())
}

func (a *App) changeSettings(response http.ResponseWriter, request *http.Request) {
	change, isRead := readBody(response, request, maxRequestBody)
	if isRead && a.patchSettings(response, change, false) {
		writeJSON(response, http.StatusOK, a.settings.Current())
	}
}

// patchSettings changes the settings and what follows them, or answers the request and returns false. See
// noteByHand for isLayoutShown.
func (a *App) patchSettings(response http.ResponseWriter, change []byte, isLayoutShown bool) bool {
	err := a.settings.Patch(change)
	var refused *settings.InvalidError
	if errors.As(err, &refused) {
		writeError(response, http.StatusBadRequest, refused.Error())
		return false
	}
	// Also after a failure to save, because the display is switched on all the same
	a.noteByHand(change, isLayoutShown && err == nil)
	a.applySettings()
	if err != nil {
		a.config.Log.Print(err)
		writeError(response, http.StatusInsufficientStorage, cannotSave)
	}
	return err == nil
}

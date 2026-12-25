package app

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	previewNetwork = "Preview Wi-Fi"

	// Less than the library keeps free
	fullCardFreeBytes = 3 << 20

	// Starting setup takes the time that the hotspot needs to come up
	setupPatience = 10 * time.Second
	setupPoll     = 50 * time.Millisecond

	minimumTestCelsius, maximumTestCelsius = 0, 120

	// pretendedTimeLayout is how the preview is told a time of the display's own clock.
	pretendedTimeLayout = "2006-01-02T15:04"
)

// simulation stands in, in --dev, for what only the device has, with a switch for each thing that can go
// wrong there.
type simulation struct {
	device  *device.Fake
	network *wifi.Fake
	updater *simulatedUpdater
	// isNew is true when nothing has ever been kept in the data directory.
	isNew bool

	offline     atomic.Bool
	storageFull atomic.Bool
	clockSynced atomic.Bool
}

func newSimulation(version string, notes []string) *simulation {
	s := &simulation{device: device.NewFake(), network: wifi.NewFake(previewNetwork)}
	s.updater = &simulatedUpdater{version: version, notes: notes, offline: &s.offline}
	s.clockSynced.Store(true)
	return s
}

func (s *simulation) freeBytes() (uint64, error) {
	return s.device.Snapshot().Disk.Value.FreeBytes, nil
}

// interruptible is a connection to the internet that the preview can cut.
type interruptible struct {
	next http.RoundTripper
	cut  *atomic.Bool
}

func (connection interruptible) RoundTrip(request *http.Request) (*http.Response, error) {
	if connection.cut.Load() {
		return nil, errors.New("the preview is offline")
	}
	return connection.next.RoundTrip(request)
}

func (s *simulation) interrupt(next http.RoundTripper) http.RoundTripper {
	return interruptible{next: next, cut: &s.offline}
}

// switches is what /api/dev reads and changes.
type switches struct {
	Music        bool    `json:"music"`
	Offline      bool    `json:"offline"`
	TemperatureC float64 `json:"temperature_c"`
	ClockSynced  bool    `json:"clock_synced"`
	StorageFull  bool    `json:"storage_full"`
	Setup        string  `json:"setup"`
	Update       string  `json:"update"`
	// Now is the time that the display pretends it is, by its own clock, or empty for the real one.
	Now string `json:"now"`
}

func (a *App) switches() switches {
	setup := wifi.SetupDone
	if a.setup.Status().Setup != wifi.SetupDone {
		setup = wifi.SetupNeeded
	}
	return switches{
		Music: a.spotify.Demo(), Offline: a.preview.offline.Load(),
		TemperatureC: a.preview.device.Temperature().Value,
		ClockSynced:  a.preview.clockSynced.Load(), StorageFull: a.preview.storageFull.Load(),
		Setup: string(setup), Update: a.preview.updater.state(), Now: a.pretendedNow(),
	}
}

func (a *App) pretendedNow() string {
	if a.display.clockAhead.Load() == 0 {
		return ""
	}
	return a.display.now().Format(pretendedTimeLayout)
}

// pretendNow sets the display's clock to a time of its own zone, which then runs on from there, or back to
// the real time for "". The weather keeps to the real time, because its forecast does.
func (a *App) pretendNow(wanted string) error {
	if wanted == "" {
		a.display.clockAhead.Store(0)
		return nil
	}
	pretended, err := time.ParseInLocation(pretendedTimeLayout, wanted, a.display.zone.Load())
	if err != nil {
		return err
	}
	a.display.clockAhead.Store(int64(time.Until(pretended)))
	return nil
}

func (a *App) serveSwitches(response http.ResponseWriter, _ *http.Request) {
	writeJSON(response, http.StatusOK, a.switches())
}

func (a *App) changeSwitches(response http.ResponseWriter, request *http.Request) {
	var wanted struct {
		Music        *bool    `json:"music"`
		Offline      *bool    `json:"offline"`
		TemperatureC *float64 `json:"temperature_c"`
		ClockSynced  *bool    `json:"clock_synced"`
		StorageFull  *bool    `json:"storage_full"`
		Setup        *string  `json:"setup"`
		Update       *string  `json:"update"`
		Now          *string  `json:"now"`
	}
	if !readJSON(response, request, &wanted) {
		return
	}
	switch {
	case wanted.TemperatureC != nil &&
		(*wanted.TemperatureC < minimumTestCelsius || *wanted.TemperatureC > maximumTestCelsius):
		writeError(response, http.StatusBadRequest, "temperature_c must be from 0 to 120.")
		return
	case wanted.Setup != nil &&
		*wanted.Setup != string(wifi.SetupNeeded) && *wanted.Setup != string(wifi.SetupDone):
		writeError(response, http.StatusBadRequest, "setup must be needed or done.")
		return
	case wanted.Update != nil && !isUpdateState(*wanted.Update):
		writeError(response, http.StatusBadRequest, "update must be none, available, installing or failed.")
		return
	}

	if wanted.Now != nil {
		if err := a.pretendNow(*wanted.Now); err != nil {
			writeError(response, http.StatusBadRequest, "now must be a time such as 2026-12-25T08:00, or empty.")
			return
		}
	}
	if wanted.Music != nil {
		a.spotify.SetDemo(*wanted.Music)
	}
	if wanted.Offline != nil {
		a.preview.offline.Store(*wanted.Offline)
		// Otherwise the weather would notice twenty minutes from now
		a.weather.Refresh()
	}
	if wanted.ClockSynced != nil {
		a.preview.clockSynced.Store(*wanted.ClockSynced)
	}
	a.changeSimulatedDevice(wanted.TemperatureC, wanted.StorageFull)
	if wanted.Update != nil {
		a.preview.updater.pretend(*wanted.Update)
	}
	if wanted.Setup != nil {
		a.simulateSetup(request.Context(), wifi.State(*wanted.Setup))
	}
	writeJSON(response, http.StatusOK, a.switches())
}

func (a *App) changeSimulatedDevice(celsius *float64, storageFull *bool) {
	metrics := a.preview.device.Snapshot()
	if celsius != nil {
		metrics.TemperatureCelsius = device.Of(*celsius)
	}
	if storageFull != nil {
		a.preview.storageFull.Store(*storageFull)
		metrics.Disk = device.NewFake().Snapshot().Disk
		if *storageFull {
			metrics.Disk.Value.FreeBytes = fullCardFreeBytes
		}
	}
	a.preview.device.Set(metrics)
}

// simulateSetup starts or ends the first-time setup. It returns once the pages would notice, because they
// ask at once.
func (a *App) simulateSetup(ctx context.Context, wanted wifi.State) {
	current := a.setup.Status().Setup
	if current == wanted {
		return
	}
	if wanted == wifi.SetupDone {
		a.preview.network.Connect(previewNetwork)
	} else if current == wifi.SetupDone {
		a.setup.Reset()
	}

	ctx, cancel := context.WithTimeout(ctx, setupPatience)
	defer cancel()
	for a.setup.Status().Setup != wanted {
		select {
		case <-ctx.Done():
			return
		case <-time.After(setupPoll):
		}
	}
}

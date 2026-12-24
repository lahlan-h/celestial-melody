package mimic

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	statePollInterval = time.Second
	answerPatience    = 5 * time.Second
	// How long a picture stream that ended is left alone before it is asked for again
	streamRetryPause = time.Second

	framePrefix = "data: "
)

// deviceStatus is what the mimic shows of the app's /api/status.
type deviceStatus struct {
	Version string `json:"version"`
	Network struct {
		Internet bool   `json:"internet"`
		Address  string `json:"address"`
		// WiFi is nil while the device is not on a Wi-Fi network.
		WiFi *struct {
			SSID      string `json:"ssid"`
			SignalDBm int    `json:"signal_dbm"`
		} `json:"wifi"`
	} `json:"network"`
	Time struct {
		Now    time.Time `json:"now"`
		Zone   string    `json:"zone"`
		Synced bool      `json:"synced"`
	} `json:"time"`
	Storage struct {
		TotalBytes uint64 `json:"total_bytes"`
		FreeBytes  uint64 `json:"free_bytes"`
		PhotoCount int    `json:"photo_count"`
	} `json:"storage"`
	Display struct {
		Showing    string `json:"showing"`
		Because    string `json:"because"`
		Piece      string `json:"piece"`
		Brightness int    `json:"brightness"`
	} `json:"display"`
	Thermal struct {
		Stage                string `json:"stage"`
		BrightnessCapPercent int    `json:"brightness_cap_percent"`
	} `json:"thermal"`
	Device struct {
		TemperatureCelsius struct {
			// Value is nil when the temperature could not be read.
			Value *float64 `json:"value"`
		} `json:"temperature_celsius"`
	} `json:"device"`
}

// deviceSwitches is what the mimic shows of the app's /api/dev: the switches for what only hardware can do.
type deviceSwitches struct {
	Music       bool `json:"music"`
	StorageFull bool `json:"storage_full"`
	// Setup is never wifi.SetupJoining: the switch knows only whether the set-up is over.
	Setup  wifi.State `json:"setup"`
	Update string     `json:"update"`
}

// deviceState is everything the device said about itself at one moment, or why it said nothing.
type deviceState struct {
	status   deviceStatus
	switches deviceSwitches
	failure  error
}

// device is the app that runs without its hardware, as it answers over HTTP.
type device struct {
	url    string
	client *http.Client
}

// readJSON asks the device for one of its reports.
func (d device) readJSON(ctx context.Context, path string, report any) error {
	ctx, cancel := context.WithTimeout(ctx, answerPatience)
	defer cancel()
	response, err := d.get(ctx, path)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return json.NewDecoder(response.Body).Decode(report)
}

func (d device) get(ctx context.Context, path string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, d.url+path, nil)
	if err != nil {
		return nil, err
	}
	response, err := d.client.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("%s answered %s", path, response.Status)
	}
	return response, nil
}

func (d device) readState(ctx context.Context) deviceState {
	var state deviceState
	state.failure = d.readJSON(ctx, "/api/status", &state.status)
	if state.failure == nil {
		state.failure = d.readJSON(ctx, "/api/dev", &state.switches)
	}
	return state
}

// watchState hands on what the device says about itself, once a poll, until the context ends.
func (d device) watchState(ctx context.Context, states chan<- deviceState) {
	poll := time.NewTicker(statePollInterval)
	defer poll.Stop()
	for {
		select {
		case states <- d.readState(ctx):
		case <-ctx.Done():
			return
		}
		select {
		case <-poll.C:
		case <-ctx.Done():
			return
		}
	}
}

// watchPicture hands on the frames the panel would be sent until the context ends. A stream that ends is asked
// for again, because the device may only be restarting.
func (d device) watchPicture(ctx context.Context, pictures chan<- *frame.Frame) {
	for ctx.Err() == nil {
		// Why a stream ended is not worth a word: the state, which is asked for separately, says when the device is gone
		d.streamPicture(ctx, pictures)
		select {
		case <-time.After(streamRetryPause):
		case <-ctx.Done():
		}
	}
}

// streamPicture reads /api/preview, whose events each carry one frame in base64, until the stream ends.
func (d device) streamPicture(ctx context.Context, pictures chan<- *frame.Frame) error {
	response, err := d.get(ctx, "/api/preview")
	if err != nil {
		return err
	}
	defer response.Body.Close()

	lines := bufio.NewScanner(response.Body)
	for lines.Scan() {
		encoded, isFrame := strings.CutPrefix(lines.Text(), framePrefix)
		if !isFrame {
			continue
		}
		picture := &frame.Frame{}
		// Decode writes past a destination that is too short
		if len(encoded) != base64.StdEncoding.EncodedLen(len(picture.Pix)) {
			return fmt.Errorf("a frame of %d letters of base64", len(encoded))
		}
		if _, err := base64.StdEncoding.Decode(picture.Pix[:], []byte(encoded)); err != nil {
			return err
		}
		select {
		case pictures <- picture:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return lines.Err()
}

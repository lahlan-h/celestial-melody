package mimic

import (
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/thermal"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	megabyte = 1 << 20

	nothing = "—"

	// More lines than the tallest screen has room for
	keptLogLines = 64
	// An entry with a long address in it would otherwise push every other one out
	mostRowsOfALogEntry = 3
)

// describe puts what the device said about itself into lines, the network first. A line that a switch changes
// has the key of that switch.
func describe(state deviceState, dashboardAddress, phoneAddress string) []line {
	if state.failure != nil {
		return append([]line{{text: "The mimic device is not answering:", isWarning: true}},
			warnings(wrap(state.failure.Error(), leastInformationColumns))...)
	}
	status, switches := state.status, state.switches

	network := line{label: "Wi-Fi network", text: "none", isWarning: true}
	signal, address := nothing, nothing
	if joined := status.Network.WiFi; joined != nil {
		network = line{label: "Wi-Fi network", text: joined.SSID}
		address = status.Network.Address
		// The app gives a signal it does not know as 0
		if joined.SignalDBm != 0 {
			signal = fmt.Sprintf("%d dBm", joined.SignalDBm)
		}
	}
	internet := line{key: keyInternet, label: "Internet", text: "reachable"}
	switch {
	// The display notices only when it next asks for the weather or the music and gets no answer
	case switches.Offline && status.Network.Internet:
		internet.text, internet.isWarning = "cut, not noticed yet", true
	case switches.Offline:
		internet.text, internet.isWarning = "cut", true
	case !status.Network.Internet:
		internet.text, internet.isWarning = "not reachable", true
	}
	setup := line{key: keySetup, label: "Set-up", text: "done"}
	if switches.Setup != wifi.SetupDone {
		setup.text, setup.isWarning = "under way", true
	}

	clock := line{key: keyClock, label: "Clock", text: status.Time.Now.Format("2 Jan 2006, 15:04")}
	if !status.Time.Synced {
		clock.text, clock.isWarning = "not set", true
	}
	music := "none"
	if switches.Music {
		music = "playing"
	}

	card := line{key: keyCardFull, label: "Card", text: fmt.Sprintf("%d of %d MB free",
		status.Storage.FreeBytes/megabyte, status.Storage.TotalBytes/megabyte)}
	if switches.StorageFull {
		card.text, card.isWarning = "full", true
	}
	if phoneAddress == "" {
		phoneAddress = nothing
	}

	return []line{
		{},
		network,
		{label: "Signal", text: signal},
		{label: "Address", text: address},
		internet,
		setup,
		{},
		{label: "Showing", text: showing(status)},
		brightness(status),
		{key: keyMusic, label: "Music", text: music},
		clock,
		{label: "Time zone", text: status.Time.Zone},
		{},
		processor(status),
		card,
		{label: "Photos", text: fmt.Sprint(status.Storage.PhotoCount)},
		{label: "Version", text: status.Version},
		{key: keyUpdate, label: "Update", text: switches.Update},
		{},
		{label: "Dashboard", text: dashboardAddress},
		{label: "From a phone", text: phoneAddress},
	}
}

func warnings(texts []string) []line {
	lines := make([]line, len(texts))
	for index, text := range texts {
		lines[index] = line{text: text, isWarning: true}
	}
	return lines
}

// showing says what is on the panel and why, in the app's own words.
func showing(status deviceStatus) string {
	text := status.Display.Showing
	if status.Display.Piece != "" {
		text += ": " + status.Display.Piece
	}
	// A test pattern, the set-up and a special day are their own reasons
	if status.Display.Because != "" && status.Display.Because != status.Display.Showing {
		text += " (" + status.Display.Because + ")"
	}
	return text
}

func brightness(status deviceStatus) line {
	chosen := line{label: "Brightness", text: fmt.Sprintf("%d%%", status.Display.Brightness)}
	if limit := status.Thermal.BrightnessCapPercent; limit < status.Display.Brightness {
		chosen.text += fmt.Sprintf(", held at %d%%", limit)
		chosen.isWarning = true
	}
	return chosen
}

func processor(status deviceStatus) line {
	temperature := "unknown"
	if celsius := status.Device.TemperatureCelsius.Value; celsius != nil {
		temperature = fmt.Sprintf("%.0f °C", *celsius)
	}
	return line{key: keyTemperature, label: "Temperature", text: temperature + ", " + status.Thermal.Stage,
		isWarning: status.Thermal.Stage != thermal.StageNormal}
}

// withLog fills the rows under the lines with the newest of what the device logged, as many as fit.
func withLog(lines []line, logged []string, rows, columns int) []line {
	room := rows - len(lines) - 2
	if room <= 0 || len(logged) == 0 {
		return lines
	}
	var wrapped []string
	for _, entry := range logged {
		wrapped = append(wrapped, wrap(shorten(entry, columns*mostRowsOfALogEntry), columns)...)
	}
	lines = append(lines, line{}, line{label: "Log"})
	for _, text := range wrapped[max(0, len(wrapped)-room):] {
		lines = append(lines, line{text: text})
	}
	return lines
}

// RecentLog keeps the last lines that the device logged, which have no terminal to go to while the mimic is
// drawn on it. It is the writer of the device's logger.
type RecentLog struct {
	mutex sync.Mutex
	lines []string
}

var _ io.Writer = (*RecentLog)(nil)

// Write keeps one entry of a logger, which writes each entry at once.
func (recent *RecentLog) Write(entry []byte) (int, error) {
	recent.mutex.Lock()
	defer recent.mutex.Unlock()
	for text := range strings.Lines(string(entry)) {
		recent.lines = append(recent.lines, strings.TrimSpace(text))
	}
	recent.lines = recent.lines[max(0, len(recent.lines)-keptLogLines):]
	return len(entry), nil
}

// Lines returns what is kept, oldest first.
func (recent *RecentLog) Lines() []string {
	recent.mutex.Lock()
	defer recent.mutex.Unlock()
	return append([]string(nil), recent.lines...)
}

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

// describe puts what the device said about itself into lines, the network first.
func describe(state deviceState, dashboardURL string) []line {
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
	internet := line{label: "Internet", text: "reachable"}
	if !status.Network.Internet {
		internet = line{label: "Internet", text: "not reachable", isWarning: true}
	}
	setup := line{label: "Set-up", text: "done"}
	if switches.Setup != wifi.SetupDone {
		setup = line{label: "Set-up", text: "under way", isWarning: true}
	}

	clock := line{label: "Clock", text: status.Time.Now.Format("Mon 2 Jan 2006, 15:04")}
	if !status.Time.Synced {
		clock = line{label: "Clock", text: "not set", isWarning: true}
	}
	music := "none"
	if switches.Music {
		music = "playing"
	}

	card := line{label: "Card", text: fmt.Sprintf("%d MB free of %d MB",
		status.Storage.FreeBytes/megabyte, status.Storage.TotalBytes/megabyte)}
	if switches.StorageFull {
		card.text, card.isWarning = "full", true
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
		{label: "Music", text: music},
		clock,
		{label: "Time zone", text: status.Time.Zone},
		{},
		processor(status),
		card,
		{label: "Photos", text: fmt.Sprint(status.Storage.PhotoCount)},
		{label: "Version", text: status.Version},
		{label: "Update", text: switches.Update},
		{},
		{label: "Dashboard", text: dashboardURL},
		{label: "Switches", text: "Settings, Preview"},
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
	return line{label: "Processor", text: temperature + ", " + status.Thermal.Stage,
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

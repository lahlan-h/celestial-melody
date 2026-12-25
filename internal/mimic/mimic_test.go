package mimic

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lahlan-h/celestial-melody/internal/app"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

var styling = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// plain returns what a terminal would show of a text: the letters without their colours.
func plain(drawn string) string { return styling.ReplaceAllString(drawn, "") }

// fakeWindow is a terminal of a fixed size that keeps everything drawn on it.
type fakeWindow struct {
	columns, rows int

	mutex sync.Mutex
	drawn bytes.Buffer
}

func (window *fakeWindow) Write(drawn []byte) (int, error) {
	window.mutex.Lock()
	defer window.mutex.Unlock()
	return window.drawn.Write(drawn)
}

func (window *fakeWindow) Size() (columns, rows int, err error) {
	return window.columns, window.rows, nil
}

// everything returns all that was drawn, colours included.
func (window *fakeWindow) everything() string {
	window.mutex.Lock()
	defer window.mutex.Unlock()
	return window.drawn.String()
}

func TestAWindowThatFitsIsFilledWithRowsOfItsWidth(t *testing.T) {
	for _, columns := range []int{LeastColumns, 120, mostColumns, 300} {
		screen := compose(columns, LeastRows+10, &frame.Frame{}, []line{{label: "Wi-Fi network", text: "Home"}})
		if len(screen) != LeastRows {
			t.Fatalf("%d columns: %d rows, want %d", columns, len(screen), LeastRows)
		}
		for row, drawn := range screen {
			if width := utf8.RuneCountInString(plain(drawn)); width != min(columns, mostColumns) {
				t.Errorf("%d columns: row %d is %d wide: %q", columns, row, width, plain(drawn))
			}
		}
		if !strings.Contains(plain(screen[1]), "  Wi-Fi network Home") {
			t.Errorf("%d columns: the first line of the state is missing from %q", columns, plain(screen[1]))
		}
	}
}

func TestAWindowThatIsTooSmallIsToldHowLargeItHasToBe(t *testing.T) {
	for name, size := range map[string][2]int{
		"too narrow": {LeastColumns - 1, LeastRows}, "too short": {LeastColumns, LeastRows - 1},
	} {
		screen := compose(size[0], size[1], &frame.Frame{}, nil)
		if len(screen) != 1 || !strings.Contains(screen[0], "108 columns by 36 rows") {
			t.Errorf("%s: got %q, want the size the mimic needs", name, screen)
		}
	}
}

func TestOneRowOfTheTerminalCarriesTwoRowsOfThePanel(t *testing.T) {
	picture := &frame.Frame{}
	for x := range frame.Width {
		picture.Set(x, 2, frame.Color{R: 255, G: 128})
		picture.Set(x, 3, frame.Color{B: 64})
	}

	// The colours are named once, because every pixel of the row has them
	want := "\x1b[38;2;255;128;0;48;2;0;0;64m" + strings.Repeat(upperHalfBlock, frame.Width) + styleReset
	if drawn := pictureRow(picture, 1); drawn != want {
		t.Errorf("got %q, want %q", drawn, want)
	}
}

func TestADeviceWithoutWiFiIsDescribedWithWarnings(t *testing.T) {
	state := deviceState{}
	state.status.Network.Internet = true
	state.status.Time.Synced = true
	state.status.Thermal.Stage = "normal"
	state.status.Thermal.BrightnessCapPercent = 100
	state.switches.Setup = "needed"

	warned := map[string]string{}
	for _, described := range describe(state, "localhost:8080", "") {
		if described.isWarning {
			warned[described.label] = described.text
		}
	}
	if len(warned) != 2 || warned["Wi-Fi network"] != "none" || warned["Set-up"] != "under way" {
		t.Errorf("warnings %v, want the missing network and the set-up alone", warned)
	}
}

func TestADeviceThatDoesNotAnswerIsDescribedWithTheReason(t *testing.T) {
	lines := describe(deviceState{failure: errors.New("connection refused")}, "localhost:8080", "")
	if len(lines) != 2 || !lines[1].isWarning || lines[1].text != "connection refused" {
		t.Errorf("got %+v, want the reason as a warning", lines)
	}
}

func TestTheLogTakesTheRowsThatAreLeftWithItsNewestEntries(t *testing.T) {
	state := []line{{label: "Wi-Fi network", text: "Home"}}
	// Three rows are left under the state: an empty one, the heading and one entry
	lines := withLog(state, []string{"the oldest", "the newest"}, 4, 40)
	if len(lines) != 4 || lines[2].label != "Log" || lines[3].text != "the newest" {
		t.Errorf("got %+v, want the state, a gap, the heading and the newest entry", lines)
	}

	long := strings.Repeat("a long address ", 20)
	lines = withLog(state, []string{long}, 20, 40)
	if entry := lines[3:]; len(entry) != mostRowsOfALogEntry || !strings.HasSuffix(entry[2].text, "…") {
		t.Errorf("a long entry took %d rows ending in %q, want %d that say there was more", len(entry),
			entry[len(entry)-1].text, mostRowsOfALogEntry)
	}

	if lines := withLog(state, nil, 20, 40); len(lines) != 1 {
		t.Errorf("a device that logged nothing got %d lines, want its state alone", len(lines))
	}
}

func TestTheRecentLogKeepsTheLastEntries(t *testing.T) {
	recent := &RecentLog{}
	logger := log.New(recent, "", 0)
	for entry := range keptLogLines + 5 {
		logger.Printf("entry %d", entry)
	}

	lines := recent.Lines()
	if len(lines) != keptLogLines || lines[0] != "entry 5" || lines[len(lines)-1] != "entry 68" {
		t.Errorf("kept %d lines from %q to %q, want the last %d", len(lines), lines[0], lines[len(lines)-1],
			keptLogLines)
	}
}

// startApp runs the app without hardware, as the mimic command does, and returns where it answers.
func startApp(t *testing.T, ctx context.Context) string {
	t.Helper()
	directory := t.TempDir()
	// A preview that has been used before looks nothing up on the internet
	if err := os.WriteFile(filepath.Join(directory, "settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	program, err := app.New(app.Config{
		Version: "1.2.3", Dev: true, DataDirectory: directory, Port: listener.Addr().(*net.TCPAddr).Port,
		Getenv: func(string) string { return "" }, Transport: http.DefaultTransport,
		Log: log.New(io.Discard, "", 0),
	})
	if err != nil {
		t.Fatal(err)
	}

	stopped := make(chan error, 1)
	go func() { stopped <- program.Run(ctx, listener) }()
	t.Cleanup(func() {
		if err := <-stopped; err != nil {
			t.Errorf("the app stopped with %v", err)
		}
	})
	return "http://" + listener.Addr().String()
}

// drawnLine is a line of the device's state as the window shows it.
func drawnLine(key, label, text string) string {
	return fit(key, keyColumns) + fit(label, labelColumns) + text
}

// waitUntilDrawn waits until the window has shown every text, and a picture that is not dark.
func waitUntilDrawn(t *testing.T, window *fakeWindow, wanted ...string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		drawn := window.everything()
		missing := ""
		for _, text := range wanted {
			if !strings.Contains(plain(drawn), text) {
				missing = text
			}
		}
		// A dark panel is drawn with every half block black, so a lit one names another colour
		isLit := regexp.MustCompile(`38;2;[1-9]`).MatchString(drawn)
		if missing == "" && isLit {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the window never showed %q (picture lit: %v)", missing, isLit)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestTheMimicDrawsTheRealAppAndItsKeysTurnTheSwitches(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	window := &fakeWindow{columns: 120, rows: 40}
	keyboard, keys := io.Pipe()
	recent := &RecentLog{}
	recent.Write([]byte("something the device logged\n"))

	config := Config{
		DeviceURL: startApp(t, ctx), DashboardAddress: "localhost:8080", PhoneAddress: "192.168.1.7:8080",
		Window: window, Keys: keyboard, Log: recent,
	}
	finished := make(chan error, 1)
	go func() { finished <- Run(ctx, config) }()

	// The app's own words: a change of its API that the mimic does not follow fails here
	waitUntilDrawn(t, window,
		drawnLine("", "Wi-Fi network", "Preview Wi-Fi"), drawnLine("", "Signal", "-55 dBm"),
		drawnLine("", "Address", "192.168.1.20"), drawnLine("i", "Internet", "reachable"),
		drawnLine("w", "Set-up", "done"), drawnLine("m", "Music", "none"),
		drawnLine("t", "Temperature", "48 °C, normal"), drawnLine("f", "Card", "1800 of 2048 MB free"),
		drawnLine("", "Version", "1.2.3"), drawnLine("u", "Update", "none"),
		drawnLine("", "Dashboard", "localhost:8080"), drawnLine("", "From a phone", "192.168.1.7:8080"),
		"something the device logged")

	// A key that is none comes first, and changes nothing
	if _, err := keys.Write([]byte("xmtfucw")); err != nil {
		t.Fatal(err)
	}
	waitUntilDrawn(t, window,
		drawnLine("m", "Music", "playing"), drawnLine("t", "Temperature", "76 °C, dimming"),
		drawnLine("f", "Card", "full"), drawnLine("u", "Update", "available"), drawnLine("c", "Clock", "not set"),
		drawnLine("w", "Set-up", "under way"), drawnLine("", "Wi-Fi network", "none"))
	if logged := strings.Join(recent.Lines(), "\n"); strings.Contains(logged, "changed nothing") {
		t.Errorf("a key was refused: %s", logged)
	}

	if _, err := keys.Write([]byte{keyQuit}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-finished:
		if err != nil {
			t.Errorf("the mimic stopped with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the mimic did not stop at the key to quit")
	}
}

func TestTheMimicStopsWhenToldTo(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	keyboard, _ := io.Pipe()
	config := Config{
		DeviceURL: startApp(t, ctx), DashboardAddress: "localhost:8080",
		Window: &fakeWindow{columns: 120, rows: 40}, Keys: keyboard, Log: &RecentLog{},
	}
	finished := make(chan error, 1)
	go func() { finished <- Run(ctx, config) }()

	time.Sleep(300 * time.Millisecond)
	stop()
	select {
	case err := <-finished:
		if err != nil {
			t.Errorf("the mimic stopped with %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the mimic did not stop")
	}
}

func TestAKeyTurnsItsSwitchFromWhereItStands(t *testing.T) {
	type change = map[string]any
	for name, test := range map[string]struct {
		key  byte
		now  deviceSwitches
		want change
	}{
		"the internet is cut":         {keyInternet, deviceSwitches{}, change{"offline": true}},
		"the internet comes back":     {keyInternet, deviceSwitches{Offline: true}, change{"offline": false}},
		"the set-up begins":           {keySetup, deviceSwitches{Setup: "done"}, change{"setup": wifi.SetupNeeded}},
		"the set-up ends":             {keySetup, deviceSwitches{Setup: "needed"}, change{"setup": wifi.SetupDone}},
		"the clock loses its time":    {keyClock, deviceSwitches{ClockSynced: true}, change{"clock_synced": false}},
		"the processor warms":         {keyTemperature, deviceSwitches{TemperatureC: 48}, change{"temperature_c": 76.0}},
		"the hottest processor cools": {keyTemperature, deviceSwitches{TemperatureC: 85}, change{"temperature_c": 48.0}},
		"another temperature is reset": {keyTemperature, deviceSwitches{TemperatureC: 60},
			change{"temperature_c": 48.0}},
		"a failed update is forgotten": {keyUpdate, deviceSwitches{Update: "failed"}, change{"update": "none"}},
		"a key that is none":           {'x', deviceSwitches{}, nil},
	} {
		if got := turned(test.key, test.now); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

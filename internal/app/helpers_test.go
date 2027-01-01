package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

const (
	testVersion = "9.8.7"
	// Long enough for a loaded test machine, short enough that a real failure is not a long wait
	patience = 10 * time.Second
)

var panelHello = panelclient.Hello{RefreshHz: 150, RefreshesPerFrame: 5, Width: 64, Height: 64}

// fakeUpdater answers as the updater would, with whatever the test last told it to, and records what
// it was asked.
type fakeUpdater struct {
	*httptest.Server

	mutex    sync.Mutex
	code     int
	body     string
	requests []*http.Request
}

func newFakeUpdater(t *testing.T) *fakeUpdater {
	fake := &fakeUpdater{code: http.StatusOK, body: `{"version":"9.8.7","phase":"idle","data_usable":true}`}
	answer := func(response http.ResponseWriter, request *http.Request) {
		fake.mutex.Lock()
		defer fake.mutex.Unlock()
		fake.requests = append(fake.requests, request)
		response.WriteHeader(fake.code)
		io.WriteString(response, fake.body)
	}
	fake.Server = httptest.NewServer(http.HandlerFunc(answer))
	t.Cleanup(fake.Close)
	return fake
}

func (fake *fakeUpdater) answer(code int, body string) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	fake.code, fake.body = code, body
}

func (fake *fakeUpdater) asked() []*http.Request {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return append([]*http.Request(nil), fake.requests...)
}

// lastPost is the newest request that asked the updater to do something. The app also reads the
// updater's status by itself, so the newest request of all may be one of those.
func (fake *fakeUpdater) lastPost() *http.Request {
	asked := fake.asked()
	for at := len(asked) - 1; at >= 0; at-- {
		if asked[at].Method == http.MethodPost {
			return asked[at]
		}
	}
	return nil
}

// running is an app serving on a local port, with a fake panel and a fake updater beside it.
type running struct {
	t       *testing.T
	app     *App
	address string
	panel   *panelclient.FakePanel
	updater *fakeUpdater
	log     *bytes.Buffer
}

// startApp runs an app until the test ends. The panel exists but is not started, as on a device
// whose panel process has not come up yet. adjust may change the app before it runs.
func startApp(t *testing.T, dev bool, adjust func(a *App)) *running {
	t.Helper()
	return startAppIn(t, t.TempDir(), dev, adjust)
}

func startAppIn(t *testing.T, dataDirectory string, dev bool, adjust func(a *App)) *running {
	t.Helper()
	config := Config{Dev: dev, DataDirectory: dataDirectory}
	if dev {
		notNew(t, dataDirectory)
	}
	return startConfigured(t, config, adjust)
}

// notNew keeps a preview from furnishing itself, which only a new one does.
func notNew(t *testing.T, dataDirectory string) {
	t.Helper()
	// Where even this cannot be written nothing is furnished either
	os.WriteFile(filepath.Join(dataDirectory, settings.FileName), []byte("{}"), 0o644)
}

// startConfigured runs an app with what the configuration leaves out filled in: a fake panel, a fake updater
// and no internet.
func startConfigured(t *testing.T, config Config, adjust func(a *App)) *running {
	t.Helper()

	panel, err := panelclient.NewFakePanel(panelHello)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { panel.Close() })

	r := &running{t: t, panel: panel, updater: newFakeUpdater(t), log: &bytes.Buffer{}}
	config.Version = testVersion
	config.PanelSocket = panel.SocketPath()
	config.UpdaterURL = r.updater.URL
	config.Port = 80
	config.Log = log.New(&lockedWriter{buffer: r.log}, "", 0)
	if config.Getenv == nil {
		config.Getenv = func(string) string { return "" }
	}
	if config.Transport == nil {
		config.Transport = noInternet
	}
	r.app, err = New(config)
	if err != nil {
		t.Fatal(err)
	}
	if adjust != nil {
		adjust(r.app)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	r.address = listener.Addr().String()

	ctx, stop := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() { finished <- r.app.Run(ctx, listener) }()
	t.Cleanup(func() {
		stop()
		select {
		case err := <-finished:
			if err != nil {
				t.Errorf("the app stopped with %v, want a clean stop", err)
			}
		case <-time.After(patience):
			t.Error("the app did not stop when told to")
		}
	})
	return r
}

// roundTripper answers requests to the internet.
type roundTripper func(request *http.Request) (*http.Response, error)

func (answer roundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return answer(request)
}

var noInternet = roundTripper(func(*http.Request) (*http.Response, error) {
	return nil, errors.New("tests have no internet")
})

type lockedWriter struct {
	mutex  sync.Mutex
	buffer *bytes.Buffer
}

func (writer *lockedWriter) Write(content []byte) (int, error) {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()
	return writer.buffer.Write(content)
}

// get fetches a page of the app and returns its status code and body.
func (r *running) get(path string) (int, []byte) {
	r.t.Helper()
	response, err := http.Get("http://" + r.address + path)
	if err != nil {
		r.t.Fatalf("GET %s: %v", path, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		r.t.Fatalf("GET %s: %v", path, err)
	}
	return response.StatusCode, body
}

// post sends a state-changing request the way the pages do.
func (r *running) post(path, body string) (int, map[string]any) {
	r.t.Helper()
	return r.change(http.MethodPost, path, body)
}

func (r *running) change(method, path, body string) (int, map[string]any) {
	r.t.Helper()
	return r.send(changing(r.t, method, "http://"+r.address+path, body))
}

// changing is a request that passes the guard.
func changing(t *testing.T, method, address, body string) *http.Request {
	t.Helper()
	request, err := http.NewRequest(method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Celestial", "1")
	request.Header.Set("Content-Type", "application/json")
	return request
}

// asking is a question that passes the guard, as the dashboard puts one.
func asking(path string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.Header.Set("X-Celestial", "1")
	return request
}

// ask puts a request to the app as it arrives from a phone, which unlike this machine has to unlock.
func (r *running) ask(request *http.Request) *httptest.ResponseRecorder {
	request.RemoteAddr = "192.168.1.50:40000"
	if request.Host == "" || request.Host == "example.com" {
		request.Host = "192.168.1.20"
	}
	answer := httptest.NewRecorder()
	r.app.Handler().ServeHTTP(answer, request)
	return answer
}

func (r *running) send(request *http.Request) (int, map[string]any) {
	r.t.Helper()
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		r.t.Fatalf("%s %s: %v", request.Method, request.URL.Path, err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	var body map[string]any
	json.Unmarshal(raw, &body)
	return response.StatusCode, body
}

func (r *running) health() health {
	r.t.Helper()
	code, body := r.get("/healthz")
	if code != http.StatusOK {
		r.t.Fatalf("/healthz answered %d: %s", code, body)
	}
	var report health
	if err := json.Unmarshal(body, &report); err != nil {
		r.t.Fatalf("/healthz answered %s: %v", body, err)
	}
	return report
}

// status returns /api/status as generic JSON, which is how a page sees it.
func (r *running) status() map[string]any {
	r.t.Helper()
	code, body := r.get("/api/status")
	if code != http.StatusOK {
		r.t.Fatalf("/api/status answered %d: %s", code, body)
	}
	var report map[string]any
	if err := json.Unmarshal(body, &report); err != nil {
		r.t.Fatalf("/api/status answered %s: %v", body, err)
	}
	return report
}

// eventually waits until the health check satisfies the condition.
func (r *running) eventually(what string, condition func(report health) bool) health {
	r.t.Helper()
	deadline := time.Now().Add(patience)
	for {
		report := r.health()
		if condition(report) {
			return report
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("never saw %s; the last health check was %+v", what, report)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// statusBecomes waits until a section of the status satisfies the condition.
func (r *running) statusBecomes(what, section string, condition func(part map[string]any) bool) {
	r.t.Helper()
	deadline := time.Now().Add(patience)
	for {
		part := r.status()[section].(map[string]any)
		if condition(part) {
			return
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("never saw %s; the last %s was %v", what, section, part)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// connectPanel starts the fake panel asking for frames and waits until the app has answered one.
func (r *running) connectPanel() {
	r.t.Helper()
	if err := r.panel.Start(); err != nil {
		r.t.Fatal(err)
	}
	if err := r.panel.StartTicks(30); err != nil {
		r.t.Fatal(err)
	}
	r.eventually("a connected, lit panel", func(report health) bool {
		return report.Ready && report.Panel.Connected && report.Panel.Lit
	})
}

// hotDevice is a Pi well past the temperature at which the panel is switched off.
type hotDevice struct{}

func (hotDevice) Temperature() device.Reading[float64] { return device.Of(85.0) }

func (hotDevice) Snapshot() device.Snapshot {
	return device.Snapshot{TemperatureCelsius: device.Of(85.0)}
}

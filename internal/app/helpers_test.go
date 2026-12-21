package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/panelclient"
)

const (
	testVersion = "9.8.7"
	// Long enough for a loaded test machine, short enough that a real failure is not a long wait
	patience = 5 * time.Second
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
	fake := &fakeUpdater{code: http.StatusOK, body: `{"version":"9.8.7","phase":"idle"}`}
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

	panel, err := panelclient.NewFakePanel(panelHello)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { panel.Close() })

	r := &running{t: t, panel: panel, updater: newFakeUpdater(t), log: &bytes.Buffer{}}
	r.app, err = New(Config{
		Version:       testVersion,
		Dev:           dev,
		DataDirectory: dataDirectory,
		PanelSocket:   panel.SocketPath(),
		UpdaterURL:    r.updater.URL,
		Log:           log.New(&lockedWriter{buffer: r.log}, "", 0),
	})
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

// post sends a state-changing request the way the console page does.
func (r *running) post(path, body string) (int, map[string]any) {
	r.t.Helper()
	request, err := http.NewRequest(http.MethodPost, "http://"+r.address+path, strings.NewReader(body))
	if err != nil {
		r.t.Fatal(err)
	}
	request.Header.Set("X-Celestial", "1")
	request.Header.Set("Content-Type", "application/json")
	return r.send(request)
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

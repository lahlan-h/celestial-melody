package update_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

const (
	repository = "celestial/melody"
	// What a device's device.env would say, with the registry's address overridden for the test
	updateImage = "registry.test/" + repository
	channel     = "stable"

	// How systemd treats a stuck unit when a generation stops
	stopLimit = 5 * time.Second
)

// device is a Pi without the Pi: the directories of a provisioned device under one temporary
// directory, the real programs, and a stand-in for systemd that follows the units in device/units.
//
// The stand-in keeps what matters to an update: a generation is `selector select` followed by the
// panel, the app and the updater from /run/celestial/current; each is restarted when it exits; one
// that reaches its start limit triggers `selector fallback <unit>`; and `systemctl restart
// celestial-select.service`, as the selector calls it, stops the three and starts a new generation.
type device struct {
	t    *testing.T
	root string
	// madeWith is the version of the factory release.
	madeWith string
	data     string
	run      string
	selector string
	registry *registrytest.Registry

	appURL     string
	updaterURL string

	// events is the stand-in systemd's queue: everything that changes a unit goes through it, so
	// one goroutine owns the units
	events      chan event
	generations atomic.Int32
	units       map[string]*unit
	generation  int

	log *journal

	mutex         sync.Mutex
	notifications []string
}

type event struct {
	kind       string
	unit       string
	generation int
	done       chan struct{}
}

// unit is one of the three services, with the limits its unit file sets.
type unit struct {
	name        string
	arguments   []string
	environment []string
	// burst is StartLimitBurst; the delay stands for RestartSec, shortened so that a test of a
	// crash loop takes seconds
	burst        int
	restartDelay time.Duration

	starts  int
	process *process
}

type process struct {
	command *exec.Cmd
	exited  chan struct{}
}

// journal collects what every program says, for the log of a failed test.
type journal struct {
	mutex sync.Mutex
	lines bytes.Buffer
}

func (j *journal) writer(prefix string) io.Writer { return &journalWriter{journal: j, prefix: prefix} }

func (j *journal) printf(format string, arguments ...any) {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	fmt.Fprintf(&j.lines, "[systemd] "+format+"\n", arguments...)
}

func (j *journal) String() string {
	j.mutex.Lock()
	defer j.mutex.Unlock()
	return j.lines.String()
}

type journalWriter struct {
	journal *journal
	prefix  string
}

func (w *journalWriter) Write(content []byte) (int, error) {
	w.journal.mutex.Lock()
	defer w.journal.mutex.Unlock()
	for _, line := range strings.Split(strings.TrimRight(string(content), "\n"), "\n") {
		fmt.Fprintf(&w.journal.lines, "[%s] %s\n", w.prefix, line)
	}
	return len(content), nil
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func writeFile(t *testing.T, path, content string, permissions os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), permissions); err != nil {
		t.Fatal(err)
	}
}

// newDevice is a device whose factory release is this source's programs.
func newDevice(t *testing.T) *device {
	t.Helper()
	return provision(t, buildPrograms(t), factoryVersion)
}

// provision lays out a provisioned device whose factory release and selector are the real programs of that
// version, with its own registry, and does not start it.
func provision(t *testing.T, built programs, version string) *device {
	t.Helper()

	// Short, because the panel's socket lives under it and a socket path may be about 100 bytes
	root, err := os.MkdirTemp("", "pi-")
	if err != nil {
		t.Fatal(err)
	}
	d := &device{
		t:        t,
		root:     root,
		madeWith: version,
		data:     filepath.Join(root, "data"),
		run:      filepath.Join(root, "run"),
		selector: filepath.Join(root, "selector"),
		registry: registrytest.New(t, repository),
		events:   make(chan event, 1024),
		log:      &journal{},
	}
	factory := filepath.Join(root, "factory")
	for _, directory := range []string{d.run, factory, filepath.Join(d.data, "releases"),
		filepath.Join(d.data, "state"), filepath.Join(d.data, "app")} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	for name, content := range built.factoryFiles(version) {
		writeFile(t, filepath.Join(factory, name), content, 0o755)
	}
	writeFile(t, filepath.Join(factory, bundle.VersionName), version+"\n", 0o644)
	if err := bundle.WriteManifest(factory); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(factory, bundle.DigestName), "factory\n", 0o644)

	// systemctl, as the selector runs it: every call becomes a line for the stand-in systemd
	requests := filepath.Join(root, "systemctl-requests")
	if err := syscall.Mkfifo(requests, 0o600); err != nil {
		t.Fatal(err)
	}
	systemctl := filepath.Join(root, "systemctl")
	writeFile(t, systemctl, "#!/bin/sh\necho \"$*\" > "+requests+"\n", 0o755)

	// The updater passes the selector only --data and --run, since on a device the other flags have
	// their defaults. Here the wrapper supplies them. It also lets a test stop time at the moment the
	// updater has renamed a release into place and is about to ask for the switch.
	held := filepath.Join(root, "hold-switch")
	writeFile(t, d.selector, `#!/bin/sh
for argument in "$@"; do
  if [ "$argument" = switch ] && [ -e `+held+` ]; then
    echo $$ > `+filepath.Join(root, "switch-reached")+`
    exec /bin/sleep 3600
  fi
done
exec `+built.selector[version]+` --factory=`+factory+` --systemctl=`+systemctl+
		` --require-mount=false --fallback-wait=1s "$@"
`, 0o755)

	appPort, updaterPort := freePort(t), freePort(t)
	d.appURL = "http://127.0.0.1:" + strconv.Itoa(appPort)
	d.updaterURL = "http://127.0.0.1:" + strconv.Itoa(updaterPort)
	notifySocket := filepath.Join(root, "notify.sock")
	path := "PATH=/usr/sbin:/usr/bin:/sbin:/bin"

	d.units = map[string]*unit{
		"panel": {
			name:        "panel",
			arguments:   []string{"--simulate", "--socket=" + filepath.Join(d.run, "panel.sock")},
			environment: []string{path},
			burst:       10, restartDelay: 200 * time.Millisecond,
		},
		"app": {
			name: "app",
			arguments: []string{"--data=" + filepath.Join(d.data, "app"),
				"--listen=:" + strconv.Itoa(appPort),
				"--panel-socket=" + filepath.Join(d.run, "panel.sock"), "--updater-url=" + d.updaterURL},
			environment: []string{path, "NOTIFY_SOCKET=" + notifySocket, "WATCHDOG_USEC=4000000"},
			burst:       5, restartDelay: 200 * time.Millisecond,
		},
		"updater": {
			name: "updater",
			arguments: []string{"serve", "--listen=:" + strconv.Itoa(updaterPort), "--data=" + d.data,
				"--run=" + d.run, "--selector=" + d.selector, "--app-url=" + d.appURL},
			environment: []string{path, "CELESTIAL_UPDATE_IMAGE=" + updateImage,
				"CELESTIAL_UPDATE_CHANNEL=" + channel, "CELESTIAL_REGISTRY_URL=" + d.registry.URL},
			burst: 5, restartDelay: 200 * time.Millisecond,
		},
	}

	d.listenForNotifications(notifySocket)
	d.listenForSystemctl(requests)
	go d.superviseUnits()

	t.Cleanup(func() {
		d.ask("shutdown")
		if t.Failed() {
			t.Logf("what the device's programs said:\n%s", d.log)
		}
		os.RemoveAll(root)
	})
	return d
}

// listenForNotifications is systemd's notification socket: it records what the app reports.
func (d *device) listenForNotifications(path string) {
	d.t.Helper()
	socket, err := net.ListenUnixgram("unixgram", &net.UnixAddr{Name: path, Net: "unixgram"})
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(func() { socket.Close() })
	go func() {
		buffer := make([]byte, 256)
		for {
			length, err := socket.Read(buffer)
			if err != nil {
				return
			}
			d.mutex.Lock()
			d.notifications = append(d.notifications, string(buffer[:length]))
			d.mutex.Unlock()
		}
	}()
}

func (d *device) notified(message string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	for _, notification := range d.notifications {
		if notification == message {
			return true
		}
	}
	return false
}

// listenForSystemctl turns the systemctl calls of the selector into events.
func (d *device) listenForSystemctl(path string) {
	d.t.Helper()
	// Open for writing as well, so that the pipe never reports its end between two calls
	requests, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(func() { requests.Close() })
	go func() {
		lines := bufio.NewScanner(requests)
		for lines.Scan() {
			d.log.printf("systemctl %s", lines.Text())
			switch lines.Text() {
			case "reset-failed celestial-*":
				d.events <- event{kind: "reset-failed"}
			case "restart --no-block celestial-select.service":
				d.events <- event{kind: "generation"}
			default:
				d.t.Errorf("systemctl was called with %q, which no unit of this test stands for", lines.Text())
			}
		}
	}()
}

// ask puts an event in the stand-in systemd's queue and waits until it has been dealt with.
func (d *device) ask(kind string) {
	done := make(chan struct{})
	d.events <- event{kind: kind, done: done}
	<-done
}

// boot starts the device: the first generation after power comes on.
func (d *device) boot() { d.ask("generation") }

// cutPower stops everything at once, as pulling the plug does, and loses /run with it, which is a
// filesystem in memory.
func (d *device) cutPower() { d.ask("power-cut") }

// stopWhereItStands holds a process as a deadlock would, and returns once it stands still. The signal only asks for
// that: the process goes on, and answers, until the kernel has stopped the last of its threads.
func stopWhereItStands(process *os.Process) error {
	if err := process.Signal(syscall.SIGSTOP); err != nil {
		return err
	}
	for {
		var status syscall.WaitStatus
		_, err := syscall.Wait4(process.Pid, &status, syscall.WUNTRACED, nil)
		switch {
		case err == syscall.EINTR:
			continue
		case err == nil && !status.Stopped():
			return fmt.Errorf("it ended instead")
		}
		return err
	}
}

func (d *device) superviseUnits() {
	for e := range d.events {
		switch e.kind {
		case "reset-failed":
			for _, u := range d.units {
				u.starts = 0
			}

		case "generation":
			d.startGeneration()

		case "exited":
			u := d.units[e.unit]
			if e.generation != d.generation {
				continue
			}
			u.process = nil
			if u.starts >= u.burst {
				d.log.printf("celestial-%s.service reached its start limit of %d", u.name, u.burst)
				// OnFailure=celestial-fallback@%n.service
				go d.runSelector("fallback", "celestial-"+u.name+".service")
				continue
			}
			generation := d.generation
			time.AfterFunc(u.restartDelay, func() {
				d.events <- event{kind: "start", unit: u.name, generation: generation}
			})

		case "start":
			if e.generation == d.generation {
				d.startUnit(d.units[e.unit])
			}

		case "hang-app":
			if err := stopWhereItStands(d.units["app"].process.command.Process); err != nil {
				d.t.Errorf("the app could not be stopped where it stands: %v", err)
			}

		case "power-cut", "shutdown":
			d.generation++
			d.stopUnits(syscall.SIGKILL)
			d.killHeldSelector()
			if e.kind == "power-cut" {
				d.emptyRunDirectory()
				for _, u := range d.units {
					u.starts = 0
				}
			}
		}
		if e.done != nil {
			close(e.done)
		}
		if e.kind == "shutdown" {
			return
		}
	}
}

func (d *device) startGeneration() {
	d.stopUnits(syscall.SIGTERM)
	d.generation++
	d.generations.Add(1)
	d.log.printf("generation %d", d.generation)

	// As device/helpers/select-generation does: the last generation's choice is never read as this one's
	os.Remove(filepath.Join(d.run, "select.json"))
	if _, err := d.runSelector("select"); err != nil {
		d.t.Errorf("selector select failed: %v", err)
		return
	}
	for _, name := range []string{"panel", "app", "updater"} {
		d.startUnit(d.units[name])
	}
}

func (d *device) startUnit(u *unit) {
	u.starts++
	command := exec.Command(filepath.Join(d.run, "current", u.name), u.arguments...)
	command.Env = u.environment
	output := d.log.writer(fmt.Sprintf("%s, generation %d", u.name, d.generation))
	command.Stdout, command.Stderr = output, output

	started := &process{command: command, exited: make(chan struct{})}
	generation := d.generation
	if err := command.Start(); err != nil {
		d.log.printf("celestial-%s.service could not start: %v", u.name, err)
		close(started.exited)
		d.events <- event{kind: "exited", unit: u.name, generation: generation}
		return
	}
	u.process = started
	go func() {
		err := command.Wait()
		d.log.printf("celestial-%s.service of generation %d exited: %v", u.name, generation, err)
		close(started.exited)
		d.events <- event{kind: "exited", unit: u.name, generation: generation}
	}()
}

func (d *device) stopUnits(signal syscall.Signal) {
	for _, u := range d.units {
		if u.process != nil {
			u.process.command.Process.Signal(signal)
		}
	}
	for _, u := range d.units {
		if u.process == nil {
			continue
		}
		select {
		case <-u.process.exited:
			if signal == syscall.SIGTERM && !stoppedCleanly(u.process.command.ProcessState) {
				d.t.Errorf("celestial-%s.service ended with %q when its generation was stopped; systemd would "+
					"call that a failure and run `selector fallback` against the NEXT generation", u.name,
					u.process.command.ProcessState)
			}
		case <-time.After(stopLimit):
			d.t.Errorf("celestial-%s.service was still running %v after SIGTERM; systemd would kill it, call "+
				"that a failure and run `selector fallback` against the NEXT generation", u.name, stopLimit)
			u.process.command.Process.Kill()
			<-u.process.exited
		}
		u.process = nil
	}
}

// stoppedCleanly reports whether systemd would count the end of a stopped service as a success: exit
// status 0, or death by the SIGTERM it sent.
func stoppedCleanly(state *os.ProcessState) bool {
	if state.Success() {
		return true
	}
	status, isUnix := state.Sys().(syscall.WaitStatus)
	return isUnix && status.Signaled() && status.Signal() == syscall.SIGTERM
}

// killHeldSelector ends a selector that a test stopped at the switch. The updater starts the
// selector in a process group of its own, so killing the updater does not reach it.
func (d *device) killHeldSelector() {
	content, err := os.ReadFile(filepath.Join(d.root, "switch-reached"))
	if err != nil {
		return
	}
	if held, err := strconv.Atoi(strings.TrimSpace(string(content))); err == nil {
		syscall.Kill(held, syscall.SIGKILL)
	}
}

func (d *device) emptyRunDirectory() {
	entries, err := os.ReadDir(d.run)
	if err != nil {
		d.t.Errorf("read %s: %v", d.run, err)
	}
	for _, entry := range entries {
		os.RemoveAll(filepath.Join(d.run, entry.Name()))
	}
}

// runSelector runs one verb of the real selector, the way the units and the updater do.
func (d *device) runSelector(arguments ...string) (stdout string, err error) {
	flags := []string{"--data=" + d.data, "--run=" + d.run}
	command := exec.Command(d.selector, append(flags, arguments...)...)
	var out bytes.Buffer
	command.Stdout = &out
	command.Stderr = d.log.writer("selector " + arguments[0])
	err = command.Run()
	return out.String(), err
}

// selectorState is `selector status`, as far as these tests look at it.
type selectorState struct {
	Current  string   `json:"current"`
	Previous string   `json:"previous"`
	Pending  string   `json:"pending"`
	Bad      []string `json:"bad"`
	Running  *struct {
		ID   string `json:"id"`
		Slot string `json:"slot"`
	} `json:"running"`
}

func (d *device) selectorState() selectorState {
	d.t.Helper()
	printed, err := d.runSelector("status")
	if err != nil {
		d.t.Fatalf("selector status: %v", err)
	}
	var state selectorState
	if err := json.Unmarshal([]byte(printed), &state); err != nil {
		d.t.Fatalf("selector status printed %q: %v", printed, err)
	}
	return state
}

// updaterStatus is GET /v1/status of the updater.
type updaterStatus struct {
	Version string `json:"version"`
	Running *struct {
		ID   string `json:"id"`
		Slot string `json:"slot"`
	} `json:"running"`
	Current    string `json:"current"`
	Previous   string `json:"previous"`
	Pending    string `json:"pending"`
	DataUsable bool   `json:"data_usable"`
	Phase      string `json:"phase"`
	Available  *struct {
		ID      string `json:"id"`
		Version string `json:"version"`
	} `json:"available"`
	LastResult *struct {
		Result string `json:"result"`
		Reason string `json:"reason"`
	} `json:"last_result"`
	Error string `json:"error"`
}

func (status updaterStatus) runs(id, slot string) bool {
	return status.Running != nil && status.Running.ID == id && status.Running.Slot == slot
}

func (status updaterStatus) ended(result string) bool {
	return status.LastResult != nil && status.LastResult.Result == result
}

// appHealth is GET /healthz of the app.
type appHealth struct {
	Version string `json:"version"`
	Ready   bool   `json:"ready"`
	Panel   struct {
		Connected     bool    `json:"connected"`
		AnsweredRatio float64 `json:"answered_ratio"`
		Lit           bool    `json:"lit"`
	} `json:"panel"`
}

var httpClient = &http.Client{Timeout: 5 * time.Second}

// fetch reads a JSON answer. It fails quietly, because during a restart nobody answers.
func fetch(url string, into any) bool {
	response, err := httpClient.Get(url)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	return response.StatusCode == http.StatusOK && json.NewDecoder(response.Body).Decode(into) == nil
}

// post sends a state-changing request as the pages do and returns the status code.
func (d *device) post(url string) int {
	d.t.Helper()
	request, err := http.NewRequest(http.MethodPost, url, strings.NewReader("{}"))
	if err != nil {
		d.t.Fatal(err)
	}
	request.Header.Set("X-Celestial", "1")
	request.Header.Set("Content-Type", "application/json")
	response, err := httpClient.Do(request)
	if err != nil {
		d.t.Fatalf("POST %s: %v", url, err)
	}
	defer response.Body.Close()
	io.Copy(io.Discard, response.Body)
	return response.StatusCode
}

// awaitUpdater polls the updater's status until the condition holds.
func (d *device) awaitUpdater(what string, limit time.Duration, condition func(status updaterStatus) bool,
) updaterStatus {
	d.t.Helper()
	deadline := time.Now().Add(limit)
	var status updaterStatus
	for {
		status = updaterStatus{}
		if fetch(d.updaterURL+"/v1/status", &status) && condition(status) {
			return status
		}
		if time.Now().After(deadline) {
			shown, _ := json.Marshal(status)
			d.t.Fatalf("after %v the updater still does not show %s; its last status was %s", limit, what,
				shown)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// awaitHealthyApp waits until the app is ready, connected to the panel and has lit it.
func (d *device) awaitHealthyApp(version string) appHealth {
	d.t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	var health appHealth
	for {
		health = appHealth{}
		if fetch(d.appURL+"/healthz", &health) && health.Version == version && health.Ready &&
			health.Panel.Connected && health.Panel.Lit {
			return health
		}
		if time.Now().After(deadline) {
			d.t.Fatalf("the app of version %s never became healthy; its last health check was %+v", version,
				health)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// bootFromFactory starts a fresh device and waits until its factory release is up and idle.
func (d *device) bootFromFactory() {
	d.t.Helper()
	d.boot()
	d.awaitUpdater("the factory release, idle", 30*time.Second, func(status updaterStatus) bool {
		return status.runs("factory", "factory") && status.Phase == "idle" && status.DataUsable
	})
	d.awaitHealthyApp(d.madeWith)
}

// publish puts a release in the device's registry under the channel tag and returns its id.
func (d *device) publish(shape registrytest.Shape, files map[string][]byte) registrytest.Published {
	version := strings.TrimSpace(string(files[bundle.VersionName]))
	return d.registry.Publish(channel, shape, version, registrytest.ReleaseLayer(files))
}

// checkAndInstall asks the updater to look for the release and then to install it.
func (d *device) checkAndInstall(id string) {
	d.t.Helper()
	if code := d.post(d.updaterURL + "/v1/check"); code != http.StatusAccepted {
		d.t.Fatalf("POST /v1/check answered %d, want 202", code)
	}
	d.awaitUpdater("the published release as available", 30*time.Second, func(status updaterStatus) bool {
		return status.Phase == "idle" && status.Available != nil && status.Available.ID == id
	})
	if code := d.post(d.updaterURL + "/v1/install"); code != http.StatusAccepted {
		d.t.Fatalf("POST /v1/install answered %d, want 202", code)
	}
}

// releaseDirectories lists what is in /data/releases.
func (d *device) releaseDirectories() []string {
	d.t.Helper()
	entries, err := os.ReadDir(filepath.Join(d.data, "releases"))
	if err != nil {
		d.t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

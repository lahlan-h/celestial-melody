package updater

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

const (
	runningVersion = "1.0.0"
	newVersion     = "1.1.0"
)

// Short enough that a stalled download fails a test quickly.
var quickTimeouts = registry.Timeouts{
	Connect: 2 * time.Second, Request: 2 * time.Second, BodyIdle: 200 * time.Millisecond,
}

// fakeSelector stands in for the frozen selector: it keeps the release state in memory and changes
// it the way the contract says each verb does.
type fakeSelector struct {
	mutex     sync.Mutex
	status    SelectorStatus
	calls     []string
	statusErr error
	switchErr error
	// commitErr, when set, is asked about every commit. An error it returns leaves the state as it was.
	commitErr func(call int) error
	commits   int
	clock     Clock
}

func (selector *fakeSelector) Status(context.Context) (SelectorStatus, error) {
	selector.mutex.Lock()
	defer selector.mutex.Unlock()
	return selector.status, selector.statusErr
}

func (selector *fakeSelector) Switch(_ context.Context, id string) error {
	selector.mutex.Lock()
	defer selector.mutex.Unlock()
	selector.calls = append(selector.calls, "switch "+id)
	if selector.switchErr != nil {
		return selector.switchErr
	}
	selector.status.Pending = id
	return nil
}

func (selector *fakeSelector) Commit(context.Context) error {
	selector.mutex.Lock()
	defer selector.mutex.Unlock()
	selector.calls = append(selector.calls, "commit")
	selector.commits++
	if selector.commitErr != nil {
		if err := selector.commitErr(selector.commits); err != nil {
			return err
		}
	}
	status := &selector.status
	status.LastOutcome = &Outcome{
		At: selector.clock.Now().UTC().Format(time.RFC3339), From: status.Current, To: status.Pending,
		Result: "installed",
	}
	status.Previous, status.Current, status.Pending = status.Current, status.Pending, ""
	return nil
}

func (selector *fakeSelector) Rollback(_ context.Context, reason string) error {
	selector.mutex.Lock()
	defer selector.mutex.Unlock()
	selector.calls = append(selector.calls, "rollback "+reason)
	selector.status.Pending = ""
	return nil
}

func (selector *fakeSelector) Revert(context.Context) error {
	selector.mutex.Lock()
	defer selector.mutex.Unlock()
	selector.calls = append(selector.calls, "revert")
	selector.status.Current, selector.status.Previous = selector.status.Previous, selector.status.Current
	return nil
}

func (selector *fakeSelector) called(prefix string) []string {
	selector.mutex.Lock()
	defer selector.mutex.Unlock()
	var matching []string
	for _, call := range selector.calls {
		if strings.HasPrefix(call, prefix) {
			matching = append(matching, call)
		}
	}
	return matching
}

// fakeClock is a clock on which every wait is over at once: After moves the time forward and
// returns a channel that is already due.
type fakeClock struct {
	mutex sync.Mutex
	now   time.Time
}

func (clock *fakeClock) Now() time.Time {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	return clock.now
}

func (clock *fakeClock) After(wait time.Duration) <-chan time.Time {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	clock.now = clock.now.Add(wait)
	due := make(chan time.Time, 1)
	due <- clock.now
	return due
}

// device is a whole device in temporary directories: a data filesystem, a running factory release,
// a registry, a selector and a clock.
type device struct {
	t        *testing.T
	registry *registrytest.Registry
	selector *fakeSelector
	clock    *fakeClock
	data     string
	factory  string
	syncFlag string
	appURL   string
	free     uint64
	// Zero for a device whose temperature cannot be read
	celsius   float64
	log       bytes.Buffer
	synced    []string
	unmounted bool
	erased    int
	published registrytest.Published
	// stop ends the updater started last, the way stopping its process would.
	stop context.CancelFunc
}

func newDevice(t *testing.T) *device {
	t.Helper()
	root := t.TempDir()
	d := &device{
		t:        t,
		registry: registrytest.New(t, "owner/device"),
		clock:    &fakeClock{now: time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)},
		data:     filepath.Join(root, "data"),
		factory:  filepath.Join(root, "factory"),
		syncFlag: filepath.Join(root, "synchronized"),
		appURL:   "http://127.0.0.1:1",
		free:     1 << 30,
	}
	mustMkdir(t, filepath.Join(d.data, "state"))
	mustWrite(t, d.syncFlag, "")

	// The release that runs: installed at the factory, so its DIGEST names no registry digest
	mustMkdir(t, d.factory)
	for name, content := range registrytest.ReleaseFiles(t, runningVersion, registrytest.Programs(runningVersion)) {
		mustWrite(t, filepath.Join(d.factory, name), string(content))
	}
	mustWrite(t, filepath.Join(d.factory, bundle.DigestName), "factory\n")

	d.selector = &fakeSelector{clock: d.clock, status: SelectorStatus{
		Running:    &Running{ID: "factory", Directory: d.factory, Slot: "factory"},
		DataUsable: true,
	}}
	return d
}

// publish puts a good release of the new version under the channel tag.
func (d *device) publish(shape registrytest.Shape) registrytest.Published {
	d.t.Helper()
	files := registrytest.ReleaseFiles(d.t, newVersion, registrytest.Programs(newVersion))
	return d.publishLayer(shape, registrytest.ReleaseLayer(files))
}

func (d *device) publishLayer(shape registrytest.Shape, layer []byte) registrytest.Published {
	d.published = d.registry.Publish("stable", shape, newVersion, layer)
	return d.published
}

// start returns an updater that has done its start-up work, as a fresh process would have.
func (d *device) start() *Updater {
	d.t.Helper()
	u, err := New(Config{
		Version:    runningVersion,
		Data:       d.data,
		AppURL:     d.appURL,
		Registry:   d.registry.Settings("stable"),
		Timeouts:   quickTimeouts,
		Overall:    10 * time.Second,
		Selector:   d.selector,
		RunProgram: Execute,
		IsMounted:  func(string) bool { return !d.unmounted },
		EraseData: func(context.Context) error {
			d.erased++
			return nil
		},
		Clock:           d.clock,
		ClockSyncedFlag: d.syncFlag,
		FreeSpace:       func(string) (uint64, error) { return d.free, nil },
		SyncFilesystem: func(path string) error {
			d.synced = append(d.synced, path)
			return nil
		},
		Temperature: func() (float64, bool) { return d.celsius, d.celsius != 0 },
		Log:         log.New(&d.log, "", 0),
	})
	if err != nil {
		d.t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	d.t.Cleanup(cancel)
	d.stop = cancel
	if err := u.Start(ctx); err != nil {
		d.t.Fatal(err)
	}
	return u
}

// install runs one install to its end and returns the status after it.
func (d *device) install(u *Updater) Status {
	d.t.Helper()
	u.RequestInstall()
	u.Wait()
	return u.Status()
}

func (d *device) releases() string { return filepath.Join(d.data, "releases") }

// releaseNames lists what is in the releases directory.
func (d *device) releaseNames() []string {
	d.t.Helper()
	entries, err := os.ReadDir(d.releases())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		d.t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (d *device) attempt() Attempt {
	d.t.Helper()
	content, err := os.ReadFile(filepath.Join(d.data, "state", "attempt.json"))
	if err != nil {
		d.t.Fatal(err)
	}
	var attempt Attempt
	if err := json.Unmarshal(content, &attempt); err != nil {
		d.t.Fatal(err)
	}
	return attempt
}

// assertRefused checks everything a refused install promises: the reason is told, nothing of the
// download is left, no release was created and the selector was never asked to switch.
func (d *device) assertRefused(status Status, reason string) {
	d.t.Helper()
	if status.Phase != PhaseIdle {
		d.t.Errorf("phase = %s, want idle", status.Phase)
	}
	last := status.LastResult
	if last == nil || last.Result != resultRefused {
		d.t.Fatalf("last result = %+v, want a refusal", last)
	}
	if !strings.Contains(last.Reason, reason) {
		d.t.Errorf("reason = %q, want it to contain %q", last.Reason, reason)
	}
	if strings.Contains(last.Reason, "registry") {
		d.t.Errorf("reason = %q, with a word that says nothing to the owner", last.Reason)
	}
	if names := d.releaseNames(); len(names) != 0 {
		d.t.Errorf("the releases directory holds %v, want nothing", names)
	}
	if calls := d.selector.called("switch"); len(calls) != 0 {
		d.t.Errorf("the selector was asked to %v", calls)
	}
	if err := bundle.VerifyHashes(d.factory); err != nil {
		d.t.Errorf("the running release was touched: %v", err)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	permissions := os.FileMode(0o644)
	for _, program := range bundle.Programs {
		if filepath.Base(path) == program {
			permissions = 0o755
		}
	}
	if err := os.WriteFile(path, []byte(content), permissions); err != nil {
		t.Fatal(err)
	}
}

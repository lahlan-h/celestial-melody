// Package update_test installs releases on a device that has no hardware: the real selector, updater
// and app, the real panel in its simulate mode, a registry that serves real image manifests over HTTP,
// and a stand-in for systemd (see device_test.go). Every update, good or bad, goes in through the
// updater's HTTP API, as it would from the recovery page.
//
// What these tests prove is that the four programs agree with each other: on the selector's command
// line and state, on the health check, on the panel protocol, on the registry's shapes, and on who
// restarts whom. Each test says what it proves beyond that.
//
// What only the Pi can prove:
//   - that systemd does what the stand-in does: PartOf= and Wants= restarting the three units, the start
//     limits with RestartMode=direct, OnFailure= reaching `selector fallback`, the 180 s timer, and
//     Type=notify with WatchdogSec= (here READY=1 and WATCHDOG=1 are only seen to arrive);
//   - that a power cut leaves the SD card as it leaves these files. Here a "power cut" is SIGKILL
//     for every process and the loss of /run. Data the kernel had not yet written is NOT lost here, so
//     what is tested is that every interruption point leaves a state the next boot handles, not that
//     fsync holds on the card;
//   - the mount of /data and its failure (the selector runs with --require-mount=false), ghcr.io
//     itself with TLS, tokens and the real clock, and everything the panel does with the matrix.
package update_test

import (
	"flag"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

var (
	requirePanel = flag.Bool("require-panel", false,
		"fail instead of skipping when panel/build/panel has not been built")
	requirePrevious = flag.Bool("require-previous", false,
		"fail instead of skipping when the previous version's source is not in build/previous")
)

const (
	factoryVersion = "0.0.1-factory"

	versionPackage = "github.com/lahlan-h/celestial-melody/internal/buildinfo.Version"
	// The file the updater waits for before it trusts the clock enough to talk to a registry
	clockSyncedFlag = "/run/systemd/timesync/synchronized"

	// The updater keeps a release after 60 healthy seconds and gives it up after 150
	healthWindow    = 60 * time.Second
	confirmDeadline = 150 * time.Second
)

// programs are the real binaries every test's device runs, built once.
type programs struct {
	// version is what the panel binary was built to report. A release is refused unless all three of
	// its programs report its VERSION, so the releases these tests publish carry this version.
	version string
	panel   string
	// app, updater and selector by the version they report
	app      map[string]string
	updater  map[string]string
	selector map[string]string
}

var (
	buildOnce sync.Once
	// built also has the previous version's programs when `make test-update` has put its source in previousSource.
	built    programs
	buildErr string
)

// buildPrograms builds the Go programs and finds the panel, or skips the test when that is not on.
func buildPrograms(t *testing.T) programs {
	t.Helper()
	if testing.Short() {
		t.Skip("the update tests take about four minutes; run them without -short (make test-update)")
	}
	panel, err := filepath.Abs("../../panel/build/panel")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(panel); err != nil {
		message := "the panel program has not been built (" + panel + "): run `make test-update`, " +
			"which builds it in a Debian container first"
		if *requirePanel {
			t.Fatal(message)
		}
		t.Skip(message)
	}

	buildOnce.Do(func() { buildErr = build(panel) })
	if buildErr != "" {
		t.Fatal(buildErr)
	}
	return built
}

func build(panel string) (failure string) {
	// The updater waits up to 30 s for this file. A container has no systemd to create it.
	if _, err := os.Stat(clockSyncedFlag); err != nil {
		if err := os.MkdirAll(filepath.Dir(clockSyncedFlag), 0o755); err != nil {
			return "the updater needs " + clockSyncedFlag + " and it cannot be created here: " + err.Error()
		}
		if err := os.WriteFile(clockSyncedFlag, nil, 0o644); err != nil {
			return "the updater needs " + clockSyncedFlag + " and it cannot be created here: " + err.Error()
		}
	}

	reported, err := exec.Command(panel, "--version").Output()
	if err != nil {
		return "the panel did not report its version: " + err.Error()
	}
	const source = "../.."
	built = newPrograms(strings.TrimSpace(string(reported)), panel)
	failure = built.compile(source, factoryVersion) + built.compile(source, built.version)
	if stated, err := os.ReadFile(filepath.Join(previousSource, "VERSION")); err == nil {
		if version := strings.TrimSpace(string(stated)); version != previousVersion {
			return "build/previous holds the source of " + version + ", and the previous version is " + previousVersion
		}
		if built.version == previousVersion {
			return "the VERSION file still says " + previousVersion + ", the previous version: an update needs a later one"
		}
		failure += built.compile(previousSource, previousVersion)
	}
	return failure
}

func newPrograms(version, panel string) programs {
	return programs{version: version, panel: panel,
		app: map[string]string{}, updater: map[string]string{}, selector: map[string]string{}}
}

// compile adds the Go programs of a source tree, which are to report the version.
func (p programs) compile(source, version string) (failure string) {
	// Not removed: the test binary exits right after the last test, and a later run starts afresh
	output, err := os.MkdirTemp("", "programs-")
	if err != nil {
		return err.Error()
	}
	command := exec.Command("go", "build", "-trimpath", "-ldflags", "-X "+versionPackage+"="+version,
		"-o", output+"/", "./cmd/app", "./cmd/updater", "./cmd/selector")
	command.Dir = source
	if said, err := command.CombinedOutput(); err != nil {
		return "go build in " + source + " failed: " + err.Error() + "\n" + string(said)
	}
	p.app[version] = filepath.Join(output, "app")
	p.updater[version] = filepath.Join(output, "updater")
	p.selector[version] = filepath.Join(output, "selector")
	return ""
}

func (p programs) read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// factoryFiles are the programs of a factory release of that version. Its panel is the same real panel; nothing
// asks a factory release's panel for its version after provisioning.
func (p programs) factoryFiles(version string) map[string]string {
	files := map[string]string{}
	for name, path := range map[string]string{
		"app": p.app[version], "updater": p.updater[version], "panel": p.panel,
	} {
		content, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		files[name] = string(content)
	}
	return files
}

// release returns the files of a release made of the real programs, except those a test replaces
// with a script to make the release misbehave.
func (p programs) release(t *testing.T, replaced map[string]string) map[string][]byte {
	t.Helper()
	contents := map[string]string{
		"app":     p.read(t, p.app[p.version]),
		"panel":   p.read(t, p.panel),
		"updater": p.read(t, p.updater[p.version]),
	}
	for name, script := range replaced {
		contents[name] = script
	}
	return registrytest.ReleaseFiles(t, p.version, contents)
}

// script is a program that answers --version like a real one and otherwise does what the test wants.
func (p programs) script(reports, otherwise string) string {
	return "#!/bin/sh\nif [ \"$1\" = --version ]; then echo " + reports + "; exit 0; fi\n" + otherwise + "\n"
}

// Proves the whole good path with the real programs: the updater finds the release (asked through the
// app's proxy route), downloads and verifies it, runs the staged programs, and the selector switches;
// the new generation's app reaches the panel and lights it, tells systemd READY=1 and feeds the
// watchdog; the new updater watches the health check and commits only after the full minute.
//
// It then proves the most common bad update on top of a kept one: an app that exits at once reaches
// its start limit, `selector fallback` rolls the release back with the unit's name as the reason, and
// the device is back on the release it had kept, not on the factory copy.
func TestAGoodUpdateIsKeptAfterAHealthyMinuteAndABrokenAppIsRolledBack(t *testing.T) {
	t.Parallel()
	built := buildPrograms(t)
	d := newDevice(t)
	d.bootFromFactory()
	if !d.notified("READY=1") {
		t.Error("the app answered as ready without having told systemd READY=1")
	}

	good := d.publish(registrytest.OCIIndex, built.release(t, nil))

	// Check through the app, as the dashboard does; the app passes it on to the updater
	if code := d.post(d.appURL + "/api/update/check"); code != http.StatusAccepted {
		t.Fatalf("POST /api/update/check on the app answered %d, want the updater's 202", code)
	}
	d.awaitUpdater("the published release as available", 30*time.Second, func(status updaterStatus) bool {
		return status.Phase == "idle" && status.Available != nil && status.Available.ID == good.ID &&
			status.Available.Version == built.version
	})
	if code := d.post(d.updaterURL + "/v1/install"); code != http.StatusAccepted {
		t.Fatalf("POST /v1/install answered %d, want 202", code)
	}

	d.awaitUpdater("the new release on trial", 60*time.Second, func(status updaterStatus) bool {
		return status.runs(good.ID, "pending") && status.Phase == "confirming" &&
			status.Version == built.version
	})
	onTrialSince := time.Now()
	if state := d.selectorState(); state.Pending != good.ID || state.Current != "" {
		t.Errorf("while on trial the selector's state is %+v, want the release pending and nothing current",
			state)
	}
	d.awaitHealthyApp(built.version)

	status := d.awaitUpdater("the release kept", confirmDeadline, func(status updaterStatus) bool {
		return status.Current == good.ID && status.Pending == "" && status.ended("installed")
	})
	if watched := time.Since(onTrialSince); watched < healthWindow-5*time.Second {
		t.Errorf("the release was kept after %v on trial, want a healthy minute first",
			watched.Round(time.Second))
	}
	if status.Phase != "idle" {
		t.Errorf("after keeping the release the updater is %s, want idle", status.Phase)
	}
	if digest, err := bundle.ReadDigest(filepath.Join(d.data, "releases", good.ID)); err != nil ||
		digest != "sha256:"+good.ID {
		t.Errorf("the installed release's DIGEST is %q (%v), want sha256:%s", digest, err, good.ID)
	}
	if !d.notified("WATCHDOG=1") {
		t.Error("the app never fed the watchdog in over a minute of drawing frames")
	}

	// Now the bad one: its app answers --version and nothing else
	broken := d.publish(registrytest.OCIManifest, built.release(t, map[string]string{
		"app": built.script(built.version, "exit 1"),
	}))
	generationsBefore := d.generations.Load()
	d.checkAndInstall(broken.ID)

	status = d.awaitUpdater("the broken release rolled back", 60*time.Second, func(status updaterStatus) bool {
		return status.ended("rolled_back") && status.runs(good.ID, "current") && status.Phase == "idle"
	})
	if want := "celestial-app.service kept failing"; status.LastResult.Reason != want {
		t.Errorf("the reason for the rollback is %q, want %q", status.LastResult.Reason, want)
	}
	if status.Current != good.ID || status.Pending != "" {
		t.Errorf("after the rollback current is %q and pending %q, want the kept release and nothing pending",
			status.Current, status.Pending)
	}
	// One generation to try it and one to go back: the try was not repeated
	if tried := d.generations.Load() - generationsBefore; tried != 2 {
		t.Errorf("the rollback took %d generations, want 2", tried)
	}
	d.awaitHealthyApp(built.version)
	if left := d.releaseDirectories(); !slices.Equal(left, []string{good.ID}) {
		t.Errorf("/data/releases holds %v after the rollback, want only the kept release", left)
	}
}

// deadPanel is a release whose panel starts and never opens its socket, as a panel would that hangs
// while setting up the hardware. Its app runs but has nothing to draw on.
func deadPanel(t *testing.T, built programs) map[string][]byte {
	return built.release(t, map[string]string{"panel": built.script(built.version, "exec /bin/sleep 3600")})
}

// Proves the failed health check: the new release's own updater polls the real app's /healthz, never
// sees it ready, and after 150 s tells the selector to roll back with what was missing as the reason.
// The old release then runs again, with a working panel.
func TestAReleaseThatNeverBecomesHealthyIsGivenUpByItsOwnUpdater(t *testing.T) {
	t.Parallel()
	built := buildPrograms(t)
	d := newDevice(t)
	d.bootFromFactory()

	unhealthy := d.publish(registrytest.OCIIndex, deadPanel(t, built))
	d.checkAndInstall(unhealthy.ID)
	d.awaitUpdater("the new release on trial", 60*time.Second, func(status updaterStatus) bool {
		return status.runs(unhealthy.ID, "pending") && status.Phase == "confirming"
	})
	onTrialSince := time.Now()

	var health appHealth
	if !fetch(d.appURL+"/healthz", &health) || health.Ready || health.Panel.Connected {
		t.Errorf("with a dead panel the app's health check is %+v, want an answer that is not ready", health)
	}

	status := d.awaitUpdater("the unhealthy release rolled back", confirmDeadline+60*time.Second,
		func(status updaterStatus) bool {
			return status.ended("rolled_back") && status.runs("factory", "factory")
		})
	if !strings.Contains(status.LastResult.Reason, "the app was not ready") {
		t.Errorf("the reason for the rollback is %q, want it to say the app was not ready",
			status.LastResult.Reason)
	}
	if gaveUpAfter := time.Since(onTrialSince); gaveUpAfter < confirmDeadline-10*time.Second {
		t.Errorf("the release was given up after %v, want the full %v", gaveUpAfter.Round(time.Second),
			confirmDeadline)
	}
	if state := d.selectorState(); state.Pending != "" || state.Current != "" {
		t.Errorf("after the rollback the selector's state is %+v, want nothing pending or current", state)
	}
	d.awaitHealthyApp(factoryVersion)
}

// Proves the backstop for a release whose updater does not act in time: `selector deadline`, which
// celestial-deadline.timer runs 180 s into a generation, rolls an unconfirmed release back by itself.
// The test runs the verb at once instead of waiting for a timer.
func TestTheSelectorsDeadlineRollsBackAReleaseNobodyConfirmed(t *testing.T) {
	t.Parallel()
	built := buildPrograms(t)
	d := newDevice(t)
	d.bootFromFactory()

	unhealthy := d.publish(registrytest.OCIManifest, deadPanel(t, built))
	d.checkAndInstall(unhealthy.ID)
	d.awaitUpdater("the new release on trial", 60*time.Second, func(status updaterStatus) bool {
		return status.runs(unhealthy.ID, "pending") && status.Phase == "confirming"
	})

	if _, err := d.runSelector("deadline"); err != nil {
		t.Fatalf("selector deadline: %v", err)
	}
	status := d.awaitUpdater("the release rolled back", 60*time.Second, func(status updaterStatus) bool {
		return status.ended("rolled_back") && status.runs("factory", "factory")
	})
	if want := "did not confirm within 3 minutes"; status.LastResult.Reason != want {
		t.Errorf("the reason for the rollback is %q, want %q", status.LastResult.Reason, want)
	}
	d.awaitHealthyApp(factoryVersion)
}

// Proves that a download or an image that is wrong in any way is refused before anything changes: the
// same generation keeps running (no program was restarted), the selector's state is untouched, and
// nothing is left in /data/releases.
func TestABadDownloadOrABadImageIsRefusedAndTheRunningReleaseIsUntouched(t *testing.T) {
	built := buildPrograms(t)

	// Each of these publishes a release that must be refused, and says how it is wrong
	type spoiler = func(t *testing.T, d *device) registrytest.Published
	brokenDownload := func(ending registrytest.Ending) spoiler {
		return func(t *testing.T, d *device) registrytest.Published {
			published := d.publish(registrytest.OCIIndex, built.release(t, nil))
			d.registry.BreakBlob(published.Layer.Digest, ending)
			return published
		}
	}
	damagedLayer := func(t *testing.T, d *device) registrytest.Published {
		published := d.publish(registrytest.OCIManifest, built.release(t, nil))
		damaged := slices.Clone(d.registry.Blob(published.Layer.Digest))
		damaged[len(damaged)/2] ^= 0xff
		d.registry.SetBlob(published.Layer.Digest, damaged)
		return published
	}
	wrongVersion := func(t *testing.T, d *device) registrytest.Published {
		return d.publish(registrytest.OCIManifest, built.release(t, map[string]string{
			"app": built.script("9.9.9", "exit 1"),
		}))
	}

	for name, spoil := range map[string]spoiler{
		"a layer that ends early":                                 brokenDownload(registrytest.EndsEarly),
		"a connection that drops during the download":             brokenDownload(registrytest.Resets),
		"a layer whose bytes are not the ones the manifest names": damagedLayer,
		"an app that reports another version than the release":    wrongVersion,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := newDevice(t)
			d.bootFromFactory()
			published := spoil(t, d)

			d.checkAndInstall(published.ID)
			status := d.awaitUpdater("the install refused", 90*time.Second, func(status updaterStatus) bool {
				return status.ended("refused") && status.Phase == "idle"
			})
			if status.LastResult.Reason == "" {
				t.Error("the install was refused without a reason")
			}
			t.Logf("refused because: %s", status.LastResult.Reason)

			if !status.runs("factory", "factory") || status.Pending != "" || status.Current != "" {
				t.Errorf("after the refusal the updater shows %+v, want the factory release, nothing pending",
					status)
			}
			if generations := d.generations.Load(); generations != 1 {
				t.Errorf("the device went through %d generations, want the one it booted with", generations)
			}
			if state := d.selectorState(); state.Pending != "" || state.Current != "" || len(state.Bad) != 0 {
				t.Errorf("the selector's state is %+v, want it untouched", state)
			}
			if left := d.releaseDirectories(); len(left) != 0 {
				t.Errorf("/data/releases holds %v after the refusal, want nothing", left)
			}
			d.awaitHealthyApp(factoryVersion)
		})
	}
}

// Proves that losing power in the middle of a download costs nothing: after the restart the old
// release runs, the half-written staging directory is gone, the status says what happened, and the
// very next install of the same release goes through and is kept.
func TestAPowerCutDuringTheDownloadLeavesTheOldReleaseAndTheNextInstallWorks(t *testing.T) {
	t.Parallel()
	built := buildPrograms(t)
	d := newDevice(t)
	d.bootFromFactory()

	published := d.publish(registrytest.OCIIndex, built.release(t, nil))
	// Half of the layer arrives and then nothing more, so the cut is sure to fall inside the download
	d.registry.BreakBlob(published.Layer.Digest, registrytest.Stalls)
	d.checkAndInstall(published.ID)

	staging := filepath.Join(d.data, "releases", ".staging")
	d.awaitUpdater("the download under way", 30*time.Second, func(status updaterStatus) bool {
		entries, _ := os.ReadDir(staging)
		return status.Phase == "downloading" && len(entries) > 0
	})
	d.cutPower()
	if _, err := os.Stat(staging); err != nil {
		t.Fatalf("the power cut should find a half-written staging directory: %v", err)
	}

	d.registry.Fault = nil
	d.boot()
	status := d.awaitUpdater("the factory release, idle", 30*time.Second, func(status updaterStatus) bool {
		return status.runs("factory", "factory") && status.Phase == "idle"
	})
	if want := "interrupted during downloading; nothing was changed"; !status.ended("interrupted") ||
		status.LastResult.Reason != want {
		t.Errorf("after the power cut the last result is %+v, want interrupted with %q", status.LastResult,
			want)
	}
	if state := d.selectorState(); state.Pending != "" || state.Current != "" {
		t.Errorf("after the power cut the selector's state is %+v, want nothing pending or current", state)
	}
	if left := d.releaseDirectories(); len(left) != 0 {
		t.Errorf("/data/releases holds %v after the restart, want the staging directory cleared away", left)
	}
	d.awaitHealthyApp(factoryVersion)

	d.checkAndInstall(published.ID)
	d.awaitUpdater("the release kept", confirmDeadline+60*time.Second, func(status updaterStatus) bool {
		return status.Current == published.ID && status.Pending == "" && status.ended("installed")
	})
	d.awaitHealthyApp(built.version)
}

// Proves the narrowest window of an install: the release directory has its final name and is safely
// on the disk, but the selector has not been told. A power cut there must leave the old release
// running, and the updater must clear the orphaned directory away at its next start.
func TestAPowerCutBetweenTheRenameAndTheSwitchLeavesTheOldReleaseRunning(t *testing.T) {
	t.Parallel()
	built := buildPrograms(t)
	d := newDevice(t)
	d.bootFromFactory()

	published := d.publish(registrytest.OCIIndex, built.release(t, nil))
	// The selector wrapper stops at `switch` while this file exists, and says that it got there
	hold := filepath.Join(d.root, "hold-switch")
	writeFile(t, hold, "", 0o644)
	d.checkAndInstall(published.ID)

	reached := filepath.Join(d.root, "switch-reached")
	deadline := time.Now().Add(90 * time.Second)
	for {
		if _, err := os.Stat(reached); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the updater never got as far as asking the selector to switch")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if left := d.releaseDirectories(); !slices.Equal(left, []string{published.ID}) {
		t.Fatalf("at the switch /data/releases holds %v, want the new release under its final name", left)
	}
	if state := d.selectorState(); state.Pending != "" {
		t.Fatalf("the selector already has %s pending; the cut would not be before the switch", state.Pending)
	}

	d.cutPower()
	os.Remove(hold)
	os.Remove(reached)
	d.boot()

	status := d.awaitUpdater("the factory release with the orphan cleared away", 30*time.Second,
		func(status updaterStatus) bool {
			return status.runs("factory", "factory") && status.Phase == "idle" &&
				len(d.releaseDirectories()) == 0
		})
	if want := "interrupted during switching; nothing was changed"; !status.ended("interrupted") ||
		status.LastResult.Reason != want {
		t.Errorf("after the power cut the last result is %+v, want interrupted with %q", status.LastResult,
			want)
	}
	if state := d.selectorState(); state.Pending != "" || state.Current != "" {
		t.Errorf("after the power cut the selector's state is %+v, want nothing pending or current", state)
	}
	if generations := d.generations.Load(); generations != 2 {
		t.Errorf("the device went through %d generations, want 2: the boot and the boot after the cut",
			generations)
	}
	d.awaitHealthyApp(factoryVersion)
}

// fromTheNetwork sends a state-changing request to the updater as a phone would: to an address of this machine
// that is not the loopback, with the session cookie unless it is nil.
func (d *device) fromTheNetwork(path string, session *http.Cookie) (code int) {
	d.t.Helper()
	request, err := http.NewRequest(http.MethodPost, d.onTheNetwork(d.updaterURL)+path, strings.NewReader("{}"))
	if err != nil {
		d.t.Fatal(err)
	}
	request.Header.Set("X-Celestial", "1")
	request.Header.Set("Content-Type", "application/json")
	if session != nil {
		request.AddCookie(session)
	}
	response, err := httpClient.Do(request)
	if err != nil {
		d.t.Fatal(err)
	}
	response.Body.Close()
	return response.StatusCode
}

// onTheNetwork returns the address under which others on the network reach what is at a loopback address here.
func (d *device) onTheNetwork(loopbackURL string) string {
	d.t.Helper()
	addresses, err := net.InterfaceAddrs()
	if err != nil {
		d.t.Fatal(err)
	}
	for _, address := range addresses {
		network, isNetwork := address.(*net.IPNet)
		if !isNetwork || network.IP.IsLoopback() || network.IP.To4() == nil {
			continue
		}
		_, port, _ := net.SplitHostPort(strings.TrimPrefix(loopbackURL, "http://"))
		return "http://" + net.JoinHostPort(network.IP.String(), port)
	}
	d.t.Fatal("this machine has no address but the loopback")
	return ""
}

// Proves that the updater and the app agree about the PIN: the recovery page changes nothing for a phone that has
// not entered it, takes the session the app gave to one that has, and lets everybody in once the app no longer answers.
func TestTheRecoveryPageAsksForThePINWhileTheAppIsAlive(t *testing.T) {
	t.Parallel()
	buildPrograms(t)
	d := newDevice(t)
	d.bootFromFactory()

	if code := d.fromTheNetwork("/v1/check", nil); code != http.StatusAccepted {
		t.Errorf("with no PIN set a phone gets %d, want 202", code)
	}

	request, err := http.NewRequest(http.MethodPut, d.appURL+"/api/pin",
		strings.NewReader(`{"current":"","new":"2468"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-Celestial", "1")
	request.Header.Set("Content-Type", "application/json")
	response, err := httpClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK || len(response.Cookies()) != 1 {
		t.Fatalf("setting the PIN answered %d with %d cookies", response.StatusCode, len(response.Cookies()))
	}
	session := response.Cookies()[0]

	if code := d.fromTheNetwork("/v1/check", nil); code != http.StatusUnauthorized {
		t.Errorf("a phone that has not entered the PIN gets %d, want 401", code)
	}
	forged := &http.Cookie{Name: session.Name, Value: "0123." + strings.Repeat("0", 64)}
	if code := d.fromTheNetwork("/v1/check", forged); code != http.StatusUnauthorized {
		t.Errorf("a phone with a session the app never gave out gets %d, want 401", code)
	}
	if code := d.fromTheNetwork("/v1/check", session); code != http.StatusAccepted {
		t.Errorf("a phone that has entered the PIN gets %d, want 202", code)
	}
	// The app has asked for the PIN itself before it passes a button on
	if code := d.post(d.appURL + "/api/update/check"); code != http.StatusAccepted {
		t.Errorf("the dashboard's button gets %d, want 202", code)
	}

	d.ask("hang-app")
	if code := d.fromTheNetwork("/v1/check", nil); code != http.StatusAccepted {
		t.Errorf("with the app hung a phone gets %d, want 202: the page is then the only way in", code)
	}
}

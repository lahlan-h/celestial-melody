package updater

import (
	"archive/tar"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

// attemptRecorder notes every phase written to attempt.json.
type attemptRecorder struct {
	files
	path   string
	phases []Phase
}

func (recorder *attemptRecorder) WriteAtomic(path string, content []byte) error {
	if path == recorder.path {
		var attempt Attempt
		if err := json.Unmarshal(content, &attempt); err != nil {
			return err
		}
		recorder.phases = append(recorder.phases, attempt.Phase)
	}
	return recorder.files.WriteAtomic(path, content)
}

func TestAReleaseIsOfferedWithItsNotesAndInstalledWithoutThem(t *testing.T) {
	cases := []struct {
		name, label string
		notes       []string
		logged      string
	}{
		{"notes", base64.StdEncoding.EncodeToString([]byte("It sings.")), []string{"It sings."}, ""},
		{"no notes", "", []string{}, "version 1.1.0 is offered without notes: there are no release notes"},
		{"broken notes", "It sings.", []string{}, "version 1.1.0 is offered without notes: "},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			d := newDevice(t)
			d.registry.Notes = test.label
			published := d.publish(registrytest.OCIIndex)
			u := d.start()
			u.RequestCheck()
			u.Wait()

			status := u.Status()
			if status.Error != "" || status.Available == nil || !reflect.DeepEqual(status.Available.Notes, test.notes) {
				t.Fatalf("available = %+v (%s), want the notes %q", status.Available, status.Error, test.notes)
			}
			if said := d.log.String(); !strings.Contains(said, test.logged) || (test.logged == "" && said != "") {
				t.Errorf("logged %q, want %q", said, test.logged)
			}
			if status := d.install(u); status.Pending != published.ID {
				t.Errorf("the release was not installed: %+v", status.LastResult)
			}
		})
	}
}

func TestInstallStagesVerifiesAndSwitchesToTheNewRelease(t *testing.T) {
	shapes := map[string]registrytest.Shape{
		"from an OCI index with attestations": registrytest.OCIIndex,
		"from an OCI manifest":                registrytest.OCIManifest,
		"from a Docker v2 manifest":           registrytest.DockerManifest,
	}
	for name, shape := range shapes {
		t.Run(name, func(t *testing.T) {
			d := newDevice(t)
			published := d.publish(shape)
			u := d.start()
			recorder := &attemptRecorder{files: u.files, path: u.attemptPath()}
			u.files = recorder

			u.RequestCheck()
			u.Wait()
			if status := u.Status(); status.Available == nil || status.Available.ID != published.ID ||
				status.Available.Version != newVersion || status.Error != "" || status.CheckedAt == "" {
				t.Fatalf("after the check: %+v", status)
			}
			status := d.install(u)

			if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"switch " + published.ID}) {
				t.Fatalf("selector calls = %v, want one switch to %s; log:\n%s", calls, published.ID, d.log.String())
			}
			if status.Pending != published.ID {
				t.Errorf("status.pending = %q, want the new release", status.Pending)
			}
			if names := d.releaseNames(); !reflect.DeepEqual(names, []string{published.ID}) {
				t.Errorf("releases = %v, want only the new release (no staging)", names)
			}

			release := filepath.Join(d.releases(), published.ID)
			if err := bundle.VerifyHashes(release); err != nil {
				t.Errorf("the installed release does not verify: %v", err)
			}
			if digest, err := bundle.ReadDigest(release); err != nil || digest != "sha256:"+published.ID {
				t.Errorf("DIGEST = %q, %v; want sha256:%s", digest, err, published.ID)
			}
			for name, want := range map[string]os.FileMode{"": 0o755, "app": 0o755, "panel": 0o755,
				"updater": 0o755, "VERSION": 0o644, "MANIFEST": 0o644} {
				info, err := os.Stat(filepath.Join(release, name))
				if err != nil || info.Mode().Perm() != want {
					t.Errorf("mode of %q = %v, %v; want %v", name, info.Mode().Perm(), err, want)
				}
			}
			if !reflect.DeepEqual(d.synced, []string{d.releases()}) {
				t.Errorf("filesystems flushed = %v, want the releases directory once", d.synced)
			}

			wantPhases := []Phase{PhasePreparing, PhaseDownloading, PhaseVerifying, PhaseTesting, PhaseSwitching}
			if !reflect.DeepEqual(recorder.phases, wantPhases) {
				t.Errorf("phases recorded = %v, want %v", recorder.phases, wantPhases)
			}
			want := Attempt{StartedAt: "2026-12-21T10:00:00Z", TargetID: published.ID, TargetVersion: newVersion,
				Phase: PhaseSwitching}
			if attempt := d.attempt(); attempt != want {
				t.Errorf("attempt.json = %+v, want %+v", attempt, want)
			}
		})
	}
}

func TestInstallWithoutACheckInstallsWhatTheChannelNames(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)

	d.install(d.start())

	if calls := d.selector.called("switch"); !reflect.DeepEqual(calls, []string{"switch " + published.ID}) {
		t.Fatalf("selector calls = %v; log:\n%s", calls, d.log.String())
	}
}

func TestAReleaseThatIsNoLongerOnOfferIsNotInstalled(t *testing.T) {
	for name, version := range map[string]string{"it was withdrawn": "1.0.5", "a newer one replaced it": "2.0.0"} {
		t.Run(name, func(t *testing.T) {
			d := newDevice(t)
			d.publish(registrytest.OCIIndex)
			u := d.start()
			u.RequestCheck()
			u.Wait()

			files := registrytest.ReleaseFiles(t, version, registrytest.Programs(version))
			offered := d.registry.Publish("stable", registrytest.OCIIndex, version, registrytest.ReleaseLayer(files))
			status := d.install(u)

			d.assertRefused(status, "the version on offer has changed")
			if status.LastResult.ToVersion != newVersion {
				t.Errorf("the refusal names %q, want the version the owner was shown", status.LastResult.ToVersion)
			}
			if status.Available == nil || status.Available.ID != offered.ID {
				t.Fatalf("available = %+v, want what is on offer now", status.Available)
			}

			// The owner has seen it now, so asking again installs it
			d.install(u)
			if calls := d.selector.called("switch"); !reflect.DeepEqual(calls, []string{"switch " + offered.ID}) {
				t.Errorf("selector calls = %v, want a switch to what is on offer; log:\n%s", calls, d.log.String())
			}
		})
	}
}

func TestInstallIsRefusedForEveryWayTheRegistryOrTheImageCanBeWrong(t *testing.T) {
	good := func(t *testing.T) map[string][]byte {
		return registrytest.ReleaseFiles(t, newVersion, registrytest.Programs(newVersion))
	}
	withEntries := func(change func(files map[string][]byte) []registrytest.Entry) func(*device) {
		return func(d *device) {
			d.publishLayer(registrytest.OCIIndex, registrytest.Gzip(registrytest.Tar(change(good(d.t))...)))
		}
	}
	fault := func(pathFragment string, status int) func(*device) {
		return func(d *device) { d.registry.Fault = registrytest.Status(pathFragment, status) }
	}
	broken := func(ending registrytest.Ending) func(*device) {
		return func(d *device) { d.registry.BreakBlob(d.published.Layer.Digest, ending) }
	}
	republish := func(layers func(p registrytest.Published) []registrytest.Descriptor) func(*device) {
		return func(d *device) {
			p := d.published
			d.registry.PutManifest("stable", registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, layers(p)...))
		}
	}

	cases := []struct {
		name    string
		arrange func(d *device)
		reason  string
	}{
		{"a 401 without a challenge", fault("/manifests/", http.StatusUnauthorized), "refused anonymous access"},
		{"a 403", fault("/manifests/", http.StatusForbidden), "(403)"},
		{"a 404", fault("/manifests/", http.StatusNotFound), "does not have the manifest"},
		{"a 429", fault("/manifests/", http.StatusTooManyRequests), "limiting requests"},
		{"a 500", fault("/manifests/", http.StatusInternalServerError), "(500)"},
		{"a 500 for the layer", func(d *device) {
			d.registry.Fault = registrytest.Status("/blobs/"+d.published.Layer.Digest, http.StatusInternalServerError)
		}, "the update server failed while sending the layer (500)"},
		{"a layer that stalls", broken(registrytest.Stalls), "stalled"},
		{"a connection reset in the middle of the layer", broken(registrytest.Resets),
			"the connection to the update server was lost"},
		{"a layer cut short", broken(registrytest.EndsEarly), "cut short"},
		{"a layer longer than its manifest says", broken(registrytest.RunsOn), "longer than"},
		{"a layer whose bytes do not match its digest", func(d *device) {
			damaged := append([]byte(nil), d.registry.Blob(d.published.Layer.Digest)...)
			damaged[len(damaged)/2] ^= 1
			d.registry.SetBlob(d.published.Layer.Digest, damaged)
		}, "the layer does not match its digest"},
		{"a manifest whose bytes do not match the digest asked for", func(d *device) {
			p := d.published
			d.registry.SetManifest(p.Image.Digest, registry.MediaTypeOCIManifest,
				registrytest.Manifest(registry.MediaTypeOCIManifest, p.Config, p.Layer, p.Layer))
		}, "does not match its digest"},
		{"an index without linux/arm64", func(d *device) {
			other := d.published.Image
			other.Platform = &registrytest.Platform{Architecture: "amd64", OS: "linux"}
			d.registry.PutManifest("stable", registry.MediaTypeOCIIndex,
				registrytest.Index(other, registrytest.Attestation(other)))
		}, "no linux/arm64 image"},
		{"two layers", republish(func(p registrytest.Published) []registrytest.Descriptor {
			return []registrytest.Descriptor{p.Layer, p.Layer}
		}), "2 layers"},
		{"a layer declared larger than the limit", republish(func(p registrytest.Published) []registrytest.Descriptor {
			huge := p.Layer
			huge.Size = registry.MaxLayerBytes + 1
			return []registrytest.Descriptor{huge}
		}), "the limit is"},
		{"a layer that is not gzip", func(d *device) {
			d.publishLayer(registrytest.OCIIndex, registrytest.Tar(registrytest.ReleaseEntries(good(d.t))...))
		}, "not a gzip archive"},
		{"a file name that climbs out of the release", withEntries(func(files map[string][]byte) []registrytest.Entry {
			return append(registrytest.ReleaseEntries(files), registrytest.File("release/../evil", []byte("x"), 0o755))
		}), "not part of a release"},
		{"a symbolic link in place of a program", withEntries(func(files map[string][]byte) []registrytest.Entry {
			delete(files, "app")
			link := registrytest.Entry{
				Header: tar.Header{Typeflag: tar.TypeSymlink, Name: "release/app", Linkname: "/bin/sh"},
			}
			return append(registrytest.ReleaseEntries(files), link)
		}), "a symbolic link"},
		{"a file a release does not have", withEntries(func(files map[string][]byte) []registrytest.Entry {
			return append(registrytest.ReleaseEntries(files), registrytest.File("release/extra", []byte("x"), 0o644))
		}), "not part of a release"},
		{"a missing program", withEntries(func(files map[string][]byte) []registrytest.Entry {
			delete(files, "panel")
			return registrytest.ReleaseEntries(files)
		}), "has no panel"},
		{"a decompression bomb", withEntries(func(files map[string][]byte) []registrytest.Entry {
			files["app"] = make([]byte, maxUnpackedBytes+1)
			return registrytest.ReleaseEntries(files)
		}), "more than 128 MB"},
		{"a file that is not what the MANIFEST lists", withEntries(func(files map[string][]byte) []registrytest.Entry {
			files["panel"] = append(files["panel"], '\n')
			return registrytest.ReleaseEntries(files)
		}), "not a complete release"},
		{"a VERSION that is not the image's label", func(d *device) {
			files := registrytest.ReleaseFiles(d.t, "9.9.9", registrytest.Programs("9.9.9"))
			d.publishLayer(registrytest.OCIIndex, registrytest.ReleaseLayer(files))
		}, "labelled version 1.1.0 but holds version"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			d := newDevice(t)
			d.publish(registrytest.OCIIndex)
			test.arrange(d)

			status := d.install(d.start())

			d.assertRefused(status, test.reason)
			t.Logf("reason shown: %s", status.LastResult.Reason)
			if attempt := d.attempt(); attempt.Result != resultRefused || attempt.Reason != status.LastResult.Reason {
				t.Errorf("attempt.json = %+v, want the refusal %q", attempt, status.LastResult.Reason)
			}
			if status.LastResult.FromVersion != runningVersion {
				t.Errorf("from_version = %q, want %s", status.LastResult.FromVersion, runningVersion)
			}
		})
	}
}

func TestInstallIsRefusedWhenAStagedProgramDoesNotBehave(t *testing.T) {
	cases := []struct {
		name    string
		program string
		script  string
		reason  string
	}{
		{"a program that prints another version", "app", "#!/bin/sh\necho 9.9.9\n",
			`the new app says it is version "9.9.9"`},
		{"a program that exits with an error", "panel", "#!/bin/sh\necho no matrix >&2\nexit 3\n",
			"the new panel did not answer --version (exit status 3): no matrix"},
		{"a program that hangs", "updater", "#!/bin/sh\nsleep 30 &\nwait\n", "did not finish within 5s"},
		{"a program that cannot be run at all", "app", "not a program\n", "the new app did not answer --version"},
		{"a self-check that fails", "updater",
			"#!/bin/sh\nif [ \"$1\" = self-check ]; then echo the update server refused the token >&2; exit 1; fi\necho " +
				newVersion + "\n",
			"the new updater failed its self-check (exit status 1): the update server refused the token"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			d := newDevice(t)
			programs := registrytest.Programs(newVersion)
			programs[test.program] = test.script
			d.publishLayer(registrytest.OCIIndex,
				registrytest.ReleaseLayer(registrytest.ReleaseFiles(t, newVersion, programs)))

			status := d.install(d.start())

			d.assertRefused(status, test.reason)
			t.Logf("reason shown: %s", status.LastResult.Reason)
			if attempt := d.attempt(); attempt.Phase != PhaseTesting {
				t.Errorf("refused during %s, want during testing", attempt.Phase)
			}
		})
	}
}

func TestTheStagedSelfCheckIsToldWhichRegistryToTry(t *testing.T) {
	d := newDevice(t)
	programs := registrytest.Programs(newVersion)
	// Succeeds only with exactly the environment the updater promises
	programs["updater"] = "#!/bin/sh\nif [ \"$1\" = self-check ]; then\n" +
		"  [ \"$CELESTIAL_REGISTRY_URL\" = http://registry.test ] && [ -z \"$HOME$LEAKED\" ] && exit 0\n" +
		"  echo environment was: $(env) >&2; exit 1\nfi\necho " + newVersion + "\n"
	d.publishLayer(registrytest.OCIIndex, registrytest.ReleaseLayer(registrytest.ReleaseFiles(t, newVersion, programs)))
	t.Setenv("LEAKED", "from the updater's own environment")
	u := d.start()
	u.config.StagedEnvironment = []string{"CELESTIAL_REGISTRY_URL=http://registry.test"}

	status := d.install(u)

	if calls := d.selector.called("switch"); len(calls) != 1 {
		t.Fatalf("not installed: %+v", status.LastResult)
	}
}

func TestInstallIsRefusedBeforeAnyRequestWhenTheDeviceIsNotReady(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(d *device)
		reason  string
	}{
		{"the clock is not synchronised", func(d *device) { os.Remove(d.syncFlag) },
			"the clock is not set yet; try again in a minute"},
		{"storage is nearly full", func(d *device) { d.free = minFreeBytes - 1 },
			"only 149 MB of storage is free"},
		{"a release is pending", func(d *device) { d.selector.status.Pending = strings.Repeat("a", 64) },
			"a new version is still being confirmed"},
		{"storage is unusable", func(d *device) { d.selector.status.DataUsable = false },
			"the device's storage is unusable"},
		{"the selector does not answer", func(d *device) { d.selector.statusErr = errors.New("exec format error") },
			"the selector did not answer: exec format error"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			d := newDevice(t)
			d.publish(registrytest.OCIIndex)
			u := d.start()
			test.arrange(d)

			status := d.install(u)

			d.assertRefused(status, test.reason)
			if requests := d.registry.Requests(); len(requests) != 0 {
				t.Errorf("the registry was asked %v", requests)
			}
		})
	}
}

func TestNothingIsWrittenToStorageThatIsUnusable(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	d.selector.status.DataUsable = false
	mustMkdir(t, filepath.Join(d.releases(), strings.Repeat("b", 64)))

	d.install(d.start())

	if _, err := os.Stat(filepath.Join(d.data, "state", "attempt.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("attempt.json was written to unusable storage (%v)", err)
	}
	if names := d.releaseNames(); len(names) != 1 {
		t.Errorf("releases = %v; nothing on unusable storage may be tidied", names)
	}
}

func TestACheckWithoutAClockAsksTheRegistryNothing(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	os.Remove(d.syncFlag)
	u := d.start()
	started := d.clock.Now()

	u.RequestCheck()
	u.Wait()

	status := u.Status()
	if status.Error != "the clock is not set yet; try again in a minute" || status.Available != nil {
		t.Errorf("status = %+v", status)
	}
	if waited := d.clock.Now().Sub(started); waited != clockWait {
		t.Errorf("waited %v for the clock, want %v", waited, clockWait)
	}
	if requests := d.registry.Requests(); len(requests) != 0 {
		t.Errorf("the registry was asked %v", requests)
	}
}

func TestAFailedCheckSaysWhyAndKeepsWhatWasFound(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	u := d.start()
	u.RequestCheck()
	u.Wait()

	d.registry.Fault = registrytest.Status("/manifests/", http.StatusTooManyRequests)
	u.RequestCheck()
	u.Wait()

	status := u.Status()
	want := "the update server is limiting requests (429); try again later"
	if status.Error != want {
		t.Errorf("error = %q, want %q", status.Error, want)
	}
	if status.Available == nil || status.Available.ID != published.ID {
		t.Errorf("available = %+v, want what the earlier check found", status.Available)
	}
}

func TestInstallOfTheRunningReleaseSaysItIsUpToDate(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	mustWrite(t, filepath.Join(d.factory, bundle.DigestName), "sha256:"+published.ID+"\n")
	u := d.start()

	u.RequestCheck()
	u.Wait()
	if available := u.Status().Available; available != nil {
		t.Errorf("available = %+v, want nothing: the channel names the running release", available)
	}
	status := d.install(u)

	if status.LastResult == nil || status.LastResult.Reason != "already up to date" {
		t.Errorf("last result = %+v", status.LastResult)
	}
	for _, request := range d.registry.Requests() {
		if strings.Contains(request, "/blobs/"+d.published.Layer.Digest) {
			t.Error("the layer was downloaded although the release is the one running")
		}
	}
}

func TestTheRunningReleaseIsKnownEvenWhenItsDigestFileIsLost(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	d.selector.status.Current = published.ID
	d.selector.status.Running = &Running{ID: published.ID, Slot: "current",
		Directory: filepath.Join(d.releases(), published.ID)}

	status := d.install(d.start())

	if status.LastResult == nil || status.LastResult.Reason != "already up to date" {
		t.Errorf("last result = %+v", status.LastResult)
	}
}

func TestAnUpdateWaitsForAHotDeviceToCool(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	d.celsius = 79.2
	u := d.start()

	d.assertRefused(d.install(u), "the device is too hot (79 °C); try again when it has cooled")

	d.celsius = 60
	d.install(u)
	if calls := d.selector.called("switch"); len(calls) != 1 {
		t.Errorf("selector calls = %v, want one switch once the device had cooled", calls)
	}
}

// installedButNotRunning puts the published release on the device as one that kept failing.
func installedButNotRunning(t *testing.T, d *device) registrytest.Published {
	t.Helper()
	published := d.publish(registrytest.OCIIndex)
	d.install(d.start())
	d.selector.status.Pending, d.selector.status.Current = "", published.ID
	d.selector.calls = nil
	return published
}

func layerWasDownloaded(d *device, since int) bool {
	for _, request := range d.registry.Requests()[since:] {
		if strings.Contains(request, "/blobs/"+d.published.Layer.Digest) {
			return true
		}
	}
	return false
}

func TestAnInstalledReleaseThatIsNotRunningIsTriedAgainWithoutADownload(t *testing.T) {
	d := newDevice(t)
	published := installedButNotRunning(t, d)
	requests := len(d.registry.Requests())

	d.install(d.start())

	if calls := d.selector.called("switch"); len(calls) != 1 || calls[0] != "switch "+published.ID {
		t.Errorf("selector calls = %v, want one switch to %s", calls, published.ID)
	}
	if layerWasDownloaded(d, requests) {
		t.Error("the layer was downloaded although a sound copy is on the device")
	}
}

func TestADamagedCopyOnTheDeviceIsDownloadedAgain(t *testing.T) {
	d := newDevice(t)
	published := installedButNotRunning(t, d)
	directory := filepath.Join(d.releases(), published.ID)
	mustWrite(t, filepath.Join(directory, "app"), "damaged")
	requests := len(d.registry.Requests())

	d.install(d.start())

	if calls := d.selector.called("switch"); len(calls) != 1 {
		t.Errorf("selector calls = %v, want one switch", calls)
	}
	if !layerWasDownloaded(d, requests) {
		t.Error("the damaged copy was not downloaded again")
	}
	if err := bundle.VerifyHashes(directory); err != nil {
		t.Errorf("the release switched to does not verify: %v", err)
	}
}

func TestAReleaseTheSelectorRefusesIsRemovedAgain(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	d.selector.switchErr = errors.New("selector: switch refused: the release directory does not verify")

	status := d.install(d.start())

	if status.LastResult == nil || !strings.Contains(status.LastResult.Reason, "the selector did not switch") {
		t.Errorf("last result = %+v", status.LastResult)
	}
	if names := d.releaseNames(); len(names) != 0 {
		t.Errorf("releases = %v, want the unswitched release gone", names)
	}
}

func TestTwoInstallRequestsAtOnceAreOneJob(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	u := d.start()

	// Hold the first registry request until both callers have their answer
	release := make(chan struct{})
	d.registry.Fault = func(http.ResponseWriter, *http.Request) bool {
		<-release
		return false
	}
	var callers sync.WaitGroup
	statuses := make([]Status, 2)
	for index := range statuses {
		callers.Add(1)
		go func() {
			defer callers.Done()
			statuses[index] = u.RequestInstall()
		}()
	}
	callers.Wait()
	close(release)
	u.Wait()

	for _, status := range statuses {
		if status.Phase != PhasePreparing {
			t.Errorf("a caller was told phase %s, want the running job's phase", status.Phase)
		}
	}
	if calls := d.selector.called(""); !reflect.DeepEqual(calls, []string{"switch " + published.ID}) {
		t.Errorf("selector calls = %v, want one switch", calls)
	}
	downloads := 0
	for _, request := range d.registry.Requests() {
		if strings.HasSuffix(request, "/blobs/"+published.Layer.Digest) {
			downloads++
		}
	}
	if downloads != 1 {
		t.Errorf("the layer was downloaded %d times, want once", downloads)
	}
}

func TestACheckDuringAnInstallDoesNotStartASecondJob(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	u := d.start()
	release := make(chan struct{})
	d.registry.Fault = func(http.ResponseWriter, *http.Request) bool {
		<-release
		return false
	}

	u.RequestInstall()
	status := u.RequestCheck()
	close(release)
	u.Wait()

	if status.Phase != PhasePreparing || u.Status().CheckedAt != "" {
		t.Errorf("a check ran beside the install: %+v", u.Status())
	}
}

func TestAnInstallStoppedHalfWayIsReportedAsInterruptedByTheNextStart(t *testing.T) {
	d := newDevice(t)
	published := d.publish(registrytest.OCIIndex)
	reached := make(chan struct{})
	d.registry.Fault = func(_ http.ResponseWriter, request *http.Request) bool {
		if !strings.HasSuffix(request.URL.Path, "/blobs/"+published.Layer.Digest) {
			return false
		}
		close(reached)
		<-request.Context().Done()
		return true
	}
	u := d.start()

	u.RequestInstall()
	<-reached
	// What a restart or a power cut does to the process in the middle of a download
	d.stop()
	u.Wait()
	d.registry.Fault = nil

	if attempt := d.attempt(); attempt.Result != "" || attempt.Phase != PhaseDownloading {
		t.Fatalf("the stopped updater recorded %+v, want an attempt without an end", attempt)
	}
	next := d.start()
	want := "interrupted during downloading; nothing was changed"
	if result := next.Status().LastResult; result == nil || result.Result != resultInterrupted ||
		result.Reason != want || result.ToVersion != newVersion {
		t.Errorf("last result = %+v, want %q", result, want)
	}
	if attempt := d.attempt(); attempt.Result != resultInterrupted {
		t.Errorf("attempt.json = %+v, want it settled as interrupted", attempt)
	}
	if names := d.releaseNames(); len(names) != 0 {
		t.Errorf("releases = %v, want the staging directory gone", names)
	}

	if d.install(next); len(d.selector.called("switch "+published.ID)) != 1 {
		t.Errorf("a fresh install did not go through: %+v", next.Status().LastResult)
	}
}

func TestACheckShowsTheSelectorsStateAsItIsNow(t *testing.T) {
	d := newDevice(t)
	d.publish(registrytest.OCIIndex)
	u := d.start()
	// What only the selector knows: storage that failed while the updater was running
	d.selector.status.DataUsable = false

	u.RequestCheck()
	u.Wait()

	if status := u.Status(); status.DataUsable || status.Available == nil {
		t.Errorf("status = %+v, want unusable storage and the release that was found", status)
	}
}

package updater

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

var (
	idCurrent  = strings.Repeat("a", 64)
	idPrevious = strings.Repeat("b", 64)
	idTarget   = strings.Repeat("c", 64)
	idStale    = strings.Repeat("d", 64)
)

// withReleases puts release directories, each holding its VERSION, on the device.
func (d *device) withReleases(versions map[string]string) {
	for id, version := range versions {
		mustMkdir(d.t, filepath.Join(d.releases(), id))
		mustWrite(d.t, filepath.Join(d.releases(), id, bundle.VersionName), version+"\n")
	}
}

func (d *device) writeAttempt(attempt Attempt) {
	content, err := json.Marshal(attempt)
	if err != nil {
		d.t.Fatal(err)
	}
	mustWrite(d.t, filepath.Join(d.data, "state", "attempt.json"), string(content))
}

func TestStartDeletesStagingAndEveryReleaseNobodyNames(t *testing.T) {
	d := newDevice(t)
	d.withReleases(map[string]string{idCurrent: "1.0.0", idPrevious: "0.9.0", idStale: "0.8.0", idTarget: "1.1.0"})
	mustMkdir(t, filepath.Join(d.releases(), stagingName))
	mustWrite(t, filepath.Join(d.releases(), stagingName, "app"), "half a download")
	mustWrite(t, filepath.Join(d.releases(), "stray-file"), "x")
	d.selector.status.Current, d.selector.status.Previous = idCurrent, idPrevious
	d.selector.status.Running = &Running{ID: idTarget, Directory: filepath.Join(d.releases(), idTarget), Slot: "previous"}

	d.start()

	names := d.releaseNames()
	sort.Strings(names)
	if want := []string{idCurrent, idPrevious, idTarget}; !reflect.DeepEqual(names, want) {
		t.Errorf("releases after start = %v, want what is current, previous and running", names)
	}
}

func TestStartKeepsEveryReleaseWhenItCannotTellWhatRuns(t *testing.T) {
	d := newDevice(t)
	d.withReleases(map[string]string{idCurrent: "1.0.0", idStale: "0.8.0"})
	mustMkdir(t, filepath.Join(d.releases(), stagingName))
	d.selector.status.Running = nil

	d.start()

	names := d.releaseNames()
	sort.Strings(names)
	if want := []string{idCurrent, idStale}; !reflect.DeepEqual(names, want) {
		t.Errorf("releases after start = %v, want only staging gone", names)
	}
}

func TestStartTouchesNothingOnUnusableStorage(t *testing.T) {
	d := newDevice(t)
	d.withReleases(map[string]string{idStale: "0.8.0"})
	mustMkdir(t, filepath.Join(d.releases(), stagingName))
	d.writeAttempt(Attempt{StartedAt: "2026-12-21T09:00:00Z", TargetID: idTarget, Phase: PhaseDownloading})
	d.selector.status.DataUsable = false

	u := d.start()

	if names := d.releaseNames(); len(names) != 2 {
		t.Errorf("releases after start = %v, want them left alone", names)
	}
	if attempt := d.attempt(); attempt.Result != "" {
		t.Errorf("attempt.json was rewritten: %+v", attempt)
	}
	if status := u.Status(); status.DataUsable || status.LastResult != nil {
		t.Errorf("status = %+v", status)
	}
}

func TestStartFailsWhenTheSelectorCannotBeAsked(t *testing.T) {
	d := newDevice(t)
	u, err := New(Config{Data: d.data, AppURL: d.appURL, Registry: d.registry.Settings("stable"), Selector: d.selector})
	if err != nil {
		t.Fatal(err)
	}
	d.selector.statusErr = errPowerCut

	if err := u.Start(t.Context()); err == nil {
		t.Error("Start succeeded without the selector's answer")
	}
}

func TestTheLastResultIsSettledFromTheAttemptAndTheSelectorsOutcome(t *testing.T) {
	const early, middle, late = "2026-12-21T08:00:00Z", "2026-12-21T09:00:00Z", "2026-12-21T09:30:00Z"
	unfinished := Attempt{StartedAt: middle, TargetID: idTarget, TargetVersion: "1.1.0", Phase: PhaseDownloading}
	switched := Attempt{StartedAt: middle, TargetID: idTarget, TargetVersion: "1.1.0", Phase: PhaseSwitching}
	refused := Attempt{StartedAt: middle, TargetID: idTarget, TargetVersion: "1.1.0", Phase: PhaseTesting,
		Result: resultRefused, Reason: "the new panel did not answer"}
	rolledBack := func(at string) *Outcome {
		return &Outcome{At: at, From: idCurrent, To: idTarget, Result: "rolled_back", Reason: "did not start"}
	}
	interrupted := &LastResult{At: middle, Result: resultInterrupted,
		Reason: "interrupted during downloading; nothing was changed", FromVersion: runningVersion, ToVersion: "1.1.0"}

	cases := []struct {
		name    string
		attempt *Attempt
		outcome *Outcome
		pending string
		want    *LastResult
	}{
		{"nothing ever happened", nil, nil, "", nil},
		{"only the selector has a story", nil,
			&Outcome{At: early, From: idPrevious, To: idCurrent, Result: "installed"}, "",
			&LastResult{At: early, Result: "installed", FromVersion: "0.9.0", ToVersion: runningVersion}},
		{"an attempt was cut off before the switch", &unfinished, nil, "", interrupted},
		{"an attempt was cut off and the outcome is about an older change", &unfinished,
			&Outcome{At: early, From: idPrevious, To: idCurrent, Result: "installed"}, "", interrupted},
		{"an attempt was cut off and an old outcome names the same release", &unfinished, rolledBack(early), "",
			interrupted},
		{"the release of the attempt is still on trial", &switched,
			&Outcome{At: early, From: idPrevious, To: idCurrent, Result: "installed"}, idTarget,
			&LastResult{At: early, Result: "installed", FromVersion: "0.9.0", ToVersion: runningVersion}},
		{"the release of the attempt was rolled back", &switched, rolledBack(late), "",
			&LastResult{At: late, Result: "rolled_back", Reason: "did not start", FromVersion: runningVersion,
				ToVersion: "1.1.0"}},
		{"a refusal is the latest news", &refused, rolledBack(early), "",
			&LastResult{At: middle, Result: resultRefused, Reason: "the new panel did not answer",
				FromVersion: runningVersion, ToVersion: "1.1.0"}},
		{"a refusal was followed by a change of release", &refused,
			&Outcome{At: late, From: idCurrent, To: idPrevious, Result: "installed", Reason: "reverted by the user"}, "",
			&LastResult{At: late, Result: "installed", Reason: "reverted by the user", FromVersion: runningVersion,
				ToVersion: "0.9.0"}},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			d := newDevice(t)
			d.withReleases(map[string]string{idCurrent: runningVersion, idPrevious: "0.9.0"})
			d.selector.status = SelectorStatus{
				Current: idCurrent, Previous: idPrevious, Pending: test.pending, LastOutcome: test.outcome,
				Running:    &Running{ID: idCurrent, Directory: filepath.Join(d.releases(), idCurrent), Slot: "current"},
				DataUsable: true,
			}
			if test.attempt != nil {
				d.writeAttempt(*test.attempt)
			}

			got := d.start().Status().LastResult

			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("last result = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestAKeptReleaseThatFailedLaterIsNotStillCalledInstalled(t *testing.T) {
	d := newDevice(t)
	d.withReleases(map[string]string{idCurrent: newVersion, idPrevious: runningVersion})
	d.writeAttempt(Attempt{StartedAt: "2026-12-20T09:55:00Z", TargetID: idCurrent, TargetVersion: newVersion,
		Phase: PhaseSwitching, Result: resultInstalled})
	const reason = "it worked at first, but then celestial-app.service kept failing"
	d.selector.status = SelectorStatus{
		Current: idCurrent, Previous: idPrevious, DataUsable: true,
		Running: &Running{ID: idPrevious, Directory: filepath.Join(d.releases(), idPrevious), Slot: "previous"},
		LastOutcome: &Outcome{At: "2026-12-21T09:00:00Z", From: idPrevious, To: idCurrent, Result: "rolled_back",
			Reason: reason},
	}

	status := d.start().Status()

	want := &LastResult{At: "2026-12-21T09:00:00Z", Result: "rolled_back", Reason: reason,
		FromVersion: runningVersion, ToVersion: newVersion}
	if !reflect.DeepEqual(status.LastResult, want) || status.Version != runningVersion {
		t.Errorf("version %s, last result %+v, want %+v", status.Version, status.LastResult, want)
	}
}

func TestAnAttemptRecordThatIsDamagedDoesNotStopTheUpdater(t *testing.T) {
	d := newDevice(t)
	mustWrite(t, filepath.Join(d.data, "state", "attempt.json"), "{ not json")

	if result := d.start().Status().LastResult; result != nil {
		t.Errorf("last result = %+v, want none", result)
	}
}

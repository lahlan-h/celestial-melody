package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/updater"
)

// The words of the preview's update switch.
const (
	updateNone       = "none"
	updateAvailable  = "available"
	updateInstalling = "installing"
	updateFailed     = "failed"
)

func isUpdateState(name string) bool {
	return slices.Contains([]string{updateNone, updateAvailable, updateInstalling, updateFailed}, name)
}

// A pretended install and a pretended way back, each phase with how long it takes. The new version runs from
// the start of the last phase on.
var (
	simulatedInstall = []simulatedPhase{
		{updater.PhasePreparing, 2 * time.Second},
		{updater.PhaseDownloading, 8 * time.Second},
		{updater.PhaseVerifying, 2 * time.Second},
		{updater.PhaseTesting, 3 * time.Second},
		{updater.PhaseSwitching, 3 * time.Second},
		{updater.PhaseConfirming, 6 * time.Second},
	}
	simulatedRevert = []simulatedPhase{{updater.PhaseReverting, 3 * time.Second}}
)

type simulatedPhase struct {
	phase  updater.Phase
	length time.Duration
}

// simulatedUpdater is the updater of the preview. It installs nothing: it goes through the phases, and the
// version it says is running changes.
type simulatedUpdater struct {
	offline *atomic.Bool
	// notes are the running version's own, which the pretended next version is offered with.
	notes []string

	mutex     sync.Mutex
	version   string
	previous  string
	available string
	checkedAt string
	failure   string
	last      *updater.LastResult

	// job is what is going on since jobBegan, nil for nothing, and target is the version it leads to.
	job      []simulatedPhase
	jobBegan time.Time
	target   string
}

func (u *simulatedUpdater) runningVersion() string {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.settle()
	return u.version
}

// state is the position of the preview's switch.
func (u *simulatedUpdater) state() string {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.settle()
	switch {
	case u.job != nil:
		return updateInstalling
	case u.last != nil && u.last.Result != resultInstalled:
		return updateFailed
	case u.available != "":
		return updateAvailable
	default:
		return updateNone
	}
}

// pretend puts the updater in one of the switch's positions.
func (u *simulatedUpdater) pretend(state string) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.settle()
	u.job, u.last, u.failure = nil, nil, ""
	u.available, u.checkedAt = "", now()
	if state == updateNone {
		return
	}

	next := versionAfter(u.version)
	u.available = next
	switch state {
	case updateInstalling:
		u.begin(simulatedInstall, next)
	case updateFailed:
		u.last = &updater.LastResult{
			At: now(), Result: "rolled_back", Reason: "the panel did not light up within 150 seconds",
			FromVersion: u.version, ToVersion: next,
		}
	}
}

// call implements updaterLink.
func (u *simulatedUpdater) call(
	_ context.Context, _, path string, _ time.Duration,
) (code int, body []byte, err error) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.settle()

	code = http.StatusAccepted
	switch path {
	case "/v1/status":
		code = http.StatusOK
	case "/v1/check":
		u.failure = ""
		if u.offline.Load() {
			u.failure = "the update server could not be reached"
		} else {
			u.checkedAt = now()
		}
	case "/v1/install":
		if u.job == nil && u.available != "" {
			u.begin(simulatedInstall, u.available)
		}
	case "/v1/revert":
		if u.job != nil || u.previous == "" {
			body, err = json.Marshal(map[string]string{"error": "there is nothing to go back to"})
			return http.StatusConflict, body, err
		}
		u.begin(simulatedRevert, u.previous)
	default:
		return 0, nil, fmt.Errorf("the preview has no %s", path)
	}
	body, err = json.Marshal(u.status())
	return code, body, err
}

func (u *simulatedUpdater) begin(job []simulatedPhase, target string) {
	u.job, u.jobBegan, u.target = job, time.Now(), target
}

// settle brings the version and the last result up to this moment. The caller holds the lock.
func (u *simulatedUpdater) settle() {
	if u.job == nil {
		return
	}
	phase := u.phase()
	if phase != updater.PhaseConfirming && phase != updater.PhaseIdle {
		return
	}
	if u.version != u.target {
		u.version, u.previous = u.target, u.version
	}
	if phase == updater.PhaseIdle {
		u.last = &updater.LastResult{
			At: now(), Result: resultInstalled, FromVersion: u.previous, ToVersion: u.version,
		}
		if len(u.job) == len(simulatedRevert) {
			u.last.Reason = "reverted by the user"
		}
		u.job, u.available = nil, ""
	}
}

func (u *simulatedUpdater) phase() updater.Phase {
	elapsed := time.Since(u.jobBegan)
	for _, step := range u.job {
		if elapsed < step.length {
			return step.phase
		}
		elapsed -= step.length
	}
	return updater.PhaseIdle
}

func (u *simulatedUpdater) status() updater.Status {
	status := updater.Status{
		Version:     u.version,
		Running:     &updater.RunningRelease{ID: "preview-" + u.version, Slot: "current"},
		DataUsable:  true,
		DataMounted: true,
		Phase:       u.phase(),
		CheckedAt:   u.checkedAt,
		LastResult:  u.last,
		Error:       u.failure,
	}
	if u.previous == "" {
		status.Running.Slot = "factory"
	} else {
		status.Previous = "preview-" + u.previous
	}
	if u.available != "" {
		status.Available = &updater.Available{
			ID: "preview-" + u.available, Version: u.available, Notes: u.notes,
		}
	}
	return status
}

// versionAfter is the next version, as far as there is one: a build without a version is just newer.
func versionAfter(version string) string {
	var major, minor, patch int
	if _, err := fmt.Sscanf(version, "%d.%d.%d", &major, &minor, &patch); err != nil {
		return version + "-next"
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch+1)
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

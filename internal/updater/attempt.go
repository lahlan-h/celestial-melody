package updater

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

const (
	resultInstalled   = "installed"
	resultRefused     = "refused"
	resultInterrupted = "interrupted"
	// The real file is a few hundred bytes.
	maxAttemptBytes = 64 << 10
)

// Attempt is the content of attempt.json: the install this updater last began. An empty Result
// means it had not ended when the file was written, either because the process was stopped or
// because the install reached the switch, after which the selector's outcome tells the rest.
type Attempt struct {
	StartedAt     string `json:"started_at"`
	TargetID      string `json:"target_id"`
	TargetVersion string `json:"target_version"`
	Phase         Phase  `json:"phase"`
	Result        string `json:"result"`
	Reason        string `json:"reason"`
}

func (u *Updater) attemptPath() string { return filepath.Join(u.config.Data, "state", "attempt.json") }

func (u *Updater) writeAttempt(attempt Attempt) error {
	content, err := json.Marshal(attempt)
	if err != nil {
		return fmt.Errorf("encode the attempt: %w", err)
	}
	return u.files.WriteAtomic(u.attemptPath(), append(content, '\n'))
}

// readAttempt returns the recorded attempt, or nil when there is none.
func (u *Updater) readAttempt() (*Attempt, error) {
	file, err := os.Open(u.attemptPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maxAttemptBytes))
	if err != nil {
		return nil, err
	}
	var attempt Attempt
	if err := json.Unmarshal(content, &attempt); err != nil {
		return nil, fmt.Errorf("%s is not the expected JSON: %w", u.attemptPath(), err)
	}
	return &attempt, nil
}

// settleAttempt works out, at start, how the last attempt ended. An attempt that never recorded an
// end was either cut off or went on to the switch; the selector's outcome says which.
func (u *Updater) settleAttempt(status SelectorStatus) {
	attempt, err := u.readAttempt()
	if err != nil {
		// The record only feeds the dashboard; a damaged one is not worth stopping for
		u.config.Log.Printf("the record of the last attempt is unusable: %v", err)
		attempt = nil
	}

	outcome := status.LastOutcome
	fromOutcome := u.resultOfOutcome(outcome, attempt)
	var result *LastResult
	switch {
	case attempt == nil:
		result = fromOutcome
	case attempt.Result != "":
		result = u.resultOfAttempt(*attempt)
		if outcome != nil && isNewer(outcome.At, attempt.StartedAt) {
			result = fromOutcome
		}
	case attempt.TargetID != "" && attempt.TargetID == status.Pending:
		// Still on trial: this attempt ends when the selector commits it or rolls it back
		result = fromOutcome
	case outcome != nil && attempt.TargetID != "" && outcome.To == attempt.TargetID &&
		isNewer(outcome.At, attempt.StartedAt):
		result = fromOutcome
	default:
		attempt.Result = resultInterrupted
		attempt.Reason = fmt.Sprintf("interrupted during %s; nothing was changed", attempt.Phase)
		if err := u.writeAttempt(*attempt); err != nil {
			u.config.Log.Printf("record the interrupted attempt: %v", err)
		}
		result = u.resultOfAttempt(*attempt)
	}

	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.lastResult = result
}

// isNewer reports whether one RFC 3339 time is not before another. Unreadable times are not newer.
func isNewer(at, than string) bool {
	first, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return false
	}
	second, err := time.Parse(time.RFC3339, than)
	if err != nil {
		return false
	}
	return !first.Before(second)
}

func (u *Updater) resultOfAttempt(attempt Attempt) *LastResult {
	return &LastResult{
		At: attempt.StartedAt, Result: attempt.Result, Reason: attempt.Reason,
		// An attempt that ended here changed nothing, so it was made by the release still running
		FromVersion: u.config.Version, ToVersion: attempt.TargetVersion,
	}
}

func (u *Updater) resultOfOutcome(outcome *Outcome, attempt *Attempt) *LastResult {
	if outcome == nil {
		return nil
	}
	return &LastResult{
		At: outcome.At, Result: outcome.Result, Reason: outcome.Reason,
		FromVersion: u.versionOf(outcome.From, attempt), ToVersion: u.versionOf(outcome.To, attempt),
	}
}

// versionOf finds the version of a release id for the dashboard, or "" when nothing on the device
// knows it any more.
func (u *Updater) versionOf(id string, attempt *Attempt) string {
	u.mutex.Lock()
	running := u.selector.Running
	u.mutex.Unlock()

	// The selector records the factory release as no id at all
	isRunning := running != nil && (id == running.ID || (id == "" && running.Slot == "factory"))
	switch {
	case isRunning:
		return u.config.Version
	case !validID(id):
		return ""
	case attempt != nil && attempt.TargetID == id:
		// A release that was rolled back has been deleted, but the attempt remembers its version
		return attempt.TargetVersion
	}
	version, err := bundle.ReadVersion(filepath.Join(u.releasesDirectory(), id))
	if err != nil {
		return ""
	}
	return version
}

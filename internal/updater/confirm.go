package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

const (
	// A release is kept once the app and the panel have been well for this long without a break.
	confirmWindow = 60 * time.Second
	// Past this the release is given up. The selector's own deadline, at 180 s, is the backstop for
	// a release whose updater cannot even do that.
	confirmDeadline = 150 * time.Second
	// The app's health holds the panel's report of the last second. Asked any less often, a stutter in
	// every other second could fall between two looks each time.
	confirmPoll     = time.Second
	appRequestLimit = 3 * time.Second
	// A panel that over the whole minute shows fewer of the frames it asked for than this is visibly
	// stuttering. One second is no measure: two late frames in it are already less than this.
	minAnsweredRatio = 0.95
)

// look is one good answer of the app: when it came and the share of the frames shown in time.
type look struct {
	at            time.Time
	answeredRatio float64
}

// confirm judges the release this updater belongs to while it is on trial, and tells the selector
// to keep it or to go back. It uses nothing but this device: a network that is down must never
// cost a good release.
func (u *Updater) confirm(ctx context.Context) {
	clock := u.config.Clock
	deadline := clock.Now().Add(confirmDeadline)
	var healthySince time.Time
	// looks are the good answers of the last minute without a break. Empty after any other answer.
	var looks []look
	missing := "the app never answered"

	for {
		answeredRatio, problem := u.probeApp(ctx)
		if ctx.Err() != nil {
			return
		}
		now := clock.Now()
		if problem == "" {
			if len(looks) == 0 {
				healthySince = now
			}
			looks = append(looks, look{now, answeredRatio})
			for now.Sub(looks[0].at) > confirmWindow {
				looks = looks[1:]
			}
			if now.Sub(healthySince) >= confirmWindow {
				average := averageRatio(looks)
				if average >= minAnsweredRatio {
					u.keep(ctx, deadline)
					return
				}
				missing = fmt.Sprintf("the panel showed only %v%% of its frames in time", math.Round(average*1000)/10)
			}
		} else {
			looks, missing = nil, problem
		}
		if !now.Before(deadline) {
			u.rollBack(ctx, "it did not stay healthy for a minute: "+missing)
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-clock.After(confirmPoll):
		}
	}
}

func averageRatio(looks []look) float64 {
	sum := 0.0
	for _, one := range looks {
		sum += one.answeredRatio
	}
	return sum / float64(len(looks))
}

// keep has the selector commit the release that has proved healthy, and tries until the deadline: one
// write that fails must not cost a good release.
func (u *Updater) keep(ctx context.Context, deadline time.Time) {
	for {
		err := u.config.Selector.Commit(ctx)
		status, statusErr := u.refreshSelector(ctx)
		if statusErr != nil {
			u.config.Log.Printf("selector status: %v", statusErr)
		}
		// A commit can be on the card although the call failed, and would be refused a second time
		isRecorded := statusErr == nil && status.Pending == "" &&
			status.Running != nil && status.Current == status.Running.ID
		if err == nil || isRecorded {
			if statusErr == nil {
				u.recordKept(status)
			}
			return
		}

		u.config.Log.Printf("the new release is healthy but the selector did not commit it: %v", err)
		if !u.config.Clock.Now().Before(deadline) {
			u.rollBack(ctx, "it was healthy, but the device could not record that: "+err.Error())
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-u.config.Clock.After(confirmPoll):
		}
	}
}

// recordKept closes the attempt that led to the release just committed, and shows how it ended.
func (u *Updater) recordKept(status SelectorStatus) {
	// The attempt on disk is the one that led here; it knows the version of what was replaced
	attempt, _ := u.readAttempt()
	result := u.resultOfOutcome(status.LastOutcome, attempt)
	if attempt != nil && status.Pending == "" {
		// Closed, or it would pass for an interrupted install once a later change of release is the
		// selector's last outcome
		attempt.Result = resultInstalled
		if err := u.writeAttempt(*attempt); err != nil {
			u.config.Log.Printf("record the finished attempt: %v", err)
		}
	}
	u.mutex.Lock()
	defer u.mutex.Unlock()
	u.lastResult = result
}

func (u *Updater) rollBack(ctx context.Context, reason string) {
	u.config.Log.Printf("rolling back: %s", reason)
	if err := u.config.Selector.Rollback(ctx, reason); err != nil {
		u.config.Log.Printf("the selector did not roll back: %v", err)
		return
	}
	u.awaitRestart(ctx)
}

// probeApp returns what is missing for the release to count as healthy right now, or "" when nothing
// is. The share of the frames shown in time is for the caller to judge, unless there were none.
func (u *Updater) probeApp(ctx context.Context) (answeredRatio float64, problem string) {
	status, body, err := u.getFromApp(ctx, "/healthz", nil)
	if err != nil {
		return 0, "the app did not answer its health check"
	}
	if status != http.StatusOK {
		return 0, fmt.Sprintf("the app's health check answered %d", status)
	}
	var health struct {
		Version string `json:"version"`
		Ready   bool   `json:"ready"`
		Panel   struct {
			Connected     bool    `json:"connected"`
			AnsweredRatio float64 `json:"answered_ratio"`
			Lit           bool    `json:"lit"`
		} `json:"panel"`
	}
	if err := json.Unmarshal(body, &health); err != nil {
		return 0, "the app's health check did not answer with JSON"
	}
	switch {
	case health.Version != u.config.Version:
		return 0, fmt.Sprintf("the app is version %.40q, not %s", health.Version, u.config.Version)
	case !health.Ready:
		return 0, "the app was not ready"
	case !health.Panel.Connected:
		return 0, "the panel was not connected to the app"
	case !health.Panel.Lit:
		return 0, "the panel never lit up"
	case health.Panel.AnsweredRatio <= 0:
		return 0, "the panel showed none of the app's frames"
	}

	status, body, err = u.getFromApp(ctx, "/", nil)
	switch {
	case err != nil:
		return 0, "the dashboard page did not load"
	case status != http.StatusOK:
		return 0, fmt.Sprintf("the dashboard page answered %d", status)
	case len(body) == 0:
		return 0, "the dashboard page was empty"
	}
	return health.Panel.AnsweredRatio, ""
}

// getFromApp fetches one page of the app, with a cookie unless it is nil, reading no more of it than a
// health answer needs.
func (u *Updater) getFromApp(
	ctx context.Context, path string, cookie *http.Cookie,
) (status int, body []byte, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.config.AppURL+path, nil)
	if err != nil {
		return 0, nil, err
	}
	if cookie != nil {
		request.AddCookie(cookie)
	}
	response, err := u.app.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()

	body, err = io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return 0, nil, err
	}
	return response.StatusCode, body, nil
}

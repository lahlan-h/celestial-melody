package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// A release is kept once the app and the panel have been well for this long without a break.
	confirmWindow = 60 * time.Second
	// Past this the release is given up. The selector's own deadline, at 180 s, is the backstop for
	// a release whose updater cannot even do that.
	confirmDeadline = 150 * time.Second
	confirmPoll     = 2 * time.Second
	appRequestLimit = 3 * time.Second
	// A panel that shows fewer of the frames it asked for than this is visibly stuttering.
	minAnsweredRatio = 0.95
)

// confirm judges the release this updater belongs to while it is on trial, and tells the selector
// to keep it or to go back. It uses nothing but this device: a network that is down must never
// cost a good release.
func (u *Updater) confirm(ctx context.Context) {
	clock := u.config.Clock
	started := clock.Now()
	var healthySince time.Time
	healthy := false
	missing := "the app never answered"

	for {
		problem := u.probeApp(ctx)
		if ctx.Err() != nil {
			return
		}
		now := clock.Now()
		if problem == "" {
			if !healthy {
				healthy, healthySince = true, now
			}
			if now.Sub(healthySince) >= confirmWindow {
				u.commit(ctx)
				return
			}
		} else {
			healthy, missing = false, problem
		}
		if now.Sub(started) >= confirmDeadline {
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

func (u *Updater) commit(ctx context.Context) {
	if err := u.config.Selector.Commit(ctx); err != nil {
		u.config.Log.Printf("the new release is healthy but the selector did not commit it: %v", err)
	}
	status, err := u.refreshSelector(ctx)
	if err != nil {
		u.config.Log.Printf("selector status: %v", err)
		return
	}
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

// probeApp returns what is missing for the release to count as healthy right now, or "" when
// nothing is.
func (u *Updater) probeApp(ctx context.Context) string {
	status, body, err := u.getFromApp(ctx, "/healthz")
	if err != nil {
		return "the app did not answer its health check"
	}
	if status != http.StatusOK {
		return fmt.Sprintf("the app's health check answered %d", status)
	}
	var health struct {
		Version string `json:"version"`
		Ready   bool   `json:"ready"`
		Panel   struct {
			Connected     bool    `json:"connected"`
			AnsweredRatio float64 `json:"answered_ratio"`
			Lit           bool    `json:"lit"`
			OffForHeat    bool    `json:"off_for_heat"`
		} `json:"panel"`
	}
	if err := json.Unmarshal(body, &health); err != nil {
		return "the app's health check did not answer with JSON"
	}
	switch {
	case health.Version != u.config.Version:
		return fmt.Sprintf("the app is version %.40q, not %s", health.Version, u.config.Version)
	case !health.Ready:
		return "the app was not ready"
	case !health.Panel.Connected:
		return "the panel was not connected to the app"
	case health.Panel.OffForHeat:
		// Dark on purpose: a hot device is not the new release's fault
	case health.Panel.AnsweredRatio < minAnsweredRatio:
		return fmt.Sprintf("the panel showed only %.0f%% of its frames in time", health.Panel.AnsweredRatio*100)
	case !health.Panel.Lit:
		return "the panel never lit up"
	}

	status, body, err = u.getFromApp(ctx, "/")
	switch {
	case err != nil:
		return "the dashboard page did not load"
	case status != http.StatusOK:
		return fmt.Sprintf("the dashboard page answered %d", status)
	case len(body) == 0:
		return "the dashboard page was empty"
	}
	return ""
}

// getFromApp fetches one page of the app, reading no more of it than a health answer needs.
func (u *Updater) getFromApp(ctx context.Context, path string) (status int, body []byte, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.config.AppURL+path, nil)
	if err != nil {
		return 0, nil, err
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

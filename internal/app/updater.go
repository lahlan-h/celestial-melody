package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/httpguard"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

const (
	updaterPollInterval = 2 * time.Second
	// The status page is polled, and tools read it with a five-second limit: a slow updater must
	// cost it far less than that
	updaterStatusLimit = 2 * time.Second
	// Going back runs the selector before it answers
	updaterActionLimit = 30 * time.Second
	// The updater's status is a few kilobytes, most of it the notes of the release on offer
	maxUpdaterBody = 64 << 10

	// The updater's own word for a release that was kept. It has others, all of them for a failure.
	resultInstalled = "installed"
)

// updaterLink is how the app talks to the updater of its release.
type updaterLink interface {
	// call makes one request and returns the answer as it came.
	call(ctx context.Context, method, path string, limit time.Duration) (code int, body []byte, err error)
}

// isInstalling is false for a check, which changes nothing.
func isInstalling(phase updater.Phase) bool {
	return phase != updater.PhaseIdle && phase != updater.PhaseChecking
}

// followUpdater asks the updater how it is doing until the context ends. An updater that does not answer
// leaves its last word standing.
func (a *App) followUpdater(ctx context.Context) {
	ticker := time.NewTicker(updaterPollInterval)
	defer ticker.Stop()
	for {
		var report *updater.Status
		if err := json.Unmarshal(a.askUpdater(ctx).Status, &report); err == nil && report != nil {
			a.updaterSeen.Store(report)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// updaterStatus is the updater's own status, or the reason there is none.
type updaterStatus struct {
	Status json.RawMessage `json:"status"`
	Error  string          `json:"error"`
}

// askUpdater fetches the updater's status. An updater that is down or talks nonsense is a fact to
// report, not a failure of this app's own status.
func (a *App) askUpdater(ctx context.Context) updaterStatus {
	code, body, err := a.updater.call(ctx, http.MethodGet, "/v1/status", updaterStatusLimit)
	switch {
	case err != nil:
		return updaterStatus{Error: "the updater did not answer: " + err.Error()}
	case code != http.StatusOK:
		return updaterStatus{Error: fmt.Sprintf("the updater answered %d", code)}
	case !isJSONObject(body):
		return updaterStatus{Error: "the updater answered with something that is not its status"}
	}
	return updaterStatus{Status: body}
}

// forwardToUpdater passes one of the update buttons on to the updater and its answer back.
func (a *App) forwardToUpdater(action string) http.HandlerFunc {
	return func(response http.ResponseWriter, request *http.Request) {
		// Not the request's context: a phone that walks away must not cut the updater off mid-answer
		ctx := context.WithoutCancel(request.Context())
		code, body, err := a.updater.call(ctx, http.MethodPost, "/v1/"+action, updaterActionLimit)
		switch {
		case err != nil:
			writeError(response, http.StatusBadGateway, "the updater did not answer: "+err.Error())
		case !isJSONObject(body):
			writeError(response, http.StatusBadGateway,
				fmt.Sprintf("the updater answered %d with something that is not JSON", code))
		default:
			response.Header().Set("Content-Type", "application/json")
			response.Header().Set("Cache-Control", "no-store")
			response.WriteHeader(code)
			response.Write(body)
		}
	}
}

func isJSONObject(body []byte) bool {
	var object map[string]json.RawMessage
	return json.Unmarshal(body, &object) == nil && object != nil
}

// updaterClient is the link to the updater on this device.
type updaterClient struct {
	address string
	http    *http.Client
}

func newUpdaterClient(address string) *updaterClient {
	// The updater is on this device: a proxy from the environment has no business in between
	return &updaterClient{address: address, http: &http.Client{Transport: &http.Transport{}}}
}

func (client *updaterClient) call(
	ctx context.Context, method, path string, limit time.Duration,
) (code int, body []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	var payload io.Reader
	if method == http.MethodPost {
		payload = strings.NewReader("{}")
	}
	request, err := http.NewRequestWithContext(ctx, method, client.address+path, payload)
	if err != nil {
		return 0, nil, err
	}
	if method == http.MethodPost {
		// The updater applies the same guard as this app does
		request.Header.Set(httpguard.HeaderName, "1")
		request.Header.Set("Content-Type", "application/json")
	}

	answer, err := client.http.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer answer.Body.Close()

	body, err = io.ReadAll(io.LimitReader(answer.Body, maxUpdaterBody+1))
	if err != nil {
		return 0, nil, err
	}
	if len(body) > maxUpdaterBody {
		return 0, nil, fmt.Errorf("its answer is larger than %d bytes", maxUpdaterBody)
	}
	return answer.StatusCode, body, nil
}

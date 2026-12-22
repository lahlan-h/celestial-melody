package app

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
)

// One request that got no answer is Wi-Fi or a server dropping out for a moment; this many in a row are not.
const missesBeforeOffline = 2

// internet carries what the display asks of the weather service and of Spotify, and notes whether anybody answers.
// The home Wi-Fi goes on when the connection behind it fails, so being on it proves nothing.
type internet struct {
	next   http.RoundTripper
	misses atomic.Int32
}

// isReachable is true until requests stay without an answer. An answer that refuses is an answer.
func (connection *internet) isReachable() bool { return connection.misses.Load() < missesBeforeOffline }

func (connection *internet) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := connection.next.RoundTrip(request)
	switch {
	case err == nil:
		connection.misses.Store(0)
	// Nobody waited for the answer any more
	case !errors.Is(request.Context().Err(), context.Canceled):
		connection.misses.Add(1)
	}
	return response, err
}

// CloseIdleConnections passes on what http.Client asks of its transport.
func (connection *internet) CloseIdleConnections() {
	if transport, isCloser := connection.next.(interface{ CloseIdleConnections() }); isCloser {
		transport.CloseIdleConnections()
	}
}

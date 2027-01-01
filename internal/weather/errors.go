package weather

import (
	"context"
	"errors"
	"net"
)

// ErrorKind says what went wrong with the weather service.
type ErrorKind int

const (
	// Unreachable: no answer could be fetched (no network, no DNS, refused, cut short, bad certificate).
	Unreachable ErrorKind = iota + 1
	// Timeout: the service did not answer in time.
	Timeout
	// RateLimited: the service asked for fewer requests (429).
	RateLimited
	// Refused: the service would not answer this request (any other status under 500).
	Refused
	// ServerError: the service is in trouble itself (5xx).
	ServerError
	// Malformed: the answer was too large or not what the service documents.
	Malformed
)

var reasons = map[ErrorKind]string{
	Unreachable: "Couldn't reach the weather service.",
	Timeout:     "The weather service took too long to answer.",
	RateLimited: "The weather service is busy.",
	Refused:     "The weather service refused the request.",
	ServerError: "The weather service isn't working at the moment.",
	Malformed:   "The weather service sent an answer the display couldn't read.",
}

// ServiceIsBusy is what is said of a request that the service, or the display before it, has no place for.
var ServiceIsBusy = reasons[RateLimited]

// Error is every failure of a request. Its text is a sentence for the dashboard; Cause is for the log.
type Error struct {
	Kind  ErrorKind
	Cause error
}

func (e *Error) Error() string { return reasons[e.Kind] }

func (e *Error) Unwrap() error { return e.Cause }

// KindOf returns the kind of a weather error, or 0 for any other error.
func KindOf(err error) ErrorKind {
	var failure *Error
	if errors.As(err, &failure) {
		return failure.Kind
	}
	return 0
}

// transportError turns a failed request or a failed read of its body into an Error.
func transportError(err error) error {
	var network net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &network) && network.Timeout()) {
		return &Error{Kind: Timeout, Cause: err}
	}
	return &Error{Kind: Unreachable, Cause: err}
}

package registry

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
)

// Kind says what went wrong with the registry, so a caller can tell a network that is down from an
// image that is wrong.
type Kind int

const (
	// Unreachable: no connection could be made (no network, no DNS, refused).
	Unreachable Kind = iota + 1
	// Interrupted: the connection was lost or ended before the whole body arrived.
	Interrupted
	// Timeout: one of the deadlines passed.
	Timeout
	// ClockWrong: the registry's certificate is not valid at the device's date.
	ClockWrong
	// BadCertificate: the registry's certificate was refused for another reason.
	BadCertificate
	// Unauthorised: 401 or 403, or a challenge this client cannot answer anonymously.
	Unauthorised
	// NotFound: 404.
	NotFound
	// RateLimited: 429.
	RateLimited
	// ServerError: 5xx.
	ServerError
	// WrongShape: the registry answered, but not with an image this device accepts.
	WrongShape
	// Damaged: the bytes received do not match their digest.
	Damaged
)

// Error is every failure this package reports. Its text is a plain reason fit for the dashboard.
type Error struct {
	Kind   Kind
	Reason string
	Cause  error
}

func (e *Error) Error() string { return e.Reason }

func (e *Error) Unwrap() error { return e.Cause }

// KindOf returns the kind of a registry error, or 0 for any other error.
func KindOf(err error) Kind {
	var failure *Error
	if errors.As(err, &failure) {
		return failure.Kind
	}
	return 0
}

func wrongShape(format string, arguments ...any) *Error {
	detail := fmt.Sprintf(format, arguments...)
	return &Error{Kind: WrongShape, Reason: "the image is not in the form this device accepts: " + detail}
}

// errBodyIdle is the cancellation cause when a body stopped arriving.
var errBodyIdle = errors.New("no data arrived within the idle limit")

// transportError turns a failed request or a failed body read into an Error. A cancellation by the
// caller is passed through untouched, because a shutdown is not a registry failure.
func transportError(ctx context.Context, what string, err error) error {
	var known *Error
	if errors.As(err, &known) {
		return err
	}
	if errors.Is(context.Cause(ctx), errBodyIdle) {
		return &Error{Kind: Timeout, Reason: "the download of " + what + " stalled", Cause: err}
	}

	var invalid x509.CertificateInvalidError
	if errors.As(err, &invalid) && invalid.Reason == x509.Expired {
		// A device without a clock battery starts in the past, where every certificate is "not yet
		// valid": far more likely than a registry serving an expired one
		reason := "the registry's certificate is not valid at this device's date; the clock may not be set yet"
		return &Error{Kind: ClockWrong, Reason: reason, Cause: err}
	}
	var unknownAuthority x509.UnknownAuthorityError
	var wrongHost x509.HostnameError
	var verification *tls.CertificateVerificationError
	if errors.As(err, &invalid) || errors.As(err, &unknownAuthority) || errors.As(err, &wrongHost) ||
		errors.As(err, &verification) {
		reason := "the registry's certificate was not accepted: " + rootCause(err).Error()
		return &Error{Kind: BadCertificate, Reason: reason, Cause: err}
	}

	var network net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &network) && network.Timeout()) {
		return &Error{Kind: Timeout, Reason: "the registry did not answer in time for " + what, Cause: err}
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return &Error{Kind: Interrupted, Reason: "the download of " + what + " was cut short", Cause: err}
	}

	var operation *net.OpError
	if errors.As(err, &operation) && operation.Op == "dial" {
		reason := "could not reach the registry for " + what + ": " + rootCause(err).Error()
		return &Error{Kind: Unreachable, Reason: reason, Cause: err}
	}
	var lookup *net.DNSError
	if errors.As(err, &lookup) {
		reason := "could not find the registry's address for " + what + ": " + rootCause(err).Error()
		return &Error{Kind: Unreachable, Reason: reason, Cause: err}
	}
	reason := "the connection to the registry was lost during " + what + ": " + rootCause(err).Error()
	return &Error{Kind: Interrupted, Reason: reason, Cause: err}
}

// rootCause strips what the standard library puts in front of a network error (the request line,
// the addresses of both ends): the dashboard has no use for them.
func rootCause(err error) error {
	var request *url.Error
	if errors.As(err, &request) {
		err = request.Err
	}
	var operation *net.OpError
	if errors.As(err, &operation) {
		err = operation.Err
	}
	return err
}

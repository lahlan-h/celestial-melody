// Package httpguard refuses state-changing requests that a web page on another site could make a
// browser on the home network send to the device.
package httpguard

import (
	"encoding/json"
	"mime"
	"net"
	"net/http"
	"slices"
	"strings"
)

// HeaderName must be present on every state-changing request. A cross-site form or image cannot set
// it, and a cross-site script cannot set it without a preflight the device never answers.
const HeaderName = "X-Celestial"

// StateChanging wraps a handler that changes something on the device and is told how in JSON.
func StateChanging(next http.Handler) http.Handler {
	return guard(next, "application/json")
}

// Upload wraps a handler that takes a photo. A form cannot send these content types either.
func Upload(next http.Handler) http.Handler {
	return guard(next, "image/jpeg", "image/png")
}

func guard(next http.Handler, contentTypes ...string) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if reason := refusal(request, contentTypes); reason != "" {
			response.Header().Set("Content-Type", "application/json")
			response.WriteHeader(http.StatusForbidden)
			json.NewEncoder(response).Encode(map[string]string{"error": reason})
			return
		}
		next.ServeHTTP(response, request)
	})
}

func refusal(request *http.Request, contentTypes []string) string {
	if request.Header.Get(HeaderName) != "1" {
		return "missing " + HeaderName + " header"
	}
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || !slices.Contains(contentTypes, mediaType) {
		return "Content-Type must be " + strings.Join(contentTypes, " or ")
	}
	if !IsLocalHost(request.Host) {
		return "open this page as http://celestial.local or by the device's IP address to change anything"
	}
	return ""
}

// IsLocalHost reports whether the Host header names the device the way someone on its network would:
// by IP address, as localhost, or by an mDNS name. Anything else is a public name pointed at the
// device's address (DNS rebinding).
func IsLocalHost(hostHeader string) bool {
	host := hostHeader
	if withoutPort, _, err := net.SplitHostPort(hostHeader); err == nil {
		host = withoutPort
	}
	host = strings.ToLower(strings.Trim(host, "[]"))

	return net.ParseIP(host) != nil || host == "localhost" || strings.HasSuffix(host, ".local")
}

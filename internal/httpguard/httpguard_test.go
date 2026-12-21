package httpguard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStateChangingRequests(t *testing.T) {
	cases := []struct {
		name        string
		host        string
		header      string
		contentType string
		wantStatus  int
	}{
		{"from the device's IP address", "192.168.1.20", "1", "application/json", http.StatusOK},
		{"from its IP address and port", "192.168.1.20:8081", "1", "application/json; charset=utf-8", http.StatusOK},
		{"from its mDNS name", "celestial.local", "1", "application/json", http.StatusOK},
		{"from localhost", "localhost:8080", "1", "application/json", http.StatusOK},
		{"from an IPv6 address", "[fe80::1]:80", "1", "application/json", http.StatusOK},
		{"without the header", "celestial.local", "", "application/json", http.StatusForbidden},
		{"as a form post", "celestial.local", "1", "application/x-www-form-urlencoded", http.StatusForbidden},
		{"without a content type", "celestial.local", "1", "", http.StatusForbidden},
		{"through a public name", "celestial.example.com", "1", "application/json", http.StatusForbidden},
		{"through a name that only contains .local", "celestial.local.example.com", "1", "application/json", http.StatusForbidden},
	}

	handler := StateChanging(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusOK)
	}))

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}"))
			request.Host = test.host
			if test.header != "" {
				request.Header.Set(HeaderName, test.header)
			}
			if test.contentType != "" {
				request.Header.Set("Content-Type", test.contentType)
			}

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}

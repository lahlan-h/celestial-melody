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

func TestUploadsTakeAPhotoAndNothingElse(t *testing.T) {
	handler := Upload(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, test := range []struct {
		host, header, contentType string
		wantStatus                int
	}{
		{"192.168.1.20", "1", "image/jpeg", http.StatusOK},
		{"192.168.1.20", "1", "image/png", http.StatusOK},
		{"192.168.1.20", "1", "application/json", http.StatusForbidden},
		{"192.168.1.20", "1", "image/svg+xml", http.StatusForbidden},
		{"192.168.1.20", "1", "multipart/form-data; boundary=x", http.StatusForbidden},
		{"192.168.1.20", "", "image/jpeg", http.StatusForbidden},
		{"celestial.example.com", "1", "image/jpeg", http.StatusForbidden},
	} {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("picture"))
		request.Host = test.host
		request.Header.Set(HeaderName, test.header)
		request.Header.Set("Content-Type", test.contentType)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != test.wantStatus {
			t.Errorf("%+v answered %d", test, recorder.Code)
		}
	}
}

func TestAskingTakesTheHeaderAndNoBody(t *testing.T) {
	handler := Asking(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, test := range []struct {
		host, header string
		wantStatus   int
	}{
		{"192.168.1.20", "1", http.StatusOK},
		{"celestial.local", "1", http.StatusOK},
		{"192.168.1.20", "", http.StatusForbidden},
		{"192.168.1.20", "0", http.StatusForbidden},
		{"celestial.example.com", "1", http.StatusForbidden},
	} {
		request := httptest.NewRequest(http.MethodGet, "/?q=anything", nil)
		request.Host = test.host
		if test.header != "" {
			request.Header.Set(HeaderName, test.header)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != test.wantStatus {
			t.Errorf("host %q with header %q answered %d, want %d", test.host, test.header, recorder.Code, test.wantStatus)
		}
	}
}

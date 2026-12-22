package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

var builtDashboard = fstest.MapFS{
	".gitkeep":                  {},
	"index.html":                {Data: []byte("<!doctype html>the dashboard")},
	"assets/index-B1x2.js":      {Data: []byte("script")},
	"assets/index-C3d4.css":     {Data: []byte("style")},
	"assets/lock-icon-E5f6.png": {Data: []byte("picture")},
	"assets/source.map":         {Data: []byte("map")},
}

func request(t *testing.T, target http.Handler, method, address string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	target.ServeHTTP(response, httptest.NewRequest(method, address, nil))
	return response
}

func TestFilesAreServedWithTheirTypeAndCaching(t *testing.T) {
	for _, test := range []struct {
		address, contentType, cacheControl, body string
	}{
		{"/", "text/html; charset=utf-8", "no-store", "<!doctype html>the dashboard"},
		{"/index.html", "text/html; charset=utf-8", "no-store", "<!doctype html>the dashboard"},
		{"/assets/index-B1x2.js", "text/javascript; charset=utf-8", cacheForever, "script"},
		{"/assets/index-C3d4.css", "text/css; charset=utf-8", cacheForever, "style"},
		{"/assets/lock-icon-E5f6.png", "image/png", cacheForever, "picture"},
	} {
		response := request(t, handler(builtDashboard), http.MethodGet, test.address)
		if response.Code != http.StatusOK || response.Body.String() != test.body {
			t.Errorf("GET %s = %d %q", test.address, response.Code, response.Body)
		}
		if got := response.Header().Get("Content-Type"); got != test.contentType {
			t.Errorf("GET %s has the type %q, want %q", test.address, got, test.contentType)
		}
		if got := response.Header().Get("Cache-Control"); got != test.cacheControl {
			t.Errorf("GET %s is cached as %q, want %q", test.address, got, test.cacheControl)
		}
	}
}

func TestAnythingElseIsNotFoundAndNotCached(t *testing.T) {
	for _, address := range []string{
		"/photos", "/api/nothing", "/.gitkeep", "/assets", "/assets/", "/assets/source.map",
		"/assets/gone.js", "/../webui.go", "//index.html",
	} {
		response := request(t, handler(builtDashboard), http.MethodGet, address)
		if response.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", address, response.Code)
		}
		if got := response.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s is cached as %q", address, got)
		}
	}
}

func TestEveryAnswerCarriesTheSecurityPolicy(t *testing.T) {
	for _, address := range []string{"/", "/assets/index-B1x2.js", "/nothing"} {
		policy := request(t, handler(builtDashboard), http.MethodGet, address).Header().
			Get("Content-Security-Policy")
		if !strings.Contains(policy, "default-src 'none'") || strings.Contains(policy, "unsafe") {
			t.Errorf("GET %s has the policy %q", address, policy)
		}
	}
}

func TestTheDashboardCanOnlyBeRead(t *testing.T) {
	if code := request(t, handler(builtDashboard), http.MethodPost, "/").Code; code != http.StatusMethodNotAllowed {
		t.Errorf("POST / = %d, want 405", code)
	}
}

func TestWithoutABuildThePageSaysSo(t *testing.T) {
	response := request(t, handler(fstest.MapFS{".gitkeep": {}}), http.MethodGet, "/")
	if response.Code != http.StatusServiceUnavailable ||
		!strings.Contains(response.Body.String(), "The dashboard has not been built") {
		t.Errorf("GET / = %d %q", response.Code, response.Body)
	}
}

func TestTheEmbeddedDashboardIsServedOrSaysItIsNotBuilt(t *testing.T) {
	response := request(t, Handler(), http.MethodGet, "/")
	if response.Code != http.StatusOK && response.Code != http.StatusServiceUnavailable {
		t.Errorf("GET / = %d", response.Code)
	}
}

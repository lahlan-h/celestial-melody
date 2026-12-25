package registry

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestBearerChallengeIsReadFromTheHeader(t *testing.T) {
	cases := []struct {
		name    string
		headers []string
		realm   string
		service string
		found   bool
	}{
		{"what ghcr.io sends",
			[]string{`Bearer realm="https://ghcr.io/token",service="ghcr.io",scope="repository:owner/name:pull"`},
			"https://ghcr.io/token", "ghcr.io", true},
		{"spaces, another case and an escaped quote",
			[]string{`bearer  realm = "https://a.example/t\"x" , service=plain`},
			`https://a.example/t"x`, "plain", true},
		{"the second header when the first is Basic",
			[]string{`Basic realm="registry"`, `Bearer realm="https://a.example/token"`},
			"https://a.example/token", "", true},
		{"only Basic", []string{`Basic realm="registry"`}, "", "", false},
		{"no realm", []string{`Bearer service="ghcr.io"`}, "", "", false},
		{"an unclosed quote", []string{`Bearer realm="https://a.example/token`}, "", "", false},
		{"no header", nil, "", "", false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			realm, service, found := bearerChallenge(test.headers)
			if realm != test.realm || service != test.service || found != test.found {
				t.Errorf("got (%q, %q, %v), want (%q, %q, %v)", realm, service, found,
					test.realm, test.service, test.found)
			}
		})
	}
}

func TestTransportErrorsBecomePlainReasons(t *testing.T) {
	request := func(err error) error {
		return &url.Error{Op: "Get", URL: "https://ghcr.io/v2/", Err: err}
	}
	cases := []struct {
		name string
		err  error
		kind Kind
	}{
		{"a certificate outside its dates", request(x509.CertificateInvalidError{Reason: x509.Expired}), ClockWrong},
		{"a certificate for another name",
			request(x509.HostnameError{Certificate: &x509.Certificate{}, Host: "ghcr.io"}), BadCertificate},
		{"a certificate nobody signed", request(x509.UnknownAuthorityError{}), BadCertificate},
		{"a deadline", request(context.DeadlineExceeded), Timeout},
		{"a body that ends early", io.ErrUnexpectedEOF, Interrupted},
		{"anything else", request(errors.New("stream error")), Interrupted},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			err := transportError(context.Background(), "the layer", test.err)
			if KindOf(err) != test.kind {
				t.Errorf("kind = %d (%v), want %d", KindOf(err), err, test.kind)
			}
		})
	}
}

func TestAStalledBodyIsATimeoutWhateverTheReadSaid(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errBodyIdle)

	err := transportError(ctx, "the layer", fmt.Errorf("read: %w", context.Canceled))
	if KindOf(err) != Timeout {
		t.Errorf("err = %v, want a timeout", err)
	}
}

func TestSettingsComeFromTheEnvironmentWithDeviceDefaults(t *testing.T) {
	none := func(string) string { return "" }
	settings, err := SettingsFromEnvironment(none)
	if err != nil {
		t.Fatal(err)
	}
	want := Settings{BaseURL: "https://ghcr.io", Repository: "lahlan-h/celestial-melody", Reference: "stable"}
	if settings != want {
		t.Errorf("defaults = %+v, want %+v", settings, want)
	}

	laptop := func(key string) string {
		return map[string]string{
			EnvironmentImage: "ghcr.io/owner/name", EnvironmentChannel: "beta",
			EnvironmentURL: "http://192.168.1.20:5000",
		}[key]
	}
	settings, err = SettingsFromEnvironment(laptop)
	if err != nil {
		t.Fatal(err)
	}
	want = Settings{BaseURL: "http://192.168.1.20:5000", Repository: "owner/name", Reference: "beta"}
	if settings != want {
		t.Errorf("overridden = %+v, want %+v", settings, want)
	}
}

func TestSettingsRefuseWhatCannotNameAnImage(t *testing.T) {
	environments := []map[string]string{
		{EnvironmentImage: "owner/name"},
		{EnvironmentImage: "ghcr.io/owner/name:1.2.3"},
		{EnvironmentImage: "ghcr.io/Owner/name"},
		{EnvironmentImage: "ghcr.io/"},
		{EnvironmentChannel: "has space"},
		{EnvironmentChannel: "../up"},
	}
	for _, environment := range environments {
		if settings, err := SettingsFromEnvironment(func(key string) string { return environment[key] }); err == nil {
			t.Errorf("%v gave %+v, want an error", environment, settings)
		}
	}
}

func TestSettingsForImageSplitsAReference(t *testing.T) {
	none := func(string) string { return "" }
	digest := "sha256:" + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	cases := []struct {
		image string
		want  Settings
	}{
		{"ghcr.io/owner/name:1.2.3", Settings{"https://ghcr.io", "owner/name", "1.2.3"}},
		{"ghcr.io/owner/name@" + digest, Settings{"https://ghcr.io", "owner/name", digest}},
		{"ghcr.io/owner/name:1.2.3@" + digest, Settings{"https://ghcr.io", "owner/name", digest}},
		{"localhost:5000/name", Settings{"https://localhost:5000", "name", ""}},
	}
	for _, test := range cases {
		settings, err := SettingsForImage(test.image, none)
		if err != nil || settings != test.want {
			t.Errorf("%s gave %+v, %v; want %+v", test.image, settings, err, test.want)
		}
	}

	for _, image := range []string{"ghcr.io/owner/name@sha256:abc", "ghcr.io/owner/name:", "name"} {
		if settings, err := SettingsForImage(image, none); err == nil {
			t.Errorf("%s gave %+v, want an error", image, settings)
		}
	}
}

// trustedTLSClient returns a client for an https test server, trusting that server's certificate.
func trustedTLSClient(t *testing.T, server *httptest.Server) *Client {
	t.Helper()
	client, err := New(Settings{BaseURL: server.URL, Repository: "owner/device"}, DefaultTimeouts)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	client.http.Transport.(*http.Transport).TLSClientConfig = &tls.Config{RootCAs: roots}
	return client
}

func TestAnHTTPSRegistryIsNotFollowedDownToPlainHTTP(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		t.Error("a request reached the plain http address")
	}))
	defer plain.Close()

	cases := map[string]struct {
		handler http.HandlerFunc
		kind    Kind
		reason  string
	}{
		"a redirect to http": {func(response http.ResponseWriter, request *http.Request) {
			http.Redirect(response, request, plain.URL+"/elsewhere", http.StatusTemporaryRedirect)
		}, WrongShape, "redirects from https to an address without it"},
		"a token service on http": {func(response http.ResponseWriter, _ *http.Request) {
			response.Header().Set("WWW-Authenticate", `Bearer realm="`+plain.URL+`/token",service="x"`)
			response.WriteHeader(http.StatusUnauthorized)
		}, Unauthorised, "a token service this device will not use"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			secure := httptest.NewTLSServer(test.handler)
			defer secure.Close()

			_, err := trustedTLSClient(t, secure).Resolve(context.Background(), "stable")
			if KindOf(err) != test.kind || !strings.Contains(err.Error(), test.reason) {
				t.Errorf("err = %v (kind %d), want kind %d with %q", err, KindOf(err), test.kind, test.reason)
			}
		})
	}
}

func TestTheTokenIsNotSentToAnotherHostAfterARedirect(t *testing.T) {
	var sawAuthorization string
	storage := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		sawAuthorization = request.Header.Get("Authorization")
		response.Write([]byte("blob"))
	}))
	defer storage.Close()
	// The test certificate is also valid for this name, which only the dialler below can resolve
	const storageHost = "storage.example.com:443"

	registry := httptest.NewTLSServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		switch {
		case request.URL.Path == "/token":
			response.Write([]byte(`{"token":"secret"}`))
		case request.Header.Get("Authorization") != "Bearer secret":
			response.Header().Set("WWW-Authenticate", `Bearer realm="https://`+request.Host+`/token",service="x"`)
			response.WriteHeader(http.StatusUnauthorized)
		default:
			http.Redirect(response, request, "https://"+storageHost+"/blob", http.StatusTemporaryRedirect)
		}
	}))
	defer registry.Close()
	client := trustedTLSClient(t, registry)
	transport := client.http.Transport.(*http.Transport)
	transport.TLSClientConfig.RootCAs.AddCert(storage.Certificate())
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		if address == storageHost {
			address = storage.Listener.Addr().String()
		}
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}

	digest := "sha256:" + strings.Repeat("0", 64)
	response, err := client.get(context.Background(), "the layer", client.blobURL(digest), "")
	if err != nil {
		t.Fatal(err)
	}
	content, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if string(content) != "blob" {
		t.Fatalf("the redirect was not followed: got %q", content)
	}
	if sawAuthorization != "" {
		t.Errorf("the storage host was sent the registry's token: %q", sawAuthorization)
	}
}

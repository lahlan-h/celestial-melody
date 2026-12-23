package update_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"time"
)

const (
	forecastHost        = "api.open-meteo.com"
	spotifyAccountsHost = "accounts.spotify.com"
	spotifyHost         = "api.spotify.com"
)

// internet is the weather service and Spotify, for an app that asks for them at their real addresses: it is told of a
// proxy that leads here, and of a certificate authority that vouches for the names.
type internet struct {
	proxy    *httptest.Server
	services *httptest.Server
	// authority is the certificate's file.
	authority string
}

func newInternet(t *testing.T) *internet {
	t.Helper()
	certificate := selfSigned(t, forecastHost, spotifyAccountsHost, spotifyHost)
	fake := &internet{authority: filepath.Join(t.TempDir(), "authority.pem")}
	writeFile(t, fake.authority, string(pem.EncodeToMemory(
		&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Certificate[0]})), 0o644)

	recorded, err := os.ReadFile("../../internal/weather/testdata/melbourne.json")
	if err != nil {
		t.Fatal(err)
	}
	forecast := startingToday(t, recorded)
	fake.services = httptest.NewUnstartedServer(http.HandlerFunc(
		func(response http.ResponseWriter, request *http.Request) {
			response.Header().Set("Content-Type", "application/json")
			switch request.Host + request.URL.Path {
			case forecastHost + "/v1/forecast":
				response.Write(forecast)
			case spotifyAccountsHost + "/api/token":
				io.WriteString(response, `{"access_token":"access","refresh_token":"refresh","expires_in":3600}`)
			case spotifyHost + "/v1/me":
				io.WriteString(response, `{"id":"owner"}`)
			case spotifyHost + "/v1/me/player/currently-playing":
				response.WriteHeader(http.StatusNoContent)
			default:
				http.NotFound(response, request)
			}
		}))
	fake.services.TLS = &tls.Config{Certificates: []tls.Certificate{certificate}}
	fake.services.StartTLS()
	fake.proxy = httptest.NewServer(http.HandlerFunc(fake.connect))
	t.Cleanup(fake.cut)
	return fake
}

// connect joins a client to the services, whichever of them it asked for.
func (fake *internet) connect(response http.ResponseWriter, _ *http.Request) {
	service, err := net.Dial("tcp", fake.services.Listener.Addr().String())
	if err != nil {
		http.Error(response, err.Error(), http.StatusBadGateway)
		return
	}
	defer service.Close()
	client, _, err := response.(http.Hijacker).Hijack()
	if err != nil {
		panic(err)
	}
	defer client.Close()
	io.WriteString(client, "HTTP/1.1 200 OK\r\n\r\n")
	go io.Copy(service, client)
	io.Copy(client, service)
}

// environment is what the app has to be started with to find the services, and to be allowed to use Spotify.
func (fake *internet) environment() []string {
	return []string{"HTTPS_PROXY=" + fake.proxy.URL, "SSL_CERT_FILE=" + fake.authority,
		"SPOTIFY_CLIENT_ID=id", "SPOTIFY_CLIENT_SECRET=secret", "SPOTIFY_REDIRECT_URI=https://relay.test/"}
}

// cut ends every connection and answers no new one.
func (fake *internet) cut() {
	fake.proxy.Close()
	fake.services.CloseClientConnections()
	fake.services.Close()
}

// startingToday moves a recorded forecast by whole days, so that its first is the present one.
func startingToday(t *testing.T, recorded []byte) []byte {
	t.Helper()
	var answer struct{ Daily struct{ Time []int64 } }
	decode(t, string(recorded), &answer)
	const day = 24 * 60 * 60
	later := (time.Now().Unix() - answer.Daily.Time[0]) / day * day

	// Nothing else in it is as large as a time
	return regexp.MustCompile(`\b\d{10}\b`).ReplaceAllFunc(recorded, func(text []byte) []byte {
		moment, err := strconv.ParseInt(string(text), 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return strconv.AppendInt(nil, moment+later, 10)
	})
}

func selfSigned(t *testing.T, names ...string) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: names, IsCA: true, BasicConstraintsValid: true,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
	}
	content, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{content}, PrivateKey: key}
}

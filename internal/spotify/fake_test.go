package spotify

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

const deviceOrigin = "http://192.168.1.20"

var testCredentials = Credentials{
	ClientID: "the-id", ClientSecret: "the-secret", RedirectURI: "https://relay.example/spotify-callback/",
}

// fakeSpotify plays the accounts service, the API and the image server. Each field answers one kind of
// request and may be replaced by a test. It carries requests itself, without a socket, so that the tests
// can run on synctest's clock; TestALoginOverRealConnections puts it behind a real server.
type fakeSpotify struct {
	token, playing, profile, cover http.HandlerFunc
	// requests lists what was asked, such as "refresh" or "playing", and when.
	requests []string
	times    []time.Time
}

func newFakeSpotify() *fakeSpotify {
	return &fakeSpotify{
		token:   answerJSON(200, `{"access_token":"access-1","expires_in":3600}`),
		playing: answerJSON(200, trackJSON("Song", "https://i.scdn.co/cover-1", true)),
		profile: answerJSON(200, `{"id":"abc123","display_name":"Sam"}`),
		cover:   answerJPEG(color.RGBA{R: 200, A: 255}, 300, 300),
	}
}

func (f *fakeSpotify) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	steps.Load()
	kind, handler := "", http.HandlerFunc(nil)
	switch r.Host + r.URL.Path {
	case "accounts.spotify.com/api/token":
		r.ParseForm()
		kind, handler = r.PostForm.Get("grant_type"), f.token
	case "api.spotify.com/v1/me/player/currently-playing":
		kind, handler = "playing", f.playing
	case "api.spotify.com/v1/me":
		kind, handler = "profile", f.profile
	default:
		kind, handler = "cover", f.cover
	}
	f.requests = append(f.requests, kind)
	f.times = append(f.times, time.Now())
	handler(w, r)
}

func (f *fakeSpotify) RoundTrip(request *http.Request) (*http.Response, error) {
	recorder := httptest.NewRecorder()
	incoming := request.Clone(request.Context())
	incoming.Host = request.URL.Host
	if incoming.Body == nil {
		incoming.Body = http.NoBody
	}
	f.ServeHTTP(recorder, incoming)
	if err := request.Context().Err(); err != nil {
		return nil, err
	}
	response := recorder.Result()
	response.Request = request
	return response, nil
}

func (f *fakeSpotify) count(kind string) int {
	count := 0
	for _, request := range f.requests {
		if request == kind {
			count++
		}
	}
	return count
}

func answerJSON(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

func answerJPEG(c color.Color, width, height int) http.HandlerFunc {
	content := encodeJPEG(c, width, height)
	return func(w http.ResponseWriter, _ *http.Request) { w.Write(content) }
}

func encodeJPEG(c color.Color, width, height int) []byte {
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, c)
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, picture, nil); err != nil {
		panic(err)
	}
	return encoded.Bytes()
}

// hang answers nothing until the client gives up.
func hang(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }

func trackJSON(title, coverURL string, isPlaying bool) string {
	images := "[]"
	if coverURL != "" {
		images = fmt.Sprintf(`[{"url":"%s-640","width":640},{"url":"%s","width":300},{"url":"%s-64","width":64}]`,
			coverURL, coverURL, coverURL)
	}
	return fmt.Sprintf(`{"is_playing":%t,"currently_playing_type":"track","item":{"type":"track","name":%q,
		"artists":[{"name":"One"},{"name":"Two"}],"album":{"name":"Album","images":%s}}}`, isPlaying, title, images)
}

// harness is a service whose network is the fake and whose card is a temporary directory.
type harness struct {
	*Service
	fake        *fakeSpotify
	directory   string
	credentials Credentials
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{fake: newFakeSpotify(), directory: t.TempDir(), credentials: testCredentials}
	h.restart()
	return h
}

func newLinkedHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.writeFile(t, `{"refresh_token":"refresh-1"}`)
	h.restart()
	return h
}

func (h *harness) restart() {
	h.Service = New(Config{
		Credentials: h.credentials, DataDirectory: h.directory, Transport: h.fake, Log: log.New(io.Discard, "", 0),
	})
}

func (h *harness) writeFile(t *testing.T, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(h.directory, FileName), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// savedToken returns the refresh token on the card, or "" when there is no file.
func (h *harness) savedToken(t *testing.T) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(h.directory, FileName))
	if os.IsNotExist(err) {
		return ""
	}
	var saved struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err == nil {
		err = json.Unmarshal(content, &saved)
	}
	if err != nil {
		t.Fatal(err)
	}
	return saved.RefreshToken
}

// running runs a test on a fake clock with a fresh service polling. Inside it, pass(d) lets time go by.
func running(t *testing.T, h *harness, test func(t *testing.T)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		// A channel only follows the fake clock when it was made under it
		h.restart()
		go h.Run(t.Context())
		synctest.Wait()
		test(t)
	})
}

// steps orders what a test changes in the fake before the requests that follow, for the race detector:
// time going by on the fake clock does not.
var steps atomic.Int64

func pass(d time.Duration) {
	steps.Add(1)
	time.Sleep(d)
	synctest.Wait()
}

func startLogin(t *testing.T, h *harness) (state string) {
	t.Helper()
	address, err := h.LoginURL(deviceOrigin)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Query().Get("state")
}

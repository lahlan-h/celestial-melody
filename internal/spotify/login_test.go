package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestTheLoginPageIsAskedForWithEverythingSpotifyAndTheRelayNeed(t *testing.T) {
	h := newHarness(t)
	address, err := h.LoginURL("http://192.168.1.20:8080")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(address, "https://accounts.spotify.com/authorize?") {
		t.Errorf("the login page is %s", address)
	}
	parsed, _ := url.Parse(address)
	query := parsed.Query()
	for name, want := range map[string]string{
		"response_type": "code", "client_id": "the-id", "scope": "user-read-currently-playing",
		"redirect_uri": testCredentials.RedirectURI,
	} {
		if got := query.Get(name); got != want {
			t.Errorf("%s is %q, want %q", name, got, want)
		}
	}
	var state map[string]string
	if err := json.Unmarshal([]byte(query.Get("state")), &state); err != nil {
		t.Fatal(err)
	}
	if state["deviceOrigin"] != "http://192.168.1.20:8080" || len(state["nonce"]) < 26 {
		t.Errorf("the state is %v", state)
	}
}

func TestOnlyOriginsTheRelayAcceptsStartALogin(t *testing.T) {
	h := newHarness(t)
	for origin, want := range map[string]error{
		"http://localhost:8080":       nil,
		"http://127.0.0.1":            nil,
		"http://10.0.0.7":             nil,
		"http://172.16.0.7":           nil,
		"http://192.168.1.20":         nil,
		"http://celestial.local":      ErrDeviceOrigin,
		"https://192.168.1.20":        ErrDeviceOrigin,
		"http://172.32.0.1":           ErrDeviceOrigin,
		"http://8.8.8.8":              ErrDeviceOrigin,
		"http://10.0.0.7.example.com": ErrDeviceOrigin,
		"http://10.0.0.7/path":        ErrDeviceOrigin,
		"http://10.0.0.7\n":           ErrDeviceOrigin,
		"":                            ErrDeviceOrigin,
	} {
		if _, err := h.LoginURL(origin); !errors.Is(err, want) {
			t.Errorf("origin %q gives %v, want %v", origin, err, want)
		}
	}
}

func TestACompletedLoginIsSavedAndFollowed(t *testing.T) {
	h := newHarness(t)
	running(t, h, func(t *testing.T) {
		h.fake.token = func(w http.ResponseWriter, r *http.Request) {
			id, secret, _ := r.BasicAuth()
			if id != "the-id" || secret != "the-secret" || r.PostForm.Get("code") != "the-code" ||
				r.PostForm.Get("redirect_uri") != testCredentials.RedirectURI {
				t.Errorf("the code was exchanged with %v as %s", r.PostForm, id)
			}
			answerJSON(200, `{"access_token":"access-1","refresh_token":"refresh-1","expires_in":3600}`)(w, r)
		}
		if err := h.Complete(t.Context(), "the-code", startLogin(t, h)); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()

		want := View{Configured: true, Linked: true, Account: "Sam"}
		got := h.View()
		if got.Playing == nil || *got.Playing != (Playing{"Song", "One, Two", "Album", true}) {
			t.Errorf("playing %+v", got.Playing)
		}
		got.Playing = nil
		if got != want {
			t.Errorf("the view is %+v, want %+v", got, want)
		}
		if h.savedToken(t) != "refresh-1" {
			t.Errorf("the card holds %q", h.savedToken(t))
		}
		info, err := os.Stat(filepath.Join(h.directory, FileName))
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("the file is %v, %v", info.Mode(), err)
		}
	})
}

func TestALoginOverRealConnections(t *testing.T) {
	fake := newFakeSpotify()
	fake.token = answerJSON(200, `{"access_token":"access-1","refresh_token":"refresh-1","expires_in":3600}`)
	server := httptest.NewTLSServer(fake)
	defer server.Close()
	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.ServerName = "example.com"
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, network, server.Listener.Addr().String())
	}
	service := New(Config{
		Credentials: testCredentials, DataDirectory: t.TempDir(), Transport: transport, Log: log.New(t.Output(), "", 0),
	})
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { service.Run(ctx); close(ended) }()

	state := startLogin(t, &harness{Service: service})
	if err := service.Complete(ctx, "the-code", state); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); service.View().Account == ""; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("still %+v", service.View())
		}
	}
	if track := service.Track(); track == nil || track.Cover == nil {
		t.Errorf("the panel is given %v", track)
	}
	stop()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("Run goes on after its context has ended")
	}
}

func TestAStateThatIsWrongReplayedOrExpiredIsRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := newHarness(t)
		h.fake.token = answerJSON(200, `{"access_token":"a","refresh_token":"r","expires_in":3600}`)

		if err := h.Complete(t.Context(), "code", ""); !errors.Is(err, ErrLoginState) {
			t.Errorf("a login nobody started gives %v", err)
		}
		state := startLogin(t, h)
		if err := h.Complete(t.Context(), "code", state+"x"); !errors.Is(err, ErrLoginState) {
			t.Errorf("a wrong state gives %v", err)
		}
		if len(h.fake.requests) != 0 {
			t.Errorf("refused logins still asked Spotify: %v", h.fake.requests)
		}
		if err := h.Complete(t.Context(), "code", state); err != nil {
			t.Errorf("a wrong state spoilt the login under way: %v", err)
		}
		if err := h.Complete(t.Context(), "code", state); !errors.Is(err, ErrLoginState) {
			t.Errorf("a replayed state gives %v", err)
		}

		state = startLogin(t, h)
		time.Sleep(10 * time.Minute)
		if err := h.Complete(t.Context(), "code", state); !errors.Is(err, ErrLoginState) {
			t.Errorf("an expired state gives %v", err)
		}
	})
}

func TestALoginSpotifyDoesNotGrantLeavesTheDisplayAsItWas(t *testing.T) {
	for name, answer := range map[string]http.HandlerFunc{
		"refused":          answerJSON(400, `{"error":"invalid_grant"}`),
		"no refresh token": answerJSON(200, `{"access_token":"a","expires_in":3600}`),
		"no access token":  answerJSON(200, `{}`),
		"not JSON":         answerJSON(200, `<html>`),
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.fake.token = answer
			if err := h.Complete(t.Context(), "code", startLogin(t, h)); err == nil {
				t.Error("the login was accepted")
			}
			if h.View().Linked || h.savedToken(t) != "" {
				t.Errorf("the display is linked: %+v", h.View())
			}
		})
	}
}

func TestASavedLoginOutlivesARestart(t *testing.T) {
	h := newLinkedHarness(t)
	if !h.View().Linked {
		t.Fatal("not linked after a restart")
	}
	running(t, h, func(t *testing.T) {
		if h.View().Playing == nil || h.fake.requests[0] != "refresh_token" {
			t.Errorf("playing %v after %v", h.View().Playing, h.fake.requests)
		}
	})
}

func TestADamagedTokenFileIsSetAside(t *testing.T) {
	for name, content := range map[string]string{
		"empty": "", "cut short": `{"refresh_token":"re`, "not an object": `[]`, "null": `null`,
		"no token": `{}`, "wrong kind": `{"refresh_token":7}`, "huge": strings.Repeat(" ", maximumFileBytes+1),
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			h.writeFile(t, content)
			h.restart()
			if view := h.View(); view.Linked || !view.Configured {
				t.Errorf("the view is %+v", view)
			}
			path := filepath.Join(h.directory, FileName)
			if _, err := os.Stat(path + damagedSuffix); err != nil {
				t.Errorf("the damaged file is gone: %v", err)
			}
			if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("the damaged file is still in place: %v", err)
			}
		})
	}
}

func TestFieldsOfANewerVersionAreWrittenBack(t *testing.T) {
	h := newHarness(t)
	h.writeFile(t, `{"refresh_token":"refresh-1","linked_at":"2027"}`)
	h.restart()
	h.fake.token = answerJSON(200, `{"access_token":"a","refresh_token":"refresh-2","expires_in":3600}`)
	running(t, h, func(t *testing.T) {
		content, _ := os.ReadFile(filepath.Join(h.directory, FileName))
		if !strings.Contains(string(content), `"linked_at": "2027"`) || h.savedToken(t) != "refresh-2" {
			t.Errorf("the file holds %s", content)
		}
	})
}

func TestALoginThatCannotBeSavedWorksAndSaysSo(t *testing.T) {
	h := newHarness(t)
	h.fake.token = answerJSON(200, `{"access_token":"a","refresh_token":"refresh-1","expires_in":3600}`)
	if err := os.Remove(h.directory); err != nil {
		t.Fatal(err)
	}
	running(t, h, func(t *testing.T) {
		if err := h.Complete(t.Context(), "code", startLogin(t, h)); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if view := h.View(); !view.Linked || view.Playing == nil || view.Error != notSavedMessage {
			t.Errorf("the view is %+v", view)
		}

		if err := os.Mkdir(h.directory, 0o700); err != nil {
			t.Fatal(err)
		}
		pass(time.Hour + time.Minute)
		if h.View().Error != "" || h.savedToken(t) != "refresh-1" {
			t.Errorf("the next refresh did not save the login: %+v", h.View())
		}
	})
}

func TestUnlinkForgetsEverythingAndStopsAsking(t *testing.T) {
	h := newLinkedHarness(t)
	running(t, h, func(t *testing.T) {
		if h.Track() == nil {
			t.Fatal("nothing was playing")
		}
		state := startLogin(t, h)
		if err := h.Unlink(); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		asked := len(h.fake.requests)
		pass(time.Hour)

		if h.View() != (View{Configured: true}) || h.Track() != nil || h.Cover() != nil {
			t.Errorf("still shows %+v", h.View())
		}
		if h.savedToken(t) != "" {
			t.Error("the token is still on the card")
		}
		if len(h.fake.requests) != asked {
			t.Errorf("Spotify was asked for %v while unlinked", h.fake.requests[asked:])
		}
		if err := h.Complete(t.Context(), "code", state); !errors.Is(err, ErrLoginState) {
			t.Errorf("a login from before unlinking gives %v", err)
		}
	})
}

func TestUnlinkThatCannotChangeTheCardKeepsTheLink(t *testing.T) {
	h := newLinkedHarness(t)
	path := filepath.Join(h.directory, FileName)
	// A directory with something in it cannot be removed as a file, whoever runs the test
	if err := errors.Join(os.Remove(path), os.MkdirAll(filepath.Join(path, "x"), 0o700)); err != nil {
		t.Fatal(err)
	}
	if err := h.Unlink(); !errors.Is(err, ErrUnlinkFailed) {
		t.Errorf("unlinking gives %v", err)
	}
	if !h.View().Linked {
		t.Error("the display says it is unlinked, and would be linked again after a restart")
	}
}

func TestAnAnswerThatArrivesAfterUnlinkingIsDropped(t *testing.T) {
	h := newLinkedHarness(t)
	h.fake.token = func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(requestTimeout / 2)
		answerJSON(200, `{"access_token":"a","refresh_token":"refresh-2","expires_in":3600}`)(w, r)
	}
	running(t, h, func(t *testing.T) {
		if err := h.Unlink(); err != nil {
			t.Fatal(err)
		}
		pass(time.Minute)
		if h.View().Linked || h.savedToken(t) != "" || h.fake.count("playing") != 0 {
			t.Errorf("the forgotten login came back: %+v, %v", h.View(), h.fake.requests)
		}
	})
}

func TestWithoutCredentialsSpotifyIsNotConfigured(t *testing.T) {
	environment := map[string]string{"SPOTIFY_CLIENT_ID": "the-id", "SPOTIFY_CLIENT_SECRET": "the-secret"}
	credentials := CredentialsFromEnvironment(func(name string) string { return environment[name] })

	h := newLinkedHarness(t)
	h.credentials = credentials
	running(t, h, func(t *testing.T) {
		pass(time.Hour)
		if h.View() != (View{}) {
			t.Errorf("the view is %+v", h.View())
		}
		if _, err := h.LoginURL(deviceOrigin); !errors.Is(err, ErrNotConfigured) {
			t.Errorf("a login gives %v", err)
		}
		if len(h.fake.requests) != 0 {
			t.Errorf("Spotify was asked for %v", h.fake.requests)
		}
	})

	environment["SPOTIFY_REDIRECT_URI"] = testCredentials.RedirectURI
	if got := CredentialsFromEnvironment(func(name string) string { return environment[name] }); got != testCredentials {
		t.Errorf("the credentials are %+v", got)
	}
}

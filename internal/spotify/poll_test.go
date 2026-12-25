package spotify

import (
	"bytes"
	"encoding/json"
	"image/color"
	"net/http"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

func TestSpotifyIsAskedMoreOftenWhileMusicPlays(t *testing.T) {
	for name, test := range map[string]struct {
		answer http.HandlerFunc
		want   time.Duration
	}{
		"playing": {answerJSON(200, trackJSON("Song", "https://i.scdn.co/c", true)), playingInterval},
		"paused":  {answerJSON(200, trackJSON("Song", "https://i.scdn.co/c", false)), idleInterval},
		"nothing": {answerJSON(204, ""), idleInterval},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLinkedHarness(t)
			h.fake.playing = test.answer
			running(t, h, func(t *testing.T) {
				before := h.fake.count("playing")
				pass(time.Minute)
				if got, want := h.fake.count("playing")-before, int(time.Minute/test.want); got != want {
					t.Errorf("asked %d times in a minute, want %d", got, want)
				}
				if h.fake.count("profile") != 1 || h.fake.count("refresh_token") != 1 {
					t.Errorf("the name and the token were fetched more than once: %v", h.fake.requests)
				}
			})
		})
	}
}

func TestWhatIsPlaying(t *testing.T) {
	panelTrack := func(playing bool) *scene.Track {
		return &scene.Track{Title: "Song", Artist: "One, Two", Playing: playing}
	}
	for name, test := range map[string]struct {
		status    int
		body      string
		dashboard *Playing
		panel     *scene.Track
	}{
		"a track": {200, trackJSON("Song", "https://i.scdn.co/c", true),
			&Playing{"Song", "One, Two", "Album", true}, panelTrack(true)},
		"a paused track": {200, trackJSON("Song", "https://i.scdn.co/c", false),
			&Playing{"Song", "One, Two", "Album", false}, panelTrack(false)},
		"a local file, which has no album art": {200, trackJSON("Song", "", true),
			&Playing{"Song", "One, Two", "Album", true}, nil},
		"art that is not on https": {200, trackJSON("Song", "http://i.scdn.co/c", true),
			&Playing{"Song", "One, Two", "Album", true}, nil},
		"an episode": {200, `{"is_playing":true,"currently_playing_type":"episode","item":null}`, nil, nil},
		"an episode with its details": {200,
			`{"is_playing":true,"item":{"type":"episode","name":"Talk","images":[]}}`, nil, nil},
		"nothing": {204, "", nil, nil},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLinkedHarness(t)
			h.fake.playing = answerJSON(test.status, test.body)
			running(t, h, func(t *testing.T) {
				got := h.View().Playing
				if (got == nil) != (test.dashboard == nil) || got != nil && *got != *test.dashboard {
					t.Errorf("the dashboard shows %+v, want %+v", got, test.dashboard)
				}
				track := h.Track()
				if (track == nil) != (test.panel == nil) {
					t.Fatalf("the panel shows %+v, want %+v", track, test.panel)
				}
				if track != nil {
					withoutCover := *track
					withoutCover.Cover = nil
					if withoutCover != *test.panel || track.Cover == nil {
						t.Errorf("the panel shows %+v with cover %t", withoutCover, track.Cover != nil)
					}
				}
				if h.View().Error != "" {
					t.Errorf("the error is %q", h.View().Error)
				}
			})
		})
	}
}

func TestTheViewHasTheShapeTheDashboardExpects(t *testing.T) {
	h := newLinkedHarness(t)
	running(t, h, func(t *testing.T) {
		got, err := json.Marshal(h.View())
		want := `{"configured":true,"linked":true,"account":"Sam","error":"",` +
			`"playing":{"title":"Song","artist":"One, Two","album":"Album","is_playing":true}}`
		if err != nil || string(got) != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	})
}

func TestAnAccountWithoutADisplayNameIsKnownByItsID(t *testing.T) {
	h := newLinkedHarness(t)
	h.fake.profile = answerJSON(200, `{"id":"abc123","display_name":null}`)
	running(t, h, func(t *testing.T) {
		if h.View().Account != "abc123" {
			t.Errorf("the account is %q", h.View().Account)
		}
	})
}

func TestTheMusicPlaysWhileTheAccountNameCannotBeHad(t *testing.T) {
	h := newLinkedHarness(t)
	h.fake.profile = answerJSON(500, "")
	running(t, h, func(t *testing.T) {
		pass(50 * time.Second)
		if h.Track() == nil || h.View().Error != "" || h.fake.count("profile") != 1 {
			t.Errorf("shows %+v after %v", h.View(), h.fake.requests)
		}
		h.fake.profile = answerJSON(200, `{"id":"abc123","display_name":"Sam"}`)
		pass(15 * time.Second)
		if h.View().Account != "Sam" {
			t.Errorf("the account is %q", h.View().Account)
		}
	})
}

func TestTheCoverIsFetchedOnceForEachAlbum(t *testing.T) {
	h := newLinkedHarness(t)
	running(t, h, func(t *testing.T) {
		first := h.Track()
		pass(30 * time.Second)
		if h.Track() != first {
			t.Error("the track was replaced though nothing had changed")
		}

		h.fake.playing = answerJSON(200, trackJSON("Next song", "https://i.scdn.co/cover-1", true))
		pass(playingInterval)
		if h.Track().Title != "Next song" || h.Track().Cover != first.Cover || h.fake.count("cover") != 1 {
			t.Errorf("the same album was fetched %d times", h.fake.count("cover"))
		}

		h.fake.cover = answerJPEG(color.RGBA{B: 200, A: 255}, 300, 300)
		h.fake.playing = answerJSON(200, trackJSON("Other album", "https://i.scdn.co/cover-2", true))
		pass(playingInterval)
		if h.fake.count("cover") != 2 || h.Track().Cover == first.Cover || h.Track().Cover.Pix[2] < 190 {
			t.Error("the new album's cover is not shown")
		}
		if !bytes.Equal(h.Cover(), encodeJPEG(color.RGBA{B: 200, A: 255}, 300, 300)) {
			t.Error("the dashboard is not given the cover as Spotify sent it")
		}
	})
}

func TestACoverThatCannotBeUsedLeavesTheTrackWithoutOne(t *testing.T) {
	for name, answer := range map[string]http.HandlerFunc{
		"missing":         answerJSON(404, ""),
		"never arrives":   hang,
		"not a picture":   answerJSON(200, "hello"),
		"cut short":       func(w http.ResponseWriter, _ *http.Request) { w.Write(encodeJPEG(color.White, 300, 300)[:700]) },
		"too many bytes":  func(w http.ResponseWriter, _ *http.Request) { w.Write(make([]byte, maximumCoverBytes+1)) },
		"too many pixels": answerJPEG(color.White, maximumCoverSide+1, 8),
		"leaves https": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://i.scdn.co/elsewhere", http.StatusFound)
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLinkedHarness(t)
			working := h.fake.cover
			running(t, h, func(t *testing.T) {
				h.fake.cover = answer
				h.fake.playing = answerJSON(200, trackJSON("Next", "https://i.scdn.co/cover-2", true))
				pass(playingInterval + requestTimeout)

				track := h.Track()
				if track == nil || track.Title != "Next" || track.Cover != nil || h.Cover() != nil {
					t.Fatalf("the panel shows %+v", track)
				}
				if h.View().Error != "" {
					t.Errorf("a missing cover is reported as %q", h.View().Error)
				}

				pass(10 * time.Minute)
				before := h.fake.count("cover")
				pass(10 * time.Minute)
				if tries := h.fake.count("cover") - before; tries < 5 || tries > 10 {
					t.Errorf("tried %d times in ten minutes", tries)
				}

				h.fake.cover = working
				pass(2 * time.Minute)
				if h.Track().Cover == nil {
					t.Error("the cover is still missing though it can be had")
				}
			})
		})
	}
}

func TestTroubleIsOnlySaidAfterThreeMissesInARow(t *testing.T) {
	for name, failure := range map[string]struct {
		answer http.HandlerFunc
		takes  time.Duration
	}{
		"server error": {answerJSON(503, ""), 0},
		"no answer":    {hang, requestTimeout},
		"nonsense":     {answerJSON(200, "<html>"), 0},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLinkedHarness(t)
			working := h.fake.playing
			running(t, h, func(t *testing.T) {
				before := h.Track()
				polls := func(count int, answer http.HandlerFunc) {
					h.fake.playing = answer
					for target := h.fake.count("playing") + count; h.fake.count("playing") < target; {
						pass(time.Second)
					}
				}

				polls(2, failure.answer)
				pass(failure.takes)
				polls(1, working)
				polls(2, failure.answer)
				pass(failure.takes)
				if h.View().Error != "" {
					t.Errorf("two misses already give %q", h.View().Error)
				}
				polls(1, failure.answer)
				pass(failure.takes)
				if h.View().Error != unreachableMessage {
					t.Errorf("after three misses the error is %q", h.View().Error)
				}
				if h.Track() != before || h.View().Playing == nil {
					t.Error("the last known track is gone")
				}

				h.fake.playing = working
				pass(2 * time.Minute)
				if h.View().Error != "" {
					t.Errorf("the error stays: %q", h.View().Error)
				}
			})
		})
	}
}

func TestFailuresAreRetriedEverMoreSlowly(t *testing.T) {
	h := newLinkedHarness(t)
	h.fake.playing = answerJSON(500, "")
	running(t, h, func(t *testing.T) {
		pass(5 * time.Minute)
		var polls []time.Time
		for index, kind := range h.fake.requests {
			if kind == "playing" {
				polls = append(polls, h.fake.times[index])
			}
		}
		var waits []time.Duration
		for index := range polls[1:] {
			waits = append(waits, polls[index+1].Sub(polls[index])/time.Second)
		}
		if want := []time.Duration{3, 6, 12, 24, 48, 60, 60, 60}; !slices.Equal(waits, want) {
			t.Errorf("waited %d seconds, want %d", waits, want)
		}
	})
}

func TestARejectedAccessTokenIsReplacedAndTheRequestRepeatedOnce(t *testing.T) {
	h := newLinkedHarness(t)
	running(t, h, func(t *testing.T) {
		h.fake.token = answerJSON(200, `{"access_token":"access-2","expires_in":3600}`)
		playing := answerJSON(200, trackJSON("Next", "https://i.scdn.co/cover-1", true))
		h.fake.playing = func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer access-2" {
				answerJSON(401, `{"error":{"status":401}}`)(w, r)
				return
			}
			playing(w, r)
		}
		h.fake.requests = nil
		pass(playingInterval)
		if want := []string{"playing", "refresh_token", "playing"}; !slices.Equal(h.fake.requests, want) {
			t.Errorf("asked for %v, want %v", h.fake.requests, want)
		}
		if h.Track().Title != "Next" {
			t.Errorf("the panel shows %q", h.Track().Title)
		}

		h.fake.playing = answerJSON(401, `{"error":{"status":401}}`)
		h.fake.requests = nil
		pass(playingInterval)
		if want := []string{"playing", "refresh_token", "playing"}; !slices.Equal(h.fake.requests, want) {
			t.Errorf("asked for %v, want %v", h.fake.requests, want)
		}
		pass(time.Minute)
		if view := h.View(); view.Error != loginRefusedMessage || !view.Linked {
			t.Errorf("the view is %+v", view)
		}
	})
}

func TestAnAccessTokenIsReplacedWhenItExpires(t *testing.T) {
	h := newLinkedHarness(t)
	running(t, h, func(t *testing.T) {
		h.fake.token = answerJSON(200, `{"access_token":"access-2","refresh_token":"refresh-2","expires_in":3600}`)
		pass(59 * time.Minute)
		if h.fake.count("refresh_token") != 1 {
			t.Errorf("refreshed %d times within the hour", h.fake.count("refresh_token"))
		}
		pass(2 * time.Minute)
		if h.fake.count("refresh_token") != 2 || h.savedToken(t) != "refresh-2" {
			t.Errorf("the replaced refresh token was not kept: %q", h.savedToken(t))
		}

		h.fake.token = func(w http.ResponseWriter, r *http.Request) {
			if got := r.PostForm.Get("refresh_token"); got != "refresh-2" {
				t.Errorf("refreshed with %q", got)
			}
			answerJSON(200, `{"access_token":"access-3","expires_in":3600}`)(w, r)
		}
		pass(time.Hour)
		if h.savedToken(t) != "refresh-2" || h.View().Error != "" {
			t.Errorf("the card holds %q, the view is %+v", h.savedToken(t), h.View())
		}
	})
}

func TestALoginSpotifyHasEndedIsForgotten(t *testing.T) {
	h := newLinkedHarness(t)
	h.fake.token = answerJSON(400, `{"error":"invalid_grant","error_description":"Refresh token revoked"}`)
	running(t, h, func(t *testing.T) {
		pass(time.Hour)
		if want := (View{Configured: true, Error: loginEndedMessage}); h.View() != want {
			t.Errorf("the view is %+v, want %+v", h.View(), want)
		}
		if h.savedToken(t) != "" || len(h.fake.requests) != 1 {
			t.Errorf("the card holds %q after %v", h.savedToken(t), h.fake.requests)
		}

		// The display may be unplugged before anyone has looked at the dashboard
		started := &harness{fake: h.fake, directory: h.directory, credentials: h.credentials}
		started.restart()
		if started.View() != h.View() {
			t.Errorf("after a restart the view is %+v", started.View())
		}

		h.fake.token = answerJSON(200, `{"access_token":"a","refresh_token":"refresh-2","expires_in":3600}`)
		if err := h.Complete(t.Context(), "code", startLogin(t, h)); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if view := h.View(); !view.Linked || view.Error != "" || view.Playing == nil {
			t.Errorf("after linking again the view is %+v", view)
		}
	})
}

func TestARefreshThatFailsForAnotherReasonKeepsTheLogin(t *testing.T) {
	for name, test := range map[string]struct {
		answer  http.HandlerFunc
		message string
	}{
		"server error":          {answerJSON(500, ""), unreachableMessage},
		"no answer":             {hang, unreachableMessage},
		"the display's own app": {answerJSON(400, `{"error":"invalid_client"}`), appRefusedMessage},
		"the app, answered 401": {answerJSON(401, `{"error":"invalid_client"}`), appRefusedMessage},
		"asked to slow down":    {answerJSON(429, ""), slowDownMessage},
	} {
		t.Run(name, func(t *testing.T) {
			h := newLinkedHarness(t)
			h.fake.token = test.answer
			running(t, h, func(t *testing.T) {
				pass(2 * time.Minute)
				if view := h.View(); !view.Linked || view.Error != test.message || h.savedToken(t) != "refresh-1" {
					t.Errorf("the view is %+v and the card holds %q", view, h.savedToken(t))
				}
			})
		})
	}
}

func TestTheLastTrackIsForgottenAfterTenMinutesWithoutAnAnswer(t *testing.T) {
	refuseFor := func(seconds string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", seconds)
			w.WriteHeader(http.StatusTooManyRequests)
		}
	}
	for name, failure := range map[string]http.HandlerFunc{
		"Spotify is down": answerJSON(503, ""), "Spotify asks for an hour": refuseFor("3600"),
	} {
		t.Run(name, func(t *testing.T) {
			h := newLinkedHarness(t)
			running(t, h, func(t *testing.T) {
				if h.Track() == nil {
					t.Fatal("nothing plays to begin with")
				}
				h.fake.playing = failure
				pass(9*time.Minute + 50*time.Second)
				if h.Track() == nil {
					t.Error("the track was forgotten too early")
				}
				pass(15 * time.Second)
				if h.Track() != nil || h.View().Playing != nil {
					t.Error("after ten minutes the track still plays")
				}
				h.fake.playing = answerJSON(200, trackJSON("Song", "https://i.scdn.co/cover-1", true))
				pass(time.Hour)
				if track := h.Track(); track == nil || track.Cover == nil {
					t.Errorf("when Spotify answers again the track is %+v", track)
				}
			})
		})
	}
}

func TestAnAccountSpotifyRefusesIsSaidAtOnce(t *testing.T) {
	h := newLinkedHarness(t)
	h.fake.playing = answerJSON(403, `{"error":{"status":403}}`)
	running(t, h, func(t *testing.T) {
		if h.View().Error != accountRefusedMessage {
			t.Errorf("the error is %q", h.View().Error)
		}
		pass(59 * time.Second)
		if h.fake.count("playing") != 1 {
			t.Errorf("asked %d times within a minute", h.fake.count("playing"))
		}
	})
}

func TestSpotifyIsLeftAloneForAsLongAsItAsks(t *testing.T) {
	h := newLinkedHarness(t)
	working := h.fake.playing
	running(t, h, func(t *testing.T) {
		before := h.Track()
		h.fake.playing = func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "600")
			w.WriteHeader(http.StatusTooManyRequests)
		}
		pass(playingInterval)
		h.fake.playing = working
		h.fake.requests = nil

		if h.View().Error != slowDownMessage || h.Track() != before {
			t.Errorf("the view is %+v", h.View())
		}
		// Not even linking another account may cut the pause short
		h.fake.token = answerJSON(200, `{"access_token":"a","refresh_token":"refresh-2","expires_in":3600}`)
		if err := h.Complete(t.Context(), "code", startLogin(t, h)); err != nil {
			t.Fatal(err)
		}
		pass(599 * time.Second)
		if want := []string{"authorization_code"}; !slices.Equal(h.fake.requests, want) {
			t.Errorf("asked for %v during the pause", h.fake.requests)
		}
		pass(2 * time.Second)
		if h.fake.count("playing") != 1 || h.View().Error != "" {
			t.Errorf("after the pause: %v, %+v", h.fake.requests, h.View())
		}
	})
}

func TestRetryAfterIsReadInSeconds(t *testing.T) {
	for header, want := range map[string]time.Duration{
		"": 0, "7": 7 * time.Second, "-3": 0, "soon": 0, "9000000000000": longestPause,
	} {
		if got := parseRetryAfter(header); got != want {
			t.Errorf("Retry-After %q gives %v, want %v", header, got, want)
		}
	}
}

func TestTheDemoStandsInForAnAccount(t *testing.T) {
	h := newHarness(t)
	h.credentials = Credentials{}
	running(t, h, func(t *testing.T) {
		h.SetDemo(true)
		pass(time.Hour)
		if view := h.View(); !h.Demo() || !view.Configured || !view.Linked || view.Playing == nil {
			t.Errorf("the view is %+v", view)
		}
		if track := h.Track(); track == nil || !track.Playing || track.Cover == nil || h.Cover() == nil {
			t.Error("the demo track is not playing with its cover")
		}
		h.SetDemo(false)
		if h.View() != (View{}) || h.Track() != nil {
			t.Errorf("after the demo the view is %+v", h.View())
		}

		h.SetDemo(true)
		if err := h.Unlink(); err != nil || h.Demo() || h.Track() != nil {
			t.Errorf("unlinking did not end the demo: %v", err)
		}
		if len(h.fake.requests) != 0 {
			t.Errorf("the demo asked Spotify for %v", h.fake.requests)
		}
	})
}

func TestTheDemoPausesALinkedAccount(t *testing.T) {
	h := newLinkedHarness(t)
	running(t, h, func(t *testing.T) {
		h.SetDemo(true)
		pass(time.Second)
		asked := len(h.fake.requests)
		pass(time.Hour)
		if len(h.fake.requests) != asked {
			t.Errorf("asked for %v during the demo", h.fake.requests[asked:])
		}
		h.SetDemo(false)
		synctest.Wait()
		if h.View().Account != "Sam" || h.Track().Title != "Song" {
			t.Errorf("after the demo the view is %+v", h.View())
		}
	})
}

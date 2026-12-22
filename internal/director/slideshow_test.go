package director

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

func TestTheSlideshowGoesRoundInOrder(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b", "c"}, func(t *testing.T, r *rig) {
		r.wantPhoto("first", "a")
		r.after(photoInterval - time.Second)
		r.wantPhoto("just before the interval is over", "a")
		r.after(time.Second)
		r.wantPhoto("when it is over", "b")
		if got, want := r.photosShown(5), []string{"b", "c", "a", "b", "c"}; !slices.Equal(got, want) {
			t.Errorf("the photos were %v, want %v", got, want)
		}
	})
}

func TestAPhotoIsReadBeforeItsTurnAndTheRenderLoopNeverReads(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b", "c"}, func(t *testing.T, r *rig) {
		if read, want := r.photosRead(), []string{"a", "b"}; !slices.Equal(read, want) {
			t.Errorf("the photos read so far are %v, want %v", read, want)
		}
		r.frames(100)
		if read := r.photosRead(); len(read) != 2 {
			t.Errorf("photos were read while nothing changed: %v", read)
		}
	})
}

func TestAShorterIntervalAppliesToThePhotoOnDisplay(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.after(10 * time.Second)
		plan := photoPlan()
		plan.PhotoInterval = 5 * time.Second
		r.SetPlan(plan)
		r.frame()
		r.wantPhoto("then", "b")
	})
}

func TestTheSlideshowObeysTheDashboard(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b", "c"}, func(t *testing.T, r *rig) {
		r.Pause()
		if !r.Status().Paused {
			t.Error("the status does not say paused")
		}
		r.after(10 * photoInterval)
		r.wantPhoto("paused", "a")
		r.Next()
		r.frame()
		r.wantPhoto("next while paused", "b")
		r.after(10 * photoInterval)
		r.wantPhoto("still paused", "b")

		r.Resume()
		r.after(photoInterval - time.Second)
		r.wantPhoto("resumed, for the rest of a whole interval", "b")
		r.after(time.Second)
		r.wantPhoto("after it", "c")

		r.Previous()
		r.frame()
		r.wantPhoto("previous", "b")
		r.Previous()
		r.frame()
		r.Previous()
		r.frame()
		r.wantPhoto("previous past the beginning", "c")
		r.after(photoInterval - time.Second)
		r.wantPhoto("a button gives the photo a whole interval", "c")
		r.after(time.Second)
		r.wantPhoto("and it goes on from there", "a")

		// Pressed faster than frames are drawn
		r.Next()
		synctest.Wait()
		r.Next()
		r.frame()
		r.wantPhoto("two presses in one frame", "c")
		r.Next()
		synctest.Wait()
		r.Previous()
		r.frame()
		r.wantPhoto("there and back in one frame", "c")
	})
}

func TestNextEndsTheInfoCards(t *testing.T) {
	plan := photoPlan()
	plan.Layout, plan.InfoEvery = PhotosInfo, 1
	inBubble(t, plan, []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.after(photoInterval)
		r.wantDrawn("after a photo", clockCard)
		r.Next()
		r.frame()
		r.wantPhoto("after next", "b")
	})
}

func TestWithoutPhotosTheClockIsShownInstead(t *testing.T) {
	for _, layout := range []string{Photos, PhotosInfo} {
		plan := photoPlan()
		plan.Layout = layout
		inBubble(t, plan, nil, func(t *testing.T, r *rig) {
			r.wantView("without photos", ClockWeather, BecauseNoPhotos)
			r.wantDrawn("without photos", clockWeatherScene)
			// There is nothing to move to, and the presses must not come back later
			for range 2 {
				r.Next()
				r.frame()
			}

			r.SetPlaylist([]string{"a", "b"})
			r.frame()
			r.wantView("with photos", layout, BecauseChosen)
			r.wantPhoto("with photos", "a")

			r.SetPlaylist(nil)
			r.frame()
			r.wantView("when they are gone", ClockWeather, BecauseNoPhotos)
			if id := r.Status().PhotoID; id != "" {
				t.Errorf("the status still names photo %q", id)
			}
		})
	}
}

func TestThePlaylistChangesUnderfoot(t *testing.T) {
	for _, test := range []struct {
		name    string
		changed []string
		want    []string
	}{
		{"photos added behind", []string{"a", "b", "c", "d", "e"}, []string{"b", "c", "d", "e", "a"}},
		{"a photo added next", []string{"a", "b", "x", "c"}, []string{"b", "x", "c", "a"}},
		{"a new order", []string{"c", "b", "a"}, []string{"b", "a", "c"}},
		{"the next photo removed", []string{"a", "b", "d"}, []string{"b", "d", "a"}},
		{"the photo on display removed", []string{"a", "c", "d"}, []string{"c", "d", "a"}},
		{"it and the next removed", []string{"a", "d"}, []string{"d", "a"}},
		{"it and all after it removed", []string{"a"}, []string{"a", "a"}},
		{"everything replaced", []string{"x", "y"}, []string{"x", "y", "x"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			inBubble(t, photoPlan(), []string{"a", "b", "c", "d"}, func(t *testing.T, r *rig) {
				r.after(photoInterval)
				r.wantPhoto("before the change", "b")
				r.SetPlaylist(test.changed)
				r.frame()
				if got := r.photosShown(len(test.want)); !slices.Equal(got, test.want) {
					t.Errorf("the photos were %v, want %v", got, test.want)
				}
			})
		})
	}
}

func TestAPhotoRemovedDuringMusicIsGoneAfterwards(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.SetTrack(track(true))
		r.frame()
		r.SetPlaylist([]string{"b"})
		r.frame()
		plan := photoPlan()
		plan.MusicTakesOver = false
		r.SetPlan(plan)
		r.frame()
		r.wantPhoto("afterwards", "b")
	})
}

func TestAPhotoThatCannotBeReadIsSkipped(t *testing.T) {
	inFreshBubble(t, photoPlan(), []string{"a", "b", "c", "d"}, func(t *testing.T, r *rig) {
		r.spoil("a", "c")
		r.frame()
		r.after(startupLength)
		if got, want := r.photosShown(4), []string{"b", "d", "b", "d"}; !slices.Equal(got, want) {
			t.Errorf("the photos were %v, want %v", got, want)
		}
		r.Previous()
		r.frame()
		r.wantPhoto("previous skips it too", "b")

		r.spoil("a", "b", "c", "d")
		r.after(photoInterval)
		r.after(photoInterval)
		r.wantDrawn("when no other can be read any more", photoScene)
	})
}

func TestWhenNoPhotoCanBeReadTheClockIsShownAndTheyAreTriedAgain(t *testing.T) {
	inFreshBubble(t, photoPlan(), []string{"a", "b"}, func(t *testing.T, r *rig) {
		r.spoil("a", "b")
		r.frame()
		r.after(startupLength)
		r.wantView("unreadable", ClockWeather, BecauseNoPhotos)
		r.frames(100)
		if tried := r.photosRead(); len(tried) != 2 {
			t.Errorf("the photos tried in a row were %v, want each once", tried)
		}

		r.spoil()
		time.Sleep(reloadInterval)
		r.frame()
		r.wantPhoto("readable again", "a")
	})
}

func TestShuffleShowsEveryPhotoOnceBeforeAnyRepeats(t *testing.T) {
	photos := []string{"a", "b", "c", "d", "e"}
	plan := photoPlan()
	plan.Shuffled = true
	inBubble(t, plan, photos, func(t *testing.T, r *rig) {
		shown := r.photosShown(200 * len(photos))
		orders := map[string]bool{}
		for pass := range slices.Chunk(shown, len(photos)) {
			sorted := slices.Sorted(slices.Values(pass))
			if !slices.Equal(sorted, photos) {
				t.Fatalf("a pass showed %v", pass)
			}
			orders[pass[0]+pass[1]+pass[2]+pass[3]+pass[4]] = true
		}
		for index := 1; index < len(shown); index++ {
			if shown[index] == shown[index-1] {
				t.Fatalf("photo %q was shown twice in a row", shown[index])
			}
		}
		// 200 passes over the 120 orders there are
		if len(orders) < 60 {
			t.Errorf("only %d different orders in 200 passes", len(orders))
		}
	})
}

func TestShuffleGoesBackToWhatWasReallyShown(t *testing.T) {
	plan := photoPlan()
	plan.Shuffled = true
	inBubble(t, plan, []string{"a", "b", "c", "d"}, func(t *testing.T, r *rig) {
		shown := r.photosShown(10)
		for index := 8; index >= 4; index-- {
			r.Previous()
			r.frame()
			r.wantPhoto("one back", shown[index])
		}
	})
}

func TestShuffleShowsPhotosAddedMeanwhileInTheSamePassAndRepeatsNone(t *testing.T) {
	plan := photoPlan()
	plan.Shuffled = true
	inBubble(t, plan, []string{"a", "b", "c", "d"}, func(t *testing.T, r *rig) {
		// Into the middle of the second pass, so that the first one is there to be confused with it
		shown := r.photosShown(6)[4:]
		// One after another, as an upload of several photos brings them
		r.SetPlaylist([]string{"a", "b", "c", "d", "e"})
		r.frame()
		r.SetPlaylist([]string{"a", "b", "c", "d", "e", "f"})
		r.frame()
		shown = append(shown, r.photosShown(5)[1:]...)
		if got := slices.Sorted(slices.Values(shown)); !slices.Equal(got, []string{"a", "b", "c", "d", "e", "f"}) {
			t.Errorf("the pass showed %v", shown)
		}
	})
}

func TestSwitchingShuffleKeepsThePhotoOnDisplay(t *testing.T) {
	inBubble(t, photoPlan(), []string{"a", "b", "c", "d"}, func(t *testing.T, r *rig) {
		r.after(photoInterval)
		plan := photoPlan()
		plan.Shuffled = true
		r.SetPlan(plan)
		r.frame()
		r.wantPhoto("shuffled", "b")
		if got := slices.Sorted(slices.Values(r.photosShown(4))); !slices.Equal(got, []string{"a", "b", "c", "d"}) {
			t.Errorf("the first shuffled pass showed %v", got)
		}
		current := r.Status().PhotoID
		r.SetPlan(photoPlan())
		r.frame()
		r.wantPhoto("in order again", current)
		following := map[string]string{"a": "b", "b": "c", "c": "d", "d": "a"}
		r.after(photoInterval)
		r.wantPhoto("after it", following[current])
	})
}

// Everything the dashboard can do at once while frames are drawn. It is most useful with the race detector.
func TestTheSlideshowSettlesAfterAnythingFromAnyGoroutine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		director, err := New(Config{
			NewScene:  func(string) (scene.Scene, error) { return blank{}, nil },
			LoadPhoto: func(id string) (*frame.Frame, error) { return photoOf(id), nil },
		})
		if err != nil {
			t.Fatal(err)
		}
		go director.Run(t.Context())

		var hands sync.WaitGroup
		for _, act := range []func(round int){
			func(int) { director.Next() },
			func(int) { director.Previous() },
			func(round int) { director.SetPlaylist([]string{"a", "b", "c", "d", "e"}[round%5:]) },
			func(round int) {
				plan := photoPlan()
				plan.PhotoInterval, plan.Shuffled = time.Nanosecond, round%3 == 0
				director.SetPlan(plan)
			},
			func(int) { director.Status() },
		} {
			hands.Go(func() {
				for round := range 2000 {
					act(round)
				}
			})
		}
		var picture frame.Frame
		for range 5000 {
			director.Render(&picture, time.Now(), true, ticksPerSecond)
		}
		hands.Wait()

		director.SetPlan(photoPlan())
		director.SetPlaylist([]string{"x", "y"})
		for range 3 {
			synctest.Wait()
			director.Render(&picture, time.Now(), true, ticksPerSecond)
		}
		if id := director.Status().PhotoID; id != "x" && id != "y" {
			t.Errorf("the slideshow settled on photo %q", id)
		}
	})
}

type blank struct{}

func (blank) Draw(f *frame.Frame, _ *scene.Inputs) { f.Clear() }

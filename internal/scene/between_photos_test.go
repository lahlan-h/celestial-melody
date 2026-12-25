package scene_test

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// The planets and the earth come up between the photos for years, each time inside the render loop. On the Pi a frame
// has 33 ms, and everything takes some twenty times as long as on a laptop.
func TestNoFrameIsHeldUpWhenTheOtherScreensComeUpBetweenThePhotos(t *testing.T) {
	const ticksPerSecond, ticks, replays = 30, 60 * 30, 5

	// The least of several replays is what a frame takes by itself, whatever else the machine is doing
	var took [ticks]time.Duration
	comesUp := 0
	for range replays {
		comesUp = 0
		display, err := director.New(director.Config{
			NewScene: func(name string) (scene.Scene, error) {
				if name == "earth" {
					comesUp++
				}
				return scene.New(name)
			},
			LoadPhoto: func(id string) (*frame.Frame, error) {
				photo := &frame.Frame{}
				photo.Fill(frame.Color{R: id[0], G: 90, B: 60})
				return photo, nil
			},
			StartupLength: time.Second,
		})
		if err != nil {
			t.Fatal(err)
		}
		display.SetPlan(director.Plan{Layout: director.Photos, PhotoTransition: "crossfade",
			PhotoInterval: 5 * time.Second, PhotoOverlay: scene.OverlayClockWeather, InfoEvery: 1})
		display.SetWeather(&scene.Weather{Condition: sky.Rain, IsDay: true, Temperature: 21, High: 24, Low: 13})
		display.SetPlaylist([]string{"a", "b", "c"})
		go display.Run(t.Context())
		comesUp = 0

		var picture frame.Frame
		began := time.Date(2026, time.June, 10, 10, 24, 0, 0, time.UTC)
		for tick := range ticks {
			if tick%ticksPerSecond == 0 {
				// The photo after this one is read in the background
				time.Sleep(time.Millisecond)
			}
			now := began.Add(time.Duration(tick) * time.Second / ticksPerSecond)
			start := time.Now()
			display.Render(&picture, now, true, ticksPerSecond)
			if spent := time.Since(start); took[tick] == 0 || spent < took[tick] {
				took[tick] = spent
			}
		}
	}
	if comesUp < 3 {
		t.Fatalf("the earth came up %d times in a minute", comesUp)
	}

	worst, at := time.Duration(0), 0
	for tick, spent := range took {
		if spent > worst {
			worst, at = spent, tick
		}
	}
	began := time.Now()
	scene.WorkOutTheEarth()
	working := time.Since(began)
	t.Logf("the longest frame took %v, at tick %d; the map of the earth takes %v", worst, at, working)
	// Against the map, because a limit in milliseconds would be another one on every machine
	if worst > working/10 {
		t.Errorf("a frame took %v, which is no small part of the %v that the map takes", worst, working)
	}
}

package director

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// BenchmarkRender is a whole frame as the app asks for it, with the real scenes, on an ordinary day and on the two
// that are dressed up. The difference between the days is all that an occasion costs:
//
//	dev/go test -run '^$' -bench Render ./internal/director/
func BenchmarkRender(b *testing.B) {
	// Heavy rain by day is about the dearest weather, and the giants at dawn the dearest forest
	rain := &scene.Weather{Condition: sky.HeavyRain, IsDay: true, Temperature: 21, High: 28, Low: 14}
	ahead := *rain
	ahead.Ahead = "+47h"
	cover := &scene.Cover{}
	for index := range cover.Pix {
		cover.Pix[index] = uint8(index)
	}

	screens := []struct {
		name, layout string
		isPreviewed  bool
	}{{"planets", Planets, false}, {"weather", Weather, false}, {"forest", Forest, false},
		{"garden", Garden, false}, {"music", NowPlaying, false}, {"forecast-preview", Planets, true}}
	days := []struct {
		name   string
		begins time.Time
	}{{"ordinary", time.Date(2026, time.July, 7, 0, 0, 0, 0, summerTime)}, {"christmas", christmasDay},
		{"birthday", birthday}}

	for _, screen := range screens {
		for _, day := range days {
			b.Run(screen.name+"/"+day.name, func(b *testing.B) {
				d, err := New(Config{NewScene: scene.New, StartupLength: time.Millisecond})
				if err != nil {
					b.Fatal(err)
				}
				d.SetPlan(keeping(Plan{Layout: screen.layout, Planets: scene.PlanetsLook{Orbits: true, Trails: true,
					Corners: [4]scene.Widget{scene.WidgetDate, scene.WidgetWeather, scene.WidgetHighLow, scene.WidgetMoon}},
					Forest: scene.ForestLook{Background: "giants-at-dawn", Clock: scene.ForestClock{Shown: true,
						Position: scene.ClockBottom, Size: scene.ClockMedium}}}))
				d.SetWeather(rain)
				d.SetBooks(scene.NewBooks(200, 4, 24))
				d.SetTrack(&scene.Track{Title: "Song", Playing: true, Cover: cover})
				// The reading of the monotonic clock, which the end of a preview is judged by, as the app's has
				now := time.Now().Add(time.Until(day.begins.Add(9 * time.Hour))).In(summerTime)
				if screen.isPreviewed {
					d.PreviewForecast(&ForecastPreview{Weather: &ahead, Until: now.Add(time.Hour)})
				}

				var picture frame.Frame
				render := func() {
					d.Render(&picture, now, true, ticksPerSecond)
					now = now.Add(time.Second / ticksPerSecond)
				}
				// Past the start-up and the fade from it
				for range 3 * ticksPerSecond {
					render()
				}
				b.ReportAllocs()
				for b.Loop() {
					render()
				}
			})
		}
	}
}

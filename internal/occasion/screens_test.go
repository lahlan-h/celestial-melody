package occasion_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// evening is on neither occasion's day, because the scenes must not care.
var evening = time.Date(2026, time.December, 22, 20, 6, 0, 0, time.FixedZone("AEDT", 11*60*60))

func weatherOf(condition sky.Condition, isDay bool) *scene.Weather {
	return &scene.Weather{Condition: condition, IsDay: isDay, Temperature: 21.4, High: 28, Low: 14,
		Sunrise: evening.Add(-14 * time.Hour), Sunset: evening.Add(36 * time.Minute)}
}

// sunset is bright to every edge.
func sunset() *frame.Frame {
	picture := &frame.Frame{}
	for y := range frame.Height {
		for x := range frame.Width {
			color := frame.Mix(frame.Color{R: 60, G: 50, B: 140}, frame.Color{R: 255, G: 150, B: 90}, uint8(y*4))
			if math.Hypot(float64(x)-40, float64(y)-34) < 9 {
				color = frame.Color{R: 255, G: 240, B: 190}
			}
			picture.Set(x, y, color)
		}
	}
	return picture
}

// letterboxed is a wide photo with black above and below it.
func letterboxed() *frame.Frame {
	picture := sunset()
	picture.FillRect(0, 0, frame.Width, 10, frame.Color{})
	picture.FillRect(0, frame.Height-10, frame.Width, 10, frame.Color{})
	return picture
}

func quarteredCover() *scene.Cover {
	quarters := [4]frame.Color{{R: 230, G: 60, B: 90}, {R: 250, G: 190, B: 60}, {R: 40, G: 150, B: 200}, {R: 90, G: 200, B: 110}}
	cover := &scene.Cover{}
	for y := range scene.CoverSize {
		for x := range scene.CoverSize {
			color := quarters[y*2/scene.CoverSize*2+x*2/scene.CoverSize]
			copy(cover.Pix[(y*scene.CoverSize+x)*3:], []uint8{color.R, color.G, color.B})
		}
	}
	return cover
}

type screen struct {
	name, scene string
	inputs      scene.Inputs
	// fillsEdges is for a picture that leaves the trimmings no room.
	fillsEdges bool
}

// screens is every screen a layout can show, as busy as it gets.
var screens = []screen{
	{"planets", "planets", scene.Inputs{Weather: weatherOf(sky.PartlyCloudy, true), Planets: scene.PlanetsLook{
		Orbits: true, Trails: true,
		Corners: [4]scene.Widget{scene.WidgetDate, scene.WidgetWeather, scene.WidgetHighLow, scene.WidgetMoon}}}, false},
	{"earth", "earth", scene.Inputs{Weather: weatherOf(sky.PartlyCloudy, true)}, false},
	{"earth-storm", "earth", scene.Inputs{Weather: weatherOf(sky.Thunderstorm, false)}, false},
	{"earth-snow", "earth", scene.Inputs{Weather: weatherOf(sky.Snow, true)}, false},
	{"garden", "garden", scene.Inputs{Books: scene.NewBooks(31, 2, 24), Garden: scene.GardenLook{Clock: true, Count: true}}, true},
	{"photo", "photo", scene.Inputs{Photo: sunset()}, true},
	{"photo-letterboxed", "photo", scene.Inputs{Photo: letterboxed()}, false},
	{"photo-clock", "photo", scene.Inputs{Photo: sunset(), PhotoOverlay: scene.OverlayClockWeather,
		Weather: weatherOf(sky.Rain, true)}, true},
	{"now-playing", "now-playing", scene.Inputs{Track: &scene.Track{Title: "Song", Playing: true, Cover: quarteredCover()}}, false},
	{"rest", "rest", scene.Inputs{}, false},
}

var occasions = []struct {
	name string
	day  occasion.Occasion
}{{"christmas", occasion.Christmas}, {"birthday", occasion.Birthday}}

// playing returns what draws the next frame of a screen, and the tick it is drawn at.
func playing(t testing.TB, shown screen) func(f *frame.Frame) (tick uint64) {
	t.Helper()
	drawn, err := scene.New(shown.scene)
	if err != nil {
		t.Fatal(err)
	}
	inputs := shown.inputs
	inputs.TicksPerSecond, inputs.Now, inputs.ClockSynced = 30, evening, true
	return func(f *frame.Frame) uint64 {
		drawn.Draw(f, &inputs)
		inputs.Tick++
		return inputs.Tick - 1
	}
}

// pictureAt is a screen as it stands at a tick.
func pictureAt(t *testing.T, shown screen, tick uint64) *frame.Frame {
	t.Helper()
	next, picture := playing(t, shown), &frame.Frame{}
	for next(picture) < tick {
	}
	return picture
}

func TestEveryScreenIsDressedUpAsInItsGoldenFrame(t *testing.T) {
	const tick = 90
	for _, screen := range screens {
		for _, dressed := range occasions {
			name := fmt.Sprintf("%s-%s-%04d", dressed.name, screen.name, tick)
			t.Run(name, func(t *testing.T) {
				picture := pictureAt(t, screen, tick)
				occasion.Draw(picture, dressed.day, tick, 30)
				frametest.Golden(t, name, picture)
			})
		}
	}
}

// Every pixel the screen lights is as the screen left it, and so is every pixel beside one.
func TestTheTrimmingsHideNothingOnAnyScreen(t *testing.T) {
	for _, screen := range screens {
		t.Run(screen.name, func(t *testing.T) {
			next := playing(t, screen)
			trimmed := map[occasion.Occasion]int{}
			for range 20 * 30 {
				var under frame.Frame
				tick := next(&under)
				for _, dressed := range occasions {
					picture := under
					occasion.DrawGarlands(&picture, dressed.day, tick)
					trimmed[dressed.day] = 0
					for y := range frame.Height {
						for x := range frame.Width {
							if picture.At(x, y) == under.At(x, y) {
								continue
							}
							trimmed[dressed.day]++
							for beside := range 9 {
								if under.At(x-1+beside%3, y-1+beside/3) != black {
									t.Fatalf("at tick %d a trimming for %s stands at (%d,%d), on or beside a lit pixel",
										tick, dressed.name, x, y)
								}
							}
						}
					}
				}
			}
			for _, dressed := range occasions {
				if isDressed := trimmed[dressed.day] > 0; isDressed == screen.fillsEdges {
					t.Errorf("%d pixels of trimmings for %s, though the edges are filled: %t", trimmed[dressed.day],
						dressed.name, screen.fillsEdges)
				}
			}
		})
	}
}

// A trimming that makes way for a twinkling star would blink with it, so none hangs near one.
func TestTheTrimmingsHoldStillOnEveryScreen(t *testing.T) {
	moving := append(slices.Clone(screens), screen{name: "earth-no-weather", scene: "earth"})
	for condition := sky.Clear; condition <= sky.Thunderstorm; condition++ {
		for _, isDay := range []bool{true, false} {
			moving = append(moving, screen{name: fmt.Sprintf("earth-%s-day-%t", condition, isDay), scene: "earth",
				inputs: scene.Inputs{Weather: weatherOf(condition, isDay)}})
		}
	}
	for _, screen := range moving {
		for _, dressed := range occasions {
			t.Run(screen.name+"-"+dressed.name, func(t *testing.T) {
				next := playing(t, screen)
				var before [frame.Height][frame.Width]bool
				for range 60 * 30 {
					var under, trimmed [frame.Height][frame.Width]bool
					var picture frame.Frame
					tick := next(&picture)
					for y := range frame.Height {
						for x := range frame.Width {
							under[y][x] = picture.At(x, y) != black
						}
					}
					occasion.DrawGarlands(&picture, dressed.day, tick)
					for y := range frame.Height {
						for x := range frame.Width {
							trimmed[y][x] = !under[y][x] && picture.At(x, y) != black
						}
					}
					if tick > 0 && trimmed != before {
						t.Fatalf("at tick %d a trimming comes or goes", tick)
					}
					before = trimmed
				}
			})
		}
	}
}

// galaxy turns under the panel's edges, so the display dresses it up without trimmings.
var galaxy = screen{name: "galaxy", scene: "planets", inputs: scene.Inputs{Weather: weatherOf(sky.PartlyCloudy, true),
	Planets: scene.PlanetsLook{Galaxy: true,
		Corners: [4]scene.Widget{scene.WidgetDate, scene.WidgetWeather, scene.WidgetHighLow, scene.WidgetMoon}}}}

func TestTheGalaxyIsDressedUpWithWhatFallsAlone(t *testing.T) {
	const tick = 90
	for _, dressed := range occasions {
		t.Run(dressed.name, func(t *testing.T) {
			picture := pictureAt(t, galaxy, tick)
			want := *picture
			occasion.DrawWithoutTrimmings(picture, dressed.day, tick, 30)
			occasion.DrawFalling(&want, dressed.day, tick)
			if !picture.Equal(&want) {
				t.Error("more than what falls is drawn over the galaxy")
			}
			frametest.Golden(t, fmt.Sprintf("%s-galaxy-%04d", dressed.name, tick), picture)
		})
	}
}

// The shade of the clock darkens the forest right up to the panel's edges. Where it left black there, a trimming would
// hang alone beside the clock, and come and go with whatever moves in the forest.
func TestNoTrimmingHangsInAnyForest(t *testing.T) {
	for _, background := range scene.ForestBackgrounds() {
		t.Run(background, func(t *testing.T) {
			for position := range scene.ClockPositions() {
				next := playing(t, screen{scene: "forest", inputs: scene.Inputs{Forest: scene.ForestLook{Background: background,
					Clock: scene.ForestClock{Shown: true, Position: scene.ClockPosition(position), Size: scene.ClockLarge,
						Seconds: true, Date: true}}}})
				for range 20 * 30 {
					var under frame.Frame
					tick := next(&under)
					for _, dressed := range occasions {
						picture := under
						occasion.DrawGarlands(&picture, dressed.day, tick)
						if !picture.Equal(&under) {
							t.Fatalf("at tick %d a trimming for %s hangs beside the clock at the %s", tick, dressed.name,
								scene.ClockPosition(position))
						}
					}
				}
			}
		})
	}
}

func BenchmarkFrame(b *testing.B) {
	for _, screen := range screens {
		for _, dressed := range append([]struct {
			name string
			day  occasion.Occasion
		}{{"none", occasion.None}}, occasions...) {
			b.Run(screen.name+"/"+dressed.name, func(b *testing.B) {
				next := playing(b, screen)
				var picture frame.Frame
				next(&picture)
				b.ReportAllocs()
				for b.Loop() {
					occasion.Draw(&picture, dressed.day, next(&picture), 30)
				}
			})
		}
	}
}

// TestContactSheets draws nothing unless it is asked to:
//
//	dev/go test ./internal/occasion/ -run TestContactSheets -look /src/build/look
func TestContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, dressed := range occasions {
		sheet := frametest.Sheet{Columns: 3, DotPitch: 6}
		for _, screen := range screens {
			picture := pictureAt(t, screen, 90)
			occasion.Draw(picture, dressed.day, 90, 30)
			sheet.Add(picture)
		}
		sheet.Write(t, "occasion-"+dressed.name)

		moving := frametest.Sheet{Columns: 6, DotPitch: 4}
		for shown := range uint64(12) {
			var picture frame.Frame
			occasion.Draw(&picture, dressed.day, 90+shown*4, 30)
			moving.Add(&picture)
		}
		moving.Write(t, "occasion-"+dressed.name+"-moving")
	}
}

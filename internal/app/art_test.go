package app

import (
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/library"
	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/settings"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// art fetches a picture and checks its size.
func (r *running) art(path string, width, height int) image.Image {
	r.t.Helper()
	answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/art/"+path, nil))
	picture, err := png.Decode(answer.Body)
	if err != nil {
		r.t.Fatalf("%s answered %d (%v)", path, answer.Code, err)
	}
	if size := picture.Bounds().Size(); size.X != width || size.Y != height {
		r.t.Fatalf("%s is %v, want %dx%d", path, size, width, height)
	}
	return picture
}

func (r *running) hasNoArt(paths ...string) {
	r.t.Helper()
	for _, path := range paths {
		if answer := r.ask(httptest.NewRequest(http.MethodGet, "/api/art/"+path, nil)); answer.Code != http.StatusNotFound {
			r.t.Errorf("%s answered %d", path, answer.Code)
		}
	}
}

// wantPicture compares a picture with the top left part of a frame.
func wantPicture(t *testing.T, name string, got image.Image, want *frame.Frame, unlit color.NRGBA) {
	t.Helper()
	size := got.Bounds().Size()
	for y := range size.Y {
		for x := range size.X {
			shown := unlit
			if lit := want.At(x, y); lit != (frame.Color{}) {
				shown = color.NRGBA{R: lit.R, G: lit.G, B: lit.B, A: 255}
			}
			if at := color.NRGBAModel.Convert(got.At(x, y)); at != shown {
				t.Fatalf("%s is %v at %d,%d, want %v", name, at, x, y, shown)
			}
		}
	}
}

func TestAPictureThatCannotBeEncodedIsAnError(t *testing.T) {
	answer := httptest.NewRecorder()
	writePNG(answer, "no-store", &frame.Frame{}, 0, 0, noLED)
	if answer.Code != http.StatusInternalServerError {
		t.Errorf("answered %d with %d bytes", answer.Code, answer.Body.Len())
	}
}

func TestWeatherArtIsThePanelsSignOnNothing(t *testing.T) {
	r := startApp(t, false, nil)
	for _, condition := range sky.All() {
		for name, isDay := range map[string]bool{"day": true, "night": false} {
			path := "weather/" + condition.String() + "-" + name + ".png"
			var want frame.Frame
			scene.DrawSign(&want, 0, 0, condition, isDay)
			wantPicture(t, path, r.art(path, 9, 9), &want, color.NRGBA{})
		}
	}
	r.hasNoArt("weather/clear-day", "weather/clear.png", "weather/hail-day.png", "weather/-day.png",
		"weather/clear-noon.png")
}

func TestScreenArtIsWhatTheLayoutWouldShow(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	r.set(`{"planets":{"orbits":false,"corners":["none","none","none","none"]}}`)

	r.hasNoArt("screens/photos", "screens/party", "screens/clock-weather")
	plain := r.art("screens/planets", 64, 64)
	if corner := color.NRGBAModel.Convert(plain.At(0, 0)); corner != (color.NRGBA{A: 255}) {
		t.Errorf("an empty corner is %v, want a dark LED", corner)
	}
	r.set(`{"planets":{"corners":["date","none","none","none"]}}`)
	var date frame.Frame
	scene.DrawWidget(&date, scene.WidgetDate, &scene.Inputs{ClockSynced: true, Now: r.app.display.now()})
	marked := r.art("screens/planets", 64, 64).(interface {
		SubImage(area image.Rectangle) image.Image
	}).SubImage(image.Rect(0, 0, scene.WidgetWidth-4, scene.WidgetHeight))
	wantPicture(t, "the corner with the date", marked, &date, color.NRGBA{A: 255})

	for _, screen := range []string{"weather", "forest", "garden", "now-playing"} {
		picture := r.art("screens/"+screen, 64, 64)
		if lit := litIn(picture); lit < 20 {
			t.Errorf("%s has %d lit LEDs", screen, lit)
		}
	}

	album := decode[library.Album](t, r.jsonFrom(http.MethodPost, "/api/albums", `{"name":"Two"}`, nil),
		http.StatusCreated)
	r.upload(album.ID, "image/png", pngOf(t, 64, 64, color.NRGBA{R: 200, A: 255}))
	photo, err := r.app.library.Frame(r.app.library.Playlist()[0])
	if err != nil {
		t.Fatal(err)
	}
	wantPicture(t, "photos", r.art("screens/photos", 64, 64), photo, color.NRGBA{A: 255})
}

func litIn(picture image.Image) (lit int) {
	size := picture.Bounds().Size()
	for y := range size.Y {
		for x := range size.X {
			if red, green, blue, _ := picture.At(x, y).RGBA(); red+green+blue > 0 {
				lit++
			}
		}
	}
	return lit
}

func TestEveryForestIsListedAndDrawnWithoutTheClock(t *testing.T) {
	r := startApp(t, false, nil)
	listed := decode[map[string][]string](t, r.ask(httptest.NewRequest(http.MethodGet, "/api/forests", nil)),
		http.StatusOK)
	if len(listed) != 1 || !slices.Equal(listed["backgrounds"], scene.ForestBackgrounds()) {
		t.Fatalf("the forests are %v, want %v", listed, scene.ForestBackgrounds())
	}
	for _, background := range listed["backgrounds"] {
		var want frame.Frame
		if err := scene.DrawForestBackground(&want, background); err != nil {
			t.Fatal(err)
		}
		wantPicture(t, background, r.art("forests/"+background, 64, 64), &want, color.NRGBA{A: 255})
	}
	r.hasNoArt("forests/coral-reef", "forests/", "forests/Moon-Ring", "forests/moon-ring.png", "forests/moon-ring%20",
		"forests/moon-ring%00", "forests/moon-ring/", "forests/%2e%2e", "forests/..%2Fscreens%2Fforest", "forests/%E2%9C%A8",
		"forests/"+strings.Repeat("a", 5000))
}

func TestTheForestIsShownWithItsClockOrWithout(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	r.post("/api/display", `{"layout":"forest"}`)
	r.shows("forest", "chosen")

	withClock := r.art("screens/forest", 64, 64)
	r.set(`{"forest":{"clock_shown":false}}`)
	alone := r.art("screens/forest", 64, 64)
	forest, err := scene.New("forest")
	if err != nil {
		t.Fatal(err)
	}
	var want frame.Frame
	forest.Draw(&want, &scene.Inputs{TicksPerSecond: 1})
	wantPicture(t, "the forest alone", alone, &want, color.NRGBA{A: 255})
	if reflect.DeepEqual(withClock, alone) {
		t.Error("the clock is not in the picture")
	}
}

func TestWidgetArtIsTheWidgetAlone(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.statusBecomes("a set clock", "time", func(time map[string]any) bool { return time["synced"] == true })
	for _, widget := range scene.Widgets() {
		picture := r.art("widgets/"+widget.String(), scene.WidgetWidth, scene.WidgetHeight)
		// Without weather and without a target only these three have something true to say
		wantLit := widget == scene.WidgetDate || widget == scene.WidgetMoon || widget == scene.WidgetBooksRead
		if lit := litIn(picture); (lit > 0) != wantLit {
			t.Errorf("%s has %d lit LEDs", widget, lit)
		}
	}
	r.hasNoArt("widgets/clock", "widgets/moon.png")
}

func TestThePlaceDecidesWhichWayUpTheMoonIs(t *testing.T) {
	a := &App{settings: settings.Load(t.TempDir())}
	chosen := settings.Defaults()
	if a.planOf(chosen).Southern {
		t.Error("without a place the display is in the south")
	}
	for latitude, want := range map[float64]bool{-36: true, 0: false, 50: false} {
		chosen.Weather.Place = &settings.Place{Latitude: latitude}
		if got := a.planOf(chosen).Southern; got != want {
			t.Errorf("at latitude %v: %t", latitude, got)
		}
	}
}

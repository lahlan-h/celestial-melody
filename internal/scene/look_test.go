package scene

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

var look = flag.String("look", "", "write contact sheets of every scene into this directory, to look at")

// sheet lays frames out in rows on one picture, each LED a round dot as on the panel.
type sheet struct {
	columns, dotPitch int
	frames            []*frame.Frame
}

func (s *sheet) add(picture *frame.Frame) {
	kept := *picture
	s.frames = append(s.frames, &kept)
}

func (s *sheet) image() image.Image {
	const gap = 12
	side := frame.Width*s.dotPitch + gap
	rows := (len(s.frames) + s.columns - 1) / s.columns
	canvas := image.NewRGBA(image.Rect(0, 0, s.columns*side+gap, rows*side+gap))
	for offset := 0; offset < len(canvas.Pix); offset += 4 {
		copy(canvas.Pix[offset:], []uint8{44, 46, 52, 255})
	}

	for index, picture := range s.frames {
		left, top := gap+index%s.columns*side, gap+index/s.columns*side
		for y := range frame.Height * s.dotPitch {
			for x := range frame.Width * s.dotPitch {
				canvas.SetRGBA(left+x, top+y, s.dotColor(picture, x, y))
			}
		}
	}
	return canvas
}

func (s *sheet) dotColor(picture *frame.Frame, x, y int) color.RGBA {
	// Twice the distance from the middle of the dot, which falls between pixels
	fromCentreX, fromCentreY := 2*(x%s.dotPitch)+1-s.dotPitch, 2*(y%s.dotPitch)+1-s.dotPitch
	if fromCentreX*fromCentreX+fromCentreY*fromCentreY > s.dotPitch*s.dotPitch {
		return color.RGBA{A: 255}
	}
	led := picture.At(x/s.dotPitch, y/s.dotPitch)
	return color.RGBA{R: max(led.R, 10), G: max(led.G, 10), B: max(led.B, 12), A: 255}
}

func (s *sheet) write(t *testing.T, name string) {
	t.Helper()
	if err := os.MkdirAll(*look, 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(*look, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, s.image()); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestContactSheets draws nothing unless it is asked to:
//
//	dev/go test ./internal/scene/ -run TestContactSheets -look /src/build/look
func TestContactSheets(t *testing.T) {
	if *look == "" {
		t.Skip("no -look directory given")
	}

	still := func(name, scene string, fixtures ...fixture) {
		page := sheet{columns: 4, dotPitch: 6}
		for _, moment := range fixtures {
			page.add(drawMoment(t, scene, moment, 0))
		}
		page.write(t, name)
	}
	still("clock-weather", "clock-weather", morningClear, nightRain, fahrenheit, freezing, storm, noWeather,
		notSynced, notSyncedNoWeather)
	still("clock", "clock", morningClear, nightRain, storm, notSynced)
	still("weather", "weather", morningClear, nightRain, fahrenheit, freezing, storm, notSynced)
	still("sun", "sun", morningClear, storm, noWeather, notSynced, nightRain, freezing)
	still("photo", "photo", photoPlain, photoClock, photoWeather, photoWhite)

	hours := sheet{columns: 6, dotPitch: 4}
	for hour := range 24 {
		moment := noWeather
		moment.inputs.Now, moment.inputs.TwentyFourHour = at(hour, hour*10%60+hour%10), hour%2 == 0
		hours.add(drawMoment(t, "clock-weather", moment, 0))
	}
	hours.write(t, "clock-through-the-day")

	quotes := sheet{columns: 5, dotPitch: 5}
	for _, moment := range []fixture{quoteShort, quoteMiddle, quoteLong} {
		scene, _ := New("quote")
		var picture, shown frame.Frame
		for tick := uint64(0); tick == 0 || !scene.(Finite).Done(moment.at(tick)); tick += 30 {
			scene.Draw(&picture, moment.at(tick))
			if tick%60 == 30 && !picture.Equal(&shown) {
				shown = picture
				quotes.add(&picture)
			}
		}
	}
	quotes.write(t, "quote")

	record := sheet{columns: 5, dotPitch: 6}
	for tick := uint64(0); tick < 180; tick += 18 {
		record.add(drawMoment(t, "now-playing", playing, tick))
	}
	record.write(t, "now-playing")

	resting := sheet{columns: 5, dotPitch: 6}
	for _, tick := range []uint64{0, 60, 120, 180, 566, 572, 578, 584, 590, 596} {
		resting.add(drawMoment(t, "rest", nothingOn, tick))
	}
	resting.write(t, "rest")

	icons := sheet{columns: 6, dotPitch: 6}
	for _, isDay := range []bool{true, false} {
		for tick := uint64(0); tick < 120; tick += 20 {
			picture := &frame.Frame{}
			for index, condition := range sky.All()[:9] {
				WeatherIcon(condition, isDay, tick, picture, index%3*21, index/3*21)
			}
			icons.add(picture)
		}
	}
	for tick := uint64(0); tick < 24; tick += 4 {
		picture := &frame.Frame{}
		WeatherIcon(sky.Thunderstorm, true, tick, picture, 0, 0)
		WeatherIcon(sky.HeavyRain, true, tick, picture, 32, 0)
		WeatherIcon(sky.Rain, true, tick, picture, 0, 32)
		WeatherIcon(sky.Snow, true, tick, picture, 32, 32)
		icons.add(picture)
	}
	icons.write(t, "icons")

	marks := sheet{columns: 8, dotPitch: 4}
	for _, mark := range []Mark{MarkWifiDetailsWrong, MarkUpdating, MarkUpdated, MarkUpdateFailed} {
		for tick := uint64(0); tick < 32; tick += 4 {
			picture := drawMoment(t, "clock-weather", morningClear, 0)
			DrawMark(picture, mark, tick, testTicksPerSecond)
			marks.add(picture)
		}
	}
	marks.write(t, "marks")
}

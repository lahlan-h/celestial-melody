package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// photo is a picture from the albums, with the time and the weather along its foot if the owner asked for them.
// Without a picture it is black.
type photo struct{}

const (
	overlayEdge = 2
	overlayTop  = frame.Height - overlayEdge - largeHeight
	// overlayGap is the dark columns between the sign and the temperature
	overlayGap = 2
	shadeTop   = overlayTop - 10
)

// photoLevels is how much of the photo is left in each row from shadeTop down, out of 256: it sinks into shade
// far enough for the lettering to be read over a white one.
var photoLevels = [frame.Height - shadeTop]int{232, 204, 174, 144, 116, 92, 74, 62, 54, 50,
	48, 48, 48, 48, 48, 48, 48, 48, 48, 48, 48}

// overlayTemperatureColor is dimmer than the time, which is what is looked for first.
var overlayTemperatureColor = scaled(timeColor, 180)

func (photo) Draw(f *frame.Frame, in *Inputs) {
	if in.Photo == nil {
		f.Clear()
		return
	}
	f.CopyFrom(in.Photo)
	if in.PhotoOverlay == OverlayNone {
		return
	}
	for row, level := range photoLevels {
		for x := range frame.Width {
			f.Set(x, shadeTop+row, scaled(f.At(x, shadeTop+row), level))
		}
	}

	now := timeNow(in)
	now.drawLarge(f, overlayEdge, overlayTop, timeColor)
	if in.PhotoOverlay == OverlayClockWeather && in.Weather != nil {
		drawOverlayWeather(f, in)
	}
}

// drawOverlayWeather writes the temperature against the right edge, and the sign beside it. There is room for
// both beside the longest time.
func drawOverlayWeather(f *frame.Frame, in *Inputs) {
	temperature := writeTemperature(in.Weather.Temperature, in.Fahrenheit)
	left := frame.Width - overlayEdge - largeFace.width(temperature.text())
	largeFace.draw(f, left, overlayTop, temperature.text(), overlayTemperatureColor)
	DrawSign(f, left-overlayGap-SignSize, overlayTop, in.Weather.Condition, in.Weather.IsDay)
}

// notice is a prepared picture that takes the whole display, such as a QR code or the hotspot's password, exactly as it was prepared.
type notice struct{}

func (notice) Draw(f *frame.Frame, in *Inputs) {
	if in.Notice == nil {
		f.Clear()
		return
	}
	f.CopyFrom(in.Notice)
}

package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// photo is a picture from the albums, with the time or the weather in its bottom corners if the owner asked
// for them. Without a picture it is black.
type photo struct {
	// lettering holds the overlay by itself, to find which of the photo's pixels lie beside it
	lettering frame.Frame
}

const (
	overlayMargin = 3
	glanceGap     = 3
	// The overlay's lettering and the pixel of shade round it lie between these rows
	overlayTop    = frame.Height - overlayMargin - 7
	shadeTop      = overlayTop - 1
	overlayBottom = frame.Height - overlayMargin + 1

	// shadeLevel is how much of a photo stays beside the lettering: enough to see what it is, and little
	// enough that the lettering stands out from a white one
	shadeLevel = 45
)

// overlayColor is a little short of white, so that the photo stays the brightest thing on the panel.
var overlayColor = frame.Color{R: 225, G: 225, B: 225}

func (s *photo) Draw(f *frame.Frame, in *Inputs) {
	if in.Photo == nil {
		f.Clear()
		return
	}
	f.CopyFrom(in.Photo)
	if in.PhotoOverlay == OverlayNone {
		return
	}

	s.lettering.Clear()
	s.drawOverlay(in)
	s.printOver(f)
}

func (s *photo) drawOverlay(in *Inputs) {
	var space shortText
	clockText := appendTime(space[:0], in.Now, in.ClockSynced, in.TwentyFourHour)
	font.Reading.Draw(&s.lettering, overlayMargin, overlayTop, string(clockText), overlayColor)

	if in.PhotoOverlay != OverlayClockWeather || in.Weather == nil {
		return
	}
	temperature := appendTemperature(space[:0], in.Weather.Temperature, in.Fahrenheit)
	temperature = append(temperature, "°"...)
	left := frame.Width - overlayMargin + font.Gap - font.Reading.Width(string(temperature))
	font.Reading.Draw(&s.lettering, left, overlayTop, string(temperature), overlayColor)
	drawGlance(&s.lettering, left-glanceSize-glanceGap, overlayTop, in.Weather)
}

// printOver puts the lettering over the photo, whose pixels beside it are shaded so that it can be read on
// any picture.
func (s *photo) printOver(f *frame.Frame) {
	for y := shadeTop; y < overlayBottom; y++ {
		for x := range frame.Width {
			if color := s.lettering.At(x, y); color != (frame.Color{}) {
				f.Set(x, y, color)
			} else if s.isBesideLettering(x, y) {
				f.Set(x, y, f.At(x, y).Scaled(shadeLevel))
			}
		}
	}
}

func (s *photo) isBesideLettering(x, y int) bool {
	for row := y - 1; row <= y+1; row++ {
		for column := x - 1; column <= x+1; column++ {
			if s.lettering.At(column, row) != (frame.Color{}) {
				return true
			}
		}
	}
	return false
}

// notice is a prepared picture that takes the whole display, such as a QR code, exactly as it was prepared.
type notice struct{}

func (notice) Draw(f *frame.Frame, in *Inputs) {
	if in.Notice == nil {
		f.Clear()
		return
	}
	f.CopyFrom(in.Notice)
}

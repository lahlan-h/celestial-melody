package scene

import (
	"math"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// The sun's path is a half circle that stands on the horizon
	sunPathRadius  = 25.5
	sunPathCentreX = frame.Width / 2
	horizonY       = 34
	sunRadius      = 5.5
	sunMargin      = 4
)

var (
	horizonColor   = frame.Color{R: 70, G: 90, B: 150}
	sunriseColor   = frame.Color{R: 255, G: 140, B: 60}
	sunsetColor    = frame.Color{R: 255, G: 80, B: 90}
	middayColor    = frame.Color{R: 255, G: 220, B: 120}
	pathAheadLevel = uint8(100)
)

// sun is the info card of today's sunrise and sunset: the sun's path over the horizon, with the sun where it
// is now, between the two times.
type sun struct {
	path []pathPixel
}

// pathPixel is one pixel of the sun's path.
type pathPixel struct {
	x, y int
	// passed is how much of the day is over when the sun gets there, from 0 at sunrise to 1 at sunset
	passed float64
	color  frame.Color
}

func newSun() Scene {
	s := &sun{}
	for y := range horizonY {
		for x := range frame.Width {
			fromCentreX, up := float64(x)+0.5-sunPathCentreX, float64(horizonY)-float64(y)-0.5
			// Two pixels wide, as a single dim one is lost on the panel
			coverage := min(1, 1.5-math.Abs(math.Hypot(fromCentreX, up)-sunPathRadius))
			if coverage < 0.2 {
				continue
			}
			passed := 1 - math.Atan2(up, fromCentreX)/math.Pi
			color := sunColor(passed).Scaled(uint8(255 * coverage))
			s.path = append(s.path, pathPixel{x, y, passed, color})
		}
	}
	return s
}

func (s *sun) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	var rise, set time.Time
	if in.Weather != nil {
		rise, set = in.Weather.Sunrise, in.Weather.Sunset
	}
	timesKnown := !rise.IsZero() && !set.IsZero()

	passed := 0.0
	if timesKnown && in.ClockSynced {
		passed = float64(in.Now.Sub(rise)) / float64(set.Sub(rise))
	}
	for _, pixel := range s.path {
		color := pixel.color
		if pixel.passed > passed {
			color = color.Scaled(pathAheadLevel)
		}
		f.Set(pixel.x, pixel.y, color)
	}
	if passed > 0 && passed < 1 {
		drawSunOnPath(f, passed)
	}
	f.FillRect(sunMargin/2, horizonY, frame.Width-sunMargin, 1, horizonColor)

	var space shortText
	text := appendSunTime(space[:0], rise, in)
	font.Reading.Draw(f, sunMargin, 40, "Rise", sunriseColor)
	font.Reading.Draw(f, sunMargin, 51, string(text), textColor)

	text = appendSunTime(space[:0], set, in)
	right := frame.Width - sunMargin + font.Gap
	font.Reading.Draw(f, right-font.Reading.Width("Set"), 40, "Set", sunsetColor)
	font.Reading.Draw(f, right-font.Reading.Width(string(text)), 51, string(text), textColor)
}

func appendSunTime(text []byte, at time.Time, in *Inputs) []byte {
	return appendTime(text, at.In(in.Now.Location()), !at.IsZero(), in.TwentyFourHour)
}

// drawSunOnPath draws the sun, with an unlit edge that keeps it apart from the path. It sinks behind the
// horizon at both ends of the day.
func drawSunOnPath(f *frame.Frame, passed float64) {
	angle := math.Pi * (1 - passed)
	centreX := sunPathCentreX + sunPathRadius*math.Cos(angle)
	centreY := horizonY - sunPathRadius*math.Sin(angle)
	color := sunColor(passed)

	for y := max(0, int(centreY)-8); y < min(horizonY, int(centreY)+9); y++ {
		for x := int(centreX) - 8; x < int(centreX)+9; x++ {
			distance := math.Hypot(float64(x)+0.5-centreX, float64(y)+0.5-centreY)
			if distance < sunRadius+2 {
				lit := min(1, max(0, sunRadius+0.5-distance))
				f.Set(x, y, color.Scaled(uint8(255*lit)))
			}
		}
	}
}

// sunColor returns the sun's colour with that much of the day passed.
func sunColor(passed float64) frame.Color {
	if passed < 0.5 {
		return frame.Mix(sunriseColor, middayColor, uint8(255*2*passed))
	}
	return frame.Mix(middayColor, sunsetColor, uint8(255*(2*passed-1)))
}

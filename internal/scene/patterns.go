package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// The test patterns below are what the hardware acceptance run looks at. Each exposes one fault a real
// picture would hide.

var white = frame.Color{R: 255, G: 255, B: 255}

// flat is one colour everywhere: any flicker or banding is the panel's own.
type flat struct{ color frame.Color }

func (s flat) Draw(f *frame.Frame, _ *Inputs) {
	f.Fill(s.color)
}

// gradient ramps from black across only the lowest quarter of the range, one level a column, because
// the dimmest levels are where a panel's steps and flicker show.
type gradient struct{}

func (gradient) Draw(f *frame.Frame, _ *Inputs) {
	for x := range frame.Width {
		level := uint8(x)
		f.FillRect(x, 0, 1, frame.Height, frame.Color{R: level, G: level, B: level})
	}
}

// checker lights every other pixel, so a pixel that is stuck, shifted or doubled breaks the pattern.
type checker struct{}

func (checker) Draw(f *frame.Frame, _ *Inputs) {
	f.Clear()
	for y := range frame.Height {
		for x := y % 2; x < frame.Width; x += 2 {
			f.Set(x, y, white)
		}
	}
}

// bars shows the eight colours made of full and unlit channels: a swapped or dead channel changes them.
type bars struct{}

var barColors = [...]frame.Color{
	{R: 255, G: 255, B: 255},
	{R: 255, G: 255},
	{G: 255, B: 255},
	{G: 255},
	{R: 255, B: 255},
	{R: 255},
	{B: 255},
	{},
}

func (bars) Draw(f *frame.Frame, _ *Inputs) {
	const barWidth = frame.Width / len(barColors)
	for bar, color := range barColors {
		f.FillRect(bar*barWidth, 0, barWidth, frame.Height, color)
	}
}

// sweep slides a soft-edged bar one column a frame: the eye follows it, so a repeated or dropped frame
// shows as a hitch.
type sweep struct{}

// barLevels is the bar's brightness across its columns
var barLevels = [...]uint8{16, 48, 112, 200, 255, 255, 255, 255, 200, 112, 48, 16}

func (sweep) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	left := int(in.Tick % frame.Width)
	for column, level := range barLevels {
		x := (left + column) % frame.Width
		f.FillRect(x, 0, 1, frame.Height, frame.Color{R: level, G: level, B: level})
	}
}

// scroll moves a line of text one column a frame: small sharp shapes in motion, which is the hardest
// thing the display does.
type scroll struct{}

const scrollText = "celestial melody * The quick brown fox jumps over the lazy dog * 0123456789 * "

// scrollWidth is how far the line moves before it is back where it began.
var scrollWidth = TextWidth(scrollText) + 1

var scrollColor = frame.Color{R: 255, G: 220, B: 160}

func (scroll) Draw(f *frame.Frame, in *Inputs) {
	f.Clear()
	top := (frame.Height - TextHeight) / 2

	// The line is drawn end to end until it passes the right edge, so the wrap has no seam
	for x := -int(in.Tick % uint64(scrollWidth)); x < frame.Width; x += scrollWidth {
		DrawText(f, x, top, scrollText, scrollColor)
	}
}

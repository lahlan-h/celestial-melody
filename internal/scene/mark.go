package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// Mark is the dot in the panel's top right corner that says how the device itself is doing. It is drawn over
// whatever is showing.
type Mark uint8

const (
	MarkNone Mark = iota
	// MarkWifiDetailsWrong blinks red: the Wi-Fi details from setup did not work.
	MarkWifiDetailsWrong
	// MarkUpdating circles blue: an update is installing.
	MarkUpdating
	// MarkUpdated is steady green: the display has restarted into a new version.
	MarkUpdated
	// MarkUpdateFailed is steady red: an update could not be installed.
	MarkUpdateFailed
)

const markSize = 3

var (
	troubleColor  = frame.Color{R: 0xff}
	updatingColor = frame.Color{R: 0x46, G: 0x82, B: 0xff}
	updatedColor  = frame.Color{G: 0xdc, B: 0x5a}
)

// markRim is the dot's eight outer pixels, clockwise from its top left.
var markRim = [...]struct{ x, y int }{{0, 0}, {1, 0}, {2, 0}, {2, 1}, {2, 2}, {1, 2}, {0, 2}, {0, 1}}

// circlingLevels is the light that goes round the dot once a second, from its head to the end of its tail.
var circlingLevels = [...]uint8{255, 115, 38}

// DrawMark draws a mark over the corner of a finished frame. tick counts the frames shown since the mark
// began.
func DrawMark(f *frame.Frame, mark Mark, tick uint64, ticksPerSecond int) {
	const left = frame.Width - markSize
	second := uint64(ticksPerSecond)

	switch mark {
	case MarkNone:
	case MarkWifiDetailsWrong:
		color := troubleColor
		if inSecondHalf := tick%second*2 >= second; inSecondHalf {
			color = frame.Color{}
		}
		f.FillRect(left, 0, markSize, markSize, color)
	case MarkUpdating:
		f.FillRect(left, 0, markSize, markSize, frame.Color{})
		rim := uint64(len(markRim))
		head := tick % second * rim / second
		for behind, level := range circlingLevels {
			pixel := markRim[(head+rim-uint64(behind))%rim]
			f.Set(left+pixel.x, pixel.y, updatingColor.Scaled(level))
		}
	case MarkUpdated:
		f.FillRect(left, 0, markSize, markSize, updatedColor)
	case MarkUpdateFailed:
		f.FillRect(left, 0, markSize, markSize, troubleColor)
	}
}

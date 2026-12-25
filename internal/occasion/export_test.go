package occasion

import "github.com/lahlan-h/celestial-melody/internal/frame"

// DrawGarlands draws the trimmings alone, at 30 frames a second.
func DrawGarlands(f *frame.Frame, occasion Occasion, tick uint64) {
	looks[occasion].drawGarlands(f, tick)
}

// DrawFalling draws what falls alone, at 30 frames a second.
func DrawFalling(f *frame.Frame, occasion Occasion, tick uint64) {
	looks[occasion].falling.draw(f, tick)
}

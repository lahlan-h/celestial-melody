package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// drawForestClock writes the time over the forest, where and how the owner wants it.
func drawForestClock(f *frame.Frame, in *Inputs) {
	// Stands in for the clock until it is built: the time, large, at the foot of the panel
	now := timeNow(in)
	now.drawLarge(f, (frame.Width-now.largeWidth()+1)/2, timeTop, timeColor)
}

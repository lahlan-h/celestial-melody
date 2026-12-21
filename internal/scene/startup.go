package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// StartupSeconds is how long the startup scene moves. After that it holds its last picture.
const StartupSeconds = 2

const (
	wordMark = "celestial"

	// The panel shows this dot by itself, in this corner, before the app has connected, so the
	// startup opens on the same dot and nothing jumps when the app takes over
	bootDotSize = 3
	// The dot dims as it grows, so the full panel is never lit at full blue
	bootDotLevel  = 255
	grownDotLevel = 48
)

var wordMarkColor = frame.Color{R: 255, G: 236, B: 200}

// startup is the first thing the display shows: the boot dot grows from its corner to fill the panel,
// which then fades to the word-mark. It is a stand-in until the logo animation exists.
type startup struct {
	started   bool
	firstTick uint64

	// The two ends of the fade, drawn once so that Draw only blends them
	grown, final frame.Frame
}

func newStartup() Scene {
	s := &startup{}
	s.grown.Fill(frame.Color{B: grownDotLevel})

	inked := font.Width(wordMark) - font.Gap
	font.Draw(&s.final, (frame.Width-inked)/2, (frame.Height-font.Height)/2, wordMark, wordMarkColor)
	return s
}

func (s *startup) Draw(f *frame.Frame, in *Inputs) {
	if !s.started {
		s.started, s.firstTick = true, in.Tick
	}
	elapsed := int(in.Tick - s.firstTick)

	holdTicks := in.TicksPerSecond / 2
	growTicks := in.TicksPerSecond
	fadeTicks := StartupSeconds*in.TicksPerSecond - holdTicks - growTicks

	switch {
	case elapsed < holdTicks:
		drawBootDot(f, bootDotSize, bootDotLevel)

	case elapsed < holdTicks+growTicks:
		grown := elapsed - holdTicks
		size := bootDotSize + (frame.Width-bootDotSize)*grown/growTicks
		level := bootDotLevel - (bootDotLevel-grownDotLevel)*grown/growTicks
		drawBootDot(f, size, uint8(level))

	case elapsed < holdTicks+growTicks+fadeTicks:
		faded := elapsed - holdTicks - growTicks
		f.Blend(&s.grown, &s.final, uint8(255*faded/fadeTicks))

	default:
		f.CopyFrom(&s.final)
	}
}

// drawBootDot draws the dot as a square of the given size in the top right corner.
func drawBootDot(f *frame.Frame, size int, level uint8) {
	f.Clear()
	f.FillRect(frame.Width-size, 0, size, size, frame.Color{B: level})
}

package director

import "github.com/lahlan-h/celestial-melody/internal/frame"

// Transition leads from one picture to another.
type Transition interface {
	// Draw paints one frame of it. The director counts step from 1 to steps, and the frame at steps must be
	// exactly to, because the scene carries on alone from there. from stands still; to is alive. It runs in
	// the render loop, so it must not allocate.
	Draw(dst, from, to *frame.Frame, step, steps int)
}

// sceneTransition leads from one scene to another. Between photos the owner chooses.
const sceneTransition = "crossfade"

// transitions lists the transitions between photos by the name the settings use. A new one is a type and a
// line here. The needle drop and the tip are not among them, because each belongs to a single occasion.
// The first stands in for a name this version does not know.
var transitions = []struct {
	name       string
	seconds    float64
	transition Transition
}{
	{"crossfade", 0.6, crossfade{}},
	{"fade", 1, fadeThroughBlack{}},
	{"cut", 0, cut{}},
}

// transitionNamed returns the transition of that name and how many frames it takes.
func transitionNamed(name string, ticksPerSecond int) (transition Transition, steps int) {
	chosen := transitions[0]
	for _, entry := range transitions {
		if entry.name == name {
			chosen = entry
		}
	}
	return chosen.transition, stepsIn(chosen.seconds, ticksPerSecond)
}

func stepsIn(seconds float64, ticksPerSecond int) int {
	return max(int(seconds*float64(ticksPerSecond)), 1)
}

type crossfade struct{}

func (crossfade) Draw(dst, from, to *frame.Frame, step, steps int) {
	dst.Blend(from, to, uint8(255*step/steps))
}

var black frame.Frame

type fadeThroughBlack struct{}

func (fadeThroughBlack) Draw(dst, from, to *frame.Frame, step, steps int) {
	// Counted in half steps, so that both halves are equally long whether steps is even or odd
	if 2*step <= steps {
		dst.Blend(from, &black, uint8(255*2*step/steps))
		return
	}
	dst.Blend(&black, to, uint8(255*(2*step-steps)/steps))
}

type cut struct{}

func (cut) Draw(dst, _, to *frame.Frame, _, _ int) {
	dst.CopyFrom(to)
}

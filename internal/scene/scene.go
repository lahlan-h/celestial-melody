// Package scene holds the display's modes. A scene draws one kind of picture, a frame at a time; the
// table in this file is the list of every scene there is.
package scene

import (
	"fmt"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// Inputs is everything a scene may know about the moment it draws. Scenes take time from here and
// never from the system clock, so a frame can be reproduced in a test and a stall never becomes a jump.
type Inputs struct {
	// Tick counts the frames shown so far. Animation advances by it and by nothing else.
	Tick uint64
	// TicksPerSecond is how many frames the panel shows a second.
	TicksPerSecond int
	// Now is the wall-clock time, for scenes that show it. It jumps when the clock is first set.
	Now time.Time
	// ClockSynced is false until the device has learnt the time from the network.
	ClockSynced bool
}

// Scene draws one display mode.
type Scene interface {
	// Draw paints the whole frame, which arrives holding whatever was shown last. It is called once
	// for every frame shown and must not allocate.
	Draw(f *frame.Frame, in *Inputs)
}

// scenes lists every scene by the name the settings and the dashboard use. The first eight are the
// test patterns of the hardware acceptance run, and their names are part of that procedure.
var scenes = []struct {
	name string
	make func() Scene
}{
	{"grey", func() Scene { return flat{frame.Color{R: 96, G: 96, B: 96}} }},
	{"white", func() Scene { return flat{frame.Color{R: 255, G: 255, B: 255}} }},
	{"gradient", func() Scene { return gradient{} }},
	{"checker", func() Scene { return checker{} }},
	{"bars", func() Scene { return bars{} }},
	{"sweep", func() Scene { return sweep{} }},
	{"scroll", func() Scene { return scroll{} }},
	{"startup", newStartup},
}

// Names returns every scene's name, in the order the dashboard lists them.
func Names() []string {
	names := make([]string, len(scenes))
	for index, entry := range scenes {
		names[index] = entry.name
	}
	return names
}

// New makes a scene that starts from its beginning.
func New(name string) (Scene, error) {
	for _, entry := range scenes {
		if entry.name == name {
			return entry.make(), nil
		}
	}
	return nil, fmt.Errorf("there is no scene named %q", name)
}

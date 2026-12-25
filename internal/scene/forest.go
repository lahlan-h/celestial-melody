package scene

import (
	"fmt"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// forestBackground is a forest that the clock stands in: a picture that moves, and is the same picture again
// after its loop.
type forestBackground interface {
	// draw paints the whole frame as it is the given number of steps into the loop, from 0 to one short of its
	// length. The picture depends on the step and on nothing else, so that the loop closes and any moment of it
	// can be drawn alone. It must not allocate.
	draw(f *frame.Frame, step int)
}

// forestEntry is a forest as forestBackgrounds lists it.
type forestEntry struct {
	name string
	// loopSteps is how long the loop is. There are stepsPerSecond steps in a second.
	loopSteps int
	// painted makes the forest the first time it is wanted and hands out the same one from then on, which has
	// nothing to begin.
	painted func() forestBackground
}

// forestBackgrounds lists every forest by the name the settings and the dashboard use. The first is the one a
// display shows until its owner chooses.
var forestBackgrounds = listForests()

// listForests returns that list with no forest painted yet.
func listForests() []forestEntry {
	return []forestEntry{
		{"fern-hollow", fernHollowLoopSteps, sync.OnceValue(newFernHollowForest)},
		{"golden-bend", riverbankLoopSteps, sync.OnceValue(newGoldenBend)},
		{"moon-ring", moonRingLoopSteps, sync.OnceValue(newMoonRing)},
		{"giants-at-dawn", giantsAtDawnLoopSteps, sync.OnceValue(newGiantsAtDawnForest)},
		{"hollow-log", hollowLogLoopSteps, sync.OnceValue(newHollowLog)},
		{"fallen-giant", fallenGiantLoopSteps, sync.OnceValue(newFallenGiantForest)},
	}
}

// ForestBackgrounds returns every forest's name, in the order the dashboard lists them.
func ForestBackgrounds() []string {
	names := make([]string, len(forestBackgrounds))
	for index, entry := range forestBackgrounds {
		names[index] = entry.name
	}
	return names
}

// ForestLook is what the owner chooses about the forest clock.
type ForestLook struct {
	// Background is one of ForestBackgrounds. Any other name shows the first of them.
	Background string
	Clock      ForestClock
}

// ForestClock is the time as it stands over the forest.
type ForestClock struct {
	// Shown is false for an owner who wants the forest alone.
	Shown    bool
	Position ClockPosition
	Size     ClockSize
	Color    ClockColor
	// Seconds writes them after the minutes, and Date the day under the time.
	Seconds, Date bool
}

// ClockPosition is where on the panel the forest clock stands. In JSON it is its name.
type ClockPosition uint8

const (
	ClockTopLeft ClockPosition = iota
	ClockTop
	ClockTopRight
	ClockLeft
	ClockMiddle
	ClockRight
	ClockBottomLeft
	ClockBottom
	ClockBottomRight
)

var clockPositionNames = []string{
	ClockTopLeft: "top-left", ClockTop: "top", ClockTopRight: "top-right",
	ClockLeft: "left", ClockMiddle: "middle", ClockRight: "right",
	ClockBottomLeft: "bottom-left", ClockBottom: "bottom", ClockBottomRight: "bottom-right",
}

// ClockSize is how large the forest clock's figures are. In JSON it is its name.
type ClockSize uint8

const (
	ClockSmall ClockSize = iota
	ClockMedium
	ClockLarge
)

var clockSizeNames = []string{ClockSmall: "small", ClockMedium: "medium", ClockLarge: "large"}

// ClockColor is the colour of the forest clock's figures. In JSON it is its name.
type ClockColor uint8

const (
	ClockCream ClockColor = iota
	ClockWhite
	ClockGold
	ClockEmber
	ClockLeaf
	ClockAqua
	ClockRose
	ClockLilac
)

var clockColorNames = []string{
	ClockCream: "cream", ClockWhite: "white", ClockGold: "gold", ClockEmber: "ember",
	ClockLeaf: "leaf", ClockAqua: "aqua", ClockRose: "rose", ClockLilac: "lilac",
}

// ClockPositions, ClockSizes and ClockColors list the names of every choice, in the order they are offered.
func ClockPositions() []string { return clockPositionNames }
func ClockSizes() []string     { return clockSizeNames }
func ClockColors() []string    { return clockColorNames }

func (position ClockPosition) String() string { return nameOf(clockPositionNames, position) }
func (size ClockSize) String() string         { return nameOf(clockSizeNames, size) }
func (color ClockColor) String() string       { return nameOf(clockColorNames, color) }

func (position ClockPosition) MarshalText() ([]byte, error) { return []byte(position.String()), nil }
func (size ClockSize) MarshalText() ([]byte, error)         { return []byte(size.String()), nil }
func (color ClockColor) MarshalText() ([]byte, error)       { return []byte(color.String()), nil }

func (position *ClockPosition) UnmarshalText(text []byte) (err error) {
	*position, err = parseNamed[ClockPosition](clockPositionNames, string(text), "clock position")
	return err
}

func (size *ClockSize) UnmarshalText(text []byte) (err error) {
	*size, err = parseNamed[ClockSize](clockSizeNames, string(text), "clock size")
	return err
}

func (color *ClockColor) UnmarshalText(text []byte) (err error) {
	*color, err = parseNamed[ClockColor](clockColorNames, string(text), "clock colour")
	return err
}

func nameOf[T ~uint8](names []string, value T) string {
	if int(value) < len(names) {
		return names[value]
	}
	return fmt.Sprintf("choice-%d", value)
}

func parseNamed[T ~uint8](names []string, name, kind string) (T, error) {
	for index, known := range names {
		if known == name {
			return T(index), nil
		}
	}
	return 0, fmt.Errorf("there is no %s named %q", kind, name)
}

// forest is the time over a forest that is alive: the background the owner chose, and the clock where and how
// they want it, or no clock at all.
type forest struct {
	// chosen is the name the background was made for, so that another choice is noticed.
	chosen     string
	background forestBackground
	loopSteps  int
	clock      standingClock
}

func newForest() Scene { return &forest{} }

func (s *forest) Draw(f *frame.Frame, in *Inputs) {
	if s.background == nil || in.Forest.Background != s.chosen {
		s.choose(in.Forest.Background)
	}
	s.background.draw(f, int(stepsIn(in.Tick, in)%uint64(s.loopSteps)))
	if in.Forest.Clock.Shown {
		s.clock.draw(f, in)
	}
}

func (s *forest) choose(name string) {
	entry := forestNamed(name)
	s.chosen, s.background, s.loopSteps = name, entry.painted(), entry.loopSteps
}

// forestNamed returns the forest of that name, or the first for a name that this version does not know: settings
// written by another version can hold one, and the display must still show a forest.
func forestNamed(name string) *forestEntry {
	for index := range forestBackgrounds {
		if forestBackgrounds[index].name == name {
			return &forestBackgrounds[index]
		}
	}
	return &forestBackgrounds[0]
}

// PrepareForest paints the forest that is drawn for that name, if it has not been painted yet. That takes longer than
// drawing any frame, so it is done before the render loop is told of the choice. A second call costs nothing.
func PrepareForest(name string) { forestNamed(name).painted() }

// DrawForestBackground draws the forest of that name without a clock, for a picture to choose it by: a third of the
// way into its loop, where more is going on than at its start.
func DrawForestBackground(f *frame.Frame, name string) error {
	for _, entry := range forestBackgrounds {
		if entry.name == name {
			entry.painted().draw(f, entry.loopSteps/3)
			return nil
		}
	}
	return fmt.Errorf("there is no forest named %q", name)
}

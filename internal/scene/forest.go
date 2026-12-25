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

// forestBackgrounds lists every forest by the name the settings and the dashboard use. The first is the one a
// display shows until its owner chooses.
var forestBackgrounds = []struct {
	name string
	// loopSteps is how long the loop is. There are stepsPerSecond steps in a second.
	loopSteps int
	// painted makes the forest the first time it is wanted and hands out the same one from then on, which has
	// nothing to begin.
	painted func() forestBackground
}{
	{"placeholder", placeholderLoopSteps, sync.OnceValue(newPlaceholderForest)},
	{"giants-at-dawn", giantsAtDawnLoopSteps, sync.OnceValue(newGiantsAtDawnForest)},
	{"fern-hollow", fernHollowLoopSteps, sync.OnceValue(newFernHollowForest)},
	{"fallen-giant", fallenGiantLoopSteps, sync.OnceValue(newFallenGiantForest)},
	{"moon-ring", moonRingLoopSteps, sync.OnceValue(newMoonRing)},
	{"hollow-log", hollowLogLoopSteps, sync.OnceValue(newHollowLog)},
	{"moon-pond", moonPondLoopSteps, sync.OnceValue(newMoonPond)},
	{"golden-bend", riverbankLoopSteps, sync.OnceValue(newGoldenBend)},
	{"willow-pool", riverbankLoopSteps, sync.OnceValue(newWillowPool)},
	{"lamplit-falls", riverbankLoopSteps, sync.OnceValue(newLamplitFalls)},
	{"lantern-oak", woodlandLoopSteps, sync.OnceValue(newLanternOak)},
	{"willow-mooring", woodlandLoopSteps, sync.OnceValue(newWillowMooring)},
	{"ropewalk-glade", woodlandLoopSteps, sync.OnceValue(newRopewalkGlade)},
	{"bluebell-path", bluebellPathSteps, sync.OnceValue(newBluebellPath)},
	{"kingfisher-brook", kingfisherBrookSteps, sync.OnceValue(newKingfisherBrook)},
	{"amber-oak", amberOakSteps, sync.OnceValue(newAmberOak)},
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

// choose takes the background of that name, or the first for a name that this version does not know: settings
// written by a newer version can hold one after a rollback, and the display must still show a forest.
func (s *forest) choose(name string) {
	entry := &forestBackgrounds[0]
	for index := range forestBackgrounds {
		if forestBackgrounds[index].name == name {
			entry = &forestBackgrounds[index]
		}
	}
	s.chosen, s.background, s.loopSteps = name, entry.painted(), entry.loopSteps
}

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

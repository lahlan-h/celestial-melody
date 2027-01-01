// Package scene holds the display's modes. A scene draws one kind of picture, a frame at a time; the
// table in this file is the list of every scene there is.
package scene

import (
	"fmt"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// Inputs is everything a scene may know about the moment it draws. Scenes take time from here and
// never from the system clock, so a frame can be reproduced in a test and a stall never becomes a jump.
// Whatever a pointer here leads to is never changed once it has been handed in.
type Inputs struct {
	// Tick counts the frames shown so far. Animation advances by it and by nothing else.
	Tick uint64
	// TicksPerSecond is how many frames the panel shows a second.
	TicksPerSecond int
	// Now is the wall-clock time in the zone the display shows. It jumps when the clock is first set.
	Now time.Time
	// ClockSynced is false until the device has learnt the time from the network.
	ClockSynced bool

	// TwentyFourHour and Fahrenheit are how the owner reads the time and the temperature.
	TwentyFourHour bool
	Fahrenheit     bool

	// Planets is how the owner wants the solar-system clock to look.
	Planets PlanetsLook

	// Forest is how the owner wants the forest clock to look.
	Forest ForestLook

	// Garden is how the owner wants the garden to look, and Books the year of reading that it has grown from, nil
	// before anything is known of it.
	Garden GardenLook
	Books  *Books

	// Weather is nil when there is none worth showing: no place chosen, never fetched, or too old.
	Weather *Weather
	// Southern is whether the place lies south of the equator, where the moon is seen the other way up.
	Southern bool
	// Photo is the picture the photo scene shows, nil when there is none.
	Photo        *frame.Frame
	PhotoOverlay Overlay
	// Track is what is playing, nil when nothing is.
	Track *Track
	// Notice is a picture that takes the whole display: a QR code, the hotspot's password in letters, or a message.
	Notice *frame.Frame
	// HasMark is whether a mark is drawn over the top right corner afterwards, see DrawMark.
	HasMark bool
}

// Weather is the weather as the panel shows it. Temperatures are in Celsius; a scene converts them.
type Weather struct {
	// Ahead is empty for the weather now. For a forecast that somebody is looking through it says how far
	// ahead it is, such as "+2h" or "+1d", and the weather scene writes it in a corner.
	Ahead       string
	Condition   sky.Condition
	IsDay       bool
	Temperature float64
	High, Low   float64
	// Sunrise and Sunset are today's, or zero when they are not known.
	Sunrise, Sunset time.Time
}

// PlanetsLook is what the owner chooses about the solar-system clock.
type PlanetsLook struct {
	// Galaxy shows the Milky Way from above in place of the sun and the planets. Orbits and Trails then have
	// nothing to draw.
	Galaxy bool
	// Orbits draws the ring that each planet runs along, and Trails the arc it has just travelled.
	Orbits, Trails bool
	// Corners is what stands at the top left, the top right, the bottom left and the bottom right.
	Corners [4]Widget
	// CountdownCorner is the corner where the days until Christmas stand in place of its widget, for as long as
	// they are counted: 1 to 4 in the order of Corners, or 0 for none.
	CountdownCorner int
}

// Widget is what the owner may put in a corner of the solar-system clock. In JSON it is its name.
type Widget uint8

const (
	WidgetNone Widget = iota
	WidgetDate
	WidgetTemperature
	WidgetWeather
	WidgetHighLow
	WidgetSunrise
	WidgetSunset
	WidgetMoon
	WidgetBooksRead
	WidgetBooksTarget
	WidgetBooksLeft
)

var widgetNames = [...]string{
	WidgetNone:        "none",
	WidgetDate:        "date",
	WidgetTemperature: "temperature",
	WidgetWeather:     "weather",
	WidgetHighLow:     "high-low",
	WidgetSunrise:     "sunrise",
	WidgetSunset:      "sunset",
	WidgetMoon:        "moon",
	WidgetBooksRead:   "books-read",
	WidgetBooksTarget: "books-target",
	WidgetBooksLeft:   "books-left",
}

// Widgets lists every widget, in the order above.
func Widgets() []Widget {
	all := make([]Widget, len(widgetNames))
	for index := range widgetNames {
		all[index] = Widget(index)
	}
	return all
}

// IsOfBooks is whether the widget says how the year of reading stands.
func (widget Widget) IsOfBooks() bool { return widget >= WidgetBooksRead }

// String returns the name used in the API and in the settings file, such as "high-low".
func (widget Widget) String() string {
	if int(widget) < len(widgetNames) {
		return widgetNames[widget]
	}
	return fmt.Sprintf("widget-%d", widget)
}

// ParseWidget returns the widget of that name.
func ParseWidget(name string) (Widget, error) {
	for index, known := range widgetNames {
		if known == name {
			return Widget(index), nil
		}
	}
	return WidgetNone, fmt.Errorf("there is no widget named %q", name)
}

func (widget Widget) MarshalText() ([]byte, error) { return []byte(widget.String()), nil }

func (widget *Widget) UnmarshalText(text []byte) (err error) {
	*widget, err = ParseWidget(string(text))
	return err
}

// Overlay is what the photo scene draws over a photo.
type Overlay uint8

const (
	OverlayNone Overlay = iota
	OverlayClock
	OverlayClockWeather
)

// CoverSize is the width and height of album art as the now-playing scene is given it: more pixels
// than the panel has, so that it can be turned without losing detail.
const CoverSize = 128

// Cover is album art, as rows of R G B.
type Cover struct {
	Pix [CoverSize * CoverSize * 3]uint8
}

// Track is what is playing.
type Track struct {
	Title, Artist string
	// Playing is false while the music is paused.
	Playing bool
	// Cover is nil until the art has arrived.
	Cover *Cover
}

// Scene draws one display mode.
type Scene interface {
	// Draw paints the whole frame, which arrives holding whatever was shown last. It is called once
	// for every frame shown and must not allocate.
	Draw(f *frame.Frame, in *Inputs)
}

// Finite is a scene that comes to an end, as the pieces for special days do.
type Finite interface {
	Scene
	// Done reports whether the scene has shown everything it has to show.
	Done(in *Inputs) bool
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
	{"planets", newPlanets},
	{"earth", newEarth},
	{"forest", newForest},
	{"garden", newGarden},
	{"photo", func() Scene { return photo{} }},
	{"now-playing", func() Scene { return &nowPlaying{} }},
	{"rest", func() Scene { return rest{} }},
	{"notice", func() Scene { return notice{} }},
}

// Names returns every scene's name, in the order the dashboard lists them.
func Names() []string {
	names := make([]string, len(scenes))
	for index, entry := range scenes {
		names[index] = entry.name
	}
	return names
}

// testPatternCount is how many of the scenes above, from the first, are test patterns.
const testPatternCount = 8

// TestPatterns returns the names of the scenes that exist to judge the panel by.
func TestPatterns() []string {
	return Names()[:testPatternCount]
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

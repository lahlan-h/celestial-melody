package scene

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/orbit"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

var usualLook = PlanetsLook{Orbits: true, Corners: [4]Widget{WidgetDate, WidgetTemperature, WidgetWeather, WidgetMoon}}

func looking(look PlanetsLook, inputs Inputs) Inputs {
	inputs.Planets, inputs.Southern = look, true
	return inputs
}

// everywhere has one widget in every corner.
func everywhere(widget Widget) PlanetsLook {
	return PlanetsLook{Orbits: true, Corners: [4]Widget{widget, widget, widget, widget}}
}

func evening(look PlanetsLook) Inputs {
	return looking(look, Inputs{Now: at(21, 41), ClockSynced: true, Weather: weatherOf(sky.PartlyCloudy, false, 18.4, 27, 14)})
}

// planetsRun is the scene shown for a while, from two seconds before something happens where something does.
type planetsRun struct {
	name   string
	inputs Inputs
	// clockSetAt is the tick at which the time arrives, for a run that begins without it.
	clockSetAt uint64
	// golden are the ticks whose frames are kept under testdata.
	golden []uint64
}

func (r *planetsRun) at(tick uint64) *Inputs {
	inputs := r.inputs
	inputs.Tick, inputs.TicksPerSecond = tick, testTicksPerSecond
	if r.clockSetAt > 0 && tick >= r.clockSetAt {
		inputs.ClockSynced, inputs.Now = true, at(21, 41)
	}
	inputs.Now = inputs.Now.Add(time.Duration(tick) * time.Second / testTicksPerSecond)
	return &inputs
}

// The sun breathes out at tick 0 and is at its largest at 90.
var planetsRuns = func() []planetsRun {
	still := []uint64{90}
	extremeCorners := PlanetsLook{Orbits: true, Corners: [4]Widget{WidgetHighLow, WidgetTemperature, WidgetWeather, WidgetSunset}}
	clearNight := weatherOf(sky.Clear, false, 18.4, 27, 14)
	runs := []planetsRun{
		{name: "evening", inputs: evening(usualLook), golden: []uint64{0, 45, 90}},
		{name: "morning", golden: still, inputs: looking(usualLook, Inputs{Now: at(8, 5), ClockSynced: true,
			Weather: weatherOf(sky.Clear, true, 21.6, 29, 15)})},
		{name: "twenty-four-hour", golden: still, inputs: looking(usualLook, Inputs{Now: at(21, 41), ClockSynced: true,
			TwentyFourHour: true, Weather: clearNight})},
		{name: "no-widgets", golden: still, inputs: evening(PlanetsLook{Orbits: true})},
		{name: "trails-without-orbits", golden: still, inputs: evening(PlanetsLook{Trails: true, Corners: usualLook.Corners})},
		{name: "orbits-and-trails", golden: still, inputs: evening(PlanetsLook{Orbits: true, Trails: true, Corners: usualLook.Corners})},
		{name: "neither-orbits-nor-trails", golden: still, inputs: evening(PlanetsLook{Corners: usualLook.Corners})},
		{name: "no-weather", golden: still, inputs: looking(usualLook, Inputs{Now: at(1, 9), ClockSynced: true})},
		{name: "clock-not-set", golden: []uint64{0, 60}, inputs: looking(usualLook, Inputs{Now: time.Unix(0, 0).In(melbourne),
			Weather: clearNight})},
		{name: "time-arriving", golden: []uint64{59, 60, 85, 100, 135}, clockSetAt: 60,
			inputs: looking(usualLook, Inputs{Now: time.Unix(0, 0).In(melbourne), Weather: clearNight})},
		{name: "minute", golden: []uint64{59, 60, 66, 80, 105}, inputs: looking(usualLook, Inputs{
			Now: at(21, 41).Add(58 * time.Second), ClockSynced: true, Weather: clearNight})},
		{name: "hour", golden: []uint64{59, 60, 70, 100, 125, 145, 165, 270}, inputs: looking(usualLook, Inputs{
			Now: at(21, 59).Add(58 * time.Second), ClockSynced: true, Weather: clearNight})},
		{name: "freezing", golden: still, inputs: looking(extremeCorners, Inputs{Now: at(6, 8), ClockSynced: true,
			Weather: weatherOf(sky.Snow, false, -12.2, -4, -28)})},
		{name: "heat", golden: still, inputs: looking(extremeCorners, Inputs{Now: at(15, 0), ClockSynced: true, Fahrenheit: true,
			Weather: weatherOf(sky.Clear, true, 42.2, 43, 26)})},
	}
	// At the time that takes the most room
	for _, widget := range Widgets()[1:] {
		inputs := evening(everywhere(widget))
		inputs.Now, inputs.Books = at(22, 48), NewBooks(42, 1, 100)
		runs = append(runs, planetsRun{name: "every-corner-" + widget.String(), inputs: inputs, golden: still})
	}
	return runs
}()

func TestThePlanetsDrawTheirGoldenFrames(t *testing.T) {
	for _, run := range planetsRuns {
		s := newPlanets()
		var picture frame.Frame
		tick := uint64(0)
		for _, wanted := range run.golden {
			for ; tick <= wanted; tick++ {
				s.Draw(&picture, run.at(tick))
			}
			name := fmt.Sprintf("planets-%s-%04d", run.name, wanted)
			t.Run(name, func(t *testing.T) { frametest.Golden(t, name, &picture) })
		}
	}
}

// TestPlanetsContactSheets draws nothing unless it is asked to: see TestContactSheets.
func TestPlanetsContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, run := range planetsRuns {
		const shown = 12
		length := uint64(180)
		if run.name == "hour" {
			length = 300
		}
		sheet := frametest.Sheet{Columns: 4, DotPitch: 5}
		s := newPlanets()
		var picture frame.Frame
		for tick := range length {
			s.Draw(&picture, run.at(tick))
			if tick%(length/shown) == length/shown-1 {
				sheet.Add(&picture)
			}
		}
		sheet.Write(t, "planets-"+run.name)
	}
}

func TestDrawingThePlanetsDoesNotAllocate(t *testing.T) {
	for _, run := range planetsRuns {
		t.Run(run.name, func(t *testing.T) {
			var picture frame.Frame
			moments := make([]*Inputs, 400)
			for tick := range moments {
				moments[tick] = run.at(uint64(tick))
			}
			frametest.NoAllocations(t, len(moments), func() func() {
				s, tick := newPlanets(), 0
				return func() {
					s.Draw(&picture, moments[tick])
					tick++
				}
			})
		})
	}
}

func BenchmarkPlanets(b *testing.B) {
	for _, run := range planetsRuns {
		b.Run(run.name, func(b *testing.B) {
			// Over and over through what happens in the run, and not only what comes after it
			moments := make([]*Inputs, 300)
			for tick := range moments {
				moments[tick] = run.at(uint64(tick))
			}
			var picture frame.Frame
			var s Scene
			tick := 0
			for b.Loop() {
				if tick%len(moments) == 0 {
					s = newPlanets()
				}
				s.Draw(&picture, moments[tick%len(moments)])
				tick++
			}
		})
	}
}

func TestOnlyAMinuteThatWasSeenToPassIsMarked(t *testing.T) {
	inputs := looking(usualLook, Inputs{TicksPerSecond: testTicksPerSecond})
	s := newPlanets().(*planets)
	var picture frame.Frame
	step := func(synced bool, now time.Time, want minuteTurn) {
		t.Helper()
		inputs.Tick, inputs.ClockSynced, inputs.Now = inputs.Tick+1, synced, now
		if s.Draw(&picture, &inputs); s.turned != want {
			t.Errorf("at %s the turn is marked %d, want %d", now.Format(time.TimeOnly), s.turned, want)
		}
	}
	step(false, time.Unix(0, 0), turnUnmarked)
	// The clock is set exactly on an hour
	step(true, at(21, 0), turnUnmarked)
	step(true, at(21, 0).Add(59*time.Second), turnUnmarked)
	step(true, at(21, 1), turnOfMinute)
	step(true, at(21, 59), turnUnmarked)
	step(true, at(22, 0), turnOfHour)
	step(true, at(3, 0), turnUnmarked)
	step(false, at(3, 1), turnUnmarked)
	step(true, at(3, 2), turnUnmarked)

	opened := newPlanets().(*planets)
	inputs.Now = at(8, 0)
	if opened.Draw(&picture, &inputs); opened.turned != turnUnmarked {
		t.Error("a screen opened on the hour marks it")
	}
}

// What the owner chooses on the dashboard shows in the next frame, with nothing left of the old choice.
func TestANewLookShowsAtOnce(t *testing.T) {
	looks := []PlanetsLook{usualLook, {}, {Trails: true}, {Orbits: true, Trails: true, Corners: everywhere(WidgetMoon).Corners}, {Orbits: true}, usualLook}
	kept := newPlanets()
	var changed, fresh frame.Frame
	for tick, look := range looks {
		inputs := evening(look)
		inputs.Tick, inputs.TicksPerSecond = uint64(tick), testTicksPerSecond
		kept.Draw(&changed, &inputs)
		newPlanets().Draw(&fresh, &inputs)
		if !changed.Equal(&fresh) {
			t.Errorf("%+v is drawn differently after the look before it", look)
		}
	}
}

func TestThePlanetsLookTheSameAtAnyFrameRate(t *testing.T) {
	for _, run := range planetsRuns {
		usual, twiceAsFast := newPlanets(), newPlanets()
		var picture, doubled frame.Frame
		for tick := range uint64(300) {
			usual.Draw(&picture, run.at(tick))
			for half := range uint64(2) {
				inputs := run.at(tick)
				inputs.Tick, inputs.TicksPerSecond = tick*2+half, testTicksPerSecond*2
				twiceAsFast.Draw(&doubled, inputs)
				if !doubled.Equal(&picture) {
					t.Fatalf("%s: at 60 frames a second step %d is another picture", run.name, tick)
				}
			}
		}
	}
}

func TestThePlanetsAreWhereTheyReallyAre(t *testing.T) {
	s := newPlanets().(*planets)
	inputs := evening(usualLook)
	inputs.TicksPerSecond = testTicksPerSecond
	var picture frame.Frame
	s.Draw(&picture, &inputs)
	for index, angle := range s.standing.angles {
		planet := orbit.Planet(index)
		want := orbit.PositionOf(planet, inputs.Now).Longitude
		if off := math.Abs(math.Remainder(float64(angle)*360/wholeTurn-want, 360)); off > 360.0/wholeTurn/2+1e-9 {
			t.Errorf("planet %d is drawn %.2f degrees from where it is", planet, off)
		}
	}
}

// A device without a network may wind its planets for months.
func TestWindingNeverJumps(t *testing.T) {
	last := windingAngles(windingSteps - 100)
	for step := uint64(windingSteps - 99); step < windingSteps+100; step++ {
		now := windingAngles(step)
		for planet, angle := range now {
			if moved := (angle - last[planet]) & (wholeTurn - 1); moved > 3 {
				t.Fatalf("planet %d moves by %d at step %d", planet, moved, step)
			}
		}
		last = now
	}
}

// When the clock is set just before an hour, the planets are still gliding as its light reaches them.
func TestTheHoursLightFindsThePlanetsWhereTheyAreDrawn(t *testing.T) {
	inputs := looking(PlanetsLook{}, Inputs{TicksPerSecond: testTicksPerSecond})
	s := newPlanets().(*planets)
	var picture frame.Frame
	s.Draw(&picture, &inputs)
	inputs.ClockSynced = true
	for tick := range uint64(60) {
		inputs.Tick, inputs.Now = 1+tick, at(21, 59).Add(59*time.Second+time.Duration(tick)*time.Second/testTicksPerSecond)
		s.Draw(&picture, &inputs)
	}
	if !s.settling || s.turned != turnOfHour {
		t.Fatal("the planets are not gliding while the hour is marked")
	}
	const mercury = int(orbit.Mercury)
	look := planetLooks[mercury]
	shownX, shownY := planetCorner(mercury, s.standing.angles[mercury])
	if got := picture.At(shownX, shownY); got != look.light {
		t.Errorf("Mercury is %v where it glides, want %v", got, look.light)
	}
	if finalX, finalY := planetCorner(mercury, s.angles[mercury]); picture.At(finalX, finalY) == look.light {
		t.Error("a second Mercury already stands where the first is going")
	}
}

func TestThePlanetsAreNeitherTooBrightNorFlashing(t *testing.T) {
	// A brightening is the whole picture going up by a fiftieth of full white, after it last came down by that
	const brightest, swing = 0.4, 0.02
	for _, run := range planetsRuns {
		s := newPlanets()
		var picture frame.Frame
		highest, brightenings, rising, extreme := 0.0, 0, false, 1.0
		for tick := range uint64(300) {
			s.Draw(&picture, run.at(tick))
			sum := 0
			for _, value := range picture.Pix {
				sum += int(value)
			}
			level := float64(sum) / float64(len(picture.Pix)) / 255
			highest = max(highest, level)
			if (level > extreme) == rising {
				extreme = level
			} else if math.Abs(level-extreme) > swing {
				rising, extreme = !rising, level
				if rising {
					brightenings++
				}
			}
		}
		t.Logf("%s: at most %.1f%% of full white, %d brightenings", run.name, highest*100, brightenings)
		if highest > brightest {
			t.Errorf("%s reaches %.0f%% of full white", run.name, highest*100)
		}
		// No more in the whole run than a second may have
		if brightenings > 3 {
			t.Errorf("%s brightens %d times", run.name, brightenings)
		}
	}
}

// The time keeps its distance from the widgets on either side at every minute of the day, whatever they
// say. Sun times are those of Australia, where on a 12-hour clock the hour always has one figure.
func TestTheTimeStandsClearOfTheWidgets(t *testing.T) {
	const wantGap = 3
	// How far the widgets of each lower corner reach in from the edge, on each kind of clock
	reach := map[bool]*[2]int{false: {}, true: {}}
	for _, in := range extremes() {
		for _, widget := range Widgets()[1:] {
			for side, place := range [2]corner{bottomLeft, bottomRight} {
				var picture frame.Frame
				drawWidget(&picture, place, widget, in)
				for y := range frame.Height {
					for along := range frame.Width {
						x := along
						if place.isRight() {
							x = frame.Width - 1 - along
						}
						if picture.At(x, y) != (frame.Color{}) {
							reach[in.TwentyFourHour][side] = max(reach[in.TwentyFourHour][side], along+1)
						}
					}
				}
			}
		}
	}
	for minute := range 24 * 60 {
		for _, twentyFourHour := range []bool{false, true} {
			written, beside := writeTime(minute/60, minute%60, twentyFourHour), reach[twentyFourHour]
			left := (frame.Width - written.largeWidth() + 1) / 2
			if gap := min(left-beside[0], frame.Width-beside[1]-left-written.largeWidth()); gap < wantGap {
				t.Errorf("%s %s has %d dark LEDs beside it, want %d", written.figures.text(), written.half, gap, wantGap)
			}
		}
	}
}

func TestMercuryStandsClearOfTheSun(t *testing.T) {
	var sun frame.Frame
	drawSunDisc(&sun, 0, 0)
	const mercury = int(orbit.Mercury)
	for angle := range wholeTurn {
		left, top := planetCorner(mercury, angle)
		for _, pixel := range planetLooks[mercury].picture.pixels {
			for around := range 9 {
				if sun.At(left+int(pixel.x)+around%3-1, top+int(pixel.y)+around/3-1) != (frame.Color{}) {
					t.Fatalf("Mercury touches the sun at angle %d", angle)
				}
			}
		}
	}
}

// Whatever the planets do in years to come, none of them ever stands on a widget or on the time. The one
// exception is a low of -10 or below, or of 100 and above, in the top right corner.
func TestNoPlanetEverTouchesAWidgetOrTheTime(t *testing.T) {
	var widgets [frame.Height][frame.Width]bool
	for _, in := range extremes() {
		for _, widget := range Widgets()[1:] {
			if low := shownTemperature(in.Weather.Low, in.Fahrenheit); widget == WidgetHighLow && (low <= -10 || low >= 100) {
				continue
			}
			var picture frame.Frame
			for place := topLeft; place <= bottomRight; place++ {
				drawWidget(&picture, place, widget, in)
			}
			for y := range frame.Height {
				for x := range frame.Width {
					widgets[y][x] = widgets[y][x] || picture.At(x, y) != frame.Color{}
				}
			}
		}
	}
	for planet := range planetsShown {
		for angle := range wholeTurn {
			left, top := planetCorner(planet, angle)
			for _, pixel := range planetLooks[planet].picture.pixels {
				x, y := left+int(pixel.x), top+int(pixel.y)
				if x < 0 || x >= frame.Width || y < 0 || y >= timeTop {
					t.Fatalf("planet %d at angle %d reaches (%d,%d)", planet, angle, x, y)
				}
				if widgets[y][x] {
					t.Fatalf("planet %d at angle %d touches a widget at (%d,%d)", planet, angle, x, y)
				}
			}
		}
	}
}

func TestTheTopRightWidgetGivesWayToAMarkAsAWhole(t *testing.T) {
	draw := func(corners [4]Widget, hasMark bool) *frame.Frame {
		inputs := evening(PlanetsLook{Orbits: true, Corners: corners})
		inputs.TicksPerSecond, inputs.HasMark = testTicksPerSecond, hasMark
		picture := &frame.Frame{}
		newPlanets().Draw(picture, &inputs)
		return picture
	}
	for _, widget := range Widgets() {
		corners := [4]Widget{widget, widget, widget, widget}
		without := corners
		without[topRight] = WidgetNone
		if !draw(corners, true).Equal(draw(without, false)) {
			t.Errorf("with a mark the corners with %s are not the other three alone", widget)
		}
	}
}

package scene

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// galaxyLook has the galaxy in place of the planets, and a widget in every corner.
var galaxyLook = PlanetsLook{Galaxy: true, Corners: [4]Widget{WidgetDate, WidgetWeather, WidgetHighLow, WidgetMoon}}

// galaxyWatchTicks is how long the galaxy is watched for: four minutes, which begin at twenty seconds to 9:59, so
// that the minute turns four times in them and the hour once, eighty seconds in. Nine stars explode meanwhile.
const galaxyWatchTicks = 4 * 60 * testTicksPerSecond

var galaxyWatchBegins = time.Date(2026, time.December, 22, 9, 58, 40, 0, melbourne)

// galaxyWatchAt is what the page is given at a tick of the watch: a clock that has been set, and the weather.
func galaxyWatchAt(tick uint64) *Inputs {
	return &Inputs{
		Tick: tick, TicksPerSecond: testTicksPerSecond, ClockSynced: true, Southern: true,
		Now:     galaxyWatchBegins.Add(time.Duration(tick) * time.Second / testTicksPerSecond),
		Weather: weatherOf(sky.PartlyCloudy, true, 21.4, 28, 14),
		Planets: galaxyLook,
	}
}

// galaxyWatches are the watch as it is, and with what the owner or the day can change about the page.
var galaxyWatches = []struct {
	name   string
	change func(in *Inputs)
	// golden are the ticks whose frames are kept under testdata.
	golden []uint64
}{
	// A star is at the height of its explosion at tick 3890 and sinks through rose after it. The core is at its
	// largest sixty steps after the hour, and the time golden a little later.
	{"watch", func(*Inputs) {}, []uint64{90, 2460, 2495, 3890, 3970}},
	{"clock-not-set", func(in *Inputs) { in.ClockSynced, in.Now = false, time.Unix(0, 0).In(melbourne) }, []uint64{90}},
	{"no-widgets", func(in *Inputs) { in.Planets.Corners = [4]Widget{} }, []uint64{90}},
	{"mark", func(in *Inputs) { in.HasMark = true }, []uint64{90}},
	{"books", func(in *Inputs) {
		in.Planets.Corners = [4]Widget{WidgetBooksRead, WidgetBooksTarget, WidgetBooksLeft, WidgetMoon}
		in.Books = NewBooks(31, 1, 52)
	}, []uint64{90}},
	{"countdown", func(in *Inputs) { in.Now, in.Planets.CountdownCorner = in.Now.AddDate(0, 0, -12), 3 }, []uint64{90}},
	{"twenty-four-hour", func(in *Inputs) { in.TwentyFourHour, in.Now = true, in.Now.Add(12*time.Hour) }, []uint64{90}},
}

// watchGalaxy draws the whole watch from its beginning and shows every frame.
func watchGalaxy(change func(in *Inputs), seen func(tick uint64, in *Inputs, picture *frame.Frame)) {
	page := newPlanets()
	var picture frame.Frame
	for tick := range uint64(galaxyWatchTicks) {
		inputs := galaxyWatchAt(tick)
		change(inputs)
		page.Draw(&picture, inputs)
		seen(tick, inputs, &picture)
	}
}

func TestTheGalaxyDrawsItsGoldenFrames(t *testing.T) {
	for _, watch := range galaxyWatches {
		watchGalaxy(watch.change, func(tick uint64, _ *Inputs, picture *frame.Frame) {
			for _, wanted := range watch.golden {
				if tick == wanted {
					name := fmt.Sprintf("galaxy-%s-%04d", watch.name, wanted)
					t.Run(name, func(t *testing.T) { frametest.Golden(t, name, picture) })
				}
			}
		})
	}
}

// TestGalaxyContactSheets draws nothing unless it is asked to: see TestContactSheets.
func TestGalaxyContactSheets(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, watch := range galaxyWatches {
		sheet := frametest.Sheet{Columns: 4, DotPitch: 5}
		watchGalaxy(watch.change, func(tick uint64, _ *Inputs, picture *frame.Frame) {
			if tick%(galaxyWatchTicks/12) == 0 {
				sheet.Add(picture)
			}
			for _, wanted := range watch.golden {
				if tick == wanted {
					sheet.Add(picture)
				}
			}
		})
		sheet.Write(t, "galaxy-"+watch.name)
	}
}

func TestDrawingTheGalaxyDoesNotAllocate(t *testing.T) {
	PrepareGalaxy()
	var picture frame.Frame
	moments := make([]*Inputs, galaxyWatchTicks)
	for tick := range moments {
		moments[tick] = galaxyWatchAt(uint64(tick))
	}
	frametest.NoAllocations(t, len(moments), func() func() {
		page, tick := newPlanets(), 0
		return func() {
			page.Draw(&picture, moments[tick])
			tick++
		}
	})
}

// The corners and the time are those of the planets, LED for LED, whatever the galaxy does underneath, and no
// light right beside them is brighter than the shade lets through.
func TestTheGalaxyLeavesWhatIsWrittenAsItIsOverThePlanets(t *testing.T) {
	for _, watch := range galaxyWatches {
		t.Run(watch.name, func(t *testing.T) {
			changed, brightestBeside := 0, 0
			watchGalaxy(watch.change, func(tick uint64, in *Inputs, picture *frame.Frame) {
				over := *in
				over.Planets.Galaxy = false
				var written, planets frame.Frame
				drawCornersAndTime(&written, &over, 0)
				// A fresh page, which marks no minute: only the sun and the orbits are in it besides the writing
				newPlanets().Draw(&planets, &over)
				isGilded := in.Now.Minute() == 0 && in.Now.Second() < 10
				for y := range frame.Height {
					for x := range frame.Width {
						if written.At(x, y) == (frame.Color{}) {
							continue
						}
						if !isGilded && (picture.At(x, y) != written.At(x, y) || planets.At(x, y) != written.At(x, y)) {
							changed++
						}
						for _, beside := range [...][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
							if written.At(beside[0], beside[1]) == (frame.Color{}) {
								lit := picture.At(beside[0], beside[1])
								brightestBeside = max(brightestBeside, int(max(lit.R, lit.G, lit.B)))
							}
						}
					}
				}
			})
			t.Logf("the brightest LED right beside any writing is at level %d", brightestBeside)
			if changed > 0 {
				t.Errorf("%d LEDs of the widgets and the time, counted over the watch, are not as the planets have them", changed)
			}
			if brightestBeside >= galaxyShadeCeiling {
				t.Errorf("an LED right beside the writing is at level %d, want under %d", brightestBeside, galaxyShadeCeiling)
			}
		})
	}
}

// The shade is worked out anew only where the writing has changed. It is to be what looking from every LED for
// the nearest of the writing finds, however the writing came to be what it is.
func TestTheShadeIsAsDeepAsTheNearestWritingMakesIt(t *testing.T) {
	var writing galaxyWriting
	var picture frame.Frame
	for _, watch := range galaxyWatches {
		// A minute and then the hour turn, which change the time and how wide it is
		for _, tick := range []uint64{90, 600, 2400} {
			inputs := galaxyWatchAt(tick)
			watch.change(inputs)
			writing.draw(&picture, inputs, 0)

			shaded := map[uint16]uint16{}
			for _, led := range writing.shaded[:writing.shadedCount] {
				shaded[led.at] = led.depth
			}
			for y := range frame.Height {
				for x := range frame.Width {
					nearest := math.Inf(1)
					for writtenY := range frame.Height {
						for writtenX := range frame.Width {
							if writing.written.At(writtenX, writtenY) != (frame.Color{}) {
								nearest = min(nearest, math.Hypot(float64(writtenX-x), float64(writtenY-y)))
							}
						}
					}
					share := (galaxyShadeReach - nearest) / (galaxyShadeReach - galaxyShadeRim)
					want := uint16(ease(float32(share)) * (galaxyShadeDepths - 1))
					if got := uint16(writing.depths[y][x]); got != want {
						t.Fatalf("%s at tick %d: the shade at %d,%d is %d deep, want %d", watch.name, tick, x, y, got, want)
					}
					// Only where the galaxy reaches is there anything to shade
					if math.Hypot(float64(x)-galaxyCentreX, float64(y)-galaxyCentreY) > galaxyRadius {
						want = 0
					}
					if got := shaded[uint16(ledAt(x, y))]; got != want {
						t.Fatalf("%s at tick %d: the LED at %d,%d is shaded %d deep, want %d", watch.name, tick, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestTheGalaxyIsNeitherTooBrightNorFlashing(t *testing.T) {
	// A brightening is the whole picture going up by a fiftieth of full white, after it last came down by that
	const brightest, swing = 0.4, 0.02
	sum, highest, rising, extreme := 0.0, 0.0, false, 1.0
	var brightenedAt []uint64
	watchGalaxy(func(*Inputs) {}, func(tick uint64, _ *Inputs, picture *frame.Frame) {
		level := meanLevel(picture) / 255
		sum, highest = sum+level, max(highest, level)
		if (level > extreme) == rising {
			extreme = level
		} else if math.Abs(level-extreme) > swing {
			rising, extreme = !rising, level
			if rising {
				brightenedAt = append(brightenedAt, tick)
			}
		}
	})
	average := sum / galaxyWatchTicks * 255
	t.Logf("mean level %.1f over the watch, %.1f at its brightest, %d brightenings of the whole picture", average,
		highest*255, len(brightenedAt))
	// As cool as a forest, which is drawn all day as this is
	if average > brightestForestLevel {
		t.Errorf("mean level %.1f over the watch, want at most %d", average, brightestForestLevel)
	}
	if highest > brightest {
		t.Errorf("it reaches %.0f%% of full white", highest*100)
	}
	// No more in the whole watch than a second may have
	if len(brightenedAt) > 3 {
		t.Errorf("the whole picture brightens %d times", len(brightenedAt))
	}
}

// Between the corners and above the time nothing changes but the galaxy turning, a star exploding and the core
// swelling, and none of them may show as a flicker.
func TestTheGalaxyTurnsAndItsStarsExplodeWithoutAJump(t *testing.T) {
	const top, bottom, steepest = WidgetHeight + galaxyShadeReach, timeTop - galaxyShadeReach - WidgetHeight, 32
	var before frame.Frame
	greatest, longestStill, stillNow := 0, 0, 0
	watchGalaxy(func(*Inputs) {}, func(tick uint64, _ *Inputs, picture *frame.Frame) {
		if tick > 0 {
			if changeBetween(&before, picture) == 0 {
				stillNow++
				longestStill = max(longestStill, stillNow)
			} else {
				stillNow = 0
			}
			for index := ledAt(0, top); index < ledAt(0, bottom); index++ {
				greatest = max(greatest, int(picture.Pix[index])-int(before.Pix[index]),
					int(before.Pix[index])-int(picture.Pix[index]))
			}
		}
		before = *picture
	})
	t.Logf("no colour of an LED changes by more than %d from one frame to the next; at most %d frames in a row "+
		"change nothing", greatest, longestStill)
	if greatest > steepest {
		t.Errorf("a colour of an LED changes by %d in one frame, want at most %d", greatest, steepest)
	}
	if longestStill > 0 {
		t.Errorf("%d frames in a row change nothing", longestStill)
	}
}

// A display runs for years, and the galaxy is to turn as well at the end of them as on the first day: on past
// the ticks where a counter of 31 or of 32 bits would begin again.
func TestTheGalaxyStillTurnsAfterYears(t *testing.T) {
	const tenYears, steepest = 10 * 366 * 24 * 60 * 60 * testTicksPerSecond, 32
	for _, begins := range []uint64{1<<31 - 60, 1<<32 - 60, tenYears} {
		page := newPlanets()
		var before, picture frame.Frame
		for tick := range uint64(120) {
			inputs := galaxyWatchAt(tick)
			inputs.Tick, inputs.Planets.Corners = begins+tick, [4]Widget{}
			page.Draw(&picture, inputs)
			if tick > 0 {
				if picture.IsBlack() || picture.Equal(&before) {
					t.Fatalf("at tick %d the galaxy is dark or stands still", inputs.Tick)
				}
				for index := range ledAt(0, timeTop-galaxyShadeReach) {
					if change := int(picture.Pix[index]) - int(before.Pix[index]); change > steepest || -change > steepest {
						t.Fatalf("at tick %d a colour of an LED changes by %d in one frame", inputs.Tick, change)
					}
				}
			}
			before = picture
		}
	}
}

// The owner's choice between the planets and the galaxy shows in the next frame, either way, as if the other had
// never been shown.
func TestAChoiceBetweenThePlanetsAndTheGalaxyShowsAtOnce(t *testing.T) {
	changing, planetsOnly, galaxyOnly := newPlanets(), newPlanets(), newPlanets()
	var picture, wanted frame.Frame
	for tick := range uint64(240) {
		inputs, alone := galaxyWatchAt(tick), galaxyWatchAt(tick)
		inputs.Planets.Galaxy = tick/60%2 == 1
		changing.Draw(&picture, inputs)

		alone.Planets.Galaxy = false
		planetsOnly.Draw(&wanted, alone)
		if inputs.Planets.Galaxy {
			galaxyOnly.Draw(&wanted, galaxyWatchAt(tick))
		}
		if !picture.Equal(&wanted) {
			t.Fatalf("at tick %d, with the galaxy chosen: %t, the page is not what was chosen", tick, inputs.Planets.Galaxy)
		}
	}
}

// BenchmarkGalaxy is what a frame of the galaxy costs with a widget in every corner, beside the dearest screen
// there is, which it may not cost more than:
//
//	dev/go test -run '^$' -bench Galaxy ./internal/scene/
func BenchmarkGalaxy(b *testing.B) {
	b.Run("the-weather-to-compare", func(b *testing.B) {
		scene, inputs := newEarth(), heavyRainByDay.at(0)
		var picture frame.Frame
		for b.Loop() {
			inputs.Tick++
			scene.Draw(&picture, inputs)
		}
	})
	b.Run("galaxy", func(b *testing.B) {
		PrepareGalaxy()
		page, inputs := newPlanets(), galaxyWatchAt(0)
		var picture frame.Frame
		b.ReportAllocs()
		for b.Loop() {
			inputs.Tick++
			page.Draw(&picture, inputs)
		}
	})
}

package scene

import (
	"math"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// milkyWayPage is a design of the galaxy on the solar-system page.
type milkyWayPage struct {
	name string
	make func() Scene
	// moments are ticks of the run below that are worth looking at, and what happens then: a star at the height
	// of its flash, the turn of the hour.
	moments []milkyWayMoment
	// clipBegins is the tick at which the twenty seconds begin that are kept at their own speed for the page that
	// plays the designs. They are to hold whatever the design is best judged by.
	clipBegins uint64
}

// milkyWayMoment is a tick of the run that is worth looking at.
type milkyWayMoment struct {
	what string
	tick uint64
}

const (
	// milkyWayRunTicks is how long every design is watched for: four minutes, which begin at twenty seconds to
	// 9:59, so that the minute turns four times in them and the hour once, eighty seconds in.
	milkyWayRunTicks = 4 * 60 * testTicksPerSecond
	// milkyWayPageClipTicks is twenty seconds.
	milkyWayPageClipTicks = 20 * testTicksPerSecond
)

var milkyWayRunBegins = time.Date(2026, time.December, 22, 9, 58, 40, 0, melbourne)

// milkyWayRunAt is what a design is given at a tick of the run: a clock that has been set, the weather, and a
// widget in every corner.
func milkyWayRunAt(tick uint64) *Inputs {
	return &Inputs{
		Tick: tick, TicksPerSecond: testTicksPerSecond, ClockSynced: true,
		Now:     milkyWayRunBegins.Add(time.Duration(tick) * time.Second / testTicksPerSecond),
		Weather: weatherOf(sky.PartlyCloudy, true, 21.4, 28, 14),
		Planets: PlanetsLook{Orbits: true, Trails: true,
			Corners: [4]Widget{WidgetDate, WidgetWeather, WidgetHighLow, WidgetMoon}},
	}
}

// watchMilkyWayPage draws the whole run of a design from its beginning and shows every frame.
func watchMilkyWayPage(page *milkyWayPage, seen func(tick uint64, picture *frame.Frame)) {
	scene := page.make()
	var picture frame.Frame
	for tick := range uint64(milkyWayRunTicks) {
		scene.Draw(&picture, milkyWayRunAt(tick))
		seen(tick, &picture)
	}
}

func TestEveryMilkyWayPageHasAName(t *testing.T) {
	seen := map[string]bool{}
	for _, page := range milkyWayPages {
		if page.name == "" || seen[page.name] {
			t.Errorf("the page %q has no name of its own", page.name)
		}
		seen[page.name] = true
		if page.clipBegins+milkyWayPageClipTicks > milkyWayRunTicks {
			t.Errorf("%s: its twenty seconds begin at tick %d, after the run has %d left", page.name, page.clipBegins,
				milkyWayPageClipTicks)
		}
		for _, moment := range page.moments {
			if moment.tick >= milkyWayRunTicks {
				t.Errorf("%s: %q is at tick %d, after the run", page.name, moment.what, moment.tick)
			}
		}
	}
}

// The corners and the time are the solar-system page's own: wherever that page writes them, this one shows them
// untouched, whatever the galaxy does underneath.
func TestAMilkyWayPageWritesWhatTheSolarSystemPageWrites(t *testing.T) {
	for _, page := range milkyWayPages {
		t.Run(page.name, func(t *testing.T) {
			covered, brightestBeside := 0, 0
			watchMilkyWayPage(&page, func(tick uint64, picture *frame.Frame) {
				in := milkyWayRunAt(tick)
				// The time may turn gold for a while after the hour, as it does over the planets
				if in.Now.Minute() == 0 && in.Now.Second() < 10 {
					return
				}
				var written frame.Frame
				for index, widget := range in.Planets.Corners {
					drawWidget(&written, corner(index), widget, in)
				}
				now := timeNow(in)
				now.drawLarge(&written, (frame.Width-now.largeWidth()+1)/2, timeTop, timeColor)
				for y := range frame.Height {
					for x := range frame.Width {
						if written.At(x, y) == (frame.Color{}) {
							continue
						}
						if picture.At(x, y) != written.At(x, y) {
							covered++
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
			t.Logf("the brightest LED right beside any lettering is at level %d", brightestBeside)
			if covered > 0 {
				t.Errorf("%d LEDs of the widgets and the time, counted over the run, are not as they were written", covered)
			}
		})
	}
}

func TestAMilkyWayPageIsNeitherTooBrightNorFlashing(t *testing.T) {
	// A brightening is the whole picture going up by a fiftieth of full white, after it last came down by that
	const brightest, swing = 0.4, 0.02
	for _, page := range milkyWayPages {
		t.Run(page.name, func(t *testing.T) {
			sum, highest, rising, extreme := 0.0, 0.0, false, 1.0
			var brightenedAt []uint64
			watchMilkyWayPage(&page, func(tick uint64, picture *frame.Frame) {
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
			average := sum / milkyWayRunTicks * 255
			t.Logf("mean level %.1f over the run, %.1f at its brightest, %d brightenings of the whole picture",
				average, highest*255, len(brightenedAt))
			if average > brightestForestLevel {
				t.Errorf("mean level %.1f over the run, want at most %d", average, brightestForestLevel)
			}
			if highest > brightest {
				t.Errorf("it reaches %.0f%% of full white", highest*100)
			}
			for index := 3; index < len(brightenedAt); index++ {
				if brightenedAt[index]-brightenedAt[index-3] < testTicksPerSecond {
					t.Fatalf("the whole picture brightens four times within a second, at tick %d", brightenedAt[index])
				}
			}
		})
	}
}

func TestAMilkyWayPageMovesWithoutHaltingOrJumping(t *testing.T) {
	for _, page := range milkyWayPages {
		t.Run(page.name, func(t *testing.T) {
			var before frame.Frame
			greatest, greatestAt, sum, longestStill, stillNow, greatestOfOneLevel := 0, uint64(0), 0, 0, 0, 0
			watchMilkyWayPage(&page, func(tick uint64, picture *frame.Frame) {
				if tick > 0 {
					change := changeBetween(&before, picture)
					if change > greatest {
						greatest, greatestAt = change, tick
					}
					sum += change
					if change == 0 {
						stillNow++
						longestStill = max(longestStill, stillNow)
					} else {
						stillNow = 0
					}
					for index, level := range picture.Pix {
						greatestOfOneLevel = max(greatestOfOneLevel, int(level)-int(before.Pix[index]),
							int(before.Pix[index])-int(level))
					}
				}
				before = *picture
			})
			t.Logf("change between two frames: usually %d, at most %d (at tick %d); at most %d frames in a row "+
				"change nothing; no colour of an LED changes by more than %d", sum/(milkyWayRunTicks-1), greatest,
				greatestAt, longestStill, greatestOfOneLevel)
			if greatest == 0 {
				t.Fatal("nothing ever moves")
			}
		})
	}
}

// A display runs for years, and the galaxy is to turn as well at the end of them as on the first day.
func TestAMilkyWayPageStillMovesAfterYears(t *testing.T) {
	const tenYears = 10 * 366 * 24 * 60 * 60 * testTicksPerSecond
	for _, page := range milkyWayPages {
		for _, begins := range []uint64{1<<31 - 60, 1<<32 - 60, tenYears} {
			scene := page.make()
			var first, picture frame.Frame
			moved := false
			for tick := begins; tick < begins+120; tick++ {
				inputs := milkyWayRunAt(tick - begins)
				inputs.Tick = tick
				scene.Draw(&picture, inputs)
				if tick == begins {
					first = picture
				}
				moved = moved || !picture.Equal(&first)
			}
			if picture.IsBlack() || !moved {
				t.Errorf("%s: from tick %d on the page is dark or does not move", page.name, begins)
			}
		}
	}
}

func TestDrawingAMilkyWayPageDoesNotAllocate(t *testing.T) {
	for _, page := range milkyWayPages {
		t.Run(page.name, func(t *testing.T) {
			// Painted before anything is counted, as the display paints before its render loop is told
			page.make()
			var picture frame.Frame
			inputs := make([]*Inputs, milkyWayRunTicks)
			for tick := range inputs {
				inputs[tick] = milkyWayRunAt(uint64(tick))
			}
			frametest.NoAllocations(t, milkyWayRunTicks, func() func() {
				scene, tick := page.make(), 0
				return func() {
					scene.Draw(&picture, inputs[tick])
					tick++
				}
			})
		})
	}
}

// BenchmarkMilkyWayPage is what a frame of each design costs with a widget in every corner, beside the dearest
// screen there is, which none of them may cost more than:
//
//	dev/go test -run '^$' -bench MilkyWayPage ./internal/scene/
func BenchmarkMilkyWayPage(b *testing.B) {
	b.Run("the-weather-to-compare", func(b *testing.B) {
		scene, inputs := newEarth(), heavyRainByDay.at(0)
		var picture frame.Frame
		for b.Loop() {
			inputs.Tick++
			scene.Draw(&picture, inputs)
		}
	})
	b.Run("the-planets-to-compare", func(b *testing.B) {
		scene, inputs := newPlanets(), milkyWayRunAt(0)
		var picture frame.Frame
		for b.Loop() {
			inputs.Tick++
			scene.Draw(&picture, inputs)
		}
	})
	for _, page := range milkyWayPages {
		b.Run(page.name, func(b *testing.B) {
			scene, inputs := page.make(), milkyWayRunAt(0)
			var picture frame.Frame
			b.ReportAllocs()
			for b.Loop() {
				inputs.Tick++
				scene.Draw(&picture, inputs)
			}
		})
	}
}

// TestMilkyWayPageLooks draws nothing unless it is asked to. For every design it writes a contact sheet,
// galaxy-<name>.png: twelve moments spread evenly over the run, then the moments the design names, then the page
// before its clock is set and without the weather. For the page that plays the designs it also writes
// galaxy-<name>-clip.frames.gz, the design's own twenty seconds at their own speed, and
// galaxy-<name>-lapse.frames.gz, the whole run quickened.
//
//	dev/go test ./internal/scene/ -run TestMilkyWayPageLooks -look /src/build/look
func TestMilkyWayPageLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)

	const lapseEvery = milkyWayRunTicks / 600
	for _, page := range milkyWayPages {
		sheet := frametest.Sheet{Columns: 4, DotPitch: 6}
		named := make([]frame.Frame, len(page.moments))
		var clip, lapse []frame.Frame
		watchMilkyWayPage(&page, func(tick uint64, picture *frame.Frame) {
			if tick%(milkyWayRunTicks/12) == 0 {
				sheet.Add(picture)
			}
			for index, moment := range page.moments {
				if moment.tick == tick {
					named[index] = *picture
				}
			}
			if tick >= page.clipBegins && tick < page.clipBegins+milkyWayPageClipTicks {
				clip = append(clip, *picture)
			}
			if tick%lapseEvery == 0 {
				lapse = append(lapse, *picture)
			}
		})
		for index := range named {
			sheet.Add(&named[index])
		}

		var picture frame.Frame
		for _, change := range []func(in *Inputs){
			func(in *Inputs) { in.ClockSynced, in.Now = false, time.Unix(0, 0).In(melbourne) },
			func(in *Inputs) { in.Weather = nil },
		} {
			scene := page.make()
			for tick := range uint64(10 * testTicksPerSecond) {
				inputs := milkyWayRunAt(tick)
				change(inputs)
				scene.Draw(&picture, inputs)
			}
			sheet.Add(&picture)
		}
		sheet.Write(t, "galaxy-"+page.name)

		writePackedFrames(t, "galaxy-"+page.name+"-clip", len(clip), func(nth int) *frame.Frame { return &clip[nth] })
		writePackedFrames(t, "galaxy-"+page.name+"-lapse", len(lapse), func(nth int) *frame.Frame { return &lapse[nth] })
	}
}

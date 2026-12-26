package scene

import (
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// passingLight is a visitor for the tests of how visitors are let in and drawn: a bar of light as tall as the
// sky, which crosses from the left.
var passingLight = visitor{name: "passing-light", lasts: 3 * stepsPerSecond, weight: 1,
	draw: func(f *frame.Frame, since int, way uint32, sky skyBand) {
		f.FillRect(since*frame.Width/(3*stepsPerSecond), sky.top, 3, sky.bottom-sky.top+1, frame.Color{R: 255, G: 255, B: 255})
	}}

// visitedPages are the pages that visitors come to, each at a moment when it has the most to say.
var visitedPages = []struct {
	scene  string
	page   uint32
	sky    skyBand
	moment fixture
}{
	{"planets", planetsPage, planetsSky, fixture{"planets", Inputs{Now: at(9, 41), ClockSynced: true,
		Weather: weatherOf(sky.PartlyCloudy, true, 21.4, 28, 14),
		Planets: PlanetsLook{Orbits: true, Trails: true,
			Corners: [4]Widget{WidgetDate, WidgetWeather, WidgetHighLow, WidgetSunrise}}}}},
	{"earth", earthPage, earthSky, fixture{"earth", Inputs{Now: at(9, 41), ClockSynced: true,
		Weather: &Weather{Ahead: "+47H", Condition: sky.HeavyRain, IsDay: true, Temperature: -12.3}}}},
}

// visitsOf returns the visits of a scene that has them.
func visitsOf(t testing.TB, scene Scene) *visits {
	t.Helper()
	switch page := scene.(type) {
	case *planets:
		return page.visits
	case *earth:
		return page.visits
	}
	t.Fatalf("%T is not visited", scene)
	return nil
}

// drawVisit returns a page as it is the given number of ticks after a visitor came to it, and as it would be
// without the visitor.
func drawVisit(t testing.TB, page string, moment fixture, visitor *visitor, since uint64, way uint32) (visited, plain *frame.Frame) {
	t.Helper()
	visited, plain = &frame.Frame{}, &frame.Frame{}
	for _, picture := range []*frame.Frame{visited, plain} {
		scene, err := New(page)
		if err != nil {
			t.Fatal(err)
		}
		scene.Draw(picture, moment.at(0))
		if picture == visited {
			visitsOf(t, scene).begin(visitor, 0, way)
		}
		scene.Draw(picture, moment.at(since))
	}
	return visited, plain
}

// visitorsTo is the visitors that come to a page.
func visitorsTo(page uint32) (coming []*visitor) {
	for index := range visitors {
		if visitors[index].comesTo(page) {
			coming = append(coming, &visitors[index])
		}
	}
	return coming
}

// everyVisitorTo is the visitors that come to a page, and the one of the tests.
func everyVisitorTo(page uint32) []*visitor {
	return append([]*visitor{&passingLight}, visitorsTo(page)...)
}

func TestEveryVisitorHasANameAndComesAndGoes(t *testing.T) {
	seen := map[string]bool{}
	for _, visitor := range everyVisitorTo(earthPage) {
		if visitor.name == "" || seen[visitor.name] {
			t.Errorf("the visitor %q has no name of its own", visitor.name)
		}
		seen[visitor.name] = true
		if visitor.weight < 1 {
			t.Errorf("%s: a weight of %d, so it never comes", visitor.name, visitor.weight)
		}
		if visitor.lasts < 2*stepsPerSecond || visitor.lasts > 40*stepsPerSecond {
			t.Errorf("%s: it lasts %d steps, want two to forty seconds", visitor.name, visitor.lasts)
		}
	}
}

func TestAVisitorCoversNothingThatAPageShows(t *testing.T) {
	for _, page := range visitedPages {
		for _, visitor := range everyVisitorTo(page.page) {
			t.Run(page.scene+"-"+visitor.name, func(t *testing.T) {
				// The backdrop is what a scene of its own has just drawn of it, at the same moment
				shown, unvisited := 0, mustMake(t, page.scene)
				visits := visitsOf(t, unvisited)
				var unseen frame.Frame
				isOffStage := func(x, y int) bool {
					return y < visits.sky.top || y > visits.sky.bottom || x < visitMargin || x >= frame.Width-visitMargin
				}
				for _, way := range []uint32{0, 1, 77, 4242} {
					for since := 0; since < visitor.lasts; since++ {
						visited, plain := drawVisit(t, page.scene, page.moment, visitor, uint64(since), way)
						unvisited.Draw(&unseen, page.moment.at(uint64(since)))
						for y := range frame.Height {
							for x := range frame.Width {
								with, without := visited.At(x, y), plain.At(x, y)
								if with == without {
									continue
								}
								shown++
								if without != (frame.Color{}) && without != visits.backdrop.At(x, y) {
									t.Fatalf("step %d: it changes (%d,%d), where the page shows something", since, x, y)
								}
								if isOffStage(x, y) {
									t.Fatalf("step %d: it lights (%d,%d), beside what the page writes or at its edge", since, x, y)
								}
							}
						}
					}
				}
				if shown == 0 {
					t.Error("it is never seen")
				}
			})
		}
	}
}

// A star or the trail of a planet only sets the scene: one that showed through a visitor would be a stray dot on
// it, or cut it in two.
func TestAVisitorPassesInFrontOfTheStarsAndTheTrails(t *testing.T) {
	for _, page := range visitedPages {
		unvisited := mustMake(t, page.scene)
		backdrop := visitsOf(t, unvisited).backdrop
		var unseen frame.Frame
		inFront := 0
		for since := range uint64(passingLight.lasts) {
			visited, plain := drawVisit(t, page.scene, page.moment, &passingLight, since, 0)
			unvisited.Draw(&unseen, page.moment.at(since))
			for y := range frame.Height {
				for x := range frame.Width {
					isScenery := backdrop.At(x, y) != (frame.Color{}) && plain.At(x, y) == backdrop.At(x, y)
					if !isScenery || visited.At(x, y) == plain.At(x, y) {
						continue
					}
					inFront++
				}
			}
		}
		if inFront == 0 {
			t.Errorf("%s: the visitor passes in front of nothing that sets the scene", page.scene)
		}
	}
}

// The owner's words: "I don't like how the widget blocks them." A visitor that lit an LED outside the rows of its
// sky would lose that part of itself behind a widget or the time, so none ever does.
func TestAVisitorKeepsToTheOpenSkyForItsWholeCrossing(t *testing.T) {
	for _, page := range visitedPages {
		sky := page.sky
		for _, visitor := range visitorsTo(page.page) {
			var alone frame.Frame
			for way := range uint32(48) {
				for since := range visitor.lasts {
					alone.Clear()
					visitor.draw(&alone, since, way*2654435761, sky)
					for y := range frame.Height {
						for x := range frame.Width {
							if (y < sky.top || y > sky.bottom) && alone.At(x, y) != (frame.Color{}) {
								t.Fatalf("%s, way %d, step %d: it lights (%d,%d), outside the rows %d to %d of its sky",
									visitor.name, way, since, x, y, sky.top, sky.bottom)
							}
						}
					}
				}
			}
		}
	}
}

// A visitor that spent its crossing behind the Earth or the sun would be as good as none.
func TestAVisitorIsSeenForMostOfItsCrossing(t *testing.T) {
	const leastSeenOfThree = 2
	for _, page := range visitedPages {
		sky := page.sky
		for _, visitor := range visitorsTo(page.page) {
			lit, seen := 0, 0
			var alone frame.Frame
			for _, way := range []uint32{0, 1, 77, 4242} {
				for since := 0; since < visitor.lasts; since += 3 {
					alone.Clear()
					visitor.draw(&alone, since, way, sky)
					visited, plain := drawVisit(t, page.scene, page.moment, visitor, uint64(since), way)
					for y := range frame.Height {
						for x := visitMargin; x < frame.Width-visitMargin; x++ {
							if alone.At(x, y) != (frame.Color{}) {
								lit++
							}
							if visited.At(x, y) != plain.At(x, y) {
								seen++
							}
						}
					}
				}
			}
			if seen*3 < lit*leastSeenOfThree {
				t.Errorf("%s on %s: %d of its %d lit LEDs are seen, want two in three", visitor.name, page.scene, seen, lit)
			}
		}
	}
}

// The bar of light goes everywhere that a visitor can, so what does not blink with it blinks with none.
func TestTheTrimmingsOfASpecialDayDoNotBlinkAsAVisitorPasses(t *testing.T) {
	const garlandDepth = 2
	isAtEdge := func(at, size int) bool { return at < garlandDepth || at >= size-garlandDepth }
	for _, page := range visitedPages {
		for _, day := range []occasion.Occasion{occasion.Christmas, occasion.Birthday} {
			for since := range uint64(passingLight.lasts) {
				visited, plain := drawVisit(t, page.scene, page.moment, &passingLight, since, 0)
				occasion.Draw(visited, day, since, testTicksPerSecond)
				occasion.Draw(plain, day, since, testTicksPerSecond)
				for y := range frame.Height {
					for x := range frame.Width {
						if (isAtEdge(x, frame.Width) || isAtEdge(y, frame.Height)) && visited.At(x, y) != plain.At(x, y) {
							t.Fatalf("%s, occasion %d, step %d: the trimming at (%d,%d) makes way for the visitor",
								page.scene, day, since, x, y)
						}
					}
				}
			}
		}
	}
}

func mustMake(t testing.TB, name string) Scene {
	t.Helper()
	scene, err := New(name)
	if err != nil {
		t.Fatal(err)
	}
	return scene
}

func TestAVisitorComesInAndLeavesWithoutAJump(t *testing.T) {
	const mostLedsAtOnce = 10
	for _, page := range visitedPages {
		for _, visitor := range visitorsTo(page.page) {
			t.Run(page.scene+"-"+visitor.name, func(t *testing.T) {
				for _, since := range []int{0, visitor.lasts - 1} {
					visited, plain := drawVisit(t, page.scene, page.moment, visitor, uint64(since), 1)
					lit := 0
					for index := 0; index < len(visited.Pix); index += 3 {
						if [3]uint8(visited.Pix[index:index+3]) != [3]uint8(plain.Pix[index:index+3]) {
							lit++
						}
					}
					if lit > mostLedsAtOnce {
						t.Errorf("step %d of %d: %d LEDs at once, want at most %d as it comes and goes", since,
							visitor.lasts, lit, mostLedsAtOnce)
					}
				}
			})
		}
	}
}

// watchFor plays a page for a time at one frame a second, and returns the seconds after the start at which a
// visitor came.
func watchFor(t *testing.T, page string, from time.Time, lasting time.Duration, synced bool) (came []int) {
	t.Helper()
	before := visitors
	visitors = []visitor{passingLight}
	t.Cleanup(func() { visitors = before })

	scene := mustMake(t, page)
	visits := visitsOf(t, scene)
	var picture frame.Frame
	wasVisited := false
	for second := range int(lasting / time.Second) {
		scene.Draw(&picture, &Inputs{Tick: uint64(second), TicksPerSecond: 1, ClockSynced: synced,
			Now: from.Add(time.Duration(second) * time.Second), Weather: weatherOf(sky.Clear, false, 9, 12, 7)})
		if isVisited := visits.visitor != nil; isVisited && !wasVisited {
			came = append(came, second)
		}
		wasVisited = visits.visitor != nil
	}
	return came
}

// The owner's words: "every 1-7 minutes", and "you assume the user is always watching".
func TestAVisitorComesOneToSevenMinutesAfterTheLast(t *testing.T) {
	const (
		inADay              = 24 * 60 * 60 / visitSlotSeconds
		soonest, latest     = 60, 7 * 60
		shortGaps, longGaps = 2 * 60, 6 * 60
	)
	for _, page := range visitedPages {
		t.Run(page.scene, func(t *testing.T) {
			came := watchFor(t, page.scene, at(0, 0), 24*time.Hour, true)
			if len(came) != inADay {
				t.Fatalf("%d visitors in a day, want %d", len(came), inADay)
			}
			for index, second := range came {
				if slot := second / visitSlotSeconds; slot != index {
					t.Fatalf("the visitor number %d came in the four minutes number %d", index, slot)
				}
				if into := second % visitSlotSeconds; into < earliestVisitSeconds || into > latestVisitSeconds {
					t.Fatalf("a visitor came %d seconds into its four minutes", into)
				}
			}
			short, long := 0, 0
			for index := 1; index < len(came); index++ {
				gap := came[index] - came[index-1]
				if gap < soonest || gap > latest {
					t.Fatalf("a visitor came %d seconds after the one before, want %d to %d", gap, soonest, latest)
				}
				if gap < shortGaps {
					short++
				}
				if gap > longGaps {
					long++
				}
			}
			if short == 0 || long == 0 {
				t.Errorf("%d gaps under two minutes and %d over six, want some of each", short, long)
			}
		})
	}
	planets, earth := watchFor(t, "planets", at(0, 0), 4*time.Hour, true), watchFor(t, "earth", at(0, 0), 4*time.Hour, true)
	same := 0
	for index := range planets {
		if planets[index] == earth[index] {
			same++
		}
	}
	if same > 1 {
		t.Errorf("%d of %d visitors come to both pages at the same second", same, len(planets))
	}
}

// In Adelaide, in Eucla and in Newfoundland the hour turns at no hour of UTC.
func TestTheTopOfTheHourIsKeptFreeInEveryTimeZone(t *testing.T) {
	for _, minutesAhead := range []int{0, 9*60 + 30, 8*60 + 45, -(3*60 + 30)} {
		zone := time.FixedZone("", minutesAhead*60)
		from := time.Date(2026, time.December, 22, 0, 0, 0, 0, zone)
		for _, page := range visitedPages {
			for _, second := range watchFor(t, page.scene, from, 24*time.Hour, true) {
				if into := second % 3600; into < earliestVisitSeconds {
					t.Errorf("%s, %d minutes ahead of UTC: a visitor came %d seconds after the hour",
						page.scene, minutesAhead, into)
				}
			}
		}
	}
}

func TestNoVisitorComesWhileTheClockIsNotSetOrJumps(t *testing.T) {
	if came := watchFor(t, "planets", at(0, 0), 2*time.Hour, false); len(came) != 0 {
		t.Errorf("%d visitors came to a display that does not know the time", len(came))
	}

	before := visitors
	visitors = []visitor{passingLight}
	defer func() { visitors = before }()
	scene := mustMake(t, "planets")
	var picture frame.Frame
	// A clock that is set goes from one hour to the next between two frames, past every moment in between
	for tick, now := range []time.Time{at(1, 0), at(2, 0), at(3, 0)} {
		scene.Draw(&picture, &Inputs{Tick: uint64(tick), TicksPerSecond: 30, ClockSynced: true, Now: now})
		if visitsOf(t, scene).visitor != nil {
			t.Fatalf("a visitor came when the clock jumped to %v", now)
		}
	}
}

// A visitor's light comes on top of the page's own, and under cloud by day the Earth gives the most of the two.
func TestAVisitorTakesNoPagePastTheLightOfARecord(t *testing.T) {
	cloudyDay := fixture{"cloudy-day", Inputs{Now: at(9, 41), ClockSynced: true,
		Weather: weatherOf(sky.Cloudy, true, 21, 28, 14)}}
	for _, visitor := range visitorsTo(earthPage) {
		scene, brightest := mustMake(t, "earth"), 0.0
		var picture frame.Frame
		visitsOf(t, scene).begin(visitor, 0, 1)
		for since := range visitor.lasts {
			scene.Draw(&picture, cloudyDay.at(uint64(since)))
			brightest = max(brightest, meanLevel(&picture))
		}
		t.Logf("%s: mean level %.1f at its brightest", visitor.name, brightest)
		if brightest > brightestRecordLevel {
			t.Errorf("%s: mean level %.1f at its brightest, want at most %d", visitor.name, brightest, brightestRecordLevel)
		}
	}
}

// The northern lights, an eclipse and a constellation are seen from the Earth, and would be out of place among
// the planets.
func TestWhatIsSeenFromTheEarthComesOnlyToTheWeather(t *testing.T) {
	came := map[uint32]map[string]bool{planetsPage: {}, earthPage: {}}
	for page, names := range came {
		for number := range uint32(4000) {
			names[visitorChosenBy(scrambled(number, 5), page).name] = true
		}
	}
	for index := range visitors {
		visitor := &visitors[index]
		if !came[earthPage][visitor.name] {
			t.Errorf("%s never comes to the weather", visitor.name)
		}
		if came[planetsPage][visitor.name] == visitor.isSeenFromEarthOnly {
			t.Errorf("%s: comes to the planets is %t, want %t", visitor.name, came[planetsPage][visitor.name],
				!visitor.isSeenFromEarthOnly)
		}
	}
	for _, name := range []string{"total-eclipse", "northern-lights", "constellation"} {
		if came[planetsPage][name] || !came[earthPage][name] {
			t.Errorf("%s is to come to the weather only", name)
		}
	}
}

func TestDrawingAVisitDoesNotAllocate(t *testing.T) {
	for _, page := range visitedPages {
		for _, visitor := range everyVisitorTo(page.page) {
			t.Run(page.scene+"-"+visitor.name, func(t *testing.T) {
				var picture frame.Frame
				frametest.NoAllocations(t, visitor.lasts+30, func() func() {
					scene, inputs := mustMake(t, page.scene), page.moment.at(0)
					visitsOf(t, scene).begin(visitor, 0, 7)
					return func() {
						scene.Draw(&picture, inputs)
						inputs.Tick++
					}
				})
			})
		}
	}
}

// TestVisitorLooks draws nothing unless it is asked to. For every visitor on every page it writes a contact
// sheet, visitor-<page>-<name>.png, and the whole visit for the page that plays it, as TestForestLooks does.
//
//	dev/go test ./internal/scene/ -run TestVisitorLooks -look /src/build/look
func TestVisitorLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	for _, page := range visitedPages {
		for _, visitor := range visitorsTo(page.page) {
			name := "visitor-" + page.scene + "-" + visitor.name
			sheet := frametest.Sheet{Columns: 6, DotPitch: 5}
			for nth := range 12 {
				visited, _ := drawVisit(t, page.scene, page.moment, visitor, uint64((2*nth+1)*visitor.lasts/24), 1)
				sheet.Add(visited)
			}
			sheet.Write(t, name)

			scene, inputs := mustMake(t, page.scene), page.moment.at(0)
			var picture frame.Frame
			scene.Draw(&picture, inputs)
			visitsOf(t, scene).begin(visitor, 0, 1)
			writePackedFrames(t, name, visitor.lasts+stepsPerSecond, func(step int) *frame.Frame {
				inputs.Tick = uint64(step)
				scene.Draw(&picture, inputs)
				return &picture
			})
		}
	}
}

package scene

import (
	"fmt"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// The widest times there are, on a date that is as wide as any but a Monday's.
var (
	widestHalfDay = time.Date(2026, time.December, 23, 12, 58, 58, 0, melbourne)
	widestFullDay = time.Date(2026, time.December, 23, 23, 58, 58, 0, melbourne)
)

// forestClockInputs is a moment with a clock over the first forest.
func forestClockInputs(now time.Time, twentyFourHour bool, look ForestClock) Inputs {
	look.Shown = true
	return Inputs{Now: now, ClockSynced: true, TwentyFourHour: twentyFourHour, TicksPerSecond: testTicksPerSecond,
		Forest: ForestLook{Background: "placeholder", Clock: look}}
}

// forestClockMoments has every position, size and colour of the clock at least once, with and without the
// seconds and the date and on both clocks, and the dashes of one that has not been set.
func forestClockMoments() []fixture {
	morning := time.Date(2026, time.December, 25, 9, 41, 7, 0, melbourne)
	moments := []fixture{
		{"small", forestClockInputs(morning, false,
			ForestClock{Position: ClockTopLeft, Size: ClockSmall, Color: ClockCream})},
		{"small-date", forestClockInputs(morning, true,
			ForestClock{Position: ClockTop, Size: ClockSmall, Color: ClockWhite, Date: true})},
		{"small-all", forestClockInputs(widestHalfDay, false,
			ForestClock{Position: ClockRight, Size: ClockSmall, Color: ClockAqua, Seconds: true, Date: true})},
		{"medium", forestClockInputs(morning, false,
			ForestClock{Position: ClockTopRight, Size: ClockMedium, Color: ClockGold})},
		{"medium-seconds", forestClockInputs(widestFullDay, true,
			ForestClock{Position: ClockLeft, Size: ClockMedium, Color: ClockLeaf, Seconds: true})},
		{"medium-all", forestClockInputs(widestHalfDay, false,
			ForestClock{Position: ClockBottomLeft, Size: ClockMedium, Color: ClockRose, Seconds: true, Date: true})},
		{"large", forestClockInputs(morning, false,
			ForestClock{Position: ClockMiddle, Size: ClockLarge, Color: ClockEmber})},
		{"large-seconds", forestClockInputs(widestFullDay, true,
			ForestClock{Position: ClockBottomRight, Size: ClockLarge, Color: ClockLilac, Seconds: true})},
		{"large-all", forestClockInputs(widestHalfDay, false,
			ForestClock{Position: ClockBottom, Size: ClockLarge, Color: ClockCream, Seconds: true, Date: true})},
	}
	unknown := forestClockInputs(time.Unix(0, 0).In(melbourne), false,
		ForestClock{Position: ClockBottom, Size: ClockLarge, Seconds: true, Date: true})
	unknown.ClockSynced = false
	return append(moments, fixture{"not-synced", unknown})
}

// everyForestClock calls visit with every position, size and colour of the clock, with and without the seconds
// and the date.
func everyForestClock(visit func(look ForestClock)) {
	for position := range ClockPositions() {
		for size := range ClockSizes() {
			for color := range ClockColors() {
				for extras := range 4 {
					visit(ForestClock{Shown: true, Position: ClockPosition(position), Size: ClockSize(size),
						Color: ClockColor(color), Seconds: extras&1 != 0, Date: extras&2 != 0})
				}
			}
		}
	}
}

// drawForestClock draws the clock as a scene does that has only just begun.
func drawForestClock(f *frame.Frame, in *Inputs) { new(standingClock).draw(f, in) }

// letteringOf is the clock without a forest: shade leaves black as it is, so what is lit is lettering.
func letteringOf(in *Inputs) *frame.Frame {
	picture := &frame.Frame{}
	drawForestClock(picture, in)
	return picture
}

func TestTheForestClockFitsThePanelWhateverTheOwnerChooses(t *testing.T) {
	// Every minute of a day, every day of the month on every day of the week, and a clock that is not set
	var moments []Inputs
	for _, twentyFourHour := range []bool{false, true} {
		for minute := range 24 * 60 {
			now := at(0, minute).Add(time.Duration(minute%60) * time.Second)
			moments = append(moments, forestClockInputs(now, twentyFourHour, ForestClock{}))
		}
		for day := range 7 * 31 {
			now := time.Date(2026, time.January, 1+day, 12, 58, 58, 0, melbourne)
			moments = append(moments, forestClockInputs(now, twentyFourHour, ForestClock{}))
		}
	}
	unknown := forestClockInputs(time.Time{}, false, ForestClock{})
	unknown.ClockSynced = false
	moments = append(moments, unknown)

	everyForestClock(func(look ForestClock) {
		if look.Color != ClockCream {
			return
		}
		for _, in := range moments {
			in.Forest.Clock = look
			layout := layOutForestClock(&in)
			parts := layout.parts[:layout.count]
			for index, part := range parts {
				if part.left < clockEdge || part.top < clockEdge ||
					part.left+part.width > frame.Width-clockEdge || part.top+part.height > frame.Height-clockEdge {
					t.Fatalf("%+v at %v: %q takes %d by %d from (%d,%d)", look, in.Now, part.text.text(),
						part.width, part.height, part.left, part.top)
				}
				for _, other := range parts[:index] {
					if part.left <= other.left+other.width && other.left <= part.left+part.width &&
						part.top <= other.top+other.height && other.top <= part.top+part.height {
						t.Fatalf("%+v at %v: %q runs into %q", look, in.Now, part.text.text(), other.text.text())
					}
				}
			}
		}
	})
}

func TestTheForestClockSaysWhatTheOwnerAskedFor(t *testing.T) {
	moment := time.Date(2026, time.December, 25, 21, 41, 7, 0, melbourne)
	for _, known := range []struct {
		look           ForestClock
		twentyFourHour bool
		want           []string
	}{
		{ForestClock{Size: ClockSmall}, false, []string{"9:41", "PM"}},
		{ForestClock{Size: ClockSmall, Seconds: true, Date: true}, true, []string{"21:41:07", "FRI 25"}},
		{ForestClock{Size: ClockMedium, Seconds: true}, false, []string{"9:41:07", "PM"}},
		{ForestClock{Size: ClockLarge, Seconds: true, Date: true}, false, []string{"9:41", "PM", "07", "FRI 25"}},
		{ForestClock{Size: ClockLarge, Seconds: true}, true, []string{"21:41", "07"}},
	} {
		in := forestClockInputs(moment, known.twentyFourHour, known.look)
		if got := writtenIn(&in); fmt.Sprint(got) != fmt.Sprint(known.want) {
			t.Errorf("%+v is written %q, want %q", known.look, got, known.want)
		}
		in.ClockSynced = false
		if got := writtenIn(&in); len(got) != 1 || got[0] != "==:==" {
			t.Errorf("%+v is written %q before the clock has been set, want dashes alone", known.look, got)
		}
	}
}

func writtenIn(in *Inputs) []string {
	layout := layOutForestClock(in)
	var written []string
	for _, part := range layout.parts[:layout.count] {
		written = append(written, part.text.text())
	}
	return written
}

func TestTheForestClockKeepsItsPlaceWhileTheSecondsPass(t *testing.T) {
	for size := range ClockSizes() {
		for _, twentyFourHour := range []bool{false, true} {
			look := ForestClock{Position: ClockMiddle, Size: ClockSize(size), Seconds: true}
			var first clockPart
			for second := range 60 {
				in := forestClockInputs(at(22, 48).Add(time.Duration(second)*time.Second), twentyFourHour, look)
				layout := layOutForestClock(&in)
				figures := layout.parts[0]
				if second == 0 {
					first = figures
				}
				if figures.left != first.left || figures.top != first.top {
					t.Fatalf("%v: the time moves from (%d,%d) to (%d,%d) at second %d",
						look.Size, first.left, first.top, figures.left, figures.top, second)
				}
			}
		}
	}
}

func TestWhatStandsBesideTheLargestFiguresIsAllAsWide(t *testing.T) {
	for _, width := range []int{TextWidth("AM"), TextWidth("PM"), largeFace.width("58")} {
		if width != besideWidth {
			t.Errorf("a part beside the figures is %d columns wide, want %d", width, besideWidth)
		}
	}
}

// paintedForest is a background made up for a test.
type paintedForest func(x, y, step int) frame.Color

func (p paintedForest) draw(f *frame.Frame, step int) {
	for y := range frame.Height {
		for x := range frame.Width {
			f.Set(x, y, p(x, y, step))
		}
	}
}

// Harder to write on than any forest: all white, and sunlit leaves of every bright colour, the clock's own
// among them, right beside dark ones and never still.
var (
	whiteForest = paintedForest(func(_, _, _ int) frame.Color { return white })
	busyForest  = paintedForest(func(x, y, step int) frame.Color {
		leaf := dice((x+step/3)/2*7919 + (y+step/7)/2*104729)
		if leaf.roll() < 0.2 {
			return frame.Color{R: 10, G: 40, B: 12}
		}
		sunlit := [...]frame.Color{{R: 90, G: 200, B: 60}, {R: 230, G: 255, B: 120},
			{R: 255, G: 245, B: 200}, {R: 120, G: 170, B: 40}}
		choice := int(leaf.roll() * float32(len(sunlit)+len(clockColors)))
		if choice < len(sunlit) {
			return sunlit[choice]
		}
		return clockColors[choice-len(sunlit)]
	})
)

// wantClockContrast is how many times the light of any LED beside it a figure's LED gives off, at least. It is
// what the time over a photo keeps to.
const wantClockContrast = 10

// leastContrast compares every LED of the lettering with the up to eight round it that are not lettering, and
// returns the lowest ratio of their light. It also fails if a figure is not its own colour.
func leastContrast(t *testing.T, picture, lettering *frame.Frame) float64 {
	t.Helper()
	least := 1000.0
	for y := range frame.Height {
		for x := range frame.Width {
			figure := lettering.At(x, y)
			if figure == (frame.Color{}) {
				continue
			}
			if picture.At(x, y) != figure {
				t.Fatalf("the figures' LED at (%d,%d) is %v, want %v", x, y, picture.At(x, y), figure)
			}
			for beside := range 9 {
				besideX, besideY := x+beside%3-1, y+beside/3-1
				if lettering.At(besideX, besideY) != (frame.Color{}) {
					continue
				}
				if behind := lightOf(picture.At(besideX, besideY)); behind > 0 {
					least = min(least, lightOf(figure)/behind)
				}
			}
		}
	}
	return least
}

func TestTheForestClockStandsOutFromEveryForest(t *testing.T) {
	const moments = 12
	check := func(name string, background forestBackground, loopSteps int) {
		t.Run(name, func(t *testing.T) {
			forests := make([]frame.Frame, moments)
			for moment := range forests {
				background.draw(&forests[moment], moment*loopSteps/moments)
			}
			least, hardest := 1000.0, ForestClock{}
			everyForestClock(func(look ForestClock) {
				if look.Seconds != look.Date {
					return
				}
				in := forestClockInputs(widestHalfDay, false, look)
				lettering := letteringOf(&in)
				for moment := range forests {
					picture := forests[moment]
					drawForestClock(&picture, &in)
					if contrast := leastContrast(t, &picture, lettering); contrast < least {
						least, hardest = contrast, look
					}
				}
			})
			t.Logf("a figure gives at least %.1f times the light beside it, in %+v", least, hardest)
			if least < wantClockContrast {
				t.Errorf("a figure gives only %.1f times the light beside it in %+v, want %d", least, hardest, wantClockContrast)
			}
		})
	}
	for _, entry := range forestBackgrounds {
		check(entry.name, entry.painted(), entry.loopSteps)
	}
	check("all-white", whiteForest, moments)
	check("busy", busyForest, 600)
}

func TestTheForestClockShadesOnlyWhatIsCloseToIt(t *testing.T) {
	in := forestClockInputs(widestHalfDay, false,
		ForestClock{Position: ClockTopLeft, Size: ClockMedium, Seconds: true, Date: true})
	var picture frame.Frame
	picture.Fill(white)
	drawForestClock(&picture, &in)

	layout := layOutForestClock(&in)
	for y := range frame.Height {
		for x := range frame.Width {
			isClose := false
			for _, part := range layout.parts[:layout.count] {
				isClose = isClose || x > part.left-shadeReach && x < part.left+part.width-1+shadeReach &&
					y > part.top-shadeReach && y < part.top+part.height-1+shadeReach
			}
			if !isClose && picture.At(x, y) != white {
				t.Fatalf("the shade reaches (%d,%d), which is not close to the clock", x, y)
			}
		}
	}
}

func TestDrawingTheForestClockDoesNotAllocate(t *testing.T) {
	var looks []ForestClock
	everyForestClock(func(look ForestClock) { looks = append(looks, look) })
	var picture frame.Frame
	for _, twentyFourHour := range []bool{false, true} {
		// Three frames of every look in one second and three in the next
		const framesEach = 6
		frametest.NoAllocations(t, len(looks)*framesEach, func() func() {
			clock, drawn, in := &standingClock{}, 0, forestClockInputs(widestHalfDay, twentyFourHour, ForestClock{})
			return func() {
				in.Forest.Clock = looks[drawn/framesEach]
				in.Now = widestHalfDay.Add(time.Duration(drawn/3) * time.Second)
				clock.draw(&picture, &in)
				drawn++
			}
		})
	}
}

// A clock that has been standing keeps what it worked out, and must notice whatever changes.
func TestAStandingClockIsAlwaysTheOneThatWouldBeDrawnAfresh(t *testing.T) {
	in := forestClockInputs(widestHalfDay, false,
		ForestClock{Position: ClockBottom, Size: ClockLarge, Seconds: true, Date: true})
	clock := &standingClock{}
	var before frame.Frame
	for _, change := range []struct {
		what string
		make func()
	}{
		{"nothing yet", func() {}},
		{"the second", func() { in.Now = in.Now.Add(time.Second) }},
		{"the zone", func() { in.Now = in.Now.In(time.FixedZone("ACDT", 21*30*60)) }},
		{"the day", func() { in.Now = in.Now.AddDate(0, 0, 1) }},
		{"a 24-hour clock", func() { in.TwentyFourHour = true }},
		{"the position", func() { in.Forest.Clock.Position = ClockTopRight }},
		{"the size", func() { in.Forest.Clock.Size = ClockMedium }},
		{"the colour", func() { in.Forest.Clock.Color = ClockAqua }},
		{"no seconds", func() { in.Forest.Clock.Seconds = false }},
		{"the minute", func() { in.Now = in.Now.Add(time.Minute) }},
		{"midnight", func() { in.Now = time.Date(2026, time.December, 31, 24, 0, 0, 0, melbourne) }},
		{"a clock set back", func() { in.Now = in.Now.Add(-time.Second) }},
		{"no date", func() { in.Forest.Clock.Date = false }},
		{"a clock that is not set", func() { in.ClockSynced = false }},
	} {
		change.make()
		var standing, afresh frame.Frame
		standing.Fill(white)
		afresh.Fill(white)
		clock.draw(&standing, &in)
		drawForestClock(&afresh, &in)
		if !standing.Equal(&afresh) {
			t.Errorf("after a change of %s the clock is still the one before", change.what)
		}
		if standing.Equal(&before) {
			t.Errorf("a change of %s changes nothing", change.what)
		}
		before = standing
	}
}

// BenchmarkForestClock is what the clock adds to a frame of the forest, and what a second that passes adds to one.
func BenchmarkForestClock(b *testing.B) {
	for name, look := range map[string]ForestClock{
		"medium":      {Position: ClockMiddle, Size: ClockMedium},
		"largest-all": {Position: ClockMiddle, Size: ClockLarge, Seconds: true, Date: true},
	} {
		in := forestClockInputs(widestHalfDay, false, look)
		var picture frame.Frame
		b.Run(name, func(b *testing.B) {
			clock := &standingClock{}
			for b.Loop() {
				clock.draw(&picture, &in)
			}
		})
		b.Run(name+"-each-a-new-second", func(b *testing.B) {
			clock := &standingClock{}
			for b.Loop() {
				in.Now = in.Now.Add(time.Second)
				clock.draw(&picture, &in)
			}
		})
	}
}

// brightestScreenLevel is the mean level of a record, the most light that any screen gave before the forests.
const brightestScreenLevel = 71

// The largest clock gives more light than its shade takes away, so over a forest that is as bright as one may be
// the two together pass brightestForestLevel. They are to stay under what the display already gave.
func TestAForestWithItsClockGivesNoMoreLightThanTheBrightestScreen(t *testing.T) {
	for name, background := range map[string]forestBackground{"all-white": whiteForest, "busy": busyForest} {
		t.Run(name, func(t *testing.T) {
			var brightForest frame.Frame
			background.draw(&brightForest, 100)
			level := int(brightestForestLevel * 256 / meanLevel(&brightForest))
			for index, light := range brightForest.Pix {
				brightForest.Pix[index] = uint8(int(light) * level >> 8)
			}

			most, brightest := 0.0, ForestClock{}
			everyForestClock(func(look ForestClock) {
				for _, twentyFourHour := range []bool{false, true} {
					in := forestClockInputs(widestFullDay, twentyFourHour, look)
					picture := brightForest
					drawForestClock(&picture, &in)
					if light := meanLevel(&picture); light > most {
						most, brightest = light, look
					}
				}
			})
			t.Logf("mean level %.1f without a clock, and at most %.1f with one, %+v", meanLevel(&brightForest), most, brightest)
			if most > brightestScreenLevel {
				t.Errorf("mean level %.1f with the clock %+v, want at most %d", most, brightest, brightestScreenLevel)
			}
		})
	}
}

// TestForestClockLooks draws nothing unless it is asked to, as TestContactSheets. Its sheets have the
// first forest in the first row, the busy one in the second and white in the third.
func TestForestClockLooks(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	backgrounds := []forestBackground{forestBackgrounds[0].painted(), busyForest, whiteForest}

	write := func(name string, columns int, moments []Inputs) {
		page := frametest.Sheet{Columns: columns, DotPitch: 5}
		for _, background := range backgrounds {
			for _, in := range moments {
				var picture frame.Frame
				background.draw(&picture, 100)
				drawForestClock(&picture, &in)
				page.Add(&picture)
			}
		}
		page.Write(t, name)
	}

	var positions, colors, extras []Inputs
	for position := range ClockPositions() {
		look := ForestClock{Position: ClockPosition(position), Size: ClockSize(position % 3), Date: position%2 == 0}
		positions = append(positions, forestClockInputs(at(9, 41), false, look))
	}
	for color := range ClockColors() {
		look := ForestClock{Position: ClockMiddle, Size: ClockMedium, Color: ClockColor(color), Date: true}
		colors = append(colors, forestClockInputs(widestHalfDay, false, look))
	}
	for size := range ClockSizes() {
		look := ForestClock{Position: ClockMiddle, Size: ClockSize(size), Seconds: true, Date: true}
		extras = append(extras, forestClockInputs(widestHalfDay, false, look), forestClockInputs(widestFullDay, true, look))
	}
	for _, moment := range forestClockMoments() {
		if moment.name == "not-synced" {
			extras = append(extras, moment.inputs)
		}
	}
	write("forest-clock-positions", len(positions), positions)
	write("forest-clock-colors", len(colors), colors)
	write("forest-clock-extras", len(extras), extras)
}

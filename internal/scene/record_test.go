package scene

import (
	"math"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const ticksPerTurn = 180

func recordAt(cover *Cover, ticks uint64) *frame.Frame {
	scene := &nowPlaying{}
	picture := &frame.Frame{}
	moment := fixture{"", Inputs{Track: &Track{Playing: true, Cover: cover}}}
	scene.Draw(picture, moment.at(0))
	scene.Draw(picture, moment.at(ticks))
	return picture
}

func plainCover(color frame.Color) *Cover {
	return makeCover(func(int, int) frame.Color { return color })
}

func TestTheRecordHasAGapADimOutlineAndAnOutlinedSpindleHole(t *testing.T) {
	cover := frame.Color{R: 200, G: 100, B: 50}
	outline := frame.Color{R: 0x40, G: 0x40, B: 0x40}

	for _, ticks := range []uint64{0, 1, 17, 45, 100} {
		picture := recordAt(plainCover(cover), ticks)
		for y := range frame.Height {
			for x := range frame.Width {
				distance := math.Hypot(float64(x)-31.5, float64(y)-31.5)
				want := cover
				switch {
				case distance >= 31 || distance < 2:
					want = frame.Color{}
				case distance >= 30 || distance < 3:
					want = outline
				}
				if got := picture.At(x, y); got != want {
					t.Fatalf("%d ticks in, pixel (%d,%d) is %v, want %v", ticks, x, y, got, want)
				}
			}
		}
		for edge := range frame.Width {
			for _, pixel := range [][2]int{{edge, 0}, {edge, 63}, {0, edge}, {63, edge}} {
				if picture.At(pixel[0], pixel[1]) != (frame.Color{}) {
					t.Fatalf("the record touches the edge of the panel at %v", pixel)
				}
			}
		}
	}
}

func TestAQuarterTurnCarriesTheCoverClockwise(t *testing.T) {
	topHalf := makeCover(func(_, y int) frame.Color {
		if y < CoverSize/2 {
			return white
		}
		return frame.Color{}
	})
	picture := recordAt(topHalf, ticksPerTurn/4)

	if right, left := picture.At(54, 37), picture.At(10, 37); right != white || left != (frame.Color{}) {
		t.Fatalf("after a quarter turn the right is %v and the left %v, want white and unlit", right, left)
	}
}

func TestTheRecordTurnsTenTimesAMinuteAndHoldsStillWhilePaused(t *testing.T) {
	scene := &nowPlaying{}
	var first, picture, held frame.Frame
	scene.Draw(&first, playing.at(0))
	for tick := uint64(1); tick <= ticksPerTurn; tick++ {
		scene.Draw(&picture, playing.at(tick))
		if back := picture.Equal(&first); back != (tick == ticksPerTurn) {
			t.Fatalf("at tick %d the record is back where it began: %v", tick, back)
		}
	}

	scene.Draw(&held, playing.at(ticksPerTurn+20))
	for tick := uint64(ticksPerTurn + 21); tick < ticksPerTurn+200; tick++ {
		scene.Draw(&picture, paused.at(tick))
		if !picture.Equal(&held) {
			t.Fatal("the record moved while the music was paused")
		}
	}

	// It goes on from where it stopped, by one step
	scene.Draw(&picture, playing.at(ticksPerTurn+200))
	if !picture.Equal(recordAt(demoCover, 21)) {
		t.Fatal("the record did not go on from where it stopped")
	}
}

func TestTheRecordShowsTheRestingLogoWhileThereIsNoCover(t *testing.T) {
	for _, moment := range []fixture{noCover, nothingOn} {
		if !drawMoment(t, "now-playing", moment, 77).Equal(drawMoment(t, "rest", moment, 77)) {
			t.Errorf("%s: want the logo at rest", moment.name)
		}
	}
}

func TestTheRecordTakesTheCoverOfTheNextTrack(t *testing.T) {
	scene := &nowPlaying{}
	var picture frame.Frame
	scene.Draw(&picture, playing.at(0))
	next := fixture{"next", Inputs{Track: &Track{Playing: true, Cover: plainCover(white)}}}
	scene.Draw(&picture, next.at(1))

	if got := picture.At(50, 31); got != white {
		t.Fatalf("pixel (50,31) is %v, want the next cover's white", got)
	}
}

// The measurement that showed v0.2.3's record to be uneven: one bright dot is followed round a whole turn.
// There it doubled and vanished as it fell on two pixels or none.
func TestABrightDotOnTheCoverKeepsItsLightThroughAWholeTurn(t *testing.T) {
	cases := []struct {
		name         string
		coverPixels  int
		panelPixels  float64
		tolerance    float64
		leastBrights uint8
	}{
		// One pixel of the panel is two by two of the cover
		{"as large as a panel pixel", 2, 1, 0.1, 120},
		// Finer than the panel can show, so it may waver, but it may not vanish
		{"a quarter of a panel pixel", 1, 0.25, 0.25, 60},
	}

	for _, test := range cases {
		for _, radius := range []int{6, 12, 20, 27} {
			left, top := CoverSize/2+radius*2, CoverSize/2
			dot := makeCover(func(x, y int) frame.Color {
				if x >= left && x < left+test.coverPixels && y >= top && y < top+test.coverPixels {
					return white
				}
				return frame.Color{}
			})
			// From the centre of the record to the middle of the dot, in panel pixels
			fromCentreX := float64(radius) + float64(test.coverPixels)/4
			fromCentreY := float64(test.coverPixels) / 4
			distance, startAngle := math.Hypot(fromCentreX, fromCentreY), math.Atan2(fromCentreY, fromCentreX)

			least, most, dimmest, furthest := math.Inf(1), 0.0, uint8(255), 0.0
			for tick := range uint64(ticksPerTurn) {
				light, brightest, x, y := lightOnTheCover(recordAt(dot, tick))
				least, most = min(least, light), max(most, light)
				dimmest = min(dimmest, brightest)

				angle := startAngle + 2*math.Pi*float64(tick)/ticksPerTurn
				furthest = max(furthest, math.Hypot(x-distance*math.Cos(angle), y-distance*math.Sin(angle)))
			}

			t.Logf("%s, %d pixels out: light %.3f to %.3f of %.2f, brightest pixel never under %d, "+
				"off course by at most %.2f", test.name, radius, least, most, test.panelPixels, dimmest, furthest)
			allowed := test.tolerance * test.panelPixels
			if least < test.panelPixels-allowed || most > test.panelPixels+allowed {
				t.Errorf("%s, %d pixels out: its light goes from %.3f to %.3f, want %.2f, give or take %.3f",
					test.name, radius, least, most, test.panelPixels, allowed)
			}
			if dimmest < test.leastBrights {
				t.Errorf("%s, %d pixels out: its brightest pixel falls to %d", test.name, radius, dimmest)
			}
			if furthest > 0.15 {
				t.Errorf("%s, %d pixels out: it strays %.2f pixels from its circle", test.name, radius, furthest)
			}
		}
	}
}

// lightOnTheCover returns the light the panel gives off inside the outlines, where a pixel at its full level
// counts one, with the level of the brightest pixel and where the middle of the light is from the centre.
func lightOnTheCover(picture *frame.Frame) (light float64, brightest uint8, x, y float64) {
	for row := range frame.Height {
		for column := range frame.Width {
			level := picture.At(column, row).G
			if level == 0 || outlinedRecord.At(column, row) != (frame.Color{}) {
				continue
			}
			share := lightOfLevel(float64(level))
			light += share
			x += share * (float64(column) - 31.5)
			y += share * (float64(row) - 31.5)
			brightest = max(brightest, level)
		}
	}
	return light, brightest, x / light, y / light
}

func TestLevelsSurviveTheTripThroughLight(t *testing.T) {
	for level := range 256 {
		light := uint32(levelToLight[level])
		if got := lightToLevel[light<<16>>lightTableShift]; int(got) != level {
			t.Errorf("level %d comes back as %d", level, got)
		}
	}
}

func TestLightFollowsTheEyesResponse(t *testing.T) {
	if got := lightOfLevel(255); math.Abs(got-1) > 1e-9 {
		t.Errorf("the full level gives %v of the light, want all of it", got)
	}
	if got := lightOfLevel(128); got < 0.18 || got > 0.20 {
		t.Errorf("half the level gives %v of the light, want about a fifth", got)
	}
}

func BenchmarkNewCover(b *testing.B) {
	light := &coverLight{}
	for b.Loop() {
		light.soften(demoCover)
	}
}

func TestTakingANewCoverDoesNotAllocate(t *testing.T) {
	scene := &nowPlaying{}
	var picture frame.Frame
	covers := [2]*Inputs{playing.at(0), {
		TicksPerSecond: testTicksPerSecond, Track: &Track{Playing: true, Cover: plainCover(white)},
	}}

	track := 0
	allocations := testing.AllocsPerRun(10, func() {
		scene.Draw(&picture, covers[track%2])
		track++
	})
	if allocations != 0 {
		t.Fatalf("a new cover allocated %v times, want 0", allocations)
	}
}

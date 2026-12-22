package scene

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

var update = flag.Bool("update", false, "rewrite the golden frames under testdata from what is drawn now")

const testTicksPerSecond = 30

// goldenTicks names the frames of the test patterns and the startup kept under testdata, as ticks since the
// scene began. The scenes that show something of the day have theirs in shows_test.go. At 30 ticks a
// second the startup holds its dot until 15, grows it until 45 and fades until 60.
var goldenTicks = []struct {
	scene string
	ticks []uint64
}{
	{"grey", []uint64{0}},
	{"white", []uint64{0}},
	{"gradient", []uint64{0}},
	{"checker", []uint64{0}},
	{"bars", []uint64{0}},
	{"sweep", []uint64{0, 30, 58}},
	{"scroll", []uint64{0, 100, 300}},
	{"startup", []uint64{0, 14, 15, 30, 44, 45, 52, 59, 60, 600}},
}

// drawAt returns the frame a new scene shows the given number of ticks after its first.
func drawAt(t *testing.T, name string, tick uint64) *frame.Frame {
	t.Helper()
	scene, err := New(name)
	if err != nil {
		t.Fatal(err)
	}

	// Unlike anything a scene draws, so a pixel the scene leaves unpainted shows in the comparison
	picture := &frame.Frame{}
	picture.Fill(frame.Color{R: 255, B: 255})

	inputs := Inputs{TicksPerSecond: testTicksPerSecond}
	scene.Draw(picture, &inputs)
	inputs.Tick = tick
	scene.Draw(picture, &inputs)
	return picture
}

func TestScenesDrawTheirGoldenFrames(t *testing.T) {
	for _, golden := range goldenTicks {
		for _, tick := range golden.ticks {
			name := fmt.Sprintf("%s-%04d", golden.scene, tick)
			t.Run(name, func(t *testing.T) {
				path := filepath.Join("testdata", name+".png")
				drawn := drawAt(t, golden.scene, tick)

				if *update {
					writePNG(t, path, drawn)
					return
				}
				compareWithPNG(t, path, drawn)
			})
		}
	}
}

func TestEveryNamedSceneHasGoldenFrames(t *testing.T) {
	var covered []string
	for _, golden := range goldenTicks {
		covered = append(covered, golden.scene)
	}
	for _, golden := range goldenMoments {
		covered = append(covered, golden.scene)
	}

	if names := Names(); !slices.Equal(covered, names) {
		t.Fatalf("golden frames cover %v, the scenes are %v", covered, names)
	}
}

func TestNamesListsTheAcceptanceRunPatternsAndThenWhatTheDisplayShows(t *testing.T) {
	want := []string{
		"grey", "white", "gradient", "checker", "bars", "sweep", "scroll", "startup",
		"clock-weather", "clock", "weather", "quote", "sun", "photo", "now-playing", "rest", "notice",
	}

	if got := Names(); !slices.Equal(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	if got := TestPatterns(); !slices.Equal(got, want[:8]) {
		t.Fatalf("TestPatterns() = %v, want %v", got, want[:8])
	}
}

func TestNewRefusesAnUnknownName(t *testing.T) {
	scene, err := New("fireworks")

	if err == nil || scene != nil {
		t.Fatalf("New(\"fireworks\") = %v, %v; want no scene and an error", scene, err)
	}
	if !strings.Contains(err.Error(), "fireworks") {
		t.Fatalf("the error %q does not name the scene", err)
	}
}

func TestDrawDoesNotAllocate(t *testing.T) {
	for _, name := range Names() {
		t.Run(name, func(t *testing.T) {
			scene, err := New(name)
			if err != nil {
				t.Fatal(err)
			}
			var picture frame.Frame
			inputs := Inputs{TicksPerSecond: testTicksPerSecond}

			// Two hundred ticks take the startup through every one of its phases
			allocations := testing.AllocsPerRun(200, func() {
				scene.Draw(&picture, &inputs)
				inputs.Tick++
			})

			if allocations != 0 {
				t.Fatalf("Draw allocated %v times a frame, want 0", allocations)
			}
		})
	}
}

func TestScenesPaintOverWhateverTheFrameHeld(t *testing.T) {
	for _, name := range Names() {
		for _, tick := range []uint64{0, 7, 20, 50, 90} {
			scene, err := New(name)
			if err != nil {
				t.Fatal(err)
			}
			onBlack := &frame.Frame{}
			inputs := Inputs{TicksPerSecond: testTicksPerSecond}
			scene.Draw(onBlack, &inputs)
			inputs.Tick = tick
			scene.Draw(onBlack, &inputs)

			if onLeftovers := drawAt(t, name, tick); !onLeftovers.Equal(onBlack) {
				t.Errorf("%s at tick %d left some of the previous picture showing", name, tick)
			}
		}
	}
}

func TestPatternsAndStartupTakeNothingFromTheWallClock(t *testing.T) {
	for _, golden := range goldenTicks {
		name := golden.scene
		scene, err := New(name)
		if err != nil {
			t.Fatal(err)
		}
		var morning, evening frame.Frame
		inputs := Inputs{Tick: 40, TicksPerSecond: testTicksPerSecond, Now: time.Unix(1_800_000_000, 0)}
		scene.Draw(&morning, &inputs)

		inputs.Now, inputs.ClockSynced = inputs.Now.Add(12*time.Hour), true
		scene.Draw(&evening, &inputs)

		if !morning.Equal(&evening) {
			t.Errorf("%s drew a different picture at the same tick twelve hours later", name)
		}
	}
}

func TestStillPatternsDoNotChangeWithTheTick(t *testing.T) {
	for _, name := range []string{"grey", "white", "gradient", "checker", "bars"} {
		if first, later := drawAt(t, name, 0), drawAt(t, name, 12345); !first.Equal(later) {
			t.Errorf("%s changed between tick 0 and tick 12345", name)
		}
	}
}

func TestGreyIsLevel96Everywhere(t *testing.T) {
	var want frame.Frame
	want.Fill(frame.Color{R: 96, G: 96, B: 96})

	if !drawAt(t, "grey", 0).Equal(&want) {
		t.Fatal("grey is not 96,96,96 on every pixel")
	}
}

func TestGradientStaysInTheLowestQuarterOfTheRange(t *testing.T) {
	picture := drawAt(t, "gradient", 0)

	for x := range frame.Width {
		want := frame.Color{R: uint8(x), G: uint8(x), B: uint8(x)}
		for _, y := range []int{0, frame.Height / 2, frame.Height - 1} {
			if got := picture.At(x, y); got != want {
				t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestCheckerAlternatesEveryPixel(t *testing.T) {
	picture := drawAt(t, "checker", 0)

	for y := range frame.Height {
		for x := range frame.Width {
			want := frame.Color{}
			if (x+y)%2 == 0 {
				want = white
			}
			if got := picture.At(x, y); got != want {
				t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestBarsAreEightEqualColumnsOfFullAndUnlitChannels(t *testing.T) {
	picture := drawAt(t, "bars", 0)

	seen := map[frame.Color]bool{}
	for bar := range 8 {
		first := picture.At(bar*8, 0)
		for x := bar * 8; x < bar*8+8; x++ {
			if got := picture.At(x, frame.Height-1); got != first {
				t.Fatalf("column %d is %v, the rest of bar %d is %v", x, got, bar, first)
			}
		}
		for _, level := range []uint8{first.R, first.G, first.B} {
			if level != 0 && level != 255 {
				t.Fatalf("bar %d is %v, want every channel full or unlit", bar, first)
			}
		}
		seen[first] = true
	}
	if len(seen) != 8 {
		t.Fatalf("the bars show %d different colours, want 8", len(seen))
	}
}

func TestSweepMovesOneColumnAFrameAndWraps(t *testing.T) {
	// More than one trip across the panel
	for tick := uint64(0); tick < 2*frame.Width+3; tick++ {
		now, next := drawAt(t, "sweep", tick), drawAt(t, "sweep", tick+1)

		for x := range frame.Width {
			if now.At(x, 10) != next.At((x+1)%frame.Width, 10) {
				t.Fatalf("between ticks %d and %d column %d did not move one column right", tick, tick+1, x)
			}
		}
	}
}

func TestScrollMovesOneColumnAFrameAndWraps(t *testing.T) {
	for _, tick := range []uint64{0, 1, 63, 64, 200} {
		now, next := drawAt(t, "scroll", tick), drawAt(t, "scroll", tick+1)

		for y := range frame.Height {
			for x := 1; x < frame.Width; x++ {
				if now.At(x, y) != next.At(x-1, y) {
					t.Fatalf("after tick %d pixel (%d,%d) did not move one column left", tick, x, y)
				}
			}
		}
	}

	lineWidth := uint64(font.Width(scrollText))
	if !drawAt(t, "scroll", 0).Equal(drawAt(t, "scroll", lineWidth)) {
		t.Fatal("the line is not back where it began after scrolling its own width")
	}
	if seam := drawAt(t, "scroll", lineWidth-frame.Width/2); seam.IsBlack() {
		t.Fatal("the frame is blank where the end of the line meets its start")
	}
}

func TestStartupBeginsAtWhicheverTickItIsFirstDrawn(t *testing.T) {
	early, late := &frame.Frame{}, &frame.Frame{}
	earlyScene, _ := New("startup")
	lateScene, _ := New("startup")

	for elapsed := range uint64(StartupSeconds*testTicksPerSecond + 5) {
		earlyScene.Draw(early, &Inputs{Tick: elapsed, TicksPerSecond: testTicksPerSecond})
		lateScene.Draw(late, &Inputs{Tick: 1_000_000 + elapsed, TicksPerSecond: testTicksPerSecond})

		if !early.Equal(late) {
			t.Fatalf("%d ticks in, a startup begun at tick 1000000 differs from one begun at tick 0", elapsed)
		}
	}
}

func TestStartupOpensOnTheBootDotAndEndsOnTheWordMark(t *testing.T) {
	var bootDot, wordMarkOnly frame.Frame
	bootDot.FillRect(frame.Width-3, 0, 3, 3, frame.Color{B: 255})
	font.Draw(&wordMarkOnly, 16, 29, "celestial", wordMarkColor)

	if !drawAt(t, "startup", 0).Equal(&bootDot) {
		t.Fatal("the first frame is not the three-pixel blue dot in the top right corner")
	}

	end := uint64(StartupSeconds * testTicksPerSecond)
	if !drawAt(t, "startup", end).Equal(&wordMarkOnly) {
		t.Fatalf("the frame at tick %d is not the centred word-mark", end)
	}
	if !drawAt(t, "startup", end*100).Equal(&wordMarkOnly) {
		t.Fatal("the word-mark does not stay once the animation is over")
	}
}

func TestStartupIsNeverBlack(t *testing.T) {
	for _, ticksPerSecond := range []int{1, 24, 30, 60} {
		scene, _ := New("startup")
		var picture frame.Frame

		for tick := range uint64(StartupSeconds*ticksPerSecond + 2) {
			scene.Draw(&picture, &Inputs{Tick: tick, TicksPerSecond: ticksPerSecond})

			if picture.IsBlack() {
				t.Fatalf("at %d ticks a second, frame %d is black", ticksPerSecond, tick)
			}
		}
	}
}

func TestStartupMovesForStartupSecondsAtAnyFrameRate(t *testing.T) {
	for _, ticksPerSecond := range []int{1, 24, 30, 60} {
		scene, _ := New("startup")
		var lastMoving, atEnd, later frame.Frame
		end := uint64(StartupSeconds * ticksPerSecond)

		for tick := range end {
			scene.Draw(&lastMoving, &Inputs{Tick: tick, TicksPerSecond: ticksPerSecond})
		}
		scene.Draw(&atEnd, &Inputs{Tick: end, TicksPerSecond: ticksPerSecond})
		scene.Draw(&later, &Inputs{Tick: end + 1000, TicksPerSecond: ticksPerSecond})

		if lastMoving.Equal(&atEnd) {
			t.Errorf("at %d ticks a second the animation ended before tick %d", ticksPerSecond, end)
		}
		if !atEnd.Equal(&later) {
			t.Errorf("at %d ticks a second the animation was still moving after tick %d", ticksPerSecond, end)
		}
	}
}

func asImage(picture *frame.Frame) *image.NRGBA {
	rendered := image.NewNRGBA(image.Rect(0, 0, frame.Width, frame.Height))
	for y := range frame.Height {
		for x := range frame.Width {
			pixel := picture.At(x, y)
			rendered.SetNRGBA(x, y, color.NRGBA{R: pixel.R, G: pixel.G, B: pixel.B, A: 255})
		}
	}
	return rendered
}

func writePNG(t *testing.T, path string, picture *frame.Frame) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, asImage(picture)); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func compareWithPNG(t *testing.T, path string, drawn *frame.Frame) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("%v (run the tests with -update to write the golden frames)", err)
	}
	defer file.Close()

	golden, err := png.Decode(file)
	if err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if size := golden.Bounds().Size(); size != image.Pt(frame.Width, frame.Height) {
		t.Fatalf("%s is %v, want %dx%d", path, size, frame.Width, frame.Height)
	}

	different := 0
	for y := range frame.Height {
		for x := range frame.Width {
			want := color.NRGBAModel.Convert(golden.At(x, y)).(color.NRGBA)
			got := drawn.At(x, y)
			if want == (color.NRGBA{R: got.R, G: got.G, B: got.B, A: 255}) {
				continue
			}
			if different == 0 {
				t.Errorf("pixel (%d,%d) is %v, %s has %v", x, y, got, path, want)
			}
			different++
		}
	}
	if different > 0 {
		t.Errorf("%d pixels differ from %s", different, path)
	}
}

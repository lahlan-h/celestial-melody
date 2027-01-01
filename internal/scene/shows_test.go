package scene

import (
	"fmt"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
)

// goldenMoments names the frames kept under testdata of every scene that shows something of the day.
var goldenMoments = []struct {
	scene    string
	fixtures []fixture
	ticks    []uint64
}{
	{"earth", earthMoments(), []uint64{4, 100}},
	{"forest", append(forestClockMoments(), forestAlone), []uint64{0, 100}},
	{"garden", goldenGardens(), []uint64{0, 1860}},
	{"photo", []fixture{photoPlain, photoClock, photoWeather, photoWhite, photoWidest, photoNoWeather, photoMissing}, []uint64{0}},
	{"now-playing", []fixture{playing, paused, noCover, nothingOn}, []uint64{0, 1, 23, 45}},
	{"rest", []fixture{nothingOn}, []uint64{0, 60, 582}},
	{"notice", []fixture{{"picture", Inputs{Notice: demoPhoto()}}, nothingOn}, []uint64{0}},
}

// drawMoment returns the frame a new scene shows the given number of ticks after its first.
func drawMoment(t *testing.T, name string, moment fixture, tick uint64) *frame.Frame {
	t.Helper()
	scene, err := New(name)
	if err != nil {
		t.Fatal(err)
	}
	// Unlike anything a scene draws, so a pixel the scene leaves unpainted shows in the comparison
	picture := &frame.Frame{}
	picture.Fill(frame.Color{R: 255, B: 255})
	scene.Draw(picture, moment.at(0))
	scene.Draw(picture, moment.at(tick))
	return picture
}

func TestShowsDrawTheirGoldenFrames(t *testing.T) {
	for _, golden := range goldenMoments {
		for _, moment := range golden.fixtures {
			for _, tick := range golden.ticks {
				name := fmt.Sprintf("%s-%s-%04d", golden.scene, moment.name, tick)
				t.Run(name, func(t *testing.T) {
					frametest.Golden(t, name, drawMoment(t, golden.scene, moment, tick))
				})
			}
		}
	}
}

func TestDrawingAMomentDoesNotAllocate(t *testing.T) {
	for _, golden := range goldenMoments {
		for _, moment := range golden.fixtures {
			t.Run(golden.scene+"-"+moment.name, func(t *testing.T) {
				var picture frame.Frame

				frametest.NoAllocations(t, 700, func() func() {
					scene, err := New(golden.scene)
					if err != nil {
						t.Fatal(err)
					}
					inputs := moment.at(0)
					return func() {
						scene.Draw(&picture, inputs)
						inputs.Tick++
					}
				})
			})
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	for _, golden := range goldenMoments {
		for _, moment := range golden.fixtures {
			b.Run(golden.scene+"/"+moment.name, func(b *testing.B) {
				scene, err := New(golden.scene)
				if err != nil {
					b.Fatal(err)
				}
				var picture frame.Frame
				inputs := moment.at(0)
				scene.Draw(&picture, inputs)

				for b.Loop() {
					inputs.Tick++
					scene.Draw(&picture, inputs)
				}
			})
		}
	}
}

func levelsApart(one, other frame.Color) int {
	apart := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return max(apart(one.R, other.R), apart(one.G, other.G), apart(one.B, other.B))
}

func TestTheOverlayShadesOnlyTheFootOfThePhoto(t *testing.T) {
	plain, overlaid := drawMoment(t, "photo", photoPlain, 0), drawMoment(t, "photo", photoWeather, 0)

	if !plain.Equal(photoPlain.inputs.Photo) {
		t.Error("without an overlay the photo is not shown as it is")
	}
	for y := range shadeTop {
		for x := range frame.Width {
			if plain.At(x, y) != overlaid.At(x, y) {
				t.Fatalf("the overlay changed pixel (%d,%d), above the shade", x, y)
			}
		}
	}
	for row := 1; row < len(photoLevels); row++ {
		if photoLevels[row] > photoLevels[row-1] {
			t.Errorf("the shade is lighter in row %d than above it", shadeTop+row)
		}
	}
}

// lightOf is how much light a colour gives off, out of 1. Contrast is a matter of light and not of levels: a
// level of 128 gives off a fifth of the light of 255.
func lightOf(color frame.Color) float64 {
	return 0.2126*lightOfLevel(float64(color.R)) + 0.7152*lightOfLevel(float64(color.G)) + 0.0722*lightOfLevel(float64(color.B))
}

func TestTheOverlayStandsOutFromAWhitePhoto(t *testing.T) {
	picture := drawMoment(t, "photo", photoWhite, 0)

	const wantTimes = 10
	written := map[frame.Color]int{}
	for y := range frame.Height {
		for x := range frame.Width {
			color := picture.At(x, y)
			if color != timeColor && color != overlayTemperatureColor {
				continue
			}
			written[color]++
			for _, beside := range [][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				behind := picture.At(beside[0], beside[1])
				if behind != color && lightOf(color) < wantTimes*lightOf(behind) {
					t.Fatalf("lettering at (%d,%d) is %v, and beside it is %v", x, y, color, behind)
				}
			}
		}
	}
	if written[timeColor] == 0 || written[overlayTemperatureColor] == 0 {
		t.Fatalf("the overlay has no time or no temperature: %v", written)
	}
}

func TestTheOverlayHasRoomForTheLongestTimeAndTemperature(t *testing.T) {
	timeEnd := 0
	for minute := range 24 * 60 {
		for _, twentyFourHour := range []bool{false, true} {
			written := writeTime(minute/60, minute%60, twentyFourHour)
			timeEnd = max(timeEnd, overlayEdge+written.largeWidth())
		}
	}
	for degrees := -60; degrees <= 130; degrees++ {
		written := writeTemperature(float64(degrees), false)
		signLeft := frame.Width - overlayEdge - largeFace.width(written.text()) - overlayGap - SignSize
		if signLeft < timeEnd+overlayGap {
			t.Errorf("at %s the sign begins in column %d, and the time may end in %d", written.text(), signLeft, timeEnd)
		}
	}
}

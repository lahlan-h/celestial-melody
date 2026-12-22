package scene

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// goldenMoments names the frames kept under testdata of every scene that shows something of the day.
var goldenMoments = []struct {
	scene    string
	fixtures []fixture
	ticks    []uint64
}{
	{"clock-weather", []fixture{morningClear, nightRain, fahrenheit, freezing, storm, noWeather, notSynced,
		notSyncedNoWeather}, []uint64{0, 5, 61}},
	{"clock", []fixture{morningClear, nightRain, notSynced}, []uint64{0}},
	{"weather", []fixture{morningClear, nightRain, fahrenheit, storm, noWeather}, []uint64{0, 62}},
	{"quote", []fixture{quoteShort, quoteMiddle, quoteLong, nothingOn}, []uint64{0, 90, 240, 420, 3000}},
	{"sun", []fixture{morningClear, nightRain, noWeather, notSynced}, []uint64{0}},
	{"photo", []fixture{photoPlain, photoClock, photoWeather, photoWhite, photoMissing}, []uint64{0}},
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
					path := filepath.Join("testdata", name+".png")
					drawn := drawMoment(t, golden.scene, moment, tick)
					if *update {
						writePNG(t, path, drawn)
						return
					}
					compareWithPNG(t, path, drawn)
				})
			}
		}
	}
}

func TestDrawingAMomentDoesNotAllocate(t *testing.T) {
	for _, golden := range goldenMoments {
		for _, moment := range golden.fixtures {
			t.Run(golden.scene+"-"+moment.name, func(t *testing.T) {
				scene, err := New(golden.scene)
				if err != nil {
					t.Fatal(err)
				}
				var picture frame.Frame
				inputs := moment.at(0)

				allocations := testing.AllocsPerRun(700, func() {
					scene.Draw(&picture, inputs)
					if finite, ok := scene.(Finite); ok {
						finite.Done(inputs)
					}
					inputs.Tick++
				})

				if allocations != 0 {
					t.Fatalf("Draw allocated %v times a frame, want 0", allocations)
				}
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

func TestTheTimeIsWrittenAsTheOwnerReadsIt(t *testing.T) {
	cases := []struct {
		hour, minute   int
		twentyFourHour bool
		want           string
	}{
		{0, 5, false, "12:05"},
		{0, 5, true, "00:05"},
		{9, 41, false, "9:41"},
		{9, 41, true, "09:41"},
		{12, 0, false, "12:00"},
		{13, 9, false, "1:09"},
		{13, 9, true, "13:09"},
		{23, 59, false, "11:59"},
		{23, 59, true, "23:59"},
	}
	for _, test := range cases {
		if got := string(appendTime(nil, at(test.hour, test.minute), true, test.twentyFourHour)); got != test.want {
			t.Errorf("%02d:%02d is written %q, want %q", test.hour, test.minute, got, test.want)
		}
	}
	if got := string(appendTime(nil, at(9, 41), false, false)); got != "--:--" {
		t.Errorf("a time that is not known is written %q, want dashes", got)
	}
}

func TestTemperaturesAreWholeDegreesOfTheOwnersUnit(t *testing.T) {
	cases := []struct {
		celsius    float64
		fahrenheit bool
		want       string
	}{
		{21.4, false, "21"},
		{21.5, false, "22"},
		{-0.4, false, "0"},
		{-12.6, false, "-13"},
		{0, true, "32"},
		{40, true, "104"},
		{-40, true, "-40"},
	}
	for _, test := range cases {
		if got := string(appendTemperature(nil, test.celsius, test.fahrenheit)); got != test.want {
			t.Errorf("%v Celsius (Fahrenheit %v) is written %q, want %q",
				test.celsius, test.fahrenheit, got, test.want)
		}
	}
}

func TestTheGreetingFollowsTheHourAndDoesNotGuess(t *testing.T) {
	cases := []struct {
		hour int
		want string
	}{
		{0, "night"}, {4, "night"}, {5, "morning"}, {11, "morning"}, {12, "afternoon"}, {17, "afternoon"},
		{18, "evening"}, {21, "evening"}, {22, "night"},
	}
	for _, test := range cases {
		first, second := greeting(&Inputs{Now: at(test.hour, 0), ClockSynced: true})
		if first != "Good" || second != test.want {
			t.Errorf("at %d the greeting is %q %q, want Good %s", test.hour, first, second, test.want)
		}
	}
	if first, _ := greeting(&Inputs{Now: at(9, 0)}); first != "Hello" {
		t.Errorf("before the clock is set the greeting is %q, want one without a time of day", first)
	}
}

func TestEveryLineOfTextFitsThePanel(t *testing.T) {
	lines := []string{settingClockText, "Wednesday", "30 September", "30 November", "Wed 30 Nov"}
	for _, condition := range sky.All() {
		words := conditionWords[condition]
		if words == "" {
			t.Errorf("%v has no words", condition)
		}
		lines = append(lines, words)
	}
	for _, line := range lines {
		if inked := font.Reading.Width(line) - font.Gap; inked > frame.Width-2 {
			t.Errorf("%q is %d pixels wide", line, inked)
		}
	}
}

func TestEveryMinuteOfTheDayHasItsColours(t *testing.T) {
	lastTop, lastBottom := skyColors(at(23, 59))
	for minute := range 24 * 60 {
		top, bottom := skyColors(at(minute/60, minute%60))
		for _, pair := range [][2]frame.Color{{lastTop, top}, {lastBottom, bottom}} {
			if levelsApart(pair[0], pair[1]) > 4 {
				t.Fatalf("at %02d:%02d the colour jumps from %v to %v", minute/60, minute%60, pair[0], pair[1])
			}
		}
		lastTop, lastBottom = top, bottom
	}
}

func levelsApart(one, other frame.Color) int {
	apart := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	return max(apart(one.R, other.R), apart(one.G, other.G), apart(one.B, other.B))
}

func TestThePhotoIsUntouchedAwayFromTheOverlay(t *testing.T) {
	plain, overlaid := drawMoment(t, "photo", photoPlain, 0), drawMoment(t, "photo", photoWeather, 0)

	if !plain.Equal(photoPlain.inputs.Photo) {
		t.Error("without an overlay the photo is not shown as it is")
	}
	changed := 0
	for y := range frame.Height {
		for x := range frame.Width {
			if plain.At(x, y) == overlaid.At(x, y) {
				continue
			}
			changed++
			if y < shadeTop {
				t.Fatalf("the overlay changed pixel (%d,%d), above its corner", x, y)
			}
		}
	}
	if share := float64(changed) / (frame.Width * frame.Height); share == 0 || share > 0.12 {
		t.Errorf("the overlay covers %.0f%% of the photo, want a little of it", share*100)
	}
}

func TestTheOverlayStandsOutFromAWhitePhoto(t *testing.T) {
	picture := drawMoment(t, "photo", photoWhite, 0)

	for y := range frame.Height {
		for x := range frame.Width {
			if picture.At(x, y) != overlayColor {
				continue
			}
			for _, beside := range [][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				if picture.At(beside[0], beside[1]) == white {
					t.Fatalf("lettering at (%d,%d) touches the unshaded photo", x, y)
				}
			}
		}
	}
}

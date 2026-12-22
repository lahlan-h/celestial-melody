package scene

import (
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

func TestEveryIconStaysInsideItsSquareAndShowsAtEveryTick(t *testing.T) {
	const left, top = 20, 20
	for _, condition := range sky.All() {
		for _, isDay := range []bool{true, false} {
			for tick := range uint64(700) {
				var picture frame.Frame
				WeatherIcon(condition, isDay, tick, &picture, left, top)

				lit := 0
				for y := range frame.Height {
					for x := range frame.Width {
						if picture.At(x, y) == (frame.Color{}) {
							continue
						}
						lit++
						if x < left || x >= left+IconSize || y < top || y >= top+IconSize {
							t.Fatalf("%v at tick %d lights (%d,%d), outside its square",
								condition, tick, x-left, y-top)
						}
					}
				}
				if lit < 50 {
					t.Fatalf("%v at tick %d lights only %d pixels", condition, tick, lit)
				}
			}
		}
	}
}

func TestEveryIconMovesAndIsUnlikeTheOthers(t *testing.T) {
	seen := map[frame.Frame]string{}
	for _, condition := range sky.All() {
		var first frame.Frame
		WeatherIcon(condition, true, 0, &first, 0, 0)
		if other, taken := seen[first]; taken {
			t.Errorf("%v is drawn the same as %s", condition, other)
		}
		seen[first] = condition.String()

		moved := false
		for tick := uint64(1); tick < 240; tick++ {
			var later frame.Frame
			WeatherIcon(condition, true, tick, &later, 0, 0)
			moved = moved || !later.Equal(&first)
		}
		if !moved {
			t.Errorf("%v never moves", condition)
		}
	}
}

func TestOnlyWhatShowsTheSkyDiffersByNight(t *testing.T) {
	for _, condition := range sky.All() {
		var day, night frame.Frame
		WeatherIcon(condition, true, 0, &day, 0, 0)
		WeatherIcon(condition, false, 0, &night, 0, 0)

		showsTheSky := condition == sky.Clear || condition == sky.PartlyCloudy
		if differs := !day.Equal(&night); differs != showsTheSky {
			t.Errorf("%v differs by night: %v, want %v", condition, differs, showsTheSky)
		}
	}
}

func TestSpritesAreRectanglesOfKnownColours(t *testing.T) {
	sprites := map[string]sprite{
		"sunDisc": sunDisc, "sunRays0": sunRays[0], "sunRays1": sunRays[1], "moon": moon,
		"largeStar": largeStar, "smallStar": smallStar, "smallSun": smallSun, "smallMoon": smallMoon,
		"cloud": cloud, "darkCloud": darkCloud, "farCloud": farCloud, "lightning": lightning,
		"glanceSun": glanceSun, "glanceMoon": glanceMoon, "glanceCloud": glanceCloud, "glanceFog": glanceFog,
		"glancePartlyCloudyDay": glancePartlyCloudyDay, "glancePartlyCloudyNight": glancePartlyCloudyNight,
		"glanceRain": glanceRain, "glanceSnow": glanceSnow, "glanceStorm": glanceStorm,
	}
	for name, art := range sprites {
		for row, pixels := range art {
			if len(pixels) != len(art[0]) {
				t.Errorf("row %d of %s is %d wide, want %d", row, name, len(pixels), len(art[0]))
			}
			for _, pixel := range pixels {
				if pixel != '.' && pixel != 'k' && iconPalette[pixel] == (frame.Color{}) {
					t.Errorf("%s holds %q, which has no colour", name, pixel)
				}
			}
		}
	}
}

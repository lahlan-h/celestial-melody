package scene

import (
	"math"
	"slices"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// earthMoments are every kind of weather by day and by night, and then what is extreme or not known.
func earthMoments() []fixture {
	var moments []fixture
	for _, condition := range sky.All() {
		moments = append(moments,
			fixture{condition.String() + "-day", Inputs{Now: at(10, 24), ClockSynced: true,
				Weather: weatherOf(condition, true, 24.3, 31, 17)}},
			fixture{condition.String() + "-night", Inputs{Now: at(23, 12), ClockSynced: true,
				Weather: weatherOf(condition, false, 9.3, 12, 7)}})
	}
	return append(moments, freezing, noWeather, notSynced, notSyncedNoWeather,
		fixture{"heat", Inputs{Now: at(15, 0), ClockSynced: true, Fahrenheit: true,
			Weather: weatherOf(sky.Drizzle, true, 42.2, 43, 26)}},
		fixture{"no-weather-late", Inputs{Now: at(22, 48), ClockSynced: true}})
}

var lighthouses = map[string]earthPlace{
	"Green Cape": {150.0493, -37.2614}, "Cape Byron": {153.6364, -28.63854}, "Nobbys Head": {151.7984, -32.9185},
	"Smoky Cape": {153.0877, -30.9230}, "Clarence River": {153.3639, -29.4324}, "Warden Head": {150.4909, -35.3655},
	"Macquarie": {151.2851, -33.8539}, "Cape Don": {131.76515, -11.30786}, "Cape Hotham": {131.28946, -12.04644},
	"Emery Point": {130.81555, -12.45382}, "Bustard Head": {151.7644, -24.0223}, "Caloundra": {153.1374, -26.8015},
	"Cape Bowling Green": {147.4256, -19.3262}, "Cape Capricorn": {151.2361, -23.4863}, "Cape Cleveland": {147.0154, -19.1829},
	"Grassy Hill": {145.2553, -15.4606}, "Double Island Point": {153.1907, -25.9362}, "Eborac Island": {142.533649, -10.682116},
	"Sandy Cape": {153.2086, -24.7299}, "Cape Banks": {140.3763, -37.8980}, "Cape Jaffa": {139.8462, -36.8359},
	"Cape Jervis": {138.0945, -35.6037}, "Cape Spencer": {136.8827, -35.2988}, "Point Lowly": {137.7853, -32.9996},
	"Cape Northumberland": {140.6674, -38.0563}, "Split Point": {144.1044, -38.4680}, "Cape Liptrap": {145.9167, -38.9021},
	"Cape Nelson": {141.5423, -38.4310}, "Cape Otway": {143.5118, -38.8568}, "Cape Schanck": {144.8862, -38.4927},
	"Point Hicks": {149.2753, -37.8018}, "Wilsons Promontory": {146.4242, -39.1299}, "Fremantle": {115.7245, -32.0538},
	"Bunbury": {115.6330, -33.3191}, "Cape Bossut": {121.6227, -18.7137}, "Cape Leeuwin": {115.1362, -34.3750},
	"Cape Leveque": {122.9282, -16.3949}, "Cape Naturaliste": {115.01889, -33.53750}, "Carnarvon": {113.6309, -24.8760},
	"Cave Point": {117.8990, -35.1202}, "Gantheaume Point": {122.1775, -17.9741}, "Point Moore": {114.5793, -28.7827},
	"Guilderton": {115.4921, -31.3394}, "North West Cape": {114.1534, -21.8156}, "Point Cloates": {113.6808, -22.7090},
	"Quobba Point": {113.4181, -24.4797},
	"Cape Sorell":  {145.1693, -42.1978}, "Eddystone Point": {148.3478, -40.9931}, "Cape Tourville": {148.3427, -42.1226},
	"Low Head": {146.7889, -41.0553}, "Mersey Bluff": {146.3554, -41.1587}, "Tasman Island": {148.0051, -43.2395},
	"Cape Sandy, Tasmania": {144.7484, -41.4217}, "West Point": {144.6139, -40.9428}, "Highfield": {145.2985, -40.7663},
}

func TestLighthousesStandOnTheCoast(t *testing.T) {
	sum := 0.0
	for name, light := range lighthouses {
		x, y, facing := project(light)
		if facing <= 0 {
			t.Errorf("%s is out of sight", name)
		}
		nearest := math.Inf(1)
		for _, coast := range [][]earthPlace{mainland, tasmania} {
			for index, from := range coast {
				fromX, fromY, _ := project(from)
				toX, toY, _ := project(coast[(index+1)%len(coast)])
				acrossX, acrossY := toX-fromX, toY-fromY
				along := ((x-fromX)*acrossX + (y-fromY)*acrossY) / (acrossX*acrossX + acrossY*acrossY)
				along = min(1, max(0, along))
				nearest = min(nearest, math.Hypot(x-fromX-along*acrossX, y-fromY-along*acrossY))
			}
		}
		sum += nearest
		if nearest > 0.5 {
			t.Errorf("%s is %.2f LEDs from the coast", name, nearest)
		}
	}
	t.Logf("%d lighthouses, on average %.3f LEDs from the coast", len(lighthouses), sum/float64(len(lighthouses)))
}

func TestInlandTownsAreOnLand(t *testing.T) {
	for name, town := range map[string]earthPlace{
		"Alice Springs": {133.88, -23.7}, "Broken Hill": {141.45, -31.95}, "Canberra": {149.13, -35.3},
		"Kalgoorlie": {121.47, -30.75},
	} {
		if !town.isInside(mainland) {
			t.Errorf("%s is at sea", name)
		}
	}
}

func TestAPlaceComesBackFromItsPositionOnThePanel(t *testing.T) {
	for _, known := range []earthPlace{{133.9, -23.7}, {115, -34}, {153, -28}, {147, -42}, {141, -5}} {
		x, y, _ := project(known)
		back := unproject(x, y)
		if math.Hypot(back.longitude-known.longitude, back.latitude-known.latitude) > 1e-6 {
			t.Errorf("%v came back as %v", known, back)
		}
	}
}

// From right above it the continent is 1.26 times as wide as it is tall.
func TestAustraliaIsNotSquashedAndIsAllOnThePanel(t *testing.T) {
	left, right, top, bottom := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, known := range mainland {
		x, y, _ := project(known)
		left, right, top, bottom = min(left, x), max(right, x), min(top, y), max(bottom, y)
	}
	_, tipOfCapeYork, _ := project(earthPlace{142.53, -10.69})
	_, headOfTheGulf, _ := project(earthPlace{140.8, -17.6})
	_, footOfTasmania, _ := project(earthPlace{146.8, -43.64})
	if shape := (right - left) / (bottom - top); shape > 1.4 {
		t.Errorf("the continent is %.2f times as wide as it is tall", shape)
	}
	if depth := headOfTheGulf - tipOfCapeYork; depth < 4 {
		t.Errorf("the Gulf of Carpentaria is %.1f LEDs deep, too few to be seen as one", depth)
	}
	if left < 0 || right > frame.Width-1 || footOfTasmania > frame.Height-1 {
		t.Errorf("Australia reaches from column %.1f to %.1f and down to row %.1f", left, right, footOfTasmania)
	}
}

func TestTheWeatherLineHasRoomWhateverItSays(t *testing.T) {
	// The dark columns between a word and what stands beside it are more than between the letters of a word
	const wantGap = 3
	for _, condition := range sky.All() {
		for _, isDay := range []bool{true, false} {
			for degrees := -40; degrees <= 130; degrees++ {
				inputs := Inputs{Weather: weatherOf(condition, isDay, float64(degrees), 0, 0)}
				var picture frame.Frame
				drawWeatherLine(&picture, &inputs)

				first, last := frame.Width, 0
				for x := range frame.Width {
					for y := range TextHeight {
						if picture.At(x, y) == timeColor {
							first, last = min(first, x), max(last, x)
						}
					}
				}
				if first > last {
					t.Fatalf("%v is not written", condition)
				}
				for x := first - wantGap; x <= last+wantGap; x++ {
					for y := range TextHeight {
						if color := picture.At(x, y); color != (frame.Color{}) && color != timeColor {
							t.Fatalf("%v at %d° has something in column %d, beside a word from %d to %d",
								condition, degrees, x, first, last)
						}
					}
				}
			}
		}
	}
}

// withoutStars is the page as it would be under a sky with no stars in it.
func withoutStars(t *testing.T) *earth {
	t.Helper()
	made := mustMake(t, "earth").(*earth)
	starless := *made.earthStill
	starless.stars = nil
	made.earthStill = &starless
	return made
}

// Every lit LED of a star has two dark ones between it and anything else, or it would be read as a full stop.
func TestAStarCrowdsNothingThatThePageShows(t *testing.T) {
	bare := withoutStars(t)
	for _, moment := range earthMoments() {
		for tick := uint64(0); tick < 600; tick += 7 {
			inputs := moment.inputs
			inputs.TicksPerSecond, inputs.Tick = testTicksPerSecond, tick
			var with, without frame.Frame
			mustMake(t, "earth").Draw(&with, &inputs)
			bare.Draw(&without, &inputs)
			for y := range frame.Height {
				for x := range frame.Width {
					if with.At(x, y) == without.At(x, y) {
						continue
					}
					if without.At(x, y) != (frame.Color{}) {
						t.Fatalf("%s: a star shines through what is at (%d,%d)", moment.name, x, y)
					}
					for nearY := y - 2; nearY <= y+2; nearY++ {
						for nearX := x - 2; nearX <= x+2; nearX++ {
							if without.At(nearX, nearY) != (frame.Color{}) {
								t.Fatalf("%s: a star at (%d,%d) crowds what the page shows", moment.name, x, y)
							}
						}
					}
				}
			}
		}
	}
}

// The owner asked for stars over the whole page: none of the sky is kept empty for the lettering's sake.
func TestTheStarsRunUpToTheTopOfThePage(t *testing.T) {
	for _, moment := range earthMoments() {
		picture := drawMoment(t, "earth", moment, 0)
		bare := withoutStars(t)
		inputs := moment.inputs
		inputs.TicksPerSecond = testTicksPerSecond
		var without frame.Frame
		bare.Draw(&without, &inputs)
		stars := 0
		for y := range WidgetHeight + 2 {
			for x := range frame.Width {
				// Where isWritten keeps a visitor out is where the stars used to be kept out as well
				if isWritten(x, y) && picture.At(x, y) != without.At(x, y) {
					stars++
				}
			}
		}
		if stars == 0 {
			t.Errorf("%s: no star among the lettering along the top", moment.name)
		}
	}
}

// A star that came and went as the rain fell past it would flicker.
func TestAStarIsThereAllTheTimeOrNotAtAll(t *testing.T) {
	for _, moment := range earthMoments() {
		made := mustMake(t, "earth").(*earth)
		shown := make([]int, len(made.stars))
		const frames = 300
		for tick := range uint64(frames) {
			inputs := moment.inputs
			inputs.TicksPerSecond, inputs.Tick = testTicksPerSecond, tick
			var picture frame.Frame
			withoutStars(t).Draw(&picture, &inputs)
			for index, star := range made.stars {
				if isDarkAround(&picture, star.x, star.y, star.reach()) {
					shown[index]++
				}
			}
		}
		for index, count := range shown {
			if count != 0 && count != frames {
				star := made.stars[index]
				t.Errorf("%s: the star at (%d,%d) shows in %d of %d frames", moment.name, star.x, star.y, count, frames)
			}
		}
	}
}

func TestNoStarShinesThroughTheEarth(t *testing.T) {
	made := newEarth().(*earth)
	var stars frame.Frame
	for tick := range uint64(300) {
		made.drawStars(&stars, tick)
	}
	for _, pixel := range made.globe {
		if stars.At(int(pixel.x), int(pixel.y)) != (frame.Color{}) {
			t.Fatalf("a star shines through the Earth at (%d,%d)", pixel.x, pixel.y)
		}
	}
}

func TestWithoutWeatherTheLightFollowsTheClockAndIsDayUntilItIsSet(t *testing.T) {
	made := newEarth().(*earth)
	middle := made.globe[slices.IndexFunc(made.globe, func(pixel globePixel) bool { return pixel.x == 32 && pixel.y == 40 })]
	for _, test := range []struct {
		name  string
		in    Inputs
		isDay bool
	}{
		{"dawn", Inputs{Now: at(6, 0), ClockSynced: true}, true}, {"dusk", Inputs{Now: at(18, 0), ClockSynced: true}, false},
		{"before dawn", Inputs{Now: at(5, 59), ClockSynced: true}, false}, {"clock not set", Inputs{Now: at(2, 0)}, true},
	} {
		var picture frame.Frame
		made.Draw(&picture, fixture{test.name, test.in}.at(0))
		want := middle.night
		if test.isDay {
			want = middle.day
		}
		if got := picture.At(32, 40); got != want {
			t.Errorf("%s: the red centre is %v, want %v", test.name, got, want)
		}
	}
}

// The clouds pass over the edge of their map, and come round to its beginning after some eight minutes.
func TestCloudsNeverJump(t *testing.T) {
	const wholeDrift = cloudColumns * stepsPerCloudCell
	moment := fixture{"cloudy", Inputs{Weather: weatherOf(sky.Cloudy, true, 20, 25, 15)}}
	made := newEarth().(*earth)
	var before, now frame.Frame
	for tick := uint64(wholeDrift - 2*stepsPerCloudCell); tick < wholeDrift+2*stepsPerCloudCell; tick++ {
		made.Draw(&now, moment.at(tick))
		if tick > wholeDrift-2*stepsPerCloudCell {
			for _, pixel := range made.globe {
				x, y := int(pixel.x), int(pixel.y)
				if apart := levelsApart(before.At(x, y), now.At(x, y)); apart > 8 {
					t.Fatalf("at tick %d the cloud at (%d,%d) jumps by %d levels", tick, x, y, apart)
				}
			}
		}
		before = now
	}
}

func TestTheEarthLooksTheSameAtAnyFrameRate(t *testing.T) {
	for _, moment := range earthMoments() {
		made := newEarth()
		var picture, doubled frame.Frame
		for tick := range uint64(300) {
			made.Draw(&picture, moment.at(tick))
			for half := range uint64(2) {
				inputs := moment.at(tick*2 + half)
				inputs.TicksPerSecond = testTicksPerSecond * 2
				if made.Draw(&doubled, inputs); !doubled.Equal(&picture) {
					t.Fatalf("%s: at 60 frames a second step %d is another picture", moment.name, tick)
				}
			}
		}
	}
}

// Every scene stays under 40% of full white and brightens no more than three times in any second.
func TestTheEarthIsNeitherTooBrightNorFlashing(t *testing.T) {
	// Lightning is over a small part of the panel, so a brightening is as little as a two-hundredth of full white
	const swing, brightest = 0.005, 0.4
	for _, moment := range earthMoments() {
		made := newEarth()
		var picture frame.Frame
		highest, isRising, extreme := 0.0, false, 1.0
		var brightenings []uint64
		const seconds = 20
		for tick := range uint64(seconds * testTicksPerSecond) {
			made.Draw(&picture, moment.at(tick))
			sum := 0
			for _, level := range picture.Pix {
				sum += int(level)
			}
			mean := float64(sum) / float64(len(picture.Pix)) / 255
			highest = max(highest, mean)
			if (mean > extreme) == isRising {
				extreme = mean
			} else if math.Abs(mean-extreme) > swing {
				isRising, extreme = !isRising, mean
				if isRising {
					brightenings = append(brightenings, tick)
				}
			}
		}
		if highest > brightest {
			t.Errorf("%s reaches %.0f%% of full white", moment.name, highest*100)
		}
		for index := 3; index < len(brightenings); index++ {
			if brightenings[index]-brightenings[index-3] < testTicksPerSecond {
				t.Errorf("%s brightens four times in the second after tick %d", moment.name, brightenings[index-3])
				break
			}
		}
		if moment.inputs.Weather != nil && moment.inputs.Weather.Condition == sky.Thunderstorm && len(brightenings) == 0 {
			t.Errorf("%s: the lightning is too faint for this test to count", moment.name)
		}
	}
}

// Working out the map is the slow part, which the display must not wait for: see newEarth.
func BenchmarkPaintingTheGlobe(b *testing.B) {
	for b.Loop() {
		paintGlobe()
	}
}

func TestTheMapIsDrawnOnlyOnce(t *testing.T) {
	first, again := mustMake(t, "earth").(*earth), mustMake(t, "earth").(*earth)
	// Two pointers are equal only when they are one map
	if again.earthStill != first.earthStill {
		t.Error("asked for again, the earth is worked out anew, for which the picture would stop")
	}
	if again.visits == first.visits {
		t.Error("two earths share their visitors, so a picture drawn for the dashboard would end a visit on the panel")
	}
}

// WorkOutTheEarth is what the scene does before it is first drawn, for the test of the whole render loop.
func WorkOutTheEarth() { paintGlobe(); newCloudMap() }

package scene

import (
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// earth is the weather over Australia, seen from space: the globe in the lower half, and above it the stars,
// with the temperature, the weather in a word, and its sign.
type earth struct {
	*earthStill
	// starlight is the stars alone as the last frame had them. They only set the scene, so a visitor passes in
	// front of them.
	starlight frame.Frame
	visits    *visits
}

// earthStill is what is the same in every frame, and for every earth that is shown.
type earthStill struct {
	globe  []globePixel
	clouds *cloudMap
	flakes [flakeCount]flake
	stars  []earthStar
}

// paintedEarth draws the map once and hands out the same one from then on: working out the ground under every
// LED takes longer than the display has between two frames.
var paintedEarth = sync.OnceValue(func() *earthStill {
	return &earthStill{globe: paintGlobe(), clouds: newCloudMap(), flakes: scatterFlakes(), stars: scatterEarthStars()}
})

// earthSky is where a visitor may cross: under the widgets of the corners, with two dark rows between, and down
// to where the globe reaches the sides of the panel. In the middle the globe rises to the row globeTop and hides
// what is lower.
var earthSky = skyBand{top: WidgetHeight + 2, bottom: 31}

func newEarth() Scene {
	made := &earth{earthStill: paintedEarth()}
	made.visits = newVisits(earthPage, earthSky, &made.starlight)
	return made
}

func (s *earth) Draw(f *frame.Frame, in *Inputs) {
	step := stepsIn(in.Tick, in)
	f.Clear()
	if in.Weather == nil {
		// Whether it is day is only a guess from the clock, and nothing but the light depends on it
		isDay := !in.ClockSynced || in.Now.Hour() >= 6 && in.Now.Hour() < 18
		s.drawGlobe(f, step, isDay, &covers[sky.Clear])
		drawTimeWithoutWeather(f, in)
		s.drawStars(f, step)
		return
	}

	condition := in.Weather.Condition
	s.drawGlobe(f, step, in.Weather.IsDay, &covers[condition])
	if condition == sky.Thunderstorm {
		drawLightning(f, step)
	}
	s.drawShower(f, step, showers[condition])
	s.drawFlakes(f, step, flakesFalling[condition])
	drawWeatherLine(f, in)
	// Under the temperature, as the second line of a widget
	DrawText(f, 0, secondLine, in.Weather.Ahead, aheadColor)
	s.drawStars(f, step)
	s.visits.draw(f, in)
}

func (s *earth) drawGlobe(f *frame.Frame, step uint64, isDay bool, clouds *cover) {
	cloudColor := clouds.color
	if !isDay {
		cloudColor = scaled(cloudColor, 126)
	}
	drift := int(step % (cloudColumns * stepsPerCloudCell) * 256 / stepsPerCloudCell)
	for index := range s.globe {
		pixel := &s.globe[index]
		shown := pixel.night
		if isDay {
			shown = scaled(pixel.day, 256-(256-clouds.daylight)*pixel.inland>>8)
		}
		if clouds.slope > 0 {
			thick := max(0, s.clouds.at(pixel.cloudU-drift, pixel.cloudV)-clouds.from)*clouds.slope +
				clouds.closing*pixel.inland>>8
			hidden := min(thick, clouds.thickest) * (256 - pixel.haze) >> 8
			if !isDay {
				// The land and its lights show through, where by day its colours do
				hidden = hidden * 3 / 4
			}
			shown.R = underCloud(shown.R, cloudColor.R, pixel.sunlight, hidden)
			shown.G = underCloud(shown.G, cloudColor.G, pixel.sunlight, hidden)
			shown.B = underCloud(shown.B, cloudColor.B, pixel.sunlight, hidden)
		}
		if pixel.filled < 256 {
			shown = scaled(shown, pixel.filled)
		}
		f.Set(int(pixel.x), int(pixel.y), shown)
	}
}

// underCloud is one channel of the ground with a cloud over it that hides so much of it.
func underCloud(ground, cloud uint8, sunlight, hidden int) uint8 {
	return uint8((int(ground)*(256-hidden) + int(cloud)*sunlight>>8*hidden) >> 8)
}

// earthStar is a star above the globe, which twinkles at a pace of its own.
type earthStar struct {
	x, y           int
	color          frame.Color
	period, begins int
	isLarge        bool
}

const (
	earthStarCount = 56
	largeStarCount = 9
	lowestStarRow  = 38
)

func scatterEarthStars() []earthStar {
	random := dice(41)
	stars := make([]earthStar, 0, earthStarCount)
	for len(stars) < earthStarCount {
		x := 1 + int(float64(random.roll())*(frame.Width-2))
		y := 1 + int(float64(random.roll())*lowestStarRow)
		if math.Hypot(float64(x)-globeX, float64(y)-globeY) < globeRadius+2.5 {
			continue
		}
		isLarge := len(stars) < largeStarCount
		apart := 4.0
		if isLarge {
			apart = 9
		}
		if isCrowded(stars, x, y, apart) {
			continue
		}
		color := starColor
		if len(stars)%3 == 0 {
			color = frame.Color{R: 255, G: 236, B: 208}
		}
		stars = append(stars, earthStar{x: x, y: y, color: color, isLarge: isLarge,
			period: 110 + int(float64(random.roll())*130), begins: int(float64(random.roll()) * 240)})
	}
	return stars
}

func isCrowded(stars []earthStar, x, y int, apart float64) bool {
	for _, other := range stars {
		if math.Hypot(float64(x-other.x), float64(y-other.y)) < apart {
			return true
		}
	}
	return false
}

// drawStars draws the stars over the whole sky, behind everything else that the page has drawn by now: a star
// shows only where it crowds nothing, and it is drawn whole or not at all. What it draws is kept as starlight.
func (s *earth) drawStars(f *frame.Frame, step uint64) {
	s.starlight.Clear()
	for index := range s.stars {
		star := &s.stars[index]
		if !isDarkAround(f, star.x, star.y, star.reach()) {
			continue
		}
		shine := breath(step+uint64(star.begins), star.period)
		s.light(f, star.x, star.y, scaled(star.color, 60+int(170*shine)))
		if star.isLarge && shine > 0.3 {
			arm := scaled(star.color, int(130*shine)-14)
			s.light(f, star.x-1, star.y, arm)
			s.light(f, star.x+1, star.y, arm)
			s.light(f, star.x, star.y-1, arm)
			s.light(f, star.x, star.y+1, arm)
		}
	}
}

// light colours an LED of a star, on the page and in the starlight.
func (s *earth) light(f *frame.Frame, x, y int, c frame.Color) {
	f.Set(x, y, c)
	s.starlight.Set(x, y, c)
}

// reach is how far from its heart a star needs the sky dark: two LEDs beyond itself, because a dot with only one
// dark LED between it and a word is read as that word's full stop.
func (s *earthStar) reach() int {
	if s.isLarge {
		return 3
	}
	return 2
}

// isDarkAround reports whether nothing is lit at a place or within reach of it.
func isDarkAround(f *frame.Frame, x, y, reach int) bool {
	for nearY := y - reach; nearY <= y+reach; nearY++ {
		for nearX := x - reach; nearX <= x+reach; nearX++ {
			if f.At(nearX, nearY) != (frame.Color{}) {
				return false
			}
		}
	}
	return true
}

// aheadColor is for how far ahead a forecast is, which must not be taken for part of the weather now.
var aheadColor = frame.Color{R: 255, G: 186, B: 40}

// earthWords is the weather in a word short enough to stand between the temperature and the sign.
var earthWords = [len(covers)]string{
	sky.Clear: "CLEAR", sky.PartlyCloudy: "FAIR", sky.Cloudy: "CLOUDY", sky.Fog: "FOG", sky.Drizzle: "DRIZZLE",
	sky.Rain: "RAIN", sky.HeavyRain: "POURING", sky.Sleet: "SLEET", sky.Snow: "SNOW", sky.Thunderstorm: "STORM",
}

// drawWeatherLine writes along the top of the sky: the temperature, the weather in a word, and its sign.
func drawWeatherLine(f *frame.Frame, in *Inputs) {
	drawWidget(f, topLeft, WidgetTemperature, in)
	drawWidget(f, topRight, WidgetWeather, in)

	// In the middle of what the corners leave, which is not always the middle of the panel
	word := earthWords[in.Weather.Condition]
	temperature := writeTemperature(in.Weather.Temperature, in.Fahrenheit)
	left := TextWidth(temperature.text())
	right := frame.Width - signReach(signOf(in.Weather.Condition, in.Weather.IsDay))
	DrawText(f, (left+right-TextWidth(word)+1)/2, 0, word, timeColor)
}

// signReach is how far a sign in the right corner reaches into the row of the word beside it. Some are narrower
// there than lower down.
func signReach(sign *stamp) int {
	reach := 0
	for _, pixel := range sign.pixels {
		if pixel.y < TextHeight {
			reach = max(reach, sign.width-int(pixel.x))
		}
	}
	return reach
}

// drawTimeWithoutWeather shows the one thing that is known, large, and why there is nothing else.
func drawTimeWithoutWeather(f *frame.Frame, in *Inputs) {
	now := timeNow(in)
	now.drawLarge(f, (frame.Width-now.largeWidth()+1)/2, 0, timeColor)

	const reason = "NO WEATHER"
	DrawText(f, (frame.Width-TextWidth(reason)+1)/2, largeHeight+2, reason, widgetColor)
}

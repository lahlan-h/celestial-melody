package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// The map of clouds, whose edges meet. Its sizes are powers of two, so that a position on it wraps with a mask.
const (
	cloudColumns = 128
	cloudRows    = 64
	// stepsPerCloudCell is how long the clouds take to drift one cell east
	stepsPerCloudCell = 120
)

type cloudMap [cloudRows][cloudColumns]uint8

// newCloudMap makes the clouds out of bumps of three sizes.
func newCloudMap() *cloudMap {
	random := dice(104)
	var sum [cloudRows][cloudColumns]float64
	for _, bump := range [...]struct {
		size   int
		weight float64
	}{{16, 0.5}, {8, 0.32}, {4, 0.18}} {
		var heights [cloudRows][cloudColumns]float64
		rows, columns := cloudRows/bump.size, cloudColumns/bump.size
		for row := range rows {
			for column := range columns {
				heights[row][column] = float64(random.roll())
			}
		}
		for y := range cloudRows {
			for x := range cloudColumns {
				row, down := y/bump.size, smoothShare(y%bump.size, bump.size)
				column, across := x/bump.size, smoothShare(x%bump.size, bump.size)
				below, right := (row+1)%rows, (column+1)%columns
				upper := heights[row][column]*(1-across) + heights[row][right]*across
				lower := heights[below][column]*(1-across) + heights[below][right]*across
				sum[y][x] += bump.weight * (upper*(1-down) + lower*down)
			}
		}
	}
	made := &cloudMap{}
	for y := range sum {
		for x, height := range sum[y] {
			made[y][x] = uint8(255 * min(1, max(0, (height-0.2)/0.6)))
		}
	}
	return made
}

func smoothShare(part, whole int) float64 {
	share := float64(part) / float64(whole)
	return share * share * (3 - 2*share)
}

// at reads the map between its cells, in 1/256ths of one, so that the clouds drift without steps.
func (m *cloudMap) at(u, v int) int {
	left, top := u>>8&(cloudColumns-1), v>>8&(cloudRows-1)
	right, below := (left+1)&(cloudColumns-1), (top+1)&(cloudRows-1)
	across, down := u&255, v&255
	upper := int(m[top][left])*(256-across) + int(m[top][right])*across
	lower := int(m[below][left])*(256-across) + int(m[below][right])*across
	return (upper*(256-down) + lower*down) >> 16
}

// cover is how a kind of weather clouds the globe. The worse the weather, the darker and the more closed, so
// that the picture says what the word does.
type cover struct {
	// from is where on the map of clouds a cloud begins, and slope how quickly it thickens from there.
	from, slope int
	// closing is how far it closes over the continent whatever the map says, and thickest how much of the ground
	// it can hide.
	closing, thickest int
	// daylight is how much light is left on the ground under it, out of 256.
	daylight int
	color    frame.Color
}

var covers = [...]cover{
	sky.Clear:        {daylight: 256},
	sky.PartlyCloudy: {from: 150, slope: 5, thickest: 205, daylight: 256, color: frame.Color{R: 190, G: 200, B: 212}},
	sky.Cloudy:       {from: 90, slope: 4, closing: 120, thickest: 205, daylight: 200, color: frame.Color{R: 150, G: 160, B: 174}},
	sky.Fog:          {from: 0, slope: 1, closing: 60, thickest: 170, daylight: 220, color: frame.Color{R: 150, G: 154, B: 156}},
	sky.Drizzle:      {from: 110, slope: 4, closing: 70, thickest: 175, daylight: 190, color: frame.Color{R: 122, G: 138, B: 160}},
	sky.Rain:         {from: 90, slope: 4, closing: 160, thickest: 200, daylight: 130, color: frame.Color{R: 78, G: 94, B: 124}},
	sky.HeavyRain:    {from: 62, slope: 4, closing: 195, thickest: 215, daylight: 84, color: frame.Color{R: 46, G: 60, B: 92}},
	sky.Sleet:        {from: 100, slope: 4, closing: 140, thickest: 195, daylight: 150, color: frame.Color{R: 98, G: 112, B: 132}},
	sky.Snow:         {from: 110, slope: 3, closing: 165, thickest: 190, daylight: 190, color: frame.Color{R: 150, G: 162, B: 182}},
	sky.Thunderstorm: {from: 66, slope: 4, closing: 190, thickest: 215, daylight: 84, color: frame.Color{R: 58, G: 48, B: 92}},
}

// shower is rain as it is drawn: slanting streaks in lanes side by side. The zero shower is dry.
type shower struct {
	// length is that of a streak, and period how far it is from the head of one to the head of the next, in LEDs.
	length, period int
	// apart is the distance between lanes in half LEDs, and speed how far a streak falls in a step in sixteenths.
	apart, speed int
}

var showers = [len(covers)]shower{
	sky.Drizzle:      {length: 1, period: 9, apart: 7, speed: 3},
	sky.Rain:         {length: 4, period: 12, apart: 5, speed: 7},
	sky.HeavyRain:    {length: 7, period: 12, apart: 5, speed: 11},
	sky.Sleet:        {length: 3, period: 17, apart: 7, speed: 7},
	sky.Thunderstorm: {length: 5, period: 15, apart: 7, speed: 11},
}

// laneBegins is how far down its first streak is in each lane, so that they do not fall in ranks.
var laneBegins = [...]int{3, 8, 0, 6, 10, 1, 7, 4, 11, 2, 9, 5, 0, 7, 3, 10, 6}

// flakesFalling is how many flakes are over the continent at once.
var flakesFalling = [len(covers)]int{sky.Sleet: flakeCount / 3, sky.Snow: flakeCount}

var (
	rainColor      = frame.Color{R: 70, G: 164, B: 255}
	snowColor      = frame.Color{R: 236, G: 244, B: 255}
	litCloudColor  = frame.Color{R: 255, G: 226, B: 150}
	lightningColor = frame.Color{R: 255, G: 246, B: 214}
)

// weatherSteps keeps a step within the reach of the sums below. What falls starts afresh once in ten hours.
const weatherSteps = 1 << 20

// drawShower draws rain over the continent, in lanes that lean to the left as they fall.
func (s *earth) drawShower(f *frame.Frame, step uint64, rain shower) {
	const leastInland = 100
	if rain.length == 0 {
		return
	}
	fallen := int(step%weatherSteps) * rain.speed >> 4 % rain.period
	for index := range s.globe {
		pixel := &s.globe[index]
		if pixel.inland < leastInland {
			continue
		}
		x, y := int(pixel.x), int(pixel.y)
		slant := 2*x + y
		if slant%rain.apart > 1 {
			continue
		}
		begins := laneBegins[slant/rain.apart%len(laneBegins)]
		if (y-fallen+begins+rain.period)%rain.period < rain.length {
			f.Set(x, y, rainColor)
		}
	}
}

// flake is one of the flakes over the continent: the middle of its fall, and how far into it it begins.
type flake struct{ x, y, begins int }

const (
	flakeCount = 44
	// flakeSteps is how long a flake falls before it melts and falls again
	flakeSteps = 128
)

func scatterFlakes() (flakes [flakeCount]flake) {
	random := dice(77)
	for index := 0; index < len(flakes); {
		at := earthPlace{114 + float64(random.roll())*39, -38 + float64(random.roll())*26}
		if at.isInside(mainland) {
			x, y, _ := project(at)
			flakes[index] = flake{int(x + 0.5), int(y + 0.5), int(random.roll()*64) * 2}
			index++
		}
	}
	return flakes
}

// drawFlakes draws snow over the continent: a flake sinks an LED in half a second, swaying.
func (s *earth) drawFlakes(f *frame.Frame, step uint64, count int) {
	for index, one := range s.flakes[:count] {
		since := (int(step%weatherSteps) + one.begins) % flakeSteps
		sway := int(1.6 * sinTurn(since*8+index*200))
		shown := clampUnit(float32(min(since+1, flakeSteps-since)) / 8)
		lay(f, one.x+sway, one.y-4+since/16, snowColor, int(256*shown))
	}
}

// storms are where lightning strikes, in turn.
var storms = [...]earthPlace{{145, -25}, {128, -21}, {136, -29}}

// lightningBolt is where its LEDs are from the middle of the storm.
var lightningBolt = [...][2]int{{2, -4}, {1, -3}, {0, -2}, {-1, -1}, {0, -1}, {1, 0}, {0, 1}, {-1, 2}, {-2, 3}}

// drawLightning lights the clouds from within, now here and now there, once in two seconds.
func drawLightning(f *frame.Frame, step uint64) {
	const strikeSteps, riseSteps, glowSteps = 66, 4, 34
	level := surge(int(step%strikeSteps), riseSteps, glowSteps)
	if level <= 0 {
		return
	}
	middleX, middleY, _ := project(storms[step/strikeSteps%uint64(len(storms))])
	stormX, stormY := int(middleX+0.5), int(middleY+0.5)
	for down := -7; down <= 7; down++ {
		for across := -9; across <= 9; across++ {
			outX, outY := float32(across)/8.5, float32(down)/6
			if near := 1 - outX*outX - outY*outY; near > 0 {
				glow(f, stormX+across, stormY+down, litCloudColor, int(230*level*near))
			}
		}
	}
	for _, led := range lightningBolt {
		lay(f, stormX+led[0], stormY+led[1], lightningColor, int(256*level))
	}
}

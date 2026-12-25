package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// spacecraftVisitors are what people have sent up: probes and rockets.
var spacecraftVisitors = []visitor{
	{name: "voyager-2", lasts: voyagerLasts, weight: 2, draw: drawVoyager},
	{name: "rocket", lasts: rocketLasts, weight: 2, draw: drawRocket},
}

const (
	voyagerLasts = 28 * stepsPerSecond
	rocketLasts  = 9 * stepsPerSecond
)

// craftInks are kept under the full level, so that a craft stays behind what the page shows.
var craftInks = map[byte]frame.Color{
	'w': {R: 176, G: 184, B: 196},
	's': {R: 104, G: 114, B: 130},
	'g': {R: 170, G: 112, B: 30},
	'o': {R: 130, G: 62, B: 18},
	'r': {R: 190, G: 34, B: 22},
	'b': {R: 26, G: 90, B: 190},
}

// voyagerPicture is the wide dish with the long thin boom of the magnetometer above, and the short thick
// one of the generators below.
var voyagerPicture = newStamp(craftInks,
	"..........s",
	".........s.",
	"..www...s..",
	".wsssw.s...",
	".wswsw.....",
	".wssswg....",
	"..www..o...",
	".s......oo.",
	"s........o.")

// drawVoyager draws the probe on its way out of the solar system. Now and then the heart of its dish lights up,
// as it calls home, and the golden record on its side catches the sun.
func drawVoyager(f *frame.Frame, since int, way uint32, sky skyBand) {
	const callPeriod, callSteps = 3 * stepsPerSecond, stepsPerSecond / 2
	width, height := float32(voyagerPicture.width), float32(voyagerPicture.height)
	middle := crossing(since, voyagerLasts, width)
	x, y := nearestLed(middle-width/2), nearestLed(routeTop(middle, height, way, sky))
	printShip(f, voyagerPicture, x, y, way)
	if since%callPeriod < callSteps {
		lightShip(f, x+3, y+4, frame.Color{R: 60, G: 170, B: 255}, way)
	}
	if (since+callPeriod/2)%callPeriod < callSteps/2 {
		lightShip(f, x+6, y+5, frame.Color{R: 236, G: 226, B: 200}, way)
	}
}

var (
	rocket = newTurningCutout(craftInks,
		"rrr...................",
		"rrrrr.................",
		".rrrrwwwwwwwwwww......",
		"..wwwwwwwwwwwwwwwwr...",
		"..wwwwwwwwwwbbwwwwrrr.",
		"..wwwwwwwwwwbbwwwwrrr.",
		"..wwwwwwwwwwwwwwwwr...",
		".rrrrwwwwwwwwwww......",
		"rrrrr.................",
		"rrr...................")
	flameHotColor  = frame.Color{R: 255, G: 214, B: 120}
	flameCoolColor = frame.Color{R: 255, G: 92, B: 20}
)

// drawRocket draws a rocket with its exhaust flickering. It points wherever it is going.
func drawRocket(f *frame.Frame, since int, way uint32, sky skyBand) {
	const flameBegins, flameLength, flickerSteps = 5, 5, 3
	x, y := rocketPlace(since, way, sky)
	nextX, nextY := rocketPlace(since+1, way, sky)
	heading := int(math.Atan2(float64(nextY-y), float64(nextX-x)) / (2 * math.Pi) * wholeTurn)

	flicker := 0.7 + 0.3*chanceOf(way, uint32(since/flickerSteps))
	for out := range flameLength {
		cooled := float32(out) / flameLength
		behind := float32(flameBegins + out)
		glowAt(f, mirroredColumn(x-behind*cosTurn(heading), way), y-behind*sinTurn(heading),
			mixed(flameHotColor, flameCoolColor, cooled), 256*flicker*(1-cooled))
	}
	angle := heading
	if isMirrored(way) {
		angle = -heading
	}
	rocket.drawTurned(f, mirroredColumn(x, way), y, angle, isMirrored(way))
}

// rocketPlace is where the middle of the rocket is. Past the planets it flies from side to side. On the weather it
// climbs from behind the Earth and leans over until it flies level and leaves by the side.
func rocketPlace(since int, way uint32, sky skyBand) (x, y float32) {
	const width, height = 22, 7
	if sky == planetsSky {
		x = crossing(since, rocketLasts, width)
		return x, routeTop(x, height, way, sky) + (height-1)/2
	}
	const (
		// beginsRow is as low as it can point upwards within the sky, and climbsOver the columns it needs to
		// get level
		beginsRow  = 25
		climbsOver = 24
	)
	share := float32(since) / (rocketLasts - 1)
	beginsColumn := 16 + 8*chanceOf(way, 1)
	x = beginsColumn + (frame.Width+width/2-beginsColumn)*share*(0.55+0.45*share)
	cruises := float32(sky.top) + (height-1)/2 + 2*chanceOf(way, saltOfHeight)
	left := 1 - clampUnit((x-beginsColumn)/climbsOver)
	return x, cruises + (beginsRow-cruises)*left*left
}

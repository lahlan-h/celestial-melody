package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// strangerVisitors are who else is out there: ships that are not ours, and one of ours that has met one.
var strangerVisitors = []visitor{
	{name: "onlooker", lasts: onlookerLasts, weight: 2, draw: drawOnlooker},
	{name: "companions", lasts: companionsLast, weight: 1, draw: drawCompanions},
}

// nearestLed is the whole LED nearest to a position, which may be outside the panel.
func nearestLed(position float32) int { return int(math.Floor(float64(position) + 0.5)) }

// printShip prints a picture of a ship that heads right, turned round if the visit goes the other way.
func printShip(f *frame.Frame, picture *stamp, x, y int, way uint32) {
	for _, pixel := range picture.pixels {
		lightShip(f, x+int(pixel.x), y+int(pixel.y), pixel.c, way)
	}
}

// lightShip colours one LED of a ship.
func lightShip(f *frame.Frame, x, y int, c frame.Color, way uint32) {
	if isMirrored(way) {
		x = frame.Width - 1 - x
	}
	f.Set(x, y, c)
}

// The onlooker is a saucer with a ring of lights that run round it. It drifts in, stops to have a look at the
// place with a pale beam, and is gone much faster than it came.
const (
	onlookerArrives = 5 * stepsPerSecond
	onlookerLooks   = 6 * stepsPerSecond
	onlookerLeaves  = 2 * stepsPerSecond
	onlookerLasts   = onlookerArrives + onlookerLooks + onlookerLeaves
	// onlookerHeight has the row that it bobs, and the beam.
	onlookerHeight = 9
	beamLength     = 4
)

var (
	onlookerPicture = newStamp(map[byte]frame.Color{
		'g': {R: 52, G: 140, B: 122}, 'w': {R: 124, G: 204, B: 180},
		'h': {R: 92, G: 108, B: 148}, 'd': {R: 40, G: 48, B: 78},
	},
		"...gwg...",
		".hhhhhhh.",
		"ddddddddd",
		"..ddddd..")
	runningLightColor = frame.Color{R: 240, G: 150, B: 52}
	beamColor         = frame.Color{R: 119, G: 255, B: 221}
)

func drawOnlooker(f *frame.Frame, since int, way uint32, sky skyBand) {
	outside := -float32(onlookerPicture.width)
	stop := 14 + 27*chanceOf(way, 4)
	column := stop
	looked := since - onlookerArrives
	if looked < 0 {
		left := float32(-looked) / onlookerArrives
		column = stop + (outside-stop)*left*left
	} else if gone := looked - onlookerLooks; gone > 0 {
		hurry := float32(gone) / onlookerLeaves
		column = stop + (frame.Width-stop)*hurry*hurry*hurry
	}
	bob := breath(uint64(since), 3*stepsPerSecond)
	middle := column + float32(onlookerPicture.width)/2
	x, y := nearestLed(column), nearestLed(routeTop(middle, onlookerHeight, way, sky)+bob)

	if looked > 0 && looked < onlookerLooks {
		level := 88 * ease(float32(min(looked, onlookerLooks-looked))/stepsPerSecond)
		lean := sinTurn(looked*2*wholeTurn/onlookerLooks) * 0.9
		for down := range beamLength {
			middle := float32(x+onlookerPicture.width/2) + lean*float32(down+1)
			for aside := -1; aside <= 1; aside++ {
				glowAt(f, mirroredColumn(middle+float32(aside), way), float32(y+onlookerPicture.height+down), beamColor,
					level*(1-float32(down)/(beamLength+1)))
			}
		}
	}
	printShip(f, onlookerPicture, x, y, way)
	// Every third light of the ring is lit, and the lit ones move on
	for light := since / 6 % 3; light < onlookerPicture.width; light += 3 {
		lightShip(f, x+light, y+2, runningLightColor, way)
	}
}

// The companions are two ships that could hardly be less alike, and that travel together all the same. The one in
// front was never built: three bubbles the brown of old amber that roll about each other. The one behind is ours,
// slim and grey, with wings of blue solar cells, a warm engine and a red light that blinks. A thread of light
// joins them, and along it a greeting goes over and an answer comes back.
const (
	companionsLast = 27 * stepsPerSecond
	// companionsWidth and companionsHeight are those of the two together, with the flame of the one and all that
	// the other rolls about.
	companionsWidth  = 28
	companionsHeight = 9
	greetingPeriod   = 5 * stepsPerSecond
)

var (
	slimPicture = newStamp(map[byte]frame.Color{
		'f': {R: 92, G: 100, B: 116}, 'h': {R: 150, G: 158, B: 172}, 'n': {R: 214, G: 218, B: 224},
		'c': {R: 30, G: 76, B: 196}, 'l': {R: 96, G: 150, B: 236}, 's': {R: 92, G: 100, B: 116},
	},
		"..cclcc...",
		"..cclcc...",
		"....s.....",
		"ff.hhh....",
		".hhhhhhhnn",
		"ff.hhh....",
		"....s.....",
		"..cclcc...",
		"..cclcc...")
	engineColor     = frame.Color{R: 255, G: 122, B: 34}
	cabinColor      = frame.Color{R: 255, G: 206, B: 120}
	navigationColor = frame.Color{R: 255, G: 30, B: 20}
	bubbleColor     = frame.Color{R: 186, G: 104, B: 40}
	heartColor      = frame.Color{R: 120, G: 255, B: 150}
	threadColor     = frame.Color{R: 40, G: 200, B: 220}
)

func drawCompanions(f *frame.Frame, since int, way uint32, sky skyBand) {
	const slimLeft, slimNose, bubblesFromMiddle, threadEnds = -11, -1, 9, 6
	middle := crossing(since, companionsLast, companionsWidth)
	row := nearestLed(routeTop(middle, companionsHeight, way, sky)) + companionsHeight/2

	// Half of a period for the greeting and half for the answer, each with a wait after it
	into := since % greetingPeriod
	isAnswer := into >= greetingPeriod/2
	carried := clampUnit(float32(into%(greetingPeriod/2)) / (greetingPeriod / 3))
	arrived := surge(into%(greetingPeriod/2)-greetingPeriod/3, 4, greetingPeriod/6)

	column := nearestLed(middle)
	threadLength := float32(threadEnds - slimNose)
	for out := range threadEnds - slimNose {
		light := column + slimNose + out
		lightShip(f, light, row, scaled(threadColor, 76), way)
	}
	from, color := float32(column+slimNose), cabinColor
	at := from + threadLength*carried
	if isAnswer {
		at, color = from+threadLength*(1-carried), heartColor
	}
	glowAt(f, mirroredColumn(at, way), float32(row), color, 256*(1-arrived))

	heart := float32(150)
	if !isAnswer {
		heart += 200 * arrived
	}
	drawBubbles(f, float32(column+bubblesFromMiddle), float32(row), since, heart, way)

	x := column + slimLeft
	printShip(f, slimPicture, x, row-companionsHeight/2, way)
	hum := 200 + 56*breath(uint64(since), 20)
	glowAt(f, mirroredColumn(float32(x), way), float32(row), engineColor, hum)
	glowAt(f, mirroredColumn(float32(x-1), way), float32(row), engineColor, hum*0.5)
	cabin := 150
	if isAnswer {
		cabin += int(150 * arrived)
	}
	lightShip(f, x+6, row, scaled(cabinColor, cabin), way)
	if since%(3*stepsPerSecond/2) < stepsPerSecond/4 {
		lightShip(f, x+4, row-1, navigationColor, way)
	}
}

// drawBubbles draws a large bubble that two smaller ones roll round, all of it within four LEDs of the middle. Each
// is a skin of light that is darker inside, and the heart of the large one glows at the given level.
func drawBubbles(f *frame.Frame, x, y float32, since int, heart float32, way uint32) {
	const reach, rollSteps = 4, 11 * stepsPerSecond
	roll := since * wholeTurn / rollSteps
	bubbles := [...]struct{ x, y, radius float32 }{
		{0, 0, 2.4},
		{2.6 * cosTurn(roll), 2.6 * sinTurn(roll), 1.4},
		{2.9 * cosTurn(roll+wholeTurn*2/5), 2.9 * sinTurn(roll+wholeTurn*2/5), 0.9},
	}
	for down := -reach; down <= reach; down++ {
		for across := -reach; across <= reach; across++ {
			skin := float32(0)
			for _, bubble := range bubbles {
				away := float32(math.Hypot(float64(float32(across)-bubble.x), float64(float32(down)-bubble.y)))
				cover := clampUnit(bubble.radius + 0.5 - away)
				skin = max(skin, cover*(0.35+0.65*clampUnit(away-bubble.radius+1.5)))
			}
			glowAt(f, mirroredColumn(x+float32(across), way), y+float32(down), bubbleColor, 230*skin)
		}
	}
	glowAt(f, mirroredColumn(x, way), y, heartColor, heart)
}

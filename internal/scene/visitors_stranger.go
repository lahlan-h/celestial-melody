package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// strangerVisitors are who else is out there: ships that are not ours.
var strangerVisitors = []visitor{
	{name: "onlooker", lasts: onlookerLasts, weight: 2, draw: drawOnlooker},
	{name: "companions", lasts: companionsLast, weight: 1, draw: drawCompanions},
	{name: "lantern", lasts: lanternLasts, weight: 2, draw: drawLantern},
	{name: "seed-pod", lasts: seedPodLasts, weight: 2, draw: drawSeedPod},
	{name: "caller", lasts: callerLasts, weight: 1, draw: drawCaller},
	{name: "scout", lasts: scoutLasts, weight: 2, draw: drawScout},
}

const (
	// openTop is the rows at the top of the sky that are free in the middle of both pages, above the Earth.
	openTop = 14
	// besideLetters is how far below the top a stranger comes in and leaves, or the corners would hide it, and
	// besideLettersRoom how much lower than that it may be.
	besideLetters     = 7
	besideLettersRoom = 6
	// deepSky is the rows of a sky that the planets' orbits fill, and besideOrbits how much further down a
	// stranger comes in there. That bends its way round the outside of the orbits, whose lines would cut it up.
	deepSky      = 45
	besideOrbits = 6
)

// Every stranger is worked out as if it went from left to right. One that goes the other way is seen in a mirror.

// isMirrored tells whether a visit goes from right to left.
func isMirrored(way uint32) bool { return way&1 == 1 }

// mirroredColumn is where a column lies on a visit that may go from right to left.
func mirroredColumn(x float32, way uint32) float32 {
	if isMirrored(way) {
		return frame.Width - 1 - x
	}
	return x
}

// shareOf picks a value from 0 to 1 for a visit, another for every salt.
func shareOf(way, salt uint32) float32 { return float32(scrambled(way, salt)>>8) / (1 << 24) }

// rowOnTheWay is the row of the top of a ship of that height, after a share of its way across. The way is an arc
// over the middle of the page, which seldom ends as high as it began.
func rowOnTheWay(way uint32, sky skyBand, height int, crossed float32) float32 {
	from, to := shareOf(way, 1)*besideLettersRoom, shareOf(way, 2)*besideLettersRoom
	beside := besideLetters + from + (to-from)*crossed
	middle := shareOf(way, 3) * float32(max(0, openTop-height))
	if sky.bottom-sky.top >= deepSky {
		beside, middle = beside+besideOrbits, 0
	}
	arch := 4 * crossed * (1 - crossed)
	return float32(sky.top) + beside + (middle-beside)*arch
}

// columnOnTheWay is the column of the left of a ship of that width, which is out of sight at both ends.
func columnOnTheWay(width int, crossed float32) float32 {
	return -float32(width) + float32(frame.Width+width)*crossed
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
	stop := 14 + 27*shareOf(way, 4)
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
	x, y := nearestLed(column), int(rowOnTheWay(way, sky, onlookerHeight, clampUnit(column/frame.Width))+bob+0.5)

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

// The companions are two ships that could hardly be less alike, and that travel together all the same. The
// slender one has a warm engine; the squat one, all corners, a violet light of its own. Now one is ahead and now
// the other, side by side in between, and whenever one lights its lamp the other answers.
const (
	companionsLast = 24 * stepsPerSecond
	// companionsWidth and companionsHeight are those of the two together, at their widest and at their highest.
	companionsWidth  = 18
	companionsHeight = 9
	// companionLead is how far from the middle of the two either gets, and companionDip how far below the other
	// the squat one is while they are side by side.
	companionLead = 4.2
	companionDip  = 5
	lampPeriod    = 4 * stepsPerSecond
)

var (
	slenderPicture = newStamp(map[byte]frame.Color{
		'f': {R: 100, G: 110, B: 128}, 'h': {R: 156, G: 166, B: 182}, 'n': {R: 204, G: 208, B: 214},
	},
		".f......",
		".hhhhhhn",
		".f......")
	squatPicture = newStamp(map[byte]frame.Color{
		'v': {R: 124, G: 66, B: 190}, 'd': {R: 62, G: 32, B: 106},
	},
		"..vv.",
		".vddv",
		"vdddv",
		"vv.vv")
	engineColor    = frame.Color{R: 255, G: 122, B: 34}
	cabinColor     = frame.Color{R: 255, G: 206, B: 120}
	squatLampColor = frame.Color{R: 60, G: 220, B: 170}
)

func drawCompanions(f *frame.Frame, since int, way uint32, sky skyBand) {
	crossed := float32(since) / companionsLast
	middle := columnOnTheWay(companionsWidth, crossed) + companionsWidth/2
	row := rowOnTheWay(way, sky, companionsHeight, crossed)
	// Half of the visits begin with the one ahead and half with the other
	place := since*wholeTurn/companionsLast + int(way>>1&1)*wholeTurn/2
	lead := companionLead * max(-1, min(1, 1.5*cosTurn(place)))
	// The squat one is well below by the time that the two would touch, and level with the other in between
	dip := companionDip * clampUnit(2.6*(max(sinTurn(place), -sinTurn(place))-0.45))

	x, y := nearestLed(middle+lead-4), int(row+0.5)
	printShip(f, slenderPicture, x, y, way)
	hum := 150 + 50*breath(uint64(since), 20)
	glowAt(f, mirroredColumn(float32(x), way), float32(y+1), engineColor, hum)
	glowAt(f, mirroredColumn(float32(x-1), way), float32(y+1), engineColor, hum*0.4)
	lightShip(f, x+5, y+1, scaled(cabinColor, 90+lampLevel(since)), way)

	x, y = nearestLed(middle-lead-2), int(row+dip+0.5)
	printShip(f, squatPicture, x, y, way)
	lamp := scaled(squatLampColor, 90+lampLevel(since-lampPeriod/4))
	lightShip(f, x+2, y+1, lamp, way)
	lightShip(f, x+2, y+2, lamp, way)
}

// lampLevel is how much brighter a companion's lamp is for the greeting that it gives once in every period.
func lampLevel(since int) int {
	const greeting = stepsPerSecond
	into := (since + lampPeriod) % lampPeriod
	if into >= greeting {
		return 0
	}
	return int(150 * breath(uint64(into), greeting))
}

// The lantern is a craft of jade ribs round a small golden fire, which somebody lit and let go. It rises
// and sinks as it drifts, and the fire flickers.
const (
	lanternLasts  = 32 * stepsPerSecond
	lanternHeight = 8
)

var (
	lanternPicture = newStamp(map[byte]frame.Color{
		'j': {R: 32, G: 140, B: 104}, 'd': {R: 18, G: 76, B: 60},
	},
		"..j..",
		".jdj.",
		"jd.dj",
		"jd.dj",
		".jdj.",
		"..j..")
	lanternFireColor = frame.Color{R: 255, G: 168, B: 60}
)

func drawLantern(f *frame.Frame, since int, way uint32, sky skyBand) {
	crossed := float32(since) / lanternLasts
	column := columnOnTheWay(lanternPicture.width, crossed)
	row := rowOnTheWay(way, sky, lanternHeight, crossed) + breath(uint64(since), 8*stepsPerSecond)
	x, y := nearestLed(column), int(row+0.5)
	printShip(f, lanternPicture, x, y, way)
	fire := 170 + 40*sinTurn(since*23) + 26*sinTurn(since*61)
	middle := mirroredColumn(float32(x+2), way)
	glowAt(f, middle, float32(y+2), lanternFireColor, fire*0.7)
	glowAt(f, middle, float32(y+3), lanternFireColor, fire)
	// A spark hangs below on a thread too thin to see, and swings as it goes
	glowAt(f, middle+sinTurn(since*wholeTurn/(4*stepsPerSecond)), float32(y+6), lanternFireColor, fire*0.4)
}

// The seed pod is a ship that was grown rather than built: a kernel with three curved arms, which turns slowly
// as it drifts, a light at the end of every arm.
const (
	seedPodLasts = 30 * stepsPerSecond
	seedPodWidth = 7
	seedPodArms  = 3
	// seedPodTurn is how long it takes to turn round once.
	seedPodTurn = 9 * stepsPerSecond
)

var (
	seedKernelColor = frame.Color{R: 255, G: 150, B: 190}
	seedArmColor    = frame.Color{R: 201, G: 110, B: 255}
	seedTipColor    = frame.Color{R: 170, G: 240, B: 120}
)

func drawSeedPod(f *frame.Frame, since int, way uint32, sky skyBand) {
	const middle = seedPodWidth / 2
	crossed := float32(since) / seedPodLasts
	x := mirroredColumn(columnOnTheWay(seedPodWidth, crossed)+middle, way)
	y := rowOnTheWay(way, sky, seedPodWidth, crossed) + middle
	glowAt(f, x, y, seedKernelColor, 240+60*breath(uint64(since), 3*stepsPerSecond))
	for arm := range seedPodArms {
		root := since*wholeTurn/seedPodTurn + arm*wholeTurn/seedPodArms
		for out := 1; out <= middle; out++ {
			// Each further part of an arm lies further back, which is what curves it
			angle := root - (out-1)*wholeTurn/12
			reach := float32(out)
			color, level := seedArmColor, float32(208)
			if out == middle {
				color, level = seedTipColor, 190+110*breath(uint64(since+arm*stepsPerSecond), 3*stepsPerSecond)
			}
			glowAt(f, x+reach*cosTurn(angle), y+reach*sinTurn(angle), color, level)
		}
	}
}

// The caller goes by with one lamp, with which it says one, two, three. Then it waits for an answer, gets none,
// and says it again.
const (
	callerLasts  = 26 * stepsPerSecond
	callerHeight = 6
	// callPeriod is a call and the wait after it, and callBeat the time of one blink and the dark after it.
	callPeriod = 6 * stepsPerSecond
	callBeat   = 10
)

var (
	callerPicture = newStamp(map[byte]frame.Color{
		'h': {R: 64, G: 98, B: 156}, 'l': {R: 104, G: 146, B: 200}, 'd': {R: 30, G: 50, B: 92},
	},
		"dd..ll.",
		".hhhhhl",
		"dd.dd..")
	callColor = frame.Color{R: 255, G: 226, B: 170}
	// callBeats has a blink in every beat that is set: one, two, three.
	callBeats = [...]bool{true, false, false, true, true, false, false, true, true, true}
)

func drawCaller(f *frame.Frame, since int, way uint32, sky skyBand) {
	crossed := float32(since) / callerLasts
	x := nearestLed(columnOnTheWay(callerPicture.width, crossed))
	y := int(rowOnTheWay(way, sky, callerHeight, crossed)+0.5) + 2
	printShip(f, callerPicture, x, y, way)
	call := since % callPeriod
	if beat := call / callBeat; beat < len(callBeats) && callBeats[beat] && call%callBeat < callBeat*2/3 {
		lampX, lampY := mirroredColumn(float32(x+3), way), float32(y-1)
		glowAt(f, lampX, lampY, callColor, 210)
		flare(f, lampX, lampY, 2, callColor, 200)
	}
}

// The scout is hardly more than a spark. It darts from one place to the next, up and down across the sky, and
// holds still for a moment at each to get its bearings.
const (
	scoutLegs  = 8
	scoutLeg   = stepsPerSecond
	scoutLasts = scoutLegs * scoutLeg
	// scoutHeight is the rows that it darts up and down in.
	scoutHeight  = 7
	scoutTrail   = 5
	scoutOutside = 4
)

var (
	scoutColor      = frame.Color{R: 190, G: 236, B: 130}
	scoutTrailColor = frame.Color{R: 96, G: 255, B: 112}
)

func drawScout(f *frame.Frame, since int, way uint32, sky skyBand) {
	for behind := scoutTrail; behind > 0; behind-- {
		if since < behind {
			continue
		}
		x, y := scoutPlace(since-behind, way, sky)
		glowAt(f, x, y, scoutTrailColor, 82*(1-float32(behind)/(scoutTrail+1)))
	}
	x, y := scoutPlace(since, way, sky)
	glowAt(f, x, y, scoutColor, 230)
	wing := 57 + 38*breath(uint64(since), 12)
	glowAt(f, x-1, y, scoutTrailColor, wing)
	glowAt(f, x+1, y, scoutTrailColor, wing)
}

// scoutPlace is where the scout is, a number of steps after it came.
func scoutPlace(since int, way uint32, sky skyBand) (x, y float32) {
	leg := since / scoutLeg
	// It has arrived well before the leg is over
	along := ease(float32(since%scoutLeg) / (scoutLeg * 0.6))
	fromX, fromY := scoutStop(leg, way, sky)
	toX, toY := scoutStop(leg+1, way, sky)
	return mirroredColumn(fromX+(toX-fromX)*along, way), fromY + (toY-fromY)*along
}

// scoutStop is a place where the scout holds still, by turns high and low. The first and the last are out of
// sight.
func scoutStop(stop int, way uint32, sky skyBand) (x, y float32) {
	// Whole LEDs, or its light would be shared out and dim just where it stops to be seen
	x = float32(-scoutOutside + (frame.Width+2*scoutOutside)*stop/scoutLegs)
	depth := 0.4 * shareOf(way, uint32(stop)+5)
	if stop%2 == 1 {
		depth = 1 - depth
	}
	y = rowOnTheWay(way, sky, scoutHeight, float32(stop)/scoutLegs) + depth*(scoutHeight-1)
	return x, float32(int(y + 0.5))
}

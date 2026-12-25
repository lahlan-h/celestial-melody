package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// spacecraftVisitors are what people have sent up: probes, rockets, stations.
var spacecraftVisitors = []visitor{
	{name: "voyager-2", lasts: voyagerSteps, weight: 3, draw: drawVoyager},
	{name: "rocket", lasts: rocketSteps, weight: 3, draw: drawRocket},
	{name: "space-station", lasts: stationSteps, weight: 2, draw: drawStation},
	{name: "first-satellite", lasts: satelliteSteps, weight: 2, draw: drawSatellite},
	{name: "moon-ship", lasts: moonShipSteps, weight: 2, draw: drawMoonShip},
	{name: "space-telescope", lasts: telescopeSteps, weight: 1, draw: drawTelescope},
}

const (
	voyagerSteps   = 28 * stepsPerSecond
	rocketSteps    = 9 * stepsPerSecond
	stationSteps   = 20 * stepsPerSecond
	satelliteSteps = 15 * stepsPerSecond
	moonShipSteps  = 22 * stepsPerSecond
	telescopeSteps = 24 * stepsPerSecond
)

// craftInks are kept under the full level, so that a craft stays behind what the page shows.
var craftInks = map[byte]frame.Color{
	'w': {R: 176, G: 184, B: 196},
	's': {R: 104, G: 114, B: 130},
	'd': {R: 46, G: 54, B: 70},
	'g': {R: 170, G: 112, B: 30},
	'o': {R: 130, G: 62, B: 18},
	'r': {R: 170, G: 34, B: 22},
	'b': {R: 26, G: 74, B: 150},
	'y': {R: 220, G: 176, B: 90},
}

// craftGlintColor is the sun, caught by a panel or a mirror as it turns.
var craftGlintColor = frame.Color{R: 236, G: 226, B: 200}

// The craft are drawn on their way to the right, and turned over when they go to the left.
var (
	// voyagerPicture is the wide dish with the long thin boom of the magnetometer above, and the short thick
	// one of the generators below.
	voyagerPicture = newStamp(craftInks,
		"..........s",
		".........s.",
		"..www...s..",
		".wsssw.s...",
		".wswsw.....",
		".wssswg....",
		"..www..o...",
		".s......oo.",
		"s........o.")

	stationPicture = newStamp(craftInks,
		"g.g.....g.g",
		"g.g..w..g.g",
		"sssswwwssss",
		"g.g..w..g.g",
		"g.g.....g.g")

	satellitePicture = newStamp(craftInks,
		"ss.......",
		"..sss.ww.",
		".....wwww",
		".....wwww",
		"..sss.ww.",
		"ss.......")

	// moonShipPicture is the engine, the ship and its capsule, and at the nose the lander with its legs.
	moonShipPicture = newStamp(craftInks,
		"..wwww....g",
		"d.wwwwww.gg",
		"ddsssssswgg",
		"d.ssssss.gg",
		"..dddd....g")

	// telescopePicture is a tube with its lid open at the front, and a wing of solar cells on either side.
	telescopePicture = newStamp(craftInks,
		"...bbb....",
		"...bbb...s",
		"....s...s.",
		".swwwwww..",
		".swwwwww..",
		".dssssss..",
		"....s.....",
		"...bbb....",
		"...bbb....")
)

// rocketPose is the rocket as it points one way, with the flames that its exhaust flickers between.
type rocketPose struct {
	body   *stamp
	flames [3]*stamp
}

var (
	rocketSlanting = rocketPose{
		newStamp(craftInks, "......wr", "....wwww", "...wwbw.", "..wwwww.", "rrwwww..", "..www...", "...r....", "...r...."),
		[3]*stamp{
			newStamp(craftInks, "...", "...", "...", "...", "...", ".y.", "g..", "..."),
			newStamp(craftInks, "...", "...", "...", "...", "...", ".y.", "yg.", "o.."),
			newStamp(craftInks, "...", "...", "...", "...", "...", "gy.", "yg.", "o.."),
		},
	}
	rocketLevel = rocketPose{
		newStamp(craftInks, "....rr.....", ".....wwww..", ".....wwwbwr", ".....wwww..", "....rr....."),
		[3]*stamp{
			newStamp(craftInks, ".....", ".....", "..ogy", ".....", "....."),
			newStamp(craftInks, ".....", "....g", ".oggy", "....g", "....."),
			newStamp(craftInks, ".....", "....o", "oogyy", "....o", "....."),
		},
	}
)

// craftPlace is where a craft is, and which way it goes.
type craftPlace struct {
	left, top, width int
	goesLeft         bool
	sky              skyBand
}

// set lights one LED of a craft, counted from the top left of its picture.
func (p craftPlace) set(f *frame.Frame, x, y int, c frame.Color) {
	if p.goesLeft {
		x = p.width - 1 - x
	}
	if row := p.top + y; row >= p.sky.top && row <= p.sky.bottom {
		f.Set(p.left+x, row, c)
	}
}

func (p craftPlace) print(f *frame.Frame, picture *stamp) {
	for _, pixel := range picture.pixels {
		p.set(f, int(pixel.x), int(pixel.y), pixel.c)
	}
}

// glint lets the sun run over what a picture has of one ink, slantwise, once in every period of steps.
func (p craftPlace) glint(f *frame.Frame, picture *stamp, ink byte, since, period int) {
	const stepsPerLed = 3
	slant := since % period / stepsPerLed
	for _, pixel := range picture.pixels {
		if int(pixel.x)+int(pixel.y) == slant && pixel.c == craftInks[ink] {
			p.set(f, int(pixel.x), int(pixel.y), craftGlintColor)
		}
	}
}

// chance is a number from 0 to 1 that belongs to a visit. Each salt gives another.
func chance(way, salt uint32) float32 { return float32(scrambled(way, salt)%256) / 255 }

// placeCrossing is where a craft is that drifts from one side to the other. On the weather it flies in a shallow
// arc, which comes and goes below the lettering in the corners and clears the Earth. On the planets it keeps low,
// where it is in the open on either side of the outermost orbit: higher up, the orbits would cut it to pieces.
func placeCrossing(picture *stamp, since, lasts int, way uint32, sky skyBand) craftPlace {
	share := float32(since) / float32(lasts-1)
	comes, goes := chance(way, 1), chance(way, 2)
	height := comes + (goes-comes)*share
	var top float32
	if sky == planetsSky {
		const lowestOpenRow, rowsApart = frame.Height - WidgetHeight - 3, 2
		top = float32(lowestOpenRow+1-picture.height) - rowsApart*height
	} else {
		const highestEnd, endsApart, rise = 0.27, 0.3, 0.2
		room := float32(sky.bottom - sky.top + 1 - picture.height)
		top = float32(sky.top) + room*(highestEnd+endsApart*height-rise*sinTurn(int(share*wholeTurn/2)))
	}
	place := craftPlace{
		left:     int(share*float32(frame.Width+picture.width)) - picture.width,
		top:      int(top),
		width:    picture.width,
		goesLeft: isLeftward(way),
		sky:      sky,
	}
	if place.goesLeft {
		place.left = frame.Width - picture.width - place.left
	}
	return place
}

// isLeftward reports whether a craft goes to the left on a visit.
func isLeftward(way uint32) bool { return scrambled(way, 3)&1 == 1 }

// drawVoyager draws the probe on its way out of the solar system. Now and then the heart of its dish lights up,
// as it calls home, and the golden record on its side catches the sun.
func drawVoyager(f *frame.Frame, since int, way uint32, sky skyBand) {
	place := placeCrossing(voyagerPicture, since, voyagerSteps, way, sky)
	place.print(f, voyagerPicture)
	const callPeriod, callSteps = 3 * stepsPerSecond, stepsPerSecond / 2
	if since%callPeriod < callSteps {
		place.set(f, 3, 4, frame.Color{R: 60, G: 170, B: 255})
	}
	if (since+callPeriod/2)%callPeriod < callSteps/2 {
		place.set(f, 6, 5, craftGlintColor)
	}
}

// drawRocket draws a rocket with its exhaust flickering.
func drawRocket(f *frame.Frame, since int, way uint32, sky skyBand) {
	pose, place := &rocketLevel, craftPlace{}
	if sky == planetsSky {
		place = placeCrossing(pose.body, since, rocketSteps, way, sky)
	} else {
		pose, place = placeLaunch(since, way, sky)
	}
	const flickerSteps = 3
	place.print(f, pose.flames[scrambled(uint32(since/flickerSteps), way)%uint32(len(pose.flames))])
	place.print(f, pose.body)
}

// placeLaunch is where a rocket is, and how it points, that climbs from behind the Earth and leans over until it
// flies level and leaves by the side.
func placeLaunch(since int, way uint32, sky skyBand) (*rocketPose, craftPlace) {
	const (
		halfLength = 6
		beginsY    = globeTop + 9
	)
	share := float32(since) / (rocketSteps - 1)
	beginsX := 14 + 18*chance(way, 1)
	run := frame.Width + halfLength - beginsX
	climb := beginsY - float32(sky.top+8) - 3*chance(way, 2)
	x, y := beginsX+run*share*share*share, beginsY-climb*share*(2-share)

	pose := &rocketLevel
	if rises, advances := 2*climb*(1-share), 3*run*share*share; rises > 0.4*advances {
		pose = &rocketSlanting
	}
	place := craftPlace{left: int(x) - pose.body.width/2, top: int(y) - pose.body.height/2,
		width: pose.body.width, goesLeft: isLeftward(way), sky: sky}
	if place.goesLeft {
		place.left = frame.Width - place.width - place.left
	}
	return pose, place
}

// drawStation draws a space station, whose wings of solar panels glint one after the other.
func drawStation(f *frame.Frame, since int, way uint32, sky skyBand) {
	place := placeCrossing(stationPicture, since, stationSteps, way, sky)
	place.print(f, stationPicture)
	place.glint(f, stationPicture, 'g', since, 4*stepsPerSecond)
}

// drawSatellite draws the first satellite: a ball with its four antennas swept back, which lights up with every
// beep.
func drawSatellite(f *frame.Frame, since int, way uint32, sky skyBand) {
	place := placeCrossing(satellitePicture, since, satelliteSteps, way, sky)
	place.print(f, satellitePicture)
	const beepPeriod = stepsPerSecond
	if since%beepPeriod < beepPeriod/3 {
		beepColor := frame.Color{R: 230, G: 90, B: 40}
		place.set(f, 6, 2, beepColor)
		place.set(f, 7, 2, beepColor)
		place.set(f, 6, 3, beepColor)
		place.set(f, 7, 3, beepColor)
	}
}

// drawMoonShip draws a ship on its way to the Moon, in the slow roll that keeps the sun from baking one side.
func drawMoonShip(f *frame.Frame, since int, way uint32, sky skyBand) {
	place := placeCrossing(moonShipPicture, since, moonShipSteps, way, sky)
	place.print(f, moonShipPicture)
	place.glint(f, moonShipPicture, 'w', since, 3*stepsPerSecond)
}

// drawTelescope draws a space telescope, whose solar cells glint.
func drawTelescope(f *frame.Frame, since int, way uint32, sky skyBand) {
	place := placeCrossing(telescopePicture, since, telescopeSteps, way, sky)
	place.print(f, telescopePicture)
	place.glint(f, telescopePicture, 'b', since, 3*stepsPerSecond)
}

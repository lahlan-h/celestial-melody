package scene

import (
	"fmt"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// whimsyVisitors are what nobody expects to see out there.
var whimsyVisitors = []visitor{
	{name: "rubber-duck", lasts: 22 * stepsPerSecond, weight: 2, draw: drawRubberDuck},
	{name: "lost-balloon", lasts: 20 * stepsPerSecond, weight: 2, draw: drawLostBalloon},
	{name: "waving-astronaut", lasts: 20 * stepsPerSecond, weight: 1, draw: drawWavingAstronaut},
	{name: "paper-aeroplane", lasts: 13 * stepsPerSecond, weight: 1, draw: drawPaperAeroplane},
	{name: "stray-kite", lasts: 18 * stepsPerSecond, weight: 1, draw: drawStrayKite},
}

// turningCutout is a small picture that can be turned to any angle. It is drawn at twice the fineness of the LEDs, so
// that its slopes stay smooth as it turns.
type turningCutout struct {
	width, height int
	colors        []frame.Color
}

// newTurningCutout makes a cutout of rows of characters, as newStamp makes a stamp.
func newTurningCutout(inks map[byte]frame.Color, rows ...string) *turningCutout {
	made := &turningCutout{width: len(rows[0]), height: len(rows)}
	for _, row := range rows {
		if len(row) != made.width {
			panic(fmt.Sprintf("the picture %q has rows of different widths", rows))
		}
		for x := range len(row) {
			ink, known := inks[row[x]]
			if !known && row[x] != '.' {
				panic(fmt.Sprintf("the picture %q has no ink for %q", rows, row[x]))
			}
			made.colors = append(made.colors, ink)
		}
	}
	return made
}

// at returns the colour of the cutout at a place measured in LEDs from its middle, black outside it.
func (c *turningCutout) at(x, y float32) frame.Color {
	column, row := int(x*2+float32(c.width)/2+1)-1, int(y*2+float32(c.height)/2+1)-1
	if column < 0 || column >= c.width || row < 0 || row >= c.height {
		return frame.Color{}
	}
	return c.colors[row*c.width+column]
}

// drawTurned paints the cutout with its middle at (x, y), turned clockwise by an angle, and as in a mirror if
// it is to face the other way.
func (c *turningCutout) drawTurned(f *frame.Frame, x, y float32, angle int, isMirrored bool, sky skyBand) {
	// The corners of the four quarters of an LED that are looked at
	const samples, offCentre = 4, 0.25
	sin, cos := sinTurn(angle), cosTurn(angle)
	reach := (c.width+c.height)/4 + 1
	for row := max(int(y)-reach, sky.top); row <= min(int(y)+reach, sky.bottom); row++ {
		for column := int(x) - reach; column <= int(x)+reach; column++ {
			var red, green, blue int
			for sample := range samples {
				dx := float32(column) - x + offCentre*float32(sample&1*2-1)
				dy := float32(row) - y + offCentre*float32(sample&2-1)
				across, down := dx*cos+dy*sin, dy*cos-dx*sin
				if isMirrored {
					across = -across
				}
				ink := c.at(across, down)
				red, green, blue = red+int(ink.R), green+int(ink.G), blue+int(ink.B)
			}
			// An LED that the edge only grazes would flicker, and make the outline ragged
			if max(red, green, blue)/samples >= faintestWhimsy {
				f.Set(column, row, frame.Color{R: steady(red / samples), G: steady(green / samples), B: steady(blue / samples)})
			}
		}
	}
}

// faintestWhimsy is the lowest level at which the edge of a cutout is lit.
const faintestWhimsy = 40

// steady is a level as an LED can show it without flickering: off if it is very low.
func steady(level int) uint8 {
	if level < 12 {
		return 0
	}
	return uint8(level)
}

// setInSky colours one LED, if it is in the sky.
func setInSky(f *frame.Frame, x, y int, c frame.Color, sky skyBand) {
	if y >= sky.top && y <= sky.bottom {
		f.Set(x, y, c)
	}
}

// crossing is how something of the given width drifts from one side to the other: x is its middle after the
// given number of steps, just outside the panel at both ends. Every other way goes to the left.
func crossing(since, lasts int, width float32, way uint32) (x float32, isLeftward bool) {
	along := float32(since) / float32(lasts-1)
	x = -width/2 + along*(frame.Width+width)
	if isLeftward = way&1 == 1; isLeftward {
		x = frame.Width - 1 - x
	}
	return x, isLeftward
}

// routeHeight is the row of a route at a column. Over the weather it goes in an arc along the curve of the Earth,
// low enough at the sides to pass under the corners' widgets. Over the planets it is a line through the two lower
// corners, the widest places that the orbits leave open.
func routeHeight(x float32, way uint32, sky skyBand) float32 {
	higher := float32(scrambled(way, 3) % 3)
	if sky == planetsSky {
		return float32(sky.bottom-8) - higher
	}
	aside := (x - (frame.Width-1)/2.0) / (frame.Width / 2)
	return float32(sky.top+9) - higher + 8*aside*aside
}

var duck = newTurningCutout(map[byte]frame.Color{
	'y': {R: 220, G: 160, B: 10}, 'd': {R: 150, G: 88, B: 0}, 'o': {R: 220, G: 62, B: 0}, 'k': {R: 0, G: 0, B: 30}},
	"..........yyyy....",
	".........yyyyyy...",
	"........yyyykkyy..",
	"........yyyykkyyoo",
	"........yyyyyyoooo",
	"........yyyyyyoooo",
	"yy.......yyyyyy...",
	"yyyy.....yyyyyy...",
	"yyyyyyyyyyyyyyyy..",
	"yyyyddddddyyyyyy..",
	"yyyyyddddddyyyyy..",
	".yyyyyyyyyyyyyyy..",
	"..yyyyyyyyyyyyy...",
	"....yyyyyyyyy.....",
)

// drawRubberDuck floats a rubber duck across, bobbing and rocking as if there were water under it.
func drawRubberDuck(f *frame.Frame, since int, way uint32, sky skyBand) {
	const bobSteps, rockSteps = 4 * stepsPerSecond, 3 * stepsPerSecond
	x, isLeftward := crossing(since, 22*stepsPerSecond, 11, way)
	y := routeHeight(x, way, sky) + 1.4*sinTurn(since*wholeTurn/bobSteps)
	duck.drawTurned(f, x, y, int(36*sinTurn(since*wholeTurn/rockSteps)), isLeftward, sky)
}

var balloon = newTurningCutout(map[byte]frame.Color{
	'r': {R: 205, G: 14, B: 30}, 'd': {R: 120, G: 4, B: 22}, 'w': {R: 230, G: 150, B: 150}},
	"...rrrrrr...",
	"..rrrrrrrr..",
	".rrwwrrrrrr.",
	"rrwwwrrrrrrr",
	"rrwwrrrrrrrr",
	"rrwwrrrrrrrd",
	"rrrrrrrrrrrd",
	"rrrrrrrrrrdd",
	".rrrrrrrrdd.",
	"..rrrrrddd..",
	"...rrrddd...",
	"....rrdd....",
	".....rr.....",
	"....rrrr....",
)

// drawLostBalloon lets a party balloon rise from below and out over the top, its string swaying under it.
func drawLostBalloon(f *frame.Frame, since int, way uint32, sky skyBand) {
	const lasts, stringLength, swaySteps = 20 * stepsPerSecond, 9, 5 * stepsPerSecond
	stringColor := frame.Color{R: 70, G: 66, B: 84}
	along := float32(since) / float32(lasts-1)
	from, to := float32(sky.bottom+5), float32(sky.top-4-stringLength)
	if sky == earthSky {
		// From just behind the curve of the Earth, rather than unseen for a third of the way
		from -= 9
	}
	y := from + (to-from)*along
	sway := sinTurn(since * wholeTurn / swaySteps)
	x := 8 + float32(scrambled(way, 3)%4) + 20*along + 1.5*sway
	if way&1 == 1 {
		x = frame.Width - 1 - x
	}
	balloon.drawTurned(f, x, y, int(30*sway), false, sky)
	for down := range stringLength {
		wave := 1.3 * sinTurn(since*wholeTurn/swaySteps-down*70-wholeTurn/4) * float32(down) / stringLength
		setInSky(f, int(x+wave-sway*0.6+0.5), int(y+4.5)+down, stringColor, sky)
	}
}

// The astronaut with an arm out, and the same with it up: going from one to the other is a wave.
var astronautPoses = func() (poses [2]*stamp) {
	inks := map[byte]frame.Color{
		'w': {R: 190, G: 196, B: 210}, 's': {R: 96, G: 104, B: 128}, 'g': {R: 220, G: 130, B: 16},
		'h': {R: 240, G: 210, B: 130}, 'r': {R: 200, G: 30, B: 20}}
	poses[0] = newStamp(inks,
		"..www....",
		".wghgw...",
		".wgggw..w",
		"..www.ww.",
		".swwwww..",
		"wswrww...",
		"wswwww...",
		"..w..w...",
		"..w..w...",
		".ww..ww..")
	poses[1] = newStamp(inks,
		"..www..w.",
		".wghgw.w.",
		".wgggw.w.",
		"..www.w..",
		".swwwww..",
		"wswrww...",
		"wswwww...",
		"..w..w...",
		"..w..w...",
		".ww..ww..")
	return poses
}()

// drawWavingAstronaut lets an astronaut out on a tether, who waves for a while and is pulled back in.
func drawWavingAstronaut(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		lasts, outSteps = 20 * stepsPerSecond, 6 * stepsPerSecond
		waveSteps       = stepsPerSecond / 2
		width, waist    = 9, 5
	)
	tetherColor := frame.Color{R: 84, G: 70, B: 40}
	// Past the widgets of the weather, but no further than the open corner of the planets
	reach := float32(28)
	if sky == planetsSky {
		reach = width + 2
	}
	out := ease(float32(since)/outSteps) * ease(float32(lasts-1-since)/outSteps)
	left := int(out*reach+0.5) - width
	bob := 1.2 * sinTurn(since*wholeTurn/(6*stepsPerSecond))
	top := int(routeHeight(float32(left+width/2), way, sky)+bob+0.5) - waist
	pose := astronautPoses[0]
	if since > outSteps && since < lasts-outSteps && since/waveSteps%2 == 1 {
		pose = astronautPoses[1]
	}
	column := func(x int) int {
		if way&1 == 1 {
			return frame.Width - 1 - x
		}
		return x
	}
	for x := range left + 1 {
		// Tied at both ends, it swings the most halfway
		share := float32(x) / float32(left+1)
		slack := bob*share + 2*sinTurn(int(share*wholeTurn/2))*sinTurn(x*wholeTurn/18+since*3)
		setInSky(f, column(x), int(routeHeight(float32(x), way, sky)+slack+0.5)+1, tetherColor, sky)
	}
	for _, pixel := range pose.pixels {
		setInSky(f, column(left+int(pixel.x)), top+int(pixel.y), pixel.c, sky)
	}
}

var paperAeroplane = newTurningCutout(map[byte]frame.Color{
	'w': {R: 200, G: 206, B: 216}, 's': {R: 60, G: 76, B: 120}},
	"ww..................",
	"wwwww...............",
	".wwwwwwww...........",
	".wwwwwwwwwww........",
	"..wwwwwwwwwwwww.....",
	"..wwwwwwwwwwwwwwww..",
	"...sssswwwwwwwwwwwww",
	"...ssssss...........",
	"....sssss...........",
	"....ssss............",
	"....ss..............",
)

// drawPaperAeroplane glides a paper aeroplane across, with one loop on its way and the dotted line behind it that
// such a flight is always drawn with.
func drawPaperAeroplane(f *frame.Frame, since int, way uint32, sky skyBand) {
	const dots, dotSteps, firstDot = 6, 9, 24
	dotColor := frame.Color{R: 60, G: 68, B: 92}
	for dot := range dots {
		// The dots stay where they were left
		if left := since/dotSteps*dotSteps - firstDot - dot*dotSteps; left >= 0 {
			x, y, _, _ := aeroplaneAt(left, way, sky)
			setInSky(f, int(x+0.5), int(y+0.5), dotColor, sky)
		}
	}
	x, y, heading, isLeftward := aeroplaneAt(since, way, sky)
	paperAeroplane.drawTurned(f, x, y, heading, isLeftward, sky)
}

// aeroplaneAt is where the paper aeroplane is at a step, and how far its nose is turned from level.
func aeroplaneAt(step int, way uint32, sky skyBand) (x, y float32, heading int, isLeftward bool) {
	const lasts, loopSteps, loopRadius = 13 * stepsPerSecond, 3 * stepsPerSecond, 4
	x, isLeftward = crossing(step, lasts, 32, way)
	y = routeHeight(x, way, sky) + loopRadius
	loopStart := (4 + int(scrambled(way, 4)%3)) * stepsPerSecond
	angle := int(clampUnit(float32(step-loopStart)/loopSteps) * wholeTurn)
	forward := loopRadius * sinTurn(angle)
	heading = int(20*sinTurn(step*wholeTurn/(4*stepsPerSecond))) - angle
	if isLeftward {
		forward, heading = -forward, -heading
	}
	return x + forward, y - loopRadius*(1-cosTurn(angle)), heading, isLeftward
}

var kite = newTurningCutout(map[byte]frame.Color{
	'r': {R: 210, G: 30, B: 40}, 'y': {R: 215, G: 150, B: 10},
	'g': {R: 20, G: 150, B: 80}, 'b': {R: 30, G: 90, B: 210}},
	"......ry......",
	".....rryy.....",
	"....rrryyy....",
	"...rrrryyyy...",
	"..rrrrryyyyy..",
	".rrrrrryyyyyy.",
	"gggggggbbbbbbb",
	".ggggggbbbbbb.",
	"..gggggbbbbb..",
	"..gggggbbbbb..",
	"...ggggbbbb...",
	"...ggggbbbb...",
	"....gggbbb....",
	".....ggbb.....",
	".....ggbb.....",
	"......gb......",
)

// drawStrayKite flies a kite that has slipped its string, swooping, with its tail along the way it came.
func drawStrayKite(f *frame.Frame, since int, way uint32, sky skyBand) {
	const lasts, swoopSteps, tailLength = 18 * stepsPerSecond, 6 * stepsPerSecond, 7
	tailColor, bowColor := frame.Color{R: 84, G: 80, B: 96}, frame.Color{R: 210, G: 70, B: 110}
	x, isLeftward := crossing(since, lasts, 30, way)
	y := routeHeight(x, way, sky) - 1
	swoop := func(step int) float32 { return 2 * sinTurn(step*wholeTurn/swoopSteps) }
	behind := float32(-1)
	if isLeftward {
		behind = 1
	}
	for link := range tailLength {
		color := tailColor
		if link%3 == 2 {
			color = bowColor
		}
		setInSky(f, int(x+behind*float32(3+link)+0.5), int(y+4+float32(link)*0.4+swoop(since-6*link)+0.5), color, sky)
	}
	kite.drawTurned(f, x, y+swoop(since), int(-behind*(100+30*cosTurn(since*wholeTurn/swoopSteps))), false, sky)
}

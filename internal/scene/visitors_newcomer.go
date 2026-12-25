package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// newcomerVisitors are wonders of the night, two pieces of the lore of space, and some nonsense. All of them are
// made for the little room above the Earth, where eight rows are free from one side to the other.
var newcomerVisitors = []visitor{
	{name: "total-eclipse", lasts: eclipseLasts, weight: 2, draw: drawTotalEclipse},
	{name: "northern-lights", lasts: auroraLasts, weight: 2, draw: drawNorthernLights},
	{name: "constellation", lasts: constellationLasts, weight: 3, draw: drawConstellation},
	{name: "wow-signal", lasts: wowLasts, weight: 1, draw: drawWowSignal},
	{name: "space-cat", lasts: 18 * stepsPerSecond, weight: 2, draw: drawSpaceCat},
	{name: "teapot", lasts: 18 * stepsPerSecond, weight: 1, draw: drawTeapot},
	{name: "cow-over-the-moon", lasts: cowLasts, weight: 1, draw: drawCowOverTheMoon},
	{name: "sky-whale", lasts: 20 * stepsPerSecond, weight: 1, draw: drawSkyWhale},
}

// newcomerHasFoot tells whether a sky reaches below the middle of the page as well as above it, as that of the
// planets does. A newcomer keeps to the foot of such a sky, under the sun: Saturn stays above until 2039, and
// only Jupiter, from 2028 to 2033, and Mars now and then are in the way there. The foot of the other sky is
// behind the Earth, so there it keeps to the top.
func newcomerHasFoot(sky skyBand) bool { return sky.bottom-sky.top >= 30 }

// newcomerFromRight tells whether a visit goes from right to left.
func newcomerFromRight(way uint32) bool { return way&1 != 0 }

// newcomerColumn is the column of the left of a picture as wide as that, as if every visit went to the right.
// It is out of sight at both ends.
func newcomerColumn(since, lasts, width int) int {
	return since*(frame.Width+width)/lasts - width
}

// newcomerRow is the row of the top of a picture that crosses in an arc over the Earth, or under the sun: as far
// from the middle of the page as the sky allows when half way, and nearer to it at the sides.
func newcomerRow(sky skyBand, picture *stamp, column int) int {
	const bend = 5
	aside := (float32(column) + float32(picture.width)/2 - frame.Width/2) / (frame.Width / 2)
	bent := int(bend*min(1, aside*aside) + 0.5)
	if newcomerHasFoot(sky) {
		return sky.bottom + 1 - picture.height - bent
	}
	return sky.top + bent
}

// setNewcomer lights one LED of something that heads right, or of its mirror image.
func setNewcomer(f *frame.Frame, x, y int, c frame.Color, way uint32) {
	if newcomerFromRight(way) {
		x = frame.Width - 1 - x
	}
	f.Set(x, y, c)
}

// printNewcomer prints a picture of something that heads right, or its mirror image.
func printNewcomer(f *frame.Frame, picture *stamp, x, y int, way uint32) {
	for _, pixel := range picture.pixels {
		setNewcomer(f, x+int(pixel.x), y+int(pixel.y), pixel.c, way)
	}
}

// newcomerLight is the light, from 0 to 1, of something that fades in where it stands and out again.
func newcomerLight(since, lasts, fade int) float32 {
	return ease(float32(min(since, lasts-1-since)) / float32(fade))
}

// The eclipse is the sun with the moon sliding over it. For a few seconds there is only the corona, and as the
// last and the first light of the sun come past the moon's edge they shine like the stone of a ring.
const (
	eclipseFades     = 2 * stepsPerSecond
	eclipseBegins    = 2 * stepsPerSecond
	eclipseTotal     = 7 * stepsPerSecond
	eclipseTotalEnds = 11 * stepsPerSecond
	eclipseEnds      = 16 * stepsPerSecond
	eclipseLasts     = 18 * stepsPerSecond

	coveredSunRadius = 3
	// coronaReach is how far from the middle of the sun the corona ends.
	coronaReach = 5
)

var (
	coveredSunColor = frame.Color{R: 255, G: 196, B: 72}
	coronaColor     = frame.Color{R: 176, G: 200, B: 255}
	diamondColor    = frame.Color{R: 255, G: 250, B: 236}
	// newMoonColor is as good as black, but is a light all the same, so that no orbit shows through the moon
	newMoonColor = frame.Color{R: 3, G: 3, B: 6}
)

func drawTotalEclipse(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		fromSide = 11
		// touching is how far apart the middles of the sun and the moon are when they only just touch
		touching = 2*coveredSunRadius + 1
	)
	// Here it lies between the stars of the weather's page, which would shine through the moon
	sunColumn, sunRow := fromSide, sky.top+7
	if newcomerHasFoot(sky) {
		sunRow = sky.bottom - coronaReach
		if newcomerFromRight(way) {
			sunColumn = frame.Width - 1 - fromSide
		}
	}

	moonAside := float32(0)
	if since < eclipseTotal {
		moonAside = touching * (1 - clampUnit(float32(since-eclipseBegins)/(eclipseTotal-eclipseBegins)))
	} else if since > eclipseTotalEnds {
		moonAside = -touching * clampUnit(float32(since-eclipseTotalEnds)/(eclipseEnds-eclipseTotalEnds))
	}
	light := newcomerLight(since, eclipseLasts, eclipseFades)
	corona := ease(float32(min(since-eclipseTotal, eclipseTotalEnds-since)+8) / 24)
	shimmer := 0.85 + 0.15*breath(uint64(since), 40)

	for down := -coronaReach; down <= coronaReach; down++ {
		for across := -coronaReach; across <= coronaReach; across++ {
			squared := float32(across*across + down*down)
			out := float32(math.Sqrt(float64(squared)))
			x, y := sunColumn+across, sunRow+down
			sun := clampUnit(coveredSunRadius + 0.5 - out)
			if sun == 0 {
				// The corona reaches furthest along the equator of the sun
				reach := 3.4 + 1.2*float32(across*across-down*down)/squared
				left := clampUnit(1 - (out-coveredSunRadius)/reach)
				glow(f, x, y, coronaColor, int(340*corona*shimmer*left*left))
				continue
			}
			fromMoon := math.Hypot(float64(float32(across)-moonAside), float64(down))
			covered := clampUnit(coveredSunRadius + 1 - float32(fromMoon))
			if level := int(256 * light * sun * (1 - covered)); level >= faintest {
				f.Set(x, y, scaled(coveredSunColor, level))
			} else if covered > 0 {
				f.Set(x, y, newMoonColor)
			}
		}
	}

	// The moon comes from the right, so the last of the sun is on its left and the first on its right
	const flashes = 24
	for _, stone := range [2]struct{ at, side int }{{eclipseTotal, -1}, {eclipseTotalEnds, 1}} {
		if fromFlash := max(since-stone.at, stone.at-since); fromFlash < flashes {
			level := 256 * ease(1-float32(fromFlash)/flashes)
			x := float32(sunColumn + 3*stone.side)
			glowAt(f, x, float32(sunRow), diamondColor, level)
			flare(f, x, float32(sunRow), 4, diamondColor, level)
		}
	}
}

// The northern lights hang in folds with their feet on the Earth's air, green below and violet above. Where
// there is no Earth they hang in an arc under the sun. They brighten and pale from one side to the other as
// they ripple.
const (
	auroraLasts = 18 * stepsPerSecond
	auroraFades = 3 * stepsPerSecond
	// auroraTallest is the rows of the longest rays where nothing keeps them shorter.
	auroraTallest = 11
)

var (
	auroraFootColor = frame.Color{R: 40, G: 255, B: 120}
	auroraTopColor  = frame.Color{R: 150, G: 50, B: 220}
)

func drawNorthernLights(f *frame.Frame, since int, way uint32, sky skyBand) {
	light := newcomerLight(since, auroraLasts, auroraFades)
	begins := int(way % wholeTurn)
	for x := visitMargin; x < frame.Width-visitMargin; x++ {
		foot := newcomerGround(x, sky)
		room := min(foot-float32(sky.top), auroraTallest)
		// Two waves of unlike lengths that run against each other, so that no fold comes back the same
		fold := 0.5 + 0.3*sinTurn(begins+x*62-since*5) + 0.2*sinTurn(begins+x*131+since*7)
		sweep := 0.55 + 0.45*sinTurn(begins/2+x*17-since*4)
		tall := room * (0.55 + 0.45*fold)
		for up := float32(0); up < tall; up++ {
			height := up / tall
			level := 230 * light * sweep * (0.25 + 0.75*fold*fold) * (1 - height*0.8)
			glow(f, x, int(foot-up), mixed(auroraFootColor, auroraTopColor, ease(height*1.3-0.2)), int(level))
		}
	}
}

// newcomerGround is the row in a column that is just over the Earth's air, or as near as that to the foot of a
// roomy sky, where it bends up at the sides as if round the sun.
func newcomerGround(x int, sky skyBand) float32 {
	const air = 2
	fromMiddle := float64(x) - globeX
	arc := float32(globeY - math.Sqrt((globeRadius+air)*(globeRadius+air)-fromMiddle*fromMiddle))
	if newcomerHasFoot(sky) {
		return float32(sky.bottom) - (arc-(globeTop-air))/2
	}
	return min(arc, float32(sky.bottom))
}

// The constellation appears a star at a time, and then the lines are drawn from star to star, as in an atlas of
// the sky.
const (
	constellationLasts  = 17 * stepsPerSecond
	constellationFades  = 2 * stepsPerSecond
	stepsPerNewStar     = 16
	stepsPerNewLine     = 16
	constellationHeight = 8
)

type constellationStar struct {
	x, y int
	c    frame.Color
}

type constellation struct {
	width int
	stars []constellationStar
	// lines join the stars of those numbers.
	lines [][2]int
}

var (
	whiteStar         = frame.Color{R: 255, G: 255, B: 255}
	blueStar          = frame.Color{R: 150, G: 196, B: 255}
	redStar           = frame.Color{R: 255, G: 128, B: 60}
	constellationLine = frame.Color{R: 96, G: 138, B: 190}
)

var constellations = [...]constellation{
	// The Southern Cross, with the two Pointers beside it
	{width: 23, stars: []constellationStar{{0, 5, whiteStar}, {5, 4, blueStar}, {18, 7, blueStar}, {17, 0, redStar},
		{13, 4, blueStar}, {22, 2, blueStar}, {20, 5, scaled(redStar, 160)}},
		lines: [][2]int{{0, 1}, {3, 2}, {4, 5}}},
	// Orion as he rises, lying on his side
	{width: 18, stars: []constellationStar{{0, 7, redStar}, {1, 1, blueStar}, {8, 2, blueStar}, {9, 3, blueStar},
		{10, 4, blueStar}, {17, 6, blueStar}, {16, 0, blueStar}},
		lines: [][2]int{{0, 1}, {1, 2}, {2, 6}, {6, 5}, {5, 4}, {4, 0}}},
	// The Plough
	{width: 24, stars: []constellationStar{{0, 5, blueStar}, {4, 1, whiteStar}, {8, 1, whiteStar}, {13, 2, whiteStar},
		{15, 7, whiteStar}, {22, 6, whiteStar}, {23, 0, redStar}},
		lines: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 3}}},
}

func drawConstellation(f *frame.Frame, since int, way uint32, sky skyBand) {
	shown := &constellations[scrambled(way, 11)%uint32(len(constellations))]
	const leftmost = visitMargin + 2
	left := leftmost + int(scrambled(way, 12)%uint32(frame.Width-2*leftmost-shown.width+1))
	top := sky.top
	if newcomerHasFoot(sky) {
		top = sky.bottom + 1 - constellationHeight
	}
	fading := clampUnit(float32(constellationLasts-1-since) / constellationFades)

	drawing := since - len(shown.stars)*stepsPerNewStar
	for index, line := range shown.lines {
		drawn := clampUnit(float32(drawing-index*stepsPerNewLine) / stepsPerNewLine)
		from, to := shown.stars[line[0]], shown.stars[line[1]]
		across, down := to.x-from.x, to.y-from.y
		length := max(across, -across, down, -down)
		for along := 1; along < length && float32(along) < drawn*float32(length); along++ {
			share := float32(along) / float32(length)
			f.Set(left+int(float32(from.x)+float32(across)*share+0.5),
				top+int(float32(from.y)+float32(down)*share+0.5), scaled(constellationLine, int(256*fading)))
		}
	}
	for index, star := range shown.stars {
		age := since - index*stepsPerNewStar
		if age < 0 {
			break
		}
		// It flashes as it appears, and twinkles from then on
		flash := 1 - ease(float32(age)/20)
		level := ease(float32(age+1)/10) * (0.8 + 0.2*breath(uint64(age), 50+7*index)) * fading
		x, y := left+star.x, top+star.y
		f.Set(x, y, scaled(star.c, int(256*level)))
		glow(f, x-1, y, star.c, int(170*level*flash))
		glow(f, x+1, y, star.c, int(170*level*flash))
	}
}

// The Wow! signal is what a radio telescope in Ohio printed on the 15th of August 1977, and what the astronomer
// who found it on the paper did about it with a red pen. Nobody knows to this day what it was.
const (
	wowLasts          = 17 * stepsPerSecond
	wowFades          = 2 * stepsPerSecond
	stepsPerPrinted   = 18
	wowRingBegins     = 5 * stepsPerSecond
	wowRingTakes      = 2 * stepsPerSecond
	wowWritingBegins  = 8 * stepsPerSecond
	stepsPerWowLetter = 9
	wowSignal         = "6EQUJ5"
	wowWriting        = "WOW"
)

var (
	printoutColor = frame.Color{R: 176, G: 214, B: 196}
	redPenColor   = frame.Color{R: 255, G: 44, B: 36}
)

func drawWowSignal(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		// The page of the weather has stars here, and these columns have them fall beside the strokes
		signalLeft           = 6
		ringColumn, ringHalf = 17, 13.6
		ringRows             = 4
		writingLeft          = 36
	)
	middle := sky.top + ringRows
	if newcomerHasFoot(sky) {
		middle = sky.bottom - ringRows
	}
	textTop := middle - TextHeight/2
	fading := int(256 * clampUnit(float32(wowLasts-1-since)/wowFades))

	printed := min(len(wowSignal), since/stepsPerPrinted)
	DrawText(f, signalLeft, textTop, wowSignal[:printed], scaled(printoutColor, fading))
	if printed < len(wowSignal) && since%stepsPerPrinted < stepsPerPrinted/2 {
		// The head of the printer, where the next character will stand
		head := signalLeft + TextWidth(wowSignal[:printed]) + min(printed, 1)
		f.FillRect(head, textTop+TextHeight-1, 3, 1, scaled(printoutColor, 120))
	}

	pen := scaled(redPenColor, fading)
	drawn := int(ease(float32(since-wowRingBegins)/wowRingTakes) * wholeTurn)
	for turned := 0; turned < drawn; turned += 8 {
		angle := turned - wholeTurn/3
		f.Set(int(ringColumn+ringHalf*cosTurn(angle)+0.5), middle+int(math.Round(float64(ringRows*sinTurn(angle)))), pen)
	}

	written := min(len(wowWriting)+1, max(0, since-wowWritingBegins)/stepsPerWowLetter)
	DrawText(f, writingLeft, textTop, wowWriting[:min(written, len(wowWriting))], pen)
	if written > len(wowWriting) {
		mark := writingLeft + TextWidth(wowWriting) + 1
		f.FillRect(mark, textTop, 1, TextHeight-2, pen)
		f.Set(mark, textTop+TextHeight-1, pen)
	}
}

// The space cat looks out of its helmet as it drifts by. A cat did go to space, from the Sahara in 1963, and
// came back: Félicette, who was black and white. Now and then this one blinks, and twitches an ear.
var (
	spaceCatInks = map[byte]frame.Color{
		'b': {R: 70, G: 112, B: 150}, 's': {R: 220, G: 240, B: 255}, 'g': {R: 118, G: 112, B: 128},
		'e': {R: 170, G: 255, B: 60}, 'w': {R: 226, G: 220, B: 212}, 'p': {R: 255, G: 96, B: 120},
		'o': {R: 236, G: 110, B: 28},
	}
	spaceCat = newStamp(spaceCatInks,
		"...bbbbb...",
		".bg.....gb.",
		"b.gg...gg.b",
		"b.ggggggg.b",
		"b.gegggeg.b",
		"b.wwwpwww.b",
		".b.wwwww.b.",
		"..ooooooo..")
)

func drawSpaceCat(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		eyeRow, leftEye, rightEye = 4, 3, 7
		blinksEvery               = 80
		twitchesEvery             = 130
	)
	x := newcomerColumn(since, 18*stepsPerSecond, spaceCat.width)
	y := newcomerRow(sky, spaceCat, x)
	printNewcomer(f, spaceCat, x, y, way)
	if since%blinksEvery < 7 {
		setNewcomer(f, x+leftEye, y+eyeRow, scaled(spaceCatInks['g'], 110), way)
		setNewcomer(f, x+rightEye, y+eyeRow, scaled(spaceCatInks['g'], 110), way)
	}
	if twitch := since % twitchesEvery; twitch < 5 || twitch >= 10 && twitch < 15 {
		setNewcomer(f, x+2, y+1, frame.Color{}, way)
	}
	// The light of the sun slides over the glass
	for at := range 2 {
		setNewcomer(f, x+4+(since/40+at)%4, y, spaceCatInks['s'], way)
	}
}

// The teapot is the philosopher Bertrand Russell's, who said in 1952 that nobody could prove there was no china
// teapot going round the sun, if it was only too small for any telescope. Its tea floats out in beads.
var teapot = newStamp(map[byte]frame.Color{
	'k': {R: 255, G: 190, B: 60}, 'w': {R: 224, G: 226, B: 236}, 'b': {R: 44, G: 92, B: 226},
	'd': {R: 128, G: 134, B: 160},
},
	"......k......",
	"....wwwww....",
	".dd.bbbbb..ww",
	"d..wwwwwwwww.",
	"d..wbwwbwww..",
	".ddwwwbwwww..",
	"...dwwwwwd...",
	"....ddddd....")

var teaColor = frame.Color{R: 226, G: 112, B: 30}

func drawTeapot(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		spoutColumn, spoutRow = 12, 1
		beads                 = 5
		stepsPerBead          = 24
	)
	lasts := 18 * stepsPerSecond
	x := newcomerColumn(since, lasts, teapot.width)
	// A bead stays about where it left the spout, and the pot sails on under it
	for bead := range beads {
		age := since%stepsPerBead + bead*stepsPerBead
		if age > since {
			break
		}
		leftAt := since - age
		from := newcomerColumn(leftAt, lasts, teapot.width)
		level := 1 - float32(age)/(beads*stepsPerBead)
		setNewcomer(f, from+spoutColumn+age/12, newcomerRow(sky, teapot, from)+spoutRow-min(1, age/20),
			scaled(teaColor, int(256*level)), way)
	}
	printNewcomer(f, teapot, x, newcomerRow(sky, teapot, x), way)
}

// The cow of the nursery rhyme gallops in along the Earth, and jumps over the moon that waits for it on the far
// side.
const (
	cowLasts     = 13 * stepsPerSecond
	cowSetsOff   = 2 * stepsPerSecond
	cowIsGone    = 12 * stepsPerSecond
	cowMoonFades = 45
)

var (
	cowInks = map[byte]frame.Color{
		'w': {R: 226, G: 222, B: 214}, 'b': {R: 92, G: 56, B: 36}, 'p': {R: 255, G: 128, B: 140},
		'h': {R: 236, G: 196, B: 110}, 'y': {R: 255, G: 204, B: 64},
	}
	cowStretched = newStamp(cowInks,
		"b.......h.h.",
		".wwbbwwwwwb.",
		".wwbbwwbwwww",
		".wwwwwbbw.pp",
		".wwppwwww...",
		"ww......www.")
	cowGathered = newStamp(cowInks,
		"........h.h.",
		"bwwbbwwwwwb.",
		".wwbbwwbwwww",
		".wwwwwbbw.pp",
		".wwppwwww...",
		"..ww..ww....")
	jumpedMoon = newStamp(cowInks,
		".yyy.",
		"yy...",
		"yy...",
		"yy..y",
		".yyy.")
)

func drawCowOverTheMoon(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		moonLeft, moonMiddle = 51, 53
		// moonDepth is how far the moon is below the top of the leap, with a dark row between it and the cow
		moonDepth = 7
		// leapHalf is how many columns before the moon the cow leaps, and how many after it that it lands
		leapHalf = 13
	)
	leapTop := sky.top
	if newcomerHasFoot(sky) {
		leapTop = sky.bottom - 14
	}
	moonLight := newcomerLight(since, cowLasts, cowMoonFades) * (0.7 + 0.3*breath(uint64(since), 60))
	if level := int(256 * moonLight); level >= faintest {
		for _, pixel := range jumpedMoon.pixels {
			setNewcomer(f, moonLeft+int(pixel.x), leapTop+moonDepth+int(pixel.y), scaled(pixel.c, level), way)
		}
	}

	if since < cowSetsOff || since >= cowIsGone {
		return
	}
	x := newcomerColumn(since-cowSetsOff, cowIsGone-cowSetsOff, cowStretched.width)
	middle := x + cowStretched.width/2
	ground := newcomerGround(min(max(middle, 0), frame.Width-1), sky) - float32(cowStretched.height)
	picture := cowGathered
	if since/8%2 == 0 {
		picture = cowStretched
	}
	fromMoon := float32(middle-moonMiddle) / leapHalf
	leap := max(0, 1-fromMoon*fromMoon)
	if leap > 0 {
		picture = cowStretched
	}
	printNewcomer(f, picture, x, int(ground+(float32(leapTop)-ground)*leap+0.5), way)
}

// The sky whale swims by with slow beats of its tail, and blows a spout of stars.
var (
	skyWhaleInks = map[byte]frame.Color{
		'b': {R: 52, G: 112, B: 190}, 'l': {R: 96, G: 170, B: 236}, 'w': {R: 206, G: 224, B: 236},
		'e': {R: 8, G: 10, B: 20}, 'f': {R: 36, G: 78, B: 148},
	}
	skyWhaleTailUp = newStamp(skyWhaleInks,
		"l.l.............",
		".l.....lllll....",
		".bb..lbbbbbbbb..",
		"..bbbbbbbbbbbbb.",
		"...bbbbbbbbbebbb",
		".....bbffwwwwww.",
		".......ff.www...")
	skyWhaleTailLevel = newStamp(skyWhaleInks,
		"................",
		".......lllll....",
		"l....lbbbbbbbb..",
		".bbbbbbbbbbbbbb.",
		"l..bbbbbbbbbebbb",
		".....bbffwwwwww.",
		".......ff.www...")
	spoutColor = frame.Color{R: 214, G: 240, B: 255}
)

func drawSkyWhale(f *frame.Frame, since int, way uint32, sky skyBand) {
	const (
		blowsEvery, blowsFor = 5 * stepsPerSecond, 50
		blowHole             = 10
	)
	picture := skyWhaleTailUp
	if since/20%3 == 2 {
		picture = skyWhaleTailLevel
	}
	x := newcomerColumn(since, 20*stepsPerSecond, picture.width)
	// The spout needs a row over the whale's back, beside the one that the picture has there
	y := newcomerRow(sky, picture, x)
	if !newcomerHasFoot(sky) {
		y++
	}
	printNewcomer(f, picture, x, y, way)
	if blown := since % blowsEvery; blown < blowsFor {
		level := surge(blown, 8, blowsFor)
		setNewcomer(f, x+blowHole, y, scaled(spoutColor, int(256*level)), way)
		for side := -1; side <= 1; side += 2 {
			spread := 1 + blown/18
			setNewcomer(f, x+blowHole+side*spread, y-1+blown/36, scaled(spoutColor, int(256*level)), way)
		}
	}
}

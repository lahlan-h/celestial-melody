package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// earthSkyVisitors are what is seen in the sky from the Earth, and so they come only over it, in the little room
// above the globe where nine rows are free from one side to the other.
var earthSkyVisitors = []visitor{
	{name: "total-eclipse", lasts: eclipseLasts, weight: 2, isSeenFromEarthOnly: true, draw: drawTotalEclipse},
	{name: "northern-lights", lasts: auroraLasts, weight: 2, isSeenFromEarthOnly: true, draw: drawNorthernLights},
	{name: "constellation", lasts: constellationLasts, weight: 3, isSeenFromEarthOnly: true, draw: drawConstellation},
}

// standingLight is the light, from 0 to 1, of something that fades in where it stands and out again.
func standingLight(since, lasts, fade int) float32 {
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
	// newMoonColor is as good as black, but is a light all the same, so that no star shows through the moon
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

	moonAside := float32(0)
	if since < eclipseTotal {
		moonAside = touching * (1 - clampUnit(float32(since-eclipseBegins)/(eclipseTotal-eclipseBegins)))
	} else if since > eclipseTotalEnds {
		moonAside = -touching * clampUnit(float32(since-eclipseTotalEnds)/(eclipseEnds-eclipseTotalEnds))
	}
	light := standingLight(since, eclipseLasts, eclipseFades)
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

// The northern lights hang in folds with their feet on the Earth's air, green below and violet above. They
// brighten and pale from one side to the other as they ripple.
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
	light := standingLight(since, auroraLasts, auroraFades)
	begins := int(way % wholeTurn)
	for x := visitMargin; x < frame.Width-visitMargin; x++ {
		foot := rowOverEarthsAir(x, sky)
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

// rowOverEarthsAir is the row in a column that is just over the Earth's air, and no lower than the sky goes.
func rowOverEarthsAir(x int, sky skyBand) float32 {
	const air = 2
	fromMiddle := float64(x) - globeX
	return min(float32(globeY-math.Sqrt((globeRadius+air)*(globeRadius+air)-fromMiddle*fromMiddle)), float32(sky.bottom))
}

// The constellation appears a star at a time, and then the lines are drawn from star to star, as in an atlas of
// the sky.
const (
	constellationLasts = 17 * stepsPerSecond
	constellationFades = 2 * stepsPerSecond
	stepsPerNewStar    = 16
	stepsPerNewLine    = 16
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

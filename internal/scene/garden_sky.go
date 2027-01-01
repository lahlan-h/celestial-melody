package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// skyPoint is a place in the garden's sky.
type skyPoint struct{ x, y int }

// skyFigure is six stars, and which of them a line joins once all six are lit.
type skyFigure struct {
	stars [figureStars]skyPoint
	lines [][2]int
}

// skyFigures are the garden's own constellations, in the order of the year: the key that opens the garden, the cup
// that goes with a book, the moth that comes to the light, and at the target the open book.
var skyFigures = [figureCount]skyFigure{
	{ // The key: its bow, its shaft and its tooth
		[figureStars]skyPoint{{2, 14}, {5, 11}, {5, 17}, {8, 14}, {20, 14}, {20, 18}},
		[][2]int{{0, 1}, {1, 3}, {3, 2}, {2, 0}, {3, 4}, {4, 5}},
	},
	{ // The cup, and a star of steam over it
		[figureStars]skyPoint{{45, 13}, {56, 13}, {47, 19}, {54, 19}, {60, 15}, {50, 10}},
		[][2]int{{0, 1}, {0, 2}, {2, 3}, {3, 1}, {1, 4}, {4, 3}},
	},
	{ // The moth
		[figureStars]skyPoint{{1, 21}, {19, 21}, {10, 23}, {5, 30}, {15, 30}, {10, 27}},
		[][2]int{{0, 2}, {2, 1}, {0, 3}, {1, 4}, {3, 5}, {5, 4}, {2, 5}},
	},
	{ // The open book
		[figureStars]skyPoint{{43, 23}, {52, 25}, {61, 23}, {43, 29}, {52, 31}, {61, 29}},
		[][2]int{{0, 1}, {1, 2}, {0, 3}, {2, 5}, {3, 4}, {4, 5}, {1, 4}},
	},
}

var (
	figureStarColor = frame.Color{R: 255, G: 236, B: 190}
	strayStarColor  = frame.Color{R: 190, G: 212, B: 255}
	figureLineColor = frame.Color{R: 38, G: 52, B: 116}
)

const (
	gardenMoonX, gardenMoonY = 31.5, 11.5
	gardenMoonRadius         = 5.6
	gardenMoonHaloReach      = 19
	// gardenMoonNearlyWhole is how far the shadow's edge is from the moon's middle, of the way to its rim, a day
	// before and after the full and the new moon. What is left lit or dark then is a fifth of an LED wide.
	gardenMoonNearlyWhole = 0.97
	// skyLowest is the row under which no star stands, because the wall does.
	skyLowest = 31
	// countWidth and countHeight are the box in the upper right corner that is kept clear for the number of books.
	countWidth, countHeight = 22, 8
)

// strayStars are the places of the stars that belong to no figure, in the order they are lit. The first lie far
// apart and the later ones gather along a band, so that a year of very many books has a milky way of its own.
var strayStars = scatterStrayStars()

func scatterStrayStars() []skyPoint {
	random := dice(90210)
	var placed []skyPoint
	// Every round over the sky lets the stars stand closer together
	for _, round := range [...]struct {
		until            int
		apart, bandWidth float64
	}{{26, 5, 99}, {50, 3, 16}, {90, 2, 11}, {176, 1, 7}} {
		for try := 0; try < 4000 && len(placed) < round.until; try++ {
			point := skyPoint{int(random.roll() * frame.Width), int(random.roll() * skyLowest)}
			band := 27 - 0.34*float64(point.x)
			if math.Abs(float64(point.y)-band) < round.bandWidth && isFreeSky(point, placed, round.apart) {
				placed = append(placed, point)
			}
		}
	}
	return placed
}

func isFreeSky(point skyPoint, placed []skyPoint, apart float64) bool {
	away := func(x, y float64) float64 { return math.Hypot(float64(point.x)-x, float64(point.y)-y) }
	if point.y < countHeight && point.x >= frame.Width-countWidth ||
		away(gardenMoonX, gardenMoonY) < gardenMoonRadius+2 || away(gateX, gateY) < gateRadius+4 {
		return false
	}
	for _, figure := range skyFigures {
		for _, star := range figure.stars {
			if away(float64(star.x), float64(star.y)) < 2.3 {
				return false
			}
		}
	}
	for _, other := range placed {
		if away(float64(other.x), float64(other.y)) < apart {
			return false
		}
	}
	return true
}

// gardenStar is a star of the sky as it is drawn.
type gardenStar struct {
	twinkling
	color frame.Color
}

// starsOf lights the year's stars: those of the figures in their order, and the strays.
func starsOf(growth gardenGrowth) []gardenStar {
	var lit []gardenStar
	for index := range growth.figureStars {
		point := skyFigures[index/figureStars].stars[index%figureStars]
		lit = append(lit, gardenStar{twinkling{point.x, point.y, 250, 7 + index%5, index * 331}, figureStarColor})
	}
	// The stars that are still to come show faintly where they will be
	for index := growth.figureStars; index < fullGarden; index++ {
		point := skyFigures[index/figureStars].stars[index%figureStars]
		lit = append(lit, gardenStar{twinkling{point.x, point.y, 44, 7 + index%5, index * 331}, strayStarColor})
	}
	for index, point := range strayStars[:min(len(strayStars), growth.strayStars)] {
		// The first of them are stars to look at, and the last only the dust of the band
		level := 62
		switch {
		case index%3 == 0 && index < 90:
			level = 120
		case index >= 90:
			level = 34 + index%3*9
		}
		if index < growth.strayStars-len(strayStars) {
			// Once every star there is room for is lit, another book brightens one of them
			level += 40
		}
		lit = append(lit, gardenStar{twinkling{point.x, point.y, level, 9 + index%11, index * 177}, strayStarColor})
	}
	return lit
}

// paintFigures draws the lines of the figures whose stars are all lit.
func paintFigures(f *frame.Frame, litStars int) {
	for _, figure := range skyFigures[:litStars/figureStars] {
		for _, line := range figure.lines {
			from, to := figure.stars[line[0]], figure.stars[line[1]]
			across, down := float64(to.x-from.x), float64(to.y-from.y)
			dots := max(math.Abs(across), math.Abs(down))
			for dot := 1.0; dot < dots; dot++ {
				x, y := float64(from.x)+across*dot/dots, float64(from.y)+down*dot/dots
				f.Set(int(math.Round(x)), int(math.Round(y)), figureLineColor)
			}
		}
	}
}

var (
	gardenMoonBright = frame.Color{R: 224, G: 214, B: 186}
	gardenMoonShadow = frame.Color{R: 18, G: 24, B: 48}
	gardenMoonHalo   = frame.Color{R: 30, G: 42, B: 92}
	gardenMoonSea    = frame.Color{R: 168, G: 162, B: 150}
	// gardenMoonSeas are the dark plains as they stand from the southern half of the world, in LEDs from the middle.
	gardenMoonSeas = [...]struct{ x, y, radius float32 }{{1.8, 1.9, 1.7}, {-0.6, 2.4, 1.2}, {2.6, -0.4, 1.2},
		{-2.8, 0.4, 1.4}, {-1.4, -2.8, 0.8}}
)

// gardenMoon is the moon over the garden. Until the clock has been set nobody knows its phase, and it is not up.
type gardenMoon struct {
	isUp, southern bool
	// elongation is how far round from the sun it is, in half degrees: see moonElongation.
	elongation int
}

// hangsAs reports whether the moon is in the sky the same way as another, whatever its phase.
func (m gardenMoon) hangsAs(other gardenMoon) bool {
	return m.isUp == other.isUp && m.southern == other.southern
}

func gardenMoonNow(in *Inputs) gardenMoon {
	if !in.ClockSynced {
		return gardenMoon{}
	}
	return gardenMoon{true, in.Southern, int(2 * moonElongation(in.Now))}
}

// litShare is how much of the moon is lit, from 0 to 1.
func (m gardenMoon) litShare() float32 {
	return float32(1-math.Cos(float64(m.elongation)*math.Pi/360)) / 2
}

// paint draws the moon the way up that it hangs over the owner, lit on the side that drawMoon lights. Its light in
// the sky grows and shrinks with it.
func (m gardenMoon) paint(f *frame.Frame) {
	if !m.isUp {
		return
	}
	edge, isWaning := 1-2*m.litShare(), m.elongation > 360
	// Within a day of the full and of the new moon the shadow's edge moves out past the rim, so that the one is lit
	// to its rim and the other dark to it. A rim half lit would change sides at that moment, in one frame
	pastRim := clampUnit((max(edge, -edge) - gardenMoonNearlyWhole) / (1 - gardenMoonNearlyWhole))
	for y := range skyLowest {
		for x := range frame.Width {
			across, down := float32(x)-gardenMoonX, float32(y)-gardenMoonY
			out := squareRoot(across*across + down*down)
			if near := 1 - out/gardenMoonHaloReach; near > 0 {
				glow(f, x, y, gardenMoonHalo, int(256*near*near*(0.25+0.75*m.litShare())))
			}
			inside := clampUnit(gardenMoonRadius - out + 0.5)
			if inside == 0 {
				continue
			}
			if !m.southern {
				across, down = -across, -down
			}
			half := squareRoot(max(0, gardenMoonRadius*gardenMoonRadius-down*down)) + pastRim
			lit := clampUnit(-across - edge*half + 0.5)
			if isWaning {
				lit = clampUnit(across - edge*half + 0.5)
			}
			color := gardenMoonBright
			for _, sea := range gardenMoonSeas {
				if (across-sea.x)*(across-sea.x)+(down-sea.y)*(down-sea.y) < sea.radius*sea.radius {
					color = gardenMoonSea
				}
			}
			lay(f, x, y, mixed(gardenMoonShadow, color, lit), int(256*inside))
		}
	}
}

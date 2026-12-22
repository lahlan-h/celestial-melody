package special

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// YearsEndLead is how long before midnight the piece has to start for its last grain to land on midnight.
const YearsEndLead = 10 * time.Second

// The moments of the piece, in steps since it began.
const (
	yearsEndMidnight    = int(YearsEndLead / time.Second * stepsPerSecond)
	yearsEndTurnBegins  = yearsEndMidnight + 16
	yearsEndTurnEnds    = yearsEndMidnight + 50
	yearsEndGlassBreaks = yearsEndMidnight + 54
	yearsEndOver        = yearsEndMidnight + 150

	// lastGrainFalls is how long before midnight the last grain has to pass the neck.
	lastGrainFalls = 14
)

const (
	mostDays = 366
	// neckRow is the first row below the neck, and bulbRows is how many rows a bulb has inside.
	neckRow  = 32
	bulbRows = 27
	// widestBulb is half the inside of a bulb where it is widest.
	widestBulb = 18
)

var (
	glassColor    = frame.Color{R: 62, G: 100, B: 118}
	glassCapColor = frame.Color{R: 0xad, G: 0xd8, B: 0xe6}
	freshColor    = frame.Color{R: 255, G: 255, B: 255}
)

// seasonColors are the colours of the year from January to December, at even steps, and round to January.
var seasonColors = [...]frame.Color{
	{R: 130, G: 200, B: 255}, {R: 90, G: 220, B: 190}, {R: 90, G: 215, B: 70}, {R: 190, G: 225, B: 40},
	{R: 255, G: 205, B: 30}, {R: 255, G: 160, B: 20}, {R: 255, G: 100, B: 20}, {R: 235, G: 50, B: 40},
	{R: 190, G: 50, B: 130}, {R: 110, G: 90, B: 230}, {R: 120, G: 170, B: 255},
}

// yearsEnd is the last ten seconds of the year in an hourglass that holds one grain of sand for each day, in
// the colours of the seasons. The last grain lands at midnight; the glass turns over, and the same days pour
// out of it as the number of the new year.
type yearsEnd struct {
	tables *yearsEndTables

	started   bool
	firstTick uint64

	year    *sandYear
	glass   hourglass
	flights []grainFlight
	// sandFlights is how many of the flights are sand. The others are the glass, which becomes stars.
	sandFlights int
}

// NewYearsEnd makes the piece for the end of the year it is first drawn in.
func NewYearsEnd() scene.Finite {
	tables := sharedYearsEndTables()
	const digitPixels = 4 * 3 * 5 * numberScale * numberScale
	return &yearsEnd{
		tables:  tables,
		flights: make([]grainFlight, 0, max(digitPixels, mostDays)+len(tables.stars)),
	}
}

func (s *yearsEnd) Draw(f *frame.Frame, in *scene.Inputs) {
	if !s.started {
		s.started, s.firstTick = true, in.Tick
		s.begin(in.Now.Year())
	}
	elapsed := stepsSince(s.firstTick, in)
	for s.glass.tick < min(elapsed, yearsEndMidnight) {
		s.glass.step()
	}

	switch {
	case elapsed < yearsEndTurnBegins:
		s.tables.drawGlass(f, &s.glass, &s.year.colors)
		if elapsed >= yearsEndMidnight {
			s.lightTheYear(f, elapsed-yearsEndMidnight)
		}
	case elapsed < yearsEndGlassBreaks:
		drawTurning(f, &s.year.midnight,
			float32(elapsed-yearsEndTurnBegins)/float32(yearsEndTurnEnds-yearsEndTurnBegins))
	default:
		s.drawFlights(f, elapsed)
	}
}

// Done reports whether the new year has been read.
func (s *yearsEnd) Done(in *scene.Inputs) bool {
	return s.started && stepsSince(s.firstTick, in) >= yearsEndOver
}

func (s *yearsEnd) begin(year int) {
	s.year = &s.tables.ordinary
	if daysIn(year) == mostDays {
		s.year = &s.tables.leap
	}
	s.glass = s.year.full
	s.planFlights(year + 1)
}

func daysIn(year int) int {
	return time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC).YearDay()
}

// lightTheYear runs the light of the last grain up through the heap.
func (s *yearsEnd) lightTheYear(f *frame.Frame, sinceMidnight int) {
	const (
		floor       = neckRow + bulbRows
		frontRows   = 7
		rowsPerTick = 3
	)
	front := floor - 1 - sinceMidnight*rowsPerTick
	for y := max(front, neckRow+1); y < min(front+frontRows, floor); y++ {
		for x := range frame.Width {
			if s.glass.cells[y][x] != 0 {
				f.Set(x, y, frame.Mix(f.At(x, y), freshColor, 170))
			}
		}
	}
}

// drawTurning draws the glass on its way round, half a turn from t of 0 to 1.
func drawTurning(f, glass *frame.Frame, t float32) {
	// Heavy to start, and it swings a little past before it stands
	const upright = 0.78
	turned := easeInOut(t / upright)
	if t > upright {
		past := min(1, (t-upright)/(1-upright))
		turned += 0.035 * float32(math.Sin(float64(past)*math.Pi))
	}
	sin, cos := math.Sincos(float64(turned) * math.Pi)
	c, s := int(cos*65536), int(sin*65536)

	f.Clear()
	const middle = 63*32768 + 32768 // 31.5, and half a pixel to round
	for y := range frame.Height {
		// Each pixel looks back to where it was before the turn
		sourceX := middle + (-63*c+(2*y-63)*s)/2
		sourceY := middle + (63*s+(2*y-63)*c)/2
		for x := range frame.Width {
			f.Set(x, y, glass.At(sourceX>>16, sourceY>>16))
			sourceX += c
			sourceY -= s
		}
	}
}

type sandPlace struct{ x, y int16 }

// grainFlight takes a pixel of the turned glass to its place in the number of the new year or in a star.
type grainFlight struct {
	from, to      sandPlace
	begins, lasts int16
	color         frame.Color
}

// planFlights sends every grain of the turned glass to a pixel of the new year's number, the lowest to the
// lowest, and the glass itself to the logo's stars.
func (s *yearsEnd) planFlights(newYear int) {
	random := grainRandom(0x2027)
	var number frame.Frame
	drawYearNumber(&number, newYear)

	// Everything from its lowest row up
	var sandRoom, glassRoom, numberRoom [frame.Width * frame.Height]sandPlace
	sand, glass, places := sandRoom[:0], glassRoom[:0], numberRoom[:0]
	for y := frame.Height - 1; y >= 0; y-- {
		for x := range frame.Width {
			at := sandPlace{int16(x), int16(y)}
			before := beforeTheTurn(at)
			if s.tables.outline[before.y][before.x] != notGlass {
				glass = append(glass, at)
			} else if s.year.spent.cells[before.y][before.x] != 0 {
				sand = append(sand, at)
			}
			if number.At(x, y) != (frame.Color{}) {
				places = append(places, at)
			}
		}
	}

	s.flights = s.flights[:0]
	s.sandFlights = max(len(places), len(sand))
	for index := range s.sandFlights {
		from := sand[index*len(sand)/s.sandFlights]
		s.flights = append(s.flights, grainFlight{
			from: from, to: places[index*len(places)/s.sandFlights],
			begins: int16(yearsEndGlassBreaks + index*26/s.sandFlights + int(random.unit()*5)),
			lasts:  int16(12 + int(random.unit()*3)),
			color:  s.colorAtMidnight(from),
		})
	}
	for index, star := range s.tables.stars {
		from := glass[index*len(glass)/len(s.tables.stars)]
		s.flights = append(s.flights, grainFlight{
			from: from, to: star,
			begins: int16(yearsEndGlassBreaks + 10 + int(random.unit()*22)),
			lasts:  int16(22 + int(random.unit()*8)),
			color:  s.colorAtMidnight(from),
		})
	}
}

// beforeTheTurn is where a pixel of the turned glass was while it stood the other way up.
func beforeTheTurn(at sandPlace) sandPlace {
	return sandPlace{frame.Width - 1 - at.x, frame.Height - 1 - at.y}
}

func (s *yearsEnd) colorAtMidnight(turned sandPlace) frame.Color {
	before := beforeTheTurn(turned)
	return s.year.midnight.At(int(before.x), int(before.y))
}

// numberScale is how many of the panel's pixels each pixel of the lettering is wide and tall.
const numberScale = 3

// drawYearNumber writes the number of a year across the middle. It is the only text of the piece.
func drawYearNumber(f *frame.Frame, year int) {
	const left, top = 10, 27
	var digits [8]byte
	var small frame.Frame
	width := font.Draw(&small, 0, 0, string(strconv.AppendInt(digits[:0], int64(year), 10)), freshColor)
	for y := range font.Height {
		for x := range width {
			if small.At(x, y) != (frame.Color{}) {
				f.FillRect(left+x*numberScale, top+y*numberScale, numberScale, numberScale, freshColor)
			}
		}
	}
}

func (s *yearsEnd) drawFlights(f *frame.Frame, elapsed int) {
	f.Clear()
	for index := range s.flights {
		flight := &s.flights[index]
		age := elapsed - int(flight.begins)
		color := flight.color
		if index >= s.sandFlights {
			// The glass takes on the colour of the stars as it goes
			color = frame.Mix(color, glassCapColor, uint8(max(0, min(255, age*12))))
		}
		switch {
		case age <= 0:
			lightPixel(f, int(flight.from.x), int(flight.from.y), color)
		case age >= int(flight.lasts):
			// It lands bright and settles to its own colour
			if landed := age - int(flight.lasts); landed < 8 {
				color = frame.Mix(color, freshColor, uint8(200-landed*25))
			}
			f.Set(int(flight.to.x), int(flight.to.y), color)
		default:
			// Along at a speed that falls and up or down at one that grows, so the sand pours in an arc
			part := age * 256 / int(flight.lasts)
			across, down := int(flight.to.x-flight.from.x), int(flight.to.y-flight.from.y)
			x := int(flight.from.x) + (across*part*(512-part)+32768)>>16
			y := int(flight.from.y) + (down*part*part+32768)>>16
			lightPixel(f, x, y, color)
		}
	}
}

// lightPixel lights a pixel at least as much as the colour, so that grains that cross do not put each other
// out.
func lightPixel(f *frame.Frame, x, y int, c frame.Color) {
	under := f.At(x, y)
	f.Set(x, y, frame.Color{R: max(under.R, c.R), G: max(under.G, c.G), B: max(under.B, c.B)})
}

// yearsEndTables is everything about the piece that is the same every year.
type yearsEndTables struct {
	outline        [frame.Height][frame.Width]glassPart
	stars          []sandPlace
	ordinary, leap sandYear
}

type glassPart uint8

const (
	notGlass glassPart = iota
	glassWall
	glassCap
)

// sandYear is the sand of a year of so many days.
type sandYear struct {
	// full is the glass as the piece begins, and spent is the glass at midnight.
	full, spent hourglass
	// colors is indexed by grain.
	colors [mostDays]frame.Color
	// midnight is spent as it is drawn, which is what turns over.
	midnight frame.Frame
}

// sharedYearsEndTables runs the sand of both kinds of year to its end, because which day a grain is depends
// on when it leaves the upper bulb. That is too much work for the moment the piece starts in, so it is done
// for the first piece made and kept.
var sharedYearsEndTables = sync.OnceValue(func() *yearsEndTables {
	tables := &yearsEndTables{stars: logoStars()}
	for y := range frame.Height {
		for x := range frame.Width {
			tables.outline[y][x] = glassPartAt(x, y)
		}
	}
	tables.fill(&tables.ordinary, mostDays-1)
	tables.fill(&tables.leap, mostDays)
	return tables
})

func (tables *yearsEndTables) fill(year *sandYear, days int) {
	year.full = newHourglass(days)
	year.spent = year.full
	for year.spent.tick < yearsEndMidnight {
		year.spent.step()
	}
	for day, grain := range year.spent.passed[:days] {
		at := day * (len(seasonColors) - 1) * 256 / days
		year.colors[grain] = frame.Mix(seasonColors[at>>8], seasonColors[at>>8+1], uint8(at))
	}
	tables.drawGlass(&year.midnight, &year.spent, &year.colors)
}

func (tables *yearsEndTables) drawGlass(f *frame.Frame, glass *hourglass, colors *[mostDays]frame.Color) {
	f.Clear()
	for y := range frame.Height {
		for x := range frame.Width {
			switch part := tables.outline[y][x]; {
			case part == glassWall:
				f.Set(x, y, glassColor)
			case part == glassCap:
				f.Set(x, y, glassCapColor)
			case glass.cells[y][x] != 0:
				f.Set(x, y, colors[glass.cells[y][x]-1])
			}
		}
	}
}

// logoStars returns the pixels of the logo's stars. They are the only bluish ones of the logo at rest.
func logoStars() []sandPlace {
	resting, err := scene.New("rest")
	if err != nil {
		// The scene is in the program or it is not, and the tests make this piece
		panic(err)
	}
	var logo frame.Frame
	resting.Draw(&logo, &scene.Inputs{TicksPerSecond: stepsPerSecond})
	var stars []sandPlace
	for y := range frame.Height {
		for x := range frame.Width {
			if color := logo.At(x, y); color.B > color.R {
				stars = append(stars, sandPlace{int16(x), int16(y)})
			}
		}
	}
	return stars
}

// bulbHalfWidth is half the inside of the glass, so many rows from its neck.
func bulbHalfWidth(fromNeck int) int {
	const shoulder = 21
	t := float32(fromNeck) / shoulder
	if t >= 1 {
		return widestBulb
	}
	return 1 + int((widestBulb-1)*(0.25*t+0.75*t*t*(3-2*t))+0.5)
}

func insideGlass(x, y int) bool {
	fromNeck := y - neckRow
	if fromNeck < 0 {
		fromNeck = -fromNeck - 1
	}
	if fromNeck >= bulbRows {
		return false
	}
	half := bulbHalfWidth(fromNeck)
	return x >= frame.Width/2-half && x < frame.Width/2+half
}

func glassPartAt(x, y int) glassPart {
	const topCap, bottomCap = neckRow - bulbRows - 1, neckRow + bulbRows
	switch {
	case insideGlass(x, y):
		return notGlass
	case y == topCap || y == bottomCap:
		if x >= 11 && x < 53 {
			return glassCap
		}
	case y > topCap && y < bottomCap:
		// Beside the inside, and under the slope of the upper bulb or over that of the lower one
		awayFromNeck := 1
		if y < neckRow {
			awayFromNeck = -1
		}
		if insideGlass(x-1, y) || insideGlass(x+1, y) || insideGlass(x, y+awayFromNeck) {
			return glassWall
		}
	}
	return notGlass
}

// hourglass is the sand as grains that each fill a pixel.
type hourglass struct {
	days, tick int
	random     grainRandom
	// cells holds one more than the number of the grain that is there, and 0 where there is none.
	cells [frame.Height][frame.Width]int16
	// movedIn is the pass in which each grain last moved, so that none moves twice in one.
	movedIn [mostDays]int32
	// passed lists the grains that have gone through the neck, in that order.
	passed  [mostDays]int16
	through int
}

// newHourglass fills the upper bulb from the neck up with a grain for each day.
func newHourglass(days int) hourglass {
	glass := hourglass{days: days, random: 0x365}
	placed := 0
	for fromNeck := 0; placed < days; fromNeck++ {
		half := bulbHalfWidth(fromNeck)
		for x := frame.Width/2 - half; x < frame.Width/2+half && placed < days; x++ {
			placed++
			glass.cells[neckRow-1-fromNeck][x] = int16(placed)
		}
	}
	return glass
}

// step moves the sand on by a tick. The neck lets through only what is due, so that the last grain is on
// time.
func (glass *hourglass) step() {
	const (
		passesPerTick = 2
		leftmost      = frame.Width/2 - widestBulb - 1
		columns       = 2 * (widestBulb + 1)
	)
	glass.tick++
	due := min(glass.days, glass.days*glass.tick/(yearsEndMidnight-lastGrainFalls))
	for each := range passesPerTick {
		pass := int32(glass.tick*passesPerTick + each)
		for y := neckRow + bulbRows - 2; y >= neckRow-bulbRows; y-- {
			for column := range columns {
				// Alternate the side the row is swept from, so the heap does not lean
				x := leftmost + column
				if (y+int(pass))%2 == 0 {
					x = leftmost + columns - 1 - column
				}
				grain := glass.cells[y][x] - 1
				if grain < 0 || glass.movedIn[grain] == pass {
					continue
				}
				if y == neckRow-1 {
					if glass.through < due && glass.free(x, y+1) {
						glass.passed[glass.through] = grain
						glass.through++
						glass.move(x, y, x, pass)
					}
					continue
				}

				side := 1
				if glass.random.next()&256 != 0 {
					side = -1
				}
				for _, toX := range [...]int{x, x + side, x - side} {
					if glass.free(toX, y+1) {
						glass.move(x, y, toX, pass)
						break
					}
				}
			}
		}
	}
}

func (glass *hourglass) free(x, y int) bool { return glass.cells[y][x] == 0 && insideGlass(x, y) }

// move lets the grain at (x, y) down a row, into column toX.
func (glass *hourglass) move(x, y, toX int, pass int32) {
	cell := glass.cells[y][x]
	glass.cells[y][x], glass.cells[y+1][toX] = 0, cell
	glass.movedIn[cell-1] = pass
}

// grainRandom is a xorshift generator. The sand depends on its every number, so it is here and not from a
// library.
type grainRandom uint32

func (r *grainRandom) next() uint32 {
	*r ^= *r << 13
	*r ^= *r >> 17
	*r ^= *r << 5
	return uint32(*r)
}

// unit returns a number from 0 up to 1.
func (r *grainRandom) unit() float32 { return float32(r.next()>>8) / (1 << 24) }

package special

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/orbit"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// The dates and places of these tests are made up: round numbers, in no town.
var (
	inTheSouth      = Place{Latitude: -36, Longitude: 140, Zone: zoneNamed("Australia/Adelaide")}
	inQueensland    = Place{Latitude: -20, Longitude: 145, Zone: zoneNamed("Australia/Brisbane")}
	anniversaryDate = time.Date(2024, time.March, 9, 0, 0, 0, 0, time.UTC)
	// Eighteen days later the Moon is nearly full, and up at midnight
	moonlitDate = time.Date(2024, time.March, 28, 0, 0, 0, 0, time.UTC)
)

func zoneNamed(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return zone
}

func midnightOf(date time.Time, from Place) float64 {
	return daysSince2000(time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, from.Zone))
}

func degreesApart(a, b vector) float64 { return math.Acos(min(1, a.dot(b))) / radiansPerDegree }

func star(name string) vector {
	s := brightStars[starNamed(name)]
	return fromEquatorial(float64(s.ascension), float64(s.declination))
}

func altitudeOf(v vector) float64 { return math.Asin(v.z) / radiansPerDegree }

// azimuthOf is in degrees from north through east.
func azimuthOf(v vector) float64 {
	return math.Mod(math.Atan2(v.x, v.y)/radiansPerDegree+360, 360)
}

// The places are from JPL Horizons, fetched on 22 December 2026: right ascension and declination from the
// centre of the Earth, azimuth and altitude (without the air's bending) from the place itself.
func TestTheMoonAndPlanetsAreWhereHorizonsPutsThemAtMidnight(t *testing.T) {
	// From the ground the Moon is up to a degree lower than from the centre of the Earth, which is where the
	// piece reckons from
	const moonWithin, moonFromTheGround, planetWithin = 0.35, 1.35, 0.15
	moon := func(days float64) vector { return moonPlace(days) }
	planet := func(planet orbit.Planet) func(float64) vector {
		return func(days float64) vector { return planetPlace(planet, days) }
	}
	for _, known := range []struct {
		name                   string
		from                   Place
		date                   time.Time
		where                  func(days float64) vector
		ascension, declination float64
		azimuth, altitude      float64
	}{
		{"Moon", inTheSouth, anniversaryDate, moon, 326.17844, -17.99892, 176.777, -36.857},
		{"Venus", inTheSouth, anniversaryDate, planet(orbit.Venus), 328.12718, -13.92999, 178.989, -40.177},
		{"Mars", inTheSouth, anniversaryDate, planet(orbit.Mars), 321.24099, -16.35246, 170.731, -37.248},
		{"Jupiter", inTheSouth, anniversaryDate, planet(orbit.Jupiter), 40.16006, 14.68637, 271.488, -23.676},
		{"Saturn", inTheSouth, anniversaryDate, planet(orbit.Saturn), 342.62922, -9.13560, 198.702, -43.178},

		{"Moon", inQueensland, anniversaryDate, moon, 326.48254, -17.87890, 157.778, -50.129},
		{"Venus", inQueensland, anniversaryDate, planet(orbit.Venus), 328.15242, -13.92192, 157.818, -53.750},
		{"Mars", inQueensland, anniversaryDate, planet(orbit.Mars), 321.25705, -16.34756, 149.890, -48.688},
		{"Jupiter", inQueensland, anniversaryDate, planet(orbit.Jupiter), 40.16382, 14.68760, 274.719, -33.984},
		{"Saturn", inQueensland, anniversaryDate, planet(orbit.Saturn), 342.63160, -9.13466, 182.395, -60.968},

		{"Moon", inTheSouth, moonlitDate, moon, 209.18584, -13.55667, 69.876, 46.031},
		{"Jupiter", inTheSouth, moonlitDate, planet(orbit.Jupiter), 43.86282, 15.85056, 263.438, -36.440},
		{"Moon", inQueensland, moonlitDate, moon, 209.42041, -13.66475, 82.101, 60.923},
		{"Jupiter", inQueensland, moonlitDate, planet(orbit.Jupiter), 43.86716, 15.85186, 271.766, -48.343},
	} {
		days := midnightOf(known.date, known.from)
		within, fromTheGround := planetWithin, planetWithin
		if known.name == "Moon" {
			within, fromTheGround = moonWithin, moonFromTheGround
		}
		place := known.where(days)
		off := degreesApart(place, fromEquatorial(known.ascension, known.declination))

		over := known.from.overhead(known.from.turned(days))
		sinAzimuth, cosAzimuth := math.Sincos(known.azimuth * radiansPerDegree)
		sinAltitude, cosAltitude := math.Sincos(known.altitude * radiansPerDegree)
		seen := over.see(place)
		offSeen := degreesApart(seen, vector{cosAltitude * sinAzimuth, cosAltitude * cosAzimuth, sinAltitude})

		t.Logf("%s, latitude %v, %s: %.3f degrees off among the stars, %.3f over the place",
			known.name, known.from.Latitude, known.date.Format(time.DateOnly), off, offSeen)
		if off > within || offSeen > fromTheGround {
			t.Errorf("%s at latitude %v on %s is %.2f degrees off among the stars and %.2f over the place",
				known.name, known.from.Latitude, known.date.Format(time.DateOnly), off, offSeen)
		}
	}
}

func TestTheMoonIsLitAsHorizonsHasIt(t *testing.T) {
	for _, known := range []struct {
		date       time.Time
		litPercent float64
	}{{anniversaryDate, 5.10}, {moonlitDate, 95.37}} {
		days := midnightOf(known.date, inTheSouth)
		lit := 50 * (1 - moonPlace(days).dot(sunPlace(days)))
		if math.Abs(lit-known.litPercent) > 1.5 {
			t.Errorf("on %s the Moon is %.1f%% lit, want %.1f%%",
				known.date.Format(time.DateOnly), lit, known.litPercent)
		}
	}
}

// Separations in seconds of arc and position angles of Alpha Centauri's two suns, as observed.
func TestAlphaCentauriAgreesWithObservation(t *testing.T) {
	for _, observed := range []struct{ year, separation, angle float64 }{
		{2016.1, 4.0, 300}, {2020.0, 5.49, 345.3},
	} {
		x, y := centauriApart(observed.year)
		sinW, cosW := math.Sincos(centauriArgument * radiansPerDegree)
		u, v := x*cosW-y*sinW, (x*sinW+y*cosW)*math.Cos(centauriTilt*radiansPerDegree)
		separation := math.Hypot(u, v)
		angle := math.Mod(math.Atan2(v, u)/radiansPerDegree+centauriNode+720, 360)
		if math.Abs(separation-observed.separation) > 0.35 || math.Abs(angle-observed.angle) > 6 {
			t.Errorf("in %.1f the suns are %.2f apart at %.1f degrees, want %.2f at %.1f",
				observed.year, separation, angle, observed.separation, observed.angle)
		}
	}
}

// Sidereal hour angle and declination, to a degree, from the table of navigation stars.
func TestStarsAgreeWithTheNavigationTable(t *testing.T) {
	places := map[string][2]float64{
		"Ankaa": {354, -42}, "Diphda": {349, -18}, "Achernar": {336, -57}, "Hamal": {328, 23},
		"Aldebaran": {291, 16}, "Rigel": {282, -8}, "Capella": {281, 46}, "Bellatrix": {279, 6},
		"Elnath": {279, 29}, "Alnilam": {276, -1}, "Betelgeuse": {271, 7}, "Canopus": {264, -53},
		"Sirius": {259, -17}, "Adhara": {256, -29}, "Procyon": {245, 5}, "Pollux": {244, 28},
		"Avior": {234, -59}, "LambdaVel": {223, -43}, "Miaplacidus": {222, -70}, "Alphard": {218, -9},
		"Regulus": {208, 12}, "Denebola": {183, 15}, "GammaCrv": {176, -17}, "Acrux": {174, -63},
		"Gacrux": {172, -57}, "Spica": {159, -11}, "Hadar": {149, -60}, "Menkent": {149, -36},
		"Arcturus": {146, 19}, "AlphaCen": {140, -61}, "AlphaLib": {138, -16}, "Antares": {113, -26},
		"Atria": {108, -69}, "Shaula": {97, -37}, "KausAustralis": {84, -34}, "Vega": {81, 39},
		"Nunki": {76, -26}, "Altair": {63, 9}, "Peacock": {54, -57}, "Alnair": {28, -47},
		"Fomalhaut": {16, -30},
	}
	for name, listed := range places {
		if off := degreesApart(star(name), fromEquatorial(360-listed[0], listed[1])); off > 1.2 {
			t.Errorf("%s is %.2f degrees from the table", name, off)
		}
	}
}

// A date that is held stands in the middle, as far from the month to its left as to its right.
func TestEveryDateIsSpacedEvenlyInTheMiddle(t *testing.T) {
	for _, year := range []int{1911, 1996, 2028} {
		for day := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC); day.Year() == year; day = day.AddDate(0, 0, 1) {
			var picture frame.Frame
			writeDate(&picture, day, yearEndOf(day), starWhite, 1, 1)
			gaps, left, right := captionGaps(&picture)
			if len(gaps) != 2 || gaps[0] != dateGap || gaps[1] != dateGap {
				t.Fatalf("%s has gaps of %v columns, want two of %d", day.Format(time.DateOnly), gaps, dateGap)
			}
			if spare := left - (frame.Width - 1 - right); spare < -1 || spare > 1 {
				t.Fatalf("%s runs from column %d to %d, want it in the middle", day.Format(time.DateOnly), left, right)
			}
		}
	}
}

// While the years run by, whatever date is passed fits on the panel beside the year where it is held.
func TestEveryDateFitsWhereAnyOtherIsHeld(t *testing.T) {
	narrowest := yearEndOf(time.Date(1911, time.June, 1, 0, 0, 0, 0, time.UTC))
	for day := time.Date(2028, 1, 1, 0, 0, 0, 0, time.UTC); day.Year() == 2028; day = day.AddDate(0, 0, 1) {
		var picture frame.Frame
		writeDate(&picture, day, narrowest, starWhite, 1, 1)
		if gaps, left, _ := captionGaps(&picture); len(gaps) != 2 || left < 2 {
			t.Fatalf("%s begins at column %d and has gaps of %v", day.Format(time.DateOnly), left, gaps)
		}
	}
}

// captionGaps are the runs of dark columns between the words of a caption, which begins and ends at left and right.
func captionGaps(picture *frame.Frame) (gaps []int, left, right int) {
	left, right = -1, -1
	for x, column := range litCaption(picture) {
		if !slices.Contains(column[:], true) {
			continue
		}
		// One dark column only parts two letters
		if dark := x - right - 1; left >= 0 && dark > 1 {
			gaps = append(gaps, dark)
		}
		if left < 0 {
			left = x
		}
		right = x
	}
	return gaps, left, right
}

// played is a sky piece shown from its first frame, at a tick that is not zero.
type played struct {
	piece  scene.Scene
	inputs scene.Inputs
	frame  frame.Frame
}

func play(t testing.TB, piece scene.Scene, err error, now time.Time) *played {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	inputs := scene.Inputs{Tick: 1000, TicksPerSecond: 30, Now: now, ClockSynced: true}
	return &played{piece: piece, inputs: inputs}
}

// next draws the next frame.
func (p *played) next() *frame.Frame {
	p.piece.Draw(&p.frame, &p.inputs)
	p.inputs.Tick++
	p.inputs.Now = p.inputs.Now.Add(time.Second / 30)
	return &p.frame
}

func meanLevel(picture *frame.Frame) float64 {
	sum := 0
	for _, level := range picture.Pix {
		sum += int(level)
	}
	return float64(sum) / float64(len(picture.Pix)) / 255
}

// checkWholeRun plays a piece through and holds it to what every scene must keep to: it ends when it says, on
// black, and is neither too bright nor flashing on the way.
func checkWholeRun(t *testing.T, showing *played, ticks int) {
	t.Helper()
	finite := showing.piece.(scene.Finite)
	if finite.Done(&showing.inputs) {
		t.Error("the piece is done before it began")
	}
	// A flash is the whole picture going up by a tenth of full white and down again, or the other way round
	const swing, brightest = 0.1, 0.4
	swings, rising, extreme := 0, true, 0.0
	for tick := range ticks {
		if finite.Done(&showing.inputs) {
			t.Fatalf("the piece is done after %d frames, want %d", tick, ticks)
		}
		level := meanLevel(showing.next())
		if level > brightest {
			t.Fatalf("at tick %d the picture is at %.0f%% of full white", tick, level*100)
		}
		if (level > extreme) == rising {
			extreme = level
		} else if math.Abs(level-extreme) > swing {
			swings, rising, extreme = swings+1, !rising, level
		}
	}
	if flashes := swings / 2; flashes > 3 {
		t.Errorf("the picture flashes %d times in the whole run", flashes)
	}
	if !showing.frame.IsBlack() {
		t.Error("the last frame is not black")
	}
	if !finite.Done(&showing.inputs) {
		t.Error("the piece is not done after its last frame")
	}
	if !showing.next().IsBlack() {
		t.Error("the frame after the last is not black")
	}
}

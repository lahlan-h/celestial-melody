package special

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// valentines finds a shape in seven of the brightest stars there are. They stand due north on the evening of
// 14 February. An atlas, printed north side up, has the shape upside down; from the south of the world it is
// the right way up.
type valentines struct {
	started   bool
	firstTick uint64
	// hour is the whole hour when the shape stands due north, and days the same in days since 2000
	hour time.Time
	days float64
	over overhead

	chart  chart
	atlas  []chartLine
	middle vector
	// The two ways round, from the star they share at the top to the one they share at the foot
	ways [2][5]int
}

// The moments of the piece, in steps since it began.
const (
	valentinesTicks = 450

	atlasTick, atlasTicks = 34, 40
	rollTick, rollTicks   = 112, 84
	joinTick, joinTicks   = 150, 92
	meetTick              = joinTick + joinTicks
	blushTick, blushTicks = meetTick + 14, 50
	adviceTick            = 300
	heartFadeTick         = 384

	valentineScale = 41.5

	// The right ascension and declination of the middle of the shape
	heartAscension, heartDeclination = 91.5, 14.5
	// Capella, the foot of the shape, never rises further south than this
	southernmostHeart = -44
)

// NewValentines makes the piece as seen from a place. It fails, with a sentence for the owner, where the heart does not stand upright in the
// north: on the equator and north of it, and so far south that its foot never rises.
func NewValentines(from Place) (scene.Finite, error) {
	if from.Latitude >= 0 || from.Latitude < southernmostHeart {
		return nil, errors.New("The heart stands upright only between the equator and 44 degrees south.")
	}
	s := &valentines{chart: newChart(from), middle: fromEquatorial(heartAscension, heartDeclination)}
	for _, names := range [][]string{
		{"Betelgeuse", "Bellatrix", "Mintaka", "Rigel", "Saiph", "Alnitak", "Betelgeuse"},
		{"Mintaka", "Alnilam", "Alnitak"},
		{"Sirius", "Mirzam"},
		{"Sirius", "Wezen", "Adhara"},
		{"Wezen", "Aludra"},
		{"Castor", "Pollux", "DeltaGem", "XiGem"},
		{"Castor", "EpsilonGem", "Alhena"},
		{"Capella", "Menkalinan", "ThetaAur", "Elnath", "IotaAur", "Capella"},
		{"Elnath", "Aldebaran"},
		{"Aldebaran", "ZetaTau"},
		{"Procyon", "BetaCMi"},
		{"Arneb", "BetaEri"},
	} {
		s.atlas = append(s.atlas, figure(names...)...)
	}
	names := [2][5]string{
		{"Betelgeuse", "Rigel", "Aldebaran", "Capella", "Capella"},
		{"Betelgeuse", "Sirius", "Procyon", "Pollux", "Capella"},
	}
	for way := range names {
		for step, name := range names[way] {
			s.ways[way][step] = starNamed(name)
		}
	}
	return s, nil
}

// northAt is the whole hour nearest to when the middle of the shape stands due north on the evening of
// 14 February.
func northAt(from Place, year int) time.Time {
	const turnedInADay = 360 * earthTurnsInADay
	noon := time.Date(year, time.February, 14, 12, 0, 0, 0, from.Zone)
	toGo := math.Mod(heartAscension-from.turned(daysSince2000(noon)), 360)
	if toGo < 0 {
		toGo += 360
	}
	north := noon.Add(time.Duration(toGo / turnedInADay * 24 * float64(time.Hour)))
	nearest := north.Add(30 * time.Minute).Truncate(time.Minute)
	return nearest.Add(-time.Duration(nearest.Minute()) * time.Minute)
}

// Done reports whether the piece has been shown to its end, which is black.
func (s *valentines) Done(in *scene.Inputs) bool {
	return s.started && stepsSince(s.firstTick, in) >= valentinesTicks
}

func (s *valentines) Draw(f *frame.Frame, in *scene.Inputs) {
	if !s.started {
		s.started, s.firstTick = true, in.Tick
		s.hour = northAt(s.chart.from, in.Now.In(s.chart.from.Zone).Year())
		s.days = daysSince2000(s.hour)
		s.over = s.chart.from.overhead(s.chart.from.turned(s.days))
	}
	tick := stepsSince(s.firstTick, in)
	light := &s.chart.light
	clear(light.levels[:])

	var view lens
	view.scale, view.middleX, view.middleY = valentineScale, 31.5, 28.5
	view.point(s.over.see(s.middle), vector{0, 0, 1})
	turned := easeInOut(float32(tick-rollTick) / rollTicks)
	view.roll(math.Pi * float64(1-turned))

	found := easeInOut(float32(tick-meetTick) / 30)
	night := clampUnit(float32(tick) / 60)
	s.chart.drawLines(s.atlas, &view, &s.over, float32(tick-atlasTick)/atlasTicks, chartBlue,
		0.75*clampUnit(float32(rollTick+34-tick)/34))
	out := clampUnit(float32(valentinesTicks-3-tick) / 22)
	rest := (1 - 0.55*found) * clampUnit(float32(heartFadeTick+30-tick)/30)
	s.chart.drawStars(&view, &s.over, -1.7+4.9*night, rest, tick)
	s.chart.drawMoon(&view, &s.over, s.days, 2.4, clampUnit(float32(tick-14)/20)*rest)
	s.drawHeart(&view, tick, out)
	light.showTrueColors(f)

	advice := clampUnit(float32(tick-adviceTick)/16) * clampUnit(float32(heartFadeTick+26-tick)/16)
	var space [16]byte
	text := appendHour(append(space[:0], "North, "...), s.hour.Hour(), in.TwentyFourHour)
	writeCentredCaption(f, string(text), lightColor{150, 190, 210}, advice)
}

// appendHour writes an hour as the owner reads the time.
func appendHour(text []byte, hour int, twentyFourHour bool) []byte {
	if twentyFourHour {
		return append(text, byte('0'+hour/10), byte('0'+hour%10), ':', '0', '0')
	}
	text = strconv.AppendInt(text, int64((hour+11)%12+1), 10)
	if hour < 12 {
		return append(text, "am"...)
	}
	return append(text, "pm"...)
}

// curve is how fast a smooth line through the places passes each of them, in one coordinate.
func curve(at *[5]float32, way int) (pace [5]float32) {
	last := 4
	if way == 0 {
		// The left side has one star fewer, and names its last one twice
		last = 3
	}
	for index := 1; index < last; index++ {
		pace[index] = (at[index+1] - at[index-1]) * 0.55
	}
	// Fuller over the first star, so that each side is round at the top
	pace[1] *= 1.6
	pace[0] = 1.5*(at[1]-at[0]) - 0.5*pace[1]
	pace[last] = 1.5*(at[last]-at[last-1]) - 0.5*pace[last-1]
	return pace
}

// between is a place on the way from a to b: on the straight line when bend is 0, on the curve at 1.
func between(a, b, paceA, paceB, p, bend float32) float32 {
	straight := a + (b-a)*p
	p2 := p * p
	p3 := p2 * p
	curved := (2*p3-3*p2+1)*a + (p3-2*p2+p)*paceA + (3*p2-2*p3)*b + (p3-p2)*paceB
	return straight + (curved-straight)*bend
}

func (s *valentines) drawHeart(view *lens, tick int, out float32) {
	light := &s.chart.light
	drawn := easeInOut(float32(tick-joinTick) / joinTicks)
	blush := float32(tick-blushTick) / blushTicks
	// The chart's straight lines ease into a drawn curve as the colour passes, a little too far and back
	eased := clampUnit(blush * 0.9)
	bend := easeInOut(eased) + 0.22*sine(int(eased*circle/2))*eased
	fade := easeInOut(float32(tick-heartFadeTick) / 34)
	rose := lightColor{255, 40, 48}
	colors := [2]lightColor{{255, 186, 84}, {120, 190, 255}}

	for way := range s.ways {
		var x, y [5]float32
		var along [5]float32
		for step, star := range s.ways[way] {
			x[step], y[step], _ = view.project(s.over.see(s.chart.stars[star].at))
			if step > 0 {
				dx, dy := x[step]-x[step-1], y[step]-y[step-1]
				along[step] = along[step-1] + squareRoot(dx*dx+dy*dy)
			}
		}
		whole := along[4]
		bendX, bendY := curve(&x, way), curve(&y, way)
		head := drawn * whole
		if drawn > 0 {
			for step := 1; step < 5; step++ {
				length := along[step] - along[step-1]
				if length < 1 {
					continue
				}
				each := 0.75 / length
				for p := float32(0); p < 1; p += each {
					at := along[step-1] + p*length
					if at > head {
						break
					}
					share := at / whole
					// The red star's colour runs down both sides once they have met
					warm := easeInOut((blush*1.3 - share) * 4)
					c := colors[way].toward(rose, warm)
					level := 0.62 + 0.5*clampUnit(1-(head-at)/9)*clampUnit(float32(meetTick+10-tick)/10)
					level += 0.6 * clampUnit(1-max(blush*1.3-share, share-blush*1.3)*9) * clampUnit(blush*8)
					level *= 1 - easeInOut(fade*2-share)
					px := between(x[step-1], x[step], bendX[step-1], bendX[step], p, bend)
					py := between(y[step-1], y[step], bendY[step-1], bendY[step], p, bend)
					light.point(px, py, c, level)
				}
			}
			if drawn < 1 {
				for step := 1; step < 5; step++ {
					if head < along[step] {
						part := (head - along[step-1]) / (along[step] - along[step-1])
						headX := x[step-1] + (x[step]-x[step-1])*part
						headY := y[step-1] + (y[step]-y[step-1])*part
						light.flare(headX, headY, 3.5, colors[way].toward(starWhite, 0.6), 1)
						break
					}
				}
			}
		}
		for step, star := range s.ways[way] {
			if step == 4 && way == 0 {
				continue
			}
			lit := &s.chart.stars[star]
			// Each star answers as it is reached
			answer := clampUnit(1-max(0, head-along[step])/14) * clampUnit(drawn*40)
			if head < along[step]-0.5 {
				answer = 0
			}
			if drawn >= 1 {
				answer = 0
			}
			joined := float32(0)
			if head >= along[step]-0.5 && drawn > 0 {
				joined = 1
			}
			night := clampUnit((float32(tick) - 6*lit.magnitude - 10) / 16)
			s.chart.drawStar(lit, x[step], y[step], 9, night*out, tick)
			if answer > 0 || joined > 0 {
				light.flare(lean(x[step]), lean(y[step]), 3+3*answer,
					lit.c.toward(starWhite, 0.3*answer), (0.4*joined+0.8*answer)*out)
			}
		}
		// Where the two meet
		if since := float32(tick - meetTick); way == 1 && since > -2 && since < 26 {
			light.flare(lean(x[4]), lean(y[4]), 13*(1-since/30),
				lightColor{255, 236, 200}, 1.5*(1-max(since, -since*4)/26))
		}
	}
}

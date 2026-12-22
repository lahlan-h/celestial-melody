package special

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// anniversary shows the sky over the night two people count from, lets it turn once for every year since,
// which brings each star back to where it was, and then goes closer to the star at its heart than an eye can:
// it is two suns, and they have been going round one another all that time.
type anniversary struct {
	// midnight is the moment that the day began
	midnight time.Time
	// yearEnd is where the year ends on the panel, so that this date stands in the middle
	yearEnd   int
	started   bool
	firstTick uint64

	years int
	// The night of the anniversary and the same night this year, in days since 2000
	firstDay, lastDay float64
	// night is how long before midnight the sun had set, in days
	night            float64
	firstTurn        float64
	wheelEnd, closer int

	chart chart
	trail lightMap
	// trailed is the last step that the trail has been drawn on to
	trailed int
	lines   []chartLine
	cross   []chartLine
	rising  []chartLine
	alpha   int
	// pole is the point the sky turns about, and poleY its row once the view has drawn back to it
	pole  vector
	poleY float64
	// lowestTrail is how near the pole a star is, as a cosine, for its trail to reach into the picture
	lowestTrail float64
	// Midway between the Cross and its Pointers, at midnight
	between vector
	// before is how far the sky had turned at that step
	before float64

	// How much of the last of the daylight each pixel of the dome holds: near the sun, and everywhere
	dusk, blue [frame.Width * frame.Height]float32
	// The whole of the two suns' orbits, and the part of them travelled since that night
	ellipse [ellipseDots][2]float64
	passed  [passedDots][2]float64
}

// The moments of the piece, in steps since it began.
const (
	anniversaryTicks = 478

	sunsetTick   = 6
	midnightTick = 106
	crossTick    = 112
	crossTicks   = 38
	poleTick     = 174
	poleTicks    = 24
	wheelTick    = 197
	closeTicks   = 38

	domeScale, domeX, domeY    = 13.6, 31.5, 27.5
	crossScale, crossX, crossY = 135.0, 31.5, 28.0
	poleScale, poleX           = 38.5, 31.5
	// horizonY is where the ground lies below the pole, whatever the latitude. It leaves the date its rows.
	horizonY = 53.36
	// Pixels a second of arc for the two suns' orbit
	orbitScale = 2.05

	ellipseDots = 150
	passedDots  = 120
)

// The colours of the chart lines: of most, of the Cross and its Pointers, and of all as the stars come home.
var (
	chartBlue = lightColor{52, 92, 140}
	crossBlue = lightColor{110, 165, 205}
	homeBlue  = lightColor{173, 216, 230}
)

// NewAnniversary makes the piece for a date, of which only the year, month and day count, as seen from a
// place. It fails, with a sentence for the owner, where the sky it tells of cannot be seen: the Southern Cross and Alpha Centauri must be up
// at the midnight that the date began with.
func NewAnniversary(date time.Time, from Place) (scene.Finite, error) {
	midnight := startOfDay(date.Year(), date.Month(), date.Day(), from.Zone)
	s := &anniversary{midnight: midnight, yearEnd: yearEndOf(midnight), chart: newChart(from), alpha: starNamed("AlphaCen")}
	s.cross = append(figure("Gacrux", "Acrux"), figure("Mimosa", "DeltaCru")...)
	s.cross = append(s.cross, figure("AlphaCen", "Hadar")...)
	for _, names := range [][]string{
		{"Hadar", "EpsilonCen", "ZetaCen", "Menkent"},
		{"EpsilonCen", "GammaCen", "DeltaCen"},
		{"Atria", "BetaTrA", "GammaTrA", "Atria"},
		{"Canopus", "Avior", "IotaCar", "Miaplacidus"},
	} {
		s.lines = append(s.lines, figure(names...)...)
	}
	for _, names := range [][]string{
		{"Acrab", "Dschubba", "Antares", "TauSco", "EpsilonSco", "MuSco", "ZetaSco", "Sargas", "Shaula"},
		{"Betelgeuse", "Bellatrix", "Mintaka", "Alnitak", "Betelgeuse"},
		{"Mintaka", "Rigel", "Saiph", "Alnitak"},
		{"Regulus", "Algieba", "Zosma", "Denebola", "ThetaLeo", "Regulus"},
	} {
		s.rising = append(s.rising, figure(names...)...)
	}
	s.firstDay = daysSince2000(midnight)
	s.firstTurn = from.turned(s.firstDay)

	that := from.overhead(s.firstTurn)
	if from.Latitude >= 0 || !s.chart.areUp(s.cross, &that) {
		return nil, errors.New("The Southern Cross is not in the sky there at midnight on that date.")
	}
	s.between = that.see(fromEquatorial(203, -60.5))

	sin, cos := math.Sincos(-from.Latitude * radiansPerDegree)
	s.pole = vector{0, -cos, sin}
	s.poleY = horizonY - 2*poleScale*math.Tan(-from.Latitude*radiansPerDegree/2)
	corner := math.Hypot(poleX, max(s.poleY, horizonY-s.poleY)) / (2 * poleScale)
	s.lowestTrail = (1 - corner*corner) / (1 + corner*corner)

	s.setSun()
	for index := range s.ellipse {
		x, y := centauriApart(centauriNearest + centauriPeriod*float64(index)/ellipseDots)
		s.ellipse[index] = [2]float64{x, y}
	}
	return s, nil
}

// setSun finds when the sun went down that evening, and lays its glow over the dome from where it did. In a
// summer without a sunset the night has no length, and in a winter without a sunrise it is half a day long.
func (s *anniversary) setSun() {
	const (
		minute = 1.0 / (24 * 60)
		// The upper edge of the sun touches the horizon when its middle is 0.83 degrees below, as a sine
		sunset = -0.0145
	)
	var sun vector
	for s.night = 0; s.night < 0.5; s.night += minute {
		day := s.firstDay - s.night
		o := s.chart.from.overhead(s.chart.from.turned(day))
		if sun = o.see(sunPlace(day)); sun.z > sunset {
			break
		}
	}
	for y := range frame.Height {
		for x := range frame.Width {
			// The dome's projection, backwards
			dx, dy := (float64(x)-domeX)/(2*domeScale), (float64(y)-domeY)/(2*domeScale)
			square := dx*dx + dy*dy
			if square > 1.02 {
				continue
			}
			look := vector{-2 * dx / (1 + square), -2 * dy / (1 + square), (1 - square) / (1 + square)}
			near := max(0, look.dot(sun))
			s.dusk[y*frame.Width+x] = float32(math.Pow(near, 6) * (1 - 0.6*look.z))
			s.blue[y*frame.Width+x] = float32(0.45 + 0.55*near)
		}
	}
}

func (s *anniversary) begin(in *scene.Inputs) {
	s.started, s.firstTick = true, in.Tick
	// Played on any other day, it shows the last anniversary there was
	date := s.midnight.Add(12 * time.Hour)
	firstYear := date.Year()
	year, month, day := in.Now.In(s.midnight.Location()).Date()
	last := inYear(date, year)
	if time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Before(last) {
		last = inYear(date, year-1)
	}
	s.years = max(0, last.Year()-firstYear)
	s.lastDay = s.firstDay
	s.wheelEnd = wheelTick + 12
	if s.years > 0 {
		// Whole days, so that the stars come home even when that night had summer time and this one has not
		s.lastDay += math.Round(last.Sub(inYear(date, firstYear)).Hours() / 24)
		s.wheelEnd = wheelTick + min(80+10*s.years, 130)
	}
	s.closer = s.wheelEnd + 16
	s.before, s.trailed = s.firstTurn, wheelTick-1
	from, to := yearOf(s.firstDay), yearOf(s.lastDay)
	for index := range s.passed {
		x, y := centauriApart(from + (to-from)*float64(index)/(passedDots-1))
		s.passed[index] = [2]float64{x, y}
	}
}

// Done reports whether the piece has been shown to its end, which is black.
func (s *anniversary) Done(in *scene.Inputs) bool {
	return s.started && stepsSince(s.firstTick, in) >= anniversaryTicks
}

func (s *anniversary) Draw(f *frame.Frame, in *scene.Inputs) {
	if !s.started {
		s.begin(in)
	}
	tick := stepsSince(s.firstTick, in)
	light := &s.chart.light
	clear(light.levels[:])

	if tick < wheelTick {
		s.drawEvening(tick)
	} else {
		s.drawYears(tick)
	}
	if out := clampUnit(float32(anniversaryTicks-2-tick) / 9); out < 1 {
		light.dim(out)
	}
	light.showTrueColors(f)
	s.drawCaption(f, tick)
}

// drawEvening runs the hours from sunset to midnight, seen lying on one's back with feet to the south, goes
// to the Cross, and then draws back to the pole the sky turns about.
func (s *anniversary) drawEvening(tick int) {
	// The setting sun is seen for a moment, and the sky comes to rest as the day begins
	gone := easeInOut(float32(tick-sunsetTick) / (midnightTick - sunsetTick))
	days := s.firstDay - s.night*float64(1-gone)
	o := s.chart.from.overhead(s.chart.from.turned(days))
	view := s.view(tick)
	near := easeInOut(float32(tick-crossTick) / crossTicks)
	far := easeInOut(float32(tick-poleTick) / poleTicks)

	// Dusk goes as the sun really sinks: the last of it is gone when the sun is 18 degrees down
	sun := math.Asin(o.see(sunPlace(days)).z) / radiansPerDegree
	day := clampUnit(float32(sun+18) / 17)
	if day > 0 {
		// It belongs to the dome, and is let go should there be any left when the view goes to the Cross
		s.drawDusk(day * clampUnit(float32(tick)/14) * (1 - near))
	}

	// The brightest stars come out first, and a closer view shows fainter ones
	night := 1 - day
	faintest := -1.7 + 4.0*night + 2.0*near - 0.8*far
	s.chart.drawHorizon(&view, clampUnit(float32(tick)/20)*(1-0.2*far))
	s.chart.drawLines(s.lines, &view, &o, float32(tick-poleTick)/poleTicks, chartBlue, 0.7)
	s.chart.drawLines(s.rising, &view, &o, float32(tick-midnightTick+26)/22, chartBlue, 0.7*(1-near))
	s.chart.drawLines(s.cross, &view, &o, float32(tick-crossTick-crossTicks+10)/26, crossBlue, 0.8)
	s.chart.drawStars(&view, &o, faintest, 1, tick)
	s.chart.drawPlanets(&view, &o, days, night)
	s.chart.drawMoon(&view, &o, days, 2.1, 1)
}

func (s *anniversary) drawDusk(level float32) {
	for index, near := range &s.blue {
		if near == 0 {
			continue
		}
		west := s.dusk[index]
		p := s.chart.light.levels[index*3 : index*3+3 : index*3+3]
		p[0] += level * (250*west + 14*near)
		p[1] += level * (96*west + 30*near)
		p[2] += level * (24*west + 96*near*(1-west))
	}
}

// view is the lens at a tick: the whole dome, then the Cross, then the pole.
func (s *anniversary) view(tick int) lens {
	near := float64(easeInOut(float32(tick-crossTick) / crossTicks))
	far := float64(easeInOut(float32(tick-poleTick) / poleTicks))
	level := vector{0, 0, 1}
	var l lens
	forward := vector{0, 0, 1}.toward(s.between, near).normal().toward(s.pole, far)
	l.point(forward, vector{0, 1, 0}.toward(level, near))
	between := func(dome, cross, pole float64) float64 {
		v := dome + (cross-dome)*near
		return v + (pole-v)*far
	}
	l.scale = math.Exp(between(math.Log(domeScale), math.Log(crossScale), math.Log(poleScale)))
	l.middleX, l.middleY = between(domeX, crossX, poleX), between(domeY, crossY, s.poleY)
	return l
}

// day is the night shown at a tick, and how fast the nights run as a share of their fastest.
func (s *anniversary) day(tick int) (day, rate float64) {
	p := float64(tick-wheelTick) / float64(s.wheelEnd-wheelTick)
	if p >= 1 {
		return s.lastDay, 0
	}
	p = max(0, p)
	wound := p - math.Sin(2*math.Pi*p)/(2*math.Pi)
	return s.firstDay + (s.lastDay-s.firstDay)*wound, (1 - math.Cos(2*math.Pi*p)) / 2
}

// turnedAt is how far the stars have turned at the same hour of the night on a later day.
func (s *anniversary) turnedAt(day float64) float64 {
	const nightly = 360 * (earthTurnsInADay - 1)
	return s.firstTurn + nightly*(day-s.firstDay)
}

func (s *anniversary) drawYears(tick int) {
	day, rate := s.day(tick)
	turned := s.turnedAt(day)
	o := s.chart.from.overhead(turned)
	view := s.view(wheelTick + poleTicks)

	near := float32(tick-s.closer) / closeTicks
	if near > 0 {
		s.closeIn(&view, &o, near)
	}
	away := 1 - clampUnit(near*2.2)
	_, rateBefore := s.day(tick - 1)
	arc := (rate + rateBefore) * (s.turnedAt(s.lastDay) - s.firstTurn) / float64(s.wheelEnd-wheelTick)
	if away > 0 {
		for s.trailed < tick {
			s.trailed++
			s.advanceTrails(s.trailed)
		}
		s.drawTrails(away)
		since := tick - s.wheelEnd
		home := float32(0)
		if since >= -6 {
			home = easeInOut(float32(since+6)/6) * (1 - clampUnit(float32(since)/24))
		}
		s.chart.drawHorizon(&view, 0.8*away)
		// The chart stays as it was drawn that night; the stars leave it, and come back to it
		drawn := s.chart.from.overhead(s.firstTurn)
		s.chart.drawLines(s.lines, &view, &drawn, 1, chartBlue.toward(homeBlue, home*0.8),
			(0.62-0.2*float32(rate)+0.4*home)*away)
		s.chart.drawLines(s.cross, &view, &drawn, 1, crossBlue.toward(starWhite, home),
			(0.8-0.35*float32(rate)+0.2*home)*away)
		s.chart.drawStars(&view, &o, 3.5, min(1, away*1.5)*(1-0.45*float32(rate))*smear(arc/2), tick)
		if home > 0 && s.years > 0 {
			for index := range s.chart.stars {
				star := &s.chart.stars[index]
				if star.magnitude > 0.7 {
					continue
				}
				seen := o.see(star.at)
				if x, y, ahead := view.project(seen); ahead && seen.z > 0 {
					s.chart.light.flare(lean(x), lean(y), 2+3*home, star.c.toward(starWhite, 0.5), 0.9*home*away)
				}
			}
		}
	}

	// One star is followed all the way, except where it dips below the ground
	seen := o.see(s.chart.stars[s.alpha].at)
	x, y, _ := view.project(seen)
	if near <= 0.45 {
		level := smear(arc/2) * clampUnit(float32(seen.z)*25)
		s.chart.drawStar(&s.chart.stars[s.alpha], x, y, 9, level, tick)
	}
	if near > 0.2 {
		s.drawSuns(x, y, near, tick)
	}
}

// advanceTrails leaves each star's light along the way it has come in one step, as a camera left open does.
func (s *anniversary) advanceTrails(step int) {
	day, fraction := s.day(step)
	turned, rate := s.turnedAt(day), float32(fraction)
	s.trail.dim(0.80 + 0.13*rate)
	arc := min(turned-s.before, 360)
	s.before = turned
	if arc > 0 && rate > 0.002 {
		o := s.chart.from.overhead(turned)
		for index := range s.chart.stars {
			star := &s.chart.stars[index]
			if star.magnitude > 2.9 && star.magnitude > 1.7+1.5*(1-rate) {
				continue
			}
			seen := o.see(star.at)
			height := seen.dot(s.pole)
			if height < s.lowestTrail {
				continue
			}
			reach := 2 * poleScale * math.Sqrt((1-height)/(1+height))
			radius := float32(reach)
			// The angle round the pole on the picture; the sky turns clockwise about the southern one
			across, up := -seen.x, seen.y*s.pole.z-seen.z*s.pole.y
			angle := math.Atan2(up, across)
			length := float32(arc*radiansPerDegree) * radius
			points := int(length*0.8) + 1
			level := min(0.46, 0.27+0.6/float32(points)) * (1.15 - 0.27*max(0, star.magnitude))
			// A star's light is smeared along its way: the faster it goes, the less falls in each place
			level *= smear(arc)
			c := star.c
			if index == s.alpha {
				c, level = lightColor{255, 190, 60}, level*1.8
			}
			from, step := angle/(2*math.Pi)*circle, arc/360*circle/float64(points)
			for n := 0; n < points; n++ {
				a := int(from + step*float64(n) + 4*circle)
				py := float32(s.poleY) - radius*sine(a)
				// The ground hides what has set, near enough straight along the bottom
				if py > horizonY-0.36 {
					continue
				}
				s.trail.point(poleX+radius*cosine(a), py, c, level)
			}
		}
	}
}

func (s *anniversary) drawTrails(away float32) {
	for index, v := range &s.trail.levels {
		if v > 6 {
			s.chart.light.levels[index] += v * away
		}
	}
}

// smear is the share of its light a star leaves in one place when it goes arc degrees in a frame.
func smear(arc float64) float32 { return float32(min(1, 30/max(arc, 1))) }

// closeIn turns the view to Alpha Centauri and brings it nearer without end.
func (s *anniversary) closeIn(view *lens, o *overhead, near float32) {
	aim := float64(easeInOut(near * 1.9))
	at := o.see(s.chart.stars[s.alpha].at)
	x, y, _ := view.project(at)
	view.point(s.pole.toward(at, aim), vector{0, 0, 1})
	view.scale = poleScale * math.Exp(5*float64(min(near, 1)*min(near, 1)))
	// The star is carried to the middle while everything else runs out past the edges
	offX, offY, _ := view.project(at)
	view.middleX += float64(x) + (domeX-float64(x))*aim - float64(offX)
	view.middleY += float64(y) + (domeY-float64(y))*aim - float64(offY)
}

// drawSuns draws what the star is, from close by: the view opens from the way it lies to us, almost
// edge-on, to looking straight down on the orbit.
func (s *anniversary) drawSuns(x, y, near float32, tick int) {
	since := tick - s.closer - closeTicks
	back := easeInOut(float32(tick-(anniversaryTicks-40)) / 20)
	parted := float64(easeInOut((near-0.5)/0.75) * (1 - back))
	open := float64(easeInOut((near-0.75)/0.8) * (1 - back))
	flat := math.Cos(centauriTilt*radiansPerDegree)*(1-open) + open
	gone := easeInOut(float32(since-6) / 44)

	sinW, cosW := math.Sincos(centauriArgument * radiansPerDegree)
	place := func(apart [2]float64) (ax, ay, bx, by float32) {
		// Flattened across the line where the orbit crosses the sky's plane
		u, v := apart[0]*cosW-apart[1]*sinW, (apart[0]*sinW+apart[1]*cosW)*flat
		across, up := u*cosW+v*sinW, v*cosW-u*sinW
		const mass = centauriMassA + centauriMassB
		byA, byB := orbitScale*parted*centauriMassB/mass, orbitScale*parted*centauriMassA/mass
		mx, my := x+float32(1.6*parted), y
		return mx - float32(across*byA), my + float32(up*byA), mx + float32(across*byB), my - float32(up*byB)
	}
	light := &s.chart.light
	gold, amber := lightColor{255, 200, 84}, lightColor{255, 118, 34}
	if parted > 0.05 {
		faint := float32(parted) * clampUnit((near-0.8)*2)
		for index := range s.ellipse {
			ax, ay, bx, by := place(s.ellipse[index])
			light.point(ax, ay, lightColor{60, 50, 34}, faint)
			light.point(bx, by, lightColor{66, 36, 18}, faint)
		}
		last := int(gone * (passedDots - 1))
		for index := 0; index < last; index++ {
			ax, ay, bx, by := place(s.passed[index])
			light.point(ax, ay, lightColor{255, 235, 190}, 0.8*float32(parted))
			light.point(bx, by, lightColor{255, 190, 130}, 0.8*float32(parted))
		}
	}
	at := float64(gone) * (passedDots - 1)
	index := min(int(at), passedDots-2)
	here, next, share := s.passed[index], s.passed[index+1], at-float64(index)
	ax, ay, bx, by := place([2]float64{here[0] + (next[0]-here[0])*share, here[1] + (next[1]-here[1])*share})
	size := clampUnit((near-0.2)/0.5)*(1-back) + 0.45
	glow := 1 + 0.06*sine(tick*11)
	light.disc(bx, by, 1.55*size+0.6, amber, 0.35*size*glow)
	light.disc(ax, ay, 2.0*size+0.7, gold, 0.35*size*glow)
	light.disc(bx, by, 1.2*size, lightColor{255, 138, 48}, 0.2+0.8*float32(parted))
	light.disc(ax, ay, 1.65*size, lightColor{255, 220, 130}, 1)
}

// drawCaption writes the date of the sky above, and at the end how many years it has been.
func (s *anniversary) drawCaption(f *frame.Frame, tick int) {
	if shown := clampUnit(float32(tick-22)/16) * (1 - clampUnit(float32(tick-s.closer)/10)); shown > 0 {
		day, rate := s.firstDay, 0.0
		// The date lights up as it becomes the day itself, and again when the stars are home
		lit := 1 - easeInOut(float32(tick-midnightTick-10)/40)
		if tick < midnightTick {
			day, lit = s.firstDay-1, 0
		} else if tick >= wheelTick {
			day, rate = s.day(tick)
			if s.years > 0 {
				lit = easeInOut(float32(tick-s.wheelEnd+4) / 12)
			}
		}
		// Noon has the date of the night before it, however the clocks were changed since
		date := momentAt(day + 0.5).In(s.midnight.Location())
		color := lightColor{120, 165, 190}.toward(starWhite, lit)
		writeDate(f, date, s.yearEnd, color, shown*clampUnit(1-float32(rate)*14), shown)
	}
	if s.years == 0 {
		return
	}
	count := clampUnit(float32(tick-s.closer-closeTicks-10)/14) *
		clampUnit(float32(anniversaryTicks-34-tick)/12)
	var space [16]byte
	text := append(strconv.AppendInt(space[:0], int64(s.years), 10), " year"...)
	if s.years > 1 {
		text = append(text, 's')
	}
	writeCentredCaption(f, string(text), lightColor{255, 226, 170}, count)
}

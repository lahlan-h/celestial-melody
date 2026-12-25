package special

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/orbit"
)

// lens is a view of the sky: a direction, which way is up, and how many pixels a radian takes at the
// middle. It projects stereographically, as star charts do, so constellations keep their shapes.
type lens struct {
	forward, up, right vector
	scale              float64
	middleX, middleY   float64
}

// point turns the view to a direction, with up as near to the top of the picture as it can be.
func (l *lens) point(forward, up vector) {
	l.forward = forward.normal()
	l.right = l.forward.cross(up).normal()
	l.up = l.right.cross(l.forward)
}

// roll turns the view about its middle, in radians.
func (l *lens) roll(angle float64) {
	sin, cos := math.Sincos(angle)
	right, up := l.right, l.up
	l.right = vector{right.x*cos + up.x*sin, right.y*cos + up.y*sin, right.z*cos + up.z*sin}
	l.up = vector{up.x*cos - right.x*sin, up.y*cos - right.y*sin, up.z*cos - right.z*sin}
}

// project returns where on the picture a direction falls, and whether it is far enough from straight behind
// to be there at all.
func (l *lens) project(v vector) (x, y float32, ahead bool) {
	depth := 1 + v.dot(l.forward)
	if depth < 0.15 {
		return 0, 0, false
	}
	by := 2 * l.scale / depth
	return float32(l.middleX + by*v.dot(l.right)), float32(l.middleY - by*v.dot(l.up)), true
}

// chartStar is a star of the table, ready to draw.
type chartStar struct {
	at        vector
	c         lightColor
	magnitude float32
	// phase keeps the stars from twinkling together
	phase int
}

// chart is the stars of brightStars, ready to be seen from one place on Earth.
type chart struct {
	from  Place
	stars [len(brightStars)]chartStar
	light lightMap
}

// starHue is a star's true colour, made stronger: an eye sees starlight nearly white,
// and so would an LED show it.
func starHue(index float32) lightColor {
	var (
		blue   = lightColor{140, 175, 255}
		pale   = lightColor{215, 230, 255}
		cream  = lightColor{255, 214, 120}
		orange = lightColor{255, 160, 62}
		red    = lightColor{255, 88, 36}
	)
	switch {
	case index < 0.05:
		return blue.toward(pale, (index+0.25)/0.3)
	case index < 0.75:
		return pale.toward(cream, (index-0.05)/0.7)
	case index < 1.3:
		return cream.toward(orange, (index-0.75)/0.55)
	}
	return orange.toward(red, (index-1.3)/0.5)
}

func newChart(from Place) chart {
	c := chart{from: from}
	for index, star := range brightStars {
		c.stars[index] = chartStar{
			at:        fromEquatorial(float64(star.ascension), float64(star.declination)),
			c:         starHue(star.tint),
			magnitude: star.magnitude,
			phase:     index * 379,
		}
	}
	return c
}

// starNamed finds a star when a scene is made; a name that is not in the table is a mistake in the program.
func starNamed(name string) int {
	for index := range brightStars {
		if brightStars[index].name == name {
			return index
		}
	}
	panic("special: there is no star named " + name)
}

// chartLine joins two stars of the table.
type chartLine struct{ from, to int }

// figure joins each star to the next.
func figure(names ...string) []chartLine {
	lines := make([]chartLine, 0, len(names)-1)
	for index := 1; index < len(names); index++ {
		lines = append(lines, chartLine{starNamed(names[index-1]), starNamed(names[index])})
	}
	return lines
}

// drawStar draws a star as bright as its magnitude, when faintest is the magnitude that just shows.
func (c *chart) drawStar(star *chartStar, x, y, faintest, level float32, tick int) {
	shown := clampUnit((faintest-star.magnitude)*1.5) * level
	if shown <= 0.02 {
		return
	}
	bright := min(1, 0.95-0.23*(star.magnitude-0.8))
	twinkle := 1 + 0.10*sine(tick*13+star.phase)
	halo := clampUnit((1.7-star.magnitude)*0.22) * shown
	if halo <= 0.05 {
		halo = 0
	}
	c.light.cross(x, y, star.c, shown*bright*twinkle, halo)
}

// drawStars draws every star that is up.
func (c *chart) drawStars(l *lens, o *overhead, faintest, level float32, tick int) {
	for index := range c.stars {
		star := &c.stars[index]
		if star.magnitude >= faintest {
			continue
		}
		seen := o.see(star.at)
		if seen.z <= 0 {
			continue
		}
		if x, y, ahead := l.project(seen); ahead && x > -2 && y > -2 && x < 65 && y < 65 {
			c.drawStar(star, x, y, faintest, level*clampUnit(float32(seen.z)*25), tick)
		}
	}
}

// areUp reports whether every star that the lines join is above the horizon.
func (c *chart) areUp(lines []chartLine, o *overhead) bool {
	for _, line := range lines {
		if o.see(c.stars[line.from].at).z <= 0 || o.see(c.stars[line.to].at).z <= 0 {
			return false
		}
	}
	return true
}

// drawLines draws chart lines between stars that are both up. drawn runs from 0 to 1 as they are joined.
func (c *chart) drawLines(
	lines []chartLine, l *lens, o *overhead, drawn float32, color lightColor, level float32,
) {
	if drawn <= 0 || level <= 0.02 {
		return
	}
	for index := range lines {
		from, to := o.see(c.stars[lines[index].from].at), o.see(c.stars[lines[index].to].at)
		if from.z <= 0 || to.z <= 0 {
			continue
		}
		ax, ay, ahead := l.project(from)
		bx, by, also := l.project(to)
		if !ahead || !also || (max(ax, bx) < 0 || max(ay, by) < 0 || min(ax, bx) > 63 || min(ay, by) > 63) {
			continue
		}
		order := float32(index) / float32(len(lines)) * 0.6
		c.light.stroke(ax, ay, bx, by, clampUnit((drawn-order)/0.4), color, level)
	}
}

// drawMoon draws the Moon larger than life, lit from where the sun is.
func (c *chart) drawMoon(l *lens, o *overhead, days float64, radius, level float32) {
	moon, sun := moonPlace(days), sunPlace(days)
	seen := o.see(moon)
	if seen.z <= 0 || level <= 0 {
		return
	}
	x, y, ahead := l.project(seen)
	if !ahead || x < -radius || y < -radius || x > 63+radius || y > 63+radius {
		return
	}
	x, y = lean(x), lean(y)
	level *= clampUnit(float32(seen.z) * 12)
	// Towards the sun on the picture, from a step that way along the sky
	sunSeen := o.see(sun)
	sx, sy, _ := l.project(seen.toward(sunSeen, 0.02).normal())
	mx, my, _ := l.project(seen)
	wayX, wayY := sx-mx, sy-my
	length := max(squareRoot(wayX*wayX+wayY*wayY), 1e-6)
	wayX, wayY = wayX/length, wayY/length
	// The edge of night lies at this share of the disc's half width, towards the sun
	edge := float32(moon.dot(sun))
	for py := int(y - radius - 1); py <= int(y+radius+1); py++ {
		for px := int(x - radius - 1); px <= int(x+radius+1); px++ {
			dx, dy := float32(px)-x, float32(py)-y
			inside := clampUnit(radius + 0.5 - squareRoot(dx*dx+dy*dy))
			if inside == 0 {
				continue
			}
			along, across := dx*wayX+dy*wayY, dy*wayX-dx*wayY
			half := squareRoot(max(0, radius*radius-across*across))
			lit := clampUnit(along - edge*half + 0.6)
			c.light.add(px, py, lightColor{255, 244, 214}, inside*level*max(lit, 0.07))
		}
	}
}

// nakedEyePlanets are the planets an eye picks out, in the colours it sees them in. Mercury is left out: it
// never leaves the dusk.
var nakedEyePlanets = [...]struct {
	planet orbit.Planet
	c      lightColor
	level  float32
}{
	{orbit.Venus, lightColor{255, 250, 232}, 1},
	{orbit.Mars, lightColor{255, 74, 30}, 0.9},
	{orbit.Jupiter, lightColor{255, 214, 150}, 1},
	{orbit.Saturn, lightColor{255, 200, 110}, 0.7},
}

// drawPlanets draws every planet that is up.
func (c *chart) drawPlanets(l *lens, o *overhead, days float64, level float32) {
	for index := range nakedEyePlanets {
		planet := &nakedEyePlanets[index]
		seen := o.see(planetPlace(planet.planet, days))
		if seen.z <= 0 {
			continue
		}
		if x, y, ahead := l.project(seen); ahead {
			shown := level * planet.level * clampUnit(float32(seen.z)*25)
			c.light.cross(x, y, planet.c, shown, shown*0.45)
		}
	}
}

const horizonDots = 192

// horizonRing is the horizon's directions, due east first.
var horizonRing = func() (ring [horizonDots]vector) {
	for index := range ring {
		sin, cos := math.Sincos(2 * math.Pi * float64(index) / horizonDots)
		ring[index] = vector{cos, sin, 0}
	}
	return ring
}()

// drawHorizon draws the line where the ground begins.
func (c *chart) drawHorizon(l *lens, level float32) {
	if level <= 0.02 {
		return
	}
	for index := range horizonRing {
		from := horizonRing[index]
		ax, ay, ahead := l.project(from)
		bx, by, also := l.project(horizonRing[(index+1)%horizonDots])
		if !ahead || !also || ax < -2 || ay < -2 || ax > 65 || ay > 65 {
			continue
		}
		// As many dots as make the ring evenly bright, whatever the view
		dx, dy := bx-ax, by-ay
		length := squareRoot(dx*dx + dy*dy)
		steps := int(length*0.9) + 1
		for n := 0; n < steps; n++ {
			p := float32(n) / float32(steps)
			c.light.point(ax+dx*p, ay+dy*p, lightColor{38, 66, 112}, level*min(1, length/float32(steps)))
		}
	}
}

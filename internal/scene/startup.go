package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// StartupSeconds is how long the startup scene moves. After that it holds its last picture.
const StartupSeconds = 8

// The startup is timed in steps, so that its simulation comes out the same at any frame rate.
const (
	stepsPerSecond = 30
	// movesPerStep is how finely gravity is worked out: near the planet the comet covers several LEDs a step
	movesPerStep = 4

	releaseStep, releaseSteps = 10, 10
	// Steps from the comet's breaking up until the pieces that get away are where the stars will be
	escapeSteps   = 44
	sunriseStep   = 104
	ringStep      = 132
	clearStep     = 150
	totalityStep  = 172
	limbSteps     = 24
	coronaOutStep = 190
	settledStep   = 214
	lastStep      = StartupSeconds * stepsPerSecond
)

const (
	planetX, planetY, planetRadius = 32.8, 30.0, 13.0

	// The ring's plane on the screen: its long axis, its short axis (towards the viewer), and how flat
	alongX, alongY   = 0.8161, -0.5779
	acrossX, acrossY = 0.5779, 0.8161
	ringFlatness     = 0.19

	gravity = 225000.0
	// The comet's orbit: where it starts in the ring's plane, how far that is from the planet, and how near
	// it comes
	cometU, cometV       = 40.8, -34.9
	cometFar, cometNear  = 53.7, 17.0
	cometTailLength      = 44
	fragmentCount        = 300
	fragmentLevel        = 0.62
	fragmentsLostBeyond  = 31
	fragmentsStillBright = 9

	eclipsedSunRadius = 11.5
	// Where the sun comes from, as a direction from the planet, and so where its last sliver shows
	sunFromX, sunFromY = 0.6293, 0.7771

	// The panel shows a blue dot by itself, in its top right corner, before the app has connected, so the
	// startup opens on the same dot and nothing jumps when the app takes over. This is its middle pixel
	bootDotX, bootDotY = frame.Width - 2, 1
)

var (
	bootBlue   = lightColor{0, 0, 255}
	whiteLight = lightColor{255, 255, 255}
	starLight  = lightColor{float32(starColor.R), float32(starColor.G), float32(starColor.B)}
)

// startup is the first thing the display shows. The boot dot is a comet. It falls towards something that
// cannot be seen, passes behind it, comes too close and is torn apart; the pieces that stay bound become a
// ring. Then the sun goes behind the planet, and what totality looks like is the logo.
type startup struct {
	started   bool
	firstTick uint64
	// simulated is the last step that the comet and its pieces have been moved to
	simulated int

	comet orbiter
	// From where the comet's orbit begins to the middle of the boot dot, a fraction of an LED away
	fromOrbitX, fromOrbitY float32

	tail      [cometTailLength]orbiter
	torn      bool
	tornStep  int
	fragments [fragmentCount]orbiter
	// Where on the screen the comet broke up, and which way it was going
	tornX, tornY, tornDX, tornDY float32

	ring []ringPixel
	// ringAt is the index in ring of the pixel at each place, or -1
	ringAt [frame.Width * frame.Height]int16
	limb   []limbPixel
	stars  [logoStars]startupStar
	corona [frame.Width * frame.Height]float32

	light lightMap
}

type ringPixel struct {
	x, y int
	// settled is how much debris has come to rest here, 0 to 1
	settled float32
}

// limbPixel is a pixel of the planet's edge.
type limbPixel struct {
	x, y int
	// fromSun is how far round the edge it lies from the last sliver of sun, 0 to 1
	fromSun float32
}

type startupStar struct {
	pixels []startupStarPixel
	x, y   float32
}

type startupStarPixel struct {
	x, y int
	// fromCentre is how far out in its star it lies, 0 to 1
	fromCentre float32
}

func newStartup() Scene {
	s := &startup{}
	s.layPlanet()
	s.layStars()
	s.layCorona()

	// The comet starts at rest on the boot dot, which lies in the ring's plane, far behind the planet: the
	// highest point of an orbit whose lowest is inside the distance at which a body is torn apart
	speed := math.Sqrt(gravity * (2/cometFar - 2/(cometFar+cometNear)))
	s.comet = orbiter{u: cometU, v: cometV,
		du: float32(cometV / cometFar * speed), dv: float32(-cometU / cometFar * speed)}
	for index := range s.tail {
		s.tail[index] = s.comet
	}
	x, y, _ := s.comet.onScreen()
	s.fromOrbitX, s.fromOrbitY = bootDotX-x, bootDotY-y
	return s
}

// layPlanet divides the logo's planet into its edge and its ring.
func (s *startup) layPlanet() {
	for index := range s.ringAt {
		s.ringAt[index] = -1
	}
	for _, pixel := range planetPixels {
		x, y := int(pixel.x), int(pixel.y)
		dx, dy := float64(x)-planetX, float64(y)-planetY
		distance := math.Hypot(dx, dy)

		// The front of the ring crosses the planet's edge, and there a pixel is part of both
		across := (dx*acrossX + dy*acrossY) / 5.7
		along := (dx*alongX + dy*alongY) / 29
		onRingFront := across > 0 && math.Abs(math.Hypot(along, across)-0.9) < 0.22
		onLimb := math.Abs(distance-12.5) < 2.1
		if onLimb {
			toSun := (dx*sunFromX + dy*sunFromY) / distance
			fromSun := math.Acos(max(-1, min(1, toSun))) / math.Pi
			s.limb = append(s.limb, limbPixel{x: x, y: y, fromSun: float32(fromSun)})
		}
		if !onLimb || onRingFront {
			s.ringAt[y*frame.Width+x] = int16(len(s.ring))
			s.ring = append(s.ring, ringPixel{x: x, y: y})
		}
	}
}

func (s *startup) layStars() {
	for _, pixel := range starPixels {
		star := &s.stars[pixel.star]
		star.pixels = append(star.pixels, startupStarPixel{x: int(pixel.x), y: int(pixel.y)})
		star.x += float32(pixel.x)
		star.y += float32(pixel.y)
	}
	for index := range s.stars {
		star := &s.stars[index]
		star.x /= float32(len(star.pixels))
		star.y /= float32(len(star.pixels))
		furthest := float32(0)
		for p := range star.pixels {
			pixel := &star.pixels[p]
			dx, dy := float32(pixel.x)-star.x, float32(pixel.y)-star.y
			pixel.fromCentre = squareRoot(dx*dx + dy*dy)
			furthest = max(furthest, pixel.fromCentre)
		}
		for p := range star.pixels {
			star.pixels[p].fromCentre /= furthest
		}
	}
}

func (s *startup) layCorona() {
	for index := range s.corona {
		dx, dy := float64(index%frame.Width)-planetX, float64(index/frame.Width)-planetY
		distance := math.Hypot(dx, dy)
		if distance <= planetRadius {
			continue
		}
		// Longest over the poles of the ring, as the real one is along the sun's equator
		streamer := 0.75 + 0.25*math.Cos(2*(math.Atan2(dy, dx)-math.Atan2(acrossY, acrossX)))
		s.corona[index] = float32(math.Pow(planetRadius/distance, 5) * streamer)
	}
}

func (s *startup) Draw(f *frame.Frame, in *Inputs) {
	if !s.started {
		s.started, s.firstTick = true, in.Tick
	}
	step := int(min((in.Tick-s.firstTick)*stepsPerSecond/uint64(in.TicksPerSecond), lastStep))
	for s.simulated < step {
		s.simulated++
		s.advance(s.simulated)
	}

	s.light.clear()
	if s.torn {
		s.drawFragments(step)
		s.drawSun(step)
		s.drawPlanet(step)
		s.drawStars(step)
		s.drawTotality(step)
	} else {
		s.drawComet(step)
	}
	s.light.show(f)
}

// orbiter is a body going round the planet.
type orbiter struct {
	// In the ring's plane, u along and v towards the viewer; w is the height above the plane
	u, v, w    float32
	du, dv, dw float32
	// blueness is how far its colour is from white
	blueness float32
}

func (b *orbiter) onScreen() (x, y float32, behindPlanet bool) {
	across := b.v*ringFlatness + b.w
	x = planetX + b.u*alongX + across*acrossX
	y = planetY + b.u*alongY + across*acrossY
	dx, dy := x-planetX, y-planetY
	return x, y, b.v < 0 && dx*dx+dy*dy < planetRadius*planetRadius
}

// screenVelocity leaves out the height above the plane, which changes too little to show.
func (b *orbiter) screenVelocity() (dx, dy float32) {
	return b.du*alongX + b.dv*ringFlatness*acrossX, b.du*alongY + b.dv*ringFlatness*acrossY
}

// move carries a body on by a time in seconds. calm is how strongly collisions with the rest of the ring turn
// its orbit into a circle, which is what flattens real rings.
func (b *orbiter) move(seconds, calm float32) {
	r2 := b.u*b.u + b.v*b.v
	r := squareRoot(r2)
	pull := gravity / (r2 * r) * seconds
	b.du -= b.u * pull
	b.dv -= b.v * pull
	if calm > 0 {
		circular := squareRoot(gravity/r) / r
		b.du += (b.v*circular - b.du) * calm * seconds
		b.dv += (-b.u*circular - b.dv) * calm * seconds
	}
	b.dw -= (b.w*60 + b.dw*(1+calm*2)) * seconds
	b.u += b.du * seconds
	b.v += b.dv * seconds
	b.w += b.dw * seconds
}

const moveSeconds = 1.0 / stepsPerSecond / movesPerStep

// advance moves the comet, or what is left of it, on to the given step.
func (s *startup) advance(step int) {
	if s.torn {
		s.advanceFragments(step - s.tornStep)
		return
	}
	pace := clampUnit(float32(step-releaseStep) / releaseSteps)
	if pace <= 0 {
		return
	}
	for move := range movesPerStep {
		if move%2 == 0 {
			copy(s.tail[1:], s.tail[:len(s.tail)-1])
			s.tail[0] = s.comet
		}
		approaching := s.comet.u*s.comet.du+s.comet.v*s.comet.dv < 0
		s.comet.move(moveSeconds*pace, 0)
		if approaching && s.comet.u*s.comet.du+s.comet.v*s.comet.dv >= 0 {
			// This was the lowest point of its orbit
			s.tearApart(step)
			return
		}
	}
}

func (s *startup) advanceFragments(sinceTorn int) {
	calm := 3.0 * clampUnit(float32(sinceTorn-10)/36)
	for index := range s.fragments {
		b := &s.fragments[index]
		for range movesPerStep {
			b.move(moveSeconds, calm)
		}
		if sinceTorn <= 26 {
			continue
		}
		x, y, hidden := b.onScreen()
		if hidden || x < 0 || y < 0 || x >= frame.Width-1 || y >= frame.Height-1 {
			continue
		}
		if at := s.ringAt[int(y+0.5)*frame.Width+int(x+0.5)]; at >= 0 {
			s.ring[at].settled = min(1, s.ring[at].settled+0.10)
		}
	}
}

// tearApart breaks the comet up. The near side is pulled harder than the far side, so the pieces leave with a
// spread of energies along the direction of travel.
func (s *startup) tearApart(step int) {
	s.torn, s.tornStep = true, step
	s.tornX, s.tornY, _ = s.comet.onScreen()
	s.tornDX, s.tornDY = s.comet.screenVelocity()

	// Any seed would do: this one was chosen by eye for the ring it makes
	random := startupDice(77)
	for index := range s.fragments {
		b := s.comet
		energy := 0.93 + 0.15*random.spread()
		b.u += 1.6 * random.spread()
		b.v += 1.6 * random.spread()
		b.du = b.du*energy + 12*random.spread()
		b.dv = b.dv*energy + 12*random.spread()
		b.dw = 26 * random.spread()
		b.blueness = random.roll()
		s.fragments[index] = b
	}
}

func (s *startup) drawComet(step int) {
	heat := clampUnit(float32(step-releaseStep+4) / 18)
	for index := len(s.tail) - 1; index >= 0 && heat > 0; index-- {
		x, y, hidden := s.tail[index].onScreen()
		if hidden {
			continue
		}
		left := 1 - float32(index)/float32(len(s.tail))
		s.light.point(x, y, lightColor{40, 90, 255}.toward(starLight, left), left*heat)
		s.light.point(x-0.7, y-0.8, starLight, 0.7*left*left*heat)
	}

	x, y, hidden := s.comet.onScreen()
	if hidden {
		return
	}
	// The dot's edge would blur between LEDs if it were drawn where the orbit begins, so it moves over to the
	// orbit as it heats up
	x += s.fromOrbitX * (1 - heat)
	y += s.fromOrbitY * (1 - heat)
	color := bootBlue.toward(whiteLight, heat)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			// The square dot tightens to a round one
			level := float32(1)
			if dx != 0 && dy != 0 {
				level = 1 - 0.6*heat
			} else if dx != 0 || dy != 0 {
				level = 1 - 0.1*heat
			}
			s.light.point(x+float32(dx), y+float32(dy), color, level)
		}
	}
}

func (s *startup) drawFragments(step int) {
	since := float32(step - s.tornStep)
	if since < 12 {
		s.light.disc(s.tornX, s.tornY, 1.5+since*0.35, whiteLight, 1-since/12)
		s.light.flare(s.tornX, s.tornY, 19-since, whiteLight, 2.2*(1-since/12))
	}

	// Once the ring is whole, only a few pieces still catch the light
	leaving := clampUnit(float32(step-clearStep) / 40)
	for index := range s.fragments {
		b := &s.fragments[index]
		x, y, hidden := b.onScreen()
		if hidden {
			continue
		}
		level := fragmentLevel * (1 - leaving)
		if index%fragmentsStillBright == 0 {
			level = fragmentLevel - 0.2*leaving
		}
		if b.u*b.u+b.v*b.v > fragmentsLostBeyond*fragmentsLostBeyond {
			// Not every piece is caught: those still far out are lost to sight
			level *= 1 - leaving
		}
		if since < 12 {
			level *= 0.5 + since/24
		}
		color := whiteLight.toward(starLight, b.blueness*1.6)
		s.light.point(x, y, color, level)
		if leaving < 1 {
			dx, dy := b.screenVelocity()
			s.light.point(x-0.022*dx, y-0.022*dy, color, level*0.4)
		}
	}
}

// drawSun slides the sun in behind the planet at a steady pace, as eclipses go.
func (s *startup) drawSun(step int) {
	if step < sunriseStep || step >= totalityStep+2 {
		return
	}
	// At totality the last of the sun's edge is level with the planet's
	left := float32(totalityStep-step)*0.80 + (planetRadius - eclipsedSunRadius)
	sunX, sunY := planetX+sunFromX*left, planetY+sunFromY*left
	for y := max(0, int(sunY-eclipsedSunRadius-3)); y <= min(frame.Height-1, int(sunY+eclipsedSunRadius+3)); y++ {
		for x := max(0, int(sunX-eclipsedSunRadius-3)); x <= min(frame.Width-1, int(sunX+eclipsedSunRadius+3)); x++ {
			fromPlanetX, fromPlanetY := float32(x)-planetX, float32(y)-planetY
			uncovered := clampUnit(squareRoot(fromPlanetX*fromPlanetX+fromPlanetY*fromPlanetY) - planetRadius + 0.5)
			if uncovered == 0 {
				continue
			}
			dx, dy := float32(x)-sunX, float32(y)-sunY
			distance := squareRoot(dx*dx + dy*dy)
			if level := clampUnit(eclipsedSunRadius + 0.5 - distance); level > 0 {
				outward := (distance / eclipsedSunRadius) * (distance / eclipsedSunRadius)
				s.light.add(x, y, lightColor{255, 236, 176}.toward(lightColor{255, 128, 24}, outward), level*uncovered)
			} else {
				s.light.add(x, y, lightColor{255, 90, 10}, 0.35*clampUnit(1-(distance-eclipsedSunRadius)/3)*uncovered)
			}
		}
	}
}

// drawPlanet draws the ring as it condenses, and from totality the planet's edge.
func (s *startup) drawPlanet(step int) {
	// The ring condenses where debris settles, and is whole by totality whatever the debris did
	whole := clampUnit(float32(step-ringStep) / 36)
	for index := range s.ring {
		pixel := &s.ring[index]
		s.light.add(pixel.x, pixel.y, starLight.toward(whiteLight, 0.5), 0.86*max(pixel.settled*0.85, whole))
	}

	sinceTotality := float32(step - totalityStep)
	if sinceTotality < -5 {
		return
	}
	// The last of the sunlight runs round the edge both ways
	reached := sinceTotality / limbSteps * 1.35
	for index := range s.limb {
		pixel := &s.limb[index]
		lit := clampUnit((reached-pixel.fromSun)*5 + 0.1)
		s.light.add(pixel.x, pixel.y, lightColor{255, 200, 120}.toward(whiteLight, (reached-pixel.fromSun)*2.2), lit)
	}
}

// drawStars draws the pieces that got away: each ends where a star will be, and waits there, too faint to
// matter until the sun is covered.
func (s *startup) drawStars(step int) {
	for index := range s.stars {
		star := &s.stars[index]
		sinceBloom := float32(step-totalityStep) - 3 - float32(index)*3
		bloom := clampUnit(sinceBloom / 11)
		if bloom == 0 {
			s.drawEscape(star, clampUnit((float32(step-s.tornStep)-float32(index)*2)/escapeSteps))
			continue
		}
		color := whiteLight.toward(starLight, (sinceBloom-7)/20)
		for _, pixel := range star.pixels {
			s.light.add(pixel.x, pixel.y, color, clampUnit((bloom*1.25-pixel.fromCentre)*5))
		}
	}
}

// drawEscape draws a piece on its way from the comet to its star, with a short trail behind it.
func (s *startup) drawEscape(star *startupStar, travelled float32) {
	if travelled == 0 {
		return
	}
	for back := range 6 {
		p := travelled - float32(back)*0.022
		if arrived := travelled == 1 && back > 0; arrived || p <= 0 {
			return
		}
		// Thrown outwards the way the comet was going, and slowed all the way by the planet's pull
		p = 1 - (1-p)*(1-p)
		bendX, bendY := s.tornX+s.tornDX*0.16, s.tornY+s.tornDY*0.16
		a, b, c := (1-p)*(1-p), 2*p*(1-p), p*p
		s.light.point(a*s.tornX+b*bendX+c*star.x, a*s.tornY+b*bendY+c*star.y, starLight, 1-0.15*float32(back))
	}
}

// drawTotality draws the light round the covered sun: the last sliver, which is the diamond on the ring, and
// the corona.
func (s *startup) drawTotality(step int) {
	sinceTotality := float32(step - totalityStep)
	if sinceTotality < -5 {
		return
	}
	blaze := clampUnit((sinceTotality + 5) / 5)
	if sinceTotality > 0 {
		blaze = clampUnit(1 - sinceTotality/22)
	}
	s.light.flare(planetX+sunFromX*planetRadius, planetY+sunFromY*planetRadius, 5+13*blaze,
		lightColor{255, 238, 205}, 1.6*blaze*blaze)

	glow := 0.95 * clampUnit((sinceTotality+2)/8) *
		(1 - clampUnit((float32(step)-coronaOutStep)/(settledStep-coronaOutStep)))
	if glow == 0 {
		return
	}
	for index, level := range &s.corona {
		// Fainter than this no LED lights
		if level*glow > 0.05 {
			s.light.add(index%frame.Width, index/frame.Width, lightColor{190, 215, 255}, level*glow)
		}
	}
}

// lightColor is a colour of light, each channel 255 at the panel's full level.
type lightColor struct{ r, g, b float32 }

func (from lightColor) toward(to lightColor, share float32) lightColor {
	share = clampUnit(share)
	return lightColor{
		from.r + (to.r-from.r)*share,
		from.g + (to.g-from.g)*share,
		from.b + (to.b-from.b)*share,
	}
}

func clampUnit(value float32) float32 { return min(1, max(0, value)) }

func squareRoot(value float32) float32 { return float32(math.Sqrt(float64(value))) }

// lightMap is a picture that light is added into, so that bodies glow over one another and move by fractions
// of an LED.
type lightMap struct {
	levels [frame.Width * frame.Height * 3]float32
}

func (l *lightMap) clear() { clear(l.levels[:]) }

// add lights one whole LED.
func (l *lightMap) add(x, y int, color lightColor, level float32) {
	if uint(x) >= frame.Width || uint(y) >= frame.Height {
		return
	}
	offset := (y*frame.Width + x) * 3
	pixel := l.levels[offset : offset+3 : offset+3]
	pixel[0] += color.r * level
	pixel[1] += color.g * level
	pixel[2] += color.b * level
}

// point lights the four LEDs round a position, in proportion to how near each is.
func (l *lightMap) point(x, y float32, color lightColor, level float32) {
	if x < -1 || y < -1 || x >= frame.Width || y >= frame.Height {
		return
	}
	// int rounds towards zero, which just outside the left and top edges is the wrong way
	left, top := int(x+1)-1, int(y+1)-1
	fx, fy := x-float32(left), y-float32(top)
	l.add(left, top, color, level*(1-fx)*(1-fy))
	l.add(left+1, top, color, level*fx*(1-fy))
	l.add(left, top+1, color, level*(1-fx)*fy)
	l.add(left+1, top+1, color, level*fx*fy)
}

// disc lights a round body with a soft edge.
func (l *lightMap) disc(x, y, radius float32, color lightColor, level float32) {
	for row := int(y - radius - 1); row <= int(y+radius+1); row++ {
		for column := int(x - radius - 1); column <= int(x+radius+1); column++ {
			dx, dy := float32(column)-x, float32(row)-y
			l.add(column, row, color, level*clampUnit(radius+0.5-squareRoot(dx*dx+dy*dy)))
		}
	}
}

// flare lights a four-pointed star, the shape of the ones in the logo.
func (l *lightMap) flare(x, y, reach float32, color lightColor, level float32) {
	l.point(x, y, color, level)
	for out := float32(1); out < reach; out++ {
		falloff := 1 - out/reach
		arm := level * falloff * falloff
		l.point(x+out, y, color, arm)
		l.point(x-out, y, color, arm)
		l.point(x, y+out, color, arm)
		l.point(x, y-out, color, arm)
		if out < reach/4 {
			l.point(x+out, y+out, color, arm*0.6)
			l.point(x-out, y+out, color, arm*0.6)
			l.point(x+out, y-out, color, arm*0.6)
			l.point(x-out, y-out, color, arm*0.6)
		}
	}
}

func (l *lightMap) show(f *frame.Frame) {
	for index, level := range &l.levels {
		f.Pix[index] = uint8(min(level, 255))
	}
}

// startupDice is a small generator with a fixed seed, so that every start is the same.
type startupDice uint32

func (d *startupDice) roll() float32 {
	*d ^= *d << 13
	*d ^= *d >> 17
	*d ^= *d << 5
	return float32(*d>>8) / (1 << 24)
}

// spread is a value from -1 to 1, more often near the middle.
func (d *startupDice) spread() float32 { return d.roll() + d.roll() - 1 }

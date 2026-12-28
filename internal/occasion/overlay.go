package occasion

import "github.com/lahlan-h/celestial-melody/internal/frame"

// look is what an occasion is drawn with.
type look struct {
	falling falling
	// garlands hang along the edges.
	garlands []garland
}

// falling is what comes down over the whole picture, as sparse as single pixels.
type falling struct {
	count  int
	colors []frame.Color
	// slowest and fastest are in 1/rowUnits of a row for every step.
	slowest, fastest uint64
	// sway is how many columns a piece swings to the right and back.
	sway int
	// tumbles is for pieces that turn as they fall: one pixel seen from the edge, two seen flat.
	tumbles bool
}

// garland is one trimming, repeated along some of the edges.
type garland struct {
	edges []edge
	// trimming is its pixels as they hang from the top edge. They stay within the two rows next to it.
	trimming []pixel
	// perEdge of them begin at the column first and stand pitch columns apart, with a dark column between two.
	// The places are ones that no twinkling star of the weather screen comes near, or a trimming would blink.
	perEdge, first, pitch int
	colors                []frame.Color
	// twinkles is for lights, a few of which are dimmed at any time.
	twinkles bool
}

type edge uint8

const (
	top edge = iota
	right
	bottom
	left
)

type pixel struct{ x, y int }

var looks = [...]look{
	Christmas: {
		falling: falling{
			count:   28,
			colors:  []frame.Color{{R: 225, G: 235, B: 255}, {R: 130, G: 150, B: 185}, {R: 85, G: 100, B: 130}},
			slowest: 40, fastest: 80, sway: 3,
		},
		garlands: []garland{{
			edges:    []edge{top, right, bottom, left},
			trimming: []pixel{{0, 0}, {0, 1}},
			perEdge:  11, first: 2, pitch: 6,
			colors: []frame.Color{{R: 235, G: 30, B: 20}, {R: 20, G: 190, B: 40}, {R: 240, G: 160, B: 20},
				{R: 30, G: 80, B: 240}},
			twinkles: true,
		}},
	},
	Birthday: {
		falling: falling{
			count:   18,
			colors:  partyColors,
			slowest: 80, fastest: 150, sway: 4, tumbles: true,
		},
		garlands: []garland{
			{ // Bunting
				edges:    []edge{top},
				trimming: []pixel{{0, 0}, {1, 0}, {2, 0}, {1, 1}},
				perEdge:  12, first: 3, pitch: 5,
				colors: partyColors,
			},
			{ // Curled streamers
				edges:    []edge{right, left},
				trimming: []pixel{{0, 0}, {1, 1}, {2, 0}, {3, 1}, {4, 0}},
				perEdge:  4, first: 9, pitch: 14,
				colors: partyColors,
			},
		},
	},
}

var partyColors = []frame.Color{{R: 240, G: 50, B: 110}, {R: 240, G: 180, B: 20}, {R: 30, G: 170, B: 210},
	{R: 110, G: 190, B: 40}, {R: 140, G: 60, B: 230}}

// stepsPerSecond is what the overlay is timed in, so that it looks the same at any frame rate.
const stepsPerSecond = 30

// rowUnits is how finely the height of a falling piece is reckoned.
const rowUnits = 256

// Draw dresses a finished picture up for the occasion, with what falls through it and the trimmings along its
// edges, and leaves it alone for None. tick counts the frames shown, of which there are ticksPerSecond in a second;
// nothing else moves what is drawn. The render loop calls it, so it must not allocate.
func Draw(f *frame.Frame, occasion Occasion, tick uint64, ticksPerSecond int) {
	if occasion == None {
		return
	}
	// The garlands keep clear of the picture, and would keep clear of a snowflake too
	looks[occasion].drawGarlands(f, stepAt(tick, ticksPerSecond))
	DrawWithoutTrimmings(f, occasion, tick, ticksPerSecond)
}

// DrawWithoutTrimmings dresses a finished picture up with what falls through it alone. It is for a picture that
// moves along the panel's edges, as the galaxy does: a trimming makes way for any light beside it, so there it would
// come and go. It must not allocate either.
func DrawWithoutTrimmings(f *frame.Frame, occasion Occasion, tick uint64, ticksPerSecond int) {
	if occasion == None {
		return
	}
	looks[occasion].falling.draw(f, stepAt(tick, ticksPerSecond))
}

func stepAt(tick uint64, ticksPerSecond int) uint64 { return tick * stepsPerSecond / uint64(ticksPerSecond) }

func (l *look) drawGarlands(f *frame.Frame, step uint64) {
	for index := range l.garlands {
		l.garlands[index].draw(f, step)
	}
}

func (g *garland) draw(f *frame.Frame, step uint64) {
	for _, edge := range g.edges {
		for nth := range g.perEdge {
			begins := g.first + nth*g.pitch
			if !g.hasRoom(f, edge, begins) {
				continue
			}
			index := int(edge)*g.perEdge + nth
			color := g.colors[index%len(g.colors)]
			if g.twinkles && isDimmed(uint64(index), step) {
				color = color.Scaled(90)
			}
			for _, part := range g.trimming {
				at := edge.place(begins+part.x, part.y)
				f.Set(at.x, at.y, color)
			}
		}
	}
}

// hasRoom reports whether the picture is black under a whole trimming and right around it, so that none covers
// or crowds anything the screen has to say.
func (g *garland) hasRoom(f *frame.Frame, edge edge, begins int) bool {
	for _, part := range g.trimming {
		at := edge.place(begins+part.x, part.y)
		for y := at.y - 1; y <= at.y+1; y++ {
			for x := at.x - 1; x <= at.x+1; x++ {
				if f.At(x, y) != (frame.Color{}) {
					return false
				}
			}
		}
	}
	return true
}

// place turns a place along the top edge round to the same place along another one.
func (e edge) place(along, depth int) pixel {
	const last = frame.Width - 1
	switch e {
	case top:
		return pixel{along, depth}
	case right:
		return pixel{last - depth, along}
	case bottom:
		return pixel{last - along, last - depth}
	default:
		return pixel{depth, last - along}
	}
}

// isDimmed lets each light decide anew once a second, and no two neighbours at the same moment.
func isDimmed(light, step uint64) bool {
	second := (step + light*11) / stepsPerSecond
	return scatter(light, second)%5 == 0
}

func (p *falling) draw(f *frame.Frame, step uint64) {
	for index := range uint64(p.count) {
		own := scatter(index, 0)
		speed := p.slowest + own%(p.fastest-p.slowest+1)
		const lap = frame.Height * rowUnits
		fallen := own>>32 + step*speed

		// Every time down is in another column
		column := int(scatter(index, 1+fallen/lap) % uint64(frame.Width-p.sway))
		x, y := column+p.swing(step+own>>16), int(fallen%lap/rowUnits)
		color := p.colors[index%uint64(len(p.colors))]
		lighten(f, x, y, color)
		if !p.tumbles {
			continue
		}
		const stepsPerQuarterTurn = 8
		switch (step/stepsPerQuarterTurn + index) % 4 {
		case 1:
			lighten(f, x+1, y, color)
		case 3:
			lighten(f, x, y+1, color)
		}
	}
}

// swing goes evenly from 0 to sway and back.
func (p *falling) swing(step uint64) int {
	const stepsAcross = 40
	across := int(step % (2 * stepsAcross))
	return (min(across, 2*stepsAcross-across)*p.sway + stepsAcross/2) / stepsAcross
}

// lighten colours a pixel without taking any light from the picture there.
func lighten(f *frame.Frame, x, y int, c frame.Color) {
	under := f.At(x, y)
	f.Set(x, y, frame.Color{R: max(under.R, c.R), G: max(under.G, c.G), B: max(under.B, c.B)})
}

// scatter is a number that looks random and is always the same for the same two.
func scatter(index, turn uint64) uint64 {
	mixed := (index<<40 ^ turn) + 0x9e3779b97f4a7c15
	mixed = (mixed ^ mixed>>30) * 0xbf58476d1ce4e5b9
	mixed = (mixed ^ mixed>>27) * 0x94d049bb133111eb
	return mixed ^ mixed>>31
}

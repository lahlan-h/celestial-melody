package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// placeholderLoopSteps is twenty seconds, a whole number of every period below.
const placeholderLoopSteps = 600

// placeholderForest stands in for the forests until they are chosen: a few trunks at night and some fireflies,
// enough to build the clock against and to try the checks on.
type placeholderForest struct {
	still     frame.Frame
	fireflies [placeholderFireflies]placeholderFirefly
}

const placeholderFireflies = 9

// placeholderFirefly drifts round a place of its own and glows once in every period.
type placeholderFirefly struct{ x, y, period, begins int }

func newPlaceholderForest() forestBackground {
	made := &placeholderForest{}
	for y := range frame.Height {
		// Darker towards the canopy, with a little mist near the ground
		made.still.FillRect(0, y, frame.Width, 1, frame.Color{R: uint8(2 + y/8), G: uint8(8 + y/3), B: uint8(10 + y/5)})
	}
	random := dice(907)
	for trunk := range 7 {
		left, width := 3+trunk*9+int(random.roll()*4), 2+int(random.roll()*3)
		made.still.FillRect(left, 0, width, frame.Height-4, frame.Color{R: 14, G: 12, B: 12})
	}
	made.still.FillRect(0, frame.Height-5, frame.Width, 5, frame.Color{R: 6, G: 22, B: 10})
	periods := [...]int{100, 120, 150, 200, 300}
	for index := range made.fireflies {
		period := periods[index%len(periods)]
		made.fireflies[index] = placeholderFirefly{x: 4 + int(random.roll()*56), y: 14 + int(random.roll()*40),
			period: period, begins: int(random.roll() * float32(period))}
	}
	return made
}

func (p *placeholderForest) draw(f *frame.Frame, step int) {
	f.CopyFrom(&p.still)
	for _, firefly := range p.fireflies {
		turn := (step + firefly.begins) % firefly.period * wholeTurn / firefly.period
		x := float32(firefly.x) + 2.5*cosTurn(turn)
		y := float32(firefly.y) + 1.5*sinTurn(2*turn)
		glowAt(f, x, y, frame.Color{R: 210, G: 255, B: 90}, 250*(0.5-0.5*cosTurn(turn)))
	}
}

package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// What moves in the garden besides the air. All of it is slow: no light goes further in a frame than an eye that
// only glances would call still.

// glowFlies drift over the beds, on either side of the pond.
var glowFlies = [...]firefly{
	{x: 13, y: 40, reach: 5, times: 3, begins: 0}, {x: 50, y: 42, reach: 6, times: 4, begins: 400},
	{x: 8, y: 55, reach: 4, times: 5, begins: 700}, {x: 56, y: 56, reach: 4, times: 3, begins: 200},
	{x: 38, y: 41, reach: 5, times: 5, begins: 900},
}

func drawGlowFlies(f *frame.Frame, now moonlitMoment) {
	for index := range glowFlies {
		one := &glowFlies[index]
		turn := now.turn(one.times, one.begins)
		level := now.swell(one.times*5, one.begins*3)
		glowAt(f, one.x+one.reach*cosTurn(turn), one.y+0.6*one.reach*sinTurn(2*turn), fireflyColor, 200*level*level)
	}
}

// moteColor is the light that rises from the great lily.
var moteColor = frame.Color{R: 255, G: 206, B: 150}

// drawMotes lets that many lights rise from the lily, one after another, up past the wall into the sky.
func drawMotes(f *frame.Frame, count int, now moonlitMoment) {
	for index := range count {
		risen := now.share(5, index*wholeTurn/mostMotesShown)
		from := float32(lilyHeartX) + float32(index*5%13-6)
		x := from + 2.5*sinTurn(int(risen*1.5*wholeTurn)+index*300)
		glowAt(f, x, lilyHeartY-3-27*risen, moteColor, 210*sinTurn(int(risen*wholeTurn/2)))
	}
}

// nightMoth is a large pale moth that crosses the garden once in the loop.
type nightMoth struct {
	// spread and folded are its wings, between which it beats.
	spread, folded *stamp
	way            span
}

var silverMoth = func() nightMoth {
	inks := map[byte]frame.Color{'w': {R: 140, G: 168, B: 150}, 'd': {R: 92, G: 118, B: 128}, 'b': {R: 150, G: 130, B: 110}}
	return nightMoth{
		spread: newStamp(inks, "ww...ww", "wdw.wdw", ".wwbww.", "..dbd..", ".d...d."),
		folded: newStamp(inks, ".......", "..w.w..", "..wbw..", "..dbd..", "..d.d.."),
		way:    span{1400, 2420},
	}
}()

func (m *nightMoth) draw(f *frame.Frame, step int) {
	if step < m.way.from || step >= m.way.to {
		return
	}
	const beatSteps = 72
	share := float32(step-m.way.from) / float32(m.way.to-m.way.from)
	x := -9 + 80*share
	y := 32 - 7*sinTurn(int(share*wholeTurn*0.8)) + 2*sinTurn(int(share*wholeTurn*4))
	open := breath(uint64(step-m.way.from), beatSteps)
	m.spread.layAt(f, x, y, open)
	m.folded.layAt(f, x, y, 1-open)
}

// layAt covers what is there with the stamp at a place between LEDs, by a share from 0 to 1.
func (s *stamp) layAt(f *frame.Frame, x, y, share float32) {
	// Eight whole LEDs more keep both above nought, where cutting them off rounds them down
	left, top := int(x+16)-16, int(y+16)-16
	fx, fy := x-float32(left), y-float32(top)
	for _, pixel := range s.pixels {
		atX, atY := left+int(pixel.x), top+int(pixel.y)
		lay(f, atX, atY, pixel.c, int(256*share*(1-fx)*(1-fy)))
		lay(f, atX+1, atY, pixel.c, int(256*share*fx*(1-fy)))
		lay(f, atX, atY+1, pixel.c, int(256*share*(1-fx)*fy))
		lay(f, atX+1, atY+1, pixel.c, int(256*share*fx*fy))
	}
}

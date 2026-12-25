package director

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// needleDropSeconds is how long the needle drop takes: fifty frames of thirty a second.
const needleDropSeconds = 50.0 / 30

const (
	// The record reaches the edge of the panel, and its centre falls between the four middle pixels
	recordRadius = 31.5
	recordCentre = 31.5
	// groovePitch is how many pixels the needle moves inwards in a turn of the record.
	groovePitch = 5
	// The needle comes in from the upper right, an eighth of a turn before three o'clock
	needleTurns = -0.125
	// labelRadius is how much of the middle goes dark while the picture is a record.
	labelRadius = 2
)

var (
	toneArmColor   = frame.Color{R: 120, G: 128, B: 140}
	needleTipColor = frame.Color{R: 255, G: 236, B: 190}
)

// needleDrop makes the picture a record. It turns exactly once, and while it does a needle crosses it from
// the rim to the middle, cutting the next picture into the groove behind it.
type needleDrop struct {
	places [frame.Width * frame.Height]recordPlace
}

// recordPlace is what a pixel of the panel is to a record that lies on it.
type recordPlace struct {
	// fromCentreX and fromCentreY are in half pixels, so that they are whole numbers.
	fromCentreX, fromCentreY int32
	radius                   float32
	ring                     int32
	// behindNeedle is how much further in than this place the needle is by the time the record has brought
	// the place to it, in pixels.
	behindNeedle float32
	// sheen is the light that lies across a record and does not turn with it, 0 to 256.
	sheen int32
}

func newNeedleDrop() *needleDrop {
	n := &needleDrop{}
	for y := range frame.Height {
		for x := range frame.Width {
			fromCentreX, fromCentreY := float64(x)-recordCentre, float64(y)-recordCentre
			radius := math.Hypot(fromCentreX, fromCentreY)
			turns := math.Atan2(fromCentreY, fromCentreX) / (2 * math.Pi)
			behind := turns - needleTurns
			behind -= math.Floor(behind)
			n.places[y*frame.Width+x] = recordPlace{
				fromCentreX:  int32(2*x - (frame.Width - 1)),
				fromCentreY:  int32(2*y - (frame.Height - 1)),
				radius:       float32(radius),
				ring:         int32(radius),
				behindNeedle: float32(behind * groovePitch),
				sheen:        int32(math.Pow(math.Abs(math.Cos(2*math.Pi*(turns-0.07))), 14) * 256),
			}
		}
	}
	return n
}

func (n *needleDrop) Draw(dst, from, to *frame.Frame, step, steps int) {
	if step >= steps {
		dst.CopyFrom(to)
		return
	}
	t := float32(step) / float32(steps)
	// How much of a record the picture is, 0 to 256
	record := int32(256 * smoothBetween(0, 0.16, t) * (1 - smoothBetween(0.7, 0.97, t)))

	// The rim leads and the middle follows, so the picture winds up and lets go
	var cos, sin [frame.Width]int32
	for ring := range cos {
		lag := (recordRadius - float32(ring)) * 0.0028
		turned := recordTurns(t - lag)
		cos[ring], sin[ring] = int32(cosine(turned)*4096), int32(sine(turned)*4096)
	}
	needleRadius := between(recordRadius+groovePitch+1, 0, smoothBetween(0.13, 0.7, t))

	// The needle never passes over the corners: they change while they are out
	corners := from
	if t > 0.4 {
		corners = to
	}

	for index := range n.places {
		place := &n.places[index]
		inCorner := place.radius > recordRadius
		sinceCut := place.radius + place.behindNeedle - needleRadius
		source := from
		switch {
		case inCorner:
			source = corners
		case sinceCut > 0:
			source = to
		}

		// Half pixels in 4096ths, rounded back to whole pixels
		c, s := cos[place.ring], sin[place.ring]
		x := (place.fromCentreX*c + place.fromCentreY*s + (frame.Width-1)*4096 + 4096) >> 13
		y := (place.fromCentreY*c - place.fromCentreX*s + (frame.Height-1)*4096 + 4096) >> 13
		var r, g, b int32
		if uint32(x) < frame.Width && uint32(y) < frame.Height {
			pixel := source.Pix[(int(y)*frame.Width+int(x))*3:][:3]
			r, g, b = int32(pixel[0]), int32(pixel[1]), int32(pixel[2])
		}

		if inCorner || place.ring < labelRadius {
			// A record is round and has a hole
			r, g, b = r*(256-record)>>8, g*(256-record)>>8, b*(256-record)>>8
		} else {
			// Every third ring is the wall between two grooves; the light lies across them all
			shade, vinyl := int32(256), int32(20)
			if place.ring%3 == 0 {
				shade, vinyl = 256-record*5/8, 0
			}
			light := (vinyl + place.sheen*70>>8) * record >> 8
			// What was cut a moment ago still shines
			if sinceCut > 0 && sinceCut < 1.3 {
				light += 110 * record >> 8
			}
			r = min(r*shade>>8+light, 255)
			g = min(g*shade>>8+light, 255)
			b = min(b*shade>>8+light+light>>3, 255)
		}
		out := dst.Pix[index*3:][:3]
		out[0], out[1], out[2] = uint8(r), uint8(g), uint8(b)
	}
	drawToneArm(dst, t, needleRadius)
}

// recordTurns is how far round the record is: it takes hold, turns once, and is stopped by a hand, a little
// too far and back.
func recordTurns(t float32) float32 {
	const stopped = 0.74
	if t <= 0 {
		return 0
	}
	if t < stopped {
		// Starts from rest and arrives still moving
		turning := t / stopped
		return turning * turning * (1.55 - 0.55*turning)
	}
	// Overshoots at the speed it arrived with, and is damped to rest by the last frame
	late := (t - stopped) / (1 - stopped)
	return 1 + 0.075*sine(late)*(1-late)*(1-late)
}

// drawToneArm draws a line from the top right corner to the needle's bright tip, while the needle is down.
func drawToneArm(dst *frame.Frame, t, needleRadius float32) {
	const (
		restRadius     = 46
		pivotX, pivotY = 66, 4
		points         = 60
	)
	down := smoothBetween(0.02, 0.14, t) * (1 - smoothBetween(0.68, 0.8, t))
	if down <= 0 {
		return
	}
	radius := between(restRadius, max(labelRadius, min(needleRadius, recordRadius-1)), down)
	tipX, tipY := recordCentre+radius*cosine(needleTurns), recordCentre+radius*sine(needleTurns)
	for point := float32(0); point <= points; point++ {
		x, y := between(tipX, pivotX, point/points), between(tipY, pivotY, point/points)
		brighten(dst, int(x+0.5), int(y+0.5), toneArmColor)
	}
	left, top := int(tipX), int(tipY)
	for y := top; y <= top+1; y++ {
		for x := left; x <= left+1; x++ {
			brighten(dst, x, y, needleTipColor)
		}
	}
}

// brighten lights a pixel at least as much as the colour, channel by channel.
func brighten(f *frame.Frame, x, y int, c frame.Color) {
	under := f.At(x, y)
	f.Set(x, y, frame.Color{R: max(under.R, c.R), G: max(under.G, c.G), B: max(under.B, c.B)})
}

func between(from, to, amount float32) float32 { return from + (to-from)*amount }

// smoothBetween goes from 0 to 1 as value goes from low to high, starting and stopping gently.
func smoothBetween(low, high, value float32) float32 {
	t := max(0, min(1, (value-low)/(high-low)))
	return t * t * (3 - 2*t)
}

// sineTable is one turn. Every ring of the record needs two values from it in every frame, on a slow
// processor.
var sineTable = func() (table [2048]float32) {
	for index := range table {
		table[index] = float32(math.Sin(2 * math.Pi * float64(index) / float64(len(table))))
	}
	return table
}()

// sine takes its angle in turns, which may be negative.
func sine(turns float32) float32 {
	return sineTable[int(math.Floor(float64(turns*float32(len(sineTable)))))&(len(sineTable)-1)]
}

func cosine(turns float32) float32 { return sine(turns + 0.25) }

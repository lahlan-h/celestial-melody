package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	revolutionsPerMinute = 10

	// One unlit pixel all round, so the record never touches the edge of the panel
	recordRadius       = frame.Width/2 - 1
	spindleHoleRadius  = 2
	recordOutlineWidth = 1

	// texelsPerPixel is how many of the cover's pixels lie across one of the panel's
	texelsPerPixel = CoverSize / frame.Width
)

var recordOutlineColor = frame.Color{R: 0x40, G: 0x40, B: 0x40}

// nowPlaying is the album cover as a record that turns while the music plays, or the logo at rest while
// there is no cover to show.
type nowPlaying struct {
	resting rest

	// cover is the art that light was made from
	cover *Cover
	light coverLight

	started  bool
	lastTick uint64
	// turnedTicks is how many frames of turning the record is from upright, less than one revolution
	turnedTicks uint64
}

func (s *nowPlaying) Draw(f *frame.Frame, in *Inputs) {
	s.turn(in)
	if in.Track == nil || in.Track.Cover == nil {
		s.resting.Draw(f, in)
		return
	}
	if in.Track.Cover != s.cover {
		s.cover = in.Track.Cover
		s.light.soften(s.cover)
	}

	angle := 2 * math.Pi * float64(s.turnedTicks) / float64(ticksPerRevolution(in))
	f.CopyFrom(&outlinedRecord)
	drawCover(f, &s.light, angle)
}

// turn advances the record by a fixed step for every frame shown, so a late frame is a pause and not a jump.
func (s *nowPlaying) turn(in *Inputs) {
	if s.started && in.Track != nil && in.Track.Playing {
		s.turnedTicks = (s.turnedTicks + in.Tick - s.lastTick) % ticksPerRevolution(in)
	}
	s.started, s.lastTick = true, in.Tick
}

func ticksPerRevolution(in *Inputs) uint64 {
	return uint64(60 * in.TicksPerSecond / revolutionsPerMinute)
}

// coverSpan is a run of panel pixels in one row that show the cover.
type coverSpan struct{ y, left, right int }

// The outlines, and which pixels show the cover, are the same in every frame.
var outlinedRecord, coverSpans = layOutRecord()

func layOutRecord() (outlined frame.Frame, spans []coverSpan) {
	for y := range frame.Height {
		var open bool
		for x := range frame.Width {
			// Measured from the middle of each pixel, as the panel's centre falls between four of them
			distance := math.Hypot(float64(x)+0.5-frame.Width/2, float64(y)+0.5-frame.Height/2)

			onRecord := distance < recordRadius && distance >= spindleHoleRadius
			onOutline := onRecord && (distance >= recordRadius-recordOutlineWidth ||
				distance < spindleHoleRadius+recordOutlineWidth)
			if onOutline {
				outlined.Set(x, y, recordOutlineColor)
			}

			showsCover := onRecord && !onOutline
			if showsCover && !open {
				spans = append(spans, coverSpan{y: y, left: x})
			}
			if showsCover {
				spans[len(spans)-1].right = x + 1
			}
			open = showsCover
		}
	}
	return outlined, spans
}

// coverLight is a cover as amounts of light, softened to the detail the panel's pixels can carry. Without
// the softening a detail smaller than the gap between two panel pixels would vanish whenever it fell there.
type coverLight struct {
	pix     [CoverSize * CoverSize * 3]uint16
	scratch [CoverSize * CoverSize * 3]uint16
}

// The weights with which soften mixes a cover pixel, its neighbours and the next ones out. Any set whose
// even and odd places weigh the same keeps a detail as bright on a panel pixel as between two; this one does
// so for a cover turned to a slant as well, with the least blur that keeps a dot's light within a tenth.
const (
	middleWeight = 18
	nearWeight   = 10
	farWeight    = 1
	weightSum    = middleWeight + 2*nearWeight + 2*farWeight
)

// soften mixes every pixel with its neighbours, first across and then down.
func (light *coverLight) soften(cover *Cover) {
	for y := range CoverSize {
		row := y * CoverSize
		for x := range CoverSize {
			farLeft, left := row+max(x-2, 0), row+max(x-1, 0)
			right, farRight := row+min(x+1, CoverSize-1), row+min(x+2, CoverSize-1)
			for channel := range 3 {
				at := func(pixel int) uint32 { return uint32(levelToLight[cover.Pix[pixel*3+channel]]) }
				light.scratch[(row+x)*3+channel] = mixLight(at(farLeft), at(left), at(row+x), at(right), at(farRight))
			}
		}
	}

	const rowLength = CoverSize * 3
	rowAt := func(y int) []uint16 {
		return light.scratch[min(max(y, 0), CoverSize-1)*rowLength:][:rowLength]
	}
	for y := range CoverSize {
		farAbove, above, here, below, farBelow := rowAt(y-2), rowAt(y-1), rowAt(y), rowAt(y+1), rowAt(y+2)
		softened := light.pix[y*rowLength:][:rowLength]
		for offset := range softened {
			softened[offset] = mixLight(uint32(farAbove[offset]), uint32(above[offset]), uint32(here[offset]),
				uint32(below[offset]), uint32(farBelow[offset]))
		}
	}
}

func mixLight(farBefore, before, middle, after, farAfter uint32) uint16 {
	sum := middle*middleWeight + (before+after)*nearWeight + (farBefore+farAfter)*farWeight
	return uint16((sum + weightSum/2) / weightSum)
}

// drawCover fills the disc between the outlines with the cover turned clockwise by angle. Every panel pixel
// is turned backwards to find where on the cover it lies, and takes the four cover pixels round that place
// in proportion to how near each is.
func drawCover(f *frame.Frame, light *coverLight, angle float64) {
	// Positions are in 65536ths of a cover pixel, because whole numbers are quicker than fractions on the Pi
	const one = 1 << 16
	sine, cosine := math.Sincos(angle)
	stepX := int(math.Round(cosine * texelsPerPixel * one))
	stepY := int(math.Round(-sine * texelsPerPixel * one))
	// The middle of cover pixel 0 is position 0, which puts the cover's centre at 63.5
	const centre = (CoverSize - 1) * one / 2

	for _, span := range coverSpans {
		fromCentreX := (float64(span.left) + 0.5 - frame.Width/2) * texelsPerPixel * one
		fromCentreY := (float64(span.y) + 0.5 - frame.Height/2) * texelsPerPixel * one
		x := centre + int(math.Round(fromCentreX*cosine+fromCentreY*sine))
		y := centre + int(math.Round(fromCentreY*cosine-fromCentreX*sine))

		row := f.Pix[(span.y*frame.Width+span.left)*3 : (span.y*frame.Width+span.right)*3]
		for len(row) >= 3 {
			// The disc lies well inside the cover at every angle, so the four are always there
			offset := (y>>16*CoverSize + x>>16) * 3
			upper := light.pix[offset : offset+6 : offset+6]
			lower := light.pix[offset+CoverSize*3:][:6:6]

			right, down := uint32(x>>8&0xff), uint32(y>>8&0xff)
			lowerRight := right * down
			lowerLeft := down<<8 - lowerRight
			upperRight := right<<8 - lowerRight
			upperLeft := 1<<16 - lowerRight - lowerLeft - upperRight

			row[0] = lightToLevel[(uint32(upper[0])*upperLeft+uint32(upper[3])*upperRight+
				uint32(lower[0])*lowerLeft+uint32(lower[3])*lowerRight)>>lightTableShift]
			row[1] = lightToLevel[(uint32(upper[1])*upperLeft+uint32(upper[4])*upperRight+
				uint32(lower[1])*lowerLeft+uint32(lower[4])*lowerRight)>>lightTableShift]
			row[2] = lightToLevel[(uint32(upper[2])*upperLeft+uint32(upper[5])*upperRight+
				uint32(lower[2])*lowerLeft+uint32(lower[5])*lowerRight)>>lightTableShift]

			row = row[3:]
			x += stepX
			y += stepY
		}
	}
}

// The panel does not shine in proportion to a level: its library follows the eye's response (CIE 1931), so
// level 128 gives off a fifth of the light of 255. A dot shared by two pixels at half its level each would
// therefore dim as it turned, so sharing is done in light and turned back into levels at the end.
const (
	fullLight = 1<<16 - 1
	// lightTableShift takes light weighted by 65536ths down to an index of lightToLevel
	lightTableShift = 20
)

var levelToLight, lightToLevel = makeLightTables()

func makeLightTables() (toLight [256]uint16, toLevel [1 << 12]uint8) {
	for level := range toLight {
		toLight[level] = uint16(math.Round(lightOfLevel(float64(level)) * fullLight))
	}

	level := 0
	for index := range toLevel {
		light := (float64(index) + 0.5) / float64(len(toLevel))
		// The nearest level is the last one whose light is not past the middle of the step below it
		for level < 255 && lightOfLevel(float64(level)+0.5) <= light {
			level++
		}
		toLevel[index] = uint8(level)
	}
	return toLight, toLevel
}

// lightOfLevel returns how much of its full light a panel pixel gives off at a level, from 0 to 1.
func lightOfLevel(level float64) float64 {
	lightness := level * 100 / 255
	if lightness <= 8 {
		return lightness / 902.3
	}
	return math.Pow((lightness+16)/116, 3)
}

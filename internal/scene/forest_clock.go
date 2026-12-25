package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

const (
	// clockEdge is the columns and rows between the forest clock and the panel's edges. As many as a mark takes,
	// so that one in the corner never covers a figure.
	clockEdge = markSize

	// besideGap is the dark columns between the largest figures and what is written small beside them, and
	// besideWidth how many that takes: AM, PM and two figures of the large face are all as wide.
	besideGap   = 3
	besideWidth = 9

	// clockDateGap is the rows between the time and the date.
	clockDateGap = 3
	// clockDateLevel makes the date dimmer than the time, which is what is looked for first.
	clockDateLevel = 200
)

// clockFigures is how the figures of each size are written: in which face, and how many LEDs wide and high
// each of its dots is.
var clockFigures = [...]struct {
	face  *face
	scale int
}{
	ClockSmall: {compactFace, 1}, ClockMedium: {largeFace, 1}, ClockLarge: {largeFace, 2},
}

var clockColors = [...]frame.Color{
	ClockCream: timeColor,
	ClockWhite: white,
	ClockGold:  {R: 255, G: 190, B: 40},
	ClockEmber: {R: 255, G: 112, B: 32},
	ClockLeaf:  {R: 136, G: 240, B: 84},
	ClockAqua:  {R: 72, G: 226, B: 232},
	ClockRose:  {R: 255, G: 124, B: 158},
	ClockLilac: {R: 188, G: 156, B: 255},
}

// clockPart is a piece of the forest clock's lettering: the figures, AM or PM, the seconds or the date.
type clockPart struct {
	text                     phrase
	face                     *face
	scale                    int
	left, top, width, height int
	color                    frame.Color
}

func (p *clockPart) draw(f *frame.Frame) {
	if p.scale == 1 {
		p.face.draw(f, p.left, p.top, p.text.text(), p.color)
		return
	}
	x, before := p.left, rune(0)
	for _, character := range p.text.text() {
		shape := p.face.glyph(character, before)
		for row := range p.face.height {
			for column := range shape.width {
				if shape.rows[row]>>(shape.width-1-column)&1 != 0 {
					f.FillRect(x+column*p.scale, p.top+row*p.scale, p.scale, p.scale, p.color)
				}
			}
		}
		x += (shape.width + 1) * p.scale
		before = character
	}
}

// clockLayout is the forest clock's lettering, each part where it stands on the panel.
type clockLayout struct {
	parts [4]clockPart
	count int
}

// add puts a part after the others, still to be placed, and returns it.
func (l *clockLayout) add(text phrase, written *face, scale int, c frame.Color) *clockPart {
	part := &l.parts[l.count]
	l.count++
	*part = clockPart{text: text, face: written, scale: scale, color: c,
		width: written.width(text.text()) * scale, height: written.height * scale}
	return part
}

// drawForestClock writes the time over the forest, where and how the owner wants it.
func drawForestClock(f *frame.Frame, in *Inputs) {
	layout := layOutForestClock(in)
	parts := layout.parts[:layout.count]
	shadeBehind(f, parts)
	for index := range parts {
		parts[index].draw(f)
	}
}

// layOutForestClock decides what is written and where. Beside the largest figures there is no room for seconds
// of the same size, so they are written smaller on the same baseline, and AM or PM goes above them. Until the
// clock has been set there are only the dashes.
func layOutForestClock(in *Inputs) clockLayout {
	var layout clockLayout
	look, now := &in.Forest.Clock, timeNow(in)
	size, color := clockFigures[look.Size], clockColors[look.Color]
	hasSeconds, hasDate := look.Seconds && in.ClockSynced, look.Date && in.ClockSynced
	secondsBeside := hasSeconds && look.Size == ClockLarge

	if hasSeconds && !secondsBeside {
		now.figures.add(":")
		now.figures.addTwoFigures(in.Now.Second())
	}
	figures := layout.add(now.figures, size.face, size.scale, color)
	timeWidth, blockHeight := figures.width, figures.height

	gap := halfGap
	if look.Size == ClockLarge {
		gap = besideGap
	}
	if secondsBeside || now.half != "" {
		timeWidth += gap + besideWidth
	}
	if hasDate {
		blockHeight += clockDateGap + TextHeight
	}

	figures.left, figures.top = look.Position.left(timeWidth), look.Position.top(blockHeight)
	besideLeft, baseline := figures.left+figures.width+gap, figures.top+figures.height
	if now.half != "" {
		var text phrase
		text.add(now.half)
		half := layout.add(text, compactFace, 1, color)
		half.left, half.top = besideLeft, baseline-half.height
		if secondsBeside {
			half.top = figures.top
		}
	}
	if secondsBeside {
		var text phrase
		text.addTwoFigures(in.Now.Second())
		seconds := layout.add(text, largeFace, 1, color)
		// Against the right, so that the last figure keeps its place when the first is a narrow 1
		seconds.left, seconds.top = besideLeft+besideWidth-seconds.width, baseline-seconds.height
	}
	if hasDate {
		var text phrase
		text.add(weekdays[in.Now.Weekday()])
		text.add(" ")
		text.addNumber(in.Now.Day())
		date := layout.add(text, compactFace, 1, scaled(color, clockDateLevel))
		date.left, date.top = look.Position.left(date.width), baseline+clockDateGap
	}
	return layout
}

// left is where something of the given width begins at this position, and top where something of the given
// height does. The positions are in rows of three, from the top left.
func (position ClockPosition) left(width int) int { return placed(int(position)%3, width, frame.Width) }
func (position ClockPosition) top(height int) int {
	return placed(int(position)/3, height, frame.Height)
}

// placed is where a length begins along a side of the panel: near its start for 0, in the middle for 1 and near
// its end for 2.
func placed(third, length, side int) int {
	switch third {
	case 0:
		return clockEdge
	case 1:
		return (side - length + 1) / 2
	default:
		return side - clockEdge - length
	}
}

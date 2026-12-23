package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/occasion"
)

var countdownColor = frame.Color{R: 255, G: 72, B: 48}

// christmasTree is as tall as a widget's box, and slim so that two figures beside it keep clear of the time.
var christmasTree = newStamp(
	map[byte]frame.Color{
		'y': {R: 255, G: 200, B: 72}, 'g': {R: 20, G: 168, B: 60}, 'r': countdownColor, 't': {R: 150, G: 84, B: 32},
	},
	"..y..", "..g..", ".ggg.", ".grg.", "..g..", ".ggg.", "gyggg", ".ggg.", "ggrgg", "ggggg", "..t..")

// daysCountedAt is the days until Christmas that a corner shows in place of its widget, if it is to show them now.
func daysCountedAt(place corner, in *Inputs) (days int, isShown bool) {
	if !in.ClockSynced || int(place)+1 != in.Planets.CountdownCorner {
		return 0, false
	}
	return occasion.DaysUntilChristmas(in.Now)
}

// drawCountdown draws a tree against the panel's edge with the days left beside it. The figures stand on the
// box's outer line, where the outermost orbit leaves the most room.
func drawCountdown(f *frame.Frame, place corner, days int) {
	christmasTree.draw(f, place.left(christmasTree.width), place.top(christmasTree.height))

	var left phrase
	left.addNumber(days)
	x := christmasTree.width + 1
	if place.isRight() {
		x = frame.Width - x - compactFace.width(left.text())
	}
	compactFace.draw(f, x, place.top(TextHeight), left.text(), countdownColor)
}

package special

import (
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// captionRow leaves a dark row under the lettering.
const captionRow = frame.Height - scene.TextHeight - 1

// writeCaption writes along the foot of the panel. Everything the pieces with a sky write goes through it.
func writeCaption(f *frame.Frame, x int, text string, c lightColor, level float32) {
	// The LEDs do not light below about this level, and would drop out one colour at a time
	const faintest = 0.08
	if level < faintest {
		return
	}
	color := frame.Color{R: uint8(c.r * level), G: uint8(c.g * level), B: uint8(c.b * level)}
	scene.DrawText(f, x, captionRow, text, color)
}

// writeCentredCaption writes in the middle of the foot of the panel.
func writeCentredCaption(f *frame.Frame, text string, c lightColor, level float32) {
	writeCaption(f, (frame.Width-scene.TextWidth(text))/2, text, c, level)
}

// dateGap is how many dark columns there are between the parts of a date.
const dateGap = 3

// yearEndOf is where the year ends in a date that stands in the middle of the panel.
func yearEndOf(date time.Time) int {
	width := scene.TextWidth(date.Format("2")) + dateGap + scene.TextWidth(date.Format("Jan")) + dateGap +
		scene.TextWidth(date.Format("2006"))
	return (frame.Width + width) / 2
}

// writeDate writes a date such as "9 Mar 2024", with the same gap on both sides of the month whatever its width.
// While the years run, the year has to end at the same column, so that its last figures stand still as the narrow
// 1 of 1999 gives way to a 2. The day and month have a level of their own, because they are a blur meanwhile.
func writeDate(f *frame.Frame, date time.Time, yearEnd int, c lightColor, dayLevel, yearLevel float32) {
	var space [4]byte
	year := string(strconv.AppendInt(space[:0], int64(date.Year()), 10))
	left := yearEnd - scene.TextWidth(year)
	writeCaption(f, left, year, c, yearLevel)
	month := date.Month().String()[:3]
	left -= dateGap + scene.TextWidth(month)
	writeCaption(f, left, month, c, dayLevel)
	day := string(strconv.AppendInt(space[:0], int64(date.Day()), 10))
	writeCaption(f, left-dateGap-scene.TextWidth(day), day, c, dayLevel)
}

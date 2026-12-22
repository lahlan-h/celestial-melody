package special

import (
	"strconv"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// captionFace is the lettering of the sky pieces. Everything they write goes through writeCaption, so another
// face is a change to these two lines.
var captionFace = font.Small

const captionRow = frame.Height - font.Height

// writeCaption writes along the foot of the panel and returns how far the pen moved.
func writeCaption(f *frame.Frame, x int, text string, c lightColor, level float32) (advance int) {
	// The LEDs do not light below about this level, and would drop out one colour at a time
	const faintest = 0.08
	if level < faintest {
		return captionFace.Width(text)
	}
	color := frame.Color{R: uint8(c.r * level), G: uint8(c.g * level), B: uint8(c.b * level)}
	return captionFace.Draw(f, x, captionRow, text, color)
}

// writeCentredCaption writes in the middle of the foot of the panel.
func writeCentredCaption(f *frame.Frame, text string, c lightColor, level float32) {
	inked := captionFace.Width(text) - font.Gap
	writeCaption(f, (frame.Width-inked)/2, text, c, level)
}

// dateColumns is where the parts of a date go: the day ends where the month begins, and the month and the
// year always begin at the same column, so that the year stands still while the days run.
var dateColumns = func() (columns struct{ month, year int }) {
	widestMonth := 0
	for month := time.January; month <= time.December; month++ {
		widestMonth = max(widestMonth, captionFace.Width(month.String()[:3]))
	}
	day, year := captionFace.Width("00"), captionFace.Width("0000")-font.Gap
	left := (frame.Width - (day + font.Gap + widestMonth + font.Gap + year) + 1) / 2
	columns.month = left + day + font.Gap
	columns.year = columns.month + widestMonth + font.Gap
	return columns
}()

// writeDate writes a date such as "9 Mar 2024". The day and month have a level of their own, because they are
// a blur while the years go by.
func writeDate(f *frame.Frame, date time.Time, c lightColor, dayLevel, yearLevel float32) {
	var space [4]byte
	day := string(strconv.AppendInt(space[:0], int64(date.Day()), 10))
	writeCaption(f, dateColumns.month-font.Gap-captionFace.Width(day), day, c, dayLevel)
	writeCaption(f, dateColumns.month, date.Month().String()[:3], c, dayLevel)
	year := string(strconv.AppendInt(space[:0], int64(date.Year()), 10))
	writeCaption(f, dateColumns.year, year, c, yearLevel)
}

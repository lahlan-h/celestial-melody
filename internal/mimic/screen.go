package mimic

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// One row of the terminal carries two rows of the panel, which makes a pixel about square
	pictureRows = frame.Height / 2
	// The picture and the line around it
	pictureBoxColumns = frame.Width + 2
	pictureBoxRows    = pictureRows + 2

	// A key or nothing, and a space
	keyColumns   = 2
	labelColumns = 14
	// What a line of the device's state needs to be read: the label and a Wi-Fi name or an address
	leastInformationColumns = 36
	// The frame, a space, the picture in its box, two spaces, the device's state, a space, the frame
	columnsAroundInformation = 1 + 1 + pictureBoxColumns + 2 + 1 + 1

	// LeastColumns and LeastRows are the smallest window the mimic fits in.
	LeastColumns = columnsAroundInformation + leastInformationColumns
	LeastRows    = pictureBoxRows + 2
	// In a wider window the frame would be mostly empty
	mostColumns = columnsAroundInformation + 64

	title = " Celestial Melody: mimic device "
	hint  = " A letter before a line is the key that changes it. q stops the mimic. "

	upperHalfBlock = "▀"

	styleReset   = "\x1b[0m"
	styleDim     = "\x1b[2m"
	styleWarning = "\x1b[33m"
	styleKey     = "\x1b[1;36m"
)

// line is one line of what the device says about itself. Without a label the text has the whole width.
type line struct {
	// key is the key that changes what the line says, or 0 when no key does.
	key       byte
	label     string
	text      string
	isWarning bool
}

// compose returns the rows of the whole screen: the picture on the left and the lines on the right, in a frame.
// A window that is too small gets the reason instead.
func compose(columns, rows int, picture *frame.Frame, lines []line) []string {
	if columns < LeastColumns || rows < LeastRows {
		return []string{fmt.Sprintf("The mimic needs a window of %d columns by %d rows. This one has %d by %d: "+
			"make it larger.", LeastColumns, LeastRows, columns, rows)}
	}
	columns = min(columns, mostColumns)

	screen := make([]string, 0, LeastRows)
	screen = append(screen, styleDim+"┌─"+title+strings.Repeat("─", columns-3-utf8.RuneCountInString(title))+
		"┐"+styleReset)
	for row := range pictureBoxRows {
		information := line{}
		if row < len(lines) {
			information = lines[row]
		}
		screen = append(screen, styleDim+"│ "+styleReset+pictureBoxRow(picture, row)+"  "+
			information.render(informationColumns(columns))+styleDim+" │"+styleReset)
	}
	screen = append(screen, styleDim+"└─"+hint+strings.Repeat("─", columns-3-utf8.RuneCountInString(hint))+
		"┘"+styleReset)
	return screen
}

// informationColumns is the room a line of the device's state has in a window of so many columns.
func informationColumns(windowColumns int) int {
	return min(windowColumns, mostColumns) - columnsAroundInformation
}

func pictureBoxRow(picture *frame.Frame, row int) string {
	switch row {
	case 0:
		return styleDim + "┌" + strings.Repeat("─", frame.Width) + "┐" + styleReset
	case pictureBoxRows - 1:
		return styleDim + "└" + strings.Repeat("─", frame.Width) + "┘" + styleReset
	}
	return styleDim + "│" + styleReset + pictureRow(picture, row-1) + styleDim + "│" + styleReset
}

// pictureRow draws two rows of the panel as one of the terminal: each character's upper half is one pixel, and
// its background the pixel underneath.
func pictureRow(picture *frame.Frame, row int) string {
	var drawn strings.Builder
	var upper, lower frame.Color
	for x := range frame.Width {
		upperHere, lowerHere := picture.At(x, 2*row), picture.At(x, 2*row+1)
		// Most neighbours are the same colour, and naming it again would triple what the terminal is sent
		if x == 0 || upperHere != upper || lowerHere != lower {
			upper, lower = upperHere, lowerHere
			fmt.Fprintf(&drawn, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm",
				upper.R, upper.G, upper.B, lower.R, lower.G, lower.B)
		}
		drawn.WriteString(upperHalfBlock)
	}
	drawn.WriteString(styleReset)
	return drawn.String()
}

// render returns the line in exactly so many columns.
func (l line) render(columns int) string {
	style := ""
	if l.isWarning {
		style = styleWarning
	}
	if l.label == "" {
		return style + fit(l.text, columns) + styleReset
	}
	key := ""
	if l.key != 0 {
		key = string(l.key)
	}
	return styleKey + fit(key, keyColumns) + styleReset + styleDim + fit(l.label, labelColumns) + styleReset +
		style + fit(l.text, columns-keyColumns-labelColumns) + styleReset
}

// fit cuts or pads a text to a width, counted in letters: a Wi-Fi name in wide letters sits a little off.
func fit(text string, columns int) string {
	text = shorten(text, columns)
	return text + strings.Repeat(" ", columns-utf8.RuneCountInString(text))
}

// shorten cuts a text to at most so many letters, the last of which then says that there was more.
func shorten(text string, mostLetters int) string {
	letters := []rune(text)
	if len(letters) <= mostLetters {
		return text
	}
	return string(letters[:mostLetters-1]) + "…"
}

// wrap breaks a text into lines of at most so many letters.
func wrap(text string, columns int) []string {
	var lines []string
	for part := range slices.Chunk([]rune(text), columns) {
		lines = append(lines, string(part))
	}
	return lines
}

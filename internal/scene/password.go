package scene

import (
	"strconv"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// The password is written in groups of four, two to a line. The letters stand further apart than in other
	// text, because each is copied by itself.
	passwordGroup     = 4
	passwordLetterGap = 2
	passwordGroupGap  = 7
	passwordFirstLine = 35
	passwordLinePitch = 8

	messageLinePitch = 9

	// The widest line that keeps clear of the panel's edge
	widestLine = frame.Width - 2
)

var (
	passwordColor     = scaled(timeColor, 200)
	instructionsColor = widgetColor
)

// HotspotPassword draws the way into the setup page for a phone that cannot scan: which network to choose, its
// password, and the address of the page behind it. What is to be looked for or typed is brighter than the rest.
func HotspotPassword(name, password, pageAddress string) *frame.Frame {
	picture := &frame.Frame{}
	centred := func(y int, line string, c frame.Color) { drawCentred(picture, y, line, c) }
	centred(2, "JOIN WI-FI", instructionsColor)
	first, second := nameLines(name)
	centred(8, first, passwordColor)
	centred(14, second, passwordColor)
	centred(22, "PASSWORD", instructionsColor)
	// It is in capitals like everything on the panel, and has to be typed so. The number says that the gaps are none
	// of it
	centred(28, strconv.Itoa(len(password))+" CAPITALS", instructionsColor)

	const lineLength = 2 * passwordGroup
	for y := passwordFirstLine; password != ""; y += passwordLinePitch {
		line := password[:min(lineLength, len(password))]
		password = password[len(line):]
		drawGroups(picture, y, line)
	}

	centred(51, "THEN OPEN", instructionsColor)
	centred(57, pageAddress, passwordColor)
	return picture
}

// Message draws a few words in the middle of the panel, a line of them to a line.
func Message(text string) *frame.Frame {
	picture := &frame.Frame{}
	lines := strings.Split(text, "\n")
	y := (frame.Height - len(lines)*messageLinePitch + messageLinePitch - TextHeight) / 2
	for _, line := range lines {
		drawCentred(picture, y, line, passwordColor)
		y += messageLinePitch
	}
	return picture
}

func drawCentred(picture *frame.Frame, y int, line string, c frame.Color) {
	DrawText(picture, (frame.Width-TextWidth(line)+1)/2, y, line, c)
}

// nameLines breaks a network's name over two lines, after a hyphen or a space where that fits. A name that is too wide
// for both, which only one of the owner's own can be, loses its end: the start is enough to find it in a phone's list.
func nameLines(name string) (first, second string) {
	fitting := func(text []rune) int {
		length := len(text)
		for TextWidth(string(text[:length])) > widestLine {
			length--
		}
		return length
	}
	letters := []rune(name)
	end := fitting(letters)
	if end < len(letters) {
		for at := end; at > 0; at-- {
			if strings.ContainsRune("- ", letters[at-1]) && fitting(letters[at:]) == len(letters)-at {
				end = at
				break
			}
		}
	}
	rest := letters[end:]
	return strings.TrimSpace(string(letters[:end])), string(rest[:fitting(rest)])
}

func drawGroups(picture *frame.Frame, y int, line string) {
	// Before a letter: how far it is from the one before it
	gap := func(index int) int {
		switch {
		case index == 0:
			return 0
		case index%passwordGroup == 0:
			return passwordGroupGap
		}
		return passwordLetterGap
	}
	width := 0
	for index := range line {
		width += gap(index) + TextWidth(line[index:index+1])
	}
	x := (frame.Width - width + 1) / 2
	for index := range line {
		letter := line[index : index+1]
		x += gap(index)
		DrawText(picture, x, y, letter, passwordColor)
		x += TextWidth(letter)
	}
}

package scene

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// The panel's lettering is that of a segment display: straight bars one LED thick with square ends. The time
// has large figures, and everything else is written in one compact face. Every LED of a character is lit at
// one level, and nothing round it is lit at all.

const (
	largeHeight = 9
	// TextHeight is the height of a line in the compact face.
	TextHeight = 5

	// unknownFigure stands where a figure would be if it were known, and for a character a face lacks, so
	// that one is seen rather than silently dropped
	unknownFigure = '='
	// leadingOne is the narrow 1 that begins a number. Its flag hangs below its top, or it would be a 7
	leadingOne = '\x01'
)

// glyph is a character's LEDs: a row to each entry, the leftmost LED in the highest of width bits.
type glyph struct {
	width int
	rows  [largeHeight]uint8
}

// face is one size of lettering.
type face struct {
	height int
	// glyphs is indexed by character. A width of zero marks one the face lacks.
	glyphs [256]glyph
}

// largeFace has figures only: words are never written in it.
var largeFace = newFace(largeHeight, map[rune]string{
	'0': "#### #..# #..# #..# #..# #..# #..# #..# ####", '1': "..#. .##. ..#. ..#. ..#. ..#. ..#. ..#. ..#.",
	'2': "#### ...# ...# ...# #### #... #... #... ####", '3': "#### ...# ...# ...# #### ...# ...# ...# ####",
	'4': "#..# #..# #..# #..# #### ...# ...# ...# ...#", '5': "#### #... #... #... #### ...# ...# ...# ####",
	'6': "#### #... #... #... #### #..# #..# #..# ####", '7': "#### ...# ...# ...# ...# ...# ...# ...# ...#",
	'8': "#### #..# #..# #..# #### #..# #..# #..# ####", '9': "#### #..# #..# #..# #### ...# ...# ...# ####",
	leadingOne: ".# ## .# .# .# .# .# .# .#",
	':':        ". . # # . # # . .", '-': ".. .. .. .. ## .. .. .. ..",
	unknownFigure: ".... .... .... .... #### .... .... .... ....", '°': "## ## .. .. .. .. .. .. ..",
})

// compactFace keeps apart the letters that a segment display confuses: S has slanting shoulders where 5 has
// square ones, O is cut at the corners where 0 is not, and Z has a slope where 2 has a bar. It has capitals
// only, and small letters are written as those.
var compactFace = newFace(TextHeight, map[rune]string{
	'0': "### #.# #.# #.# ###", '1': ".#. ##. .#. .#. ###", '2': "### ..# ### #.. ###", '3': "### ..# ### ..# ###",
	'4': "#.# #.# ### ..# ..#", '5': "### #.. ### ..# ###", '6': "### #.. ### #.# ###", '7': "### ..# ..# ..# ..#",
	'8': "### #.# ### #.# ###", '9': "### #.# ### ..# ###", leadingOne: ".# ## .# .# .#",

	'A': ".#. #.# ### #.# #.#", 'B': "##. #.# ##. #.# ##.", 'C': "### #.. #.. #.. ###", 'D': "##. #.# #.# #.# ##.",
	'E': "### #.. ##. #.. ###", 'F': "### #.. ##. #.. #..", 'G': "### #.. #.# #.# ###", 'H': "#.# #.# ### #.# #.#",
	'I': "### .#. .#. .#. ###", 'J': "..# ..# ..# #.# ###", 'K': "#.# #.# ##. #.# #.#", 'L': "#.. #.. #.. #.. ###",
	'M': "#...# ##.## #.#.# #...# #...#", 'N': "#..# ##.# #.## #..# #..#", 'O': ".#. #.# #.# #.# .#.",
	'P': "### #.# ### #.. #..", 'Q': "### #.# #.# ### ..#", 'R': "##. #.# ##. #.# #.#", 'S': ".## #.. .#. ..# ##.",
	'T': "### .#. .#. .#. .#.", 'U': "#.# #.# #.# #.# ###", 'V': "#.# #.# #.# #.# .#.",
	'W': "#...# #...# #.#.# ##.## #...#", 'X': "#.# #.# .#. #.# #.#", 'Y': "#.# #.# .#. .#. .#.",
	'Z': "### ..# .#. #.. ###",

	' ': ".. .. .. .. ..", ':': ". # . # .", '-': ".. .. ## .. ..", ',': ".. .. .. .# #.", '.': ". . . . #", '*': "... #.# .#. #.# ...",
	'+': "... .#. ### .#. ...", '%': "#.# ..# .#. #.. #.#",
	unknownFigure: "... ... ### ... ...", '°': "## ## .. .. ..",
})

func newFace(height int, pictures map[rune]string) *face {
	made := &face{height: height}
	for character, rows := range pictures {
		made.glyphs[character] = newGlyph(height, strings.Fields(rows))
	}
	return made
}

// newGlyph panics on a picture that is no rectangle: the pictures are part of the source, so that is a mistake
// in the program, caught by the first test that loads the package.
func newGlyph(height int, rows []string) glyph {
	made := glyph{width: len(rows[0])}
	if len(rows) != height {
		panic(fmt.Sprintf("the glyph %q has %d rows, want %d", rows, len(rows), height))
	}
	for y, row := range rows {
		if len(row) != made.width {
			panic(fmt.Sprintf("the glyph %q has rows of different widths", rows))
		}
		for x := range len(row) {
			if row[x] == '#' {
				made.rows[y] |= 1 << (made.width - 1 - x)
			}
		}
	}
	return made
}

// glyph is a character's picture, given the character before it, or 0 at the head of the line. A 1 at the
// head of a number is given no cell, only its bar, as calculators and digital clocks do.
func (t *face) glyph(character, before rune) *glyph {
	if character >= 'a' && character <= 'z' {
		character += 'A' - 'a'
	}
	if character == '1' && (before < '0' || before > ':') {
		character = leadingOne
	}
	if int(character) >= len(t.glyphs) || t.glyphs[character].width == 0 {
		character = unknownFigure
	}
	return &t.glyphs[character]
}

// width is how many columns a line takes, from its first LED to its last.
func (t *face) width(text string) int {
	total, before := 0, rune(0)
	for _, character := range text {
		total += t.glyph(character, before).width + 1
		before = character
	}
	return max(0, total-1)
}

// draw writes a line with its top left LED at (x, y).
func (t *face) draw(f *frame.Frame, x, y int, text string, c frame.Color) {
	before := rune(0)
	for _, character := range text {
		shape := t.glyph(character, before)
		for row := range t.height {
			for bits, column := shape.rows[row], x+shape.width-1; bits != 0; bits, column = bits>>1, column-1 {
				if bits&1 != 0 {
					f.Set(column, y+row, c)
				}
			}
		}
		x += shape.width + 1
		before = character
	}
}

// DrawText writes a line in the compact face with its top left LED at (x, y). What falls outside the frame is
// left out, so a line may start or end off the panel.
func DrawText(f *frame.Frame, x, y int, text string, c frame.Color) {
	compactFace.draw(f, x, y, text, c)
}

// TextWidth is how many columns a line takes in the compact face, from its first LED to its last. Between two
// characters there is one dark column, so text that follows another begins at its width and one more.
func TextWidth(text string) int { return compactFace.width(text) }

// phrase is a few characters put together by hand, so that a number can be written without allocating.
type phrase struct {
	characters [8]byte
	length     int
}

func (p *phrase) text() string { return string(p.characters[:p.length]) }

func (p *phrase) add(text string) {
	p.length += copy(p.characters[p.length:], text)
}

func (p *phrase) addNumber(number int) {
	p.length = len(strconv.AppendInt(p.characters[:p.length], int64(number), 10))
}

func (p *phrase) addTwoFigures(number int) {
	p.characters[p.length], p.characters[p.length+1] = byte('0'+number/10), byte('0'+number%10)
	p.length += 2
}

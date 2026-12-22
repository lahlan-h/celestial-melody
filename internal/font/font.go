// Package font is the display's lettering, drawn by hand for its pixels. Small has capitals five pixels tall
// and mostly three wide, so sixteen or so characters fit across the panel; Reading has them seven tall and
// mostly four wide, about twelve to a line, for words that are read from across a room.
package font

import (
	"fmt"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// Height is the rows a line of Small can touch: five down to the baseline and one for descenders.
	Height = 6
	// Gap is the blank columns after every glyph. Draw's advance and Width include the last one, so
	// the lit part of a text is Width(text) - Gap columns wide.
	Gap = 1

	maxGlyphWidth  = 5
	maxGlyphHeight = ReadingHeight
)

// Face is one size of lettering.
type Face struct {
	// ascii is indexed by character code. A width of zero marks a character without a glyph.
	ascii    [128]glyph
	others   map[rune]glyph
	fallback glyph
}

// Small is for labels, and Reading for anything longer.
var (
	Small   = newFace(Height, smallArt, smallFallbackArt)
	Reading = newFace(ReadingHeight, readingArt, readingFallbackArt)
)

// smallArt draws every glyph as its six rows from the top, '#' for a lit pixel. A glyph is as wide as its
// rows are long: narrow letters take less room and M and W get the five columns they need.
var smallArt = map[rune]string{
	' ':  ".. .. .. .. .. ..",
	'!':  "# # # . # .",
	'"':  "#.# #.# ... ... ... ...",
	'#':  ".#.#. ##### .#.#. ##### .#.#. .....",
	'$':  ".#. .## .#. ##. .#. ...",
	'%':  "#.# ..# .#. #.. #.# ...",
	'&':  ".#.. #.#. .#.# #.#. .#.# ....",
	'\'': "# # . . . .",
	'(':  ".# #. #. #. .# ..",
	')':  "#. .# .# .# #. ..",
	'*':  "... #.# .#. #.# ... ...",
	'+':  "... .#. ### .#. ... ...",
	',':  ".. .. .. .. .# #.",
	'-':  "... ... ### ... ... ...",
	'.':  ". . . . # .",
	'/':  "..# ..# .#. #.. #.. ...",

	'0': "### #.# #.# #.# ### ...",
	'1': ".#. ##. .#. .#. ### ...",
	'2': "### ..# ### #.. ### ...",
	'3': "### ..# ### ..# ### ...",
	'4': "#.# #.# ### ..# ..# ...",
	'5': "### #.. ### ..# ### ...",
	'6': "### #.. ### #.# ### ...",
	'7': "### ..# .#. .#. .#. ...",
	'8': "### #.# ### #.# ### ...",
	'9': "### #.# ### ..# ### ...",

	':': ". # . # . .",
	';': ".. .# .. .. .# #.",
	'<': "..# .#. #.. .#. ..# ...",
	'=': "... ### ... ### ... ...",
	'>': "#.. .#. ..# .#. #.. ...",
	'?': "##. ..# .#. ... .#. ...",
	'@': ".##. #..# #.## #... .##. ....",

	'A': ".#. #.# ### #.# #.# ...",
	'B': "##. #.# ##. #.# ##. ...",
	'C': ".## #.. #.. #.. .## ...",
	'D': "##. #.# #.# #.# ##. ...",
	'E': "### #.. ##. #.. ### ...",
	'F': "### #.. ##. #.. #.. ...",
	'G': ".## #.. #.# #.# .## ...",
	'H': "#.# #.# ### #.# #.# ...",
	'I': "### .#. .#. .#. ### ...",
	'J': "..# ..# ..# #.# .#. ...",
	'K': "#.# #.# ##. #.# #.# ...",
	'L': "#.. #.. #.. #.. ### ...",
	'M': "#...# ##.## #.#.# #...# #...# .....",
	'N': "#..# ##.# #.## #..# #..# ....",
	'O': ".#. #.# #.# #.# .#. ...",
	'P': "##. #.# ##. #.. #.. ...",
	'Q': ".#. #.# #.# #.# .#. ..#",
	'R': "##. #.# ##. #.# #.# ...",
	'S': ".## #.. .#. ..# ##. ...",
	'T': "### .#. .#. .#. .#. ...",
	'U': "#.# #.# #.# #.# ### ...",
	'V': "#.# #.# #.# #.# .#. ...",
	'W': "#...# #...# #.#.# #.#.# .#.#. .....",
	'X': "#.# #.# .#. #.# #.# ...",
	'Y': "#.# #.# .#. .#. .#. ...",
	'Z': "### ..# .#. #.. ### ...",

	'[':  "## #. #. #. ## ..",
	'\\': "#.. #.. .#. ..# ..# ...",
	']':  "## .# .# .# ## ..",
	'^':  ".#. #.# ... ... ... ...",
	'_':  "... ... ... ... ... ###",
	'`':  "#. .# .. .. .. ..",

	// Lower case sits on the same baseline, four rows tall, with ascenders to the top row
	'a': "... ##. .## #.# .## ...",
	'b': "#.. ##. #.# #.# ##. ...",
	'c': "... .## #.. #.. .## ...",
	'd': "..# .## #.# #.# .## ...",
	'e': "... .#. #.# ##. .## ...",
	'f': "..# .#. ### .#. .#. ...",
	'g': "... .## #.# .## ..# ##.",
	'h': "#.. ##. #.# #.# #.# ...",
	'i': "# . # # # .",
	'j': ".# .. .# .# .# #.",
	'k': "#.. #.. #.# ##. #.# ...",
	'l': "#. #. #. #. .# ..",
	'm': "..... ##.#. #.#.# #.#.# #.#.# .....",
	'n': "... ##. #.# #.# #.# ...",
	'o': "... .#. #.# #.# .#. ...",
	'p': "... ##. #.# #.# ##. #..",
	'q': "... .## #.# #.# .## ..#",
	'r': "... #.# ##. #.. #.. ...",
	's': "... .## #.. ..# ##. ...",
	't': ".#. ### .#. .#. .## ...",
	'u': "... #.# #.# #.# .## ...",
	'v': "... #.# #.# #.# .#. ...",
	'w': "..... #...# #.#.# #.#.# .#.#. .....",
	'x': "... #.# .#. .#. #.# ...",
	'y': "... #.# #.# .## ..# ##.",
	'z': "... ### .#. #.. ### ...",

	'{': ".## .#. #.. .#. .## ...",
	'|': "# # # # # #",
	'}': "##. .#. ..# .#. ##. ...",
	'~': ".... .#.# #.#. .... .... ....",

	'°': ".#. #.# .#. ... ... ...",
}

// smallFallbackArt is drawn for every rune the font has no glyph for: a solid block, which no real glyph
// looks like, so a missing character is seen rather than silently dropped.
const smallFallbackArt = "### ### ### ### ### ..."

// glyph is one character's pixels: bit 0 of a row is its leftmost column.
type glyph struct {
	width uint8
	rows  [maxGlyphHeight]uint8
}

// Draw writes text in Small with the top left of its first glyph at (x, y) and returns how far the pen
// moved, which is Width(text). Pixels outside the frame are skipped, so text may start or end off-screen.
func Draw(f *frame.Frame, x, y int, text string, c frame.Color) (advance int) {
	return Small.Draw(f, x, y, text, c)
}

// Width returns how many columns text takes in Small, counting the Gap after its last glyph.
func Width(text string) int {
	return Small.Width(text)
}

// Draw writes text as the function Draw does, in this face.
func (face *Face) Draw(f *frame.Frame, x, y int, text string, c frame.Color) (advance int) {
	for _, character := range text {
		shape := face.lookUp(character)
		left := x + advance
		advance += int(shape.width) + Gap

		// A long scrolling line is mostly off-screen, so only the glyphs that show are drawn
		if left >= frame.Width || left+int(shape.width) <= 0 {
			continue
		}
		for row, bits := range shape.rows {
			for column := 0; bits != 0; column, bits = column+1, bits>>1 {
				if bits&1 != 0 {
					f.Set(left+column, y+row, c)
				}
			}
		}
	}
	return advance
}

// Width returns how many columns text takes in this face, counting the Gap after its last glyph.
func (face *Face) Width(text string) int {
	width := 0
	for _, character := range text {
		width += int(face.lookUp(character).width) + Gap
	}
	return width
}

// Has reports whether the face can draw a character as itself.
func (face *Face) Has(character rune) bool {
	return face.lookUp(character) != face.fallback
}

func (face *Face) lookUp(character rune) glyph {
	if character >= 0 && int(character) < len(face.ascii) {
		if shape := face.ascii[character]; shape.width != 0 {
			return shape
		}
		return face.fallback
	}
	if shape, known := face.others[character]; known {
		return shape
	}
	return face.fallback
}

func newFace(height int, art map[rune]string, fallbackArt string) *Face {
	face := &Face{others: map[rune]glyph{}, fallback: mustParse('\uFFFD', fallbackArt, height)}
	for character, rows := range art {
		shape := mustParse(character, rows, height)
		if int(character) < len(face.ascii) {
			face.ascii[character] = shape
		} else {
			face.others[character] = shape
		}
	}
	return face
}

// mustParse panics on malformed art: the art is part of this package's source, so that is a mistake in the
// program, caught by the first test that loads the package.
func mustParse(character rune, art string, height int) glyph {
	rows := strings.Fields(art)
	if len(rows) != height {
		panic(fmt.Sprintf("font: glyph %q has %d rows, want %d", character, len(rows), height))
	}

	width := len(rows[0])
	if width < 1 || width > maxGlyphWidth {
		panic(fmt.Sprintf("font: glyph %q is %d columns wide, want 1 to %d", character, width, maxGlyphWidth))
	}

	parsed := glyph{width: uint8(width)}
	for row, pixels := range rows {
		if len(pixels) != width {
			panic(fmt.Sprintf("font: row %d of glyph %q is %d columns wide, want %d",
				row, character, len(pixels), width))
		}
		for column, pixel := range pixels {
			switch pixel {
			case '#':
				parsed.rows[row] |= 1 << column
			case '.':
			default:
				panic(fmt.Sprintf("font: glyph %q holds %q, want '#' or '.'", character, pixel))
			}
		}
	}
	return parsed
}

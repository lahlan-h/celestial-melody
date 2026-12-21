// Package font is the display's one pixel font: capitals five pixels tall and mostly three wide, with
// a sixth row for descenders, so sixteen or so characters fit across the 64-pixel panel.
package font

import (
	"fmt"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// Height is the rows a line of text can touch: five down to the baseline and one for descenders.
	Height = 6
	// Gap is the blank columns after every glyph. Draw's advance and Width include the last one, so
	// the lit part of a text is Width(text) - Gap columns wide.
	Gap = 1

	maxGlyphWidth = 5
)

// art draws every glyph as its six rows from the top, '#' for a lit pixel. A glyph is as wide as its
// rows are long: narrow letters take less room and M and W get the five columns they need.
var art = map[rune]string{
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
}

// fallbackArt is drawn for every rune the font has no glyph for: a solid block, which no real glyph
// looks like, so a missing character is seen rather than silently dropped.
const fallbackArt = "### ### ### ### ### ..."

// glyph is one character's pixels: bit 0 of a row is its leftmost column.
type glyph struct {
	width uint8
	rows  [Height]uint8
}

var (
	// glyphs is indexed by ASCII code. A width of zero marks a rune without a glyph.
	glyphs   = parseAll(art)
	fallback = mustParse('\uFFFD', fallbackArt)
)

// Draw writes text with the top left of its first glyph at (x, y) and returns how far the pen moved,
// which is Width(text). Pixels outside the frame are skipped, so text may start or end off-screen.
func Draw(f *frame.Frame, x, y int, text string, c frame.Color) (advance int) {
	for _, character := range text {
		shape := lookUp(character)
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

// Width returns how many columns text takes, counting the Gap after its last glyph.
func Width(text string) int {
	width := 0
	for _, character := range text {
		width += int(lookUp(character).width) + Gap
	}
	return width
}

func lookUp(character rune) *glyph {
	if character >= 0 && int(character) < len(glyphs) && glyphs[character].width != 0 {
		return &glyphs[character]
	}
	return &fallback
}

func parseAll(art map[rune]string) [128]glyph {
	var parsed [128]glyph
	for character, rows := range art {
		parsed[character] = mustParse(character, rows)
	}
	return parsed
}

// mustParse panics on malformed art: the art is part of this source file, so that is a mistake in the
// program, caught by the first test that loads the package.
func mustParse(character rune, art string) glyph {
	rows := strings.Fields(art)
	if len(rows) != Height {
		panic(fmt.Sprintf("font: glyph %q has %d rows, want %d", character, len(rows), Height))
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

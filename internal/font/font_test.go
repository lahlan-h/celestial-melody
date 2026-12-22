package font

import (
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

var lit = frame.Color{R: 255, G: 255, B: 255}

// grid renders the top left of a frame as text, one line per row, '#' for a lit pixel.
func grid(f *frame.Frame, width, height int) string {
	var rows strings.Builder
	for y := range height {
		for x := range width {
			if f.At(x, y) == (frame.Color{}) {
				rows.WriteByte('.')
			} else {
				rows.WriteByte('#')
			}
		}
		rows.WriteByte('\n')
	}
	return rows.String()
}

func TestDrawnTextLooksLikeThis(t *testing.T) {
	const text = "Joy 12:5!"
	want := strings.TrimPrefix(`
..#.............#..###...###.#.
..#..#..#.#....##....#.#.#...#.
..#.#.#.#.#.....#..###...###.#.
#.#.#.#..##.....#..#...#...#...
.#...#....#....###.###...###.#.
........##.....................
`, "\n")

	var picture frame.Frame
	advance := Draw(&picture, 0, 0, text, lit)

	if got := grid(&picture, advance, Height); got != want {
		t.Fatalf("%q drew\n%s\nwant\n%s", text, got, want)
	}
}

func TestWidthIsWhatDrawAdvances(t *testing.T) {
	texts := []string{
		"", " ", "i", "M", "celestial", "The quick brown fox", "12:45", "!\"#$%&'()*+,-./", "21°C",
		"tab\there",
	}

	for _, text := range texts {
		var picture frame.Frame
		if advance, width := Draw(&picture, 3, 4, text, lit), Width(text); advance != width {
			t.Errorf("Draw(%q) advanced %d, Width says %d", text, advance, width)
		}
	}
}

func TestEveryPrintableASCIICharacterHasItsOwnGlyph(t *testing.T) {
	seen := map[glyph]rune{Small.fallback: '\uFFFD'}

	for character := rune(' '); character <= '~'; character++ {
		shape := Small.ascii[character]
		if shape.width == 0 {
			t.Errorf("%q has no glyph", character)
			continue
		}
		if other, taken := seen[shape]; taken {
			t.Errorf("%q and %q are drawn the same", character, other)
		}
		seen[shape] = character
	}
}

func TestOnlyTheSpaceIsBlank(t *testing.T) {
	for character := rune(' '); character <= '~'; character++ {
		var picture frame.Frame
		Draw(&picture, 0, 0, string(character), lit)

		if blank := picture.IsBlack(); blank != (character == ' ') {
			t.Errorf("%q drawn blank = %v", character, blank)
		}
	}
}

func TestACharacterWithoutAGlyphIsDrawnAsASolidBlock(t *testing.T) {
	want := strings.TrimPrefix(`
###.
###.
###.
###.
###.
....
`, "\n")

	for _, character := range []rune{'é', '\n', '\x7f', '\x00', '★', '\U0001F600'} {
		var picture frame.Frame
		advance := Draw(&picture, 0, 0, string(character), lit)

		if got := grid(&picture, advance, Height); got != want {
			t.Errorf("%q drew\n%s\nwant\n%s", character, got, want)
		}
	}
}

func TestReadingDrawsWhatASentenceCanHoldEachInItsOwnShape(t *testing.T) {
	const alphabet = " !?&%+/-.,:;()0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz'\"–—…°" +
		"àáâãäçèéêëìíîïñòóôõöùúûü"

	seen := map[glyph]rune{}
	for _, character := range alphabet {
		if !Reading.Has(character) {
			t.Errorf("%q has no glyph", character)
		}
		shape := Reading.lookUp(character)
		if other, taken := seen[shape]; taken {
			t.Errorf("%q and %q are drawn the same", character, other)
		}
		seen[shape] = character
	}
	for _, curled := range "‘’“”" {
		if !Reading.Has(curled) {
			t.Errorf("%q has no glyph", curled)
		}
	}
	if Reading.Has('★') {
		t.Error("Has claims a character that is drawn as a block")
	}
}

func TestReadingTextLooksLikeThis(t *testing.T) {
	const text = "Joy 12"
	want := strings.TrimPrefix(`
...#...............#...##.
...#..............##..#..#
...#..##..#..#.....#.....#
...#.#..#.#..#.....#....#.
...#.#..#.#..#.....#...#..
#..#.#..#.#..#.....#..#...
.##...##...###....###.####
.............#............
...........##.............
`, "\n")

	var picture frame.Frame
	advance := Reading.Draw(&picture, 0, 0, text, lit)

	if width := Reading.Width(text); advance != width {
		t.Fatalf("Draw advanced %d, Width says %d", advance, width)
	}
	if got := grid(&picture, advance-Gap, ReadingHeight); got != want {
		t.Fatalf("%q drew\n%s\nwant\n%s", text, got, want)
	}
}

func TestTextHangingOffTheFrameIsClippedAndStillAdvances(t *testing.T) {
	const text = "MMMMMMMMMMMMMMMMMMMM"

	var picture frame.Frame
	advance := Draw(&picture, -7, frame.Height-3, text, lit)

	if advance != Width(text) {
		t.Fatalf("advance = %d, want %d", advance, Width(text))
	}
	if advance <= frame.Width {
		t.Fatalf("the text is only %d columns wide, so it does not test clipping", advance)
	}
	// "M" is five columns and a gap. Seven columns left of the frame, the second M's last four columns
	// show first, then its gap and the third M's first column; three rows down, only M's top three
	// rows show
	bottomLeft := grid(&picture, 6, frame.Height)[(frame.Height-3)*len("......\n"):]
	if want := "...#.#\n#.##.#\n.#.#.#\n"; bottomLeft != want {
		t.Fatalf("the visible corner is\n%s\nwant\n%s", bottomLeft, want)
	}
}

func TestTextWhollyOffTheFrameDrawsNothing(t *testing.T) {
	positions := []struct{ x, y int }{
		{frame.Width, 0}, {-Width("celestial"), 0}, {0, frame.Height}, {0, -Height}, {-10000, -10000},
	}

	for _, position := range positions {
		var picture frame.Frame
		Draw(&picture, position.x, position.y, "celestial", lit)

		if !picture.IsBlack() {
			t.Errorf("drawing at (%d,%d) lit a pixel", position.x, position.y)
		}
	}
}

func TestDrawUsesTheGivenColourAndLeavesOtherPixelsAlone(t *testing.T) {
	background := frame.Color{R: 1, G: 2, B: 3}
	ink := frame.Color{R: 200, G: 100, B: 50}

	var picture frame.Frame
	picture.Fill(background)
	Draw(&picture, 10, 10, "T", ink)

	if got := picture.At(10, 10); got != ink {
		t.Fatalf("the top of the T is %v, want %v", got, ink)
	}
	if got := picture.At(10, 11); got != background {
		t.Fatalf("the pixel under the T's bar is %v, want the background %v", got, background)
	}
}

func TestDrawAndWidthDoNotAllocate(t *testing.T) {
	var picture frame.Frame
	const text = "Scrolling text, 0123456789, with a ★ it cannot draw"

	allocations := testing.AllocsPerRun(50, func() {
		Draw(&picture, -20, 30, text, lit)
		_ = Width(text)
		Reading.Draw(&picture, -20, 30, "Brontë, and a ★ it cannot draw", lit)
	})

	if allocations != 0 {
		t.Fatalf("drawing allocated %v times a run, want 0", allocations)
	}
}

func TestMalformedArtIsRefused(t *testing.T) {
	cases := []struct{ name, art string }{
		{"too few rows", "### ### ### ### ###"},
		{"too many rows", "# # # # # # #"},
		{"ragged rows", "### ## ### ### ### ###"},
		{"too wide", "###### ###### ###### ###### ###### ######"},
		{"a stray character", "### #x# ### ### ### ###"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("art %q was accepted", test.art)
				}
			}()
			mustParse('A', test.art, Height)
		})
	}
}

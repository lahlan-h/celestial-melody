package scene

import (
	"math"
	"math/bits"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

const compactLines = "ABCDEFGHIJKLM NOPQRSTUVWXYZ 0123456789 :-+,.*=°% 11:10"

var lettersColor = frame.Color{R: 200, G: 120, B: 40}

// charactersOf lists what a face can draw, the narrow 1 included.
func charactersOf(t *face) []rune {
	var all []rune
	for character := range t.glyphs {
		if t.glyphs[character].width > 0 {
			all = append(all, rune(character))
		}
	}
	return all
}

func TestEveryCharacterDrawsItsGoldenPicture(t *testing.T) {
	var compact, large frame.Frame
	for index, line := range strings.Fields(compactLines) {
		DrawText(&compact, 1, 1+index*12, line, lettersColor)
	}
	frametest.Golden(t, "lettering-compact", &compact)

	for index, line := range []string{"02345", "6789", "-1:1°", "=:=", "11:10"} {
		largeFace.draw(&large, 1, 1+index*12, line, lettersColor)
	}
	frametest.Golden(t, "lettering-large", &large)

	for _, character := range charactersOf(compactFace) {
		if character != leadingOne && !strings.ContainsRune(compactLines, character) {
			t.Errorf("the golden picture lacks %q", character)
		}
	}
}

func TestEveryLitLEDOfALetterIsAtOneLevel(t *testing.T) {
	for name, face := range map[string]*face{"compact": compactFace, "large": largeFace} {
		for _, character := range charactersOf(face) {
			var picture frame.Frame
			face.draw(&picture, 20, 20, string(character), lettersColor)

			lit := 0
			for y := range frame.Height {
				for x := range frame.Width {
					switch picture.At(x, y) {
					case frame.Color{}:
					case lettersColor:
						lit++
					default:
						t.Fatalf("%q of the %s face has an LED at %v", character, name, picture.At(x, y))
					}
				}
			}
			if (lit == 0) != (character == ' ') {
				t.Errorf("%q of the %s face lights %d LEDs", character, name, lit)
			}
		}
	}
}

func TestNoTwoCharactersAreAlike(t *testing.T) {
	for name, face := range map[string]*face{"compact": compactFace, "large": largeFace} {
		seen := map[glyph]rune{}
		for _, character := range charactersOf(face) {
			if other, taken := seen[face.glyphs[character]]; taken {
				t.Errorf("%q and %q of the %s face are the same", other, character, name)
			}
			seen[face.glyphs[character]] = character
		}
	}
}

func TestLettersThatASegmentDisplayConfusesAreFurtherApart(t *testing.T) {
	for _, pair := range []string{"S5", "O0", "D0", "Z2", "B8", "I1"} {
		if apart := ledsApart(rune(pair[0]), rune(pair[1])); apart < 2 {
			t.Errorf("%q and %q are %d LEDs apart", pair[0], pair[1], apart)
		}
	}
}

// ledsApart is in how many LEDs two characters of the compact face differ, laid over each other as they fit best.
func ledsApart(one, other rune) int {
	wide, narrow := compactFace.glyphs[one], compactFace.glyphs[other]
	if wide.width < narrow.width {
		wide, narrow = narrow, wide
	}
	fewest := math.MaxInt
	for shift := range wide.width - narrow.width + 1 {
		apart := 0
		for row := range wide.rows {
			apart += bits.OnesCount8(wide.rows[row] ^ narrow.rows[row]<<shift)
		}
		fewest = min(fewest, apart)
	}
	return fewest
}

func TestSmallLettersAreWrittenAsCapitalsAndUnknownOnesAsABar(t *testing.T) {
	for given, same := range map[string]string{"North, 1pm": "NORTH, 1PM", "é": "=", "漢": "=", "a\x02": "A=", "\xff": "="} {
		var one, other frame.Frame
		DrawText(&one, 2, 2, given, lettersColor)
		DrawText(&other, 2, 2, same, lettersColor)
		if !one.Equal(&other) || TextWidth(given) != TextWidth(same) {
			t.Errorf("%q is not drawn as %q", given, same)
		}
	}
}

func TestAOneIsNarrowOnlyAtTheHeadOfANumber(t *testing.T) {
	for text, want := range map[string]int{
		"": 0, "1": 2, "2": 3, "11": 6, "21": 7, "1:11": 2 + 1 + 1 + 1 + 3 + 1 + 3, "-1": 5, "A 1": 9,
	} {
		if got := TextWidth(text); got != want {
			t.Errorf("%q is %d columns wide, want %d", text, got, want)
		}
	}
}

func TestTheWidthOfALineIsWhereItsLightEnds(t *testing.T) {
	for _, text := range []string{"1", "10:42", "-28°", "9 MAR 2024", "NORTH, 12AM", "POURING"} {
		var picture frame.Frame
		DrawText(&picture, 0, 0, text, lettersColor)
		last := 0
		for y := range frame.Height {
			for x := range frame.Width {
				if picture.At(x, y) != (frame.Color{}) {
					last = max(last, x)
				}
			}
		}
		if last+1 != TextWidth(text) {
			t.Errorf("%q ends in column %d and says it is %d wide", text, last, TextWidth(text))
		}
	}
}

// signOrder is every sign there is: by day in the order of the conditions, then the two that differ by night.
func signOrder() []*stamp {
	var all []*stamp
	for _, condition := range sky.All() {
		all = append(all, signOf(condition, true))
	}
	return append(all, signOf(sky.Clear, false), signOf(sky.PartlyCloudy, false))
}

func TestTheSignsAreTheirGoldenPicture(t *testing.T) {
	var picture frame.Frame
	for index, sign := range signOrder() {
		sign.draw(&picture, 2+index%4*16, 2+index/4*16)
	}
	frametest.Golden(t, "signs", &picture)
}

func TestEverySignIsItsOwnAndFillsItsSquare(t *testing.T) {
	seen := map[frame.Frame]int{}
	for index, sign := range signOrder() {
		if sign.width != SignSize || sign.height != SignSize {
			t.Errorf("sign %d is %d by %d", index, sign.width, sign.height)
		}
		var picture frame.Frame
		sign.draw(&picture, 0, 0)
		if other, taken := seen[picture]; taken {
			t.Errorf("sign %d is the same as sign %d", index, other)
		}
		seen[picture] = index
	}
	for _, condition := range sky.All() {
		showsTheSky := condition == sky.Clear || condition == sky.PartlyCloudy
		if differs := signOf(condition, true) != signOf(condition, false); differs != showsTheSky {
			t.Errorf("%v differs by night: %v, want %v", condition, differs, showsTheSky)
		}
	}
}

// TestLetteringContactSheet draws nothing unless it is asked to, as TestContactSheets.
func TestLetteringContactSheet(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	page := frametest.Sheet{Columns: 4, DotPitch: 8}
	for _, line := range []string{"9 Mar 2024", "North, 11am", "3 years", "31 Dec 1999"} {
		var picture frame.Frame
		written := writeTime(22, 48, false)
		written.drawLarge(&picture, (frame.Width-written.largeWidth()+1)/2, 50, timeColor)
		DrawText(&picture, (frame.Width-TextWidth(line)+1)/2, 30, line, widgetColor)
		page.Add(&picture)
	}
	for _, moment := range widgetMoments {
		page.Add(widgetsOf(moment))
	}
	page.Add(moonsOf(true))
	page.Add(moonsOf(false))
	page.Write(t, "lettering")
}

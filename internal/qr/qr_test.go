package qr

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// reference is one code made by the library that drew them in v0.2.3.
type reference struct {
	Text       string   `json:"text"`
	Mask       any      `json:"mask"`
	ChosenMask int      `json:"chosen_mask"`
	Rows       []string `json:"rows"`
}

func references(t *testing.T) []reference {
	t.Helper()
	content, err := os.ReadFile("testdata/v0.2.3.json")
	if err != nil {
		t.Fatal(err)
	}
	var codes []reference
	if err := json.Unmarshal(content, &codes); err != nil {
		t.Fatal(err)
	}
	if len(codes) != 63 {
		t.Fatalf("%d reference codes, want seven texts with eight masks and the library's own choice", len(codes))
	}
	return codes
}

func rows(code *modules) []string {
	var drawn []string
	for y := range size {
		var row strings.Builder
		for x := range size {
			if code.dark[y][x] {
				row.WriteByte('#')
			} else {
				row.WriteByte('.')
			}
		}
		drawn = append(drawn, row.String())
	}
	return drawn
}

func TestEveryCodeIsModuleForModuleTheOneV023Drew(t *testing.T) {
	for _, want := range references(t) {
		code := encodeMasked(want.Text, want.ChosenMask)
		if want.Mask == "auto" {
			code = encode(want.Text)
		}
		if got, wanted := strings.Join(rows(code), "\n"), strings.Join(want.Rows, "\n"); got != wanted {
			t.Errorf("%s with mask %v (the library chose %d) =\n%s\nwant\n%s",
				want.Text, want.Mask, want.ChosenMask, got, wanted)
		}
	}
}

// The picture in the file was read back by the two QR code readers of macOS, which know nothing of this package.
func TestTheCodeForJoiningTheHotspotIsTheOneThatWasReadBack(t *testing.T) {
	content, err := os.ReadFile("testdata/hotspot.txt")
	if err != nil {
		t.Fatal(err)
	}
	text, want, _ := strings.Cut(strings.TrimSpace(string(content)), "\n")
	if got := strings.Join(rows(encode(text)), "\n"); got != want {
		t.Errorf("%s =\n%s\nwant\n%s", text, got, want)
	}
}

func TestThePictureIsInvertedAndCentredAtTwoPixelsAModule(t *testing.T) {
	want := references(t)[0]
	picture, err := Frame(want.Text)
	if err != nil {
		t.Fatal(err)
	}

	for y := range frame.Height {
		for x := range frame.Width {
			column, row := (x-3)/2, (y-3)/2
			dark := x >= 3 && y >= 3 && column < 29 && row < 29 && want.Rows[row][column] == '#'
			expected := frame.Color{}
			if dark {
				expected = frame.Color{R: 0x80, G: 0x80, B: 0x80}
			}
			if got := picture.At(x, y); got != expected {
				t.Fatalf("pixel %d,%d = %v, want %v", x, y, got, expected)
			}
		}
	}
}

// The standard gives a code of version 3 at level L 53 bytes or 77 alphanumerics.
func TestTheLongestAddressFitsAndALongerTextIsRefused(t *testing.T) {
	for _, text := range []string{"", "http://255.255.255.255:65535", strings.Repeat("x", 53), strings.Repeat("X", 77)} {
		if _, err := Frame(text); err != nil {
			t.Errorf("%q was refused: %v", text, err)
		}
	}
	for _, text := range []string{strings.Repeat("x", 54), strings.Repeat("X", 78)} {
		if picture, err := Frame(text); err == nil || picture != nil {
			t.Errorf("%q is too long and was accepted", text)
		}
	}
}

func TestCapitalsAndFiguresAreStoredApartWhereThatTakesLessRoom(t *testing.T) {
	for text, want := range map[string][]stretch{
		"":                    nil,
		"http://10.42.0.1":    {{"http", false}, {"://10.42.0.1", true}},
		"lower UPPERCASE! at": {{"lower UPPERCASE! at", false}},
		"lower UPPERCASE!":    {{"lower UPPERCASE!", false}},
		"WIFI:T:WPA;S:me;P:ABGJLMNPSTWYZABG;;": {
			{"WIFI:T:WPA", true}, {";S:me;", false}, {"P:ABGJLMNPSTWYZABG", true}, {";;", false}},
	} {
		if got := stretches(text); !slices.Equal(got, want) {
			t.Errorf("%q is stored as %v, want %v", text, got, want)
		}
	}
}

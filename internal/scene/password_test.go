package scene

import (
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/frametest"
	"github.com/lahlan-h/celestial-melody/internal/qr"
	"github.com/lahlan-h/celestial-melody/internal/wifi"
)

const (
	hotspotName = wifi.DefaultHotspotName
	pageAddress = "10.42.0.1"
	// Every letter there is, and the widest password
	everyLetter    = "ABGJLMNPSTWYZABG"
	widestPassword = "WMWMWMWMWMWMWMWM"
)

func TestNoLetterOfThePasswordIsTakenForAnother(t *testing.T) {
	for index, letter := range wifi.PasswordLetters {
		for _, other := range wifi.PasswordLetters[index+1:] {
			if apart := ledsApart(letter, other); apart < 4 {
				t.Errorf("%q and %q are %d LEDs apart, want 4", letter, other, apart)
			}
		}
		// Whoever reads it does not know which letters it is made of
		for other := 'A'; other <= 'Z'; other++ {
			if apart := ledsApart(letter, other); other != letter && apart < 2 {
				t.Errorf("%q and %q, which is no letter of a password, are %d LEDs apart, want 2", letter, other, apart)
			}
		}
	}
}

// Not everybody has seen how this face draws a letter that is missing from the picture, but everybody has seen other
// small faces, and takes a letter for the one that is drawn like it there. The panel's own figures count too.
func TestNoLetterOfThePasswordIsDrawnAsAnotherCharacterElsewhere(t *testing.T) {
	const lit = 0b111
	type picture = [TextHeight]uint8
	usual := map[string]picture{
		"U with a round foot":     {0b101, 0b101, 0b101, 0b101, 0b010},
		"O with square corners":   {lit, 0b101, 0b101, 0b101, lit},
		"C with round corners":    {0b011, 0b100, 0b100, 0b100, 0b011},
		"I without its bars":      {0b010, 0b010, 0b010, 0b010, 0b010},
		"D with one round corner": {0b110, 0b101, 0b101, 0b101, 0b110},
		"S with square corners":   {lit, 0b100, lit, 0b001, lit},
		"Q as an O with a foot":   {0b010, 0b101, 0b101, 0b111, 0b011},
	}
	for figure := '0'; figure <= '9'; figure++ {
		usual[string(figure)] = picture(compactFace.glyphs[figure].rows[:TextHeight])
	}
	for _, letter := range wifi.PasswordLetters {
		drawn := compactFace.glyphs[letter]
		for name, rows := range usual {
			if drawn.width == 3 && picture(drawn.rows[:TextHeight]) == rows {
				t.Errorf("%q is drawn as %s", letter, name)
			}
		}
	}
}

func TestTheNameOfTheHotspotIsOnThePictureHoweverLongItIs(t *testing.T) {
	for name, want := range map[string][2]string{
		"celestial-melody-setup":  {"celestial-", "melody-setup"},
		"lamp":                    {"lamp", ""},
		"the lamp in the kitchen": {"the lamp in the", "kitchen"},
		"abcdefghijklmnopqrstuvw": {"abcdefghijklmno", "pqrstuvw"},
		"WWWWWWWWWWWWWWWWWWWWWWW": {"WWWWWWWWWW", "WWWWWWWWWW"},
		"Küche":                   {"Küche", ""},
	} {
		first, second := nameLines(name)
		if first != want[0] || second != want[1] {
			t.Errorf("%q is written as %q and %q, want %q", name, first, second, want)
		}
		if TextWidth(first) > widestLine || TextWidth(second) > widestLine {
			t.Errorf("%q does not fit", name)
		}
	}
	shown, other := HotspotPassword(hotspotName, everyLetter, pageAddress), HotspotPassword("lamp", everyLetter, pageAddress)
	if shown.Equal(other) {
		t.Error("the picture does not say which network the password is for")
	}
}

func TestThePasswordInLettersIsItsGoldenPicture(t *testing.T) {
	if len(everyLetter) != wifi.PasswordLength || !strings.HasPrefix(everyLetter, wifi.PasswordLetters) {
		t.Fatalf("%s is not a password with every letter of %s", everyLetter, wifi.PasswordLetters)
	}
	frametest.Golden(t, "password-every-letter", HotspotPassword(hotspotName, everyLetter, pageAddress))
	frametest.Golden(t, "password-widest", HotspotPassword(hotspotName, widestPassword, pageAddress))
}

func TestAMessageIsItsGoldenPicture(t *testing.T) {
	frametest.Golden(t, "message-joining", Message("JOINING\nYOUR WI-FI"))
	frametest.Golden(t, "message-not-joined", Message("COULD NOT JOIN\nYOUR WI-FI"))
}

func TestTheWidestPasswordKeepsClearOfThePanelsEdge(t *testing.T) {
	// The longest address there is, with the port of a preview
	picture := HotspotPassword(strings.Repeat("W", 23), widestPassword, pageAddress+":65535")
	for along := range frame.Width {
		for _, led := range [][2]int{{along, 0}, {along, frame.Height - 1}, {0, along}, {frame.Width - 1, along}} {
			if picture.At(led[0], led[1]) != (frame.Color{}) {
				t.Fatalf("the LED at %v is lit", led)
			}
		}
	}
}

// TestCodesContactSheet draws nothing unless it is asked to, as TestContactSheets. It is what the panel shows in turn
// during setup, and the widest password.
func TestCodesContactSheet(t *testing.T) {
	frametest.SkipUnlessLooking(t)
	page := frametest.Sheet{Columns: 2, DotPitch: 9}
	for _, text := range []string{"WIFI:T:WPA;S:" + hotspotName + ";P:" + everyLetter + ";;", "http://" + pageAddress} {
		picture, err := qr.Frame(text)
		if err != nil {
			t.Fatal(err)
		}
		page.Add(picture)
	}
	page.Add(HotspotPassword(hotspotName, everyLetter, pageAddress))
	page.Add(HotspotPassword(hotspotName, widestPassword, pageAddress))
	page.Write(t, "last-codes")
}

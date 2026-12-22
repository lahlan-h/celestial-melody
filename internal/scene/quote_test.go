package scene

import (
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
)

func TestAQuoteIsLaidOutWholeAndInsideThePanel(t *testing.T) {
	cases := []struct {
		name  string
		quote Quote
	}{
		{"four words", Quote{"Less is more, always.", "Mies"}},
		{"middle", middleQuote},
		{"thirty words", longQuote},
		{"no author", Quote{Text: "Look up."}},
		{"a word wider than the panel", Quote{"Antidisestablishmentarianism, briefly.", "Anon"}},
		{"a long author", Quote{"Look up.", "A Committee of Several Very Patient Astronomers"}},
		{"broken text", Quote{"caf\xe9 au lait and a longer tail\xff", "\xff"}},
	}
	// Every length, so that every way of dividing lines into pages is met
	for words := 1; words <= 45; words++ {
		cases = append(cases, struct {
			name  string
			quote Quote
		}{"counted words", Quote{strings.TrimSpace(strings.Repeat("wandering ", words)), "Anon"}})
	}

	for _, test := range cases {
		s := &quote{}
		s.lay(test.quote)

		var shown strings.Builder
		authors := 0
		for index, page := range s.pages[:s.pageCount] {
			for _, line := range s.text.lines[page.firstLine:][:page.lineCount] {
				if inked := font.Reading.Width(line) - font.Gap; inked > frame.Width-2*quoteMargin {
					t.Errorf("%s: the line %q is %d wide", test.name, line, inked)
				}
				shown.WriteString(line)
			}
			if height := s.pageHeight(index); height > frame.Height-2*quoteMargin {
				t.Errorf("%s: page %d is %d rows high", test.name, index, height)
			}
			if page.hasAuthor {
				authors++
			}
		}
		if want := strings.ReplaceAll(test.quote.Text, " ", ""); strings.ReplaceAll(shown.String(), " ", "") != want {
			t.Errorf("%s: the pages hold %q, want %q", test.name, shown.String(), want)
		}
		if wanted := test.quote.Author != ""; (authors == 1) != wanted {
			t.Errorf("%s: the author is on %d pages", test.name, authors)
		}
	}
}

func TestAQuoteIsDoneOnceThereHasBeenTimeToReadIt(t *testing.T) {
	cases := []struct {
		moment                 fixture
		leastSeconds, mostSecs uint64
	}{
		{quoteShort, 4, 7},
		{quoteMiddle, 8, 12},
		{quoteLong, 17, 26},
	}
	for _, test := range cases {
		scene := &quote{}
		var picture frame.Frame
		const began = 1_000_000

		if scene.Done(test.moment.at(began)) {
			t.Errorf("%s is done before it was drawn", test.moment.name)
		}
		tick := uint64(began)
		for scene.Draw(&picture, test.moment.at(tick)); !scene.Done(test.moment.at(tick)); tick++ {
			scene.Draw(&picture, test.moment.at(tick))
		}

		seconds := (tick - began) / testTicksPerSecond
		if seconds < test.leastSeconds || seconds > test.mostSecs {
			t.Errorf("%s takes %d s, want %d to %d", test.moment.name, seconds, test.leastSeconds, test.mostSecs)
		}
		if picture.IsBlack() {
			t.Errorf("%s ends on a black panel", test.moment.name)
		}
	}
}

func TestQuotesSwitchedOffAreDoneAtOnce(t *testing.T) {
	for _, text := range []string{"", "  "} {
		moment := fixture{"off", Inputs{Quote: Quote{Text: text, Author: "Nobody"}}}
		scene := &quote{}
		var picture frame.Frame
		scene.Draw(&picture, moment.at(0))

		if !scene.Done(moment.at(0)) || !picture.IsBlack() {
			t.Errorf("a quote of %q is not over at once", text)
		}
	}
}

func TestAQuoteStaysTheSameWhenTheDayChangesWhileItIsRead(t *testing.T) {
	scene := &quote{}
	var before, after frame.Frame
	scene.Draw(&before, quoteShort.at(0))
	scene.Draw(&after, quoteMiddle.at(1))

	if !before.Equal(&after) {
		t.Fatal("the quote was exchanged for another one half way")
	}
}

func TestLayingOutAQuoteDoesNotAllocate(t *testing.T) {
	scene := &quote{}
	var picture frame.Frame
	inputs := quoteLong.at(0)

	allocations := testing.AllocsPerRun(10, func() {
		*scene = quote{}
		scene.Draw(&picture, inputs)
	})
	if allocations != 0 {
		t.Fatalf("a new quote allocated %v times, want 0", allocations)
	}
}

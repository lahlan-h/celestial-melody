package quotes

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const longestText = 140

func TestEveryQuoteFitsTheDisplay(t *testing.T) {
	if len(all) < 200 {
		t.Errorf("there are %d quotes, want at least 200", len(all))
	}
	for _, quote := range all {
		if quote.Text == "" || len(quote.Text) > longestText {
			t.Errorf("%q has %d characters", quote.Text, len(quote.Text))
		}
		if quote.Author == "" {
			t.Errorf("%q has no author", quote.Text)
		}
		for _, text := range []string{quote.Text, quote.Author} {
			if text != strings.Join(strings.Fields(text), " ") {
				t.Errorf("%q has stray spaces", text)
			}
			if strings.ContainsFunc(text, func(r rune) bool { return r < ' ' || r > '~' }) {
				t.Errorf("%q is not plain ASCII", text)
			}
		}
	}
}

func TestNoQuoteIsListedTwice(t *testing.T) {
	seen := map[string]bool{}
	for _, quote := range all {
		letters := strings.Map(func(r rune) rune {
			if r < 'a' || r > 'z' {
				return -1
			}
			return r
		}, strings.ToLower(quote.Text))
		if seen[letters] {
			t.Errorf("%q is there twice", quote.Text)
		}
		seen[letters] = true
	}
}

func TestEveryQuoteIsShownOnceBeforeAnyComesBack(t *testing.T) {
	// Starting before 1970 also covers a clock that has never been set
	for _, start := range []time.Time{
		time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC),
		time.Date(1969, 6, 1, 12, 0, 0, 0, time.UTC),
	} {
		seen := map[scene.Quote]bool{}
		for day := range len(all) {
			seen[Today(start.AddDate(0, 0, day))] = true
		}
		if len(seen) != len(all) {
			t.Errorf("from %v: %d different quotes in %d days", start, len(seen), len(all))
		}
		if Today(start) != Today(start.AddDate(0, 0, len(all))) {
			t.Errorf("from %v: the second round is in another order", start)
		}
	}
}

func TestNoAuthorComesUpTwoDaysRunning(t *testing.T) {
	for place := range order {
		today, tomorrow := all[order[place]], all[order[(place+1)%len(order)]]
		if today.Author == tomorrow.Author {
			t.Fatalf("%q follows %q: pick another value for shuffle", tomorrow.Text, today.Text)
		}
	}
}

func TestTheOrderLooksShuffled(t *testing.T) {
	if slices.IsSorted(order) {
		t.Error("the quotes come in the order they are listed")
	}
}

func TestTheQuoteLastsFromMidnightToMidnightWhereTheDisplayIs(t *testing.T) {
	melbourne, err := time.LoadLocation("Australia/Melbourne")
	if err != nil {
		t.Fatal(err)
	}
	// The first date ends a year, and the second is 23 hours long: the clocks go forward
	for _, date := range []time.Time{
		time.Date(2026, 12, 31, 0, 0, 0, 0, melbourne),
		time.Date(2026, 10, 4, 0, 0, 0, 0, melbourne),
	} {
		quote, next := Today(date), date.AddDate(0, 0, 1)
		if Today(next.Add(-time.Second)) != quote {
			t.Errorf("%v: the quote changed during the day", date)
		}
		if Today(next) == quote || Today(date.Add(-time.Second)) == quote {
			t.Errorf("%v: the quote did not change at midnight", date)
		}
	}
}

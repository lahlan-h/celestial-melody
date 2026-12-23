package occasion

import (
	"testing"
	"time"
)

func zoneNamed(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return zone
}

// zones are where a day begins at very different moments.
var zones = []*time.Location{time.UTC, zoneNamed("Australia/Melbourne"), zoneNamed("Asia/Kolkata"),
	zoneNamed("America/Los_Angeles"), zoneNamed("Pacific/Kiritimati")}

func noonOn(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, zones[1])
}

func bornOn(month time.Month, day int) Kept {
	return Kept{Christmas: true, Birthday: Day{month, day}, BirthdayDecorations: true}
}

func TestEachOccasionIsKeptOnItsDayAndNoOther(t *testing.T) {
	const jan, feb, mar, apr, nov, dec = time.January, time.February, time.March, time.April, time.November, time.December
	onlyChristmas := Kept{Christmas: true}
	onChristmasDay := bornOn(dec, 25)
	undecorated, withoutChristmas := onChristmasDay, onChristmasDay
	undecorated.BirthdayDecorations = false
	withoutChristmas.Christmas = false

	for _, test := range []struct {
		name  string
		kept  Kept
		year  int
		month time.Month
		day   int
		want  Occasion
	}{
		{"before the countdown", onlyChristmas, 2026, nov, 29, None},
		{"the countdown begins", onlyChristmas, 2026, nov, 30, None},
		{"christmas eve", onlyChristmas, 2026, dec, 24, None},
		{"christmas day", onlyChristmas, 2026, dec, 25, Christmas},
		{"boxing day", onlyChristmas, 2026, dec, 26, None},
		{"the 25th of another month", onlyChristmas, 2026, nov, 25, None},
		{"christmas switched off", Kept{}, 2026, dec, 25, None},
		{"no birthday set", Kept{BirthdayDecorations: true}, 2026, jan, 1, None},
		{"no birthday set, on christmas day", Kept{Christmas: true, BirthdayDecorations: true}, 2026, dec, 25, Christmas},

		{"the day before the birthday", bornOn(apr, 17), 2026, apr, 16, None},
		{"the birthday", bornOn(apr, 17), 2026, apr, 17, Birthday},
		{"the day after the birthday", bornOn(apr, 17), 2026, apr, 18, None},
		{"the same day of another month", bornOn(apr, 17), 2026, dec, 17, None},
		{"the birthday a year later", bornOn(apr, 17), 2027, apr, 17, Birthday},
		{"birthday decorations switched off", Kept{Birthday: Day{apr, 17}}, 2026, apr, 17, None},

		{"29 February, on the 28th of a leap year", bornOn(feb, 29), 2028, feb, 28, None},
		{"29 February, on the 29th", bornOn(feb, 29), 2028, feb, 29, Birthday},
		{"29 February, on 1 March of a leap year", bornOn(feb, 29), 2028, mar, 1, None},
		{"29 February, on the 27th of a common year", bornOn(feb, 29), 2027, feb, 27, None},
		{"29 February, on the 28th of a common year", bornOn(feb, 29), 2027, feb, 28, Birthday},
		{"29 February, on 1 March of a common year", bornOn(feb, 29), 2027, mar, 1, None},
		{"29 February, on the 28th of 2100, which has no 29th", bornOn(feb, 29), 2100, feb, 28, Birthday},
		{"28 February, on the 28th of a leap year", bornOn(feb, 28), 2028, feb, 28, Birthday},
		{"28 February, on the 29th", bornOn(feb, 28), 2028, feb, 29, None},

		{"a birthday on christmas day", onChristmasDay, 2026, dec, 25, Birthday},
		{"the day before both", onChristmasDay, 2026, dec, 24, None},
		{"the day after both", onChristmasDay, 2026, dec, 26, None},
		{"a birthday on christmas day without its decorations", undecorated, 2026, dec, 25, Christmas},
		{"a birthday on christmas day without christmas", withoutChristmas, 2026, dec, 25, Birthday},
		{"christmas day with a birthday on another", bornOn(apr, 17), 2026, dec, 25, Christmas},

		{"new year's eve, before a birthday", bornOn(jan, 1), 2026, dec, 31, None},
		{"a birthday on 1 January", bornOn(jan, 1), 2027, jan, 1, Birthday},
		{"a birthday on 31 December", bornOn(dec, 31), 2026, dec, 31, Birthday},
		{"new year's day, after a birthday", bornOn(dec, 31), 2027, jan, 1, None},
	} {
		if got := On(noonOn(test.year, test.month, test.day), test.kept); got != test.want {
			t.Errorf("%s: occasion %d, want %d", test.name, got, test.want)
		}
	}
}

func TestAnOccasionLastsFromMidnightToMidnightInItsZone(t *testing.T) {
	for _, zone := range zones {
		for _, test := range []struct {
			year int
			day  Day
			kept Kept
			want Occasion
		}{
			{2026, Day{time.December, 25}, Kept{Christmas: true}, Christmas},
			{2026, Day{time.April, 17}, bornOn(time.April, 17), Birthday},
			{2027, Day{time.January, 1}, bornOn(time.January, 1), Birthday},
			{2026, Day{time.December, 31}, bornOn(time.December, 31), Birthday},
			{2027, Day{time.February, 28}, bornOn(time.February, 29), Birthday},
			{2028, Day{time.February, 29}, bornOn(time.February, 29), Birthday},
		} {
			begins := time.Date(test.year, test.day.Month, test.day.Day, 0, 0, 0, 0, zone)
			ends := time.Date(test.year, test.day.Month, test.day.Day+1, 0, 0, 0, 0, zone)
			for _, moment := range []struct {
				at   time.Time
				want Occasion
			}{{begins.Add(-1), None}, {begins, test.want}, {ends.Add(-1), test.want}, {ends, None}} {
				if got := On(moment.at, test.kept); got != moment.want {
					t.Errorf("%s: occasion %d, want %d", moment.at, got, moment.want)
				}
			}
		}
	}
}

// In Santiago summer time begins at midnight, and the day at one o'clock.
func TestABirthdayBeginsWithItsDayWhereMidnightIsLeftOut(t *testing.T) {
	zone := zoneNamed("America/Santiago")
	kept := bornOn(time.September, 6)
	last := time.Date(2026, time.September, 5, 23, 59, 59, 999_999_999, zone)
	first := last.Add(1)
	if first.Hour() != 1 || first.Day() != 6 {
		t.Fatalf("the day begins at %s, want a midnight that is left out", first)
	}

	if got := On(last, kept); got != None {
		t.Errorf("%s: occasion %d, want none", last, got)
	}
	if got := On(first, kept); got != Birthday {
		t.Errorf("%s: occasion %d, want the birthday", first, got)
	}
}

func TestTheDayIsTheOneOfTheZoneTheDisplayIsIn(t *testing.T) {
	melbourne, losAngeles := zones[1], zones[3]
	moment := time.Date(2026, time.December, 25, 7, 0, 0, 0, melbourne)

	if got := On(moment, Kept{Christmas: true}); got != Christmas {
		t.Errorf("in Melbourne it is occasion %d, want Christmas", got)
	}
	if got := On(moment.In(losAngeles), Kept{Christmas: true}); got != None {
		t.Errorf("in Los Angeles it is occasion %d, want none on the 24th", got)
	}
	if _, isCounting := DaysUntilChristmas(moment); isCounting {
		t.Error("in Melbourne the days are still counted on the 25th")
	}
	if days, isCounting := DaysUntilChristmas(moment.In(losAngeles)); days != 1 || !isCounting {
		t.Errorf("in Los Angeles %d days are left (counting %t), want 1", days, isCounting)
	}
}

func TestTheDaysUntilChristmasAreCountedFrom30November(t *testing.T) {
	for _, zone := range zones {
		// From 29 November, 26 days before Christmas, to the day after it
		for daysBefore := 26; daysBefore >= -1; daysBefore-- {
			day := time.Date(2026, time.December, 25-daysBefore, 0, 0, 0, 0, zone)
			want := daysBefore
			wantCounting := want >= 1 && want <= 25
			if !wantCounting {
				want = 0
			}
			for _, moment := range []time.Time{day, day.Add(12 * time.Hour), day.AddDate(0, 0, 1).Add(-1)} {
				if days, isCounting := DaysUntilChristmas(moment); days != want || isCounting != wantCounting {
					t.Errorf("%s: %d days left (counting %t), want %d (%t)", moment, days, isCounting, want, wantCounting)
				}
			}
		}
	}
}

func TestNothingIsCountedInTheRestOfTheYear(t *testing.T) {
	for _, moment := range []time.Time{noonOn(2026, time.December, 31), noonOn(2027, time.January, 1),
		noonOn(2027, time.January, 24), noonOn(2027, time.June, 30), noonOn(2027, time.November, 24)} {
		if days, isCounting := DaysUntilChristmas(moment); isCounting || days != 0 {
			t.Errorf("%s: %d days left (counting %t), want nothing counted", moment, days, isCounting)
		}
	}
}

package special

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// theDays are made up, like every date here.
var theDays = Days{
	Birthday:    time.Date(1990, time.September, 14, 0, 0, 0, 0, time.UTC),
	Anniversary: time.Date(2024, time.March, 9, 0, 0, 0, 0, time.UTC),
	Valentines:  true, NewYear: true,
}

var adelaide = zoneNamed("Australia/Adelaide")

func moment(text string) time.Time {
	parsed, err := time.ParseInLocation(time.DateTime, text, adelaide)
	if err != nil {
		panic(err)
	}
	return parsed
}

// follow looks at the clock once a second, as the app does, and lists what is played and when. isLit says when
// the display can play something.
func follow(days Days, hasPlace bool, from, until string, isLit func(now time.Time) bool) []string {
	var agenda Agenda
	var played []string
	for now := moment(from); now.Before(moment(until)); now = now.Add(time.Second) {
		agenda = agenda.At(now, days, hasPlace)
		due, isDue := agenda.Next()
		if isDue && isLit(now) && !now.Before(due.From) && now.Before(due.Until) {
			played = append(played, string(due.Piece)+" "+now.Format(time.DateTime))
			agenda = agenda.Without(due.Piece)
		}
	}
	return played
}

func alwaysLit(time.Time) bool { return true }

func TestEachPiecePlaysAtItsTimes(t *testing.T) {
	leapling := Days{Birthday: time.Date(1996, time.February, 29, 0, 0, 0, 0, time.UTC),
		Anniversary: time.Date(2016, time.February, 29, 0, 0, 0, 0, time.UTC)}
	without := func(change func(days *Days)) Days {
		days := theDays
		change(&days)
		return days
	}

	for _, test := range []struct {
		name        string
		days        Days
		hasPlace    bool
		from, until string
		want        []string
	}{
		{"the birthday", theDays, true, "2026-09-13 12:00:00", "2026-09-15 12:00:00",
			[]string{"birthday 2026-09-14 08:00:00", "birthday 2026-09-14 20:00:00"}},
		{"the birthday needs no place", theDays, false, "2026-09-13 12:00:00", "2026-09-15 12:00:00",
			[]string{"birthday 2026-09-14 08:00:00", "birthday 2026-09-14 20:00:00"}},
		{"the day of birth itself", theDays, true, "1990-09-14 12:00:00", "1990-09-15 00:00:00",
			[]string{"birthday 1990-09-14 20:00:00"}},
		{"no birthday", without(func(days *Days) { days.Birthday = time.Time{} }), true,
			"2026-09-13 12:00:00", "2026-09-15 12:00:00", nil},

		{"the anniversary, from the first minute of the day", theDays, true,
			"2026-03-08 12:00:00", "2026-03-10 12:00:00",
			[]string{"anniversary 2026-03-09 00:00:00", "anniversary 2026-03-09 08:00:00", "anniversary 2026-03-09 20:00:00"}},
		{"the first anniversary", theDays, true, "2025-03-09 12:00:00", "2025-03-10 00:00:00",
			[]string{"anniversary 2025-03-09 20:00:00"}},
		{"not on that day itself", theDays, true, "2024-03-08 12:00:00", "2024-03-10 12:00:00", nil},
		{"no sky without a place", theDays, false, "2026-03-08 12:00:00", "2026-03-10 12:00:00", nil},
		{"no anniversary", without(func(days *Days) { days.Anniversary = time.Time{} }), true,
			"2026-03-08 12:00:00", "2026-03-10 12:00:00", nil},

		{"14 February", theDays, true, "2026-02-13 12:00:00", "2026-02-15 12:00:00",
			[]string{"valentines 2026-02-14 08:00:00", "valentines 2026-02-14 20:00:00"}},
		{"14 February without a place", theDays, false, "2026-02-13 12:00:00", "2026-02-15 12:00:00", nil},
		{"14 February switched off", without(func(days *Days) { days.Valentines = false }), true,
			"2026-02-13 12:00:00", "2026-02-15 12:00:00", nil},

		{"the end of the year, ten seconds before it", theDays, false, "2026-12-30 12:00:00", "2027-01-01 12:00:00",
			[]string{"new-year 2026-12-31 23:59:50"}},
		{"the end of the year switched off", without(func(days *Days) { days.NewYear = false }), true,
			"2026-12-30 12:00:00", "2027-01-01 12:00:00", nil},

		{"29 February in a leap year", leapling, true, "2028-02-28 00:00:00", "2028-03-02 00:00:00",
			[]string{"anniversary 2028-02-29 00:00:00", "anniversary 2028-02-29 08:00:00",
				"birthday 2028-02-29 08:00:01", "anniversary 2028-02-29 20:00:00", "birthday 2028-02-29 20:00:01"}},
		{"29 February in any other", leapling, true, "2027-02-27 00:00:00", "2027-03-02 00:00:00",
			[]string{"anniversary 2027-02-28 00:00:00", "anniversary 2027-02-28 08:00:00",
				"birthday 2027-02-28 08:00:01", "anniversary 2027-02-28 20:00:00", "birthday 2027-02-28 20:00:01"}},
		{"an ordinary day", theDays, true, "2026-06-01 00:00:00", "2026-06-02 00:00:00", nil},

		{"started a while after its time, it is past", theDays, true, "2026-09-14 08:01:00", "2026-09-14 12:00:00", nil},
		{"started within its minute, it still plays", theDays, true, "2026-09-14 08:00:40", "2026-09-14 12:00:00",
			[]string{"birthday 2026-09-14 08:00:40"}},
	} {
		if got := follow(test.days, test.hasPlace, test.from, test.until, alwaysLit); !slices.Equal(got, test.want) {
			t.Errorf("%s: played %v, want %v", test.name, got, test.want)
		}
	}
}

func TestWhatWasMissedInTheDarkPlaysOnceWhenTheDisplayIsLitAgainTheSameDay(t *testing.T) {
	litFrom := func(text string) func(time.Time) bool {
		return func(now time.Time) bool { return !now.Before(moment(text)) }
	}
	for _, test := range []struct {
		name, from, until string
		isLit             func(time.Time) bool
		want              []string
	}{
		{"one time missed", "2026-09-14 07:00:00", "2026-09-15 12:00:00", litFrom("2026-09-14 11:30:00"),
			[]string{"birthday 2026-09-14 11:30:00", "birthday 2026-09-14 20:00:00"}},
		{"both missed, played once", "2026-09-14 07:00:00", "2026-09-15 12:00:00", litFrom("2026-09-14 21:15:00"),
			[]string{"birthday 2026-09-14 21:15:00"}},
		{"midnight in a scheduled night", "2026-03-08 20:00:00", "2026-03-10 00:00:00", litFrom("2026-03-09 07:00:00"),
			[]string{"anniversary 2026-03-09 07:00:00", "anniversary 2026-03-09 08:00:00", "anniversary 2026-03-09 20:00:00"}},
		{"to the last second of the day", "2026-09-14 07:00:00", "2026-09-15 12:00:00", litFrom("2026-09-14 23:59:57"),
			[]string{"birthday 2026-09-14 23:59:57"}},
		{"not on the next day", "2026-09-14 07:00:00", "2026-09-15 12:00:00", litFrom("2026-09-15 00:00:00"), nil},
		{"the end of the year is simply missed", "2026-12-31 20:00:00", "2027-01-01 12:00:00",
			litFrom("2026-12-31 23:59:51"), nil},
	} {
		if got := follow(theDays, true, test.from, test.until, test.isLit); !slices.Equal(got, test.want) {
			t.Errorf("%s: played %v, want %v", test.name, got, test.want)
		}
	}
}

func TestADateSetInTheMiddleOfItsDayWaitsForItsNextTime(t *testing.T) {
	agenda := Agenda{}.At(moment("2026-09-14 15:00:00"), Days{}, true)
	agenda = agenda.At(moment("2026-09-14 15:00:01"), theDays, true)
	if due, isDue := agenda.Next(); isDue {
		t.Errorf("%s is due", due.Piece)
	}
}

func TestADateTakenAwayWhileItsPieceWaitsIsForgotten(t *testing.T) {
	agenda := Agenda{}.At(moment("2026-09-14 08:00:00"), theDays, true)
	if _, isDue := agenda.Next(); !isDue {
		t.Fatal("the birthday is not due")
	}
	if due, isDue := agenda.At(moment("2026-09-14 08:00:01"), Days{}, true).Next(); isDue {
		t.Errorf("%s is still due", due.Piece)
	}
}

func TestAPieceIsKnownBeforeItsTimeSoThatItCanBeginToTheFrame(t *testing.T) {
	due, isDue := Agenda{}.At(moment("2026-12-31 23:59:48"), theDays, true).Next()
	if !isDue || !due.From.Equal(moment("2026-12-31 23:59:50")) || !due.Until.Equal(moment("2026-12-31 23:59:51")) {
		t.Errorf("two seconds before it, the end of the year is due %t: %+v", isDue, due)
	}
}

func TestAPieceThatCannotBeMadeSaysWhatIsMissing(t *testing.T) {
	inTheNorth := Place{Latitude: 50, Longitude: 10, Zone: time.UTC}
	for _, test := range []struct {
		name  string
		piece Piece
		days  Days
		from  *Place
		want  string
	}{
		{"the birthday", Birthday, theDays, nil, ""},
		{"the anniversary", Anniversary, theDays, &inTheSouth, ""},
		{"14 February", Valentines, Days{}, &inTheSouth, ""},
		{"the end of the year", NewYear, Days{}, nil, ""},
		{"a birthday without a date", Birthday, Days{}, &inTheSouth, "date of the birthday"},
		{"an anniversary without a date", Anniversary, Days{}, &inTheSouth, "date of the anniversary"},
		{"an anniversary without a place", Anniversary, theDays, nil, "place for the weather"},
		{"14 February without a place", Valentines, theDays, nil, "place for the weather"},
		{"an anniversary in the north", Anniversary, theDays, &inTheNorth, "Southern Cross"},
		{"14 February in the north", Valentines, theDays, &inTheNorth, "heart"},
		{"an unknown piece", "easter", theDays, &inTheSouth, "easter"},
	} {
		made, err := New(test.piece, test.days, test.from)
		if test.want == "" {
			if made == nil || err != nil {
				t.Errorf("%s was not made: %v", test.name, err)
			}
			continue
		}
		if made != nil || err == nil || !strings.Contains(err.Error(), test.want) || !strings.HasSuffix(err.Error(), ".") {
			t.Errorf("%s: got %v, want a sentence about %q", test.name, err, test.want)
		}
	}
}

func TestWhereSummerTimeBeginsAtMidnightTheDayBeginsAtOne(t *testing.T) {
	santiago := zoneNamed("America/Santiago")
	days := Days{Anniversary: time.Date(2020, time.September, 6, 0, 0, 0, 0, time.UTC)}
	var agenda Agenda
	var played []string
	end := time.Date(2026, time.September, 7, 0, 0, 0, 0, santiago)
	for now := time.Date(2026, time.September, 5, 12, 0, 0, 0, santiago); now.Before(end); now = now.Add(time.Second) {
		agenda = agenda.At(now, days, true)
		if due, isDue := agenda.Next(); isDue && !now.Before(due.From) {
			played = append(played, now.Format(time.DateTime))
			agenda = agenda.Without(due.Piece)
		}
	}
	want := []string{"2026-09-06 01:00:00", "2026-09-06 08:00:00", "2026-09-06 20:00:00"}
	if !slices.Equal(played, want) {
		t.Errorf("played at %v, want %v", played, want)
	}

	made, err := NewAnniversary(days.Anniversary, Place{Latitude: -33, Longitude: -70, Zone: santiago})
	if err != nil {
		t.Fatal(err)
	}
	began := time.Date(2020, time.September, 6, 1, 0, 0, 0, santiago)
	if got := made.(*anniversary).midnight; !got.Equal(began) {
		t.Errorf("the sky is that of %s, want %s", got, began)
	}

	// A piece of the evening before may wait to the very end of its day
	eve := Days{Birthday: time.Date(1990, time.September, 5, 0, 0, 0, 0, time.UTC)}
	evening := Agenda{}.At(time.Date(2026, time.September, 5, 20, 0, 0, 0, santiago), eve, true)
	due, _ := evening.Next()
	if want := time.Date(2026, time.September, 6, 1, 0, 0, 0, santiago); !due.Until.Equal(want) {
		t.Errorf("on the evening before a piece waits until %s, want %s", due.Until, want)
	}
}

func TestTheEndOfTheYearComesBeforeAPieceThatStillWaits(t *testing.T) {
	days := Days{Birthday: time.Date(1990, time.December, 31, 0, 0, 0, 0, time.UTC), NewYear: true}
	agenda := Agenda{}.At(moment("2026-12-31 20:00:00"), days, false).At(moment("2026-12-31 23:59:48"), days, false)
	if due, _ := agenda.Next(); due.Piece != NewYear {
		t.Errorf("%q is next", due.Piece)
	}
}

func TestThePiecesLookTheSameAtAnyFrameRate(t *testing.T) {
	now := yearsAfter(anniversaryDate, 2, inTheSouth)
	for _, piece := range Pieces {
		start := func(ticksPerSecond int) *played {
			made, err := New(piece, theDays, &inTheSouth)
			showing := play(t, made, err, now)
			showing.inputs.TicksPerSecond = ticksPerSecond
			return showing
		}
		reference := start(stepsPerSecond)
		var usual []frame.Frame
		for !reference.piece.(scene.Finite).Done(&reference.inputs) {
			usual = append(usual, *reference.next())
		}
		for _, ticksPerSecond := range []int{22, 60} {
			showing := start(ticksPerSecond)
			for first := showing.inputs.Tick; ; {
				step := stepsSince(first, &showing.inputs)
				if step >= len(usual) {
					break
				}
				if picture := showing.next(); *picture != usual[step] {
					t.Errorf("%s: at %d frames a second step %d is another picture", piece, ticksPerSecond, step)
					break
				}
			}
		}
	}
}

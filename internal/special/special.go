// Package special holds the pieces that take the display over on special days, each a scene that comes to an
// end, and works out when each of them is to be played.
package special

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// Piece names one of the pieces, as the API does.
type Piece string

const (
	// Birthday winds the solar system back to the day of birth: NewBirthday.
	Birthday Piece = "birthday"
	// Anniversary is the sky of that night, turned once for each year since: NewAnniversary.
	Anniversary Piece = "anniversary"
	// Valentines finds a heart in the summer sky: NewValentines.
	Valentines Piece = "valentines"
	// NewYear counts the last seconds of the year with an hourglass: NewYearsEnd.
	NewYear Piece = "new-year"
)

// Pieces lists every piece.
var Pieces = []Piece{Birthday, Anniversary, Valentines, NewYear}

// Days is which days the owner keeps. A date that is not set is the zero time, and of the others only the
// year, month and day count.
type Days struct {
	Birthday, Anniversary time.Time
	Valentines, NewYear   bool
}

// New makes a piece, new for each showing. from is nil while nobody has said where the display is. An error is
// a sentence for the owner, who can do something about it.
func New(piece Piece, days Days, from *Place) (scene.Finite, error) {
	const noPlace = "Choose a place for the weather first: this piece shows the sky above it."
	switch piece {
	case Birthday:
		if days.Birthday.IsZero() {
			return nil, errors.New("Set the date of the birthday first.")
		}
		return NewBirthday(days.Birthday), nil
	case Anniversary:
		if days.Anniversary.IsZero() {
			return nil, errors.New("Set the date of the anniversary first.")
		}
		if from == nil {
			return nil, errors.New(noPlace)
		}
		return NewAnniversary(days.Anniversary, *from)
	case Valentines:
		if from == nil {
			return nil, errors.New(noPlace)
		}
		return NewValentines(*from)
	case NewYear:
		return NewYearsEnd(), nil
	default:
		return nil, fmt.Errorf("There is no piece called %q.", piece)
	}
}

// Due is a piece that is to be played: as soon as the display can from the moment From, but not from Until on.
type Due struct {
	Piece       Piece
	From, Until time.Time
}

// ahead is how long before its time a piece is due, so that it can be prepared and still begin to the frame.
const ahead = 2 * time.Second

// yearsEndLate is how late the end of the year may begin. Its midnight is late by as much, so any later it is
// missed.
const yearsEndLate = time.Second

// Agenda is the pieces that wait to be played at one moment. Nothing changes one: At and Without return
// another. The zero Agenda has not looked at the clock yet, and to it whatever came before this minute is past.
type Agenda struct {
	seen    time.Time
	waiting []Due
}

// At is the agenda at a later moment. A piece whose time has come joins those that wait, and waits until it is
// played or its day is over. hasPlace is whether it is known where the display is, without which there is no
// sky to draw.
func (a Agenda) At(now time.Time, days Days, hasPlace bool) Agenda {
	seen := a.seen
	if seen.IsZero() {
		seen = now.Truncate(time.Minute).Add(-1)
	}
	next := Agenda{seen: now.Add(ahead)}
	for _, due := range occasions(next.seen, days, hasPlace) {
		hasCome := due.From.After(seen) && !due.From.After(next.seen)
		// A piece that missed both its times is played once
		if (hasCome || a.waitsFor(due)) && now.Before(due.Until) && !next.has(due.Piece) {
			next.waiting = append(next.waiting, due)
		}
	}
	return next
}

// Next returns the piece to play first, if any waits.
func (a Agenda) Next() (due Due, isDue bool) {
	if len(a.waiting) == 0 {
		return Due{}, false
	}
	return a.waiting[0], true
}

// Without is the agenda after a piece has been played, or given up.
func (a Agenda) Without(piece Piece) Agenda {
	a.waiting = slices.DeleteFunc(slices.Clone(a.waiting), func(due Due) bool { return due.Piece == piece })
	return a
}

func (a Agenda) has(piece Piece) bool {
	return slices.ContainsFunc(a.waiting, func(due Due) bool { return due.Piece == piece })
}

func (a Agenda) waitsFor(due Due) bool {
	return slices.ContainsFunc(a.waiting, func(waiting Due) bool {
		return waiting.Piece == due.Piece && waiting.From.Equal(due.From)
	})
}

// occasions lists what is played on the day of a moment, in the zone of that moment.
func occasions(moment time.Time, days Days, hasPlace bool) []Due {
	year, month, day := moment.Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	tonight := startOfDay(year, month, day+1, moment.Location())

	var all []Due
	// First, because it is the one that cannot wait for the others
	if days.NewYear && month == time.December && day == 31 {
		from := tonight.Add(-YearsEndLead)
		all = append(all, Due{Piece: NewYear, From: from, Until: from.Add(yearsEndLate)})
	}
	add := func(piece Piece, hours ...int) {
		for _, hour := range hours {
			from := startOfDay(year, month, day, moment.Location())
			if hour > 0 {
				from = time.Date(year, month, day, hour, 0, 0, 0, moment.Location())
			}
			all = append(all, Due{Piece: piece, From: from, Until: tonight})
		}
	}
	if date := days.Anniversary; hasPlace && !date.IsZero() && year > date.Year() && inYear(date, year).Equal(today) {
		add(Anniversary, 0, 8, 20)
	}
	if date := days.Birthday; !date.IsZero() && year >= date.Year() && inYear(date, year).Equal(today) {
		add(Birthday, 8, 20)
	}
	if hasPlace && days.Valentines && month == time.February && day == 14 {
		add(Valentines, 8, 20)
	}
	return all
}

// startOfDay is the first moment of a day. Where summer time begins at midnight that is one o'clock, and
// time.Date answers the midnight that is left out with a moment of the evening before.
func startOfDay(year int, month time.Month, day int, zone *time.Location) time.Time {
	start := time.Date(year, month, day, 0, 0, 0, 0, zone)
	if start.Day() != time.Date(year, month, day, 12, 0, 0, 0, zone).Day() {
		_, start = start.ZoneBounds()
	}
	return start
}

// inYear is the day a date comes round to in a year, at midnight UTC so that days can be counted. A
// 29 February falls on the 28th in other years.
func inYear(date time.Time, year int) time.Time {
	_, month, day := date.Date()
	comesRound := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if comesRound.Month() != month {
		return comesRound.AddDate(0, 0, -1)
	}
	return comesRound
}

// stepsPerSecond is what the pieces are timed in, so that they look the same at any frame rate.
const stepsPerSecond = 30

// stepsSince is how far a piece has got since the tick it was first drawn at.
func stepsSince(firstTick uint64, in *scene.Inputs) int {
	return int((in.Tick - firstTick) * stepsPerSecond / uint64(in.TicksPerSecond))
}

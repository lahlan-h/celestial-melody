// Package occasion knows the days the display dresses up for: which of them a day is, how many days are left
// until Christmas, and what is drawn over every screen on such a day.
package occasion

import "time"

// Occasion is a day that the display dresses up for, from midnight to midnight by its own clock.
type Occasion uint8

const (
	None Occasion = iota
	// Christmas is 25 December: snow, and lights along the edges.
	Christmas
	// Birthday is the day the owner's birthday comes round to: confetti, and bunting along the edges.
	Birthday
)

// Day is a day of every year. The zero value is no day.
type Day struct {
	Month time.Month
	Day   int
}

// Kept is which occasions the owner keeps.
type Kept struct {
	Christmas bool
	// Birthday is dressed up for only when BirthdayDecorations is true.
	Birthday            Day
	BirthdayDecorations bool
}

// On returns the occasion of the calendar day that the moment falls on, in the zone of that moment. A birthday on
// 25 December is a birthday.
func On(moment time.Time, kept Kept) Occasion {
	year, month, day := moment.Date()
	if kept.BirthdayDecorations && kept.Birthday != (Day{}) && kept.Birthday.in(year) == (Day{month, day}) {
		return Birthday
	}
	if kept.Christmas && month == time.December && day == 25 {
		return Christmas
	}
	return None
}

// in is the day as it comes round in a year: a 29 February falls on the 28th in a year that has none.
func (d Day) in(year int) Day {
	isLeapYear := time.Date(year, time.February, 29, 0, 0, 0, 0, time.UTC).Day() == 29
	if d == (Day{time.February, 29}) && !isLeapYear {
		return Day{time.February, 28}
	}
	return d
}

// DaysUntilChristmas counts the days left until 25 December for as long as they are counted: 25 of them on
// 30 November, and one on 24 December. On every other day isCounting is false.
func DaysUntilChristmas(moment time.Time) (days int, isCounting bool) {
	_, month, day := moment.Date()
	switch {
	case month == time.November && day == 30:
		return 25, true
	case month == time.December && day <= 24:
		return 25 - day, true
	}
	return 0, false
}

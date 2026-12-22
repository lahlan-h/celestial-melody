// Package quotes holds the quotes of the day. They are part of the program, so there is one every day
// whether or not there is a network.
package quotes

import (
	"math/rand/v2"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// shuffle was picked so that no author comes up two days running. A change to the list needs a new one,
// which the tests ask for.
const shuffle = 9389

const secondsPerDay = 24 * 60 * 60

// order is the order the quotes are shown in, the same after every restart.
var order = rand.New(rand.NewPCG(shuffle, 0)).Perm(len(all))

// Today returns the quote for the calendar date of now, in now's own time zone. No quote comes back until
// every other has been shown.
func Today(now time.Time) scene.Quote {
	year, month, day := now.Date()
	// Counted in UTC, where every day has the same length
	days := time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / secondsPerDay
	count := int64(len(order))
	// A clock that has never been set can be before 1970, where the remainder is negative
	return all[order[(days%count+count)%count]]
}

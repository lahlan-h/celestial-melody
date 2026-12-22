package director

import (
	"math/rand/v2"
	"slices"
)

// sequence decides which photo follows which. It holds the photos as a line that is one pass through the
// playlist after another, made as they are needed, with the photo on display somewhere in it: so going
// back shows what was really shown before, shuffled or not.
type sequence struct {
	random *rand.Rand

	playlist []string
	members  map[string]bool
	shuffled bool

	line []string
	// at is the place in line of the photo on display. When that photo has left the playlist it is the
	// place before the photo that comes next, which can be -1.
	at int
	// current is the photo on display, empty when there is none or it has left the playlist.
	current string
}

func newSequence(random *rand.Rand) *sequence {
	return &sequence{random: random, at: -1}
}

// arrange takes a new playlist or order and carries on from the photo on display.
func (s *sequence) arrange(playlist []string, shuffled bool) {
	orderChanged := shuffled != s.shuffled
	s.playlist, s.shuffled = playlist, shuffled
	s.members = make(map[string]bool, len(playlist))
	for _, id := range playlist {
		s.members[id] = true
	}
	if !s.members[s.current] {
		s.current = ""
	}

	if !shuffled {
		s.arrangeInOrder()
		return
	}
	if orderChanged {
		s.line, s.at = nil, -1
		if s.current != "" {
			s.line, s.at = []string{s.current}, 0
		}
	}
	s.arrangeShuffled()
}

func (s *sequence) arrangeInOrder() {
	next := slices.IndexFunc(s.line[s.at+1:], func(id string) bool { return s.members[id] })
	switch {
	case s.current != "":
		s.at = slices.Index(s.playlist, s.current)
	case next >= 0:
		s.at = slices.Index(s.playlist, s.line[s.at+1+next]) - 1
	default:
		s.at = -1
	}
	s.line = slices.Clone(s.playlist)
}

// arrangeShuffled takes out the photos that have left, and deals the new ones in among those still
// to come. Shuffling afresh instead would, while an album is being filled, show some photos
// again and again and others never.
func (s *sequence) arrangeShuffled() {
	var kept []string
	at := -1
	for index, id := range s.line {
		if !s.members[id] {
			continue
		}
		kept = append(kept, id)
		if index <= s.at {
			at++
		}
	}
	s.line, s.at = kept, at

	dealt := make(map[string]bool, len(s.playlist))
	for _, id := range s.line {
		dealt[id] = true
	}
	for _, id := range s.playlist {
		if !dealt[id] {
			dealt[id] = true
			first := s.at + 1
			s.line = slices.Insert(s.line, first+s.random.IntN(len(s.line)-first+1), id)
		}
	}
}

// find looks for the photo that many steps away, 1 for the next and -1 for the one before, and goes on in
// the same direction past photos that are not usable. The photo on display is only found when there is no
// other. The place returned holds until the sequence is next changed.
func (s *sequence) find(steps int, usable func(id string) bool) (place int, found bool) {
	direction := 1
	if steps < 0 {
		direction = -1
		if s.current == "" {
			// at is not the photo on display but already the one before it
			steps++
		}
	}

	place = s.at + steps
	placeOfCurrent := 0
	tried := make(map[string]bool, len(s.members))
	for len(tried) < len(s.members) {
		moved := s.extendTo(place)
		place += moved
		placeOfCurrent += moved

		id := s.line[place]
		if id == s.current {
			placeOfCurrent, found = place, true
		} else if !tried[id] && usable(id) {
			return place, true
		}
		tried[id] = true
		place += direction
	}
	return placeOfCurrent, found
}

// extendTo adds passes until the line has that place, and returns how far places moved up because passes
// were added in front.
func (s *sequence) extendTo(place int) (moved int) {
	for place >= len(s.line) {
		pass := s.newPass()
		if last := len(s.line) - 1; s.shuffled && last >= 0 && len(pass) > 1 && pass[0] == s.line[last] {
			other := 1 + s.random.IntN(len(pass)-1)
			pass[0], pass[other] = pass[other], pass[0]
		}
		s.line = append(s.line, pass...)
	}
	for place+moved < 0 {
		pass := s.newPass()
		if last := len(pass) - 1; s.shuffled && last > 0 && pass[last] == s.line[0] {
			other := s.random.IntN(last)
			pass[last], pass[other] = pass[other], pass[last]
		}
		s.line = append(pass, s.line...)
		s.at += len(pass)
		moved += len(pass)
	}
	return moved
}

func (s *sequence) newPass() []string {
	pass := slices.Clone(s.playlist)
	if s.shuffled {
		s.random.Shuffle(len(pass), func(i, j int) { pass[i], pass[j] = pass[j], pass[i] })
	}
	return pass
}

// moveTo makes the photo at a place that find returned the one on display.
func (s *sequence) moveTo(place int) {
	s.at, s.current = place, s.line[place]

	// Two passes are as far back as anybody presses "previous"; without this the line would grow for ever
	if excess := s.at - 2*len(s.playlist); excess > 0 {
		s.line = slices.Delete(s.line, 0, excess)
		s.at -= excess
	}
}

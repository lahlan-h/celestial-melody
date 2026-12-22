package director

import (
	"context"
	"math/rand/v2"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// reloadInterval is how long the slideshow waits before it tries again when not one photo could be read.
const reloadInterval = time.Minute

// slide is a photo that has been read from the card. The zero slide is no photo.
type slide struct {
	id      string
	picture *frame.Frame
}

// offer is the photo the loader has ready for the render loop.
type offer struct {
	slide
	place int
	// atOnce means the photo on display is to go now: a button was pressed, or it has been removed.
	atOnce bool
}

// slideshow brings photos to the render loop. The loader goroutine reads files and decides the order; the
// render loop only takes what is in the offered slot. The slot is the whole agreement between them: the
// loader fills it and may take an offer back, the render loop may empty it, and compare-and-swap settles
// which of the two came first. So neither ever waits for the other.
type slideshow struct {
	load func(id string) (*frame.Frame, error)

	playlist atomic.Pointer[[]string]
	shuffled atomic.Bool
	paused   atomic.Bool
	// steps are the presses of next (+1) and previous (-1) the loader has not seen yet.
	steps atomic.Int64

	offered atomic.Pointer[offer]
	// changed wakes the loader. One waiting signal is enough, because the loader looks at everything.
	changed chan struct{}
}

func newSlideshow(load func(id string) (*frame.Frame, error)) *slideshow {
	s := &slideshow{load: load, changed: make(chan struct{}, 1)}
	s.playlist.Store(&[]string{})
	return s
}

func (s *slideshow) wakeLoader() {
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

func (s *slideshow) step(steps int64) {
	s.steps.Add(steps)
	s.wakeLoader()
}

// take gives the render loop the offered photo. It fails when the loader is just taking the offer back,
// and then there will be another in a moment.
func (s *slideshow) take(ready *offer) bool {
	if !s.offered.CompareAndSwap(ready, nil) {
		return false
	}
	s.wakeLoader()
	return true
}

// run is the loader. It returns when the context ends.
func (s *slideshow) run(ctx context.Context, random *rand.Rand) {
	var (
		photos   = newSequence(random)
		arranged *[]string

		waiting       *offer
		shown, loaded slide
		// jump is how many steps the owner asked for that the display has not taken yet
		jump  int
		retry <-chan time.Time
	)
	usable := func(id string) bool {
		if id == loaded.id {
			return true
		}
		picture, err := s.load(id)
		if err != nil {
			return false
		}
		loaded = slide{id, picture}
		return true
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.changed:
		case <-retry:
		}

		// The offer is taken back before anything changes, so none can be taken that is out of date
		if waiting != nil && !s.offered.CompareAndSwap(waiting, nil) {
			shown, jump = waiting.slide, 0
			if shown.picture != nil {
				photos.moveTo(waiting.place)
			}
		}
		waiting = nil

		jump += int(s.steps.Swap(0))
		if playlist, shuffled := s.playlist.Load(), s.shuffled.Load(); playlist != arranged ||
			shuffled != photos.shuffled {
			photos.arrange(*playlist, shuffled)
			arranged = playlist
		}

		steps := jump
		if steps == 0 {
			steps = 1
		}
		retry = nil
		if place, found := photos.find(steps, usable); found {
			next := loaded
			if photos.line[place] == shown.id {
				next = shown
			}
			waiting = &offer{slide: next, place: place, atOnce: jump != 0 || photos.current == ""}
		} else {
			jump = 0
			if shown.picture != nil {
				// An offer of no photo: the one on display has been removed and nothing can follow it
				waiting = &offer{atOnce: true}
			}
			if len(*arranged) > 0 {
				retry = time.After(reloadInterval)
			}
		}
		if waiting != nil {
			s.offered.Store(waiting)
		}
	}
}

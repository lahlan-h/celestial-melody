package pin

import (
	"fmt"
	"net/netip"
	"sync"
	"time"
)

// A 4-digit PIN has only 10,000 guesses in it, so an address may guess five times and then has to wait, longer
// each time it goes on. One device needs more than two months for all of them that way.
const triesBeforeLockout = 5

var lockouts = []time.Duration{time.Minute, 10 * time.Minute, time.Hour}

const (
	// A device can take one address after another, so all of them together may guess this many times, and then once
	// more each time a while has passed: two weeks for all 10,000. One address alone never uses them all up, and a
	// device that does so locks the other phones out only until the next try is there.
	triesTogether = 15
	anotherTry    = 2 * time.Minute

	// An address that has been quiet for this long starts again
	triesRemembered = 24 * time.Hour
)

// LockedOutError refuses a try because there were too many wrong ones.
type LockedOutError struct{ RetryAfter time.Duration }

func (err *LockedOutError) Error() string {
	return fmt.Sprintf("too many wrong PINs; the next try is in %d seconds", err.RetryAfterSeconds())
}

// RetryAfterSeconds rounds up, so that a try after that many seconds is let in.
func (err *LockedOutError) RetryAfterSeconds() int {
	return int((err.RetryAfter + time.Second - 1) / time.Second)
}

// tries counts the wrong PINs. Its zero value has seen none.
type tries struct {
	mutex  sync.Mutex
	byAddr map[netip.Addr]*record

	// allBack is when every one of the tries together is there again
	allBack time.Time
}

// record is what one address has tried since it last got the PIN right.
type record struct {
	tries       int
	last        time.Time
	lockedUntil time.Time
}

// count counts a try before the PIN is checked rather than after, or refuses it. The check takes a moment, and
// guesses sent together would otherwise all be let in before any of them had been counted.
func (counted *tries) count(from netip.Addr) error {
	counted.mutex.Lock()
	defer counted.mutex.Unlock()

	now := time.Now()
	for address, each := range counted.byAddr {
		if now.Sub(each.last) >= triesRemembered {
			delete(counted.byAddr, address)
		}
	}
	if counted.allBack.Before(now) {
		counted.allBack = now
	}

	own := counted.byAddr[from]
	if own != nil && now.Before(own.lockedUntil) {
		return &LockedOutError{RetryAfter: own.lockedUntil.Sub(now)}
	}
	if wait := counted.allBack.Sub(now) - (triesTogether-1)*anotherTry; wait > 0 {
		return &LockedOutError{RetryAfter: wait}
	}

	if own == nil {
		if counted.byAddr == nil {
			counted.byAddr = map[netip.Addr]*record{}
		}
		own = &record{}
		counted.byAddr[from] = own
	}
	counted.allBack = counted.allBack.Add(anotherTry)
	own.tries++
	own.last = now
	if own.tries%triesBeforeLockout == 0 {
		round := min(own.tries/triesBeforeLockout, len(lockouts))
		own.lockedUntil = now.Add(lockouts[round-1])
	}
	return nil
}

// lockoutOf returns how long an address that has just got the PIN wrong now has to wait, and 0 when it may try again.
func (counted *tries) lockoutOf(from netip.Addr) time.Duration {
	counted.mutex.Lock()
	defer counted.mutex.Unlock()
	if own := counted.byAddr[from]; own != nil {
		return max(0, time.Until(own.lockedUntil))
	}
	return 0
}

// forgive forgets what an address has tried, once it has entered the right PIN.
func (counted *tries) forgive(from netip.Addr) {
	counted.mutex.Lock()
	defer counted.mutex.Unlock()
	if own := counted.byAddr[from]; own != nil {
		// The right one was counted as well
		counted.allBack = counted.allBack.Add(-anotherTry)
		delete(counted.byAddr, from)
	}
}

func (counted *tries) forgetAll() {
	counted.mutex.Lock()
	defer counted.mutex.Unlock()
	counted.byAddr, counted.allBack = nil, time.Time{}
}

package frametest

import "testing"

// NoAllocations fails the test if any of the first frames that a drawing makes allocates, the very first
// included. begin sets out afresh, as a new scene at its first tick does, and may allocate; the function it
// returns draws the next frame:
//
//	frametest.NoAllocations(t, 700, func() func() {
//		piece, inputs := newPiece(), scene.Inputs{TicksPerSecond: 30}
//		return func() {
//			piece.Draw(&picture, &inputs)
//			inputs.Tick++
//		}
//	})
func NoAllocations(t testing.TB, frames int, begin func() func()) {
	t.Helper()
	if count := allocations(frames, begin); count != 0 {
		t.Fatalf("%d frames made %v allocations, want none", frames, count)
	}
}

// allocations counts them all. AllocsPerRun over every frame would round its average down to nothing for a
// scene that allocates once, such as when it goes from one part to the next.
func allocations(frames int, begin func() func()) float64 {
	// Now and then Go's runtime starts a thread, and what that allocates is counted too. A drawing does the
	// same every time it is begun, so what is its own is there in every attempt.
	const attempts = 3
	least := measure(frames, begin())
	for attempt := 1; attempt < attempts && least > 0; attempt++ {
		least = min(least, measure(frames, begin()))
	}
	return least
}

func measure(frames int, draw func()) float64 {
	counting := false
	return testing.AllocsPerRun(1, func() {
		// AllocsPerRun makes one call before it starts to count
		if !counting {
			counting = true
			return
		}
		for range frames {
			draw()
		}
	})
}

package preview

import (
	"context"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// How long a test waits for something that should happen: far longer than it ever takes
const patience = 5 * time.Second

func solid(level uint8) *frame.Frame {
	picture := &frame.Frame{}
	picture.Fill(frame.Color{R: level, G: level, B: level})
	return picture
}

// subscribe returns a viewer's frames and the function that ends its subscription.
func subscribe(t *testing.T, hub *Hub) (frames <-chan *frame.Frame, leave func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return hub.Subscribe(ctx), cancel
}

// take returns the frame that is waiting for a viewer, or nil if none is.
func take(t *testing.T, frames <-chan *frame.Frame) *frame.Frame {
	t.Helper()
	select {
	case picture, watching := <-frames:
		if !watching {
			t.Fatal("the subscription has ended")
		}
		return picture
	default:
		return nil
	}
}

func expectFrame(t *testing.T, frames <-chan *frame.Frame, want *frame.Frame) {
	t.Helper()
	got := take(t, frames)
	if got == nil {
		t.Fatal("no frame is waiting for the viewer")
	}
	if !got.Equal(want) {
		t.Fatalf("the viewer got a frame of %v, want %v", got.At(0, 0), want.At(0, 0))
	}
}

func expectNoFrame(t *testing.T, frames <-chan *frame.Frame) {
	t.Helper()
	if got := take(t, frames); got != nil {
		t.Fatalf("the viewer got a frame of %v, want none", got.At(0, 0))
	}
}

func waitForNoViewers(t *testing.T, hub *Hub) {
	t.Helper()
	for deadline := time.Now().Add(patience); hub.viewerCount.Load() != 0; {
		if time.Now().After(deadline) {
			t.Fatalf("%d viewers are still subscribed", hub.viewerCount.Load())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPublishingWithNobodyWatchingAllocatesNothing(t *testing.T) {
	hub := NewHub(10)
	pictures := [2]*frame.Frame{solid(1), solid(2)}
	next := 0
	publish := func() {
		hub.Publish(pictures[next%2])
		next++
	}

	if allocations := testing.AllocsPerRun(100, publish); allocations != 0 {
		t.Fatalf("Publish allocated %v times with no viewer, want 0", allocations)
	}

	// The same holds once a viewer has come and gone
	frames, leave := subscribe(t, hub)
	hub.Publish(solid(3))
	expectFrame(t, frames, solid(3))
	leave()
	waitForNoViewers(t, hub)

	if allocations := testing.AllocsPerRun(100, publish); allocations != 0 {
		t.Fatalf("Publish allocated %v times after the last viewer left, want 0", allocations)
	}
}

func TestAnUnchangedFrameIsNotSentAgain(t *testing.T) {
	hub := NewHub(0)
	frames, _ := subscribe(t, hub)

	hub.Publish(solid(1))
	expectFrame(t, frames, solid(1))

	for range 10 {
		hub.Publish(solid(1))
	}
	expectNoFrame(t, frames)

	hub.Publish(solid(2))
	expectFrame(t, frames, solid(2))
}

func TestPublishingAnUnchangedFrameAllocatesNothing(t *testing.T) {
	hub := NewHub(0)
	frames, _ := subscribe(t, hub)
	still := solid(1)
	hub.Publish(still)
	expectFrame(t, frames, still)

	if allocations := testing.AllocsPerRun(100, func() { hub.Publish(still) }); allocations != 0 {
		t.Fatalf("Publish allocated %v times for a frame that had not changed, want 0", allocations)
	}
}

func TestViewersGetCopiesTheRenderLoopCannotChange(t *testing.T) {
	hub := NewHub(0)
	frames, _ := subscribe(t, hub)
	reused := solid(1)

	hub.Publish(reused)
	reused.Fill(frame.Color{R: 99})

	expectFrame(t, frames, solid(1))
}

func TestWithNoLimitEveryChangedFrameIsSent(t *testing.T) {
	hub := NewHub(0)
	frames, _ := subscribe(t, hub)

	for level := uint8(1); level <= 60; level++ {
		hub.Publish(solid(level))
		expectFrame(t, frames, solid(level))
	}
}

func TestTheLimitHoldsHoweverOftenThePictureChanges(t *testing.T) {
	hub := NewHub(10)
	clock := time.Unix(1_800_000_000, 0)
	hub.now = func() time.Time { return clock }
	frames, _ := subscribe(t, hub)

	// Three seconds of a picture that changes on every one of 50 frames a second
	var sentAt []time.Duration
	for tick := range 150 {
		hub.Publish(solid(uint8(tick + 1)))
		if take(t, frames) != nil {
			sentAt = append(sentAt, time.Duration(tick)*20*time.Millisecond)
		}
		clock = clock.Add(20 * time.Millisecond)
	}

	if len(sentAt) != 30 {
		t.Fatalf("%d frames were sent in 3 seconds, want 10 a second", len(sentAt))
	}
	for index := 1; index < len(sentAt); index++ {
		if gap := sentAt[index] - sentAt[index-1]; gap < 100*time.Millisecond {
			t.Fatalf("two frames were sent %v apart, want at least 100ms", gap)
		}
	}
}

func TestAFrameHeldBackByTheLimitIsSentOnceItHasLasted(t *testing.T) {
	hub := NewHub(10)
	clock := time.Unix(1_800_000_000, 0)
	hub.now = func() time.Time { return clock }
	frames, _ := subscribe(t, hub)

	hub.Publish(solid(1))
	expectFrame(t, frames, solid(1))

	// The picture changes 50 ms later and then stays as it is
	clock = clock.Add(50 * time.Millisecond)
	hub.Publish(solid(2))
	expectNoFrame(t, frames)

	clock = clock.Add(49 * time.Millisecond)
	hub.Publish(solid(2))
	expectNoFrame(t, frames)

	clock = clock.Add(time.Millisecond)
	hub.Publish(solid(2))
	expectFrame(t, frames, solid(2))
}

func TestANewViewerBesideOthersStartsWithTheLatestFrame(t *testing.T) {
	hub := NewHub(0)
	first, _ := subscribe(t, hub)
	hub.Publish(solid(1))
	hub.Publish(solid(2))
	expectFrame(t, first, solid(2))

	second, _ := subscribe(t, hub)

	expectFrame(t, second, solid(2))
	expectNoFrame(t, first)
}

func TestTheFirstViewerGetsTheNextFramePublishedEvenIfThePictureIsStill(t *testing.T) {
	hub := NewHub(0)
	still := solid(1)
	hub.Publish(still)

	frames, _ := subscribe(t, hub)
	// Nothing was kept while nobody watched
	expectNoFrame(t, frames)

	hub.Publish(still)
	expectFrame(t, frames, still)
}

func TestAViewerArrivingAfterEveryoneLeftIsNotShownAnOldFrame(t *testing.T) {
	hub := NewHub(0)
	earlier, leave := subscribe(t, hub)
	hub.Publish(solid(1))
	expectFrame(t, earlier, solid(1))
	leave()
	waitForNoViewers(t, hub)
	// The panel moves on while nobody watches
	hub.Publish(solid(2))

	later, _ := subscribe(t, hub)

	expectNoFrame(t, later)
	hub.Publish(solid(2))
	expectFrame(t, later, solid(2))
}

func TestAStalledViewerDoesNotHoldUpPublishAndThenSeesTheNewestFrame(t *testing.T) {
	hub := NewHub(0)
	stalled, _ := subscribe(t, hub)
	reading, _ := subscribe(t, hub)

	published := make(chan struct{})
	go func() {
		defer close(published)
		for level := uint8(1); level <= 200; level++ {
			hub.Publish(solid(level))
		}
	}()
	select {
	case <-published:
	case <-time.After(patience):
		t.Fatal("Publish is waiting for a viewer that does not read")
	}

	expectFrame(t, stalled, solid(200))
	expectNoFrame(t, stalled)
	expectFrame(t, reading, solid(200))
}

func TestASubscriptionEndsWithItsContext(t *testing.T) {
	hub := NewHub(0)
	staying, _ := subscribe(t, hub)
	leaving, leave := subscribe(t, hub)

	leave()

	select {
	case _, watching := <-leaving:
		if watching {
			t.Fatal("the viewer that left was sent a frame")
		}
	case <-time.After(patience):
		t.Fatal("the channel of the viewer that left was not closed")
	}
	hub.Publish(solid(1))
	expectFrame(t, staying, solid(1))
}

func TestASubscriptionWithAnEndedContextIsClosedAtOnce(t *testing.T) {
	hub := NewHub(0)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	frames := hub.Subscribe(ctx)

	select {
	case _, watching := <-frames:
		if watching {
			t.Fatal("a frame arrived on a subscription that had already ended")
		}
	case <-time.After(patience):
		t.Fatal("the channel was not closed")
	}
	waitForNoViewers(t, hub)
}

func TestANegativeLimitIsRefused(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewHub accepted -1 frames a second")
		}
	}()
	NewHub(-1)
}

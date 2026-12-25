// Package preview hands the frames the panel is shown to the dashboards watching them. It shows what
// is on the panel, not how smoothly: frames reach a viewer late, and on the device only some of them.
package preview

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// Hub passes frames from the render loop to any number of viewers.
type Hub struct {
	// minInterval is the least time between two frames handed out; zero for no limit
	minInterval time.Duration
	// Variables so that tests need not wait for them
	keepAliveInterval time.Duration
	writeTimeout      time.Duration
	now               func() time.Time

	// viewerCount mirrors len(viewers), so that Publish can see there is nobody without taking the lock
	viewerCount atomic.Int32

	mutex   sync.Mutex
	viewers map[chan *frame.Frame]struct{}
	// latest is the last frame handed out, and nil when nobody has been watching since
	latest   *frame.Frame
	latestAt time.Time
}

// NewHub makes a hub that hands out at most maxFramesPerSecond frames a second, or every frame if that
// is 0. The limit is for the device, where the preview's Wi-Fi traffic competes with the panel.
func NewHub(maxFramesPerSecond int) *Hub {
	if maxFramesPerSecond < 0 {
		panic(fmt.Sprintf("preview.NewHub: %d frames a second is not a limit", maxFramesPerSecond))
	}

	hub := &Hub{
		keepAliveInterval: 15 * time.Second,
		writeTimeout:      10 * time.Second,
		now:               time.Now,
		viewers:           map[chan *frame.Frame]struct{}{},
	}
	if maxFramesPerSecond > 0 {
		hub.minInterval = time.Second / time.Duration(maxFramesPerSecond)
	}
	return hub
}

// Publish offers the frame the panel is being sent. It is called from the render loop for every frame,
// so with nobody watching it does nothing at all, and it never waits for a viewer.
func (h *Hub) Publish(f *frame.Frame) {
	if h.viewerCount.Load() == 0 {
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	if len(h.viewers) == 0 || (h.latest != nil && h.latest.Equal(f)) {
		return
	}
	now := h.now()
	if now.Sub(h.latestAt) < h.minInterval {
		// The picture stays different from the latest, so it goes out at a later call if it lasts
		return
	}

	// The render loop draws over f next, so viewers get a copy, shared between them
	h.latest = &frame.Frame{}
	h.latest.CopyFrom(f)
	h.latestAt = now

	for viewer := range h.viewers {
		// A viewer that has not taken its last frame loses that one, not this: whenever it catches
		// up, it shows what the panel shows now. Only Publish sends, so the second send has room.
		select {
		case <-viewer:
		default:
		}
		viewer <- h.latest
	}
}

// Subscribe returns the frames handed out from now until the context ends, when the channel closes.
// If others are watching, the first frame is the one they got last; otherwise it is the next frame
// published. The frames are shared and must not be changed. A viewer that falls behind misses frames.
func (h *Hub) Subscribe(ctx context.Context) <-chan *frame.Frame {
	viewer := make(chan *frame.Frame, 1)

	h.mutex.Lock()
	h.viewers[viewer] = struct{}{}
	h.viewerCount.Store(int32(len(h.viewers)))
	if h.latest != nil {
		viewer <- h.latest
	}
	h.mutex.Unlock()

	context.AfterFunc(ctx, func() { h.unsubscribe(viewer) })
	return viewer
}

func (h *Hub) unsubscribe(viewer chan *frame.Frame) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	delete(h.viewers, viewer)
	h.viewerCount.Store(int32(len(h.viewers)))
	if len(h.viewers) == 0 {
		// Nothing is copied while nobody watches, so by the next viewer this frame would be stale
		h.latest = nil
	}
	close(viewer)
}

package preview

import (
	"encoding/base64"
	"net/http"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	eventPrefix = "event: frame\ndata: "
	eventSuffix = "\n\n"
	// A line starting with a colon is a comment, which browsers ignore. It keeps the connection from
	// looking idle, and its failure is how a viewer that vanished is noticed while the picture is still.
	keepAliveComment = ": keep-alive\n\n"

	// Streams stay open, so without a limit of their own they could use up every connection the device
	// allows
	maxStreams = 8

	frameBytes = len(frame.Frame{}.Pix)
)

// ServeHTTP streams the preview as server-sent events until the viewer goes away: one "frame" event
// for each frame handed out, whose data is the base64 of the frame's bytes.
func (h *Hub) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	if h.viewerCount.Load() >= maxStreams {
		http.Error(response, "too many previews are open", http.StatusServiceUnavailable)
		return
	}
	controller := http.NewResponseController(response)

	// Each write gets its own deadline, so that a viewer who has stopped reading is dropped instead
	// of holding this goroutine, and so that the server's own write timeout does not end the stream
	if err := controller.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
		http.Error(response, "this connection cannot carry a stream", http.StatusInternalServerError)
		return
	}
	response.Header().Set("Content-Type", "text/event-stream")
	response.Header().Set("Cache-Control", "no-store")
	if err := controller.Flush(); err != nil {
		return
	}

	ctx := request.Context()
	frames := h.Subscribe(ctx)
	keepAlive := time.NewTicker(h.keepAliveInterval)
	defer keepAlive.Stop()

	// One buffer for every event of this stream
	event := make([]byte, len(eventPrefix)+base64.StdEncoding.EncodedLen(frameBytes)+len(eventSuffix))
	copy(event, eventPrefix)
	copy(event[len(event)-len(eventSuffix):], eventSuffix)

	for {
		message := []byte(nil)
		select {
		case <-ctx.Done():
			return
		case picture, watching := <-frames:
			if !watching {
				return
			}
			base64.StdEncoding.Encode(event[len(eventPrefix):], picture.Pix[:])
			message = event
		case <-keepAlive.C:
			message = []byte(keepAliveComment)
		}

		if err := controller.SetWriteDeadline(time.Now().Add(h.writeTimeout)); err != nil {
			return
		}
		if _, err := response.Write(message); err != nil {
			return
		}
		if err := controller.Flush(); err != nil {
			return
		}
	}
}

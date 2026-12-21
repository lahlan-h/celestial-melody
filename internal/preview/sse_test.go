package preview

import (
	"bufio"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// servedHub is a hub behind a real HTTP server, with a signal for each time its handler returns.
type servedHub struct {
	hub      *Hub
	server   *httptest.Server
	returned chan struct{}
}

func serve(t *testing.T, hub *Hub) *servedHub {
	t.Helper()
	served := &servedHub{hub: hub, returned: make(chan struct{}, 10)}
	handler := func(response http.ResponseWriter, request *http.Request) {
		hub.ServeHTTP(response, request)
		served.returned <- struct{}{}
	}
	served.server = httptest.NewServer(http.HandlerFunc(handler))
	t.Cleanup(served.server.Close)
	return served
}

// watch opens the stream and waits until the hub has the new viewer.
func (s *servedHub) watch(t *testing.T) (response *http.Response, leave func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	viewersBefore := s.hub.viewerCount.Load()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err = s.server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })

	for deadline := time.Now().Add(patience); s.hub.viewerCount.Load() == viewersBefore; {
		if time.Now().After(deadline) {
			t.Fatal("the stream did not subscribe to the hub")
		}
		time.Sleep(time.Millisecond)
	}
	return response, cancel
}

func (s *servedHub) waitForHandlerToReturn(t *testing.T) {
	t.Helper()
	select {
	case <-s.returned:
	case <-time.After(patience):
		t.Fatal("the handler has not returned")
	}
}

// readLine returns the stream's next line without its line break.
func readLine(t *testing.T, stream *bufio.Reader) string {
	t.Helper()
	type result struct {
		line string
		err  error
	}
	read := make(chan result, 1)
	go func() {
		line, err := stream.ReadString('\n')
		read <- result{line, err}
	}()

	select {
	case got := <-read:
		if got.err != nil {
			t.Fatalf("reading the stream: %v", got.err)
		}
		return strings.TrimSuffix(got.line, "\n")
	case <-time.After(patience):
		t.Fatal("the stream sent nothing")
		return ""
	}
}

// readFrameEvent reads one whole "frame" event and returns the frame it carries.
func readFrameEvent(t *testing.T, stream *bufio.Reader) *frame.Frame {
	t.Helper()
	if line := readLine(t, stream); line != "event: frame" {
		t.Fatalf("the event begins %q, want \"event: frame\"", line)
	}
	data, isData := strings.CutPrefix(readLine(t, stream), "data: ")
	if !isData {
		t.Fatal("the event's second line is not its data")
	}
	if line := readLine(t, stream); line != "" {
		t.Fatalf("the event ends with %q, want an empty line", line)
	}

	pixels, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		t.Fatalf("the event's data is not base64: %v", err)
	}
	picture := &frame.Frame{}
	if len(pixels) != len(picture.Pix) {
		t.Fatalf("the event carries %d bytes, want %d", len(pixels), len(picture.Pix))
	}
	copy(picture.Pix[:], pixels)
	return picture
}

func TestAPreviewBeyondTheLimitIsTurnedAway(t *testing.T) {
	hub := NewHub(0)
	for range maxStreams {
		hub.Subscribe(t.Context())
	}

	response := httptest.NewRecorder()
	hub.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/preview", nil))

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", response.Code)
	}
}

func TestTheStreamCarriesEachFrameAsAnEvent(t *testing.T) {
	hub := NewHub(0)
	served := serve(t, hub)
	response, _ := served.watch(t)
	stream := bufio.NewReader(response.Body)

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); contentType != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", contentType)
	}
	if caching := response.Header.Get("Cache-Control"); caching != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", caching)
	}

	// A picture with no symmetry, so that swapped rows, columns or channels would show
	first := &frame.Frame{}
	for offset := range first.Pix {
		first.Pix[offset] = uint8(offset * 31 / 7)
	}
	hub.Publish(first)
	if got := readFrameEvent(t, stream); !got.Equal(first) {
		t.Fatal("the first event does not carry the frame that was published")
	}

	hub.Publish(solid(200))
	if got := readFrameEvent(t, stream); !got.Equal(solid(200)) {
		t.Fatal("the second event does not carry the second frame")
	}
}

func TestAViewerJoiningAStreamInProgressGetsThePictureAtOnce(t *testing.T) {
	hub := NewHub(0)
	served := serve(t, hub)
	served.watch(t)
	hub.Publish(solid(5))

	response, _ := served.watch(t)

	if got := readFrameEvent(t, bufio.NewReader(response.Body)); !got.Equal(solid(5)) {
		t.Fatal("the new viewer's first event is not the latest frame")
	}
}

func TestAStillPictureIsKeptAliveWithComments(t *testing.T) {
	hub := NewHub(0)
	hub.keepAliveInterval = 20 * time.Millisecond
	served := serve(t, hub)
	response, _ := served.watch(t)
	stream := bufio.NewReader(response.Body)

	for range 3 {
		if line := readLine(t, stream); !strings.HasPrefix(line, ":") {
			t.Fatalf("the stream sent %q, want a comment line", line)
		}
		if line := readLine(t, stream); line != "" {
			t.Fatalf("the comment is followed by %q, want an empty line", line)
		}
	}
}

func TestTheHandlerEndsWhenTheViewerGoesAway(t *testing.T) {
	hub := NewHub(0)
	served := serve(t, hub)
	response, leave := served.watch(t)
	hub.Publish(solid(1))
	readFrameEvent(t, bufio.NewReader(response.Body))

	leave()

	served.waitForHandlerToReturn(t)
	waitForNoViewers(t, hub)
}

func TestAViewerThatStopsReadingIsDropped(t *testing.T) {
	hub := NewHub(0)
	hub.writeTimeout = 50 * time.Millisecond
	served := serve(t, hub)
	// The response is never read, so the connection's buffers fill and a write has to wait
	served.watch(t)

	deadline := time.After(patience)
	for level := uint8(0); ; level++ {
		hub.Publish(solid(level))
		select {
		case <-served.returned:
			waitForNoViewers(t, hub)
			return
		case <-deadline:
			t.Fatal("the handler is still writing to a viewer that does not read")
		case <-time.After(50 * time.Microsecond):
		}
	}
}

func TestAConnectionThatCannotStreamIsRefused(t *testing.T) {
	hub := NewHub(0)
	// A recorder is not a network connection, so it has no write deadline to set
	recorder := httptest.NewRecorder()

	hub.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/preview", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	if viewers := hub.viewerCount.Load(); viewers != 0 {
		t.Fatalf("%d viewers were subscribed for a refused request", viewers)
	}
}

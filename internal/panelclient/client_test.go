package panelclient

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// How long a test waits for something that should happen: far longer than it ever takes
	patience = 5 * time.Second
	// How long a test watches for something that should not happen
	quietPeriod = 150 * time.Millisecond
)

func newFakePanel(t *testing.T) *FakePanel {
	t.Helper()
	panel, err := NewFakePanel(testHello)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { panel.Close() })
	return panel
}

func startFakePanel(t *testing.T) *FakePanel {
	t.Helper()
	panel := newFakePanel(t)
	if err := panel.Start(); err != nil {
		t.Fatal(err)
	}
	return panel
}

// runningClient is a Run in the background, with its events queued for the test to read.
type runningClient struct {
	events   chan Event
	cancel   context.CancelFunc
	returned chan struct{}
	err      error
}

func runClient(t *testing.T, socketPath string, render Renderer) *runningClient {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	client := &runningClient{events: make(chan Event, 1000), cancel: cancel, returned: make(chan struct{})}

	go func() {
		client.err = Run(ctx, socketPath, render, func(event Event) { client.events <- event })
		close(client.returned)
	}()
	t.Cleanup(func() {
		cancel()
		client.waitForReturn(t)
	})
	return client
}

func (c *runningClient) waitForReturn(t *testing.T) error {
	t.Helper()
	select {
	case <-c.returned:
		return c.err
	case <-time.After(patience):
		t.Fatal("Run has not returned")
		return nil
	}
}

// next returns the client's next event, which must be of the given kind.
func (c *runningClient) next(t *testing.T, kind EventKind) Event {
	t.Helper()
	select {
	case event := <-c.events:
		if event.Kind != kind {
			t.Fatalf("got the event %+v, want one of kind %d", event, kind)
		}
		return event
	case <-time.After(patience):
		t.Fatalf("no event of kind %d arrived", kind)
		return Event{}
	}
}

// skipTo returns the client's next event of the given kind, passing over any others.
func (c *runningClient) skipTo(t *testing.T, kind EventKind) Event {
	t.Helper()
	timeout := time.After(patience)
	for {
		select {
		case event := <-c.events:
			if event.Kind == kind {
				return event
			}
		case <-timeout:
			t.Fatalf("no event of kind %d arrived", kind)
		}
	}
}

func (c *runningClient) expectNoEvent(t *testing.T, during time.Duration) {
	t.Helper()
	select {
	case event := <-c.events:
		t.Fatalf("got the event %+v, want none", event)
	case <-time.After(during):
	}
}

func nextFrame(t *testing.T, panel *FakePanel) Received {
	t.Helper()
	message := nextMessage(t, panel)
	if message.Off {
		t.Fatal("the app sent OFF, want a FRAME")
	}
	return message
}

func nextMessage(t *testing.T, panel *FakePanel) Received {
	t.Helper()
	message, ok := panel.Next(patience)
	if !ok {
		t.Fatal("the app sent nothing")
	}
	if message.Malformed != "" {
		t.Fatalf("the app sent %s", message.Malformed)
	}
	return message
}

func expectNoMessage(t *testing.T, panel *FakePanel) {
	t.Helper()
	if message, ok := panel.Next(quietPeriod); ok {
		t.Fatalf("the app sent a message it should not have: off=%v, brightness=%d",
			message.Off, message.Brightness)
	}
}

func sendTick(t *testing.T, panel *FakePanel) {
	t.Helper()
	if err := panel.SendTick(); err != nil {
		t.Fatal(err)
	}
}

// numberedRenderer paints each frame with the number of the call that drew it, and uses the same
// number as the brightness.
type numberedRenderer struct {
	calls atomic.Int32
	off   atomic.Bool
	// called gets one entry per call, as long as there is room
	called chan struct{}
}

func newNumberedRenderer() *numberedRenderer {
	return &numberedRenderer{called: make(chan struct{}, 10000)}
}

func (r *numberedRenderer) render(f *frame.Frame) (brightness uint8, off bool) {
	call := uint8(r.calls.Add(1))
	f.Fill(numberedColor(call))
	select {
	case r.called <- struct{}{}:
	default:
	}
	return call, r.off.Load()
}

func (r *numberedRenderer) waitForCall(t *testing.T) {
	t.Helper()
	select {
	case <-r.called:
	case <-time.After(patience):
		t.Fatal("the renderer was not called")
	}
}

func numberedColor(call uint8) frame.Color {
	return frame.Color{R: call, G: 200, B: 100}
}

func shortenOffWakeInterval(t *testing.T, interval time.Duration) {
	t.Helper()
	original := offWakeInterval
	offWakeInterval = interval
	t.Cleanup(func() { offWakeInterval = original })
}

func TestEachTickIsAnsweredWithOneFrame(t *testing.T) {
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)

	if hello := client.next(t, Connected).Hello; hello != testHello {
		t.Fatalf("connected with %+v, want %+v", hello, testHello)
	}
	expectNoMessage(t, panel)

	for call := uint8(1); call <= 5; call++ {
		sendTick(t, panel)

		message := nextFrame(t, panel)
		var want frame.Frame
		want.Fill(numberedColor(call))
		if message.Brightness != call || !message.Frame.Equal(&want) {
			t.Fatalf("tick %d was answered with brightness %d and a frame of %v, want the frame of call %d",
				call, message.Brightness, message.Frame.At(0, 0), call)
		}
		expectNoMessage(t, panel)
	}

	if calls := renderer.calls.Load(); calls != 5 {
		t.Fatalf("the renderer was called %d times for 5 ticks", calls)
	}
}

func TestABurstOfQueuedTicksIsAnsweredWithOneFrame(t *testing.T) {
	panel := startFakePanel(t)
	var calls atomic.Int32
	busy, release := make(chan struct{}), make(chan struct{})
	render := func(f *frame.Frame) (uint8, bool) {
		call := calls.Add(1)
		if call == 1 {
			close(busy)
			<-release
		}
		f.Fill(numberedColor(uint8(call)))
		return uint8(call), false
	}
	client := runClient(t, panel.SocketPath(), render)
	client.next(t, Connected)

	// The app stalls inside its first frame while the panel goes on asking
	sendTick(t, panel)
	<-busy
	for range 5 {
		sendTick(t, panel)
	}
	close(release)

	if first := nextFrame(t, panel); first.Brightness != 1 {
		t.Fatalf("the first frame is call %d's, want call 1's", first.Brightness)
	}
	if second := nextFrame(t, panel); second.Brightness != 2 {
		t.Fatalf("the second frame is call %d's, want call 2's", second.Brightness)
	}
	expectNoMessage(t, panel)
	if got := calls.Load(); got != 2 {
		t.Fatalf("the renderer was called %d times, want once for the first tick and once for the burst", got)
	}

	// And the next single tick is one more frame, not a catch-up
	sendTick(t, panel)
	if third := nextFrame(t, panel); third.Brightness != 3 {
		t.Fatalf("the third frame is call %d's, want call 3's", third.Brightness)
	}
}

func TestStatsAreReportedAndAreNotRequestsForFrames(t *testing.T) {
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)

	sent := Stats{
		Ticks: 30, FramesShown: 29, LateTicks: 1,
		WorstOverrunMicroseconds: 2400, OverrunSumMicroseconds: 2400,
		LongestRepeatRun: 1, MajorFaults: 3, TemperatureMillidegrees: -1, State: StateRunning,
	}
	if err := panel.SendStats(sent); err != nil {
		t.Fatal(err)
	}

	if got := client.next(t, StatsReceived).Stats; got != sent {
		t.Fatalf("stats = %+v, want %+v", got, sent)
	}
	expectNoMessage(t, panel)
	if calls := renderer.calls.Load(); calls != 0 {
		t.Fatalf("the renderer was called %d times with no tick", calls)
	}
}

func TestStatsQueuedBehindATickAreStillReported(t *testing.T) {
	panel := startFakePanel(t)
	busy, release := make(chan struct{}), make(chan struct{})
	first := true
	render := func(*frame.Frame) (uint8, bool) {
		if first {
			first = false
			close(busy)
			<-release
		}
		return 50, false
	}
	client := runClient(t, panel.SocketPath(), render)
	client.next(t, Connected)

	sendTick(t, panel)
	<-busy
	sendTick(t, panel)
	if err := panel.SendStats(Stats{Ticks: 7}); err != nil {
		t.Fatal(err)
	}
	sendTick(t, panel)
	close(release)

	if got := client.next(t, StatsReceived).Stats.Ticks; got != 7 {
		t.Fatalf("stats report %d ticks, want 7", got)
	}
	nextFrame(t, panel)
	nextFrame(t, panel)
	expectNoMessage(t, panel)
}

func TestRunKeepsTryingUntilThePanelAppears(t *testing.T) {
	panel := newFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)

	if reason := client.next(t, Disconnected).Reason; !strings.Contains(reason, "no such file") {
		t.Fatalf("the reason %q does not say the socket is missing", reason)
	}
	// Several attempts fail the same way in this time, and are not reported again
	client.expectNoEvent(t, 500*time.Millisecond)

	if err := panel.Start(); err != nil {
		t.Fatal(err)
	}
	client.next(t, Connected)
	sendTick(t, panel)
	nextFrame(t, panel)
}

func TestRunReconnectsAfterThePanelClosesTheConnection(t *testing.T) {
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)
	sendTick(t, panel)
	nextFrame(t, panel)

	panel.Disconnect()

	if reason := client.next(t, Disconnected).Reason; reason != errPanelClosed.Error() {
		t.Fatalf("the reason is %q, want %q", reason, errPanelClosed)
	}
	client.next(t, Connected)
	sendTick(t, panel)
	if message := nextFrame(t, panel); message.Brightness != 2 {
		t.Fatalf("the frame after reconnecting is call %d's, want call 2's", message.Brightness)
	}
}

func TestRunReconnectsAfterThePanelRestarts(t *testing.T) {
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)

	panel.Stop()
	client.next(t, Disconnected)
	// Long enough for attempts to fail while the socket is gone
	time.Sleep(300 * time.Millisecond)
	if err := panel.Start(); err != nil {
		t.Fatal(err)
	}

	client.skipTo(t, Connected)
	sendTick(t, panel)
	nextFrame(t, panel)
	if calls := renderer.calls.Load(); calls != 1 {
		t.Fatalf("the renderer was called %d times, want only for the one tick", calls)
	}
}

func TestAPanelWithAWrongHelloIsReportedAndTriedAgain(t *testing.T) {
	panel := startFakePanel(t)
	panel.SetRawHello([]byte{typeHello, 'X', 'M', 'P', '1', 120, 0, 4, 64, 64})
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)

	if reason := client.next(t, Disconnected).Reason; !strings.Contains(reason, `"XMP1"`) {
		t.Fatalf("the reason %q does not name the wrong magic", reason)
	}
	// It goes on trying, and is refused the same way without saying so again
	client.expectNoEvent(t, 400*time.Millisecond)

	panel.SetRawHello(encodeHello(testHello))
	client.next(t, Connected)
	sendTick(t, panel)
	nextFrame(t, panel)
}

func TestAPanelThatBreaksTheProtocolIsDroppedAndTriedAgain(t *testing.T) {
	cases := []struct {
		name       string
		message    []byte
		wantReason string
	}{
		{"an unknown type", []byte{0x7f, 1, 2}, "type 0x7f and 3 bytes"},
		{"a TICK that is too long", []byte{typeTick, 1, 0, 0, 0, 0}, "type 0x02 and 6 bytes"},
		{"a STATS that is too short", []byte{typeStats, 30, 0, 0, 0, 29, 0, 0, 0}, "type 0x03 and 9 bytes"},
		{"a second HELLO", encodeHello(testHello), "type 0x01 and 10 bytes"},
		{"longer than any message the panel sends", make([]byte, 200), "type 0x00 and 64 bytes"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			panel := startFakePanel(t)
			renderer := newNumberedRenderer()
			client := runClient(t, panel.SocketPath(), renderer.render)
			client.next(t, Connected)

			if err := panel.SendRaw(test.message); err != nil {
				t.Fatal(err)
			}

			if reason := client.next(t, Disconnected).Reason; !strings.Contains(reason, test.wantReason) {
				t.Fatalf("the reason %q does not mention %q", reason, test.wantReason)
			}
			client.next(t, Connected)
			if calls := renderer.calls.Load(); calls != 0 {
				t.Fatalf("the renderer was called %d times for a message that is not a tick", calls)
			}
		})
	}
}

func TestThePanelIsTurnedOffAndFramesResumeAfterwards(t *testing.T) {
	shortenOffWakeInterval(t, 20*time.Millisecond)
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)
	sendTick(t, panel)
	nextFrame(t, panel)
	renderer.waitForCall(t)

	renderer.off.Store(true)
	sendTick(t, panel)

	if message := nextMessage(t, panel); !message.Off {
		t.Fatal("the app sent a FRAME, want OFF")
	}
	renderer.waitForCall(t)

	// With no tick from the panel the renderer is still asked, and OFF is not sent again
	for range 3 {
		renderer.waitForCall(t)
	}
	expectNoMessage(t, panel)

	renderer.off.Store(false)

	// The frame that ends the off state makes the panel restart, as the real one does
	nextFrame(t, panel)
	client.next(t, Disconnected)
	client.next(t, Connected)
	callsBefore := renderer.calls.Load()
	sendTick(t, panel)
	if message := nextFrame(t, panel); int32(message.Brightness) != callsBefore+1 {
		t.Fatalf("the frame after the restart is call %d's, want call %d's", message.Brightness, callsBefore+1)
	}
	expectNoMessage(t, panel)
}

func TestAnAppThatStartsWhileThePanelIsOffWakesIt(t *testing.T) {
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)

	// All that a panel which was switched off by an earlier app ever sends
	if err := panel.SendStats(Stats{State: StateOffByRequest}); err != nil {
		t.Fatal(err)
	}

	nextFrame(t, panel)
}

func TestTheRendererIsAskedAboutOnceAnIntervalWhileThePanelIsOff(t *testing.T) {
	const interval = 100 * time.Millisecond
	shortenOffWakeInterval(t, interval)
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	renderer.off.Store(true)
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)
	sendTick(t, panel)
	renderer.waitForCall(t)

	began := time.Now()
	for range 3 {
		renderer.waitForCall(t)
	}

	if elapsed := time.Since(began); elapsed < 3*interval-interval/2 {
		t.Fatalf("three calls while off took %v, want about %v", elapsed, 3*interval)
	}
}

func TestTicksThatArriveWhileThePanelIsOffAreNotRequestsForFrames(t *testing.T) {
	shortenOffWakeInterval(t, time.Hour)
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	renderer.off.Store(true)
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)
	sendTick(t, panel)
	if message := nextMessage(t, panel); !message.Off {
		t.Fatal("the app sent a FRAME, want OFF")
	}

	// A tick the panel sent before it read the OFF
	for range 3 {
		sendTick(t, panel)
	}
	if err := panel.SendStats(Stats{State: StateOffByRequest}); err != nil {
		t.Fatal(err)
	}

	if state := client.next(t, StatsReceived).Stats.State; state != StateOffByRequest {
		t.Fatalf("the stats report state %d, want off by request", state)
	}
	expectNoMessage(t, panel)
	if calls := renderer.calls.Load(); calls != 1 {
		t.Fatalf("the renderer was called %d times, want once", calls)
	}
}

func TestRunReturnsPromptlyWhenItsContextIsCancelled(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(t *testing.T) *runningClient
	}{
		{"while the panel is absent", func(t *testing.T) *runningClient {
			client := runClient(t, newFakePanel(t).SocketPath(), newNumberedRenderer().render)
			client.next(t, Disconnected)
			return client
		}},
		{"while waiting for a tick", func(t *testing.T) *runningClient {
			client := runClient(t, startFakePanel(t).SocketPath(), newNumberedRenderer().render)
			client.next(t, Connected)
			return client
		}},
		{"while the panel is off", func(t *testing.T) *runningClient {
			shortenOffWakeInterval(t, time.Hour)
			panel := startFakePanel(t)
			renderer := newNumberedRenderer()
			renderer.off.Store(true)
			client := runClient(t, panel.SocketPath(), renderer.render)
			client.next(t, Connected)
			sendTick(t, panel)
			nextMessage(t, panel)
			return client
		}},
		{"while the panel streams ticks", func(t *testing.T) *runningClient {
			panel := startFakePanel(t)
			client := runClient(t, panel.SocketPath(), newNumberedRenderer().render)
			client.next(t, Connected)
			if err := panel.StartTicks(200); err != nil {
				t.Fatal(err)
			}
			nextFrame(t, panel)
			return client
		}},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			client := test.prepare(t)

			cancelled := time.Now()
			client.cancel()
			err := client.waitForReturn(t)

			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Run returned %v, want context.Canceled", err)
			}
			if took := time.Since(cancelled); took > 500*time.Millisecond {
				t.Fatalf("Run took %v to return", took)
			}
			select {
			case event := <-client.events:
				if event.Kind == Disconnected {
					t.Fatalf("cancelling was reported as a lost panel: %q", event.Reason)
				}
			default:
			}
		})
	}
}

func TestABrightnessOutsideOneToAHundredEndsRun(t *testing.T) {
	for _, brightness := range []uint8{0, 101, 255} {
		panel := startFakePanel(t)
		render := func(*frame.Frame) (uint8, bool) { return brightness, false }
		client := runClient(t, panel.SocketPath(), render)
		client.next(t, Connected)
		sendTick(t, panel)

		err := client.waitForReturn(t)

		if err == nil || errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "brightness") {
			t.Fatalf("with brightness %d Run returned %v, want an error about it", brightness, err)
		}
		expectNoMessage(t, panel)
	}
}

func TestTheDimmestAndBrightestSettingsAreSent(t *testing.T) {
	for _, brightness := range []uint8{1, 100} {
		panel := startFakePanel(t)
		render := func(*frame.Frame) (uint8, bool) { return brightness, false }
		client := runClient(t, panel.SocketPath(), render)
		client.next(t, Connected)
		sendTick(t, panel)

		if got := nextFrame(t, panel).Brightness; got != brightness {
			t.Fatalf("the frame arrived with brightness %d, want %d", got, brightness)
		}
	}
}

func TestRunNeedsItsCallbacks(t *testing.T) {
	render := func(*frame.Frame) (uint8, bool) { return 50, false }

	if err := Run(context.Background(), "/nonexistent", nil, func(Event) {}); err == nil {
		t.Fatal("Run accepted a nil renderer")
	}
	if err := Run(context.Background(), "/nonexistent", render, nil); err == nil {
		t.Fatal("Run accepted a nil receiver of events")
	}
}

func TestTheFakePanelTicksAtARate(t *testing.T) {
	panel := startFakePanel(t)
	renderer := newNumberedRenderer()
	client := runClient(t, panel.SocketPath(), renderer.render)
	client.next(t, Connected)

	began := time.Now()
	if err := panel.StartTicks(100); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		nextFrame(t, panel)
	}
	elapsed := time.Since(began)
	panel.StopTicks()

	// Twenty ticks at 100 a second cannot come in much under 200 ms
	if elapsed < 180*time.Millisecond {
		t.Fatalf("20 frames at 100 ticks a second took %v", elapsed)
	}
	// Frames already on their way when the ticks stopped
	for {
		if _, more := panel.Next(quietPeriod); !more {
			break
		}
	}
	if frames, calls := len(panel.Received()), int(renderer.calls.Load()); frames != calls {
		t.Fatalf("the panel recorded %d frames, the renderer drew %d", frames, calls)
	}
}

// connectedPair returns both ends of a panel connection with nothing else attached to them.
func connectedPair(t *testing.T) (panelSide, appSide *net.UnixConn) {
	t.Helper()
	directory, err := os.MkdirTemp("", "pair-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(directory) })

	address := &net.UnixAddr{Name: filepath.Join(directory, "panel.sock"), Net: "unixpacket"}
	listener, err := net.ListenUnix("unixpacket", address)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	appSide, err = net.DialUnix("unixpacket", nil, address)
	if err != nil {
		t.Fatal(err)
	}
	panelSide, err = listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		appSide.Close()
		panelSide.Close()
	})
	return panelSide, appSide
}

func TestAFrameMessageIsItsTypeTheBrightnessAndThenThePixels(t *testing.T) {
	panelSide, appSide := connectedPair(t)
	render := func(f *frame.Frame) (uint8, bool) {
		f.Set(0, 0, frame.Color{R: 1, G: 2, B: 3})
		f.Set(frame.Width-1, frame.Height-1, frame.Color{R: 4, G: 5, B: 6})
		return 77, false
	}
	session, err := newSession(appSide, render, func(Event) {})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := panelSide.Write([]byte{0x02, 9, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if err := session.step(); err != nil {
		t.Fatal(err)
	}
	message := make([]byte, 20000)
	length, err := panelSide.Read(message)
	if err != nil {
		t.Fatal(err)
	}
	message = message[:length]

	if length != 12290 {
		t.Fatalf("the message is %d bytes, want 12290", length)
	}
	if message[0] != 0x01 || message[1] != 77 {
		t.Fatalf("the message begins %#02x %d, want 0x01 77", message[0], message[1])
	}
	if got := [3]byte(message[2:5]); got != [3]byte{1, 2, 3} {
		t.Fatalf("the first pixel is %v, want [1 2 3]", got)
	}
	if got := [3]byte(message[12287:12290]); got != [3]byte{4, 5, 6} {
		t.Fatalf("the last pixel is %v, want [4 5 6]", got)
	}
}

func TestAnOffMessageIsOneByte(t *testing.T) {
	panelSide, appSide := connectedPair(t)
	session, err := newSession(appSide, func(*frame.Frame) (uint8, bool) { return 0, true }, func(Event) {})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := panelSide.Write([]byte{0x02, 9, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if err := session.step(); err != nil {
		t.Fatal(err)
	}
	message := make([]byte, 100)
	length, err := panelSide.Read(message)
	if err != nil {
		t.Fatal(err)
	}

	if length != 1 || message[0] != 0x02 {
		t.Fatalf("the message is % x, want 02", message[:length])
	}
}

func TestServingATickDoesNotAllocate(t *testing.T) {
	panelSide, appSide := connectedPair(t)
	statsSeen := 0
	render := func(f *frame.Frame) (uint8, bool) {
		f.Fill(frame.Color{R: 9, G: 9, B: 9})
		return 60, false
	}
	session, err := newSession(appSide, render, func(event Event) {
		if event.Kind == StatsReceived {
			statsSeen++
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	tick, stats := encodeTick(1), encodeStats(Stats{Ticks: 30})
	sent := make([]byte, frameSize)

	// Everything in the run happens on this goroutine: the panel's side is played by hand, so that
	// nothing but the app's own work is counted
	allocations := testing.AllocsPerRun(200, func() {
		if _, err := panelSide.Write(stats); err != nil {
			t.Fatal(err)
		}
		if _, err := panelSide.Write(tick); err != nil {
			t.Fatal(err)
		}
		if _, err := panelSide.Write(tick); err != nil {
			t.Fatal(err)
		}
		if err := session.step(); err != nil {
			t.Fatal(err)
		}
		if _, err := panelSide.Read(sent); err != nil {
			t.Fatal(err)
		}
	})

	if allocations != 0 {
		t.Fatalf("serving a tick allocated %v times, want 0", allocations)
	}
	if statsSeen == 0 {
		t.Fatal("the stats were not reported, so the run did not cover them")
	}
}

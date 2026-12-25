package panelclient

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	firstRetryDelay   = 100 * time.Millisecond
	longestRetryDelay = time.Second
	// The panel sends HELLO as soon as it accepts, so one that has not come by now never will
	helloTimeout = 2 * time.Second
)

// offWakeInterval is how often the renderer is asked for a frame while the panel is off, so that the
// app can decide to light it again. A variable only so that tests need not wait a second.
var offWakeInterval = time.Second

// Renderer draws the next frame into f, which still holds the previous one, and says how bright the
// panel shows it (1 to 100). Returning off turns the panel off instead: the frame is then not sent
// and the renderer is called about once a second until it returns a frame again.
type Renderer func(f *frame.Frame) (brightness uint8, off bool)

// EventKind says what an Event reports.
type EventKind int

const (
	// Connected means the panel accepted the connection and its Hello was valid.
	Connected EventKind = iota + 1
	// Disconnected means there is no panel to draw on, and Reason says why.
	Disconnected
	// StatsReceived carries the panel's Stats for its last period.
	StatsReceived
)

// Event is something Run tells the app about the panel. Only the field its Kind names is set.
type Event struct {
	Kind   EventKind
	Hello  Hello
	Reason string
	Stats  Stats
}

var errPanelClosed = errors.New("the panel closed the connection")

// brightnessError is a renderer's mistake, which no reconnection can cure.
type brightnessError uint8

func (brightness brightnessError) Error() string {
	return fmt.Sprintf("the renderer asked for brightness %d, want %d to %d",
		uint8(brightness), minBrightness, maxBrightness)
}

func checkBrightness(brightness uint8) error {
	if brightness < minBrightness || brightness > maxBrightness {
		return brightnessError(brightness)
	}
	return nil
}

// Run feeds the panel at socketPath until the context ends, and then returns the context's error.
// Each time the panel asks, it calls render once and sends the frame. While the panel is absent or
// restarting it keeps trying to connect and render is not called. Both callbacks run on the calling
// goroutine, between frames, so they must not block. The only other error is a renderer asking for
// a brightness outside 1 to 100.
func Run(ctx context.Context, socketPath string, render Renderer, events func(Event)) error {
	if render == nil || events == nil {
		return errors.New("panelclient.Run needs a renderer and a receiver of events")
	}

	delay := firstRetryDelay
	lastReason := ""

	for {
		greeted, err := serveConnection(ctx, socketPath, render, events)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if _, misuse := err.(brightnessError); misuse {
			return err
		}

		// A panel that stays away fails the same way at every attempt: say so once
		if reason := err.Error(); greeted || reason != lastReason {
			events(Event{Kind: Disconnected, Reason: reason})
			lastReason = reason
		}

		if greeted {
			delay = firstRetryDelay
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		delay = min(delay*2, longestRetryDelay)
	}
}

// serveConnection connects once and feeds the panel until the connection fails, which is how it always
// ends. greeted says whether the panel got as far as a valid HELLO.
func serveConnection(
	ctx context.Context, socketPath string, render Renderer, events func(Event),
) (greeted bool, err error) {
	var dialer net.Dialer
	connection, err := dialer.DialContext(ctx, "unixpacket", socketPath)
	if err != nil {
		return false, err
	}
	defer connection.Close()

	// A read that is waiting for the panel only returns early if the connection closes under it
	stopClosing := context.AfterFunc(ctx, func() { connection.Close() })
	defer stopClosing()

	session, err := newSession(connection.(*net.UnixConn), render, events)
	if err != nil {
		return false, err
	}
	hello, err := session.readHello()
	if err != nil {
		return false, err
	}
	events(Event{Kind: Connected, Hello: hello})

	for {
		if err := session.step(); err != nil {
			return true, err
		}
	}
}

// session is one connection to the panel. Everything a frame needs is in it, so that serving a frame
// allocates nothing: garbage collection is a pause the display would show.
type session struct {
	connection *net.UnixConn
	raw        syscall.RawConn
	render     Renderer
	events     func(Event)

	// off is true from the moment OFF is sent, or the panel says it is off because an app before this
	// one asked for it
	off bool

	picture  frame.Frame
	outgoing [frameSize]byte

	incoming [receiveBufferSize]byte
	// What the last read of the socket returned. readPacket leaves it here because it is called
	// through syscall.RawConn, which passes nothing back.
	received    int
	receiveErr  error
	waitForData bool
	readPacket  func(descriptor uintptr) bool
}

var offMessage = []byte{typeOff}

func newSession(connection *net.UnixConn, render Renderer, events func(Event)) (*session, error) {
	raw, err := connection.SyscallConn()
	if err != nil {
		return nil, err
	}

	s := &session{connection: connection, raw: raw, render: render, events: events}
	s.outgoing[0] = typeFrame
	// Made once: a new closure for every read would be an allocation for every frame
	s.readPacket = s.readOnePacket
	return s, nil
}

func (s *session) readHello() (Hello, error) {
	if err := s.connection.SetReadDeadline(time.Now().Add(helloTimeout)); err != nil {
		return Hello{}, err
	}
	message, err := s.receive(true)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		return Hello{}, fmt.Errorf("the panel sent no HELLO within %v", helloTimeout)
	}
	if err != nil {
		return Hello{}, err
	}
	if err := s.connection.SetReadDeadline(time.Time{}); err != nil {
		return Hello{}, err
	}
	return decodeHello(message)
}

// step waits until the panel wants a frame, renders exactly one and sends it.
func (s *session) step() error {
	if err := s.waitForWakeUp(); err != nil {
		return err
	}

	brightness, off := s.render(&s.picture)
	if off {
		return s.turnOff()
	}
	return s.sendFrame(brightness)
}

func (s *session) waitForWakeUp() error {
	if s.off {
		return s.waitWhileOff()
	}

	for ticked := false; !ticked && !s.off; {
		message, err := s.receive(true)
		if err != nil {
			return err
		}
		if ticked, err = s.handle(message); err != nil {
			return err
		}
	}

	// After a stall several TICKs are waiting. They are all taken now and answered with one frame,
	// so the animation pauses instead of racing to catch up.
	for {
		message, err := s.receive(false)
		if err == syscall.EAGAIN {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := s.handle(message); err != nil {
			return err
		}
	}
}

// waitWhileOff returns when it is time to ask the renderer again. A panel that is off sends no TICKs,
// and one already on its way when OFF was sent is not a request for a frame.
func (s *session) waitWhileOff() error {
	if err := s.connection.SetReadDeadline(time.Now().Add(offWakeInterval)); err != nil {
		return err
	}
	for {
		message, err := s.receive(true)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := s.handle(message); err != nil {
			return err
		}
	}
}

// handle acts on one message from the panel and reports whether it was a TICK.
func (s *session) handle(message []byte) (tick bool, err error) {
	switch {
	case len(message) == tickSize && message[0] == typeTick:
		return true, nil
	case len(message) == statsSize && message[0] == typeStats:
		stats := decodeStats(message)
		// Without this an app that was restarted while the panel was off would wait for a TICK from a
		// panel that is waiting for a frame, and the display would stay dark for good
		if stats.State == StateOffByRequest {
			s.off = true
		}
		s.events(Event{Kind: StatsReceived, Stats: stats})
		return false, nil
	default:
		return false, fmt.Errorf("the panel sent %s, which is neither a TICK nor a STATS", describe(message))
	}
}

func (s *session) turnOff() error {
	if s.off {
		return nil
	}
	s.off = true
	_, err := s.connection.Write(offMessage)
	return err
}

func (s *session) sendFrame(brightness uint8) error {
	if err := checkBrightness(brightness); err != nil {
		return err
	}
	if s.off {
		// The panel answers this frame by restarting itself, which ends the connection. Until it
		// does, it is asked for frames in the ordinary way.
		s.off = false
		if err := s.connection.SetReadDeadline(time.Time{}); err != nil {
			return err
		}
	}

	s.outgoing[1] = brightness
	copy(s.outgoing[2:], s.picture.Pix[:])
	_, err := s.connection.Write(s.outgoing[:])
	return err
}

// receive returns the next message from the panel. With wait false it returns syscall.EAGAIN when
// none is queued.
func (s *session) receive(wait bool) ([]byte, error) {
	s.waitForData = wait
	if err := s.raw.Read(s.readPacket); err != nil {
		return nil, err
	}
	if s.receiveErr != nil {
		return nil, s.receiveErr
	}
	if s.received == 0 {
		return nil, errPanelClosed
	}
	return s.incoming[:s.received], nil
}

// readOnePacket is the callback syscall.RawConn runs on the socket, which is in non-blocking mode.
// Returning false makes RawConn wait until the socket is readable and call again.
func (s *session) readOnePacket(descriptor uintptr) bool {
	for {
		s.received, s.receiveErr = syscall.Read(int(descriptor), s.incoming[:])
		if s.receiveErr != syscall.EINTR {
			break
		}
	}
	return !(s.waitForData && s.receiveErr == syscall.EAGAIN)
}

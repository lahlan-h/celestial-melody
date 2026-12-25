package panelclient

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// FakePanel speaks the panel's side of the protocol over a socket in a temporary directory. It is
// test support, for this package's tests and the app's: a test drives it by hand (SendTick, SendStats,
// Disconnect, Stop) or lets it tick at a rate, and reads back what the app sent.
type FakePanel struct {
	directory string

	mutex      sync.Mutex
	hello      []byte
	listener   *net.UnixListener
	connection *net.UnixConn
	// off mirrors the real panel: after OFF it sends no TICKs, and the next FRAME makes it restart
	off         bool
	sequence    uint32
	stopTicking chan struct{}
	received    []Received
	nextUnread  int

	arrived    chan struct{}
	goroutines sync.WaitGroup
}

// Received is one message the app sent to a FakePanel.
type Received struct {
	// Off is true for an OFF message; otherwise the message was a FRAME.
	Off        bool
	Brightness uint8
	Frame      frame.Frame
	// Malformed says what was wrong with a message that the protocol does not allow, and is empty
	// for a good one.
	Malformed string
}

// NewFakePanel makes a panel that is not running yet: its socket appears at Start.
func NewFakePanel(hello Hello) (*FakePanel, error) {
	// Not under the test's own temporary directory: a socket path may only be about 100 bytes long
	directory, err := os.MkdirTemp("", "panel-")
	if err != nil {
		return nil, err
	}
	return &FakePanel{directory: directory, hello: encodeHello(hello), arrived: make(chan struct{}, 1)}, nil
}

// SocketPath is where the app connects.
func (p *FakePanel) SocketPath() string {
	return filepath.Join(p.directory, "panel.sock")
}

// SetRawHello replaces the HELLO sent to later connections with these bytes, to act as a panel the app
// must refuse.
func (p *FakePanel) SetRawHello(message []byte) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.hello = message
}

// Start begins listening, as the panel process does when it starts.
func (p *FakePanel) Start() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if p.listener != nil {
		return errors.New("the fake panel is already running")
	}
	listener, err := net.ListenUnix("unixpacket", &net.UnixAddr{Name: p.SocketPath(), Net: "unixpacket"})
	if err != nil {
		return err
	}
	p.listener = listener

	p.goroutines.Add(1)
	go p.accept(listener)
	return nil
}

// Stop ends the panel process as the app sees it: the connection closes and the socket is gone until
// the next Start.
func (p *FakePanel) Stop() {
	p.StopTicks()

	p.mutex.Lock()
	if p.listener != nil {
		// Closing the listener removes the socket file
		p.listener.Close()
		p.listener = nil
	}
	p.closeConnection()
	p.mutex.Unlock()

	p.goroutines.Wait()
}

// Close stops the panel and removes its temporary directory.
func (p *FakePanel) Close() error {
	p.Stop()
	return os.RemoveAll(p.directory)
}

// Disconnect closes the app's connection and goes on listening.
func (p *FakePanel) Disconnect() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.closeConnection()
}

// SendTick asks the app for one frame.
func (p *FakePanel) SendTick() error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.sendTick()
}

// StartTicks sends TICKs at a steady rate, to whichever connection there is, until StopTicks. Like the
// real panel it sends none while it is off.
func (p *FakePanel) StartTicks(perSecond int) error {
	if perSecond < 1 {
		return fmt.Errorf("the fake panel needs at least 1 tick a second, got %d", perSecond)
	}

	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.stopTicking != nil {
		return errors.New("the fake panel is already ticking")
	}
	stop := make(chan struct{})
	p.stopTicking = stop

	p.goroutines.Add(1)
	go func() {
		defer p.goroutines.Done()
		ticker := time.NewTicker(time.Second / time.Duration(perSecond))
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
			p.mutex.Lock()
			if p.connection != nil && !p.off {
				// A failed send means the app has gone, which the reading goroutine deals with
				_ = p.sendTick()
			}
			p.mutex.Unlock()
		}
	}()
	return nil
}

// StopTicks ends StartTicks' stream, which to the app is a panel that has stalled.
func (p *FakePanel) StopTicks() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.stopTicking != nil {
		close(p.stopTicking)
		p.stopTicking = nil
	}
}

// SendStats sends one STATS message.
func (p *FakePanel) SendStats(stats Stats) error {
	return p.SendRaw(encodeStats(stats))
}

// SendRaw sends these bytes as one message, to act as a panel that breaks the protocol.
func (p *FakePanel) SendRaw(message []byte) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.send(message)
}

// Next returns the oldest message from the app that Next has not returned yet, waiting up to timeout
// for one to arrive. ok is false if none did.
func (p *FakePanel) Next(timeout time.Duration) (message Received, ok bool) {
	deadline := time.After(timeout)
	for {
		p.mutex.Lock()
		if p.nextUnread < len(p.received) {
			message = p.received[p.nextUnread]
			p.nextUnread++
			p.mutex.Unlock()
			return message, true
		}
		p.mutex.Unlock()

		select {
		case <-p.arrived:
		case <-deadline:
			return Received{}, false
		}
	}
}

// Received returns every message the app has sent so far, oldest first.
func (p *FakePanel) Received() []Received {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return append([]Received(nil), p.received...)
}

func (p *FakePanel) accept(listener *net.UnixListener) {
	defer p.goroutines.Done()
	for {
		connection, err := listener.AcceptUnix()
		if err != nil {
			return
		}

		p.mutex.Lock()
		if p.listener != listener {
			// Stop ran while this connection was being accepted
			connection.Close()
			p.mutex.Unlock()
			return
		}
		// One client at a time: a new connection replaces the old one
		p.closeConnection()
		p.connection = connection
		p.off = false
		// Sent before the lock is released, so that no TICK can overtake it
		_, _ = connection.Write(p.hello)
		p.mutex.Unlock()

		p.goroutines.Add(1)
		go p.read(connection)
	}
}

func (p *FakePanel) read(connection *net.UnixConn) {
	defer p.goroutines.Done()
	// One byte more than a FRAME, so that an over-long message is not mistaken for one
	buffer := make([]byte, frameSize+1)
	for {
		length, err := connection.Read(buffer)
		if err != nil || length == 0 {
			p.mutex.Lock()
			if p.connection == connection {
				p.closeConnection()
			}
			p.mutex.Unlock()
			connection.Close()
			return
		}
		p.record(connection, buffer[:length])
	}
}

func (p *FakePanel) record(connection *net.UnixConn, message []byte) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	switch {
	case len(message) == 1 && message[0] == typeOff:
		p.received = append(p.received, Received{Off: true})
		p.off = true

	case len(message) == frameSize && message[0] == typeFrame:
		entry := Received{Brightness: message[1]}
		copy(entry.Frame.Pix[:], message[2:])
		if checkBrightness(entry.Brightness) != nil {
			entry.Malformed = fmt.Sprintf("a FRAME with brightness %d", entry.Brightness)
		}
		p.received = append(p.received, entry)

		if p.off && p.connection == connection {
			// The real panel exits here, to be started afresh with the hardware reset
			p.closeConnection()
		}

	default:
		p.received = append(p.received, Received{Malformed: describe(message)})
	}

	select {
	case p.arrived <- struct{}{}:
	default:
	}
}

// The helpers below are called with the mutex held.

func (p *FakePanel) closeConnection() {
	if p.connection != nil {
		p.connection.Close()
		p.connection = nil
	}
	p.off = false
}

func (p *FakePanel) sendTick() error {
	p.sequence++
	return p.send(encodeTick(p.sequence))
}

func (p *FakePanel) send(message []byte) error {
	if p.connection == nil {
		return errors.New("no app is connected to the fake panel")
	}
	_, err := p.connection.Write(message)
	return err
}

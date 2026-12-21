package httpguard

import (
	"net"
	"testing"
)

// queuedListener hands out connections that claim to come from the given addresses.
type queuedListener struct {
	net.Listener
	addresses []string
	accepted  []*fakeConnection
}

type fakeConnection struct {
	net.Conn
	remote net.Addr
	closed bool
}

func (c *fakeConnection) RemoteAddr() net.Addr { return c.remote }
func (c *fakeConnection) Close() error         { c.closed = true; return nil }

func (l *queuedListener) Accept() (net.Conn, error) {
	if len(l.addresses) == 0 {
		return nil, net.ErrClosed
	}
	connection := &fakeConnection{remote: &net.TCPAddr{IP: net.ParseIP(l.addresses[0])}}
	l.addresses = l.addresses[1:]
	l.accepted = append(l.accepted, connection)
	return connection, nil
}

func TestConnectionsOverTheLimitAreClosedAndTheDevicesOwnAlwaysGetIn(t *testing.T) {
	queue := &queuedListener{addresses: []string{
		"192.168.1.5", "192.168.1.5", "192.168.1.6", "127.0.0.1", "::1", "192.168.1.7", "192.168.1.8"}}
	listener := LimitConnections(queue, 2)
	accept := func(want string) net.Conn {
		t.Helper()
		connection, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		if address := connection.RemoteAddr().(*net.TCPAddr).IP.String(); address != want {
			t.Fatalf("accepted %s, want %s", address, want)
		}
		return connection
	}

	first := accept("192.168.1.5")
	accept("192.168.1.5")
	accept("127.0.0.1")
	accept("::1")
	if !queue.accepted[2].closed {
		t.Fatal("the third connection from the network was not closed")
	}

	// Closing twice, as net/http may, gives back one place only
	first.Close()
	first.Close()
	accept("192.168.1.7")
	if _, err := listener.Accept(); err != net.ErrClosed {
		t.Fatalf("error = %v, want the listener's own", err)
	}
	if !queue.accepted[6].closed {
		t.Fatal("a second place was given back for one connection")
	}
}

package httpguard

import (
	"net"
	"sync"
	"sync/atomic"
)

// LimitConnections wraps a listener so that the rest of the network can hold no more than limit
// connections at a time; one more is closed at once. Each costs memory the device does not have to
// spare. Connections from the device itself are not counted: its own health checks must always get in.
func LimitConnections(listener net.Listener, limit int) net.Listener {
	return &limitedListener{Listener: listener, limit: int32(limit)}
}

type limitedListener struct {
	net.Listener
	limit int32
	open  atomic.Int32
}

func (l *limitedListener) Accept() (net.Conn, error) {
	for {
		connection, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if address, ok := connection.RemoteAddr().(*net.TCPAddr); ok && address.IP.IsLoopback() {
			return connection, nil
		}
		if l.open.Add(1) > l.limit {
			l.open.Add(-1)
			connection.Close()
			continue
		}
		return &countedConnection{Conn: connection, release: func() { l.open.Add(-1) }}, nil
	}
}

type countedConnection struct {
	net.Conn
	once    sync.Once
	release func()
}

func (c *countedConnection) Close() error {
	c.once.Do(c.release)
	return c.Conn.Close()
}

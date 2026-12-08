package httpserver

import (
	"net"
	"net/http"
	"sync"
)

const maxLocalConnections = 128

// connectionLimit reserves capacity before accepting a socket, so saturated
// connections wait in the OS backlog instead of creating HTTP goroutines.
type connectionLimit struct {
	net.Listener
	slots    chan struct{}
	done     chan struct{}
	close    sync.Once
	closeErr error
	mu       sync.Mutex
	pending  map[*limitedConnection]struct{}
}

func limitConnections(listener net.Listener, limit int) *connectionLimit {
	return &connectionLimit{
		Listener: listener,
		slots:    make(chan struct{}, limit),
		done:     make(chan struct{}),
		pending:  make(map[*limitedConnection]struct{}),
	}
}

func (l *connectionLimit) Accept() (net.Conn, error) {
	select {
	case <-l.done:
		return nil, net.ErrClosed
	case l.slots <- struct{}{}:
	}
	select {
	case <-l.done:
		<-l.slots
		return nil, net.ErrClosed
	default:
	}
	conn, err := l.Listener.Accept()
	if err != nil {
		<-l.slots
		return nil, err
	}
	bounded := &limitedConnection{Conn: conn, listener: l}
	l.mu.Lock()
	select {
	case <-l.done:
		l.mu.Unlock()
		_ = bounded.Close()
		return nil, net.ErrClosed
	default:
		l.pending[bounded] = struct{}{}
		l.mu.Unlock()
		return bounded, nil
	}
}

// After the first request headers have been read, net/http owns the socket's
// drain. Closing the listener only interrupts sockets still awaiting headers.
func (l *connectionLimit) connState(conn net.Conn, state http.ConnState) {
	if state == http.StateActive {
		l.removePending(conn.(*limitedConnection))
	}
}

func (l *connectionLimit) removePending(conn *limitedConnection) {
	l.mu.Lock()
	delete(l.pending, conn)
	l.mu.Unlock()
}

func (l *connectionLimit) Close() error {
	l.close.Do(func() {
		close(l.done)
		l.closeErr = l.Listener.Close()
		l.mu.Lock()
		pending := l.pending
		l.pending = nil
		l.mu.Unlock()
		for conn := range pending {
			_ = conn.Close()
		}
	})
	return l.closeErr
}

type limitedConnection struct {
	net.Conn
	listener *connectionLimit
	close    sync.Once
	closeErr error
}

func (c *limitedConnection) Close() error {
	c.close.Do(func() {
		c.closeErr = c.Conn.Close()
		c.listener.removePending(c)
		<-c.listener.slots
	})
	return c.closeErr
}

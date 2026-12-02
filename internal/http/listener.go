package http

import (
	"net"
	"sync"
)

// limitListener has at most a fixed number of connections open. At the cap it stops accepting, and a
// new connection waits in the kernel's backlog until one closes, or is refused by the kernel when
// the backlog is full. It does what golang.org/x/net/netutil.LimitListener does, without the module.
type limitListener struct {
	net.Listener
	slots     chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

// newLimitListener returns l itself when n is 0 or less, for no cap.
func newLimitListener(l net.Listener, n int) net.Listener {
	if n <= 0 {
		return l
	}

	return &limitListener{Listener: l, slots: make(chan struct{}, n), done: make(chan struct{})}
}

func (l *limitListener) Accept() (net.Conn, error) {
	select {
	case l.slots <- struct{}{}:
	case <-l.done:
		return nil, net.ErrClosed
	}

	conn, err := l.Listener.Accept()
	if err != nil {
		<-l.slots
		return nil, err
	}

	return &limitConn{Conn: conn, release: sync.OnceFunc(func() { <-l.slots })}, nil
}

// Close also ends an Accept that waits for a free slot.
func (l *limitListener) Close() error {
	err := l.Listener.Close()
	l.closeOnce.Do(func() { close(l.done) })

	return err
}

type limitConn struct {
	net.Conn
	release func()
}

func (c *limitConn) Close() error {
	err := c.Conn.Close()
	c.release()

	return err
}

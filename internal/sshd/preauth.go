// SPDX-License-Identifier: AGPL-3.0-or-later

package sshd

import (
	"net"
	"sync"
	"time"

	"charm.land/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// Defaults for connections that have not authenticated yet. Nothing about a
// connection is known before its key is proved, so until then it is bounded by
// how long it may take and by how many may wait at once, from one address and
// overall. A client needs a fraction of a second for the whole handshake.
const (
	DefaultHandshakeTimeout      = 20 * time.Second
	DefaultMaxPreAuthPerSource   = 10
	DefaultMaxPreAuthConnections = 100
)

// preauth counts the connections still in their handshake, per source address
// and in total. A slot is taken when a connection is accepted and given back
// when it authenticates or closes, whichever comes first, so the caps bound
// the connections nobody has identified and never the sessions of people who
// have.
type preauth struct {
	maxPerSource int
	max          int

	mu        sync.Mutex
	perSource map[string]int
	total     int
}

// newPreauth returns a counter admitting maxPerSource waiting connections per
// address and max overall.
func newPreauth(maxPerSource, max int) *preauth {
	if max < 1 {
		max = 1
	}
	if maxPerSource < 1 || maxPerSource > max {
		maxPerSource = max
	}
	return &preauth{maxPerSource: maxPerSource, max: max, perSource: map[string]int{}}
}

// admit takes a slot for source, returning the function that gives it back,
// which is safe to call more than once, or false when either cap is reached.
func (p *preauth) admit(source string) (func(), bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.total >= p.max || p.perSource[source] >= p.maxPerSource {
		return nil, false
	}
	p.total++
	p.perSource[source]++
	var once sync.Once
	return func() { once.Do(func() { p.release(source) }) }, true
}

// release gives one slot of source back.
func (p *preauth) release(source string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.total--
	if p.perSource[source] <= 1 {
		delete(p.perSource, source)
		return
	}
	p.perSource[source]--
}

// waiting reports how many connections hold a slot, for tests.
func (p *preauth) waiting() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.total
}

// preauthRelease is the context key under which a connection keeps the
// function that gives its slot back.
type preauthRelease struct{}

// releasingConn gives its slot back when it closes, however it ends.
type releasingConn struct {
	net.Conn
	release func()
}

// Close closes the connection and gives its slot back.
func (c *releasingConn) Close() error {
	c.release()
	return c.Conn.Close()
}

// admitConn is the listener's ConnCallback: it refuses a connection over
// either cap before a byte of the handshake is read, and otherwise ties the
// slot to the connection's life.
func (s *Server) admitConn(ctx ssh.Context, conn net.Conn) net.Conn {
	source := sourceOf(conn.RemoteAddr())
	release, ok := s.waiting.admit(source)
	if !ok {
		s.log.Warn("refusing an ssh connection over the unauthenticated connection cap",
			"source", source)
		return nil
	}
	ctx.SetValue(preauthRelease{}, release)
	return &releasingConn{Conn: conn, release: release}
}

// serverConfig gives a connection's slot back the moment it authenticates,
// which is the end of what the caps are for.
func (s *Server) serverConfig(ctx ssh.Context) *gossh.ServerConfig {
	return &gossh.ServerConfig{
		AuthLogCallback: func(_ gossh.ConnMetadata, _ string, err error) {
			if err != nil {
				return
			}
			if release, ok := ctx.Value(preauthRelease{}).(func()); ok {
				release()
			}
		},
	}
}

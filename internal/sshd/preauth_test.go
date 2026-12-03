// SPDX-License-Identifier: AGPL-3.0-or-later

package sshd

import (
	"bufio"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// holdUnauthenticated opens a TCP connection that never starts its handshake.
func holdUnauthenticated(t *testing.T, addr string) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dialling: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// greeting reads the server's version line, or reports that the connection
// was closed without one.
func greeting(t *testing.T, conn net.Conn) (string, bool) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", false
	}
	return line, true
}

// closedWithin reports whether the server closes conn within d.
func closedWithin(conn net.Conn, d time.Duration) bool {
	_ = conn.SetReadDeadline(time.Now().Add(d))
	buf := make([]byte, 256)
	for {
		if _, err := conn.Read(buf); err != nil {
			var ne net.Error
			return !errors.As(err, &ne) || !ne.Timeout()
		}
	}
}

// TestAConnectionThatNeverAuthenticatesIsClosedAtTheHandshakeDeadline: a
// connection that never proves a key may not hold its slot for the idle
// timeout.
func TestAConnectionThatNeverAuthenticatesIsClosedAtTheHandshakeDeadline(t *testing.T) {
	addr, _ := newEnrolledListener(t, func(o *Options) { o.HandshakeTimeout = 300 * time.Millisecond })
	conn := holdUnauthenticated(t, addr)
	if line, ok := greeting(t, conn); !ok || !strings.HasPrefix(line, "SSH-2.0-") {
		t.Fatalf("the listener did not greet the connection: %q", line)
	}
	if !closedWithin(conn, 10*time.Second) {
		t.Fatal("a connection that never authenticated outlived the handshake deadline")
	}
}

// TestUnauthenticatedConnectionsFromOneSourceAreCapped: past the cap a new
// connection is closed before it is greeted, and a connection that
// authenticates gives its slot back, so signed-in sessions are never counted.
func TestUnauthenticatedConnectionsFromOneSourceAreCapped(t *testing.T) {
	addr, st := newEnrolledListener(t, func(o *Options) {
		o.MaxPreAuthPerSource = 2
		o.MaxPreAuthConnections = 10
	})
	signer, fingerprint := newSigner(t)
	enrolSigner(t, st, "acme", "alice", fingerprint)

	for i := 0; i < 3; i++ {
		client, err := gossh.Dial("tcp", addr, &gossh.ClientConfig{
			User:            "acme",
			Auth:            []gossh.AuthMethod{gossh.PublicKeys(signer)},
			HostKeyCallback: gossh.InsecureIgnoreHostKey(), // #nosec G106 -- the test generated this host key
			Timeout:         10 * time.Second,
		})
		if err != nil {
			t.Fatalf("authenticated connection %d was refused: %v", i+1, err)
		}
		t.Cleanup(func() { _ = client.Close() })
	}

	held := []net.Conn{holdUnauthenticated(t, addr), holdUnauthenticated(t, addr)}
	for i, conn := range held {
		if _, ok := greeting(t, conn); !ok {
			t.Fatalf("waiting connection %d inside the cap was not greeted", i+1)
		}
	}
	over := holdUnauthenticated(t, addr)
	if line, ok := greeting(t, over); ok {
		t.Fatalf("a connection over the cap was greeted: %q", line)
	}

	_ = held[0].Close()
	deadline := time.Now().Add(10 * time.Second)
	for {
		again := holdUnauthenticated(t, addr)
		if _, ok := greeting(t, again); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("closing a waiting connection never gave its slot back")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestThePreauthCounterHonoursBothCaps(t *testing.T) {
	p := newPreauth(2, 3)
	a1, ok1 := p.admit("a")
	_, ok2 := p.admit("a")
	_, ok3 := p.admit("a")
	_, ok4 := p.admit("b")
	_, ok5 := p.admit("c")
	if !ok1 || !ok2 || ok3 || !ok4 || ok5 {
		t.Fatalf("admissions = %v %v %v %v %v, want true true false true false", ok1, ok2, ok3, ok4, ok5)
	}
	a1()
	a1()
	if got := p.waiting(); got != 2 {
		t.Fatalf("waiting = %d after one release called twice, want 2", got)
	}
	if _, ok := p.admit("c"); !ok {
		t.Fatal("a released slot was not reusable")
	}
}

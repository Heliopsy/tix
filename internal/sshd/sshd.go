// SPDX-License-Identifier: AGPL-3.0-or-later

// Package sshd serves the terminal interface over SSH, giving every key
// fingerprint its own ephemeral tenant.
package sshd

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"charm.land/ssh"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/config"
	"github.com/heliopsy/tix/internal/connections"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/ratelimit"
	"github.com/heliopsy/tix/internal/server"
	"github.com/heliopsy/tix/internal/store"
)

// DefaultAddr is the loopback address and port the listener takes by default.
// Port 22 is a deployment concern: put a redirector in front, rather than
// giving this process the privilege to bind it.
const DefaultAddr = "127.0.0.1:2222"

// Defaults for the limits that keep a public listener from becoming an
// availability problem.
const (
	DefaultTenantTTL    = 6 * time.Hour
	DefaultReapInterval = 10 * time.Minute
	DefaultMaxTenants   = 200
	DefaultMaxTasks     = 200
	DefaultLeaseTTL     = 2 * time.Minute
	DefaultRatePerHour  = 60
	DefaultRateBurst    = 5
	DefaultIdleTimeout  = 30 * time.Minute
)

// Keepalive defaults. An idle timeout closes a session nobody is typing at; it
// says nothing about a session whose client has gone, which holds its slot and
// any lease it was carrying until the idle timeout finally expires. Half a
// minute between requests and three unanswered ones notice that in about two
// minutes, which is the length of a seeded lease rather than the length of the
// idle timeout: on a demo whose argument is that a lease returns work when a
// worker dies, a zombie session sitting on a claim is the wrong demonstration.
const (
	DefaultKeepaliveInterval  = 30 * time.Second
	DefaultKeepaliveMaxMissed = 3
)

// Defaults for the caps on live sessions. The rate limiter counts connections
// per hour from one address; neither it nor the tenant cap stops one key from
// holding many sessions at once, each a program with its own subscription.
const (
	DefaultMaxSessionsPerKey = 3
	DefaultMaxSessions       = 100
)

// Options configure the SSH listener.
type Options struct {
	// Service is the tenant-agnostic service every session calls through. It
	// takes its tenant from the actor in each call's context, never from
	// shared state, which is what lets one instance serve many tenants.
	Service core.Service
	// Store provisions and reaps the ephemeral tenants, which is work no
	// tenant-scoped service method can do.
	Store store.Store
	Clock clock.Clock

	Addr        string
	HostKeyPath string
	// AllowInsecure permits binding a non-loopback address, which is the same
	// explicit choice tix serve demands before it faces a network.
	AllowInsecure bool

	// TrustedProxies lists the L4 proxies, as IPs or CIDR blocks, whose PROXY
	// protocol header names the real client. Any peer can send such a header,
	// so an empty list, the default, reads none from anybody and every address
	// this listener reports is the one the transport gives it.
	TrustedProxies []string

	// Demo opts in to sandbox provisioning: any key is accepted and given an
	// ephemeral tenant of its own. Without it the listener serves enrolled
	// keys only, because handing a tenant to a stranger is a choice somebody
	// must make deliberately rather than inherit from a default.
	Demo bool

	// TenantTTL is how long a sandbox survives without a visit. It slides on
	// every connection, so a returning visitor keeps their board.
	TenantTTL    time.Duration
	ReapInterval time.Duration
	// MaxTenants caps live sandboxes. Reaching it refuses a new fingerprint;
	// it never evicts an existing sandbox to make room.
	MaxTenants int
	MaxTasks   int
	LeaseTTL   time.Duration

	RatePerHour int
	RateBurst   int
	// IdleTimeout closes a session nobody is typing at. It is measured from
	// the last key the interface saw, never from traffic, so the keepalive
	// below cannot hold an abandoned session open forever.
	IdleTimeout time.Duration
	// KeepaliveInterval is the gap between liveness requests, and
	// KeepaliveMaxMissed how many may go unanswered before the connection is
	// dropped.
	KeepaliveInterval  time.Duration
	KeepaliveMaxMissed int

	// MaxSessionsPerKey caps the sessions one key holds at once, MaxSessions
	// the listener as a whole.
	MaxSessionsPerKey int
	MaxSessions       int

	// HandshakeTimeout bounds a connection from accept to authentication,
	// and MaxPreAuthPerSource and MaxPreAuthConnections cap how many
	// connections may be in that state at once, from one address and in all.
	HandshakeTimeout      time.Duration
	MaxPreAuthPerSource   int
	MaxPreAuthConnections int

	// Connections is the registry this listener records its sessions in, so
	// an administrator can see and end them. Left nil it is the process-wide
	// one, which is the same registry the event stream feeds: a connection
	// lives in one process, so one process has one registry.
	Connections *connections.Registry

	// Commands runs the tix commands a session names, in-process and as the
	// session's actor. Left nil the listener hosts interfaces only, and a
	// demo listener refuses commands whatever is set here.
	Commands CommandRunner
	// CommandWords are the first words of every command the command line
	// knows, hosted or not. A session leading with one is answered as a
	// command, so `ssh host login` is refused as a command this listener
	// does not run rather than tried as a project key.
	CommandWords []string
	// CommandTimeout bounds one hosted command, and MaxInputBytes the
	// standard input it may read.
	CommandTimeout time.Duration
	MaxInputBytes  int64
	// WriteStallTimeout stops a command whose client has not taken a byte of
	// its output for that long, and RecheckInterval is how often a running
	// command's key is resolved again.
	WriteStallTimeout time.Duration
	RecheckInterval   time.Duration

	TimeStyle output.TimeStyle
	Logger    *slog.Logger
}

// Server is the SSH listener and the background reaper behind it.
type Server struct {
	opts     Options
	ssh      *ssh.Server
	listener net.Listener
	limiter  *ratelimit.Limiter
	live     *gate
	waiting  *preauth
	verifier *auth.PublicKeyVerifier
	// standing resolves a key again without recording a use, for a running
	// command's recheck. It is nil in demo mode, which runs no commands.
	standing func(ctx context.Context, fingerprint string) (*core.Actor, error)
	proxies  *auth.ProxyPolicy
	log      *slog.Logger
}

// New validates the options, loads or creates the host key and returns the
// server. It binds nothing; call Listen for that.
func New(o Options) (*Server, error) {
	if o.Service == nil {
		return nil, core.Invalid("the ssh listener needs a service")
	}
	if o.Store == nil {
		return nil, core.Invalid("the ssh listener needs a store")
	}
	o = o.withDefaults()
	if err := server.CheckBindSafety(o.Addr, false, o.AllowInsecure); err != nil {
		return nil, err
	}
	signer, err := hostKey(o.HostKeyPath, o.Logger)
	if err != nil {
		return nil, err
	}
	proxies, err := auth.NewProxyPolicy(o.TrustedProxies)
	if err != nil {
		return nil, err
	}

	s := &Server{
		opts:    o,
		log:     o.Logger,
		limiter: ratelimit.New(o.Clock, rateInterval(o.RatePerHour), o.RateBurst, o.MaxTenants*4),
		live:    newGate(o.MaxSessionsPerKey, o.MaxSessions),
		waiting: newPreauth(o.MaxPreAuthPerSource, o.MaxPreAuthConnections),
		proxies: proxies,
	}
	lookup := s.lookup()
	s.verifier = auth.NewPublicKeyVerifier(lookup)
	if e, ok := lookup.(*enrolled); ok {
		s.standing = e.resolve
	}
	s.ssh = &ssh.Server{
		Addr:        o.Addr,
		Handler:     s.handle,
		HostSigners: []ssh.Signer{signer},
		// This deadline bounds a connection that has not opened a session
		// yet, where there is no interface to ask about idleness. Once a
		// session is running it is refreshed by every byte either side
		// sends, keepalives included, so the session's own idleness is
		// decided by the watchdog in keepalive.go instead.
		IdleTimeout: o.IdleTimeout,
		// A connection that has not authenticated within this is closed,
		// whatever it sends: the idle timeout above is refreshed by any
		// byte, so on its own it let a trickle hold a connection for its
		// whole length.
		HandshakeTimeout:     o.HandshakeTimeout,
		ConnCallback:         s.admitConn,
		ServerConfigCallback: s.serverConfig,
		// A public key is the only credential. Declaring this handler and no
		// other is what refuses a password, a keyboard-interactive exchange
		// and an authentication offering nothing at all. Which keys are
		// admitted is decided later, by the lookup, so a refusal is reported
		// to the client rather than swallowed by the handshake.
		//
		// The rate limit is charged once per connection, not once per key
		// the client offers, and a throttled connection is let through
		// authentication so handle can tell the client why it is refused:
		// a refusal here reads "Permission denied (publickey)", which is
		// what an unknown key sees too. Nothing runs before handle checks.
		PublicKeyHandler: func(ctx ssh.Context, _ ssh.PublicKey) bool {
			s.throttle(ctx)
			return true
		},
	}
	return s, nil
}

// lookup returns the identity resolution this listener's mode calls for.
func (s *Server) lookup() auth.PublicKeyLookup {
	o := s.opts
	if !o.Demo {
		return &enrolled{store: o.Store, clk: o.Clock, log: o.Logger}
	}
	return &provisioner{
		store:      o.Store,
		service:    o.Service,
		clk:        o.Clock,
		maxTenants: o.MaxTenants,
		leaseTTL:   o.LeaseTTL,
		tenantTTL:  o.TenantTTL,
	}
}

// withDefaults fills every unset limit with its default.
func (o Options) withDefaults() Options {
	if o.Clock == nil {
		o.Clock = clock.New()
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Connections == nil {
		o.Connections = connections.Default
	}
	if o.Addr == "" {
		o.Addr = DefaultAddr
	}
	if o.TenantTTL <= 0 {
		o.TenantTTL = DefaultTenantTTL
	}
	if o.ReapInterval <= 0 {
		o.ReapInterval = DefaultReapInterval
	}
	if o.MaxTenants <= 0 {
		o.MaxTenants = DefaultMaxTenants
	}
	if o.MaxTasks <= 0 {
		o.MaxTasks = DefaultMaxTasks
	}
	if o.LeaseTTL <= 0 {
		o.LeaseTTL = DefaultLeaseTTL
	}
	if o.RatePerHour <= 0 {
		o.RatePerHour = DefaultRatePerHour
	}
	if o.RateBurst <= 0 {
		o.RateBurst = DefaultRateBurst
	}
	if o.IdleTimeout <= 0 {
		o.IdleTimeout = DefaultIdleTimeout
	}
	if o.KeepaliveInterval <= 0 {
		o.KeepaliveInterval = DefaultKeepaliveInterval
	}
	if o.KeepaliveMaxMissed <= 0 {
		o.KeepaliveMaxMissed = DefaultKeepaliveMaxMissed
	}
	if o.MaxSessions <= 0 {
		o.MaxSessions = DefaultMaxSessions
	}
	if o.MaxSessionsPerKey <= 0 {
		o.MaxSessionsPerKey = DefaultMaxSessionsPerKey
	}
	if o.CommandTimeout <= 0 {
		o.CommandTimeout = DefaultCommandTimeout
	}
	if o.WriteStallTimeout <= 0 {
		o.WriteStallTimeout = DefaultWriteStallTimeout
	}
	if o.RecheckInterval <= 0 {
		o.RecheckInterval = DefaultRecheckInterval
	}
	if o.MaxInputBytes <= 0 {
		o.MaxInputBytes = config.DefaultMaxImportBytes
	}
	if o.HandshakeTimeout <= 0 {
		o.HandshakeTimeout = DefaultHandshakeTimeout
	}
	if o.MaxPreAuthConnections <= 0 {
		o.MaxPreAuthConnections = DefaultMaxPreAuthConnections
	}
	if o.MaxPreAuthPerSource <= 0 {
		o.MaxPreAuthPerSource = DefaultMaxPreAuthPerSource
	}
	if o.MaxSessionsPerKey > o.MaxSessions {
		o.MaxSessionsPerKey = o.MaxSessions
	}
	return o
}

// rateInterval converts a per-hour allowance into the gap between refills.
func rateInterval(perHour int) time.Duration {
	if perHour <= 0 {
		return time.Hour
	}
	return time.Hour / time.Duration(perHour)
}

// Listen binds the configured address so it is reachable before Serve runs.
func (s *Server) Listen() error {
	if s.listener != nil {
		return nil
	}
	ln, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		return core.Internal("listening on %q: %v", s.opts.Addr, err)
	}
	s.listener = ln
	// Wrapping only when a proxy is configured is what keeps the default
	// byte-for-byte what it was: with no trusted proxy nothing is read from a
	// connection before the SSH transport gets it.
	if !s.proxies.Empty() {
		s.listener = &proxyListener{
			Listener: ln,
			policy:   s.proxies,
			timeout:  min(s.opts.IdleTimeout, s.opts.HandshakeTimeout),
			log:      s.log,
		}
	}
	return nil
}

// Addr reports the bound address, which is empty before Listen.
func (s *Server) Addr() string {
	if s.listener == nil {
		return ""
	}
	return s.listener.Addr().String()
}

// Serve accepts connections and runs the reaper until ctx is cancelled.
func (s *Server) Serve(ctx context.Context) error {
	if err := s.Listen(); err != nil {
		return err
	}
	go s.reap(ctx)

	done := make(chan error, 1)
	go func() { done <- s.ssh.Serve(s.listener) }()

	select {
	case err := <-done:
		s.waitForHeaderParses()
		if errors.Is(err, ssh.ErrServerClosed) || errors.Is(err, net.ErrClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		_ = s.Close()
		// Drained so Serve cannot outlive this call. The error it reports is
		// the closed listener the Close above caused, which is this path
		// working rather than failing.
		<-done //nolint:errcheck // the value is the closed listener the Close above caused
		s.waitForHeaderParses()
		return nil
	}
}

// waitForHeaderParses blocks until no goroutine started by the proxy protocol
// listener is still running.
//
// Serve owes its caller more than a stopped accept loop. Those goroutines hold
// the server's logger, and a shutdown is what makes them log: closing the
// listener breaks the read a parse is blocked on, and the parse logs the
// refusal as it unwinds. A caller that takes the logger's writer back the
// moment Serve returns, which any test writing to a buffer does, is then
// racing a write it has no way to see coming.
//
// It is placed after the accept loop has stopped in both paths, which is the
// only point where waiting is correct: see the listener's wait method.
func (s *Server) waitForHeaderParses() {
	if pl, ok := s.listener.(*proxyListener); ok {
		pl.wait()
	}
}

// Close stops the listener.
//
// The bound listener is closed here as well as through the SSH server, because
// the SSH server only knows a listener once its Serve has registered it. A
// Close landing before that, which a signal right after the bind does, used to
// close nothing, and the Serve that registered afterwards accepted forever.
func (s *Server) Close() error {
	err := s.ssh.Close()
	if s.listener != nil {
		if lerr := s.listener.Close(); lerr != nil && !errors.Is(lerr, net.ErrClosed) && err == nil {
			err = lerr
		}
	}
	return err
}

// sourceOf reduces a remote address to the host the limit counts against, so
// a client reconnecting from a fresh ephemeral port is still the same source.
func sourceOf(addr net.Addr) string {
	if addr == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return addr.String()
	}
	return host
}

// sessionCtx is the context every call a terminal session makes runs in:
// its actor, the terminal source, and the ssh channel with the key the session
// signed in with and the address it came from.
func sessionCtx(sess ssh.Session, actor *core.Actor) context.Context {
	ctx := core.WithSource(core.WithActor(sess.Context(), actor), core.SourceTUI)
	return core.WithVia(ctx, core.Via{
		Kind:           core.ViaSSH,
		KeyFingerprint: auth.Fingerprint(sess.PublicKey()),
		ClientAddr:     sourceOf(sess.RemoteAddr()),
	})
}

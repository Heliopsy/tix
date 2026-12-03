// SPDX-License-Identifier: AGPL-3.0-or-later

package sshd

import (
	"errors"
	"fmt"
	"io"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	bm "charm.land/wish/v2/bubbletea"
	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/capability"
	"github.com/heliopsy/tix/internal/connections"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/tui"
)

// channel is what one session channel owns. A client may open several
// channels on one connection, and the ssh context is the connection's, so
// nothing a channel owns is kept there: a value set on it by one channel was
// read, and given back, by another.
type channel struct {
	actor  *core.Actor
	launch launch
	// handle is the live connection registration, given back when handle
	// returns, which is the one place that brackets the whole channel.
	handle *connections.Handle
	// notice is the farewell line, printed once the interface has given the
	// terminal back.
	notice string
	// done is closed when the channel is over, which is what ends its
	// keepalive watchdog.
	done chan struct{}
}

// register records the channel as a live connection.
func (s *Server) register(sess ssh.Session, ch *channel, end func(reason string) error) {
	ch.handle = s.opts.Connections.Register(connections.Entry{
		Surface:     core.ConnectionSSH,
		TenantID:    ch.actor.TenantID,
		ActorID:     ch.actor.ID,
		ActorHandle: ch.actor.Handle,
		Remote:      sourceOf(sess.RemoteAddr()),
		Fingerprint: auth.Fingerprint(sess.PublicKey()),
	}, end)
}

// unregister gives the channel's registration back, if it made one.
func (ch *channel) unregister() {
	if ch.handle != nil {
		ch.handle.Unregister()
	}
}

// handle serves one connection: the wish middleware owns the terminal, the
// program handler owns the interface.
//
// The order here is what keeps two properties at once. The listener's capacity
// is checked before the key is looked up, so a full listener refuses every key
// with one message and a refusal says nothing about whether this key had been
// seen before. The slot itself is taken after the lookup, so a key nobody
// enrolled never occupies capacity an enrolled key then cannot get.
func (s *Server) handle(sess ssh.Session) {
	key := sess.PublicKey()
	if key == nil {
		fatalf(sess, "tix needs a public key to know who you are; ssh with a key, not a password")
		return
	}
	if wait := throttled(sess.Context()); wait > 0 {
		s.log.Warn("refusing an ssh session over the rate limit", "reason", auth.RefusedSSHRateLimited,
			"source", sourceOf(sess.RemoteAddr()), "retry_after", wait.String())
		fatalf(sess, "%s", throttleMessage(wait))
		return
	}
	fingerprint := auth.Fingerprint(key)
	if err := s.live.reserve(fingerprint); err != nil {
		s.log.Warn("refusing an ssh session over the concurrency cap", "reason", auth.RefusedSSHCapacity,
			"source", sourceOf(sess.RemoteAddr()), "error", err.Error())
		fatalf(sess, "%s", message(err))
		return
	}
	verifyCtx, note := auth.WithRefusalNote(sess.Context())
	actor, err := s.verifier.Verify(verifyCtx, key)
	if err != nil {
		s.live.cancel(fingerprint)
		refusal, _ := note.Get()
		s.log.Warn("refusing an ssh session", "reason", refusal.Reason,
			"fingerprint", fingerprint,
			"source", sourceOf(sess.RemoteAddr()),
			"error", err.Error())
		fatalf(sess, "%s", message(err))
		return
	}
	if err := s.live.acquire(fingerprint); err != nil {
		s.log.Warn("refusing an ssh session over the concurrency cap", "reason", auth.RefusedSSHCapacity,
			"source", sourceOf(sess.RemoteAddr()), "error", err.Error())
		fatalf(sess, "%s", message(err))
		return
	}
	defer s.live.release(fingerprint)
	// The second factor is asked for here, after the key is proved and
	// before anything builds the interface. It cannot move later: the
	// program handler below paints the tenant's board, and a question asked
	// after that guards nothing.
	command := s.isCommand(sess.Command())
	if err := s.proveSecondFactor(sess, actor, command); err != nil {
		s.log.Warn("refusing an ssh session that did not prove its second factor",
			"reason", secondFactorReason(err),
			"fingerprint", fingerprint,
			"source", sourceOf(sess.RemoteAddr()),
			"error", err.Error())
		fatalf(sess, "%s", message(err))
		return
	}
	// The command is read after the second factor, as it always was: a
	// refusal naming what the listener hosts is still not for a stranger.
	// Only its first word was looked at before, to know which way the factor
	// is asked for.
	ch := &channel{actor: actor, done: make(chan struct{})}
	// The registration is made once the channel is running and given back
	// here: these run when the channel is genuinely over, however it ended.
	defer close(ch.done)
	defer ch.unregister()
	if command {
		s.runCommand(sess, ch, sess.Command())
		return
	}
	l, err := s.route(sess.Command())
	if err != nil {
		fatalf(sess, "%s", err.Error())
		return
	}
	ch.launch = l
	if l.iface == "watch" {
		s.stream(sess, ch, l.watch)
		return
	}
	bm.MiddlewareWithProgramHandler(func(sess ssh.Session) *tea.Program {
		return s.program(sess, ch)
	})(func(sess ssh.Session) { s.farewell(sess, ch) })(sess)
}

// program returns the interface bound to this session's streams, running as
// the actor handle resolved before the slot was taken.
//
// Every value it builds is per connection: the context carrying the actor, the
// capped service and the model. Nothing is shared between sessions but the
// service and the store beneath them, and both take their tenant from the
// context they are handed, so two sessions cannot reach each other's data.
func (s *Server) program(sess ssh.Session, ch *channel) *tea.Program {
	actor, l := ch.actor, ch.launch

	ctx := sessionCtx(sess, actor)
	// The actor the interface is offered views for carries the service's
	// report of global admin standing, which no scope on a key login holds.
	actor = tui.WithStanding(ctx, s.opts.Service, actor)
	pty, _, hasPty := sess.Pty()
	environ := withTerm(sess.Environ(), pty.Term, hasPty)
	color := colorFor(environ)
	profile := tui.NewProfile(environ)
	act := &activity{}
	act.touch(s.opts.Clock.Now())
	model := tui.New(tui.Config{
		Service: capped{Service: s.opts.Service, limit: s.opts.MaxTasks},
		Context: ctx,
		Actor:   actor,
		// What this session is offered is its actor's authority and nothing
		// else. A sandbox visitor and an enrolled member reach this line the
		// same way, so the set is resolved here rather than per surface.
		Access:  capability.TUIAccess(actor),
		Environ: environ,
		Color:   &color,
		Profile: profile,
		Project: l.project,
		Start:   l.start,
		// The username picked the tenant, so the tenant view answers a
		// choice of another with the ssh command that opens it.
		OverSSH: true,
		// The listener cannot reach the client's files, so the transfer view
		// names the command that moves them through standard input and
		// output. The host is the one name a server cannot know it is
		// reached by, so it stays a placeholder.
		SSHCommand: "ssh " + printableUser(sess.User()) + "@HOST",
		TimeStyle:  output.ForCaller(ctx, s.opts.Service, s.opts.TimeStyle),
		Now:        s.opts.Clock.Now,
	})
	ch.notice = s.notice()
	// An administrator listing connections sees this session from now until
	// handle gives the registration back. Closing it writes the reason first,
	// so somebody cut off mid-edit is told why rather than simply dropped.
	s.register(sess, ch, func(reason string) error {
		if reason != "" {
			_, _ = io.WriteString(sess.Stderr(), "\r\n"+reason+"\r\n")
		}
		return sess.Close()
	})

	// The profile is the one this session's own terminal declared, and it is
	// handed to bubbletea as well as to the interface so the styles a frame is
	// built from and the writer it leaves through agree. No floor is forced on
	// it: a floor would raise a 16-colour or a colourless client to a depth it
	// never claimed.
	opts := append([]tea.ProgramOption{
		tea.WithContext(sess.Context()),
	}, append(bm.MakeOptions(sess), tea.WithColorProfile(profile))...)
	program := tea.NewProgram(watched{Model: model, act: act, clk: s.opts.Clock}, opts...)
	go s.watch(sess, program.Quit, act, ch.actor, ch.done)
	return program
}

// notice is the line a session leaves behind, or the empty string for a
// session that has nothing to say.
//
// A sandbox says one thing its owner cannot learn anywhere else: the board
// they were just working on is on a timer. A hosted session is somebody's real
// board, nothing is being deleted, and every other fact about it was on screen
// the whole time, so it ends without comment. A line printed on every
// disconnect that carries nothing is noise, and noise is how a real notice
// stops being read.
func (s *Server) notice() string {
	if !s.opts.Demo {
		return ""
	}
	return fmt.Sprintf(
		"This was a demo sandbox owned by your ssh key. Reconnect with the same key to find it as you left it; "+
			"it is deleted after %s without a visit.\r\n", short(s.opts.TenantTTL))
}

// farewell prints the session's notice once the alternate screen is gone,
// which is the one moment a line is certain to be read rather than painted
// over.
func (s *Server) farewell(sess ssh.Session, ch *channel) {
	if ch.notice == "" {
		return
	}
	_, _ = fmt.Fprint(sess, ch.notice)
}

// fatalf reports a refusal to the client and closes the session.
func fatalf(sess ssh.Session, format string, args ...any) {
	_, _ = fmt.Fprintf(sess.Stderr(), "tix: "+format+"\r\n", args...)
	_ = sess.Exit(1)
	_ = sess.Close()
}

// message renders an error for a stranger, who is owed the reason a listener
// refused them but not the shape of what is behind it.
func message(err error) string {
	var e *core.Error
	if errors.As(err, &e) && e.Kind != core.KindInternal {
		return e.Message
	}
	return "tix could not open a session for you; try again shortly"
}

// withTerm adds the terminal type a pseudo-terminal request carried.
//
// The ssh package leaves it out of the session environment, so it is appended
// here, last, which is where a pseudo-terminal request has always put it and
// what makes it win over a terminal type the client set with an env request.
// A session that allocated no pseudo-terminal named no terminal.
func withTerm(environ []string, term string, pty bool) []string {
	if !pty {
		return environ
	}
	return append(environ, "TERM="+term)
}

// colorFor decides whether a session is drawn in colour, from what the client
// itself said.
//
// The interface's own probe ends in a character-device test, which a network
// stream can never pass, so the answer over SSH has to be worked out rather
// than measured. The rest of that probe still applies and is applied here:
// either NO_COLOR spelling opts out, and a dumb terminal opts out. What
// replaces the device test is the terminal type: a session that named no
// terminal is not assumed to take ANSI, since nothing is left to catch it if
// the assumption is wrong. A pseudo-terminal request always carries a terminal
// type, and the session appends it last, so it wins over anything the client
// set with an env request.
func colorFor(environ []string) bool {
	for _, name := range []string{tui.EnvNoColor, tui.EnvTixNoColor} {
		if value := lookupEnv(environ, name); value != "" {
			return false
		}
	}
	switch term := lookupEnv(environ, "TERM"); term {
	case "", "dumb":
		return false
	default:
		return true
	}
}

// lookupEnv returns the last value of name in an environ slice, which is the
// one the interface would read.
func lookupEnv(environ []string, name string) string {
	prefix := name + "="
	for i := len(environ) - 1; i >= 0; i-- {
		if value, ok := strings.CutPrefix(environ[i], prefix); ok {
			return value
		}
	}
	return ""
}

// printableUser is the username a session offered, when it is plainly one,
// and the neutral user otherwise. A demo listener ignores the username, so it
// can carry anything a client cares to send, and it is drawn on screen.
func printableUser(name string) string {
	if name == "" || len(name) > 64 {
		return NeutralUser
	}
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("-_.", r)
		if !ok {
			return NeutralUser
		}
	}
	return name
}

// secondFactorReason names a refused second factor for the log.
func secondFactorReason(err error) string {
	if core.IsTOTPLocked(err) {
		return auth.RefusedTOTPLocked
	}
	return auth.RefusedSSHSecondFactor
}

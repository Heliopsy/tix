// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/config"
	"github.com/heliopsy/tix/internal/connect"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/memlimit"
	"github.com/heliopsy/tix/internal/server"
	"github.com/heliopsy/tix/internal/serving"
	"github.com/heliopsy/tix/internal/sshd"
	"github.com/spf13/cobra"
)

// serveOptions are the flags that only the serve command takes.
type serveOptions struct {
	listen          string
	certFile        string
	keyFile         string
	insecure        bool
	maxBody         int64
	requestTimeout  time.Duration
	shutdownTimeout time.Duration
	sweepInterval   time.Duration
	pruneInterval   time.Duration
	disableSweep    bool
	disableDispatch bool
	disablePrune    bool
	disableRegistry bool
	heartbeat       time.Duration

	sshListen      string
	sshHostKey     string
	sshAllowPublic bool
	sshIdleTimeout time.Duration

	artifactMaxBytes int64
	artifactTypes    []string

	sessionTTL         time.Duration
	sessionIdleTimeout time.Duration
	sessionRememberTTL time.Duration
	sessionMax         time.Duration
	sessionRememberMax time.Duration
}

// serveConfigFlags are the serve flags that set a configuration key, each
// only when typed, so a flag nobody gave never outranks the file or
// environment.
func serveConfigFlags(cmd *cobra.Command) map[string]string {
	out := map[string]string{}
	f := cmd.Flags()
	if f.Changed("artifact-max-bytes") {
		n, _ := f.GetInt64("artifact-max-bytes")
		out["artifacts.max_bytes"] = strconv.FormatInt(n, 10)
	}
	if f.Changed("artifact-allowed-types") {
		types, _ := f.GetStringSlice("artifact-allowed-types")
		out["artifacts.allowed_types"] = strings.Join(types, ",")
	}
	for flag, key := range map[string]string{
		"signup": "auth.signup.mode", "signup-tenant": "auth.signup.tenant", "signup-role": "auth.signup.role",
	} {
		if f.Changed(flag) {
			v, _ := f.GetString(flag)
			out[key] = v
		}
	}
	if f.Changed("signup-domains") {
		domains, _ := f.GetStringSlice("signup-domains")
		out["auth.signup.domains"] = strings.Join(domains, ",")
	}
	for flag, key := range map[string]string{
		"session-ttl": "session.ttl", "session-idle-timeout": "session.idle_timeout",
		"session-remember-ttl": "session.remember_ttl", "session-max-lifetime": "session.max_lifetime",
		"session-remember-max-lifetime": "session.remember_max_lifetime",
	} {
		if f.Changed(flag) {
			d, _ := f.GetDuration(flag)
			out[key] = d.String()
		}
	}
	return out
}

// fromConfig lays the resolved configuration under the flags: server.listen is
// a key, and a flag is the layer above every other one. A flag nobody gave
// carries its declared default, which would otherwise silently outrank every
// other layer, so only a flag the operator actually typed is read.
//
// The four SSH flags are deliberately absent. `tix serve` turns its listener
// on with --ssh-listen alone, so no lower layer may open that port here.
func (o serveOptions) fromConfig(cmd *cobra.Command, cfg config.Server) serveOptions {
	if !cmd.Flags().Changed("listen") {
		o.listen = cfg.Listen
	}
	return o
}

// newServeCmd builds the command that serves the HTTP API.
func newServeCmd(g *globals) *cobra.Command {
	var o serveOptions
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the tix HTTP API",
		Long: "Serve the tix HTTP API, the browser interface and, with --ssh-listen, the " +
			"terminal interface over SSH.\n\n" +
			"The SSH listener shares the process, database and shutdown with the lease " +
			"sweeper, webhook dispatcher and retention pruner, and a change made over " +
			"either surface is immediately visible to the other.\n\n" +
			"--ssh-listen is empty by default, and nothing else turns the listener on. It " +
			"serves the keys enrolled with `tix user key add`; the sandbox mode `tix ssh " +
			"--demo` offers is not available here, because this process serves real work.",
		Example: "  tix serve --db /var/lib/tix/tix.db\n" +
			"  tix serve --db /var/lib/tix/tix.db --ssh-listen 127.0.0.1:2222",
		GroupID: "admin",
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return runServe(cmd, g, o) },
	}

	f := cmd.Flags()
	f.StringVar(&o.listen, "listen", serving.Defaults().Listen, "address to listen on")
	f.StringVar(&o.certFile, "tls-cert", "", "path to the tls certificate")
	f.StringVar(&o.keyFile, "tls-key", "", "path to the tls key")
	f.BoolVar(&o.insecure, "insecure-no-tls", false,
		"allow binding a non-loopback address without tls")
	f.Int64Var(&o.maxBody, "max-body-bytes", 0,
		"maximum request body size; artifact uploads take enough more to carry artifacts.max_bytes")
	f.Int64Var(&o.artifactMaxBytes, "artifact-max-bytes", core.DefaultArtifactMaxBytes,
		"largest artifact blob accepted, in bytes (artifacts.max_bytes); a tenant may only lower it")
	f.DurationVar(&o.sessionTTL, "session-ttl", core.DefaultSessionTTL.D(),
		"how long a sign-in lasts, renewed by each use (session.ttl); a tenant may only shorten it")
	f.DurationVar(&o.sessionIdleTimeout, "session-idle-timeout", 0,
		"end sessions unused this long, 0 for never (session.idle_timeout); a tenant may only shorten it")
	f.DurationVar(&o.sessionRememberTTL, "session-remember-ttl", core.DefaultSessionRememberTTL.D(),
		"how long a keep me signed in sign-in lasts, 0 to stop offering it (session.remember_ttl)")
	f.DurationVar(&o.sessionMax, "session-max-lifetime", core.DefaultSessionMaxLifetime.D(),
		"how long after sign-in use may keep a session alive, 0 to end it session-ttl after sign-in "+
			"(session.max_lifetime)")
	f.DurationVar(&o.sessionRememberMax, "session-remember-max-lifetime",
		core.DefaultSessionRememberMaxLifetime.D(),
		"how long after sign-in use may keep a keep me signed in session alive (session.remember_max_lifetime)")
	f.StringSliceVar(&o.artifactTypes, "artifact-allowed-types", core.DefaultArtifactTypes,
		"media types and patterns such as image/* an artifact blob may carry (artifacts.allowed_types)")
	f.String("signup", string(core.SignUpOff),
		"let people create their own accounts: off, open or domains (auth.signup.mode)")
	f.String("signup-tenant", "", "the key of the one tenant sign-up accounts join (auth.signup.tenant)")
	f.String("signup-role", string(core.RoleViewer),
		"the role sign-up accounts get, viewer or member (auth.signup.role)")
	f.StringSlice("signup-domains", nil,
		"the only address domains --signup domains accepts, matched exactly (auth.signup.domains)")
	f.DurationVar(&o.requestTimeout, "request-timeout", 0, "per-request timeout")
	f.DurationVar(&o.shutdownTimeout, "shutdown-timeout", 0,
		"how long shutdown waits for in-flight requests")
	f.DurationVar(&o.sweepInterval, "sweep-interval", serving.DefaultSweepInterval,
		"how often expired leases are swept")
	f.DurationVar(&o.pruneInterval, "prune-interval", serving.DefaultPruneInterval,
		"how often retention pruning runs")
	f.BoolVar(&o.disableSweep, "no-lease-sweeper", false, "disable the lease sweeper")
	f.BoolVar(&o.disableDispatch, "no-webhook-dispatcher", false, "disable the webhook dispatcher")
	f.BoolVar(&o.disablePrune, "no-retention-pruner", false, "disable the retention pruner")
	f.BoolVar(&o.disableRegistry, "no-registry", false,
		"do not register this process, which hides it from tix status")
	f.DurationVar(&o.heartbeat, "heartbeat-interval", core.ServerHeartbeatInterval,
		"how often this process refreshes its registration")
	f.StringVar(&o.sshListen, "ssh-listen", "",
		"address to serve the terminal interface over ssh on (default: no ssh listener)")
	f.StringVar(&o.sshHostKey, "ssh-host-key", "",
		"path to the persisted ssh host key, generated on first run (default: beside the database)")
	f.BoolVar(&o.sshAllowPublic, "ssh-allow-public", false,
		"allow binding a non-loopback ssh address, which puts the listener on the network")
	f.DurationVar(&o.sshIdleTimeout, "ssh-idle-timeout", sshd.DefaultIdleTimeout,
		"how long an ssh session may sit idle before it is closed, which bounds a revoked key")
	return cmd
}

// runServe opens the configured target and serves it until a signal arrives.
func runServe(cmd *cobra.Command, g *globals, o serveOptions) error {
	if !o.disableDispatch {
		g.drainMode = connect.DrainModeServer
	}
	g.serving = true
	g.configFlags = serveConfigFlags(cmd)
	conn, _, err := g.dial(cmd)
	if err != nil {
		return err
	}
	if conn.Info.Target.Mode != connect.ModeLocal {
		return core.Invalid("serve needs a local database target, not %q", conn.Info.Target.URL)
	}
	resolved, err := g.resolve()
	if err != nil {
		return err
	}
	o = o.fromConfig(cmd, resolved.Config.Server)
	log, err := g.logger(cmd)
	if err != nil {
		return err
	}
	applyMemoryLimit(log)
	sshListener, err := buildServeSSH(conn, g, o, resolved.Config.SSH.TrustedProxies, log)
	if err != nil {
		return err
	}

	srv, err := serving.Build(conn, resolved, serving.Params{
		Listen:          o.listen,
		CertFile:        o.certFile,
		KeyFile:         o.keyFile,
		Insecure:        o.insecure,
		MaxBodyBytes:    o.maxBody,
		RequestTimeout:  o.requestTimeout,
		ShutdownTimeout: o.shutdownTimeout,
		SweepInterval:   o.sweepInterval,
		PruneInterval:   o.pruneInterval,
		DisableSweep:    o.disableSweep,
		DisableDispatch: o.disableDispatch,
		DisablePrune:    o.disablePrune,
		DisableRegistry: o.disableRegistry,
		Heartbeat:       o.heartbeat,
		SSHListen:       o.sshListen,
		SSH:             sshListener,
		Logger:          log,
		Clock:           clock.New(),
	})
	if err != nil {
		return err
	}
	return serveUntilSignal(cmd, srv, func(w io.Writer) {
		_, _ = fmt.Fprintf(w, "tix listening on %s\n", srv.Addr())
		if addr := srv.SSHAddr(); addr != "" {
			_, _ = fmt.Fprintf(w, "tix ssh listening on %s\n", addr)
		}
	})
}

// applyMemoryLimit sets the runtime's soft memory limit from the container's
// and logs what it chose.
func applyMemoryLimit(log *slog.Logger) {
	d := memlimit.Apply()
	log.Info("memory limit", "soft_limit_bytes", d.Limit, "container_limit_bytes", d.Container, "reason", d.Reason)
}

// buildServeSSH constructs the SSH listener the serve command runs beside the
// HTTP server, or nothing at all when no address was given.
//
// The nil is returned as an untyped one on purpose: a typed nil in the
// interface would be a listener as far as the server is concerned, and it
// would bind a port.
func buildServeSSH(conn *connect.Conn, g *globals, o serveOptions, trustedProxies []string, log *slog.Logger) (server.SSHListener, error) {
	if strings.TrimSpace(o.sshListen) == "" {
		return nil, nil
	}
	hostKey, err := resolveHostKey(o.sshHostKey, conn.Info.Target, "--ssh-host-key")
	if err != nil {
		return nil, err
	}
	listener, err := sshd.New(sshd.Options{
		Service:       conn.Service,
		Store:         conn.Store,
		Clock:         clock.New(),
		Addr:          o.sshListen,
		HostKeyPath:   hostKey,
		AllowInsecure: o.sshAllowPublic,
		// ssh.trusted_proxies has no flag on either command, so this listener
		// reads it from the configuration like the HTTP one reads its own.
		TrustedProxies: trustedProxies,
		IdleTimeout:    o.sshIdleTimeout,
		Commands:       RunHosted,
		CommandWords:   CommandWords(),
		MaxInputBytes:  g.maxInputBytes(),
		TimeStyle:      g.configTimeStyle(),
		Logger:         log,
	})
	if err != nil {
		return nil, err
	}
	return listener, nil
}

func init() { builders = append(builders, newServeCmd) }

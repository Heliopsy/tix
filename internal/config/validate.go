// SPDX-License-Identifier: AGPL-3.0-or-later

package config

import (
	"errors"
	"math"
	"net"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/logging"
	"github.com/heliopsy/tix/internal/output"
	extsync "github.com/heliopsy/tix/internal/sync"
	"github.com/heliopsy/tix/internal/webhook"
)

// Validate rejects configuration that cannot be used, naming the offending key.
func Validate(cfg *Config, sources map[string]Layer) error {
	// Themes first: a malformed colour is refused at start-up rather than at
	// the moment a page renders, because the value goes into a stylesheet
	// where escaping is suppressed and there is no good failure mode later.
	if _, err := cfg.ThemeRegistry(); err != nil {
		return core.Invalid("themes: %s", err)
	}
	checks := []struct {
		key           string
		value         string
		set           []string
		unimplemented []string
	}{
		{"target", cfg.Target, Targets, nil},
		{"auth.mode", cfg.Auth.Mode, AuthModes, UnimplementedAuthModes},
		{"hooks.mode", cfg.Hooks.Mode, HookModes, UnimplementedHookModes},
		{"log.level", cfg.Log.Level, LogLevels, nil},
		{"log.format", cfg.Log.Format, LogFormats, nil},
		{"output.format", cfg.Output.Format, OutputFormats, nil},
		{"output.color", cfg.Output.Color, OutputColors, nil},
		{"output.time_format", cfg.Output.TimeFormat, OutputTimeFormats, nil},
		{"tui.motion", cfg.TUI.Motion, TUIMotions, nil},
		{"server.cookie_security", cfg.Server.CookieSecurity, CookieSecurities, nil},
	}
	if hint, ok := RedirectedAuthModes[cfg.Auth.Mode]; ok {
		return redirectedKey("auth.mode", cfg.Auth.Mode, hint, sources)
	}
	for _, check := range checks {
		if allowed(check.value, check.set) {
			continue
		}
		if allowed(check.value, check.unimplemented) {
			return unimplementedKey(check.key, check.value, sources).
				WithDetail("supported", check.set)
		}
		return invalidKey(check.key, sources).WithDetail("value", check.value).
			WithDetail("allowed", check.set)
	}
	if _, err := webhook.ParseMode(cfg.Webhooks.DrainMode); err != nil {
		return invalidKey("webhooks.drain_mode", sources).
			WithDetail("value", cfg.Webhooks.DrainMode).
			WithDetail("allowed", WebhookDrainModes)
	}
	if _, err := extsync.ParseEnvBindings(cfg.Sync.EnvSources); err != nil {
		return invalidKey("sync.env_sources", sources).
			WithDetail("value", strings.Join(cfg.Sync.EnvSources, ",")).
			WithDetail("reason", bindingReason(err))
	}
	// A timezone is not an enumeration, so it is validated by resolving it
	// rather than by membership. A name the system cannot load would otherwise
	// only fail much later, while rendering something.
	if _, err := output.NewTimeStyle(cfg.Output.TimeFormat, cfg.Output.Timezone); err != nil {
		return invalidKey("output.timezone", sources).WithDetail("value", cfg.Output.Timezone).
			WithDetail("reason", err.Error())
	}
	// A trusted proxy list decides whether a forwarded header is believed, so
	// an address that does not parse must fail at startup rather than quietly
	// trust nothing.
	if _, err := auth.NewProxyPolicy(cfg.Server.TrustedProxies); err != nil {
		return invalidKey("server.trusted_proxies", sources).
			WithDetail("value", strings.Join(cfg.Server.TrustedProxies, ",")).
			WithDetail("reason", err.Error())
	}
	if _, err := cfg.Server.Egress(); err != nil {
		return invalidKey("server.egress_allow", sources).
			WithDetail("value", strings.Join(cfg.Server.EgressAllow, ",")).
			WithDetail("reason", err.Error())
	}
	// The SSH listener's list is validated separately because it is a separate
	// key: the HTTP reverse proxy and the L4 SSH proxy need not be the same
	// host, so neither list stands in for the other.
	if _, err := auth.NewProxyPolicy(cfg.SSH.TrustedProxies); err != nil {
		return invalidKey("ssh.trusted_proxies", sources).
			WithDetail("value", strings.Join(cfg.SSH.TrustedProxies, ",")).
			WithDetail("reason", err.Error())
	}
	if err := checkPublicAddress(cfg.SSH.PublicAddress); err != nil {
		return invalidKey("ssh.public_address", sources).
			WithDetail("value", cfg.SSH.PublicAddress).
			WithDetail("reason", err.Error())
	}
	if err := checkPublicURL(cfg.Server.PublicURL); err != nil {
		return invalidKey("server.public_url", sources).
			WithDetail("value", cfg.Server.PublicURL).
			WithDetail("reason", err.Error())
	}
	// The sealing key is checked here so a malformed value fails at start-up
	// rather than at the first enrolment, which is months later and is the
	// moment the operator least wants to learn about it.
	if cfg.Auth.TOTPKey != "" {
		if _, err := auth.ParseTOTPKey(cfg.Auth.TOTPKey); err != nil {
			return invalidKey("auth.totp_key", sources).WithDetail("reason", err.Error())
		}
	}
	if err := validatePasswordHashing(cfg.Auth, sources); err != nil {
		return err
	}
	if err := validateFeatures(cfg.Features, core.Features, sources); err != nil {
		return err
	}
	if err := validateSignup(cfg.Auth.Signup, sources); err != nil {
		return err
	}
	if cfg.Server.URL != "" {
		if _, err := url.Parse(cfg.Server.URL); err != nil {
			return invalidKey("server.url", sources).WithDetail("value", cfg.Server.URL)
		}
	}
	if strings.TrimSpace(cfg.Tenant) == "" {
		return invalidKey("tenant", sources)
	}
	// A connect timeout of zero would not mean "wait forever" but "give up
	// immediately", which no operator writes on purpose, so it is refused here
	// rather than turned into an unreachable database at startup.
	if cfg.Database.ConnectTimeout <= 0 {
		return invalidKey("database.connect_timeout", sources).
			WithDetail("value", cfg.Database.ConnectTimeout.String()).
			WithDetail("reason", "a database connect timeout must be positive")
	}
	if err := validateLog(cfg, sources); err != nil {
		return err
	}
	for _, window := range []struct {
		key string
		d   core.Duration
	}{
		{"retention.audit", cfg.Retention.Audit},
		{"retention.events", cfg.Retention.Events},
		{"retention.webhook_deliveries", cfg.Retention.WebhookDeliveries},
		{"retention.idempotency_keys", cfg.Retention.IdempotencyKeys},
	} {
		if window.d < 0 {
			return invalidKey(window.key, sources).WithDetail("value", window.d.String()).
				WithDetail("reason", "retention windows must not be negative")
		}
	}
	// The ssh listener's limits are numbers rather than enumerations, so what
	// can be wrong about one is its sign: a negative window or a negative cap
	// would otherwise be accepted here and quietly replaced by a default much
	// later, which is the same silence a security setting must never have.
	for _, window := range []struct {
		key string
		d   core.Duration
	}{
		{"ssh.tenant_ttl", cfg.SSH.TenantTTL},
		{"ssh.reap_interval", cfg.SSH.ReapInterval},
		{"ssh.lease_ttl", cfg.SSH.LeaseTTL},
		{"ssh.idle_timeout", cfg.SSH.IdleTimeout},
		{"ssh.keepalive_interval", cfg.SSH.KeepaliveInterval},
	} {
		if window.d < 0 {
			return invalidKey(window.key, sources).WithDetail("value", window.d.String()).
				WithDetail("reason", "an ssh duration must not be negative")
		}
	}
	for _, limit := range []struct {
		key string
		n   int
	}{
		{"ssh.max_tenants", cfg.SSH.MaxTenants},
		{"ssh.max_tasks", cfg.SSH.MaxTasks},
		{"ssh.rate_per_hour", cfg.SSH.RatePerHour},
		{"ssh.rate_burst", cfg.SSH.RateBurst},
		{"ssh.keepalive_max_missed", cfg.SSH.KeepaliveMaxMissed},
		{"ssh.max_sessions_per_key", cfg.SSH.MaxSessionsPerKey},
		{"ssh.max_sessions", cfg.SSH.MaxSessions},
	} {
		if limit.n < 0 {
			return invalidKey(limit.key, sources).WithDetail("value", strconv.Itoa(limit.n)).
				WithDetail("reason", "an ssh limit must not be negative")
		}
	}
	// A cap on one key that exceeds the cap on the listener is not wrong so
	// much as unreachable, and an operator who wrote it meant something else.
	if cfg.SSH.MaxSessions > 0 && cfg.SSH.MaxSessionsPerKey > cfg.SSH.MaxSessions {
		return invalidKey("ssh.max_sessions_per_key", sources).
			WithDetail("value", strconv.Itoa(cfg.SSH.MaxSessionsPerKey)).
			WithDetail("reason", "one key may not be allowed more sessions than the whole listener")
	}
	// A page size is refused rather than clamped. Clamping would accept a
	// zero, which reads as "no rows", and quietly turn it into a screenful,
	// so the operator who typed it would never learn the key does not mean
	// what they thought. core.Page.Normalize still clamps at the contract
	// boundary, where the caller is a client rather than a person.
	for _, size := range []struct {
		key string
		n   int
	}{
		{"cli.page_size", cfg.CLI.PageSize},
		{"web.page_size", cfg.Web.PageSize},
	} {
		if size.n < 1 || size.n > core.MaxPageLimit {
			return invalidKey(size.key, sources).WithDetail("value", strconv.Itoa(size.n)).
				WithDetail("reason", "a page size must be between 1 and "+strconv.Itoa(core.MaxPageLimit))
		}
	}
	if cfg.Server.MaxImportBytes < 1 {
		return invalidKey("server.max_import_bytes", sources).
			WithDetail("value", strconv.FormatInt(cfg.Server.MaxImportBytes, 10)).
			WithDetail("reason", "an import limit must be a positive number of bytes")
	}
	if cfg.Artifacts.MaxBytes < 1 {
		return invalidKey("artifacts.max_bytes", sources).
			WithDetail("value", strconv.FormatInt(cfg.Artifacts.MaxBytes, 10)).
			WithDetail("reason", "an artifact size limit must be a positive number of bytes")
	}
	if _, err := core.ParseArtifactTypes(cfg.Artifacts.AllowedTypes); err != nil {
		return invalidKey("artifacts.allowed_types", sources).
			WithDetail("value", strings.Join(cfg.Artifacts.AllowedTypes, ",")).
			WithDetail("reason", err.Error())
	}
	if w := cfg.CalDAV.CompletedWindow.D(); w < 0 || w > MaxCalDAVCompletedWindow {
		return invalidKey("caldav.completed_window", sources).WithDetail("value", cfg.CalDAV.CompletedWindow.String()).
			WithDetail("reason", "a finished task stays in a collection for between 0 and 365d")
	}
	if n := cfg.CalDAV.MaxObjects; n < 1 || n > MaxCalDAVMaxObjects {
		return invalidKey("caldav.max_objects", sources).WithDetail("value", strconv.Itoa(n)).
			WithDetail("reason", "a collection holds between 1 and "+strconv.Itoa(MaxCalDAVMaxObjects)+" tasks")
	}
	if cfg.Session.TTL < core.MinSessionDuration {
		return invalidKey("session.ttl", sources).WithDetail("value", cfg.Session.TTL.String()).
			WithDetail("reason", "a session lifetime must be at least a minute")
	}
	for _, window := range []struct {
		key string
		d   core.Duration
	}{
		{"session.idle_timeout", cfg.Session.IdleTimeout},
		{"session.remember_ttl", cfg.Session.RememberTTL},
		{"session.max_lifetime", cfg.Session.MaxLifetime},
		{"session.remember_max_lifetime", cfg.Session.RememberMaxLifetime},
	} {
		if window.d < 0 || (window.d > 0 && window.d < core.MinSessionDuration) {
			return invalidKey(window.key, sources).WithDetail("value", window.d.String()).
				WithDetail("reason", "zero turns it off; otherwise it must be at least a minute")
		}
	}
	for name, ctx := range cfg.Contexts {
		if err := ctx.validate(name); err != nil {
			return err
		}
	}
	return nil
}

// validateLog refuses a destination that cannot be written and rotation limits
// that would either never rotate or never keep anything. A file destination
// that turns out to be undeliverable at the first record is a server that
// started and then logged nothing, so the path is opened at startup instead.
func validateLog(cfg *Config, sources map[string]Layer) error {
	if strings.TrimSpace(cfg.Log.Output) == "" {
		return invalidKey("log.output", sources).WithDetail("value", cfg.Log.Output).
			WithDetail("reason", "name stderr, stdout or a file path")
	}
	if logging.Stream(cfg.Log.Output) {
		return nil
	}
	if cfg.Log.File.MaxSizeMB <= 0 {
		return invalidKey("log.file.max_size_mb", sources).
			WithDetail("value", strconv.Itoa(cfg.Log.File.MaxSizeMB)).
			WithDetail("reason", "a rotation size must be positive; zero would rotate on every record")
	}
	if cfg.Log.File.MaxBackups < 0 {
		return invalidKey("log.file.max_backups", sources).
			WithDetail("value", strconv.Itoa(cfg.Log.File.MaxBackups)).
			WithDetail("reason", "a backup count must not be negative")
	}
	if cfg.Log.File.MaxAge < 0 {
		return invalidKey("log.file.max_age", sources).
			WithDetail("value", cfg.Log.File.MaxAge.String()).
			WithDetail("reason", "a log retention window must not be negative")
	}
	return nil
}

// unimplementedKey refuses a value this build documents but does not implement.
func unimplementedKey(key, value string, sources map[string]Layer) *core.Error {
	layer := sources[key]
	if layer == "" {
		layer = LayerDefault
	}
	err := core.Invalid("%s %q is not implemented by this build; supported: %s (set from the %s layer, %s)",
		key, value, strings.Join(supportedFor(key), ", "), layer, EnvName(key))
	return err.WithDetail("key", key).WithDetail("value", value).WithDetail("layer", string(layer))
}

// redirectedKey refuses a value that names a setting made somewhere else.
func redirectedKey(key, value, hint string, sources map[string]Layer) *core.Error {
	layer := sources[key]
	if layer == "" {
		layer = LayerDefault
	}
	err := core.Invalid("%s %q is refused: %s; supported: %s (set from the %s layer, %s)",
		key, value, hint, strings.Join(supportedFor(key), ", "), layer, EnvName(key))
	return err.WithDetail("key", key).WithDetail("value", value).WithDetail("layer", string(layer))
}

// supportedFor returns the implemented value set of an enumerated key.
func supportedFor(key string) []string {
	switch key {
	case "auth.mode":
		return AuthModes
	case "hooks.mode":
		return HookModes
	default:
		return nil
	}
}

func invalidKey(key string, sources map[string]Layer) *core.Error {
	layer := sources[key]
	if layer == "" {
		layer = LayerDefault
	}
	err := core.Invalid("invalid value for %q from the %s layer (%s)", key, layer, EnvName(key))
	return err.WithDetail("key", key).WithDetail("layer", string(layer))
}

func (c Context) validate(name string) error {
	hasDSN := strings.TrimSpace(c.Database) != ""
	hasURL := strings.TrimSpace(c.Server) != ""
	if hasDSN && hasURL {
		return core.Invalid("context %q sets both a database dsn and a server url", name).
			WithDetail("context", name)
	}
	for _, field := range []struct {
		name          string
		value         string
		set           []string
		unimplemented []string
	}{
		{"auth_mode", c.AuthMode, AuthModes, UnimplementedAuthModes},
		{"hook_mode", c.HookMode, HookModes, UnimplementedHookModes},
	} {
		if field.value == "" || allowed(field.value, field.set) {
			continue
		}
		if hint, ok := RedirectedAuthModes[field.value]; ok && field.name == "auth_mode" {
			return core.Invalid("context %q sets %s %q: %s; supported: %s", name, field.name, field.value, hint,
				strings.Join(field.set, ", ")).WithDetail("context", name).WithDetail("supported", field.set)
		}
		if allowed(field.value, field.unimplemented) {
			return core.Invalid("context %q sets %s %q, which is not implemented by this build; supported: %s",
				name, field.name, field.value, strings.Join(field.set, ", ")).
				WithDetail("context", name).WithDetail("supported", field.set)
		}
		return core.Invalid("context %q has an invalid %s %q", name, field.name, field.value).
			WithDetail("allowed", field.set)
	}
	return nil
}

// checkPublicAddress accepts a host or host:port with a port in range. It is
// written into commands people copy, so a stray scheme or path is refused
// here rather than handed out.
func checkPublicAddress(addr string) error {
	if addr == "" {
		return nil
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		host, port = strings.Trim(addr, "[]"), ""
	}
	if host == "" || strings.ContainsAny(host, "/@ ") {
		return errors.New("want a host or host:port, such as tix.example.com:2020")
	}
	if port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return errors.New("the port must be a number from 1 to 65535")
		}
	}
	return nil
}

// checkPublicURL accepts an absolute http or https address with at most a
// base path. Every task link is built by appending to it, so a query, a
// fragment or a user would end up inside links people paste elsewhere.
func checkPublicURL(raw string) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	switch {
	case err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Opaque != "":
		return errors.New("want an absolute http or https address, such as https://tix.example.com")
	case u.User != nil:
		return errors.New("the address must not carry a user or password")
	case u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#"):
		return errors.New("the address must not carry a query or fragment")
	case u.Port() != "" && !validPort(u.Port()):
		return errors.New("the port must be a number from 1 to 65535")
	}
	return nil
}

// validPort reports whether p is a port number in range.
func validPort(p string) bool {
	n, err := strconv.Atoi(p)
	return err == nil && n >= 1 && n <= 65535
}

// bindingReason is a binding error's message without its kind.
func bindingReason(err error) string {
	var domain *core.Error
	if errors.As(err, &domain) {
		return domain.Message
	}
	return err.Error()
}

// validatePasswordHashing refuses a negative setting, and a cost an operator
// configured below the OWASP floor: lowering the hash cost is a decision a
// typo must not make.
func validatePasswordHashing(a Auth, sources map[string]Layer) error {
	for _, n := range []struct {
		key string
		v   int
		max int64
	}{
		{"auth.max_concurrent_hashes", a.MaxConcurrentHashes, math.MaxInt32},
		{"auth.argon2_memory_kib", a.Argon2MemoryKiB, math.MaxUint32},
		{"auth.argon2_time", a.Argon2Time, math.MaxUint32},
		{"auth.argon2_threads", a.Argon2Threads, math.MaxUint8},
	} {
		if n.v < 0 || int64(n.v) > n.max {
			return invalidKey(n.key, sources).WithDetail("value", strconv.Itoa(n.v)).
				WithDetail("reason", "must be between 0 and "+strconv.FormatInt(n.max, 10))
		}
	}
	if a.SAMLMetadataRefresh < 0 {
		return invalidKey("auth.saml_metadata_refresh", sources).WithDetail("value", a.SAMLMetadataRefresh.String()).
			WithDetail("reason", "must not be negative; 0 turns the scheduled read off")
	}
	if err := validateAppRedirects(a.SSOAppRedirects, sources); err != nil {
		return err
	}
	if a.Argon2MemoryKiB == 0 && a.Argon2Time == 0 && a.Argon2Threads == 0 {
		return nil
	}
	if err := a.PasswordParams().CheckPolicy(); err != nil {
		key := "auth.argon2_memory_kib"
		if a.Argon2MemoryKiB == 0 {
			key = "auth.argon2_time"
		}
		return invalidKey(key, sources).WithDetail("reason", err.Error())
	}
	return nil
}

// validateAppRedirects refuses an app redirect that is not an absolute
// address with a scheme, that carries a fragment the code would be lost in,
// or whose scheme would run in the browser rather than open an app.
func validateAppRedirects(redirects []string, sources map[string]Layer) error {
	for _, raw := range redirects {
		if core.AppSchemeRefused(raw) {
			return invalidKey("auth.sso_app_redirects", sources).WithDetail("value", raw).
				WithDetail("reason", "an app redirect may not use the "+strings.Join(core.RefusedAppSchemes, ", ")+
					" schemes: the browser would run or read it instead of opening an app")
		}
		u, err := url.Parse(raw)
		if err == nil && u.Scheme != "" && u.Fragment == "" && !strings.HasSuffix(raw, "#") && u.User == nil &&
			(u.Opaque != "" || u.Path != "" || u.Host != "") {
			continue
		}
		return invalidKey("auth.sso_app_redirects", sources).WithDetail("value", raw).
			WithDetail("reason", "each entry must be an absolute address with a scheme, such as "+
				"red.tix.mobile:/sso, without a fragment")
	}
	return nil
}

// validateFeatures refuses a flag name the code does not declare, which is
// almost always a typo, and a flag named both on and off.
func validateFeatures(f Features, declared core.FeatureRegistry, sources map[string]Layer) error {
	on, off := f.Lists()
	for _, list := range []struct {
		key   string
		names []core.Feature
	}{{"features.on", on}, {"features.off", off}} {
		for _, n := range list.names {
			if _, ok := declared.Lookup(n); !ok {
				return invalidKey(list.key, sources).WithDetail("value", string(n)).
					WithDetail("reason", "not a feature flag this version of tix declares")
			}
		}
	}
	for _, n := range off {
		if slices.Contains(on, n) {
			return invalidKey("features.off", sources).WithDetail("value", string(n)).
				WithDetail("reason", "the flag is also named in features.on")
		}
	}
	return nil
}

// validateSignup refuses a sign-up setting that would open more than the
// operator wrote, or that names nothing to open: an unknown mode, an enabled
// mode with no tenant, a role above member, domains mode without domains, a
// domain list under open, and a domain that is not a bare domain.
func validateSignup(s Signup, sources map[string]Layer) error {
	p := s.Policy()
	if p.Mode == "" {
		p.Mode = core.SignUpOff
	}
	if !slices.Contains(core.SignUpModes, p.Mode) {
		return invalidKey("auth.signup.mode", sources).WithDetail("value", s.Mode).
			WithDetail("reason", "must be off, open or domains")
	}
	if p.Mode == core.SignUpOff {
		return nil
	}
	if p.Tenant == "" {
		return invalidKey("auth.signup.tenant", sources).
			WithDetail("reason", "sign-up is on, so it needs the key of the one tenant new accounts join")
	}
	if p.Role != "" && !slices.Contains(core.SignUpRoles, p.Role) {
		return invalidKey("auth.signup.role", sources).WithDetail("value", s.Role).
			WithDetail("reason", "must be viewer or member; sign-up never grants admin")
	}
	switch {
	case p.Mode == core.SignUpDomains && len(p.Domains) == 0:
		return invalidKey("auth.signup.domains", sources).
			WithDetail("reason", "domains mode needs at least one domain")
	case p.Mode == core.SignUpOpen && len(p.Domains) > 0:
		return invalidKey("auth.signup.domains", sources).
			WithDetail("reason", "open mode takes any address; set auth.signup.mode to domains to restrict it")
	}
	for _, d := range p.Domains {
		if !bareDomain(d) {
			return invalidKey("auth.signup.domains", sources).WithDetail("value", d).
				WithDetail("reason", "each entry must be a bare domain such as example.org, without @ or a scheme")
		}
	}
	return nil
}

// bareDomain reports whether d looks like a domain name: dot separated labels
// of letters, digits and dashes.
func bareDomain(d string) bool {
	labels := strings.Split(d, ".")
	if len(labels) < 2 || len(d) > 253 {
		return false
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 || strings.HasPrefix(l, "-") || strings.HasSuffix(l, "-") {
			return false
		}
		for _, r := range l {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

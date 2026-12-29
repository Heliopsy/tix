// SPDX-License-Identifier: AGPL-3.0-or-later

// Package service implements the tix domain rules.
package service

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/connections"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/egress"
	"github.com/heliopsy/tix/internal/id"
	"github.com/heliopsy/tix/internal/lease"
	"github.com/heliopsy/tix/internal/sso"
	"github.com/heliopsy/tix/internal/store"
	extsync "github.com/heliopsy/tix/internal/sync"
)

// Local is the authoritative implementation of core.Service.
type Local struct {
	store  store.Store
	policy authz.Policy
	clock  clock.Clock
	ids    id.Generator
	hooks  HookMode
	hasher *auth.Hasher

	// totpKey seals enrolled second factors and signs the ticket that
	// carries a sign-in from its first step to its second. It is held in its
	// encoded form as well as its opened one because the ticket helpers take
	// the configured value, and a service built without one refuses enrolment
	// rather than storing a secret in the clear.
	totpKey    string
	totpSealer *auth.Sealer

	// conns is the live connections this process is holding. It is memory
	// only, and a connection lives in exactly one process, so a server lists
	// and ends its own and no other's.
	conns *connections.Registry

	// exports counts the exports running per tenant, which spoolExport caps.
	exports exportSlots

	// themes resolves a tenant's theme name to a palette. It is here so the
	// write path can refuse a name that does not resolve, which is the moment
	// someone can still fix a typo; reads fall back to the default instead,
	// because a configuration file that stopped defining a theme must not
	// take a board down.
	themes *core.ThemeRegistry

	// retentionDefaults are the configured windows a tenant that never moved
	// off the shipped default is pruned by.
	retentionDefaults core.RetentionPolicy

	// idempotencyWindow is how long a kept idempotency key answers repeats.
	idempotencyWindow time.Duration

	// samlRefresh is how often the server reads SAML IdP metadata again,
	// zero when it does not; it dates the next refresh a provider shows.
	samlRefresh time.Duration
	// appRedirects are the native app redirects a sign-in through a
	// provider may hand its result to, auth.sso_app_redirects.
	appRedirects []string

	// signup is the operator's self-service sign-up policy, off unless
	// auth.signup turns it on.
	signup core.SignUpPolicy

	// features are the flags the code declares, core.Features unless a test
	// names its own, and featureDefaults the server's features.on and
	// features.off laid over their declared defaults.
	features        core.FeatureRegistry
	featureDefaults map[core.Feature]bool

	// leaseDefaults are the configured lease bounds for this deployment, laid
	// under whatever the tenant has chosen for itself. A tenant narrows them;
	// see lease.Policy.Narrow for which way each bound moves.
	leaseDefaults lease.Policy

	// artifactMaxBytes and artifactTypes are the server's artifact limits,
	// which a tenant may tighten and never loosen.
	artifactMaxBytes int64
	artifactTypes    []string

	// dav is the deployment's CalDAV settings.
	dav davSettings

	// sessionDefaults are the server's session settings, which a tenant may
	// tighten and never loosen.
	sessionDefaults core.SessionPolicy

	// timeDefaults are the deployment's date format and timezone, under the
	// tenant's and each person's own.
	timeDefaults core.TimePrefs

	// allowInsecureWebhooks permits a plaintext delivery target outside
	// loopback. Deliveries carry task content, so this is opt-in.
	allowInsecureWebhooks bool

	// allowPrivateWebhookTargets permits a delivery target on loopback, a
	// link-local address or a private range. Separate from the plaintext
	// allowance above because they are different decisions: accepting http is
	// about confidentiality, accepting an internal address is about what the
	// server can be pointed at on the operator's own network.
	allowPrivateWebhookTargets bool

	// noStarterProjects suppresses the starter lists a brand new installation
	// is given, for an operator who wants an empty one.
	noStarterProjects bool

	// syncHost is what external sync may reach on this host, and
	// syncEnvBindings its parsed environment bindings.
	syncHost        SyncHost
	syncEnvBindings extsync.EnvBindings

	// egress is what a tenant-supplied url may reach from this process: the
	// operator's policy, strict by default.
	egress egress.Policy

	// publicURL is server.public_url without its trailing slash, the base
	// every task's web_url is built under; empty sets none.
	publicURL string

	dummyOnce sync.Once
	dummy     string
	dummyErr  error

	// The key SSH sign-in challenges are signed under, derived on first use.
	nonceOnce     sync.Once
	nonceKeyBytes []byte
	nonceKeyErr   error

	// sso builds single sign-on adapters over the egress policy, caching
	// each issuer's discovery and keys; made on first use.
	ssoOnce   sync.Once
	ssoClient *sso.Client

	// gates throttles how often a second factor policy refusal is audited.
	gates gateLog
	// access remembers each live actor's project scopes for a moment.
	access accessMemo
}

// HookMode selects who delivers webhooks after a mutation commits.
type HookMode string

// Hook modes.
const (
	HookInline HookMode = "inline"
	HookServer HookMode = "server"
	HookOff    HookMode = "off"
)

// Option configures a Local.
type Option func(*Local)

// WithClock sets the time source.
func WithClock(c clock.Clock) Option { return func(l *Local) { l.clock = c } }

// WithIDs sets the identifier generator.
func WithIDs(g id.Generator) Option { return func(l *Local) { l.ids = g } }

// WithConnections sets the live connection registry the service reads and
// ends connections through. Without it the process-wide default is used, which
// is the same registry the surfaces accepting connections feed.
func WithConnections(r *connections.Registry) Option {
	return func(l *Local) {
		if r != nil {
			l.conns = r
		}
	}
}

// WithHooks sets the webhook delivery mode.
func WithHooks(m HookMode) Option { return func(l *Local) { l.hooks = m } }

// WithRetentionDefaults sets the configured retention windows layered under a
// tenant's stored policy.
func WithRetentionDefaults(p core.RetentionPolicy) Option {
	return func(l *Local) { l.retentionDefaults = p }
}

// WithIdempotencyWindow sets how long a kept idempotency key answers repeats.
// A non-positive window keeps DefaultIdempotencyWindow.
func WithIdempotencyWindow(d time.Duration) Option {
	return func(l *Local) {
		if d > 0 {
			l.idempotencyWindow = d
		}
	}
}

// WithSAMLMetadataRefresh sets how often the server reads a SAML provider's
// IdP metadata again, so a provider can show when that happens next. Zero or
// less is never.
func WithSAMLMetadataRefresh(d time.Duration) Option {
	return func(l *Local) { l.samlRefresh = max(d, 0) }
}

// WithSSOAppRedirects sets the native app redirects a sign-in through a
// provider may hand its result to, matched exactly. An empty list turns
// signing in from an app off.
func WithSSOAppRedirects(redirects []string) Option {
	return func(l *Local) { l.appRedirects = slices.Clone(redirects) }
}

// WithSignUp sets the self-service sign-up policy, auth.signup.
func WithSignUp(p core.SignUpPolicy) Option {
	return func(l *Local) {
		p.Domains = slices.Clone(p.Domains)
		l.signup = p
	}
}

// WithFeatureRegistry replaces the declared feature flags, for tests that
// need flags the product does not declare.
func WithFeatureRegistry(r core.FeatureRegistry) Option {
	return func(l *Local) { l.features = r }
}

// WithFeatureDefaults sets the instance default of the flags it names,
// features.on and features.off.
func WithFeatureDefaults(on, off []core.Feature) Option {
	return func(l *Local) {
		l.featureDefaults = map[core.Feature]bool{}
		for _, f := range on {
			l.featureDefaults[f] = true
		}
		for _, f := range off {
			l.featureDefaults[f] = false
		}
	}
}

// WithLeaseDefaults sets the deployment-wide lease bounds that a tenant's own
// settings are layered over.
func WithLeaseDefaults(p lease.Policy) Option {
	return func(l *Local) { l.leaseDefaults = p }
}

// WithArtifactLimits sets the server's artifact size limit and accepted media
// types. Zero and an empty list keep the built-in defaults.
func WithArtifactLimits(maxBytes int64, types []string) Option {
	return func(l *Local) {
		if maxBytes > 0 {
			l.artifactMaxBytes = maxBytes
		}
		if len(types) > 0 {
			l.artifactTypes = slices.Clone(types)
		}
	}
}

// WithHasher sets the password hasher. Tests use cheaper parameters; production
// must not.
func WithHasher(h *auth.Hasher) Option { return func(l *Local) { l.hasher = h } }

// WithPasswordParams sets the argon2id policy new hashes are minted at, and
// that a successful sign-in migrates a stored hash to. Under
// UseCheapHashingInTests it is ignored, so wiring a test reaches through
// cannot put production cost back.
func WithPasswordParams(p auth.Params) Option {
	return func(l *Local) {
		if !cheapHashing.Load() {
			l.hasher = auth.NewHasherWithParams(p)
		}
	}
}

// cheapHashing makes New start every service with auth.TestParams. Only
// UseCheapHashingInTests sets it, and TestNewHashesAtProductionCost and the
// architecture guard keep it out of anything but a test binary.
var cheapHashing atomic.Bool

// UseCheapHashingInTests makes every Local built afterwards in this process
// hash passwords with auth.TestParams unless WithHasher says otherwise. It is
// for a TestMain whose tests reach New through wiring they cannot pass options
// to, such as the command tree. Never call it outside a _test.go file.
func UseCheapHashingInTests() { cheapHashing.Store(true) }

func defaultHasher() *auth.Hasher {
	if cheapHashing.Load() {
		return auth.NewHasherWithParams(auth.TestParams())
	}
	return auth.NewHasher()
}

// WithTOTPKey supplies the key second factors are sealed under, in the base64
// form configuration carries. An unparseable key leaves the service with none,
// which refuses enrolment; config validation rejects one at start-up so this
// path is reached only by a caller building a service by hand.
func WithTOTPKey(encoded string) Option {
	return func(l *Local) {
		l.totpKey = encoded
		l.totpSealer = nil
		if encoded == "" {
			return
		}
		if sealer, err := auth.NewSealer(encoded); err == nil {
			l.totpSealer = sealer
		}
	}
}

// WithThemes supplies the registry a tenant's theme name is validated against
// and WhoAmI resolves the tenant's palette from.
//
// Without it the built-in themes are the whole vocabulary, which is what a
// deployment that configures no palettes gets.
func WithThemes(r *core.ThemeRegistry) Option { return func(l *Local) { l.themes = r } }

// WithInsecureWebhooks allows plaintext delivery targets outside loopback, for
// a deployment terminating TLS at a proxy.
func WithInsecureWebhooks(allow bool) Option {
	return func(l *Local) { l.allowInsecureWebhooks = allow }
}

// WithEgress sets the operator's egress policy, which every outbound request
// to a tenant-supplied url is held to. Without it the policy is strict. Sync
// on a trusted host ignores it and reaches what the operator can.
func WithEgress(p egress.Policy) Option { return func(l *Local) { l.egress = p } }

// WithPrivateWebhookTargets allows delivery to loopback and private network
// addresses. Off by default, and an operator decision only: a tenant supplying
// a URL that reaches internal infrastructure is the request-forgery case this
// guards.
func WithPrivateWebhookTargets(allow bool) Option {
	return func(l *Local) { l.allowPrivateWebhookTargets = allow }
}

// WithoutStarterProjects leaves a brand new installation with only the default
// list, for an operator installing tix for one purpose.
func WithoutStarterProjects() Option {
	return func(l *Local) { l.noStarterProjects = true }
}

// New builds a Local over a store.
func New(st store.Store, opts ...Option) *Local {
	l := &Local{
		store:  st,
		policy: authz.New(),
		clock:  clock.New(),
		ids:    id.Default,
		hooks:  HookInline,
		hasher: defaultHasher(),
		conns:  connections.Default,

		idempotencyWindow: DefaultIdempotencyWindow,
		artifactMaxBytes:  core.DefaultArtifactMaxBytes,
		artifactTypes:     core.DefaultArtifactTypes,
		sessionDefaults:   defaultSessionPolicy(),
		appRedirects:      slices.Clone(core.DefaultSSOAppRedirects),
		dav:               defaultDAVSettings(),
		features:          core.Features,
	}
	for _, opt := range opts {
		opt(l)
	}
	// An injected clock has to reach identifier generation too. A ULID carries
	// its own timestamp, so leaving the default generator on the wall clock
	// while the rest of a build runs on a fake one makes an event's identifier
	// disagree with its own OccurredAt. Only the default is replaced, so an
	// explicitly supplied generator still wins.
	if l.ids == id.Default {
		l.ids = id.NewGenerator(l.clock)
	}
	return l
}

// Close releases the underlying store.
func (l *Local) Close() error {
	l.gates.pending.Wait()
	return l.store.Close()
}

// WhoAmI returns the authenticated actor.
func (l *Local) WhoAmI(ctx context.Context) (*core.Actor, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	global, err := l.globalAllowed(ctx)
	if err != nil {
		return nil, err
	}
	out := *actor
	out.GlobalAdmin = global
	if actor.Term != nil {
		expires := actor.Term.ExpiresAt
		out.SessionExpiresAt = &expires
	}
	if err := l.describeAccount(ctx, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// authorize resolves the actor and checks the policy in one step. Every
// mutating and listing method starts here.
func (l *Local) authorize(ctx context.Context, action authz.Action, res authz.Resource) (*core.Actor, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	if res.TenantID == "" {
		res.TenantID = actor.TenantID
	}
	if actor, err = l.withProjects(ctx, actor); err != nil {
		return nil, err
	}
	if err := l.policy.Can(actor, action, res); err != nil {
		noteDenied(ctx, actor, err)
		return nil, err
	}
	if err := l.requireFactor(ctx, actor); err != nil {
		return nil, err
	}
	return actor, nil
}

// Local implements the whole product surface. This assertion is what stopped
// the connect layer needing a shim for methods that did not exist yet.
var _ core.Service = (*Local)(nil)

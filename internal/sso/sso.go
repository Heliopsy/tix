// SPDX-License-Identifier: AGPL-3.0-or-later

// Package sso speaks the protocols of single sign-on providers: OpenID Connect
// and GitHub's OAuth. It turns a provider's answer into an Identity and
// decides nothing about who that identity may be in tix; linking, creation,
// roles and the second factor are the service's.
package sso

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/egress"
)

// Identity is what a provider vouched for, as every kind reports it. SAML
// fills the same fields from its assertion.
type Identity struct {
	// Subject is the provider's stable identifier for the person.
	Subject string
	// Email is the person's email, lowercased.
	Email string
	// EmailVerified reports that the provider verified Email.
	EmailVerified bool
	// Name is the display name.
	Name string
	// Username is a short name, the handle a created account gets.
	Username string
	// Groups are the person's groups, or GitHub organisations.
	Groups []string
	// MFA reports that the provider asserted a second factor the provider's
	// configuration accepts.
	MFA bool
}

// Adapter is one provider's redirect-and-code exchange.
type Adapter interface {
	// AuthURL is the address that starts the sign-in at the provider.
	AuthURL(state, nonce, verifier, redirectURI string) string
	// Exchange trades the returned code for the identity, checking the
	// token as the protocol requires.
	Exchange(ctx context.Context, code, verifier, redirectURI, nonce string) (Identity, error)
}

// discoveryTTL is how long a provider's discovery document, and the key set
// it points to, is reused before it is read again. The key set also refreshes
// itself when a token names a key it does not hold.
const discoveryTTL = time.Hour

// discoveryFailTTL is how long a failed discovery is answered from the cache,
// so sign-in attempts against a broken or hostile issuer do not each fetch it.
const discoveryFailTTL = 30 * time.Second

// maxResponseBytes caps every answer an identity provider sends, after
// decompression. The largest legitimate one is SAML metadata.
const maxResponseBytes = samlMaxMetadata + 1

// Client builds adapters over one HTTP client, caching each issuer's
// discovery document and key set.
type Client struct {
	http   *http.Client
	now    func() time.Time
	policy egress.Policy

	mu        sync.Mutex
	providers map[string]cachedProvider
	inflight  map[string]*discovery
}

type cachedProvider struct {
	provider *oidc.Provider
	err      error
	at       time.Time
}

// discovery is one fetch of an issuer's document that callers asking for the
// same issuer meanwhile wait on instead of starting their own.
type discovery struct {
	done     chan struct{}
	provider *oidc.Provider
	err      error
}

// NewClient returns a client that makes every request through a copy of hc
// whose response bodies are capped, and reads time from now.
func NewClient(hc *http.Client, now func() time.Time) *Client {
	limited := *hc
	limited.Transport = egress.LimitBodies(hc.Transport, maxResponseBytes)
	return &Client{http: &limited, now: now, policy: egress.Permissive(),
		providers: map[string]cachedProvider{}, inflight: map[string]*discovery{}}
}

// WithEgress makes the client vet an address a tenant gave, the IdP metadata
// URL, against p before requesting it. hc should dial under the same policy.
func (c *Client) WithEgress(p egress.Policy) *Client {
	c.policy = p
	return c
}

// Adapter returns the adapter for a provider, given its opened client secret.
func (c *Client) Adapter(ctx context.Context, p core.SSOProvider, secret string) (Adapter, error) {
	switch p.Kind {
	case core.SSOKindOIDC:
		return c.oidcAdapter(ctx, p, secret)
	case core.SSOKindGitHub:
		return c.githubAdapter(p, secret), nil
	default:
		return nil, core.Invalid("provider kind %q is not implemented by this build", p.Kind)
	}
}

// discover returns the issuer's provider, from the cache while it is fresh.
// One fetch per issuer runs at a time, and a failure is remembered briefly.
func (c *Client) discover(ctx context.Context, issuer string) (*oidc.Provider, error) {
	c.mu.Lock()
	if cached, ok := c.providers[issuer]; ok && c.now().Sub(cached.at) < cached.ttl() {
		c.mu.Unlock()
		return cached.provider, cached.err
	}
	if d, ok := c.inflight[issuer]; ok {
		c.mu.Unlock()
		select {
		case <-d.done:
			return d.provider, d.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	d := &discovery{done: make(chan struct{})}
	c.inflight[issuer] = d
	c.mu.Unlock()

	d.provider, d.err = oidc.NewProvider(oidc.ClientContext(context.WithoutCancel(ctx), c.http), issuer)
	if d.err != nil {
		d.provider = nil
		d.err = core.Upstream("reading the identity provider's discovery document at %s failed", issuer).Wrap(d.err)
	}
	c.mu.Lock()
	if c.inflight[issuer] == d {
		delete(c.inflight, issuer)
		c.providers[issuer] = cachedProvider{provider: d.provider, err: d.err, at: c.now()}
	}
	c.mu.Unlock()
	close(d.done)
	return d.provider, d.err
}

// ttl is how long the entry answers before the issuer is read again.
func (p cachedProvider) ttl() time.Duration {
	if p.err != nil {
		return discoveryFailTTL
	}
	return discoveryTTL
}

// Forget drops an issuer's cached discovery, for a provider that changed.
func (c *Client) Forget(issuer string) {
	c.mu.Lock()
	delete(c.providers, issuer)
	delete(c.inflight, issuer)
	c.mu.Unlock()
}

// Refused is a sign-in the provider's answer does not support. Its message
// is safe to show the person signing in.
func Refused(format string, args ...any) *core.Error {
	return core.Unauthenticated(format, args...)
}

// anyOf reports whether any value of have is in want.
func anyOf(have, want []string) bool {
	return slices.ContainsFunc(have, func(v string) bool { return slices.Contains(want, v) })
}

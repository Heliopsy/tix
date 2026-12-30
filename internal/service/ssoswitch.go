// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/sso"
	"github.com/heliopsy/tix/internal/store"
)

// ssoRoute is how a session signed in through single sign-on may enter
// another tenant: the target's provider of the same identity provider and
// client, the subject that provider knows the person by, and what the switch
// still has to write and carry.
type ssoRoute struct {
	provider core.SSOProvider
	subject  string
	email    string
	// linked reports that the target already links the subject to the account.
	linked bool
	// factor reports that a second factor the origin session proved still
	// counts in the target.
	factor bool
}

// errSSOSessionConfined refuses a switch from a session signed in through
// single sign-on that no provider of the target would have let in. It names
// how to sign in to the target instead, and carries the target's key so a
// client can start that sign-in itself.
func errSSOSessionConfined(key string) error {
	return core.Forbidden("a session signed in through single sign-on moves only to a tenant that signs people in "+
		"through the same identity provider and client; sign in to %q itself, in the browser on its sign-in screen "+
		"or with tix login --tenant %s", key, key).
		WithDetail(core.DetailReason, ReasonSSOSessionConfined).WithDetail(DetailTenant, key)
}

// ssoSwitch finds the route a session signed in through method in tenant
// from may take into tenant to, or nil when there is none. A fresh sign-in
// there would pass the same identity provider, client, domain rules and
// links, so the switch proves no less than one.
func (l *Local) ssoSwitch(ctx context.Context, from, to, method string, user *core.User) (*ssoRoute, error) {
	if user.GlobalAdmin || user.DisabledAt != nil {
		return nil, nil
	}
	origin, ident, err := l.ssoOrigin(ctx, from, strings.TrimPrefix(method, core.LoginMethodSSOPrefix), user.ID)
	if err != nil || origin == nil {
		return nil, err
	}
	var route *ssoRoute
	err = l.read(ctx, core.SystemActor(to), func(tx store.Tx) error {
		providers, err := l.usableProviders(ctx, tx)
		if err != nil {
			return err
		}
		for _, p := range providers {
			if !p.Enabled || !sameIdentityProvider(*origin, p) {
				continue
			}
			if reason, _ := domainRefusal(p, sso.Identity{Email: user.Email}); reason != "" {
				continue
			}
			linked, agrees, err := identityAgrees(ctx, tx, p.ID, ident.Subject, user.ID)
			if err != nil {
				return err
			}
			if agrees {
				route = &ssoRoute{provider: p, subject: ident.Subject, email: ident.Email, linked: linked,
					factor: factorCarries(*origin, p)}
				return nil
			}
		}
		return nil
	})
	return route, err
}

// ssoOrigin reads the enabled provider a session's method names in its own
// tenant and the identity it links to the account, or nil when either is
// gone.
func (l *Local) ssoOrigin(ctx context.Context, tenantID, key, userID string) (*core.SSOProvider, *core.UserIdentity, error) {
	var (
		provider *core.SSOProvider
		ident    *core.UserIdentity
	)
	err := l.read(ctx, core.SystemActor(tenantID), func(tx store.Tx) error {
		p, err := tx.GetSSOProvider(ctx, key)
		if err != nil {
			return err
		}
		i, err := tx.GetUserIdentityByUser(ctx, p.ID, userID)
		if err != nil {
			return err
		}
		if p.Instance != nil {
			on, err := l.instanceOn(ctx, tx)
			if err != nil {
				return err
			}
			p.Enabled = p.Enabled && on
		}
		provider, ident = p, i
		return nil
	})
	if core.IsKind(err, core.KindNotFound) {
		return nil, nil, nil
	}
	if err != nil || !provider.Enabled {
		return nil, nil, err
	}
	return provider, ident, nil
}

// sameIdentityProvider reports whether two providers sign people in through
// the same identity provider and client: the same OIDC issuer and client id,
// or the same SAML IdP and service provider entity id. A GitHub provider
// names no issuer and never matches.
func sameIdentityProvider(a, b core.SSOProvider) bool {
	if a.Instance != nil && b.Instance != nil && a.Instance.ID == b.Instance.ID {
		return true
	}
	if a.Kind != b.Kind {
		return false
	}
	switch a.Kind {
	case core.SSOKindOIDC:
		return a.Issuer != "" && a.ClientID != "" && a.Issuer == b.Issuer && a.ClientID == b.ClientID
	case core.SSOKindSAML:
		return a.IdPEntityID != "" && a.IdPEntityID == b.IdPEntityID && spEntityID(a) == spEntityID(b)
	default:
		return false
	}
}

// spEntityID is the entity id a SAML provider presents to its IdP: the one
// set, or its metadata address, which on one host differs only by key.
func spEntityID(p core.SSOProvider) string {
	if p.SPEntityID != "" {
		return p.SPEntityID
	}
	return core.SAMLMetadataPath(p.Key)
}

// identityAgrees reports whether a provider's links leave the subject free to
// sign in the account: linked to it already, or linked to nobody while the
// account has no other subject there.
func identityAgrees(ctx context.Context, tx store.Tx, providerID, subject, userID string) (linked, agrees bool, err error) {
	found, err := tx.GetUserIdentity(ctx, providerID, subject)
	switch {
	case err == nil:
		return true, found.UserID == userID, nil
	case !core.IsKind(err, core.KindNotFound):
		return false, false, err
	}
	_, err = tx.GetUserIdentityByUser(ctx, providerID, userID)
	switch {
	case err == nil:
		return false, false, nil
	case core.IsKind(err, core.KindNotFound):
		return false, true, nil
	default:
		return false, false, err
	}
}

// factorCarries reports whether a second factor proved under provider from
// counts under provider to. When from does not trust the identity provider's
// assertion, the factor was the account's own code, which counts anywhere;
// otherwise to has to trust the same assertion.
func factorCarries(from, to core.SSOProvider) bool {
	if !from.TrustMFA {
		return true
	}
	return to.TrustMFA && slices.Equal(mfaValues(from), mfaValues(to))
}

// mfaValues are the assertion values a provider takes as a second factor,
// sorted.
func mfaValues(p core.SSOProvider) []string {
	if len(p.MFAValues) == 0 {
		return core.DefaultMFAValues
	}
	out := slices.Clone(p.MFAValues)
	slices.Sort(out)
	return out
}

// linkSwitchedIdentity links the subject to the account at the target's
// provider, as a first sign-in through it would, so a session minted there
// can switch on. Like a sign-in, it is written before the second factor.
func (l *Local) linkSwitchedIdentity(ctx context.Context, actor *core.Actor, route *ssoRoute, userID string) error {
	if route.linked {
		return nil
	}
	return l.write(ctx, actor, func(m *mutation) error {
		ident := &core.UserIdentity{ProviderID: route.provider.ID, Subject: route.subject, UserID: userID,
			Email: route.email}
		if err := m.tx.CreateUserIdentity(ctx, ident); err != nil {
			return err
		}
		trail := identityTrail(route.provider, ident)
		return m.Record(auditSSOLink, eventSSOLinked, subjectSSOIdentity, ident.ID, "", nil, trail, trail)
	})
}

// markConfined marks the memberships a session signed in through single
// sign-on cannot switch to, so a switcher does not offer them.
func (l *Local) markConfined(ctx context.Context, out *core.Actor, account *core.User) error {
	token, ok := SessionTokenFrom(ctx)
	if !ok || out.SessionID == "" || out.TokenID != "" || len(out.Memberships) < 2 {
		return nil
	}
	var origin core.SessionOrigin
	err := l.read(ctx, out, func(tx store.Tx) error {
		var err error
		origin, err = tx.GetSessionOrigin(ctx, auth.HashToken(token))
		return err
	})
	if core.IsKind(err, core.KindNotFound) {
		return nil
	}
	if err != nil || !core.IsSSOMethod(origin.Method) {
		return err
	}
	for i := range out.Memberships {
		m := &out.Memberships[i]
		if m.TenantID == out.TenantID {
			continue
		}
		route, err := l.ssoSwitch(ctx, out.TenantID, m.TenantID, origin.Method, account)
		if err != nil {
			return err
		}
		if route == nil {
			m.SwitchRefused = ReasonSSOSessionConfined
		}
	}
	return nil
}

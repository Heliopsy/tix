// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/egress"
	"github.com/heliopsy/tix/internal/sso/ssotest"
	"github.com/heliopsy/tix/internal/store"
)

// ssoTwoTenants is pat in home and other, with home signing people in
// through provider kc of a fake OIDC identity provider.
type ssoTwoTenants struct {
	twoTenants
	idp *ssotest.OIDC
}

func newSSOTwoTenants(t *testing.T, edit func(*core.CreateSSOProviderInput)) ssoTwoTenants {
	t.Helper()
	f := newTwoTenants(t, WithTOTPKey(totpTestKey), WithEgress(egress.Permissive()))
	idp := ssotest.NewOIDC(t, f.clk.Now)
	in := core.CreateSSOProviderInput{Key: "kc", Kind: core.SSOKindOIDC, DisplayName: "Keycloak",
		Issuer: idp.Issuer(), ClientID: idp.ClientID, ClientSecret: idp.ClientSecret}
	if edit != nil {
		edit(&in)
	}
	if _, err := f.l.CreateSSOProvider(authContext(f.homeAdmin), in); err != nil {
		t.Fatalf("CreateSSOProvider: %v", err)
	}
	return ssoTwoTenants{twoTenants: f, idp: idp}
}

// sameIdP is a provider for the other tenant on the fixture's identity
// provider and client, under another key.
func (f ssoTwoTenants) sameIdP() core.SSOProvider {
	return core.SSOProvider{Key: "corp", Kind: core.SSOKindOIDC, DisplayName: "Corp", Enabled: true,
		DefaultRole: core.RoleMember, Issuer: f.idp.Issuer(), ClientID: f.idp.ClientID}
}

// addProvider stores a provider in a tenant as it is, with no discovery.
func (f ssoTwoTenants) addProvider(t *testing.T, scope core.TenantScope, p core.SSOProvider) core.SSOProvider {
	t.Helper()
	ctx := context.Background()
	if err := f.l.store.Update(ctx, scope, func(tx store.Tx) error {
		return tx.CreateSSOProvider(ctx, &p)
	}); err != nil {
		t.Fatalf("storing provider %q: %v", p.Key, err)
	}
	return p
}

// patClaims are pat as the identity provider vouches for her.
func patClaims() map[string]any {
	return map[string]any{"sub": "sub-pat", "email": patEmail, "email_verified": true, "name": "Pat"}
}

// signInSSO signs pat in to home through kc and hands back the session.
func (f ssoTwoTenants) signInSSO(t *testing.T, claims map[string]any) *core.Session {
	t.Helper()
	f.idp.SetClaims(claims)
	ctx := loginContext(f.home)
	begin, err := f.l.BeginSSOLogin(ctx, core.BeginSSOInput{Provider: "kc", RedirectURI: ssoCallback, Next: "/tasks"})
	if err != nil {
		t.Fatalf("BeginSSOLogin: %v", err)
	}
	result, err := f.l.CompleteSSOLogin(ctx, core.CompleteSSOInput{Flow: begin.Flow, Code: f.idp.Grant(begin.AuthURL),
		State: begin.State})
	if err != nil || result.Session == nil {
		t.Fatalf("SSO sign-in = %+v, %v; want a session", result, err)
	}
	if got := f.origin(t, result.Session).Method; got != core.LoginMethodSSO("kc") {
		t.Fatalf("SSO session method = %q, want sso:kc", got)
	}
	return result.Session
}

// switchToOther asks to move a session to the other tenant.
func (f ssoTwoTenants) switchToOther(t *testing.T, from *core.Session) (*core.LoginResult, error) {
	t.Helper()
	return f.l.SwitchTenant(f.sessionContext(t, from, f.sharedHost()), core.SwitchTenantInput{Tenant: "other"})
}

// refusedFor reports whether err refuses a switch with reason.
func refusedFor(err error, reason string) bool {
	var e *core.Error
	return core.IsKind(err, core.KindForbidden) && asError(err, &e) && e.Details["reason"] == reason
}

func TestAnSSOSessionSwitchesOnlyToTheSameIdentityProviderAndClient(t *testing.T) {
	cases := []struct {
		name  string
		edit  func(p *core.SSOProvider)
		allow bool
	}{
		{"same issuer and client", nil, true},
		{"another issuer", func(p *core.SSOProvider) { p.Issuer = "https://elsewhere.example.test" }, false},
		{"same issuer, another client", func(p *core.SSOProvider) { p.ClientID = "other-client" }, false},
		{"the target's provider disabled", func(p *core.SSOProvider) { p.Enabled = false }, false},
		{"the target's allowed domains exclude the email", func(p *core.SSOProvider) {
			p.AllowedDomains = []string{"elsewhere.example.test"}
		}, false},
		{"the target's allowed domains include the email", func(p *core.SSOProvider) {
			p.AllowedDomains = []string{"elsewhere.example.test", "example.com"}
		}, true},
		{"another protocol", func(p *core.SSOProvider) { p.Kind = core.SSOKindGitHub }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newSSOTwoTenants(t, nil)
			p := f.sameIdP()
			if tc.edit != nil {
				tc.edit(&p)
			}
			f.addProvider(t, f.other, p)
			from := f.signInSSO(t, patClaims())

			result, err := f.switchToOther(t, from)
			if !tc.allow {
				if !refusedFor(err, ReasonSSOSessionConfined) {
					t.Fatalf("switch = %+v, %v; want forbidden with %s", result, err, ReasonSSOSessionConfined)
				}
				if !f.sessionLives(t, from) {
					t.Error("a refused switch ended the session")
				}
				return
			}
			if err != nil || result.Session == nil || result.Session.ActorID != f.otherPat.ID {
				t.Fatalf("switch = %+v, %v; want a session for pat's actor in the other tenant", result, err)
			}
			if f.sessionLives(t, from) {
				t.Error("the session switched from still authenticates")
			}
			if got := f.origin(t, result.Session); got.Method != core.LoginMethodSSO("corp") || got.SecondFactor {
				t.Errorf("switched session origin = %+v, want sso:corp with no second factor", got)
			}
			entries := logins(t, f.l, f.otherAdmin)
			if len(entries) != 1 || !strings.Contains(string(entries[0].After), `"method":"switch"`) {
				t.Errorf("the target's sign-ins = %+v, want one with method switch", entries)
			}
		})
	}
}

func TestNoProviderInTheTargetKeepsAnSSOSessionInItsTenant(t *testing.T) {
	f := newSSOTwoTenants(t, nil)
	from := f.signInSSO(t, patClaims())
	if _, err := f.switchToOther(t, from); !refusedFor(err, ReasonSSOSessionConfined) {
		t.Fatalf("switch to a tenant with no provider = %v, want forbidden with %s", err, ReasonSSOSessionConfined)
	}
}

func TestAnSSOSwitchRefusesALinkToAnotherSubject(t *testing.T) {
	f := newSSOTwoTenants(t, nil)
	p := f.addProvider(t, f.other, f.sameIdP())
	ctx := context.Background()
	if err := f.l.store.Update(ctx, f.other, func(tx store.Tx) error {
		return tx.CreateUserIdentity(ctx, &core.UserIdentity{ProviderID: p.ID, Subject: "sub-someone-else",
			UserID: accountID(t, f.l, f.home, f.homePat.ID), Email: patEmail})
	}); err != nil {
		t.Fatal(err)
	}
	from := f.signInSSO(t, patClaims())
	if _, err := f.switchToOther(t, from); !refusedFor(err, ReasonSSOSessionConfined) {
		t.Fatalf("switch where the target links pat to another subject = %v, want forbidden with %s", err,
			ReasonSSOSessionConfined)
	}
}

// A switch links the subject in the target, as a first sign-in there would,
// so the session it mints can switch back.
func TestASwitchedSSOSessionSwitchesBack(t *testing.T) {
	f := newSSOTwoTenants(t, nil)
	f.addProvider(t, f.other, f.sameIdP())
	result, err := f.switchToOther(t, f.signInSSO(t, patClaims()))
	if err != nil || result.Session == nil {
		t.Fatalf("switch = %+v, %v", result, err)
	}
	back, err := f.l.SwitchTenant(f.sessionContext(t, result.Session, f.sharedHost()),
		core.SwitchTenantInput{Tenant: "acme"})
	if err != nil || back.Session == nil || back.Session.TenantID != f.home.TenantID {
		t.Fatalf("switch back = %+v, %v; want a session in home", back, err)
	}
	if got := f.origin(t, back.Session).Method; got != core.LoginMethodSSO("kc") {
		t.Errorf("switched back session method = %q, want sso:kc", got)
	}
}

func TestAnSSOSwitchIgnoresTheTargetsPasswordPolicy(t *testing.T) {
	f := newSSOTwoTenants(t, nil)
	f.addProvider(t, f.other, f.sameIdP())
	ctx := context.Background()
	if err := f.l.store.Unscoped(ctx, func(u store.UnscopedTx) error {
		tenant, err := u.GetTenantByID(ctx, f.other.TenantID)
		if err != nil {
			return err
		}
		tenant.PasswordLogin = core.PasswordLoginDisabled
		return u.UpdateTenant(ctx, tenant)
	}); err != nil {
		t.Fatal(err)
	}

	byPassword, err := signIn(f.l, f.home, patEmail, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.switchToOther(t, byPassword); !refusedFor(err, ReasonPasswordLoginDisabled) {
		t.Fatalf("a password session switching to an SSO only tenant = %v, want %s", err, ReasonPasswordLoginDisabled)
	}
	result, err := f.switchToOther(t, f.signInSSO(t, patClaims()))
	if err != nil || result.Session == nil {
		t.Fatalf("an SSO session switching to an SSO only tenant = %+v, %v; want a session", result, err)
	}
}

func TestAnSSOSwitchMeetsTheTargetsSecondFactorPolicy(t *testing.T) {
	asserted := func() map[string]any {
		claims := patClaims()
		claims["amr"] = []string{"pwd", "mfa"}
		return claims
	}
	trusting := func(in *core.CreateSSOProviderInput) { in.TrustMFA = true }

	t.Run("a session with no factor is told to set one up", func(t *testing.T) {
		f := newSSOTwoTenants(t, nil)
		f.addProvider(t, f.other, f.sameIdP())
		requireTOTP(t, f.l, f.other, core.SurfaceWeb)
		if _, err := f.switchToOther(t, f.signInSSO(t, patClaims())); !refusedFor(err, ReasonSecondFactorRequired) {
			t.Fatalf("switch = %v, want forbidden with %s", err, ReasonSecondFactorRequired)
		}
	})

	t.Run("an asserted factor the target does not trust does not count", func(t *testing.T) {
		f := newSSOTwoTenants(t, trusting)
		f.addProvider(t, f.other, f.sameIdP())
		requireTOTP(t, f.l, f.other, core.SurfaceWeb)
		from := f.signInSSO(t, asserted())
		if !f.origin(t, from).SecondFactor {
			t.Fatal("a trusted mfa assertion did not count as a second factor in home")
		}
		if _, err := f.switchToOther(t, from); !refusedFor(err, ReasonSecondFactorRequired) {
			t.Fatalf("switch = %v, want forbidden with %s", err, ReasonSecondFactorRequired)
		}
	})

	t.Run("an asserted factor the target trusts counts", func(t *testing.T) {
		f := newSSOTwoTenants(t, trusting)
		p := f.sameIdP()
		p.TrustMFA = true
		f.addProvider(t, f.other, p)
		requireTOTP(t, f.l, f.other, core.SurfaceWeb)
		result, err := f.switchToOther(t, f.signInSSO(t, asserted()))
		if err != nil || result.Session == nil {
			t.Fatalf("switch = %+v, %v; want a session", result, err)
		}
		if got := f.origin(t, result.Session); !got.SecondFactor || got.Method != core.LoginMethodSSO("corp") {
			t.Errorf("switched session origin = %+v, want sso:corp with a second factor", got)
		}
	})
}

func TestWhoAmIMarksTheTenantsAnSSOSessionCannotSwitchTo(t *testing.T) {
	f := newSSOTwoTenants(t, nil)
	from := f.signInSSO(t, patClaims())
	refused := func() string {
		t.Helper()
		me, err := f.l.WhoAmI(f.sessionContext(t, from, f.sharedHost()))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range me.Memberships {
			if m.TenantID == f.home.TenantID && m.SwitchRefused != "" {
				t.Errorf("the current tenant is marked %q", m.SwitchRefused)
			}
			if m.TenantID == f.other.TenantID {
				return m.SwitchRefused
			}
		}
		t.Fatalf("whoami lists no membership in the other tenant: %+v", me.Memberships)
		return ""
	}
	if got := refused(); got != ReasonSSOSessionConfined {
		t.Errorf("other with no provider is marked %q, want %s", got, ReasonSSOSessionConfined)
	}
	f.addProvider(t, f.other, f.sameIdP())
	if got := refused(); got != "" {
		t.Errorf("other with a provider of the same issuer and client is marked %q, want nothing", got)
	}

	byPassword, err := signIn(f.l, f.home, patEmail, testPassword)
	if err != nil {
		t.Fatal(err)
	}
	me, err := f.l.WhoAmI(f.sessionContext(t, byPassword, f.sharedHost()))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range me.Memberships {
		if m.SwitchRefused != "" {
			t.Errorf("a password session's membership %s is marked %q", m.TenantKey, m.SwitchRefused)
		}
	}
}

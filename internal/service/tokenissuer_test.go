// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// issuerFixture is an admin, boss, who mints tokens for an agent.
type issuerFixture struct {
	l     *Local
	scope core.TenantScope
	admin *core.Actor
	boss  *core.Actor
	agent core.Actor
}

func newIssuerFixture(t *testing.T) issuerFixture {
	t.Helper()
	l, _, scope, admin := newLocal(t)
	u, _ := personWithToken(t, l, scope, admin, "boss", core.RoleAdmin)
	boss := &core.Actor{ID: u.ID, TenantID: admin.TenantID, Kind: core.ActorUser, Handle: "boss",
		Role: core.RoleAdmin}
	agent := core.Actor{Kind: core.ActorAgent, Handle: "bot"}
	bg := context.Background()
	if err := l.store.Update(bg, scope, func(tx store.Tx) error { return tx.CreateActor(bg, &agent) }); err != nil {
		t.Fatal(err)
	}
	return issuerFixture{l: l, scope: scope, admin: admin, boss: boss, agent: agent}
}

// standing reads a token the way every request does.
func (f issuerFixture) standing(t *testing.T, tokenID string) *core.APIToken {
	t.Helper()
	var out *core.APIToken
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		tok, err := tx.GetToken(bg, tokenID)
		if err != nil {
			return err
		}
		out, err = TokenStanding(bg, tx, tok)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func (f issuerFixture) mint(t *testing.T, by *core.Actor, scopes ...core.Scope) *core.IssuedToken {
	t.Helper()
	tok, err := f.l.CreateToken(authContext(by), core.CreateTokenInput{Name: "bot-" + by.Handle,
		ActorID: f.agent.ID, Scopes: scopes})
	if err != nil {
		t.Fatalf("minting the agent's token: %v", err)
	}
	return tok
}

// An admin who hands an agent a token stays answerable for it: demoting the
// admin narrows the agent's token to what the admin may do now, and removing
// the admin ends it, as both already do to the admin's own tokens.
func TestAnAgentTokenFollowsItsIssuersMembership(t *testing.T) {
	f := newIssuerFixture(t)
	tok := f.mint(t, f.boss, core.ScopeAll)
	if tok.IssuedBy != f.boss.ID {
		t.Fatalf("issued_by = %q, want the admin who minted it", tok.IssuedBy)
	}
	if got := f.standing(t, tok.ID); got == nil || !slices.Contains(got.Scopes, core.ScopeAll) {
		t.Fatalf("standing while the issuer is an admin = %+v, want *", got)
	}

	member := core.RoleMember
	if _, err := f.l.UpdateUser(authContext(f.admin), f.boss.ID, core.UpdateUserInput{Role: &member}); err != nil {
		t.Fatalf("demoting the issuer: %v", err)
	}
	got := f.standing(t, tok.ID)
	if got == nil {
		t.Fatal("a demoted issuer's agent token was refused; want it narrowed")
	}
	holder := &core.Actor{Scopes: got.Scopes}
	if holder.HasScope(core.ScopeUserAdmin) || !holder.HasScope(core.ScopeTaskWrite) {
		t.Errorf("scopes after demoting the issuer = %v, want a member's", got.Scopes)
	}

	if err := f.l.RemoveMember(authContext(f.admin), f.boss.ID); err != nil {
		t.Fatalf("removing the issuer: %v", err)
	}
	if got := f.standing(t, tok.ID); got != nil {
		t.Errorf("standing after removing the issuer = %+v, want refused", got)
	}
}

// A token the shell holding the database, or an actor that is not a member
// person, minted names no issuer and keeps what it was minted with.
func TestAnAgentTokenWithNoIssuerHoldsItsScopes(t *testing.T) {
	f := newIssuerFixture(t)
	tok := f.mint(t, f.admin, core.ScopeAll)
	if tok.IssuedBy != "" {
		t.Fatalf("issued_by = %q, want none", tok.IssuedBy)
	}
	if got := f.standing(t, tok.ID); got == nil || !slices.Contains(got.Scopes, core.ScopeAll) {
		t.Errorf("standing = %+v, want *", got)
	}
}

// Rotating keeps the agent answerable: by the agent itself the issuer carries
// over, by another admin that admin becomes the issuer.
func TestRotatingAnAgentTokenKeepsAnIssuer(t *testing.T) {
	f := newIssuerFixture(t)
	tok := f.mint(t, f.boss, core.ScopeTaskRead, core.ScopeTokenAdmin)
	self := &core.Actor{ID: f.agent.ID, TenantID: f.admin.TenantID, Kind: core.ActorAgent, Handle: "bot",
		Scopes: tok.Scopes, TokenID: tok.ID}
	again, err := f.l.RotateToken(authContext(self), tok.ID, core.RotateTokenInput{})
	if err != nil {
		t.Fatalf("rotating as the agent: %v", err)
	}
	if again.IssuedBy != f.boss.ID {
		t.Errorf("issuer after the agent rotated = %q, want %q", again.IssuedBy, f.boss.ID)
	}
	u, _ := personWithToken(t, f.l, f.scope, f.admin, "carol", core.RoleAdmin)
	carol := &core.Actor{ID: u.ID, TenantID: f.admin.TenantID, Kind: core.ActorUser, Handle: "carol",
		Role: core.RoleAdmin}
	third, err := f.l.RotateToken(authContext(carol), again.ID, core.RotateTokenInput{})
	if err != nil {
		t.Fatalf("rotating as another admin: %v", err)
	}
	if third.IssuedBy != carol.ID {
		t.Errorf("issuer after another admin rotated = %q, want %q", third.IssuedBy, carol.ID)
	}
}

// An agent minting for another agent passes on its own issuer, so a chain of
// agents still ends at a person.
func TestAnAgentMintingPassesOnItsIssuer(t *testing.T) {
	f := newIssuerFixture(t)
	tok := f.mint(t, f.boss, core.ScopeTaskRead, core.ScopeTokenAdmin)
	other := core.Actor{Kind: core.ActorAgent, Handle: "bot2"}
	bg := context.Background()
	if err := f.l.store.Update(bg, f.scope, func(tx store.Tx) error { return tx.CreateActor(bg, &other) }); err != nil {
		t.Fatal(err)
	}
	self := &core.Actor{ID: f.agent.ID, TenantID: f.admin.TenantID, Kind: core.ActorAgent, Handle: "bot",
		Scopes: tok.Scopes, TokenID: tok.ID}
	child, err := f.l.CreateToken(authContext(self), core.CreateTokenInput{Name: "bot2", ActorID: other.ID,
		Scopes: []core.Scope{core.ScopeTaskRead}})
	if err != nil {
		t.Fatalf("minting as the agent: %v", err)
	}
	if child.IssuedBy != f.boss.ID {
		t.Errorf("issuer of the agent's token = %q, want %q", child.IssuedBy, f.boss.ID)
	}
}

// A provisioning scope handed to an agent keeps working only while its issuer
// is a tenant admin. The tenant's own SCIM token names no issuer, so it keeps
// provisioning after the admin who enabled SCIM leaves.
func TestTheProvisioningScopeNeedsItsIssuerToStayAnAdmin(t *testing.T) {
	f := newIssuerFixture(t)
	handed := f.mint(t, f.boss, core.ScopeSCIMProvision)
	if _, err := f.l.EnableSCIM(authContext(f.boss)); err != nil {
		t.Fatalf("EnableSCIM: %v", err)
	}
	var own *core.APIToken
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		found, err := tx.GetLiveTokenByName(bg, core.SCIMTokenName)
		own = found
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if own.IssuedBy != "" {
		t.Fatalf("the SCIM token's issued_by = %q, want none", own.IssuedBy)
	}
	if got := f.standing(t, handed.ID); got == nil || !slices.Contains(got.Scopes, core.ScopeSCIMProvision) {
		t.Fatalf("standing = %+v, want scim:provision", got)
	}
	member := core.RoleMember
	if _, err := f.l.UpdateUser(authContext(f.admin), f.boss.ID, core.UpdateUserInput{Role: &member}); err != nil {
		t.Fatalf("demoting the issuer: %v", err)
	}
	if got := f.standing(t, handed.ID); got != nil && slices.Contains(got.Scopes, core.ScopeSCIMProvision) {
		t.Errorf("standing after demoting the issuer = %v, want scim:provision gone", got.Scopes)
	}
	if err := f.l.RemoveMember(authContext(f.admin), f.boss.ID); err != nil {
		t.Fatalf("removing the issuer: %v", err)
	}
	if got := f.standing(t, own.ID); got == nil || !slices.Contains(got.Scopes, core.ScopeSCIMProvision) {
		t.Errorf("the SCIM token after its admin left = %+v, want it working", got)
	}
}

// Configuring single sign-on or SCIM grants the roles it maps to whoever the
// identity provider vouches for, so a delegate without the whole admin role
// cannot make either hand out admin.
func TestSSOAndSCIMRolesAreCappedByTheCaller(t *testing.T) {
	l, _, scope, admin := newLocalWith(t, WithTOTPKey(totpTestKey))
	staff, _ := personWithToken(t, l, scope, admin, "staff", core.RoleMember)
	delegate := &core.Actor{ID: staff.ID, TenantID: admin.TenantID, Kind: core.ActorUser, Handle: "staff",
		Scopes:  append([]core.Scope{core.ScopeSSOAdmin, core.ScopeTenantAdmin}, core.RoleMember.Scopes()...),
		TokenID: "delegate-token"}
	ctx := authContext(delegate)
	oidc := func(key string, role core.Role, mapping map[string]core.Role) core.CreateSSOProviderInput {
		return core.CreateSSOProviderInput{Key: key, Kind: core.SSOKindOIDC, Issuer: "https://id.example",
			ClientID: "c", AutoCreate: true, DefaultRole: role, RoleMapping: mapping}
	}
	adminRole := core.RoleAdmin

	refused := []struct {
		name, field string
		do          func() error
	}{
		{"a provider defaulting to admin", "default_role", func() error {
			_, err := l.CreateSSOProvider(ctx, oidc("a", core.RoleAdmin, nil))
			return err
		}},
		{"a provider mapping a group to admin", "role_mapping", func() error {
			_, err := l.CreateSSOProvider(ctx, oidc("b", core.RoleMember, map[string]core.Role{"ops": core.RoleAdmin}))
			return err
		}},
		{"raising a provider's default to admin", "default_role", func() error {
			if _, err := l.CreateSSOProvider(authContext(admin), oidc("c", core.RoleViewer, nil)); err != nil {
				return err
			}
			_, err := l.UpdateSSOProvider(ctx, "c", core.UpdateSSOProviderInput{DefaultRole: &adminRole})
			return err
		}},
		{"mapping a SCIM group to admin", "role", func() error {
			_, err := l.MapSCIMGroup(ctx, core.SCIMGroupRoleInput{Group: "ops", Role: core.RoleAdmin})
			return err
		}},
		{"minting the SCIM token", "", func() error {
			_, err := l.EnableSCIM(ctx)
			return err
		}},
	}
	for _, tc := range refused {
		err := tc.do()
		if !core.IsKind(err, core.KindForbidden) || core.FieldOf(err) != tc.field {
			t.Errorf("%s: %v (field %q), want forbidden naming %q", tc.name, err, core.FieldOf(err), tc.field)
		}
	}
	if _, err := l.CreateSSOProvider(ctx, oidc("d", core.RoleMember, map[string]core.Role{"dev": core.RoleMember})); err != nil {
		t.Errorf("a provider defaulting to member: %v", err)
	}
	if _, err := l.MapSCIMGroup(ctx, core.SCIMGroupRoleInput{Group: "dev", Role: core.RoleMember}); err != nil {
		t.Errorf("mapping a SCIM group to member: %v", err)
	}
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// ReasonAccountInOtherTenants is the detail a refused account change carries
// when the person also belongs to another tenant.
const ReasonAccountInOtherTenants = "account_in_other_tenants"

// ReasonLastAdmin is the detail a refused removal or demotion carries when it
// would leave the tenant with no admin.
const ReasonLastAdmin = "last_admin"

// globalStandingKey marks a context inTenant built for a global admin, whose
// actor stands in a tenant it is not a member of and so cannot be looked up
// there to confirm the standing again.
type globalStandingKey struct{}

// withGlobalStanding returns a context marked as a global admin's standing,
// carrying the global admin's account so a change it makes can name them.
func withGlobalStanding(ctx context.Context, by actingAccount) context.Context {
	by.global = true
	return context.WithValue(ctx, globalStandingKey{}, by)
}

// globalStanding reports whether inTenant marked ctx.
func globalStanding(ctx context.Context) bool {
	_, ok := ctx.Value(globalStandingKey{}).(actingAccount)
	return ok
}

// membershipsOf lists every tenant an account holds a membership in.
func (l *Local) membershipsOf(ctx context.Context, userID string) ([]core.AccountMembership, error) {
	var out []core.AccountMembership
	err := l.store.ViewUnscoped(ctx, func(u store.UnscopedTx) error {
		var err error
		out, err = u.ListMemberships(ctx, userID)
		return err
	})
	return out, err
}

// memberElsewhere reports whether an account holds a membership in any tenant
// but tenantID.
func (l *Local) memberElsewhere(ctx context.Context, userID, tenantID string) (bool, error) {
	found, err := l.membershipsOf(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, m := range found {
		if m.TenantID != tenantID {
			return true, nil
		}
	}
	return false, nil
}

// accountReach is what the caller may do to the account behind a user of its
// tenant: change the account itself, or only the person's standing here.
type accountReach struct {
	// elsewhere is whether the person belongs to another tenant too.
	elsewhere bool
	// account is whether the caller may change the account: the person is in
	// this tenant only, or the caller is a global admin.
	account bool
}

// reachOver decides how far a tenant administrator's change to one of its
// users may go. Password, second factor and the account-wide disabled state
// reach every tenant the person belongs to, so for somebody who also belongs
// to another tenant only a global admin may change them; anything else would
// let an administrator of one tenant take over a person who works in another.
//
// It is read before the write that acts on it, because the listing crosses
// tenants and the write is bound to one. A membership granted between the two
// is granted by a global admin or by the person, and neither is the threat.
func (l *Local) reachOver(ctx context.Context, account *core.User, tenantID string) (accountReach, error) {
	elsewhere, err := l.memberElsewhere(ctx, account.ID, tenantID)
	if err != nil || !elsewhere {
		return accountReach{account: err == nil}, err
	}
	out := accountReach{elsewhere: true}
	if globalStanding(ctx) {
		out.account = true
		return out, nil
	}
	if out.account, err = l.globalAllowed(ctx); err != nil {
		return accountReach{}, err
	}
	return out, nil
}

// errAccountInOtherTenants is the refusal of an account change a tenant
// administrator may not make. It names no other tenant.
func errAccountInOtherTenants() error {
	return core.Forbidden("this person also belongs to another tenant, so only they or a global admin "+
		"can change their password, second factor or account").
		WithDetail("reason", ReasonAccountInOtherTenants)
}

// accountForUser reads the account behind a user of the caller's tenant.
func (l *Local) accountForUser(ctx context.Context, actor *core.Actor, id string) (*core.User, error) {
	var out *core.User
	err := l.read(ctx, actor, func(tx store.Tx) error {
		u, _, err := ownUser(ctx, tx, id)
		out = u
		return err
	})
	return out, err
}

// StandingWithdrawn reports whether an actor's credentials must stop working
// now: the actor is disabled in its tenant, or its account is disabled. It is
// read on every request, because a disabled account has sessions and tokens in
// every tenant it belongs to and a transaction can revoke them in one only.
func StandingWithdrawn(ctx context.Context, tx store.Tx, actorID string) (bool, error) {
	a, err := tx.GetActor(ctx, actorID)
	if core.IsKind(err, core.KindNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if a.DisabledAt != nil {
		return true, nil
	}
	if a.UserID == "" {
		return false, nil
	}
	u, err := tx.GetUser(ctx, a.UserID)
	if core.IsKind(err, core.KindNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return u.DisabledAt != nil, nil
}

// TokenStanding returns a token as it may be used now, or nil when it must
// stop working. Besides StandingWithdrawn, a person's token needs the person
// to be a member of the tenant still, and its scopes are narrowed to what the
// membership's role grants today, so removing or demoting somebody reaches the
// tokens they minted before. A token minted for another actor, an agent's
// above all, is held the same way to the person who issued it, and a token
// acting as an agent somebody owns to its owner as well, whoever issued it. A
// token with neither acting as an agent holds what it was minted with.
func TokenStanding(ctx context.Context, tx store.Tx, tok *core.APIToken) (*core.APIToken, error) {
	withdrawn, err := StandingWithdrawn(ctx, tx, tok.ActorID)
	if err != nil || withdrawn {
		return nil, err
	}
	a, err := tx.GetActor(ctx, tok.ActorID)
	if err != nil {
		return nil, err
	}
	out := *tok
	if a.UserID != "" {
		role, err := memberRole(ctx, tx, a.ID)
		if err != nil || role == "" {
			return nil, err
		}
		out.Scopes = authz.New().TokenScopes(out.Scopes, role)
	}
	for _, person := range tokenAnswersTo(a, tok) {
		if withdrawn, err := StandingWithdrawn(ctx, tx, person); err != nil || withdrawn {
			return nil, err
		}
		role, err := memberRole(ctx, tx, person)
		if err != nil || role == "" {
			return nil, err
		}
		out.Scopes = authz.New().IssuedScopes(out.Scopes, role)
	}
	return &out, nil
}

// tokenAnswersTo are the people other than its own actor whose rights bound a
// token: the person who issued it for another actor, and the owner of the
// agent it acts as.
func tokenAnswersTo(holder *core.Actor, tok *core.APIToken) []string {
	var out []string
	if tok.IssuedBy != "" && tok.IssuedBy != tok.ActorID {
		out = append(out, tok.IssuedBy)
	}
	if holder.Kind == core.ActorAgent && holder.OwnerID != "" && !slices.Contains(out, holder.OwnerID) {
		out = append(out, holder.OwnerID)
	}
	return out
}

// memberRole is an actor's role in the tenant, empty when it is not a member.
func memberRole(ctx context.Context, tx store.Tx, actorID string) (core.Role, error) {
	mem, err := tx.GetMember(ctx, actorID)
	if core.IsKind(err, core.KindNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return mem.Role, nil
}

// tokenIssuer is the person a token minted now for target answers to: the
// caller when it is a member person minting for somebody else, the issuer of
// the caller's own token when an agent mints, and otherwise inherited, which
// is empty on a fresh token. The shell holding the database and a global
// admin standing in a tenant are not members, so they issue nothing.
func tokenIssuer(ctx context.Context, tx store.Tx, caller *core.Actor, target, inherited string) (string, error) {
	if core.DirectStoreFrom(ctx) || globalStanding(ctx) || caller.ID == target {
		return inherited, nil
	}
	a, err := tx.GetActor(ctx, caller.ID)
	if core.IsKind(err, core.KindNotFound) {
		return inherited, nil
	}
	if err != nil {
		return "", err
	}
	if a.UserID == "" {
		return agentIssuer(ctx, tx, caller, inherited)
	}
	role, err := memberRole(ctx, tx, a.ID)
	if err != nil || role == "" {
		return inherited, err
	}
	return a.ID, nil
}

// agentIssuer carries the issuer of the token an agent authenticated with on
// to a token it mints, so a chain of agents still answers to one person.
func agentIssuer(ctx context.Context, tx store.Tx, caller *core.Actor, inherited string) (string, error) {
	if caller.TokenID == "" {
		return inherited, nil
	}
	own, err := tx.GetToken(ctx, caller.TokenID)
	if core.IsKind(err, core.KindNotFound) {
		return inherited, nil
	}
	if err != nil {
		return "", err
	}
	if own.IssuedBy != "" {
		return own.IssuedBy, nil
	}
	return inherited, nil
}

// describeAccount fills in what WhoAmI tells a caller about themselves. Every
// credential learns its tenant's key, name, icon and resolved theme, which every
// member sees on every page anyway. A person also learns their account, and
// for an interactive credential (a session, an SSH sign-in, a shell holding
// the database) or a token carrying account:read every tenant the account is
// a member of. A token without that scope says nothing about its owner's
// other tenants, so an agent's token in one tenant cannot list where else its
// owner works.
//
// A token's actor reads as an agent whoever it was minted for, so a token is
// looked up by the actor it acts as: a person's token finds their account, an
// agent's finds none.
func (l *Local) describeAccount(ctx context.Context, out *core.Actor) error {
	var account *core.User
	if err := l.read(ctx, out, func(tx store.Tx) error {
		if t, err := tx.GetTenant(ctx); err == nil {
			out.TenantKey, out.TenantName = t.Key, t.Name
			out.TenantIcon, out.TenantIconName, out.TenantIconImage = t.Icon, t.IconName, t.IconImage
			theme := l.ResolveTheme(t)
			out.Theme = &theme
		}
		features, err := l.featuresOn(ctx, tx)
		if err != nil {
			return err
		}
		out.Features = features
		levels, on, err := l.levelsIn(ctx, tx, out)
		if err != nil {
			return err
		}
		if on {
			out.Ceilings = levels.Report()
		}
		sight, sightOn, err := l.sightIn(ctx, tx, out)
		if err != nil {
			return err
		}
		if sightOn {
			out.EffectiveVisibility = sight.Mode()
		}
		if err := ownAvatar(ctx, tx, out); err != nil {
			return err
		}
		if out.Kind != core.ActorUser && out.TokenID == "" {
			return nil
		}
		u, err := accountOfActor(ctx, tx, out.ID)
		if core.IsKind(err, core.KindNotFound) {
			return nil
		}
		account = u
		return err
	}); err != nil || account == nil {
		return err
	}
	out.AccountID, out.Email = account.ID, account.Email
	standing, err := l.factorStandingOf(ctx, out)
	if err != nil {
		return err
	}
	out.SecondFactorDue = standing.due()
	out.SecondFactorEnrollmentRequired = standing.gated(l.clock.Now())
	if out.TokenID != "" && !out.HasScope(core.ScopeAccountRead) {
		return nil
	}
	found, err := l.membershipsOf(ctx, account.ID)
	if err != nil {
		return err
	}
	out.Memberships = found
	return l.markConfined(ctx, out, account)
}

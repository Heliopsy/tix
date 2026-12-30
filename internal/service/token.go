// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Event types for API token lifecycle.
const (
	eventTokenCreated core.EventType = "token.created"
	eventTokenRevoked core.EventType = "token.revoked"
	eventTokenRotated core.EventType = "token.rotated"
)

// Audit actions recorded for API tokens.
//
// Revoking somebody else's credential is its own action rather than a field
// inside token.revoke. An operator reading the trail after a leak asks who
// killed the token and whether it was theirs to kill, and that has to be
// answerable from the action, because the trail is filtered by action and not
// by a payload field.
// #nosec G101 -- audit action names, not credentials.
const (
	auditTokenCreate      = "token.create"
	auditTokenRevoke      = "token.revoke"
	auditTokenRevokeOther = "token.revoke_other"
	auditTokenRotate      = "token.rotate"
	auditTokenRotateOther = "token.rotate_other"
)

// checkScopeGrant refuses a token carrying a scope its creator does not hold,
// because minting one would be a privilege escalation with no audit trail.
func checkScopeGrant(actor *core.Actor, scopes []core.Scope) error {
	for _, s := range scopes {
		if actor.HasScope(s) {
			continue
		}
		return core.Forbidden("a token cannot be granted scopes its creator does not hold").
			WithDetail("scope", string(s))
	}
	return nil
}

// withoutScope returns scopes less one.
func withoutScope(scopes []core.Scope, drop core.Scope) []core.Scope {
	out := make([]core.Scope, 0, len(scopes))
	for _, s := range scopes {
		if s != drop {
			out = append(out, s)
		}
	}
	return out
}

// targetIsOwnPerson refuses an account:read token for anybody but the caller's
// own actor, and for an actor that is not a person. An administrator minting
// tokens for other actors would otherwise read their accounts. A shell holding
// the database already holds every account, so it may mint one for anybody.
func targetIsOwnPerson(ctx context.Context, tx store.Tx, caller, target *core.Actor, shell bool) error {
	refused := core.Forbidden("a token carries %s only for its owner's own account", core.ScopeAccountRead).
		WithDetail("scope", string(core.ScopeAccountRead))
	if target.ID != caller.ID && !shell {
		return refused
	}
	switch _, err := accountOfActor(ctx, tx, target.ID); {
	case err == nil:
		return nil
	case core.IsKind(err, core.KindNotFound):
		return refused
	default:
		return err
	}
}

// targetIsGlobalAdmin refuses a global:admin token for an actor whose user is
// not a global admin. The scope is checked again on every call, but a token
// that could never use it should not be minted to look as if it could.
func targetIsGlobalAdmin(ctx context.Context, tx store.Tx, target *core.Actor) error {
	u, err := accountOfActor(ctx, tx, target.ID)
	if err == nil && u.GlobalAdmin && u.DisabledAt == nil {
		return nil
	}
	if err != nil && !core.IsKind(err, core.KindNotFound) {
		return err
	}
	return core.Forbidden("a token carries global:admin only when the actor it acts as is a global admin").
		WithDetail("scope", string(core.ScopeGlobalAdmin))
}

// tokenActor resolves the actor a token acts as, defaulting to the caller.
func tokenActor(ctx context.Context, tx store.Tx, actor *core.Actor, ref string) (*core.Actor, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return tx.GetActor(ctx, actor.ID)
	}
	return lookupActor(ctx, tx, ref)
}

// CreateToken mints an API token whose value is returned exactly once.
// --project accepts either the project's key or its identifier, resolved the
// same way a task reference resolves a project key.
func (l *Local) CreateToken(ctx context.Context, in core.CreateTokenInput) (*core.IssuedToken, error) {
	// The coarse check runs on the caller's own holding and the project as
	// given, before either is resolved, so a pinned or script token is refused
	// without disclosing whether the actor or the project even exists.
	actor, err := l.tokenCaller(ctx, authz.TokenHolder{ProjectID: in.ProjectID})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if in.Ceiling != "" {
		if err := levelsOnFor(actor, "ceiling"); err != nil {
			return nil, err
		}
	}
	if err := visibilityOnFor(actor, in.Visibility, "visibility"); err != nil {
		return nil, err
	}
	in.Visibility = shownMode(in.Visibility)
	if slices.Contains(in.Scopes, core.ScopeCaldav) {
		return nil, core.Invalid("a %s token is an app password; create one with tix dav password create",
			core.ScopeCaldav).WithDetail(core.DetailField, "scopes")
	}
	if err := l.checkMintScopes(ctx, actor, in.Scopes); err != nil {
		return nil, err
	}

	var out *core.IssuedToken
	err = l.write(ctx, actor, func(m *mutation) error {
		target, err := tokenActor(ctx, m.tx, actor, in.ActorID)
		if err != nil {
			return err
		}
		if err := l.mayManageTokensOf(ctx, actor, target, in.ProjectID); err != nil {
			return err
		}
		if err := checkMintTarget(ctx, m.tx, actor, target, in.Scopes); err != nil {
			return err
		}
		if strings.TrimSpace(in.ProjectID) != "" {
			project, err := pinnableProject(ctx, m.tx, in.ProjectID)
			if err != nil {
				return err
			}
			in.ProjectID = project.ID
		}
		in.ActorID = target.ID
		if err := checkTokenName(ctx, m.tx, target.ID, in.Name); err != nil {
			return err
		}
		if in.ExpiresAt, err = l.selfServiceExpiry(ctx, m.tx, actor, in.ExpiresAt); err != nil {
			return err
		}
		issuer, err := tokenIssuer(ctx, m.tx, actor, target.ID, "")
		if err != nil {
			return err
		}
		if err := mintableMode(ctx, m.tx, actor, in.Visibility); err != nil {
			return err
		}

		minted, err := auth.MintAPIToken(l.clock, actor.TenantID, in)
		if err != nil {
			return err
		}
		withholdReplay(ctx)
		tok := minted.Issued.APIToken
		tok.IssuedBy = issuer
		if err := m.tx.CreateToken(ctx, &tok, minted.Hash); err != nil {
			return err
		}
		minted.Issued.APIToken = tok
		out = minted.Issued
		return m.Record(auditTokenCreate, eventTokenCreated, "api_token", tok.ID, tok.ProjectID, nil, tok,
			map[string]any{"name": tok.Name, "actor_id": tok.ActorID, "scopes": scopeStrings(tok.Scopes),
				"require_claim": tok.RequireClaim, "visibility": string(tok.Visibility.Or())})
	})
	if err != nil {
		return nil, err
	}
	if !actor.LevelsOn {
		out.Ceiling = ""
	}
	if !actor.SightOn {
		out.Visibility = ""
	}
	return out, nil
}

// tokenCaller is the caller of a token operation, with its project scopes,
// once the policy has allowed it to manage a token held as h. An empty
// holder actor means the caller's own, the coarse check made before the
// holder is known; the precise one is mayManageTokensOf.
func (l *Local) tokenCaller(ctx context.Context, h authz.TokenHolder) (*core.Actor, error) {
	actor, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	if h.ActorID == "" {
		h.ActorID = actor.ID
	}
	if err := l.policy.CanManageToken(actor, h); err != nil {
		noteDenied(ctx, actor, err)
		return nil, err
	}
	if err := l.requireFactor(ctx, actor); err != nil {
		return nil, err
	}
	return actor, nil
}

// holderOf is whose a token acting as target is: the actor, and its owner
// when it is an agent.
func holderOf(target *core.Actor, projectID string) authz.TokenHolder {
	h := authz.TokenHolder{ActorID: target.ID, ProjectID: projectID}
	if target.Kind == core.ActorAgent {
		h.OwnerID = target.OwnerID
	}
	return h
}

// mayManageTokensOf asks the policy whether the caller may manage the tokens
// acting as target, now that it is resolved.
func (l *Local) mayManageTokensOf(ctx context.Context, actor, target *core.Actor, projectID string) error {
	if err := l.policy.CanManageToken(actor, holderOf(target, projectID)); err != nil {
		noteDenied(ctx, actor, err)
		return err
	}
	return nil
}

// strangersToken answers a token the caller may not manage. Without
// token:admin a token that is neither the caller's nor its agent's is not
// found, as an identifier naming nothing is, so trying one discloses neither
// that it exists nor whose it is. refused is the policy's answer otherwise.
func strangersToken(actor *core.Actor, h authz.TokenHolder, ref string, refused error) error {
	if h.Speaks(actor) || actor.HasScope(core.ScopeTokenAdmin) {
		return refused
	}
	return core.NotFound("api token %q", ref)
}

// pinnableProject resolves the project a token is pinned to. A project hidden
// from the caller, by a restriction, a grant of none or the caller's own pin,
// is not found, as lookupProject answers it: a token cannot reach a project
// its issuer cannot see.
func pinnableProject(ctx context.Context, tx store.Tx, ref string) (*core.Project, error) {
	return lookupProject(ctx, tx, ref)
}

// selfServiceExpiry caps a token minted by a token without token:admin at the
// minting token's own expiry, as an app password is, so a person's sign-in
// token cannot mint a credential that outlives it.
func (l *Local) selfServiceExpiry(ctx context.Context, tx store.Tx, actor *core.Actor, expires *time.Time) (*time.Time, error) {
	if actor.HasScope(core.ScopeTokenAdmin) {
		return expires, nil
	}
	return withinMinter(ctx, tx, actor, expires)
}

// checkMintScopes is the ceiling on what a caller may mint, checked before the
// transaction: every scope must be one the caller holds, global:admin needs a
// global admin, and account:read a caller that is not a token lacking it.
func (l *Local) checkMintScopes(ctx context.Context, actor *core.Actor, scopes []core.Scope) error {
	if slices.Contains(scopes, core.ScopeGlobalAdmin) {
		if _, err := l.authorizeGlobal(ctx); err != nil {
			return err
		}
	}
	if slices.Contains(scopes, core.ScopeAccountRead) && actor.TokenID != "" && !actor.HasScope(core.ScopeAccountRead) {
		return core.Forbidden("a token without %s cannot mint one with it", core.ScopeAccountRead).
			WithDetail("scope", string(core.ScopeAccountRead))
	}
	if slices.Contains(scopes, core.ScopeSCIMProvision) && !actor.HasScope(core.ScopeTenantAdmin) {
		return core.Forbidden("a %s token is minted only by a tenant admin", core.ScopeSCIMProvision).
			WithDetail("scope", string(core.ScopeSCIMProvision))
	}
	return checkScopeGrant(actor, withoutScope(withoutScope(withoutScope(scopes, core.ScopeGlobalAdmin),
		core.ScopeAccountRead), core.ScopeSCIMProvision))
}

// checkMintTarget is the half of the ceiling that depends on whom the token
// acts as, checked inside the transaction that mints it.
func checkMintTarget(ctx context.Context, tx store.Tx, actor, target *core.Actor, scopes []core.Scope) error {
	if slices.Contains(scopes, core.ScopeGlobalAdmin) {
		if err := targetIsGlobalAdmin(ctx, tx, target); err != nil {
			return err
		}
	}
	if slices.Contains(scopes, core.ScopeAccountRead) {
		return targetIsOwnPerson(ctx, tx, actor, target, core.DirectStoreFrom(ctx))
	}
	return nil
}

// checkTokenName refuses a name a live token of the same actor already
// carries. Names are unique per actor, not per tenant, so a name somebody
// else holds is neither refused nor disclosed.
//
// The rule lives here rather than in the browser so the command line and the
// HTTP API are held to it too. The check is inside the same transaction as the
// insert, and a unique index backs it, because two creations racing under read
// committed would both see the name free.
func checkTokenName(ctx context.Context, tx store.Tx, actorID, name string) error {
	taken, err := tx.TokenNameInUse(ctx, actorID, name)
	if err != nil {
		return err
	}
	if !taken {
		return nil
	}
	return core.Conflict("a token named %q already exists; revoke it or choose another name", name).
		WithDetail(core.DetailField, "name")
}

// scopeStrings renders scopes for an event payload.
func scopeStrings(scopes []core.Scope) []string {
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		out = append(out, string(s))
	}
	return out
}

// ListTokens returns an actor's tokens as metadata only. An empty actor means
// the caller's own.
func (l *Local) ListTokens(ctx context.Context, actorID string) ([]core.APIToken, error) {
	actor, err := l.tokenCaller(ctx, authz.TokenHolder{})
	if err != nil {
		return nil, err
	}
	out := []core.APIToken{}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		target, err := tokenActor(ctx, tx, actor, actorID)
		if err != nil {
			return err
		}
		if err := l.mayManageTokensOf(ctx, actor, target, ""); err != nil {
			return err
		}
		found, err := tx.ListTokens(ctx, target.ID)
		if err != nil {
			return err
		}
		out = slices.Clone(found)
		return nil
	}); err != nil {
		return nil, err
	}
	blankTokenCeilings(actor, out)
	blankTokenModes(actor, out)
	return out, nil
}

// RevokeToken revokes a token of this tenant. A token that is already revoked
// stays revoked, and an identifier of another tenant is reported missing.
func (l *Local) RevokeToken(ctx context.Context, id string) error {
	actor, err := l.tokenCaller(ctx, authz.TokenHolder{})
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return core.Invalid("token identifier is required")
	}
	return l.write(ctx, actor, func(m *mutation) error {
		existing, err := m.tx.GetToken(ctx, id)
		if err != nil {
			return err
		}
		holder, err := tokenHolderOf(ctx, m.tx, existing)
		if err != nil {
			return err
		}
		if err := l.policy.CanManageToken(actor, holder); err != nil {
			noteDenied(ctx, actor, err)
			return strangersToken(actor, holder, id, err)
		}
		if err := m.tx.RevokeToken(ctx, id, m.now); err != nil {
			return err
		}
		action := auditTokenRevoke
		if existing.ActorID != actor.ID {
			action = auditTokenRevokeOther
		}
		return m.Record(action, eventTokenRevoked, "api_token", id, "", nil,
			map[string]any{"id": id, "revoked_at": m.now},
			map[string]any{"token_id": id, "token_actor_id": existing.ActorID, "name": existing.Name})
	})
}

// tokenHolderOf is whose a stored token is. A token whose actor is gone has
// no owner to speak for it.
func tokenHolderOf(ctx context.Context, tx store.Tx, tok *core.APIToken) (authz.TokenHolder, error) {
	a, err := tx.GetActor(ctx, tok.ActorID)
	switch {
	case core.IsKind(err, core.KindNotFound):
		return authz.TokenHolder{ActorID: tok.ActorID, ProjectID: tok.ProjectID}, nil
	case err != nil:
		return authz.TokenHolder{}, err
	}
	h := holderOf(a, tok.ProjectID)
	h.TokenID = tok.ID
	return h, nil
}

// RotateToken replaces a live token with a new one of the same name, scopes
// and project, retiring the old one at once or after a grace window.
func (l *Local) RotateToken(ctx context.Context, ref string, in core.RotateTokenInput) (*core.IssuedToken, error) {
	actor, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	if err := l.requireFactor(ctx, actor); err != nil {
		return nil, err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, core.Invalid("token identifier or name is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	var (
		old    *core.APIToken
		holder authz.TokenHolder
	)
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		if old, err = l.rotationSubject(ctx, tx, actor, ref, in.ActorID); err != nil {
			return err
		}
		holder, err = tokenHolderOf(ctx, tx, old)
		return err
	}); err != nil {
		return nil, err
	}
	if err := l.policy.CanRotateToken(actor, holder); err != nil {
		noteDenied(ctx, actor, err)
		return nil, strangersToken(actor, holder, ref, err)
	}
	if err := l.checkMintScopes(ctx, actor, old.Scopes); err != nil {
		return nil, err
	}

	var out *core.IssuedToken
	err = l.write(ctx, actor, func(m *mutation) error {
		cur, err := m.tx.GetToken(ctx, old.ID)
		if err != nil {
			return err
		}
		if err := rotatable(cur, m.now); err != nil {
			return err
		}
		target, err := m.tx.GetActor(ctx, cur.ActorID)
		if err != nil {
			return err
		}
		if err := checkMintTarget(ctx, m.tx, actor, target, cur.Scopes); err != nil {
			return err
		}
		retireAt := m.now.Add(in.Grace.D())
		if cur.ExpiresAt != nil && cur.ExpiresAt.Before(retireAt) {
			retireAt = *cur.ExpiresAt
		}
		if err := m.tx.RevokeToken(ctx, cur.ID, retireAt); err != nil {
			return err
		}
		if err := checkTokenName(ctx, m.tx, cur.ActorID, cur.Name); err != nil {
			return err
		}
		issuer, err := tokenIssuer(ctx, m.tx, actor, cur.ActorID, cur.IssuedBy)
		if err != nil {
			return err
		}
		expires := rotatedExpiry(cur, m.now)
		if cur.ID != actor.TokenID {
			if expires, err = l.selfServiceExpiry(ctx, m.tx, actor, expires); err != nil {
				return err
			}
		}
		minted, err := auth.MintAPIToken(l.clock, actor.TenantID, core.CreateTokenInput{
			Name: cur.Name, ActorID: cur.ActorID, Scopes: cur.Scopes, ProjectID: cur.ProjectID,
			ExpiresAt: expires, RequireClaim: cur.RequireClaim, Ceiling: cur.Ceiling, Visibility: cur.Visibility,
		})
		if err != nil {
			return err
		}
		withholdReplay(ctx)
		tok := minted.Issued.APIToken
		tok.IssuedBy = issuer
		if err := m.tx.CreateToken(ctx, &tok, minted.Hash); err != nil {
			return err
		}
		minted.Issued.APIToken = tok
		out = minted.Issued
		action := auditTokenRotate
		if cur.ActorID != actor.ID {
			action = auditTokenRotateOther
		}
		return m.Record(action, eventTokenRotated, "api_token", tok.ID, tok.ProjectID,
			map[string]any{"id": cur.ID, "revoked_at": retireAt}, tok,
			map[string]any{"token_id": tok.ID, "old_token_id": cur.ID, "token_actor_id": cur.ActorID,
				"name": tok.Name, "scopes": scopeStrings(tok.Scopes), "old_revoked_at": retireAt})
	})
	if err != nil {
		return nil, err
	}
	if !actor.LevelsOn {
		out.Ceiling = ""
	}
	if !actor.SightOn {
		out.Visibility = ""
	}
	return out, nil
}

// rotationSubject resolves the token a rotation names, by identifier and then
// by live name. Names are unique per actor, so a name is looked for among the
// tokens the caller may manage, by precedence: its own, then its agents', then
// unowned agents'. Another person's token, or the token of an agent somebody
// else owns, is chosen only when actorRef names its holder, so nobody can make
// an admin's rotation fail by minting a token of the same name. A named actor
// that does not hold it hides it, so a script pointed at the wrong agent
// rotates nothing. Every miss reads the same, whether the token is missing or
// somebody else's.
func (l *Local) rotationSubject(ctx context.Context, tx store.Tx, actor *core.Actor, ref, actorRef string) (*core.APIToken, error) {
	missing := core.NotFound("api token %q", ref)
	var holderID string
	if strings.TrimSpace(actorRef) != "" {
		holder, err := lookupActor(ctx, tx, actorRef)
		if err != nil {
			return nil, err
		}
		holderID = holder.ID
	}
	tok, err := tx.GetToken(ctx, ref)
	switch {
	case err == nil:
		if holderID != "" && holderID != tok.ActorID {
			return nil, missing
		}
		return tok, nil
	case !core.IsKind(err, core.KindNotFound):
		return nil, err
	}
	named, err := tx.ListLiveTokensByName(ctx, ref)
	if err != nil {
		return nil, err
	}
	var tiers [rotationTiers][]core.APIToken
	others := 0
	for _, t := range named {
		if holderID != "" && t.ActorID != holderID {
			continue
		}
		tier, manageable, err := l.rotationTier(ctx, tx, actor, &t)
		if err != nil {
			return nil, err
		}
		if !manageable {
			continue
		}
		if tier == tierOthers && holderID == "" {
			others++
			continue
		}
		tiers[tier] = append(tiers[tier], t)
	}
	for _, found := range tiers {
		switch len(found) {
		case 0:
			continue
		case 1:
			return &found[0], nil
		}
		return nil, core.Conflict("%d tokens you manage are named %q; pass the token's identifier or --actor",
			len(found), ref)
	}
	if others > 0 {
		return nil, core.NotFound("api token %q among your own and your agents' tokens; "+
			"%d held by somebody else, rotate one by its identifier or name its holder with --actor", ref, others)
	}
	return nil, missing
}

// The precedence a rotation by name gives the tokens carrying it.
const (
	tierOwn = iota
	tierOwnedAgent
	tierUnownedAgent
	tierOthers
	rotationTiers
)

// rotationTier places a token in rotationSubject's precedence and reports
// whether the caller may manage it at all. The caller's own tokens and its
// agents' count as manageable even when the policy will refuse this
// credential, so the refusal names the scope it lacks.
func (l *Local) rotationTier(ctx context.Context, tx store.Tx, actor *core.Actor, tok *core.APIToken) (int, bool, error) {
	a, err := tx.GetActor(ctx, tok.ActorID)
	switch {
	case core.IsKind(err, core.KindNotFound):
		a = &core.Actor{ID: tok.ActorID}
	case err != nil:
		return 0, false, err
	}
	h := holderOf(a, tok.ProjectID)
	h.TokenID = tok.ID
	switch {
	case h.ActorID == actor.ID:
		return tierOwn, true, nil
	case h.Speaks(actor):
		return tierOwnedAgent, true, nil
	}
	manageable := l.policy.CanRotateToken(actor, h) == nil
	if a.Kind == core.ActorAgent && a.OwnerID == "" {
		return tierUnownedAgent, manageable, nil
	}
	return tierOthers, manageable, nil
}

// rotatable refuses a token with nothing live to replace. A retiring token is
// refused too: its name already belongs to its replacement.
func rotatable(tok *core.APIToken, now time.Time) error {
	switch {
	case tok.Retiring(now):
		return core.Conflict("token %q was already rotated and stops at %s; rotate its replacement",
			tok.Name, tok.RevokedAt.UTC().Format(time.RFC3339))
	case !tok.Active(now):
		return core.Conflict("token %q no longer works, so there is nothing to rotate; issue a new one", tok.Name)
	}
	return nil
}

// rotatedExpiry gives the new token the old one's lifetime counted from now,
// and no expiry when the old one had none.
func rotatedExpiry(old *core.APIToken, now time.Time) *time.Time {
	if old.ExpiresAt == nil {
		return nil
	}
	at := now.Add(old.ExpiresAt.Sub(old.CreatedAt))
	return &at
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Audit actions and events for pairing the mobile app.
const (
	auditPairingCreate = "pairing.create"
	auditPairingRedeem = "pairing.redeem"

	eventPairingCreated  core.EventType = "pairing.created"
	eventPairingRedeemed core.EventType = "pairing.redeemed"

	subjectPairing = "pairing"
)

// pairingTokenName is the name a token pairing's token takes when none is given.
const pairingTokenName = "mobile-20060102-150405"

// CreatePairing issues a one-time code the mobile app redeems; see
// core.Service.
func (l *Local) CreatePairing(ctx context.Context, in core.CreatePairingInput) (*core.IssuedPairing, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	var (
		row   *store.Pairing
		actor *core.Actor
		err   error
	)
	if in.Kind() == core.PairingToken {
		row, actor, err = l.tokenPairing(ctx, in)
	} else {
		row, actor, err = l.signInPairing(ctx, in)
	}
	if err != nil {
		return nil, err
	}
	code, err := auth.NewHandoffCode()
	if err != nil {
		return nil, err
	}
	withholdReplay(ctx)
	row.CodeHash = auth.HashToken(code)
	out := &core.IssuedPairing{Code: code}
	if err := l.write(ctx, actor, func(m *mutation) error {
		tenant, err := m.tx.GetTenant(ctx)
		if err != nil {
			return err
		}
		row.TenantKey = tenant.Key
		row.CreatedAt, row.ExpiresAt = m.now, m.now.Add(core.PairingTTL)
		if err := m.tx.CreatePairing(ctx, row, m.now); err != nil {
			return err
		}
		out.Pairing = row.Pairing
		return m.Record(auditPairingCreate, eventPairingCreated, subjectPairing, row.ID, row.ProjectID, nil,
			row.Pairing, pairingPayload(row))
	}); err != nil {
		return nil, err
	}
	out.At(l.webBase(ctx))
	return out, nil
}

// pairingPayload is what the trail and the event say about a pairing.
func pairingPayload(p *store.Pairing) map[string]any {
	out := map[string]any{"pairing_id": p.ID, "kind": string(p.Kind), "pairing_actor_id": p.ActorID,
		"expires_at": p.ExpiresAt}
	if p.Kind == core.PairingToken {
		out["token_name"], out["scopes"] = p.TokenName, scopeStrings(p.Scopes)
	}
	return out
}

// tokenPairing checks a token pairing exactly as CreateToken checks the token
// it stands for, and answers the row to store and the caller.
func (l *Local) tokenPairing(ctx context.Context, in core.CreatePairingInput) (*store.Pairing, *core.Actor, error) {
	actor, err := l.tokenCaller(ctx, authz.TokenHolder{ProjectID: in.ProjectID})
	if err != nil {
		return nil, nil, err
	}
	tok := in.Token(l.clock.Now().UTC().Format(pairingTokenName))
	if slices.Contains(tok.Scopes, core.ScopeCaldav) {
		return nil, nil, core.Invalid("a %s token is an app password; create one with tix dav password create",
			core.ScopeCaldav).WithDetail(core.DetailField, "scopes")
	}
	if err := l.checkMintScopes(ctx, actor, tok.Scopes); err != nil {
		return nil, nil, err
	}
	row := &store.Pairing{Pairing: core.Pairing{Kind: core.PairingToken, CreatedBy: actor.ID,
		TokenName: tok.Name, Scopes: slices.Clone(tok.Scopes), TokenExpiresAt: tok.ExpiresAt,
		RequireClaim: tok.RequireClaim}}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		target, err := tokenActor(ctx, tx, actor, tok.ActorID)
		if err != nil {
			return err
		}
		if err := l.mayManageTokensOf(ctx, actor, target, tok.ProjectID); err != nil {
			return err
		}
		if err := checkMintTarget(ctx, tx, actor, target, tok.Scopes); err != nil {
			return err
		}
		if strings.TrimSpace(tok.ProjectID) != "" {
			project, err := pinnableProject(ctx, tx, tok.ProjectID)
			if err != nil {
				return err
			}
			row.ProjectID = project.ID
		}
		if err := checkTokenName(ctx, tx, target.ID, tok.Name); err != nil {
			return err
		}
		if row.TokenExpiresAt, err = l.selfServiceExpiry(ctx, tx, actor, row.TokenExpiresAt); err != nil {
			return err
		}
		row.ActorID, row.ActorHandle = target.ID, target.Handle
		row.IssuedBy, err = tokenIssuer(ctx, tx, actor, target.ID, "")
		return err
	}); err != nil {
		return nil, nil, err
	}
	return row, actor, nil
}

// signInPairing checks a sign-in pairing: the caller's own person, signed in
// rather than holding a token, and answers the row to store and the caller.
func (l *Local) signInPairing(ctx context.Context, in core.CreatePairingInput) (*store.Pairing, *core.Actor, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, nil, err
	}
	if actor.TokenID != "" {
		return nil, nil, core.Forbidden("a token cannot sign its person in on another device; pair from a signed-in " +
			"browser or an ssh session, or give scopes to pair a token")
	}
	if err := l.requireFactor(ctx, actor); err != nil {
		return nil, nil, err
	}
	row := &store.Pairing{Pairing: core.Pairing{Kind: core.PairingSession, CreatedBy: actor.ID,
		ActorID: actor.ID, ActorHandle: actor.Handle}, Method: core.LoginMethodPair}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		if ref := strings.TrimSpace(in.ActorID); ref != "" {
			target, err := lookupActor(ctx, tx, ref)
			if err != nil {
				return err
			}
			if target.ID != actor.ID {
				return core.Forbidden("a pairing without scopes signs in only yourself; give scopes to pair a "+
					"token for another actor").WithDetail(core.DetailField, "actor_id")
			}
		}
		user, err := accountOfActor(ctx, tx, actor.ID)
		if core.IsKind(err, core.KindNotFound) {
			return core.Forbidden("this actor has no account to sign in; give scopes to pair a token instead")
		}
		if err != nil {
			return err
		}
		row.UserID = user.ID
		if token, ok := SessionTokenFrom(ctx); ok && actor.SessionID != "" {
			origin, err := tx.GetSessionOrigin(ctx, auth.HashToken(token))
			if err != nil {
				return err
			}
			if core.IsSSOMethod(origin.Method) {
				row.Method = origin.Method
			}
		}
		return nil
	}); err != nil {
		return nil, nil, err
	}
	return row, actor, nil
}

// RedeemPairing trades a pairing code for its credential; see core.Service.
func (l *Local) RedeemPairing(ctx context.Context, in core.RedeemPairingInput) (*core.PairingResult, error) {
	scope, err := core.RequireTenant(ctx)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(in.Code)
	switch {
	case code == "":
		return nil, core.OnField(core.Invalid("code is required"), "code")
	case len(code) > maxHandoffInput:
		return nil, refusePairingCode(ctx)
	}
	hash := auth.HashToken(code)
	var (
		p      *store.Pairing
		tenant *core.Tenant
	)
	if err := l.read(ctx, core.SystemActor(scope.TenantID), func(tx store.Tx) error {
		if p, err = tx.GetPairing(ctx, hash, l.clock.Now()); err != nil {
			return err
		}
		tenant, err = tx.GetTenant(ctx)
		return err
	}); err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, refusePairingCode(ctx)
		}
		return nil, err
	}
	out := &core.PairingResult{Kind: p.Kind, TenantID: scope.TenantID, TenantKey: tenant.Key,
		ActorID: p.ActorID, ActorHandle: p.ActorHandle}
	if p.Kind == core.PairingToken {
		return l.redeemToken(ctx, scope, hash, out)
	}
	return l.redeemSignIn(ctx, scope, hash, p, out)
}

// refusePairingCode tells the request log a redemption was refused and
// answers what a wrong password does.
func refusePairingCode(ctx context.Context) error {
	auth.NoteRefusal(ctx, auth.Refusal{Reason: auth.RefusedPairingCode})
	return errInvalidCredentials()
}

// takePairing deletes the pairing in m's transaction and records its
// redemption. A pairing another redemption took first is refused.
func takePairing(ctx context.Context, m *mutation, hash string, extra map[string]any) (*store.Pairing, error) {
	p, err := m.tx.TakePairing(ctx, hash, m.now)
	if core.IsKind(err, core.KindNotFound) {
		return nil, refusePairingCode(ctx)
	}
	if err != nil {
		return nil, err
	}
	payload := pairingPayload(p)
	for k, v := range extra {
		payload[k] = v
	}
	return p, m.Record(auditPairingRedeem, eventPairingRedeemed, subjectPairing, p.ID, p.ProjectID, p.Pairing, nil,
		payload)
}

// redeemToken mints a token pairing's token, in the transaction that takes
// the pairing, so a mint that fails leaves the code working.
func (l *Local) redeemToken(ctx context.Context, scope core.TenantScope, hash string,
	out *core.PairingResult,
) (*core.PairingResult, error) {
	var target *core.Actor
	if err := l.read(ctx, core.SystemActor(scope.TenantID), func(tx store.Tx) error {
		var err error
		target, err = tx.GetActor(ctx, out.ActorID)
		return err
	}); err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, refusePairingCode(ctx)
		}
		return nil, err
	}
	if target.DisabledAt != nil {
		return nil, refusePairingCode(ctx)
	}
	target.TenantID = scope.TenantID
	err := l.write(ctx, target, func(m *mutation) error {
		p, err := m.tx.GetPairing(ctx, hash, m.now)
		if core.IsKind(err, core.KindNotFound) {
			return refusePairingCode(ctx)
		}
		if err != nil {
			return err
		}
		if err := checkTokenName(ctx, m.tx, p.ActorID, p.TokenName); err != nil {
			return err
		}
		minted, err := auth.MintAPIToken(l.clock, scope.TenantID, core.CreateTokenInput{
			Name: p.TokenName, ActorID: p.ActorID, Scopes: p.Scopes, ProjectID: p.ProjectID,
			ExpiresAt: p.TokenExpiresAt, RequireClaim: p.RequireClaim,
		})
		if err != nil {
			return err
		}
		withholdReplay(ctx)
		tok := minted.Issued.APIToken
		tok.IssuedBy = p.IssuedBy
		if _, err := takePairing(ctx, m, hash, map[string]any{"token_id": tok.ID}); err != nil {
			return err
		}
		if err := m.tx.CreateToken(ctx, &tok, minted.Hash); err != nil {
			return err
		}
		minted.Issued.APIToken = tok
		out.Token = minted.Issued
		return m.Record(auditTokenCreate, eventTokenCreated, "api_token", tok.ID, tok.ProjectID, nil, tok,
			map[string]any{"name": tok.Name, "actor_id": tok.ActorID, "scopes": scopeStrings(tok.Scopes),
				"require_claim": tok.RequireClaim, "pairing_id": p.ID})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// redeemSignIn signs a sign-in pairing's person in as a password sign-in on
// the cli surface would, the code standing in for the password: the second
// factor is asked for wherever that sign-in would ask for it.
func (l *Local) redeemSignIn(ctx context.Context, scope core.TenantScope, hash string, p *store.Pairing,
	out *core.PairingResult,
) (*core.PairingResult, error) {
	cand, err := l.memberCandidate(ctx, scope, p.UserID)
	if err != nil {
		return nil, err
	}
	if cand.user == nil || cand.actor == nil || cand.actor.ID != p.ActorID ||
		cand.user.DisabledAt != nil || !cand.member() {
		return nil, refusePairingCode(ctx)
	}
	actor := cand.sessionActor(scope)
	challenge, err := l.secondFactorFor(ctx, scope, core.SurfaceCLI, actor, cand.user, p.Method)
	if err != nil {
		return nil, err
	}
	if challenge != nil {
		if err := l.write(ctx, actor, func(m *mutation) error {
			_, err := takePairing(ctx, m, hash, map[string]any{"challenge": string(challenge.Kind)})
			return err
		}); err != nil {
			return nil, err
		}
		out.Challenge = challenge
		return out, nil
	}
	result, err := l.mintSessionIf(withRemember(ctx, true), scope, actor, core.SessionOrigin{Method: p.Method},
		func(m *mutation) (bool, error) {
			if _, err := takePairing(ctx, m, hash, nil); err != nil {
				return false, err
			}
			return true, nil
		})
	if err != nil {
		return nil, err
	}
	out.LoginResult = *result
	return out, nil
}

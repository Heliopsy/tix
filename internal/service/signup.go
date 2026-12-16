// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// The audit action and event of an account created by its own person.
const (
	auditUserSignUp                  = "user.signup"
	eventUserSignedUp core.EventType = "user.signed_up"
)

// viaSignUp marks an account created by sign-up in its account log and audit
// entry.
const viaSignUp = "signup"

// errSignUpUnavailable is the one answer every surface gives while sign-up is
// not offered on the tenant a request resolved to, whatever the reason.
func errSignUpUnavailable() error {
	return core.NotFound("self sign-up is not offered here; ask an administrator for an account")
}

// signUpOffer is what sign-in options say about sign-up on a tenant, nil
// while it is not offered there.
func (l *Local) signUpOffer(t core.Tenant) *core.SignUpOffer {
	p := l.signup
	if !p.Enabled() || !strings.EqualFold(t.Key, p.Tenant) || t.PasswordLogin.Disabled() ||
		!slices.Contains(core.SignUpRoles, p.RoleOrDefault()) {
		return nil
	}
	out := &core.SignUpOffer{Role: p.RoleOrDefault()}
	if p.Mode == core.SignUpDomains {
		out.Domains = slices.Clone(p.Domains)
	}
	return out
}

// SignUp creates an account for the person asking, where the operator allows
// it.
func (l *Local) SignUp(ctx context.Context, in core.SignUpInput) (*core.SignUpReceipt, error) {
	scope, err := core.RequireTenant(ctx)
	if err != nil {
		return nil, err
	}
	writer := core.SystemActor(scope.TenantID)
	var offer *core.SignUpOffer
	if err := l.read(ctx, writer, func(tx store.Tx) error {
		tenant, err := tx.GetTenant(ctx)
		if err != nil {
			return err
		}
		offer = l.signUpOffer(*tenant)
		return nil
	}); err != nil {
		return nil, err
	}
	if offer == nil {
		return nil, errSignUpUnavailable()
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	email := core.NormalEmail(in.Email)
	if !l.signup.Accepts(email) {
		return nil, core.Invalid("sign-up here takes addresses at %s only", strings.Join(offer.Domains, ", ")).
			WithDetail(core.DetailField, "email")
	}
	hash, err := l.hasher.Hash(ctx, in.Password)
	if err != nil {
		return nil, err
	}
	receipt := &core.SignUpReceipt{Email: email, Message: core.SignUpMessage}
	found, err := l.inviteeByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if found.user != nil {
		auth.NoteRefusal(ctx, auth.Refusal{Reason: auth.RefusedSignUpTaken})
		return receipt, nil
	}
	err = l.write(ctx, writer, func(m *mutation) error {
		return l.createSignedUp(ctx, m, email, hash, in, offer.Role)
	})
	if core.IsKind(err, core.KindConflict) {
		auth.NoteRefusal(ctx, auth.Refusal{Reason: auth.RefusedSignUpTaken})
		return receipt, nil
	}
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

// createSignedUp writes the account, its actor and membership in this tenant,
// the account log entry and the audit entry. The role comes from the
// operator's policy alone, and is checked against the sign-up ceiling again
// here so that no path can write more.
func (l *Local) createSignedUp(ctx context.Context, m *mutation, email, hash string, in core.SignUpInput,
	role core.Role,
) error {
	if !slices.Contains(core.SignUpRoles, role) {
		return core.Forbidden("sign-up may grant viewer or member only, not %q", role)
	}
	handle, err := freeHandleNear(ctx, m.tx, strings.ToLower(strings.TrimSpace(in.Handle)), email)
	if err != nil {
		return err
	}
	name := strings.TrimSpace(in.DisplayName)
	userID := l.ids.New()
	user := &core.User{ID: userID, Email: email, DisplayName: name}
	if err := m.tx.CreateUser(ctx, user, hash); err != nil {
		return err
	}
	actor := &core.Actor{ID: userID, UserID: userID, Kind: core.ActorUser, Handle: handle, DisplayName: name}
	if err := m.tx.CreateActor(ctx, actor); err != nil {
		return err
	}
	if err := setUserRole(ctx, m.tx, actor.ID, role); err != nil {
		return err
	}
	if err := m.logAccount(ctx, userID, core.AccountCreated,
		map[string]any{"role": string(role), "via": viaSignUp}); err != nil {
		return err
	}
	trail := map[string]any{"id": userID, "email": email, "handle": handle, "display_name": name,
		"role": string(role), "via": viaSignUp}
	return m.Record(auditUserSignUp, eventUserSignedUp, "user", userID, "", nil, trail, trail)
}

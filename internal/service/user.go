// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// Event types for the identity records the core vocabulary does not name.
const (
	eventUserCreated core.EventType = "user.created"
	eventUserUpdated core.EventType = "user.updated"
	eventUserDeleted core.EventType = "user.deleted"
)

// Audit actions recorded for users.
const (
	auditUserCreate = "user.create"
	auditUserUpdate = "user.update"
	auditUserDelete = "user.delete"
)

// defaultUserRole is granted when a caller names no role, because the weakest
// role is the only safe default for an account someone else created.
const defaultUserRole = core.RoleViewer

// userHandle derives the actor handle for a user, falling back to the local
// part of the email so that every user is addressable without extra input.
//
// It deliberately does not fall back to a generated name. An address with no
// local part is malformed input, and inventing a handle for it would accept
// the mistake silently; a handle is also a name people type, which a name
// nobody chose is not.
func userHandle(handle, email string) string {
	handle = strings.ToLower(strings.TrimSpace(handle))
	if handle != "" {
		return handle
	}
	local, _, _ := strings.Cut(email, "@")
	return local
}

// ownUser resolves a user of the caller's tenant by its actor identifier and
// returns the account behind it. A user of another tenant is reported missing,
// so no caller can confirm it exists.
//
// The account returned carries its own identifier, which writes to the users
// row need; asMember gives the identifier callers of this tenant see.
func ownUser(ctx context.Context, tx store.Tx, id string) (*core.User, *core.Actor, error) {
	if strings.TrimSpace(id) == "" {
		return nil, nil, core.Invalid("user identifier is required")
	}
	a, err := tx.GetActor(ctx, id)
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, nil, core.NotFound("user %q", id)
		}
		return nil, nil, err
	}
	u, err := accountOf(ctx, tx, a)
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, nil, core.NotFound("user %q", id)
		}
		return nil, nil, err
	}
	return u, a, nil
}

// accountOf returns the account an actor belongs to, through the actor's link
// and never by assuming the two share an identifier. An actor with no account,
// an agent or the local actor, reads as not found.
func accountOf(ctx context.Context, tx store.Tx, a *core.Actor) (*core.User, error) {
	if a.UserID == "" {
		return nil, core.NotFound("user for actor %q", a.ID)
	}
	return tx.GetUser(ctx, a.UserID)
}

// accountOfActor is accountOf for an actor known only by identifier.
func accountOfActor(ctx context.Context, tx store.Tx, actorID string) (*core.User, error) {
	a, err := tx.GetActor(ctx, actorID)
	if err != nil {
		return nil, err
	}
	return accountOf(ctx, tx, a)
}

// asMember presents an account as a user of this tenant, whose identifier is
// the tenant's actor. For every account created before actors carried a link
// the two are equal; for a person in several tenants they are not.
//
// A person disabled in this tenant alone reads as disabled here, whatever the
// account's own state. The display name is the one this tenant gave them,
// held on the actor, because that is the name every other screen of the
// tenant shows for them.
func asMember(u *core.User, a *core.Actor) *core.User {
	out := *u
	out.ID = a.ID
	out.DisplayName = a.DisplayName
	out.AvatarImage = a.AvatarImage
	if out.DisabledAt == nil && a.DisabledAt != nil {
		out.DisabledAt = a.DisabledAt
	}
	return &out
}

// userRole returns an actor's role in this tenant, or the empty role when the
// actor holds no membership.
func userRole(ctx context.Context, tx store.Tx, actorID string) (core.Role, error) {
	mem, err := tx.GetMember(ctx, actorID)
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return "", nil
		}
		return "", err
	}
	return mem.Role, nil
}

// setUserRole replaces an actor's membership role in this tenant.
func setUserRole(ctx context.Context, tx store.Tx, actorID string, role core.Role) error {
	if !role.Valid() {
		return core.Invalid("role %q must be %q, %q or %q", role, core.RoleViewer, core.RoleMember, core.RoleAdmin)
	}
	ceiling, source := core.AccessLevel(""), ""
	switch mem, err := tx.GetMember(ctx, actorID); {
	case err == nil:
		ceiling = mem.Ceiling
		if _, source, err = tx.MemberCeilingSource(ctx, actorID); err != nil {
			return err
		}
		if err := tx.RemoveMember(ctx, actorID); err != nil {
			return err
		}
	case !core.IsKind(err, core.KindNotFound):
		return err
	}
	if err := tx.AddMember(ctx, &core.Membership{ActorID: actorID, Role: role, Ceiling: ceiling}); err != nil {
		return err
	}
	if source == "" {
		return nil
	}
	return tx.SetMappedCeiling(ctx, actorID, ceiling, source)
}

// userCursor addresses the position just after this user in the ordering.
func userCursor(page core.Page, u core.User) core.Cursor {
	value := sqlb.TimeText(u.CreatedAt)
	if page.Sort == "email" {
		value = u.Email
	}
	return core.Cursor{
		SortValue: value,
		ID:        u.ID,
		Sort:      page.Sort,
		Direction: page.Direction,
	}
}

// nextUserCursor returns the cursor for the page after n users, the last of
// which is the account last.
//
// A cursor is an opaque token only by convention: it is base64 of the sort key
// and the identifier, so it must never describe a record the caller may not
// read. It is therefore built from the last user being returned, never from
// the unfiltered page underneath them, and a short page ends the listing
// rather than handing back a position in rows the caller cannot see. It holds
// the account's identifier, because the walk it resumes is over accounts.
func nextUserCursor(page core.Page, n int, last core.User) string {
	if n == 0 || n < page.Limit {
		return ""
	}
	return userCursor(page, last).Encode()
}

// CreateUser creates a user, its actor in this tenant, and its membership.
func (l *Local) CreateUser(ctx context.Context, in core.CreateUserInput) (*core.User, error) {
	actor, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" {
		return nil, core.Invalid("email is required")
	}
	handle := userHandle(in.Handle, email)
	if handle == "" {
		return nil, core.Invalid("a user needs a handle")
	}
	role := in.Role
	if role == "" {
		role = defaultUserRole
	}
	if err := l.roleCeiling(ctx, actor, role); err != nil {
		return nil, err
	}

	hash := ""
	if in.Password != "" {
		if hash, err = l.hasher.Hash(ctx, in.Password); err != nil {
			return nil, err
		}
	}

	var out *core.User
	err = l.write(ctx, actor, func(m *mutation) error {
		if err := handleFree(ctx, m.tx, handle); err != nil {
			return err
		}

		id := l.ids.New()
		u := &core.User{ID: id, Email: email, DisplayName: in.DisplayName,
			RequirePasswordChange: in.RequirePasswordChange}
		if err := m.tx.CreateUser(ctx, u, hash); err != nil {
			return err
		}
		a := &core.Actor{ID: id, UserID: id, Kind: core.ActorUser, Handle: handle, DisplayName: in.DisplayName}
		if err := m.tx.CreateActor(ctx, a); err != nil {
			return err
		}
		if err := setUserRole(ctx, m.tx, id, role); err != nil {
			return err
		}
		out = u
		if err := m.logAccount(ctx, id, core.AccountCreated, map[string]any{"role": string(role)}); err != nil {
			return err
		}
		return m.Record(auditUserCreate, eventUserCreated, "user", id, "", nil, u,
			map[string]any{"email": email, "handle": handle, "role": string(role),
				"require_password_change": u.RequirePasswordChange})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GetUser returns a user of this tenant by identifier.
func (l *Local) GetUser(ctx context.Context, id string) (*core.User, error) {
	actor, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.User
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		u, a, err := ownUser(ctx, tx, id)
		if err != nil {
			return err
		}
		out = asMember(u, a)
		out.Removed, err = removedMember(ctx, tx, a.ID)
		return err
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// removedMember reports whether an actor of this tenant has lost its
// membership: a person removed from the tenant, kept for history.
func removedMember(ctx context.Context, tx store.Tx, actorID string) (bool, error) {
	_, err := tx.GetMember(ctx, actorID)
	switch {
	case core.IsKind(err, core.KindNotFound):
		return true, nil
	case err != nil:
		return false, err
	}
	return false, nil
}

// listedUser is a user as this tenant's listing shows it, and whether the
// listing keeps it. A user with no actor here belongs to another tenant; one
// whose membership here is gone was removed and is kept only on request; one
// invited here and not yet accepted is an invite, listed with the invites.
func listedUser(ctx context.Context, tx store.Tx, u core.User, includeRemoved bool) (core.User, bool, error) {
	a, err := tx.GetActorByUser(ctx, u.ID)
	switch {
	case core.IsKind(err, core.KindNotFound):
		return core.User{}, false, nil
	case err != nil:
		return core.User{}, false, err
	}
	removed, err := removedMember(ctx, tx, a.ID)
	if err != nil || (removed && !includeRemoved) {
		return core.User{}, false, err
	}
	if removed {
		switch _, err := tx.PendingInviteFor(ctx, a.ID); {
		case err == nil:
			return core.User{}, false, nil
		case !core.IsKind(err, core.KindNotFound):
			return core.User{}, false, err
		}
	}
	if u.TOTPEnrolled, err = totpEnrolled(ctx, tx, u.ID); err != nil {
		return core.User{}, false, err
	}
	row := *asMember(&u, a)
	row.Removed = removed
	return row, true, nil
}

// ListUsers returns the users of this tenant, keyset paginated. People
// removed from the tenant are left out unless the filter asks for them.
func (l *Local) ListUsers(ctx context.Context, f core.UserFilter) ([]core.User, string, error) {
	actor, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{})
	if err != nil {
		return nil, "", err
	}
	page := f.Page
	if page.Sort == "" {
		page.Sort = core.SortCreatedAt
	}
	page, err = page.Normalize()
	if err != nil {
		return nil, "", err
	}

	out := []core.User{}
	var last core.User
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		// The users table is global: it carries no tenant_id, so the scoped
		// builder cannot constrain it and membership of this tenant is decided
		// by the actor row instead. Paging therefore walks the global ordering
		// and keeps refilling until this tenant's page is full, so that the
		// page the caller sees is a page of its own users rather than a
		// filtered remnant of somebody else's.
		scan := page
		scan.Limit = core.MaxPageLimit
		for {
			found, err := tx.ListUsers(ctx, scan)
			if err != nil {
				return err
			}
			for _, u := range found {
				row, kept, err := listedUser(ctx, tx, u, f.IncludeRemoved)
				if err != nil {
					return err
				}
				if !kept || f.WithoutTOTP && row.TOTPEnrolled {
					continue
				}
				last = u
				out = append(out, row)
				if len(out) == page.Limit {
					return nil
				}
			}
			if len(found) < scan.Limit {
				return nil
			}
			scan.Cursor = userCursor(scan, found[len(found)-1]).Encode()
		}
	}); err != nil {
		return nil, "", err
	}
	return out, nextUserCursor(page, len(out), last), nil
}

// UpdateUser changes a user's display name, password, role, disabled state or
// whether their next sign-in must choose a new password.
//
// For a person who also belongs to another tenant, a tenant administrator who
// is not a global admin may change only their standing here: the role, the
// display name in this tenant, and whether they are disabled in this tenant.
// Their password and the forced password change are refused; asking for the
// forced change they already have, or already lack, is not a change at all.
//
// The display name is the person's name in this tenant. For somebody who
// belongs to this tenant only it is also their account's name, which a new
// membership elsewhere starts from.
func (l *Local) UpdateUser(ctx context.Context, id string, in core.UpdateUserInput) (*core.User, error) {
	actor, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if in.Role != nil && !in.Role.Valid() {
		return nil, core.Invalid("role %q is not recognised", *in.Role)
	}
	account, err := l.accountForUser(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	reach, err := l.reachOver(ctx, account, actor.TenantID)
	if err != nil {
		return nil, err
	}
	if in.RequirePasswordChange != nil && *in.RequirePasswordChange == account.RequirePasswordChange {
		in.RequirePasswordChange = nil
	}
	if !reach.account && (in.Password != nil || in.RequirePasswordChange != nil) {
		return nil, errAccountInOtherTenants()
	}

	hash := ""
	if in.Password != nil {
		if hash, err = l.hasher.Hash(ctx, *in.Password); err != nil {
			return nil, err
		}
	}

	var out *core.User
	err = l.write(ctx, actor, func(m *mutation) error {
		u, subject, err := ownUser(ctx, m.tx, id)
		if err != nil {
			return err
		}
		before := *asMember(u, subject)
		prior, priorOff := *u, subject.DisabledAt != nil
		priorRole, err := userRole(ctx, m.tx, subject.ID)
		if err != nil {
			return err
		}
		if err := l.roleCeiling(ctx, actor, priorRole); err != nil {
			return err
		}
		if in.Role != nil {
			if err := l.roleCeiling(ctx, actor, *in.Role); err != nil {
				return err
			}
			if priorRole == core.RoleAdmin && *in.Role != core.RoleAdmin {
				if err := keepsAnAdmin(ctx, m.tx, actor, subject.ID); err != nil {
					return err
				}
			}
		}
		if in.RequirePasswordChange != nil {
			u.RequirePasswordChange = *in.RequirePasswordChange
		}
		if err := applyStanding(ctx, m, u, subject, in, reach); err != nil {
			return err
		}
		if err := m.tx.UpdateUser(ctx, u, hash); err != nil {
			return err
		}
		if in.Role != nil {
			if err := setUserRole(ctx, m.tx, subject.ID, *in.Role); err != nil {
				return err
			}
		}
		var ended revoked
		if hash != "" && subject.ID != actor.ID {
			if ended, err = endCredentials(ctx, m, subject.ID); err != nil {
				return err
			}
		}
		out = asMember(u, subject)
		if err := logUserUpdate(ctx, m, prior, u, priorOff, subject.DisabledAt != nil, hash != "",
			priorRole, in.Role); err != nil {
			return err
		}
		payload := map[string]any{"email": u.Email, "password_changed": hash != ""}
		if ended.sessions > 0 || ended.tokens > 0 {
			payload["sessions_ended"], payload["tokens_revoked"] = ended.sessions, ended.tokens
		}
		if in.Role != nil {
			payload["role"] = string(*in.Role)
		}
		if in.RequirePasswordChange != nil {
			payload["require_password_change"] = u.RequirePasswordChange
		}
		return m.Record(auditUserUpdate, eventUserUpdated, "user", subject.ID, "", before, out, payload)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// accountChange is one entry an update adds to the account's log.
type accountChange struct {
	action core.AccountAction
	detail map[string]any
}

// logUserUpdate records in the account's log what an update changed about
// the account or the person's standing in this tenant.
func logUserUpdate(ctx context.Context, m *mutation, prior core.User, u *core.User, priorOff, off, password bool,
	priorRole core.Role, role *core.Role,
) error {
	var entries []accountChange
	add := func(a core.AccountAction, d map[string]any) { entries = append(entries, accountChange{a, d}) }
	if password {
		add(core.AccountPasswordSet, nil)
	}
	switch {
	case !prior.RequirePasswordChange && u.RequirePasswordChange:
		add(core.AccountPasswordChangeSet, nil)
	case prior.RequirePasswordChange && !u.RequirePasswordChange:
		add(core.AccountPasswordChangeLift, nil)
	}
	switch {
	case prior.DisabledAt == nil && u.DisabledAt != nil:
		add(core.AccountDisabled, map[string]any{"scope": "account"})
	case prior.DisabledAt != nil && u.DisabledAt == nil:
		add(core.AccountEnabled, map[string]any{"scope": "account"})
	}
	switch {
	case !priorOff && off:
		add(core.AccountDisabled, map[string]any{"scope": "tenant"})
	case priorOff && !off:
		add(core.AccountEnabled, map[string]any{"scope": "tenant"})
	}
	if role != nil && *role != priorRole {
		add(core.AccountMemberRole, map[string]any{"role": string(*role), "was": string(priorRole)})
	}
	for _, e := range entries {
		if err := m.logAccount(ctx, u.ID, e.action, e.detail); err != nil {
			return err
		}
	}
	return nil
}

// applyStanding applies the display name and disabled state of an update. The
// name is always the person's actor here, and the account's too when this is
// their only tenant. For the disabled state, a caller whose reach is the
// account changes the account, as before; one whose reach is this tenant
// changes the person's actor here, which leaves their other tenants as they
// were.
func applyStanding(ctx context.Context, m *mutation, u *core.User, subject *core.Actor,
	in core.UpdateUserInput, reach accountReach,
) error {
	actorChanged := false
	if in.DisplayName != nil {
		subject.DisplayName = *in.DisplayName
		actorChanged = true
		if !reach.elsewhere {
			u.DisplayName = *in.DisplayName
		}
	}
	if in.Disabled != nil {
		switch {
		case *in.Disabled && reach.account && u.DisabledAt == nil:
			now := m.now
			u.DisabledAt = &now
		case *in.Disabled && !reach.account && subject.DisabledAt == nil:
			now := m.now
			subject.DisabledAt = &now
			actorChanged = true
		case !*in.Disabled:
			if reach.account {
				u.DisabledAt = nil
			}
			if subject.DisabledAt != nil {
				subject.DisabledAt = nil
				actorChanged = true
			}
		}
		if *in.Disabled {
			// Disabling must take effect now, not when the credential
			// happens to expire.
			if _, err := revokeStanding(ctx, m, subject.ID); err != nil {
				return err
			}
		}
	}
	if actorChanged {
		return m.tx.UpdateActor(ctx, subject)
	}
	return nil
}

// roleCeiling refuses a role the caller does not hold every scope of, whether
// it is being granted or is the role of the person being changed.
func (l *Local) roleCeiling(ctx context.Context, actor *core.Actor, role core.Role) error {
	if role == "" {
		return nil
	}
	if err := l.policy.CanGrantRole(actor, role); err != nil {
		noteDenied(ctx, actor, err)
		return err
	}
	return nil
}

// keepsAnAdmin refuses taking the admin role away from the actor when no other
// admin of the tenant could still act, so a tenant is never left with nobody
// able to administer it. A caller holding "*" that is not the actor is itself
// an admin who remains: an admin of the tenant, the shell holding the
// database, or a global admin standing in.
func keepsAnAdmin(ctx context.Context, tx store.Tx, caller *core.Actor, actorID string) error {
	if caller.ID != actorID && caller.HasScope(core.ScopeAll) {
		return nil
	}
	members, err := tx.ListMembers(ctx)
	if err != nil {
		return err
	}
	for _, mem := range members {
		if mem.Role != core.RoleAdmin || mem.ActorID == actorID {
			continue
		}
		withdrawn, err := StandingWithdrawn(ctx, tx, mem.ActorID)
		if err != nil {
			return err
		}
		if !withdrawn {
			return nil
		}
	}
	return core.Conflict("this is the tenant's last admin; make somebody else an admin first").
		WithDetail("reason", ReasonLastAdmin)
}

// endCredentials ends an actor's sessions and revokes its tokens in this
// tenant, leaving its SSH keys.
func endCredentials(ctx context.Context, m *mutation, actorID string) (revoked, error) {
	var out revoked
	var err error
	if out.sessions, err = m.tx.DeleteActorSessions(ctx, actorID); err != nil {
		return out, err
	}
	out.tokens, err = m.tx.RevokeActorTokens(ctx, actorID, m.now)
	return out, err
}

// revoked counts the credentials revokeStanding ended.
type revoked struct {
	sessions, tokens, keys int64
}

// revokeStanding ends every session, token and SSH key an actor holds in this
// tenant, in the caller's transaction.
func revokeStanding(ctx context.Context, m *mutation, actorID string) (revoked, error) {
	var out revoked
	var err error
	if out.sessions, err = m.tx.DeleteActorSessions(ctx, actorID); err != nil {
		return out, err
	}
	if out.tokens, err = m.tx.RevokeActorTokens(ctx, actorID, m.now); err != nil {
		return out, err
	}
	out.keys, err = revokeActorSSHKeys(ctx, m, actorID)
	return out, err
}

// revokeActorSSHKeys revokes an actor's active SSH keys in this tenant and
// counts them.
func revokeActorSSHKeys(ctx context.Context, m *mutation, actorID string) (int64, error) {
	keys, err := m.tx.ListSSHKeys(ctx, actorID)
	if err != nil {
		return 0, err
	}
	var n int64
	for _, k := range keys {
		if !k.Active() {
			continue
		}
		if err := m.tx.RevokeSSHKey(ctx, k.ID, m.now); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// DeleteUser removes a user from this tenant: its membership goes, and its
// sessions, tokens and SSH keys here stop working in the same transaction.
// The account itself is deleted only when this was its last tenant; a person
// who also belongs to another tenant keeps the account and every other
// membership, whoever asks. The answer is the same either way.
func (l *Local) DeleteUser(ctx context.Context, id string) error {
	actor, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{})
	if err != nil {
		return err
	}
	account, err := l.accountForUser(ctx, actor, id)
	if err != nil {
		return err
	}
	elsewhere, err := l.memberElsewhere(ctx, account.ID, actor.TenantID)
	if err != nil {
		return err
	}
	return l.write(ctx, actor, func(m *mutation) error {
		u, a, err := ownUser(ctx, m.tx, id)
		if err != nil {
			return err
		}
		switch mem, err := m.tx.GetMember(ctx, a.ID); {
		case err == nil:
			if err := l.roleCeiling(ctx, actor, mem.Role); err != nil {
				return err
			}
			if mem.Role == core.RoleAdmin {
				if err := keepsAnAdmin(ctx, m.tx, actor, a.ID); err != nil {
					return err
				}
			}
			if err := m.tx.RemoveMember(ctx, a.ID); err != nil {
				return err
			}
		case !core.IsKind(err, core.KindNotFound):
			return err
		}
		ended, err := revokeStanding(ctx, m, a.ID)
		if err != nil {
			return err
		}
		if err := m.logAccount(ctx, u.ID, core.AccountMemberRemoved, nil); err != nil {
			return err
		}
		if !elsewhere {
			if err := m.tx.DeleteUser(ctx, u.ID); err != nil {
				return err
			}
			if err := m.logAccount(ctx, u.ID, core.AccountDeleted, nil); err != nil {
				return err
			}
		}
		return m.Record(auditUserDelete, eventUserDeleted, "user", a.ID, "", asMember(u, a), nil,
			map[string]any{
				"email": u.Email, "handle": a.Handle,
				"sessions_ended": ended.sessions, "tokens_revoked": ended.tokens, "keys_revoked": ended.keys,
			})
	})
}

// totpEnrolled reports whether a user holds a confirmed second factor. A user
// with no enrolment row is the ordinary case, not an error.
func totpEnrolled(ctx context.Context, tx store.Tx, userID string) (bool, error) {
	enrolment, err := tx.GetUserTOTP(ctx, userID)
	switch {
	case core.IsKind(err, core.KindNotFound):
		return false, nil
	case err != nil:
		return false, err
	default:
		return enrolment.Confirmed(), nil
	}
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package authz

import (
	"slices"

	"github.com/heliopsy/tix/internal/core"
)

// Resource identifies what an action is being performed on.
type Resource struct {
	TenantID  string
	ProjectID string
	OwnerID   string
}

// Policy answers authorization questions. It holds no state and is safe to share.
type Policy struct{}

// New returns the authorization policy.
func New() Policy { return Policy{} }

// Can returns nil when the actor may perform the action on the resource.
func (p Policy) Can(actor *core.Actor, action Action, res Resource) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if action == ActionGlobalAdmin {
		return p.deny(action, res, "global admin is decided by CanGlobal, not by a scope")
	}
	if action == ActionAccountRead {
		return p.deny(action, res, "reading an account is decided by CanReadAccount, not by a role")
	}
	if res.TenantID != "" && res.TenantID != actor.TenantID {
		return core.NotFound("resource not found")
	}
	if actor.ScopedToProject() {
		switch {
		case !action.ProjectConfinable():
			return p.deny(action, res, "token is pinned to a project and this action is not confined to one")
		case res.ProjectID != "" && res.ProjectID != actor.ProjectID:
			return p.deny(action, res, "token is restricted to another project")
		}
	}
	scope, ok := action.Scope()
	if !ok {
		return p.deny(action, res, "unknown action")
	}
	if !actor.HasScope(scope) {
		return p.deny(action, res, "missing required scope")
	}
	return nil
}

// GlobalStanding is what the caller of CanGlobal found out about the actor,
// since the policy holds no state and cannot look.
type GlobalStanding struct {
	// DirectStore is true when the call comes from a process that opened the
	// database itself with no credential.
	DirectStore bool
	// GlobalAdmin is true when the actor's user is a global admin right now.
	GlobalAdmin bool
}

// CanGlobal returns nil when the actor may act as a global admin.
//
// Holding the database is enough, because the file already holds every row.
// Otherwise the actor's user has to be a global admin at the moment of the
// call, so a revoke takes effect on live sessions and tokens at once. A token
// needs global:admin named among its scopes as well: "*" does not carry it,
// so no token minted before global admins existed gained the authority.
func (p Policy) CanGlobal(actor *core.Actor, standing GlobalStanding) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if standing.DirectStore && actor.TokenID == "" {
		return nil
	}
	if actor.ScopedToProject() {
		return p.deny(ActionGlobalAdmin, Resource{}, "token is pinned to a project and this action is not confined to one")
	}
	if !standing.GlobalAdmin {
		return p.deny(ActionGlobalAdmin, Resource{}, "only a global admin may do this")
	}
	if actor.TokenID != "" && !actor.HasScope(core.ScopeGlobalAdmin) {
		return p.deny(ActionGlobalAdmin, Resource{}, "the token does not carry the global:admin scope")
	}
	return nil
}

// CanReadAccount decides whether the caller may read their own account. A
// browser session is the person and may. A token needs account:read named
// among its scopes, because "*" does not carry it: an agent's token in one
// tenant must learn nothing about the person's other tenants. A token pinned
// to a project is confined to it and never reads the account.
func (p Policy) CanReadAccount(actor *core.Actor) error {
	return p.ownAccount(actor, "reading your account log with a token needs the account:read scope")
}

// CanManageSessions decides whether the caller may list and revoke their own
// sessions, by CanReadAccount's rule: the token tix login stores names
// account:read and may, while an agent's "*" token may not sign its person out.
func (p Policy) CanManageSessions(actor *core.Actor) error {
	return p.ownAccount(actor, "managing your sessions with a token needs the account:read scope")
}

// ownAccount admits a session, and a token naming account:read that is not
// pinned to a project, refusing anything else with missing as the reason.
func (p Policy) ownAccount(actor *core.Actor, missing string) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if actor.TokenID == "" {
		return nil
	}
	if actor.ScopedToProject() {
		return p.deny(ActionAccountRead, Resource{}, "token is pinned to a project and this action is not confined to one")
	}
	if !actor.HasScope(core.ScopeAccountRead) {
		return p.deny(ActionAccountRead, Resource{}, missing)
	}
	return nil
}

// CanRotateToken decides whether the actor may rotate a token held by owner
// and pinned to project, which is empty for an unpinned token. The token's own
// actor may, so an agent rotates its credential without token:admin; a pinned
// caller only a token pinned to its own project, or it could mint itself an
// unpinned one through a sibling. Anybody else needs token:admin. Which scopes
// the new token may carry is the caller's ceiling, decided by the service.
func (p Policy) CanRotateToken(actor *core.Actor, owner, project string) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if owner != actor.ID {
		return p.Can(actor, ActionTokenAdmin, Resource{ProjectID: project, OwnerID: owner})
	}
	if actor.ScopedToProject() && project != actor.ProjectID {
		return p.deny(ActionTokenAdmin, Resource{ProjectID: project, OwnerID: owner},
			"a token pinned to a project may rotate only a token pinned to the same project")
	}
	return nil
}

// CanReviseComment decides whether the actor may rewrite, or with removing
// set delete, a comment written by author, once Can has allowed it to comment
// on the task. A comment stays attributed to its author, so only the author
// rewrites it; a tenant admin who is not pinned to a project may also delete
// one.
func (p Policy) CanReviseComment(actor *core.Actor, author string, removing bool) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	switch {
	case actor.ID == author:
		return nil
	case !removing:
		return p.deny(ActionCommentWrite, Resource{OwnerID: author}, "only the author may edit a comment")
	case actor.ScopedToProject() || !actor.HasScope(core.ScopeTenantAdmin):
		return p.deny(ActionCommentWrite, Resource{OwnerID: author},
			"only the author or a tenant admin may delete a comment")
	}
	return nil
}

// CanDelegate decides whether the actor may mint a credential that acts on
// its behalf with scopes, such as an app password that writes. A session is
// the person and may. A token may hand on only scopes it carries itself, so a
// narrow token cannot mint a wider credential that outlives it.
func (p Policy) CanDelegate(actor *core.Actor, scopes ...core.Scope) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if actor.TokenID == "" {
		return nil
	}
	for _, s := range scopes {
		if !actor.HasScope(s) {
			return core.Forbidden("this token does not carry %s, so it cannot mint a credential that does", s).
				WithDetail("scope", string(s))
		}
	}
	return nil
}

// ReadsEveryProject reports whether nothing but the action decides what the
// actor may read: Can answers alike for every project of its tenant, so a task
// already read needs no per-project check on the tasks it names.
func (p Policy) ReadsEveryProject(actor *core.Actor) bool {
	return actor != nil && !actor.ScopedToProject()
}

// Allowed reports whether the actor may act, for UI affordances that need no error.
func (p Policy) Allowed(actor *core.Actor, action Action, res Resource) bool {
	return p.Can(actor, action, res) == nil
}

// deny builds the forbidden error, naming the action and the scope it needed.
func (p Policy) deny(action Action, res Resource, msg string) error {
	err := core.Forbidden("%s", msg).WithDetail("action", string(action))
	if scope, ok := action.Scope(); ok {
		err = err.WithDetail("scope", string(scope))
	}
	if res.ProjectID != "" {
		err = err.WithDetail("project_id", res.ProjectID)
	}
	if res.OwnerID != "" {
		err = err.WithDetail("owner_id", res.OwnerID)
	}
	return err
}

// CanGrantRole returns nil when the actor holds every scope the role carries,
// so it may give that role to somebody or act on somebody who holds it. A
// delegate holding user:admin alone is not a tenant admin and must not be able
// to make one, or to take over one by resetting their password.
func (p Policy) CanGrantRole(actor *core.Actor, role core.Role) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	for _, s := range role.Scopes() {
		if !actor.HasScope(s) {
			return core.Forbidden("the caller does not hold every scope of the %s role", role).
				WithDetail("action", string(ActionUserAdmin)).WithDetail("role", string(role))
		}
	}
	return nil
}

// TokenScopes narrows a person's token to what their role grants now. A token
// is minted under its owner's role, and a later demotion has to reach it, so
// each scope survives only while the role carries it; "*" becomes the role's
// own scopes. A scope held only when named is decided where it is used, and
// is kept.
func (p Policy) TokenScopes(granted []core.Scope, role core.Role) []core.Scope {
	holder := &core.Actor{Role: role}
	out := make([]core.Scope, 0, len(granted))
	add := func(s core.Scope) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, s := range granted {
		switch {
		case s.NamedOnly(), holder.HasScope(s):
			add(s)
		case s == core.ScopeAll:
			for _, r := range role.Scopes() {
				add(r)
			}
		}
	}
	return out
}

// IssuedScopes narrows a token minted for another actor to what its issuer's
// role grants now. It is TokenScopes, except that the provisioning scope, held
// only when named, also needs an issuer who is still a tenant admin.
func (p Policy) IssuedScopes(granted []core.Scope, issuerRole core.Role) []core.Scope {
	issuer := &core.Actor{Role: issuerRole}
	out := p.TokenScopes(granted, issuerRole)
	if issuer.HasScope(core.ScopeTenantAdmin) {
		return out
	}
	return slices.DeleteFunc(out, func(s core.Scope) bool { return s == core.ScopeSCIMProvision })
}

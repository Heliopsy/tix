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
	// Level is the access level of the task acted on, empty for anything
	// that is not a task.
	Level core.AccessLevel
	// Facts are what a visibility mode reads of the task acted on, nil for
	// anything that is not a task.
	Facts *core.SightFacts
}

// Policy answers authorization questions. It holds no state and is safe to share.
type Policy struct{}

// New returns the authorization policy.
func New() Policy { return Policy{} }

// Can returns nil when the actor may perform the action on the resource.
func (p Policy) Can(actor *core.Actor, action Action, res Resource) error {
	return p.decide(actor, action, res, nil)
}

// Explain is Can with the trace of every check it read, in the order it read
// them. A check after the first refusal is still read and recorded, so the
// trace lists every factor that would refuse, while the error stays the one
// Can returns.
func (p Policy) Explain(actor *core.Actor, action Action, res Resource) Decision {
	t := &trail{}
	err := p.decide(actor, action, res, t)
	return Decision{Err: err, Steps: t.steps}
}

// decide is the one decision Can and Explain share. With t nil it stops at
// the first refusal; with a trail it records each check and goes on.
func (p Policy) decide(actor *core.Actor, action Action, res Resource, t *trail) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if action == ActionGlobalAdmin {
		return t.end(StepAction, p.deny(action, res, "global admin is decided by CanGlobal, not by a scope"))
	}
	if action == ActionAccountRead {
		return t.end(StepAction, p.deny(action, res, "reading an account is decided by CanReadAccount, not by a role"))
	}
	if res.TenantID != "" && res.TenantID != actor.TenantID {
		return core.NotFound("resource not found")
	}
	if actor.ScopedToProject() {
		switch {
		case !action.ProjectConfinable():
			if err := p.deny(action, res, "token is pinned to a project and this action is not confined to one"); t.refuse(StepPin, err) {
				return err
			}
		case res.ProjectID != "" && res.ProjectID != actor.ProjectID:
			if err := p.deny(action, res, "token is restricted to another project"); t.refuse(StepPin, err) {
				return err
			}
		default:
			t.pass(StepPin, "the token is pinned to this project")
		}
	}
	scope, ok := action.Scope()
	if !ok {
		return t.end(StepAction, p.deny(action, res, "unknown action"))
	}
	if everyProject[action] {
		if !actor.ReadsEveryProject() {
			if err := p.deny(action, Resource{TenantID: res.TenantID},
				"this reaches every project of the tenant, and some are not visible to this actor"); t.refuse(StepEveryProject, err) {
				return err
			}
		} else {
			t.pass(StepEveryProject, "nothing in the tenant is hidden from this actor")
		}
	}
	switch {
	case res.Level == "":
	case actor.Levels.Hides(res.ProjectID, res.Level):
		if err := p.deny(action, Resource{TenantID: res.TenantID}, "the task is not visible to this actor"); t.refuse(StepLevel, err) {
			return err
		}
	default:
		t.pass(StepLevel, "the task's level is within the actor's ceiling")
	}
	switch {
	case res.Facts == nil:
	case !actor.Sight.Admits(*res.Facts):
		if err := p.deny(action, Resource{TenantID: res.TenantID},
			"the task is outside this actor's visibility mode"); t.refuse(StepVisibility, err) {
			return err
		}
	default:
		t.pass(StepVisibility, "the actor's visibility mode admits the task")
	}
	if held, granted := actor.Projects[res.ProjectID]; granted && res.ProjectID != "" {
		if actor.Projects.Hides(res.ProjectID) {
			if err := p.deny(action, Resource{TenantID: res.TenantID}, "the project is not visible to this actor"); t.refuse(StepProject, err) {
				return err
			}
		} else {
			t.pass(StepProject, "a grant or restriction decides the project, and it is visible")
		}
		if action.ProjectGranted() {
			if !slices.Contains(held, scope) {
				return t.end(StepProjectRole, p.deny(action, res, "the actor's role in this project does not carry the required scope"))
			}
			return t.allow(StepProjectRole, "the actor's role in this project carries the required scope")
		}
	}
	if res.ProjectID == "" && action.ProjectGranted() && grantedAnywhere(actor, scope) {
		return t.allow(StepProjectRole, "a grant carries the required scope in some project")
	}
	if !actor.HasScope(scope) {
		return t.end(StepScope, p.deny(action, res, "missing required scope"))
	}
	return t.allow(StepScope, "the actor holds the required scope")
}

// everyProject are the actions that reach every project's work at once and
// cannot be narrowed to the projects an actor may see: a webhook or a sync
// source delivers every event or task, a snapshot import and a retention prune
// write across every project, and reading the installation counts them all.
// An actor that some project is hidden from is refused them.
var everyProject = map[Action]bool{
	ActionWebhookAdmin:   true,
	ActionSyncAdmin:      true,
	ActionImport:         true,
	ActionRetentionWrite: true,
	ActionServerRead:     true,
}

// grantedAnywhere reports whether a grant gives the actor the scope in some
// project. A confinable action asked before its project is known passes on
// it, as a pinned token's does, because the service asks again once the
// project is known, and that answer decides.
func grantedAnywhere(actor *core.Actor, scope core.Scope) bool {
	for _, held := range actor.Projects {
		if slices.Contains(held, scope) {
			return true
		}
	}
	return false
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

// TokenHolder is whose a token is, as the service found it, since the policy
// holds no state and cannot look: the actor it acts as, that actor's owner
// when it is an agent somebody owns, and the project it is pinned to.
type TokenHolder struct {
	ActorID   string
	OwnerID   string
	ProjectID string
	// TokenID is the token in question, when there is one, so a rotation can
	// tell a token rotating itself from one rotating a sibling.
	TokenID string
}

// Speaks reports whether the token's holder is the actor itself or an agent
// the actor owns, the tokens a person manages without token:admin.
func (h TokenHolder) Speaks(actor *core.Actor) bool {
	return actor != nil && (h.ActorID == actor.ID || (h.OwnerID != "" && h.OwnerID == actor.ID))
}

// CanManageToken decides whether the actor may mint, list, revoke or pair a
// token held as h. token:admin reaches every token of the tenant. Without it
// a person manages their own tokens and those of the agents they own, and
// only while speaking for themselves: a session, or a token naming
// account:read that is not pinned to a project. A token handed to a script
// does not name it, so it cannot mint itself a wider or longer-lived sibling
// or revoke its person's sign-in. Which scopes a token may carry is the
// caller's ceiling, decided by the service.
func (p Policy) CanManageToken(actor *core.Actor, h TokenHolder) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	res := Resource{ProjectID: h.ProjectID, OwnerID: h.ActorID}
	admin := p.Can(actor, ActionTokenAdmin, res)
	if admin == nil {
		return nil
	}
	if !h.Speaks(actor) {
		return admin
	}
	if actor.ScopedToProject() {
		return admin
	}
	return p.ownAccount(actor, "managing your own tokens with a token needs the account:read scope")
}

// CanRotateToken decides whether the actor may rotate a token held as h. A
// token may rotate itself, so an agent renews its credential without
// token:admin, and a signed-in person their own tokens. Any other rotation,
// a script's token rotating a sibling included, is decided by CanManageToken,
// which asks for a credential that speaks for the person.
func (p Policy) CanRotateToken(actor *core.Actor, h TokenHolder) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if h.ActorID != actor.ID || actor.TokenID != "" && h.TokenID != actor.TokenID {
		return p.CanManageToken(actor, h)
	}
	if actor.ScopedToProject() && h.ProjectID != actor.ProjectID {
		return p.deny(ActionTokenAdmin, Resource{ProjectID: h.ProjectID, OwnerID: h.ActorID},
			"a token pinned to a project may rotate only a token pinned to the same project")
	}
	return nil
}

// CanCreateAgent decides whether the actor may add an agent. token:admin
// may. Otherwise the actor needs task:write, which a member holds and a
// viewer does not, and has to speak for itself, as CanManageToken asks: the
// agent it creates is its own, and a token handed to a script must not breed
// actors.
func (p Policy) CanCreateAgent(actor *core.Actor) error {
	if actor == nil {
		return core.Unauthenticated("no authenticated actor")
	}
	if p.Can(actor, ActionTokenAdmin, Resource{}) == nil {
		return nil
	}
	if err := p.Can(actor, ActionAgentCreate, Resource{}); err != nil {
		return err
	}
	if actor.ScopedToProject() {
		return p.deny(ActionAgentCreate, Resource{}, "token is pinned to a project and this action is not confined to one")
	}
	return p.ownAccount(actor, "creating an agent with a token needs the account:read scope")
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
// actor may read: no pin, grant or restriction hides a project of its tenant,
// so a task already read needs no per-project check on the tasks it names.
func (p Policy) ReadsEveryProject(actor *core.Actor) bool {
	return actor.ReadsEveryProject()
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

// ProjectStanding is what the caller of ProjectScopes found out about an
// actor's projects, since the policy holds no state and cannot look.
type ProjectStanding struct {
	// TenantAdmin is true when the actor, or the person behind its token, is
	// a tenant admin, whom no grant or restriction narrows.
	TenantAdmin bool
	// Restricted are the tenant's restricted projects.
	Restricted []string
	// Direct are the roles granted to the actor itself, by project.
	Direct map[string]core.ProjectRole
	// Groups are the highest roles granted to a group the actor is in, by
	// project.
	Groups map[string]core.ProjectRole
	// Granted are the scopes the actor's token was minted with, before its
	// owner's tenant role narrowed them, when the token is a person's own and
	// a grant may raise it. Nil for a session, and for a token a grant may
	// only narrow.
	Granted []core.Scope
}

// RoleSource is which rule of a standing decides a project's role.
type RoleSource string

// Role sources, in the order a standing tries them.
const (
	// RoleFromAdmin is a tenant admin, whom no grant or restriction decides.
	RoleFromAdmin RoleSource = "admin"
	// RoleFromDirect is a grant to the actor itself.
	RoleFromDirect RoleSource = "direct"
	// RoleFromGroup is the highest grant to a group the actor is in.
	RoleFromGroup RoleSource = "group"
	// RoleFromRestricted is a restricted project nothing grants the actor.
	RoleFromRestricted RoleSource = "restricted"
	// RoleFromTenant is a project nothing decides, left to the tenant role.
	RoleFromTenant RoleSource = "tenant"
)

// ProjectRole is the role that decides the actor's authority in a project,
// and whether one does at all: a grant to the actor, else the highest grant
// to its groups, else none on a restricted project. A tenant admin is never
// decided by one.
func (st ProjectStanding) ProjectRole(projectID string) (core.ProjectRole, bool) {
	role, from := st.Decides(projectID)
	return role, from != RoleFromAdmin && from != RoleFromTenant
}

// Decides is ProjectRole together with the rule that decided it.
func (st ProjectStanding) Decides(projectID string) (core.ProjectRole, RoleSource) {
	if st.TenantAdmin {
		return "", RoleFromAdmin
	}
	if r, ok := st.Direct[projectID]; ok {
		return r, RoleFromDirect
	}
	if r, ok := st.Groups[projectID]; ok {
		return r, RoleFromGroup
	}
	if slices.Contains(st.Restricted, projectID) {
		return core.ProjectRoleNone, RoleFromRestricted
	}
	return "", RoleFromTenant
}

// ProjectScopes is what the actor holds in each project a grant or a
// restriction decides. A person's session holds the role's scopes, so a
// grant raises a viewer as well as narrowing a member. A token holds the
// role's scopes that it was minted with, so a person's "*" token follows
// their grants, while an agent's token, one issued by somebody else, and a
// reader built from a credential's ceiling, such as an app password's, are
// only ever narrowed.
func (p Policy) ProjectScopes(actor *core.Actor, st ProjectStanding) core.ProjectScopes {
	if actor == nil || st.TenantAdmin {
		return nil
	}
	out := core.ProjectScopes{}
	consider := func(id string) {
		if _, done := out[id]; done {
			return
		}
		role, decided := st.ProjectRole(id)
		if !decided {
			return
		}
		out[id] = p.heldIn(actor, st, role.Scopes())
	}
	for _, id := range st.Restricted {
		consider(id)
	}
	for id := range st.Direct {
		consider(id)
	}
	for id := range st.Groups {
		consider(id)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// NarrowProjects holds the actor's project scopes to a person it answers to,
// such as the owner of the agent a token acts as. In a project both decide,
// the actor keeps what both hold; in one only the person's grant or
// restriction decides, the actor keeps what it holds of the person's role
// there; elsewhere the actor's own answer stands.
func (p Policy) NarrowProjects(actor *core.Actor, own, person core.ProjectScopes) core.ProjectScopes {
	if len(person) == 0 {
		return own
	}
	out := core.ProjectScopes{}
	for id, held := range own {
		out[id] = held
	}
	for id, theirs := range person {
		mine, decided := own[id]
		kept := []core.Scope{}
		for _, s := range theirs {
			if decided && slices.Contains(mine, s) || !decided && actor.HasScope(s) {
				kept = append(kept, s)
			}
		}
		out[id] = kept
	}
	return out
}

// heldIn is what the actor holds of the role's scopes.
func (p Policy) heldIn(actor *core.Actor, st ProjectStanding, ceiling []core.Scope) []core.Scope {
	out := []core.Scope{}
	switch {
	case actor.TokenID == "" && len(actor.Scopes) == 0:
		out = append(out, ceiling...)
	case st.Granted != nil:
		for _, s := range ceiling {
			if slices.Contains(st.Granted, s) || slices.Contains(st.Granted, core.ScopeAll) {
				out = append(out, s)
			}
		}
	default:
		for _, s := range ceiling {
			if actor.HasScope(s) {
				out = append(out, s)
			}
		}
	}
	return out
}

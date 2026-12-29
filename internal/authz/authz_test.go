// SPDX-License-Identifier: AGPL-3.0-or-later

package authz

import (
	"errors"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

const (
	tenantA = "tenant-a"
	tenantB = "tenant-b"
	projA   = "proj-a"
	projB   = "proj-b"
)

func resource() Resource { return Resource{TenantID: tenantA, ProjectID: projA} }

func roleActor(r core.Role) *core.Actor {
	return &core.Actor{ID: "u1", TenantID: tenantA, Kind: core.ActorUser, Handle: "u1", Role: r}
}

func scopeActor(scopes ...core.Scope) *core.Actor {
	return &core.Actor{ID: "t1", TenantID: tenantA, Kind: core.ActorAgent, Handle: "agent", Scopes: scopes}
}

func TestEveryActionMapsToAScope(t *testing.T) {
	for _, a := range Actions() {
		scope, ok := a.Scope()
		if !ok {
			t.Errorf("action %q has no scope", a)
			continue
		}
		if !slices.Contains(core.AllScopes, scope) {
			t.Errorf("action %q maps to scope %q outside the vocabulary", a, scope)
		}
	}
}

func TestEveryScopeIsReachableFromSomeAction(t *testing.T) {
	for _, s := range core.AllScopes {
		used := false
		for _, a := range Actions() {
			if got, _ := a.Scope(); got == s {
				used = true
				break
			}
		}
		if !used {
			t.Errorf("scope %q is not required by any action", s)
		}
	}
}

func TestActionsAreUniqueAndNamed(t *testing.T) {
	seen := map[Action]bool{}
	for _, a := range Actions() {
		if a.String() != string(a) || a == "" {
			t.Fatalf("bad action name %q", a)
		}
		if seen[a] {
			t.Errorf("duplicate action %q", a)
		}
		seen[a] = true
	}
	if len(seen) != len(actionScopes) {
		t.Errorf("Actions() returned %d actions, map holds %d", len(seen), len(actionScopes))
	}
}

func TestRoleActionMatrix(t *testing.T) {
	viewer := []Action{
		ActionTaskRead, ActionTaskStar, ActionViewArrange, ActionFilterSave, ActionCalendarFeed, ActionDAVPassword, ActionAvatarSelf,
		ActionInboxRead, ActionProjectRead, ActionWorkflowRead,
		ActionEventSubscribe, ActionAuditRead,
	}
	member := append([]Action{
		ActionTaskCreate, ActionTaskUpdate, ActionTaskTransition, ActionTaskClaim,
		ActionCommentWrite, ActionArtifactWrite, ActionExport, ActionTaskExport, ActionTemplateTenantWrite,
		ActionAgentCreate,
	}, viewer...)

	allowedByRole := map[core.Role][]Action{
		core.RoleViewer: viewer,
		core.RoleMember: member,
		core.RoleAdmin:  scopedActions(),
		core.Role(""):   nil,
	}

	p := New()
	for role, allowed := range allowedByRole {
		for _, action := range scopedActions() {
			want := slices.Contains(allowed, action)
			err := p.Can(roleActor(role), action, resource())
			got := err == nil
			if got != want {
				t.Errorf("role %q action %q: allowed=%v want=%v (err=%v)", role, action, got, want, err)
			}
			if !want && !core.IsKind(err, core.KindForbidden) {
				t.Errorf("role %q action %q: want forbidden, got %v", role, action, err)
			}
		}
	}
}

func TestRolesNest(t *testing.T) {
	p := New()
	for _, action := range Actions() {
		viewerOK := p.Allowed(roleActor(core.RoleViewer), action, resource())
		memberOK := p.Allowed(roleActor(core.RoleMember), action, resource())
		adminOK := p.Allowed(roleActor(core.RoleAdmin), action, resource())
		if viewerOK && !memberOK {
			t.Errorf("action %q allowed for viewer but not member", action)
		}
		if memberOK && !adminOK {
			t.Errorf("action %q allowed for member but not admin", action)
		}
	}
}

func TestScopeActionMatrix(t *testing.T) {
	p := New()
	for _, held := range core.AllScopes {
		actor := scopeActor(held)
		for _, action := range scopedActions() {
			required, _ := action.Scope()
			want := required == held
			err := p.Can(actor, action, resource())
			if (err == nil) != want {
				t.Errorf("scope %q action %q: allowed=%v want=%v (err=%v)", held, action, err == nil, want, err)
			}
		}
	}
}

func TestEmptyScopeSetDeniesEverything(t *testing.T) {
	p := New()
	actor := scopeActor()
	for _, action := range Actions() {
		err := p.Can(actor, action, resource())
		if !core.IsKind(err, core.KindForbidden) {
			t.Errorf("action %q: want forbidden, got %v", action, err)
		}
	}
}

func TestNoAuthWildcardActorAllowedEverywhere(t *testing.T) {
	p := New()
	actor := core.SystemActor(tenantA)
	for _, action := range scopedActions() {
		if err := p.Can(actor, action, resource()); err != nil {
			t.Errorf("wildcard actor denied %q: %v", action, err)
		}
	}
}

func TestNilActorIsUnauthenticated(t *testing.T) {
	p := New()
	err := p.Can(nil, ActionTaskRead, resource())
	if !core.IsKind(err, core.KindUnauthenticated) {
		t.Fatalf("want unauthenticated, got %v", err)
	}
	if p.Allowed(nil, ActionTaskRead, resource()) {
		t.Fatal("nil actor reported as allowed")
	}
}

func TestCrossTenantIsNotFoundNotForbidden(t *testing.T) {
	p := New()
	res := Resource{TenantID: tenantB, ProjectID: projA}
	for _, actor := range []*core.Actor{
		roleActor(core.RoleAdmin),
		core.SystemActor(tenantA),
		scopeActor(core.ScopeTaskRead),
	} {
		err := p.Can(actor, ActionTaskRead, res)
		if !core.IsKind(err, core.KindNotFound) {
			t.Errorf("actor %q cross-tenant: want not_found, got %v", actor.ID, err)
		}
		if core.IsKind(err, core.KindForbidden) {
			t.Errorf("actor %q cross-tenant leaked a forbidden error", actor.ID)
		}
	}
}

func TestCrossTenantCheckPrecedesScopeCheck(t *testing.T) {
	p := New()
	err := p.Can(scopeActor(), ActionTaskDelete, Resource{TenantID: tenantB})
	if !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("want not_found ahead of forbidden, got %v", err)
	}
}

func TestResourceWithoutTenantUsesActorTenant(t *testing.T) {
	p := New()
	if err := p.Can(roleActor(core.RoleAdmin), ActionTenantAdmin, Resource{}); err != nil {
		t.Fatalf("tenant-level action denied: %v", err)
	}
}

func TestProjectScopedTokenOutsideItsProject(t *testing.T) {
	p := New()
	actor := scopeActor(core.ScopeTaskRead)
	actor.ProjectID = projA

	if err := p.Can(actor, ActionTaskRead, Resource{TenantID: tenantA, ProjectID: projA}); err != nil {
		t.Fatalf("token denied inside its own project: %v", err)
	}
	err := p.Can(actor, ActionTaskRead, Resource{TenantID: tenantA, ProjectID: projB})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("want forbidden outside project, got %v", err)
	}
	if err := p.Can(actor, ActionTaskRead, Resource{TenantID: tenantA}); err != nil {
		t.Fatalf("project-scoped token denied a project-less resource: %v", err)
	}
}

func TestProjectScopedWildcardTokenStillBoundToProject(t *testing.T) {
	p := New()
	actor := scopeActor(core.ScopeAll)
	actor.ProjectID = projA
	err := p.Can(actor, ActionTaskRead, Resource{TenantID: tenantA, ProjectID: projB})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("want forbidden, got %v", err)
	}
}

func TestAgentTokenLeastPrivilege(t *testing.T) {
	agent := scopeActor(
		core.ScopeTaskRead, core.ScopeTaskClaim, core.ScopeTaskTransition, core.ScopeTaskWrite,
		core.ScopeCommentWrite, core.ScopeArtifactWrite, core.ScopeEventSubscribe,
	)
	p := New()

	denied := []Action{
		ActionProjectWrite, ActionTaskDelete, ActionUserAdmin, ActionTokenAdmin,
		ActionAuditRead, ActionTenantAdmin, ActionRetentionWrite, ActionImport, ActionFeatureAdmin,
	}
	for _, action := range denied {
		err := p.Can(agent, action, resource())
		if !core.IsKind(err, core.KindForbidden) {
			t.Errorf("agent token allowed %q (err=%v)", action, err)
		}
	}

	granted := []Action{
		ActionTaskRead, ActionTaskCreate, ActionTaskUpdate, ActionTaskTransition,
		ActionTaskClaim, ActionCommentWrite, ActionArtifactWrite, ActionEventSubscribe,
	}
	for _, action := range granted {
		if err := p.Can(agent, action, resource()); err != nil {
			t.Errorf("agent token denied %q: %v", action, err)
		}
	}
}

func TestUnknownActionIsForbidden(t *testing.T) {
	p := New()
	err := p.Can(core.SystemActor(tenantA), Action("task.nope"), resource())
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("want forbidden for unknown action, got %v", err)
	}
	if _, ok := Action("task.nope").Scope(); ok {
		t.Fatal("unknown action resolved a scope")
	}
}

func TestDenialDetailsNameActionAndScope(t *testing.T) {
	p := New()
	err := p.Can(scopeActor(), ActionTaskDelete, Resource{TenantID: tenantA, ProjectID: projA, OwnerID: "u9"})
	var domain *core.Error
	if !errors.As(err, &domain) {
		t.Fatalf("want *core.Error, got %T", err)
	}
	if domain.Details["action"] != string(ActionTaskDelete) {
		t.Errorf("missing action detail: %v", domain.Details)
	}
	if domain.Details["scope"] != string(core.ScopeTaskDelete) {
		t.Errorf("missing scope detail: %v", domain.Details)
	}
	if domain.Details["owner_id"] != "u9" {
		t.Errorf("missing owner detail: %v", domain.Details)
	}
	if domain.Details["project_id"] != projA {
		t.Errorf("project detail = %v, want %q: %v", domain.Details["project_id"], projA, domain.Details)
	}
}

// A detail is carried when it says something. A project-less resource must not
// grow an empty project_id, which a consumer would read as "project unknown"
// rather than "not scoped to a project".
func TestDenialOmitsDetailsTheResourceDoesNotCarry(t *testing.T) {
	p := New()
	err := p.Can(scopeActor(), ActionTaskDelete, Resource{TenantID: tenantA, OwnerID: "u9"})
	var domain *core.Error
	if !errors.As(err, &domain) {
		t.Fatalf("want *core.Error, got %T", err)
	}
	if got, ok := domain.Details["project_id"]; ok {
		t.Errorf("project_id detail = %v on a project-less resource, want it absent: %v", got, domain.Details)
	}
	if domain.Details["owner_id"] != "u9" {
		t.Errorf("owner detail dropped alongside: %v", domain.Details)
	}

	err = p.Can(scopeActor(), ActionTaskDelete, Resource{TenantID: tenantA, ProjectID: projB})
	if !errors.As(err, &domain) {
		t.Fatalf("want *core.Error, got %T", err)
	}
	if domain.Details["project_id"] != projB {
		t.Errorf("project detail = %v, want %q: %v", domain.Details["project_id"], projB, domain.Details)
	}
	if got, ok := domain.Details["owner_id"]; ok {
		t.Errorf("owner_id detail = %v on an owner-less resource, want it absent: %v", got, domain.Details)
	}
}

func TestAllowedMirrorsCan(t *testing.T) {
	p := New()
	cases := []*core.Actor{
		roleActor(core.RoleViewer), roleActor(core.RoleMember), roleActor(core.RoleAdmin),
		scopeActor(core.ScopeTaskRead), core.SystemActor(tenantA),
	}
	for _, actor := range cases {
		for _, action := range Actions() {
			for _, res := range []Resource{resource(), {TenantID: tenantB}, {}} {
				want := p.Can(actor, action, res) == nil
				if got := p.Allowed(actor, action, res); got != want {
					t.Errorf("actor %q action %q res %+v: Allowed=%v Can=%v", actor.ID, action, res, got, want)
				}
			}
		}
	}
}

// A project-pinned token used to be confined only when the call site happened
// to name a project, so it could export the whole tenant, read the tenant's
// audit log, mint itself an unpinned token and write tenant-wide state. Nothing
// outside the confinable set may be reached by a pinned token at all.
func TestProjectPinnedTokenCannotReachTenantWideActions(t *testing.T) {
	p := New()
	tenantWide := []Action{
		ActionExport, ActionImport, ActionAuditRead,
		ActionTokenAdmin, ActionUserAdmin, ActionWebhookAdmin, ActionTenantAdmin,
		ActionSyncAdmin, ActionRetentionWrite, ActionWorkflowWrite, ActionFeatureAdmin,
	}
	for _, action := range tenantWide {
		actor := scopeActor(core.ScopeAll)
		actor.ProjectID = projA
		for _, res := range []Resource{{}, {TenantID: tenantA}, {TenantID: tenantA, ProjectID: projA}} {
			err := p.Can(actor, action, res)
			if !core.IsKind(err, core.KindForbidden) {
				t.Errorf("pinned token allowed %q on %+v (err=%v)", action, res, err)
			}
		}
		if unpinned := scopeActor(core.ScopeAll); p.Can(unpinned, action, Resource{TenantID: tenantA}) != nil {
			t.Errorf("unpinned token denied %q", action)
		}
	}
}

// The confinable actions stay available to a pinned token inside its project,
// or pinning a token would make it useless rather than confined.
func TestProjectPinnedTokenKeepsItsOwnProject(t *testing.T) {
	p := New()
	for _, action := range Actions() {
		if !action.ProjectConfinable() {
			continue
		}
		actor := scopeActor(core.ScopeAll)
		actor.ProjectID = projA
		if err := p.Can(actor, action, Resource{TenantID: tenantA, ProjectID: projA}); err != nil {
			t.Errorf("pinned token denied %q inside its own project: %v", action, err)
		}
		if err := p.Can(actor, action, Resource{TenantID: tenantA, ProjectID: projB}); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("pinned token allowed %q in another project (err=%v)", action, err)
		}
	}
}

// Every action is classified, so a new action is tenant-wide by default rather
// than silently reachable by a pinned token.
func TestEveryActionIsClassifiedForConfinement(t *testing.T) {
	for _, a := range Actions() {
		if _, named := projectConfinable[a]; !named && a.ProjectConfinable() {
			t.Errorf("action %q is confinable without being named", a)
		}
	}
	if Action("task.nope").ProjectConfinable() {
		t.Error("an unknown action reported itself confinable")
	}
	for a := range projectConfinable {
		if !slices.Contains(Actions(), a) {
			t.Errorf("confinable set names unknown action %q", a)
		}
	}
}

// TestClearingAnotherUsersSecondFactorIsAdminOnly names the one authority the
// second factor adds. It is covered by the role matrix above as one row among
// many; it is stated separately because the property it asserts is the whole
// reason the scope exists, and a row of a generated matrix is not somewhere a
// reader looks for that.
func TestClearingAnotherUsersSecondFactorIsAdminOnly(t *testing.T) {
	p := New()
	cases := []struct {
		role core.Role
		want bool
	}{
		{core.RoleViewer, false},
		{core.RoleMember, false},
		{core.RoleAdmin, true},
	}
	for _, tc := range cases {
		t.Run(string(tc.role), func(t *testing.T) {
			err := p.Can(roleActor(tc.role), ActionTOTPAdmin, resource())
			if (err == nil) != tc.want {
				t.Fatalf("role %q clearing a second factor: allowed=%v want=%v (err=%v)",
					tc.role, err == nil, tc.want, err)
			}
			if !tc.want && !core.IsKind(err, core.KindForbidden) {
				t.Fatalf("role %q was refused with %v, want a forbidden error", tc.role, err)
			}
		})
	}
	// A project-pinned token reaches tenant-wide state here, so it is refused
	// outright rather than held inside its own project.
	if ActionTOTPAdmin.ProjectConfinable() {
		t.Fatal("clearing a second factor is confinable to a project, which it does not belong to")
	}
}

// scopedActions are the actions Can decides. ActionGlobalAdmin is decided by
// CanGlobal and Can refuses it outright, which TestCanNeverGrantGlobalAdmin
// pins.
func scopedActions() []Action {
	return slices.DeleteFunc(Actions(), func(a Action) bool {
		return a == ActionGlobalAdmin || a == ActionAccountRead || a == ActionSCIMProvision || a == ActionDAVSync
	})
}

// TestSCIMProvisionIsHeldOnlyWhenNamed: neither the wildcard, the system
// actor nor the admin role provisions over SCIM; only a token naming the scope.
func TestSCIMProvisionIsHeldOnlyWhenNamed(t *testing.T) {
	p := New()
	for name, actor := range map[string]*core.Actor{
		"system":     core.SystemActor(tenantA),
		"admin role": roleActor(core.RoleAdmin),
		"wildcard":   scopeActor(core.ScopeAll),
	} {
		if err := p.Can(actor, ActionSCIMProvision, resource()); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("Can(%s, scim provision) = %v, want forbidden", name, err)
		}
	}
	if err := p.Can(scopeActor(core.ScopeSCIMProvision), ActionSCIMProvision, resource()); err != nil {
		t.Errorf("a scim:provision token is refused: %v", err)
	}
}

func TestCanNeverGrantGlobalAdmin(t *testing.T) {
	p := New()
	for name, actor := range map[string]*core.Actor{
		"system":           core.SystemActor(tenantA),
		"admin role":       roleActor(core.RoleAdmin),
		"global:admin":     scopeActor(core.ScopeGlobalAdmin),
		"wildcard + named": scopeActor(core.ScopeAll, core.ScopeGlobalAdmin),
	} {
		if err := p.Can(actor, ActionGlobalAdmin, resource()); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("Can(%s, global admin) = %v, want forbidden", name, err)
		}
	}
}

func TestCanGlobal(t *testing.T) {
	session := &core.Actor{ID: "u1", TenantID: tenantA, Kind: core.ActorUser, Role: core.RoleAdmin}
	token := func(scopes ...core.Scope) *core.Actor {
		return &core.Actor{ID: "u1", TenantID: tenantA, Kind: core.ActorAgent, TokenID: "t1", Scopes: scopes}
	}
	pinned := token(core.ScopeGlobalAdmin)
	pinned.ProjectID = "p1"
	tests := []struct {
		name     string
		actor    *core.Actor
		standing GlobalStanding
		want     bool
	}{
		{"shell holding the database", session, GlobalStanding{DirectStore: true}, true},
		{"session of a global admin", session, GlobalStanding{GlobalAdmin: true}, true},
		{"session of a tenant admin", session, GlobalStanding{}, false},
		{"token naming the scope, global admin", token(core.ScopeGlobalAdmin), GlobalStanding{GlobalAdmin: true}, true},
		{"wildcard token, global admin", token(core.ScopeAll), GlobalStanding{GlobalAdmin: true}, false},
		{"token naming the scope, not a global admin", token(core.ScopeGlobalAdmin), GlobalStanding{}, false},
		{"token over a local store is still a token", token(core.ScopeAll), GlobalStanding{DirectStore: true}, false},
		{"project-pinned token", pinned, GlobalStanding{GlobalAdmin: true}, false},
	}
	p := New()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := p.CanGlobal(tc.actor, tc.standing)
			if (err == nil) != tc.want {
				t.Fatalf("CanGlobal = %v, want allowed=%v", err, tc.want)
			}
			if !tc.want && !core.IsKind(err, core.KindForbidden) {
				t.Errorf("CanGlobal = %v, want forbidden", err)
			}
		})
	}
	if err := p.CanGlobal(nil, GlobalStanding{DirectStore: true}); !core.IsKind(err, core.KindUnauthenticated) {
		t.Errorf("CanGlobal(nil) = %v, want unauthenticated", err)
	}
}

// Reading one's own account is the person's in the browser, and a token's
// only when it names account:read: "*" does not carry it.
func TestCanReadAccount(t *testing.T) {
	p := New()
	token := func(scopes ...core.Scope) *core.Actor {
		a := scopeActor(scopes...)
		a.TokenID = "tok"
		return a
	}
	pinned := token(core.ScopeAccountRead)
	pinned.ProjectID = "p1"
	for _, tc := range []struct {
		name  string
		actor *core.Actor
		want  bool
	}{
		{"browser session", roleActor(core.RoleViewer), true},
		{"token naming account:read", token(core.ScopeAccountRead), true},
		{"token with *", token(core.ScopeAll), false},
		{"token pinned to a project", pinned, false},
	} {
		if err := p.CanReadAccount(tc.actor); (err == nil) != tc.want {
			t.Errorf("%s: CanReadAccount = %v, want allowed=%v", tc.name, err, tc.want)
		}
		if err := p.CanManageSessions(tc.actor); (err == nil) != tc.want {
			t.Errorf("%s: CanManageSessions = %v, want allowed=%v", tc.name, err, tc.want)
		}
	}
	if err := p.Can(token(core.ScopeAccountRead), ActionAccountRead, resource()); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("Can deciding account.read = %v, want it refused to the dedicated check", err)
	}
}

func TestCanRotateToken(t *testing.T) {
	p := New()
	agent := scopeActor(core.ScopeTaskRead)
	pinned := scopeActor(core.ScopeTaskRead)
	pinned.ProjectID = projA
	member := roleActor(core.RoleMember)
	for _, tc := range []struct {
		name   string
		actor  *core.Actor
		holder TokenHolder
		want   bool
	}{
		{"own token without token:admin", agent, TokenHolder{ActorID: agent.ID}, true},
		{"another actor's token without token:admin", agent, TokenHolder{ActorID: "someone"}, false},
		{"another actor's token with token:admin", scopeActor(core.ScopeTokenAdmin), TokenHolder{ActorID: "someone"}, true},
		{"admin role on another actor's token", roleActor(core.RoleAdmin), TokenHolder{ActorID: "someone"}, true},
		{"member role on another actor's token", member, TokenHolder{ActorID: "someone"}, false},
		{"member on an agent they own", member, TokenHolder{ActorID: "bot", OwnerID: member.ID}, true},
		{"member on an agent somebody else owns", member, TokenHolder{ActorID: "bot", OwnerID: "else"}, false},
		{"pinned caller, sibling pinned to the same project", pinned, TokenHolder{ActorID: pinned.ID, ProjectID: projA}, true},
		{"pinned caller, unpinned sibling", pinned, TokenHolder{ActorID: pinned.ID}, false},
		{"pinned caller, sibling pinned elsewhere", pinned, TokenHolder{ActorID: pinned.ID, ProjectID: projB}, false},
	} {
		err := p.CanRotateToken(tc.actor, tc.holder)
		if (err == nil) != tc.want {
			t.Errorf("%s: CanRotateToken = %v, want allowed=%v", tc.name, err, tc.want)
		}
		if err != nil && !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%s: refusal %v is not forbidden", tc.name, err)
		}
	}
	if err := p.CanRotateToken(nil, TokenHolder{ActorID: "x"}); !core.IsKind(err, core.KindUnauthenticated) {
		t.Errorf("nil actor: %v, want unauthenticated", err)
	}
}

// TestCanManageToken: token:admin reaches every token; anybody else their own
// and their agents', and only on a credential that speaks for the person.
func TestCanManageToken(t *testing.T) {
	p := New()
	token := func(a *core.Actor, scopes ...core.Scope) *core.Actor {
		out := *a
		out.TokenID, out.Scopes, out.Role = "tok", scopes, ""
		return &out
	}
	viewer := roleActor(core.RoleViewer)
	member := roleActor(core.RoleMember)
	// A person's token reaches the policy narrowed to their role, so a
	// member's "*" token holds the member's scopes and not token:admin.
	login := token(member, append(core.RoleMember.Scopes(), core.ScopeAccountRead)...)
	script := token(member, core.RoleMember.Scopes()...)
	pinnedLogin := token(member, core.ScopeTaskRead, core.ScopeAccountRead)
	pinnedLogin.ProjectID = projA
	adminScript := token(roleActor(core.RoleAdmin), core.ScopeAll)
	pinnedAdmin := token(roleActor(core.RoleAdmin), core.ScopeAll)
	pinnedAdmin.ProjectID = projA
	self := func(a *core.Actor) TokenHolder { return TokenHolder{ActorID: a.ID} }
	own := TokenHolder{ActorID: "bot", OwnerID: member.ID}
	theirs := TokenHolder{ActorID: "bot", OwnerID: "else"}
	unowned := TokenHolder{ActorID: "bot"}
	person := TokenHolder{ActorID: "bob"}
	for _, tc := range []struct {
		name   string
		actor  *core.Actor
		holder TokenHolder
		want   bool
		scope  core.Scope
	}{
		{"viewer session, own", viewer, self(viewer), true, ""},
		{"member session, own", member, self(member), true, ""},
		{"member session, own agent", member, own, true, ""},
		{"member session, somebody else's agent", member, theirs, false, core.ScopeTokenAdmin},
		{"member session, unowned agent", member, unowned, false, core.ScopeTokenAdmin},
		{"member session, another person", member, person, false, core.ScopeTokenAdmin},
		{"login token, own", login, self(login), true, ""},
		{"login token, own agent", login, own, true, ""},
		{"script token, own", script, self(script), false, core.ScopeAccountRead},
		{"script token, own agent", script, own, false, core.ScopeAccountRead},
		{"pinned login token, own", pinnedLogin, self(pinnedLogin), false, core.ScopeTokenAdmin},
		{"admin session, another person", roleActor(core.RoleAdmin), person, true, ""},
		{"admin script token, another person", adminScript, person, true, ""},
		{"pinned admin token, another person", pinnedAdmin, person, false, core.ScopeTokenAdmin},
		{"token:admin delegate, unowned agent", scopeActor(core.ScopeTokenAdmin), unowned, true, ""},
	} {
		err := p.CanManageToken(tc.actor, tc.holder)
		if (err == nil) != tc.want {
			t.Errorf("%s: CanManageToken = %v, want allowed=%v", tc.name, err, tc.want)
			continue
		}
		if err == nil {
			continue
		}
		var e *core.Error
		if !errors.As(err, &e) || e.Kind != core.KindForbidden || e.Details["scope"] != string(tc.scope) {
			t.Errorf("%s: refusal %v, want forbidden naming %s", tc.name, err, tc.scope)
		}
	}
	if err := p.CanManageToken(nil, unowned); !core.IsKind(err, core.KindUnauthenticated) {
		t.Errorf("nil actor: %v, want unauthenticated", err)
	}
}

// TestCanCreateAgent: a member or admin speaking for themselves may, a viewer
// and a script token may not.
func TestCanCreateAgent(t *testing.T) {
	p := New()
	member := roleActor(core.RoleMember)
	script := *member
	script.TokenID, script.Scopes, script.Role = "tok", core.RoleMember.Scopes(), ""
	login := script
	login.Scopes = append(core.RoleMember.Scopes(), core.ScopeAccountRead)
	pinned := login
	pinned.ProjectID = projA
	for _, tc := range []struct {
		name  string
		actor *core.Actor
		want  bool
	}{
		{"viewer", roleActor(core.RoleViewer), false},
		{"member", member, true},
		{"admin", roleActor(core.RoleAdmin), true},
		{"member's login token", &login, true},
		{"member's script token", &script, false},
		{"pinned login token", &pinned, false},
		{"token:admin delegate", scopeActor(core.ScopeTokenAdmin), true},
	} {
		err := p.CanCreateAgent(tc.actor)
		if (err == nil) != tc.want {
			t.Errorf("%s: CanCreateAgent = %v, want allowed=%v", tc.name, err, tc.want)
		}
		if err != nil && !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%s: refusal %v is not forbidden", tc.name, err)
		}
	}
	var e *core.Error
	if err := p.CanCreateAgent(roleActor(core.RoleViewer)); !errors.As(err, &e) || e.Details["scope"] != string(core.ScopeTaskWrite) {
		t.Errorf("a viewer's refusal %v does not name task:write", err)
	}
	if ActionAgentCreate.ProjectConfinable() {
		t.Error("creating an agent is confinable to a project")
	}
}

// TestDAVSyncIsHeldOnlyByAnAppPassword: neither the wildcard, the system actor
// nor the admin role reads over CalDAV; only a token naming caldav. Managing
// app passwords needs task:read and is not confinable to a project.
func TestDAVSyncIsHeldOnlyByAnAppPassword(t *testing.T) {
	p := New()
	for name, actor := range map[string]*core.Actor{
		"system":     core.SystemActor(tenantA),
		"admin role": roleActor(core.RoleAdmin),
		"wildcard":   scopeActor(core.ScopeAll),
	} {
		if err := p.Can(actor, ActionDAVSync, resource()); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%s: %v, want forbidden", name, err)
		}
	}
	if err := p.Can(scopeActor(core.ScopeCaldav), ActionDAVSync, resource()); err != nil {
		t.Errorf("an app password: %v", err)
	}
	if err := p.Can(scopeActor(core.ScopeCaldav), ActionTaskRead, resource()); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("an app password read tasks directly: %v", err)
	}
	if ActionDAVPassword.ProjectConfinable() || ActionDAVSync.ProjectConfinable() {
		t.Error("a dav action is project-confinable")
	}
	if err := p.Can(roleActor(core.RoleViewer), ActionDAVPassword, resource()); err != nil {
		t.Errorf("a viewer cannot manage their app passwords: %v", err)
	}
}

// ReadsEveryProject is a promise that Can answers a task read alike for every
// project, which is what lets the service skip the per-project check.
func TestReadsEveryProjectMeansCanReadsAlikeEverywhere(t *testing.T) {
	p := New()
	actors := []*core.Actor{
		{ID: "u", TenantID: tenantA, Scopes: []core.Scope{core.ScopeAll}},
		{ID: "r", TenantID: tenantA, Scopes: []core.Scope{core.ScopeTaskRead}},
		{ID: "n", TenantID: tenantA, Scopes: []core.Scope{core.ScopeEventSubscribe}},
		{ID: "pin", TenantID: tenantA, ProjectID: projA, Scopes: []core.Scope{core.ScopeTaskRead}},
		nil,
	}
	for _, a := range actors {
		inA := p.Allowed(a, ActionTaskRead, Resource{TenantID: tenantA, ProjectID: projA})
		inB := p.Allowed(a, ActionTaskRead, Resource{TenantID: tenantA, ProjectID: projB})
		if p.ReadsEveryProject(a) && inA != inB {
			t.Errorf("actor %+v: ReadsEveryProject but reads %v in A and %v in B", a, inA, inB)
		}
		if a != nil && a.ProjectID != "" && p.ReadsEveryProject(a) {
			t.Errorf("a pinned actor reads every project")
		}
	}
}

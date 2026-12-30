// SPDX-License-Identifier: AGPL-3.0-or-later

package authz

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

var projectActions = []Action{
	ActionTaskRead, ActionTaskCreate, ActionTaskTransition, ActionTaskClaim, ActionTaskDelete,
	ActionCommentWrite, ActionProjectRead, ActionProjectWrite, ActionProjectGrant, ActionProjectDelete,
	ActionTaskReclaim, ActionTaskApprove, ActionTaskLevel,
}

func withGrant(actor *core.Actor, st ProjectStanding) *core.Actor {
	actor.Projects = New().ProjectScopes(actor, st)
	return actor
}

func TestProjectRoleActionMatrix(t *testing.T) {
	p := New()
	for _, tenant := range []core.Role{core.RoleViewer, core.RoleMember} {
		for _, role := range core.ProjectRoles {
			actor := withGrant(roleActor(tenant), ProjectStanding{Direct: map[string]core.ProjectRole{projA: role}})
			for _, action := range projectActions {
				scope, _ := action.Scope()
				want := slices.Contains(role.Scopes(), scope) && action != ActionProjectDelete
				err := p.Can(actor, action, resource())
				if got := err == nil; got != want {
					t.Errorf("tenant %s, project %s, %s: allowed=%v, want %v (%v)", tenant, role, action, got, want, err)
				}
			}
		}
	}
}

func TestATenantAdminIsNeverNarrowed(t *testing.T) {
	p := New()
	admin := withGrant(roleActor(core.RoleAdmin), ProjectStanding{
		TenantAdmin: true, Restricted: []string{projA},
		Direct: map[string]core.ProjectRole{projA: core.ProjectRoleNone},
	})
	if admin.Projects != nil {
		t.Fatalf("a tenant admin holds project scopes %v", admin.Projects)
	}
	for _, action := range projectActions {
		if err := p.Can(admin, action, resource()); err != nil {
			t.Errorf("tenant admin refused %s: %v", action, err)
		}
	}
}

func TestWithoutGrantsTheTenantRoleDecides(t *testing.T) {
	p := New()
	for _, tenant := range []core.Role{core.RoleViewer, core.RoleMember} {
		plain := roleActor(tenant)
		scoped := withGrant(roleActor(tenant), ProjectStanding{Restricted: []string{projB}})
		for _, action := range projectActions {
			want := p.Can(plain, action, resource()) == nil
			if got := p.Can(scoped, action, resource()) == nil; got != want {
				t.Errorf("tenant %s, %s on an open project: allowed=%v, want %v as without grants", tenant, action, got, want)
			}
		}
	}
}

func TestARestrictedProjectIsHiddenWithoutAGrant(t *testing.T) {
	p := New()
	member := withGrant(roleActor(core.RoleMember), ProjectStanding{Restricted: []string{projA}})
	if !member.HidesProject(projA) || member.HidesProject(projB) {
		t.Fatalf("hidden: %s=%v %s=%v", projA, member.HidesProject(projA), projB, member.HidesProject(projB))
	}
	err := p.Can(member, ActionTaskRead, resource())
	var e *core.Error
	if !errors.As(err, &e) || e.Kind != core.KindForbidden {
		t.Fatalf("reading a hidden project: %v", err)
	}
	if strings.Contains(err.Error(), projA) || e.Details["project_id"] != nil {
		t.Errorf("the refusal names the hidden project: %v %+v", err, e.Details)
	}
	if err := p.Can(member, ActionTaskRead, Resource{TenantID: tenantA, ProjectID: projB}); err != nil {
		t.Errorf("an open project was refused: %v", err)
	}
}

func TestAGroupGrantGivesTheHighestRoleAndADirectGrantWins(t *testing.T) {
	st := ProjectStanding{
		Restricted: []string{projA, projB},
		Groups:     map[string]core.ProjectRole{projA: core.ProjectRoleMaintainer, projB: core.ProjectRoleMember},
		Direct:     map[string]core.ProjectRole{projB: core.ProjectRoleViewer},
	}
	actor := withGrant(roleActor(core.RoleViewer), st)
	p := New()
	if err := p.Can(actor, ActionTaskDelete, resource()); err != nil {
		t.Errorf("a maintainer group grant does not delete: %v", err)
	}
	if err := p.Can(actor, ActionTaskCreate, Resource{TenantID: tenantA, ProjectID: projB}); err == nil {
		t.Error("the direct viewer grant did not win over the member group grant")
	}
}

func TestATokenIsCappedByWhatItWasMinted(t *testing.T) {
	p := New()
	grant := ProjectStanding{Direct: map[string]core.ProjectRole{projA: core.ProjectRoleManager}}

	agent := scopeActor(core.ScopeTaskRead, core.ScopeTaskWrite)
	agent.TokenID = "tok"
	agent = withGrant(agent, grant)
	if err := p.Can(agent, ActionTaskDelete, resource()); err == nil {
		t.Error("a grant raised an agent token past its scopes")
	}
	if err := p.Can(agent, ActionTaskCreate, resource()); err != nil {
		t.Errorf("an agent token lost a scope it holds: %v", err)
	}

	own := &core.Actor{ID: "u1", TenantID: tenantA, Kind: core.ActorUser, Role: core.RoleViewer,
		TokenID: "tok", Scopes: core.RoleViewer.Scopes()}
	withRaw := grant
	withRaw.Granted = []core.Scope{core.ScopeAll}
	own = withGrant(own, withRaw)
	if err := p.Can(own, ActionTaskDelete, resource()); err != nil {
		t.Errorf("a person's own * token does not follow their manager grant: %v", err)
	}

	narrowed := withGrant(scopeActor(core.ScopeAll),
		ProjectStanding{Direct: map[string]core.ProjectRole{projA: core.ProjectRoleViewer}})
	if err := p.Can(narrowed, ActionTaskCreate, resource()); err == nil {
		t.Error("a viewer grant did not narrow a * token")
	}
}

func TestEveryProjectActionsAreRefusedToANarrowedActor(t *testing.T) {
	p := New()
	agent := withGrant(scopeActor(core.ScopeAll), ProjectStanding{Restricted: []string{projA}})
	for action := range everyProject {
		if err := p.Can(agent, action, Resource{TenantID: tenantA}); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%s allowed to an actor a project is hidden from: %v", action, err)
		}
	}
	open := withGrant(scopeActor(core.ScopeAll), ProjectStanding{Direct: map[string]core.ProjectRole{projA: core.ProjectRoleManager}})
	if err := p.Can(open, ActionImport, Resource{TenantID: tenantA}); err != nil {
		t.Errorf("an actor who sees every project was refused import: %v", err)
	}
}

func TestAGrantAnywherePassesTheTenantWideCheck(t *testing.T) {
	p := New()
	viewer := withGrant(roleActor(core.RoleViewer), ProjectStanding{Direct: map[string]core.ProjectRole{projA: core.ProjectRoleMember}})
	if err := p.Can(viewer, ActionTaskCreate, Resource{TenantID: tenantA}); err != nil {
		t.Errorf("a member grant does not pass the check before the project is known: %v", err)
	}
	if err := p.Can(viewer, ActionTaskCreate, Resource{TenantID: tenantA, ProjectID: projB}); err == nil {
		t.Error("a member grant in one project let a viewer write another")
	}
	if err := p.Can(viewer, ActionProjectDelete, Resource{TenantID: tenantA}); err == nil {
		t.Error("project delete passed on a grant")
	}
}

func TestAPinnedTokenMayNotManageAccess(t *testing.T) {
	tok := scopeActor(core.ScopeAll)
	tok.ProjectID = projA
	if err := New().Can(tok, ActionProjectGrant, resource()); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a pinned token managed its project's access: %v", err)
	}
	if err := New().Can(tok, ActionTaskLevel, resource()); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a pinned token changed a task's level: %v", err)
	}
	if err := New().Can(tok, ActionProjectDelete, resource()); err != nil {
		t.Fatalf("a pinned token lost deleting its project: %v", err)
	}
}

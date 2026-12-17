// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// accessFixture is a tenant with an open project "infra" and a project
// "secret", each holding a task, an admin, and a member "mo" and a viewer
// "vi" acting through sessions.
type accessFixture struct {
	l               *Local
	scope           core.TenantScope
	admin, mo, vi   context.Context
	moA, viA        *core.Actor
	infra, secret   *core.Project
	infraT, secretT *core.Task
}

func newAccessFixture(t *testing.T) *accessFixture {
	t.Helper()
	l, ctx, scope, _, infra := newTaskFixture(t)
	f := &accessFixture{l: l, scope: scope, admin: ctx, infra: infra}
	f.secret = seedTaskProject(t, l, scope, "secret")
	f.moA = seedTaskActor(t, l, scope, "mo", core.RoleMember)
	f.viA = seedTaskActor(t, l, scope, "vi", core.RoleViewer)
	f.mo, f.vi = taskContext(f.moA), taskContext(f.viA)
	f.infraT = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "open work", ProjectRef: "infra"})
	f.secretT = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "secret work", ProjectRef: "secret"})
	return f
}

func (f *accessFixture) restrict(t *testing.T, key string, on bool) {
	t.Helper()
	if _, err := f.l.SetProjectRestricted(f.admin, key, core.ProjectRestrictionInput{Restricted: on}); err != nil {
		t.Fatalf("restricting %s=%v: %v", key, on, err)
	}
}

func (f *accessFixture) grant(t *testing.T, key, subject string, role core.ProjectRole) {
	t.Helper()
	if _, err := f.l.PutProjectGrant(f.admin, key, core.ProjectGrantInput{Subject: subject, Role: role}); err != nil {
		t.Fatalf("granting %s %s on %s: %v", subject, role, key, err)
	}
}

func projectKeys(t *testing.T, l *Local, ctx context.Context) []string {
	t.Helper()
	ps, _, err := l.ListProjects(ctx, core.ProjectFilter{})
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	keys := []string{}
	for _, p := range ps {
		keys = append(keys, p.Key)
	}
	slices.Sort(keys)
	return keys
}

func visibleTitles(t *testing.T, l *Local, ctx context.Context, f core.TaskFilter) ([]string, int) {
	t.Helper()
	page, err := l.ListTasks(ctx, f)
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	out := []string{}
	for _, task := range page.Tasks {
		out = append(out, task.Title)
	}
	return out, page.Total
}

func TestWithoutGrantsEveryoneSeesWhatTheyDidBefore(t *testing.T) {
	f := newAccessFixture(t)
	for _, tc := range []struct {
		name string
		ctx  context.Context
		role core.ProjectRole
	}{
		{"admin", f.admin, core.ProjectRoleManager},
		{"member", f.mo, core.ProjectRoleMember},
		{"viewer", f.vi, core.ProjectRoleViewer},
	} {
		if got := projectKeys(t, f.l, tc.ctx); !slices.Equal(got, []string{"infra", "secret"}) {
			t.Errorf("%s lists %v", tc.name, got)
		}
		p, err := f.l.GetProject(tc.ctx, "secret")
		if err != nil || p.Restricted || p.YourRole != tc.role {
			t.Errorf("%s reads secret: restricted=%v role=%q, want role %q (%v)", tc.name, p != nil && p.Restricted, p.YourRole, tc.role, err)
		}
	}
	if _, err := f.l.CreateTask(f.mo, core.CreateTaskInput{Title: "x", ProjectRef: "secret"}); err != nil {
		t.Errorf("a member lost writing an open project: %v", err)
	}
	if _, err := f.l.CreateTask(f.vi, core.CreateTaskInput{Title: "x", ProjectRef: "secret"}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a viewer wrote an open project: %v", err)
	}
}

func TestARestrictedProjectLeaksNothingToSomeoneWithoutAGrant(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)

	if got := projectKeys(t, f.l, f.mo); !slices.Equal(got, []string{"infra"}) {
		t.Errorf("ListProjects shows %v", got)
	}
	titles, total := visibleTitles(t, f.l, f.mo, core.TaskFilter{})
	if slices.Contains(titles, "secret work") || total != 1 {
		t.Errorf("ListTasks shows %v, total %d", titles, total)
	}
	if titles, total := visibleTitles(t, f.l, f.mo, core.TaskFilter{Query: "secret"}); len(titles) != 0 || total != 0 {
		t.Errorf("a search finds %v, total %d", titles, total)
	}

	_, hiddenErr := f.l.GetProject(f.mo, "secret")
	_, unknownErr := f.l.GetProject(f.mo, "nosuch")
	if !core.IsKind(hiddenErr, core.KindNotFound) ||
		strings.ReplaceAll(hiddenErr.Error(), "secret", "nosuch") != unknownErr.Error() {
		t.Errorf("a hidden project answers %v, an unknown one %v", hiddenErr, unknownErr)
	}
	if _, err := f.l.GetTask(f.mo, core.TaskRef{ID: f.secretT.ID}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("GetTask on a hidden project's task: %v", err)
	}
	if _, err := f.l.CreateTask(f.mo, core.CreateTaskInput{Title: "x", ProjectRef: "secret"}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("creating in a hidden project: %v", err)
	}

	stats, err := f.l.Stats(f.mo, core.StatsInput{})
	if err != nil || stats.Created != 1 {
		t.Errorf("Stats counts %d created, want only the open task (%v)", stats.Created, err)
	}
	if _, err := f.l.Stats(f.mo, core.StatsInput{ProjectRef: "secret"}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("Stats of a hidden project: %v", err)
	}

	events, err := f.l.PollEvents(f.mo, core.EventPollInput{Limit: 200})
	if err != nil {
		t.Fatalf("PollEvents: %v", err)
	}
	for _, e := range events.Events {
		if e.ProjectID == f.secret.ID || e.SubjectID == f.secret.ID || e.SubjectID == f.secretT.ID {
			t.Errorf("the event %s %s reaches a reader the project is hidden from", e.Type, e.SubjectID)
		}
	}

	audit, _, err := f.l.ListAudit(f.mo, core.AuditFilter{Page: core.Page{Limit: 200}})
	if err != nil {
		t.Fatalf("ListAudit: %v", err)
	}
	for _, a := range audit {
		if a.SubjectID == f.secret.ID || a.SubjectID == f.secretT.ID {
			t.Errorf("the audit entry %s on %s reaches a reader the project is hidden from", a.Action, a.SubjectID)
		}
	}
}

func TestPagingNeverStepsIntoAHiddenProject(t *testing.T) {
	f := newAccessFixture(t)
	for i := range 5 {
		mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "hidden " + string(rune('a'+i)), ProjectRef: "secret"})
		mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "seen " + string(rune('a'+i)), ProjectRef: "infra"})
	}
	f.restrict(t, "secret", true)
	var seen []string
	cursor := ""
	for range 20 {
		page, err := f.l.ListTasks(f.mo, core.TaskFilter{Page: core.Page{Limit: 2, Cursor: cursor}})
		if err != nil {
			t.Fatalf("ListTasks: %v", err)
		}
		if page.Total != 6 {
			t.Errorf("page total %d, want the 6 open tasks", page.Total)
		}
		for _, task := range page.Tasks {
			seen = append(seen, task.Title)
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if len(seen) != 6 || slices.ContainsFunc(seen, func(s string) bool { return strings.Contains(s, "hidden") || s == "secret work" }) {
		t.Errorf("paging walked %v", seen)
	}
}

func TestGrantsRaiseAndLowerAndTheirRemovalRevokesAtOnce(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	f.grant(t, "secret", "vi", core.ProjectRoleMember)
	f.grant(t, "infra", "mo", core.ProjectRoleViewer)

	if _, err := f.l.CreateTask(f.vi, core.CreateTaskInput{Title: "raised", ProjectRef: "secret"}); err != nil {
		t.Errorf("a member grant does not raise a tenant viewer: %v", err)
	}
	p, err := f.l.GetProject(f.vi, "secret")
	if err != nil || !p.Restricted || p.YourRole != core.ProjectRoleMember {
		t.Errorf("the viewer reads secret as %+v (%v)", p, err)
	}
	if _, err := f.l.CreateTask(f.mo, core.CreateTaskInput{Title: "lowered", ProjectRef: "infra"}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a viewer grant does not lower a tenant member: %v", err)
	}

	if err := f.l.RemoveProjectGrant(f.admin, "secret", "vi"); err != nil {
		t.Fatalf("RemoveProjectGrant: %v", err)
	}
	if _, err := f.l.GetProject(f.vi, "secret"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("the project stays readable after the grant went: %v", err)
	}
	if _, err := f.l.CreateTask(f.vi, core.CreateTaskInput{Title: "late", ProjectRef: "secret"}); err == nil {
		t.Errorf("the project stays writable after the grant went: %v", err)
	}
	if _, err := f.l.GetTask(f.vi, core.TaskRef{ID: f.secretT.ID}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("a task stays readable after the grant went: %v", err)
	}
	if err := f.l.RemoveProjectGrant(f.admin, "secret", "vi"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("removing a missing grant: %v", err)
	}
}

func TestATenantAdminIsNotNarrowed(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	if got := projectKeys(t, f.l, f.admin); !slices.Equal(got, []string{"infra", "secret"}) {
		t.Errorf("the admin lists %v", got)
	}
	if _, err := f.l.CreateTask(f.admin, core.CreateTaskInput{Title: "x", ProjectRef: "secret"}); err != nil {
		t.Errorf("the admin was refused a restricted project: %v", err)
	}
}

func TestAManagerManagesAccessButNeverDeletesTheProject(t *testing.T) {
	f := newAccessFixture(t)
	f.grant(t, "infra", "mo", core.ProjectRoleManager)

	if _, err := f.l.PutProjectGrant(f.mo, "infra", core.ProjectGrantInput{Subject: "vi", Role: core.ProjectRoleMember}); err != nil {
		t.Fatalf("a manager granting: %v", err)
	}
	if _, err := f.l.SetProjectRestricted(f.mo, "infra", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatalf("a manager restricting: %v", err)
	}
	access, err := f.l.GetProjectAccess(f.mo, "infra")
	if err != nil || !access.Restricted || len(access.Grants) != 2 {
		t.Fatalf("the manager reads %+v (%v)", access, err)
	}
	if _, err := f.l.PutProjectGrant(f.mo, "secret", core.ProjectGrantInput{Subject: "vi", Role: core.ProjectRoleManager}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a manager of infra granted on secret: %v", err)
	}
	if _, err := f.l.PutProjectGrant(f.vi, "infra", core.ProjectGrantInput{Subject: "vi", Role: core.ProjectRoleManager}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a member granted themselves manager: %v", err)
	}
	if _, err := f.l.GetProjectAccess(f.vi, "infra"); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a member read the grants: %v", err)
	}
	if _, err := f.l.DeleteProject(f.mo, "infra", core.DeleteProjectInput{DeleteTasks: true}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a manager deleted the project: %v", err)
	}
}

func TestGrantInputsAreChecked(t *testing.T) {
	f := newAccessFixture(t)
	for _, tc := range []struct {
		name string
		in   core.ProjectGrantInput
		kind core.Kind
	}{
		{"unknown role", core.ProjectGrantInput{Subject: "mo", Role: "owner"}, core.KindInvalid},
		{"unknown person", core.ProjectGrantInput{Subject: "nobody", Role: core.ProjectRoleViewer}, core.KindNotFound},
		{"empty group", core.ProjectGrantInput{Subject: "group:", Role: core.ProjectRoleViewer}, core.KindInvalid},
	} {
		if _, err := f.l.PutProjectGrant(f.admin, "infra", tc.in); !core.IsKind(err, tc.kind) {
			t.Errorf("%s: %v, want %s", tc.name, err, tc.kind)
		}
	}
	if _, err := f.l.PutProjectGrant(f.admin, "nosuch", core.ProjectGrantInput{Subject: "mo", Role: core.ProjectRoleViewer}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("granting on an unknown project: %v", err)
	}
}

func TestGrantChangesAreAudited(t *testing.T) {
	f := newAccessFixture(t)
	f.grant(t, "infra", "mo", core.ProjectRoleViewer)
	f.restrict(t, "infra", true)
	if err := f.l.RemoveProjectGrant(f.admin, "infra", "mo"); err != nil {
		t.Fatal(err)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	var actions []string
	for _, e := range entries {
		if strings.HasPrefix(e.Action, "project.") && e.SubjectID == f.infra.ID {
			actions = append(actions, e.Action)
		}
	}
	for _, want := range []string{auditProjectGrant, auditProjectRestrict, auditProjectUngrant} {
		if !slices.Contains(actions, want) {
			t.Errorf("no %s entry among %v", want, actions)
		}
	}
}

func TestAGroupGrantReachesSCIMMembers(t *testing.T) {
	f := newSCIMFixture(t)
	seedTaskProject(t, f.l, f.scope, "ops")
	jo := f.create(t, core.SCIMUser{UserName: "jo@example.com", Active: true})
	if _, err := f.l.SetProjectRestricted(f.admin, "ops", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.PutProjectGrant(f.admin, "ops", core.ProjectGrantInput{Subject: "group:Ops-Team", Role: core.ProjectRoleViewer}); err != nil {
		t.Fatal(err)
	}
	joCtx := taskContext(actorByID(t, f.l, f.scope, jo.ID))
	if _, err := f.l.GetProject(joCtx, "ops"); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("jo sees ops before joining the group: %v", err)
	}
	if _, err := f.l.SCIMCreateGroup(f.provider, core.SCIMGroup{DisplayName: "ops-team", Members: []core.SCIMRef{{ID: jo.ID}}}); err != nil {
		t.Fatal(err)
	}
	if p, err := f.l.GetProject(joCtx, "ops"); err != nil || p.YourRole != core.ProjectRoleViewer {
		t.Fatalf("jo in ops-team reads ops as %+v (%v)", p, err)
	}
}

func TestAGroupGrantReachesPeopleTheSSOProviderPutInIt(t *testing.T) {
	f := newSSOFixture(t, func(in *core.CreateSSOProviderInput) { in.AutoCreate = true })
	admin := authContext(f.admin)
	seedTaskProject(t, f.l, f.scope, "ops")
	if _, err := f.l.SetProjectRestricted(admin, "ops", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.PutProjectGrant(admin, "ops", core.ProjectGrantInput{Subject: "group:eng", Role: core.ProjectRoleMember}); err != nil {
		t.Fatal(err)
	}
	member := seedUser(t, f.l, f.admin, "grace@example.com")
	ctx := taskContext(actorByID(t, f.l, f.scope, member.ID))

	claims := person("sub-g", "grace@example.com", true)
	claims["groups"] = []string{"ENG"}
	if _, err := f.signInSSO(t, claims); err != nil {
		t.Fatalf("sign-in: %v", err)
	}
	if p, err := f.l.GetProject(ctx, "ops"); err != nil || p.YourRole != core.ProjectRoleMember {
		t.Fatalf("after signing in through eng: %+v (%v)", p, err)
	}
	claims["groups"] = []string{"staff"}
	if _, err := f.signInSSO(t, claims); err != nil {
		t.Fatalf("second sign-in: %v", err)
	}
	if _, err := f.l.GetProject(ctx, "ops"); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("after leaving eng at the provider: %v", err)
	}
}

func actorByID(t *testing.T, l *Local, scope core.TenantScope, id string) *core.Actor {
	t.Helper()
	var actor *core.Actor
	if err := l.store.View(context.Background(), scope, func(tx store.Tx) error {
		var err error
		actor, err = tx.GetActor(context.Background(), id)
		if err != nil {
			return err
		}
		actor.Role, err = userRole(context.Background(), tx, id)
		return err
	}); err != nil {
		t.Fatalf("reading actor %s: %v", id, err)
	}
	return actor
}

func TestACalendarFeedLeavesOutAProjectHiddenFromItsOwner(t *testing.T) {
	f := newCalendarFixture(t)
	seen := f.task(t, "seen", dueOn(2026, 11, 5), f.actor.ID)
	seedTaskProject(t, f.l, f.scope, "secret")
	mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "hidden", ProjectRef: "secret",
		DueAt: dueOn(2026, 11, 6), AssigneeActorID: f.actor.ID})
	if _, err := f.l.SetProjectRestricted(f.admin, "secret", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatal(err)
	}
	issued, err := f.l.CreateCalendarFeed(f.member, core.CalendarFeedInput{})
	if err != nil {
		t.Fatalf("creating the feed: %v", err)
	}
	got, err := f.l.ReadCalendarFeed(f.feedCtx(), issued.Token)
	if err != nil {
		t.Fatalf("reading the feed: %v", err)
	}
	if refs := entryRefs(got); !slices.Equal(refs, []string{seen.Ref}) {
		t.Fatalf("the feed lists %v, want only %s", refs, seen.Ref)
	}
}

func TestExportsLeaveOutAHiddenProject(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	var snap strings.Builder
	if err := f.l.ExportTo(f.mo, core.ExportInput{}, &snap); err != nil {
		t.Fatalf("ExportTo: %v", err)
	}
	if strings.Contains(snap.String(), `"key":"secret"`) || strings.Contains(snap.String(), "secret work") ||
		!strings.Contains(snap.String(), "open work") {
		t.Errorf("the snapshot holds the hidden project or misses the open one:\n%s", snap.String())
	}
	if err := f.l.ExportTo(f.mo, core.ExportInput{ProjectRefs: []string{"secret"}}, &strings.Builder{}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("exporting the hidden project by name: %v", err)
	}
	if err := f.l.ExportTasks(f.mo, core.TaskExportInput{ProjectRef: "secret"}, &strings.Builder{}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("exporting the hidden project's tasks: %v", err)
	}
}

func TestTokensFollowTheirOwnersGrantsWithinTheirScopes(t *testing.T) {
	f := newCalendarFixture(t)
	admin, _ := core.ActorFrom(f.admin)
	mint := func(ctx context.Context, in core.CreateTokenInput) *core.Actor {
		t.Helper()
		issued, err := f.l.CreateToken(ctx, in)
		if err != nil {
			t.Fatalf("minting %s: %v", in.Name, err)
		}
		return &core.Actor{ID: issued.ActorID, TenantID: f.scope.TenantID, Kind: core.ActorAgent,
			Handle: in.Name, Scopes: in.Scopes, TokenID: issued.ID}
	}
	own := ownToken(t, f.l, f.scope, f.actor.ID, "bob-cli", core.RoleMember.Scopes())
	issuedForBob := mint(f.admin, core.CreateTokenInput{Name: "bob-agent", ActorID: f.actor.ID,
		Scopes: []core.Scope{core.ScopeTaskRead, core.ScopeProjectRead, core.ScopeTaskWrite}})
	boss, err := f.l.CreateUser(f.admin, core.CreateUserInput{Email: "boss@example.com", Role: core.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	adminsOwn := ownToken(t, f.l, f.scope, boss.ID, "boss-cli", core.RoleMember.Scopes())

	if _, err := f.l.SetProjectRestricted(f.admin, f.project.Key, core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.GetProject(taskContext(adminsOwn), f.project.Key); err != nil {
		t.Errorf("an admin's own narrow token lost a restricted project: %v", err)
	}
	for _, tok := range []*core.Actor{own, issuedForBob} {
		if _, err := f.l.GetProject(taskContext(tok), f.project.Key); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("%s sees a restricted project bob holds no grant on: %v", tok.Handle, err)
		}
	}

	if _, err := f.l.PutProjectGrant(f.admin, f.project.Key, core.ProjectGrantInput{Subject: "bob", Role: core.ProjectRoleManager}); err != nil {
		t.Fatal(err)
	}
	create := func(tok *core.Actor) error {
		_, err := f.l.CreateTask(taskContext(tok), core.CreateTaskInput{Title: "x", ProjectRef: f.project.Key})
		return err
	}
	if err := create(own); err != nil {
		t.Errorf("bob's own token under a manager grant: %v", err)
	}
	task := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "y", ProjectRef: f.project.Key})
	if err := f.l.DeleteTask(taskContext(own), core.TaskRef{ID: task.ID}, core.DeleteTaskInput{}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("bob's member-scoped token was raised past its scopes: %v", err)
	}
	if err := create(issuedForBob); err != nil {
		t.Errorf("a token issued for bob within its scopes: %v", err)
	}

	scoped, err := f.l.ActorWithProjects(context.Background(), own)
	if err != nil || scoped.HidesProject(f.project.ID) || scoped.Projects == nil {
		t.Errorf("ActorWithProjects = %+v (%v)", scoped, err)
	}
	if _, err := f.l.ActorWithProjects(context.Background(), nil); !core.IsKind(err, core.KindUnauthenticated) {
		t.Errorf("ActorWithProjects(nil): %v", err)
	}
	if err := f.l.RemoveProjectGrant(f.admin, f.project.Key, "bob"); err != nil {
		t.Fatal(err)
	}
	if fresh := f.l.refreshProjects(context.Background(), own); !fresh.HidesProject(f.project.ID) {
		t.Error("a refreshed subscriber still sees the project after its grant went")
	}
	if fresh := f.l.refreshProjects(context.Background(), admin); fresh.HidesProject(f.project.ID) {
		t.Error("a refreshed admin lost the project")
	}
}

// ownToken stores a token a person minted for themselves, as tix login does.
func ownToken(t *testing.T, l *Local, scope core.TenantScope, actorID, name string, scopes []core.Scope) *core.Actor {
	t.Helper()
	minted, err := auth.MintAPIToken(l.clock, scope.TenantID, core.CreateTokenInput{Name: name, ActorID: actorID, Scopes: scopes})
	if err != nil {
		t.Fatal(err)
	}
	row := minted.Issued.APIToken
	row.IssuedBy = actorID
	if err := l.store.Update(context.Background(), scope, func(tx store.Tx) error {
		return tx.CreateToken(context.Background(), &row, minted.Hash)
	}); err != nil {
		t.Fatalf("storing %s: %v", name, err)
	}
	return &core.Actor{ID: actorID, TenantID: scope.TenantID, Kind: core.ActorAgent, Handle: name,
		Scopes: scopes, TokenID: row.ID}
}

func TestAccessListsActorsThenGroupsAndRepeatsWriteNothing(t *testing.T) {
	f := newAccessFixture(t)
	f.grant(t, "infra", "group:Ops", core.ProjectRoleViewer)
	f.grant(t, "infra", "vi", core.ProjectRoleViewer)
	f.grant(t, "infra", "mo", core.ProjectRoleViewer)
	f.grant(t, "infra", "mo", core.ProjectRoleMember)
	f.grant(t, "infra", "mo", core.ProjectRoleMember)
	f.restrict(t, "infra", true)
	f.restrict(t, "infra", true)
	access, err := f.l.GetProjectAccess(f.admin, "infra")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range access.Grants {
		got = append(got, g.Subject+"="+string(g.Role))
	}
	if want := []string{"mo=member", "vi=viewer", "group:Ops=viewer"}; !slices.Equal(got, want) {
		t.Errorf("grants = %v, want %v", got, want)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Actions: []string{auditProjectGrant, auditProjectRestrict},
		Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Errorf("%d audit entries, want one per change and none for a repeat", len(entries))
	}
	if _, err := f.l.PutProjectGrant(f.admin, "infra", core.ProjectGrantInput{Subject: core.SystemActor(f.scope.TenantID).Handle,
		Role: core.ProjectRoleViewer}); !core.IsKind(err, core.KindInvalid) && !core.IsKind(err, core.KindNotFound) {
		t.Errorf("granting the system actor: %v", err)
	}
}

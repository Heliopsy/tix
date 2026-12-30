// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func levelOf(t *testing.T, f *levelFixture, ctx context.Context, task *core.Task) core.AccessLevel {
	t.Helper()
	got, err := f.l.GetTask(ctx, core.TaskRef{ID: task.ID})
	if err != nil {
		t.Fatalf("reading %s: %v", task.Ref, err)
	}
	return got.Level
}

func TestSetTaskLevelIsRefusedWhileLevelsAreOff(t *testing.T) {
	f := newLevelFixture(t)
	_, err := f.l.SetTaskLevel(f.admin, core.TaskRef{ID: f.infraT.ID}, core.TaskLevelInput{Level: core.LevelInternal})
	if !core.IsKind(err, core.KindInvalid) {
		t.Fatalf("setting a level with the flag off: %v, want invalid", err)
	}
	if got := levelOf(t, f, f.admin, f.hidden); got != "" {
		t.Errorf("a task carries level %q while the flag is off", got)
	}
}

func TestSetTaskLevelIsHeldToTheCallersCeiling(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	if got := levelOf(t, f, f.admin, f.infraT); got != core.LevelPublic {
		t.Fatalf("an existing task reads as %q, want public", got)
	}
	if _, err := f.l.SetTaskLevel(f.mo, core.TaskRef{ID: f.infraT.ID}, core.TaskLevelInput{Level: core.LevelInternal}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a plain member changed a level: %v", err)
	}
	f.grant(t, "infra", "mo", core.ProjectRoleManager)
	if _, err := f.l.SetTaskLevel(f.mo, core.TaskRef{ID: f.infraT.ID}, core.TaskLevelInput{Level: core.LevelConfidential}); err != nil {
		t.Fatalf("a manager set a level at their ceiling: %v", err)
	}
	if _, err := f.l.SetTaskLevel(f.mo, core.TaskRef{ID: f.infraT.ID}, core.TaskLevelInput{Level: core.LevelRestricted}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a manager raised a task above their own ceiling: %v", err)
	}
	if got := levelOf(t, f, f.admin, f.infraT); got != core.LevelConfidential {
		t.Errorf("level after the refused raise = %q, want confidential", got)
	}
	entries, _, err := f.l.ListAudit(f.admin, core.AuditFilter{Actions: []string{auditTaskLevel}})
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].TaskID != f.infraT.ID {
		t.Errorf("the level change is audited as %+v", entries)
	}
}

func TestAnAgentLowersALevelButNeverRaisesOne(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	bot := core.Actor{Kind: core.ActorAgent, Handle: "bot", Role: core.RoleAdmin, Scopes: []core.Scope{core.ScopeAll}}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		if err := tx.CreateActor(ctx, &bot); err != nil {
			return err
		}
		return tx.AddMember(ctx, &core.Membership{ActorID: bot.ID, Role: core.RoleAdmin})
	})
	bot.TenantID = f.scope.TenantID
	ctx := taskContext(&bot)
	if _, err := f.l.SetTaskLevel(ctx, core.TaskRef{ID: f.infraT.ID}, core.TaskLevelInput{Level: core.LevelInternal}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("an agent raised a level: %v", err)
	}
	if _, err := f.l.SetTaskLevel(ctx, core.TaskRef{ID: f.hidden.ID}, core.TaskLevelInput{Level: core.LevelInternal}); err != nil {
		t.Errorf("an agent could not lower a level: %v", err)
	}
}

func TestANewTaskTakesTheLevelItAsksForWithinTheCeiling(t *testing.T) {
	f := newLevelFixture(t)
	in := core.CreateTaskInput{Title: "audit prep", ProjectRef: "infra", Level: core.LevelConfidential}
	if _, err := f.l.CreateTask(f.mo, in); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("a level on create with the flag off: %v, want invalid", err)
	}
	f.levels(t, true)
	got, err := f.l.CreateTask(f.mo, in)
	if err != nil || got.Level != core.LevelConfidential {
		t.Fatalf("creating at the member's ceiling: %v, %+v", err, got)
	}
	in.Level = core.LevelRestricted
	if _, err := f.l.CreateTask(f.mo, in); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a member created a task above their ceiling: %v", err)
	}
}

func TestTheLevelFilterSelectsByLevelAndIsIgnoredWhileOff(t *testing.T) {
	f := newLevelFixture(t)
	only := core.TaskFilter{Levels: []core.AccessLevel{core.LevelRestricted}}
	if titles, _ := visibleTitles(t, f.l, f.admin, only); len(titles) < 2 {
		t.Errorf("with the flag off a level filter narrowed the list to %v", titles)
	}
	f.levels(t, true)
	if titles, _ := visibleTitles(t, f.l, f.admin, only); !slices.Equal(titles, []string{f.hidden.Title}) {
		t.Errorf("level:restricted lists %v", titles)
	}
	not := core.TaskFilter{Exclude: core.TaskExclude{Levels: []core.AccessLevel{core.LevelRestricted}}}
	if titles, _ := visibleTitles(t, f.l, f.admin, not); slices.Contains(titles, f.hidden.Title) {
		t.Errorf("-level:restricted still lists the restricted task: %v", titles)
	}
}

func TestReGrantingKeepsTheGrantCeiling(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	low := core.LevelPublic
	if _, err := f.l.PutProjectGrant(f.admin, "infra", core.ProjectGrantInput{Subject: "mo", Role: core.ProjectRoleMember, Ceiling: &low}); err != nil {
		t.Fatal(err)
	}
	got, err := f.l.PutProjectGrant(f.admin, "infra", core.ProjectGrantInput{Subject: "mo", Role: core.ProjectRoleMaintainer})
	if err != nil || got.Ceiling != core.LevelPublic {
		t.Fatalf("re-granting without a ceiling: %v, ceiling %q, want public", err, got.Ceiling)
	}
	f.setLevel(t, f.infraT, core.LevelInternal)
	if titles, _ := visibleTitles(t, f.l, f.mo, core.TaskFilter{ProjectKeys: []string{"infra"}}); len(titles) != 0 {
		t.Errorf("a public grant ceiling let the member read %v", titles)
	}
	clear := core.AccessLevel("")
	got, err = f.l.PutProjectGrant(f.admin, "infra", core.ProjectGrantInput{Subject: "mo", Role: core.ProjectRoleMaintainer, Ceiling: &clear})
	if err != nil || got.Ceiling != "" {
		t.Fatalf("clearing the ceiling: %v, %q", err, got.Ceiling)
	}
}

func TestChangingARoleKeepsTheMemberCeiling(t *testing.T) {
	f := newLevelFixture(t)
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		if err := tx.SetMemberCeiling(ctx, f.moA.ID, core.LevelPublic); err != nil {
			return err
		}
		if err := setUserRole(ctx, tx, f.moA.ID, core.RoleViewer); err != nil {
			return err
		}
		got, err := tx.MemberCeiling(ctx, f.moA.ID)
		if err == nil && got != core.LevelPublic {
			t.Errorf("after a role change the member ceiling is %q, want public", got)
		}
		return err
	})
}

func TestAMemberCeilingNarrowsTheMember(t *testing.T) {
	f := newLevelFixture(t)
	if _, err := f.l.SetMemberCeiling(f.admin, "mo", core.MemberCeilingInput{Ceiling: core.LevelPublic}); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("a member ceiling with the flag off: %v, want invalid", err)
	}
	f.levels(t, true)
	f.setLevel(t, f.infraT, core.LevelInternal)
	m, err := f.l.SetMemberCeiling(f.admin, "mo", core.MemberCeilingInput{Ceiling: core.LevelPublic})
	if err != nil || m.Ceiling != core.LevelPublic {
		t.Fatalf("setting a member ceiling: %v, %+v", err, m)
	}
	if titles, _ := visibleTitles(t, f.l, f.mo, core.TaskFilter{ProjectKeys: []string{"infra"}}); len(titles) != 0 {
		t.Errorf("a public member ceiling let mo read %v", titles)
	}
	members, err := f.l.ListMembers(f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.IndexFunc(members, func(m core.Membership) bool { return m.ActorID == f.moA.ID }); i < 0 || members[i].Ceiling != core.LevelPublic {
		t.Errorf("the member listing does not carry the ceiling: %+v", members)
	}
	f.levels(t, false)
	members, _ = f.l.ListMembers(f.admin)
	for _, m := range members {
		if m.Ceiling != "" {
			t.Errorf("member %s shows ceiling %q while levels are off", m.ActorID, m.Ceiling)
		}
	}
}

func TestRoleCeilingsAreSetOnTheTenant(t *testing.T) {
	f := newLevelFixture(t)
	set := map[core.Role]core.AccessLevel{core.RoleViewer: core.LevelPublic}
	if _, err := f.l.UpdateTenant(f.admin, "", core.UpdateTenantInput{RoleCeilings: set}); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("role ceilings with the flag off: %v, want invalid", err)
	}
	f.levels(t, true)
	got, err := f.l.UpdateTenant(f.admin, "", core.UpdateTenantInput{RoleCeilings: set})
	if err != nil {
		t.Fatal(err)
	}
	if got.RoleCeilings[core.RoleViewer] != core.LevelPublic || got.RoleCeilings[core.RoleMember] != core.LevelConfidential {
		t.Errorf("role ceilings answered %v", got.RoleCeilings)
	}
	f.setLevel(t, f.infraT, core.LevelInternal)
	if titles, _ := visibleTitles(t, f.l, f.vi, core.TaskFilter{ProjectKeys: []string{"infra"}}); len(titles) != 0 {
		t.Errorf("a public viewer ceiling let vi read %v", titles)
	}
	who, err := f.l.WhoAmI(f.vi)
	if err != nil || who.Ceilings == nil || who.Ceilings.Default != core.LevelPublic {
		t.Errorf("whoami ceilings for the viewer: %v, %+v", err, who)
	}
}

func TestTokenCeilingsTravelOnlyWhileLevelsAreOn(t *testing.T) {
	f := newLevelFixture(t)
	in := core.CreateTokenInput{Name: "ci", Scopes: []core.Scope{core.ScopeTaskRead}, Ceiling: core.LevelPublic}
	if _, err := f.l.CreateToken(f.admin, in); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("a token ceiling with the flag off: %v, want invalid", err)
	}
	f.levels(t, true)
	issued, err := f.l.CreateToken(f.admin, in)
	if err != nil || issued.Ceiling != core.LevelPublic {
		t.Fatalf("minting a capped token: %v, %+v", err, issued)
	}
	f.levels(t, false)
	tokens, err := f.l.ListTokens(f.admin, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range tokens {
		if tk.Ceiling != "" {
			t.Errorf("token %s shows ceiling %q while levels are off", tk.Name, tk.Ceiling)
		}
	}
}

func TestAnOwnerlessWebhookIsCappedAtPublicWhileLevelsAreOn(t *testing.T) {
	f := newLevelFixture(t)
	endpoint := core.WebhookEndpoint{URL: "https://hooks.example.com/old", Secret: "s3cret-s3cret-s3cret",
		EventTypes: []string{"*"}, Active: true}
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.PutWebhook(ctx, &endpoint) })
	f.setLevel(t, f.infraT, core.LevelInternal)
	touch := func(title string) {
		t.Helper()
		if _, err := f.l.UpdateTask(f.admin, core.TaskRef{ID: f.infraT.ID}, core.UpdateTaskInput{Title: new(title)}); err != nil {
			t.Fatal(err)
		}
	}
	before := deliveriesTo(t, f, endpoint.ID)
	touch("open work, flag off")
	if n := deliveriesTo(t, f, endpoint.ID); n != before+1 {
		t.Fatalf("with the flag off an ownerless endpoint missed an event (%d -> %d)", before, n)
	}
	f.levels(t, true)
	before = deliveriesTo(t, f, endpoint.ID)
	touch("open work, flag on")
	if n := deliveriesTo(t, f, endpoint.ID); n != before {
		t.Errorf("an ownerless endpoint was sent an internal task's event (%d -> %d)", before, n)
	}
	hooks, err := f.l.ListWebhooks(f.admin)
	if err != nil || len(hooks) != 1 || hooks[0].Ceiling != core.LevelPublic {
		t.Fatalf("the listing does not mark the ownerless endpoint: %v, %+v", err, hooks)
	}
	put, err := f.l.PutWebhook(f.admin, core.WebhookInput{ID: endpoint.ID, URL: endpoint.URL, Active: true, Owner: "mo"})
	if err != nil || put.CreatedBy != f.moA.ID || put.Ceiling != "" {
		t.Fatalf("assigning an owner: %v, %+v", err, put)
	}
	before = deliveriesTo(t, f, endpoint.ID)
	touch("open work, owned")
	if n := deliveriesTo(t, f, endpoint.ID); n != before+1 {
		t.Errorf("an endpoint owned by a member missed an internal task's event (%d -> %d)", before, n)
	}
	if _, err := f.l.PutWebhook(f.admin, core.WebhookInput{ID: endpoint.ID, URL: endpoint.URL, Active: true, Owner: "nobody"}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("an unknown owner: %v, want not found", err)
	}
}

func TestUpdatingAWebhookKeepsItsOwner(t *testing.T) {
	f := newLevelFixture(t)
	put, err := f.l.PutWebhook(f.mo, core.WebhookInput{URL: "https://hooks.example.com/mine", Active: true})
	if err == nil {
		t.Fatalf("a member registered a webhook: %+v", put)
	}
	admin, _ := core.ActorFrom(f.admin)
	put, err = f.l.PutWebhook(f.admin, core.WebhookInput{URL: "https://hooks.example.com/mine", Active: true, Owner: "mo"})
	if err != nil {
		t.Fatal(err)
	}
	again, err := f.l.PutWebhook(f.admin, core.WebhookInput{ID: put.ID, URL: put.URL, Active: false})
	if err != nil || again.CreatedBy != f.moA.ID || again.CreatedBy == admin.ID {
		t.Errorf("an update moved the owner: %v, %q", err, again.CreatedBy)
	}
}

func TestProjectDefaultLevelIsSetByAManager(t *testing.T) {
	f := newLevelFixture(t)
	level := core.LevelPublic
	if _, err := f.l.UpdateProject(f.admin, "infra", core.UpdateProjectInput{DefaultLevel: &level}); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("a default level with the flag off: %v, want invalid", err)
	}
	f.levels(t, true)
	p, err := f.l.GetProject(f.admin, "infra")
	if err != nil || p.DefaultLevel != core.LevelInternal {
		t.Fatalf("a project's default level reads %v, %q, want internal", err, p.DefaultLevel)
	}
	f.grant(t, "infra", "mo", core.ProjectRoleManager)
	if p, err = f.l.UpdateProject(f.mo, "infra", core.UpdateProjectInput{DefaultLevel: &level}); err != nil || p.DefaultLevel != level {
		t.Fatalf("a manager set the default level: %v, %+v", err, p)
	}
	task := mustCreateTask(t, f.l, f.mo, core.CreateTaskInput{Title: "new public work", ProjectRef: "infra"})
	if task.Level != core.LevelPublic {
		t.Errorf("a new task got %q, want the project's public default", task.Level)
	}
	high := core.LevelRestricted
	if _, err := f.l.UpdateProject(f.mo, "infra", core.UpdateProjectInput{DefaultLevel: &high}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a manager set a default above their ceiling: %v", err)
	}
	f.levels(t, false)
	if p, _ = f.l.GetProject(f.admin, "infra"); p.DefaultLevel != "" {
		t.Errorf("the default level shows as %q while levels are off", p.DefaultLevel)
	}
}

func TestSSOAndSCIMMappingsGiveTheHighestMappedCeiling(t *testing.T) {
	p := core.SSOProvider{CeilingMapping: map[string]core.AccessLevel{
		"Eng": core.LevelInternal, "sec": core.LevelRestricted, "guests": core.LevelPublic}}
	for _, tc := range []struct {
		groups []string
		want   core.AccessLevel
	}{
		{[]string{"eng"}, core.LevelInternal},
		{[]string{"guests", "SEC"}, core.LevelRestricted},
		{[]string{"other"}, ""},
	} {
		if got := mappedSSOCeiling(p, tc.groups); got != tc.want {
			t.Errorf("groups %v map to %q, want %q", tc.groups, got, tc.want)
		}
	}
}

func TestASCIMGroupMappingWritesTheMemberCeiling(t *testing.T) {
	f := newLevelFixture(t)
	if _, err := f.l.MapSCIMGroup(f.admin, core.SCIMGroupRoleInput{Group: "Eng", Role: core.RoleMember, Ceiling: core.LevelInternal}); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("a ceiling mapping with the flag off: %v, want invalid", err)
	}
	f.levels(t, true)
	got, err := f.l.MapSCIMGroup(f.admin, core.SCIMGroupRoleInput{Group: "Eng", Role: core.RoleMember, Ceiling: core.LevelInternal})
	if err != nil || got.Ceiling != core.LevelInternal {
		t.Fatalf("mapping a group with a ceiling: %v, %+v", err, got)
	}
	settings, err := f.l.GetSCIM(f.admin)
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.GroupRoles) != 1 || settings.GroupRoles[0].Ceiling != core.LevelInternal {
		t.Errorf("the settings carry %+v", settings.GroupRoles)
	}
}

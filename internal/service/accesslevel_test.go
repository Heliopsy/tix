// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// levelFixture is the access fixture with a second task in the open project
// "infra" that the test raises above the member's ceiling.
type levelFixture struct {
	*accessFixture
	hidden *core.Task
}

func newLevelFixture(t *testing.T) *levelFixture {
	t.Helper()
	f := &levelFixture{accessFixture: newAccessFixture(t)}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		for _, a := range []*core.Actor{f.moA, f.viA} {
			if err := tx.AddMember(ctx, &core.Membership{ActorID: a.ID, Role: a.Role}); err != nil {
				return err
			}
		}
		return nil
	})
	f.hidden = mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "board minutes", ProjectRef: "infra"})
	f.setLevel(t, f.hidden, core.LevelRestricted)
	return f
}

func (f *levelFixture) levels(t *testing.T, on bool) {
	t.Helper()
	if _, err := f.l.SetTenantFeature(f.admin, "", core.FeatureTaskAccessLevels, core.SetTenantFeatureInput{Enabled: on}); err != nil {
		t.Fatalf("turning levels %v: %v", on, err)
	}
}

func (f *levelFixture) setLevel(t *testing.T, task *core.Task, level core.AccessLevel) {
	t.Helper()
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.SetTaskLevel(ctx, task.ID, level) })
}

func (f *levelFixture) store(t *testing.T, fn func(context.Context, store.Tx) error) {
	t.Helper()
	ctx := context.Background()
	if err := f.l.store.Update(ctx, f.scope, func(tx store.Tx) error { return fn(ctx, tx) }); err != nil {
		t.Fatal(err)
	}
	f.l.access.forget()
}

func (f *levelFixture) sees(t *testing.T, ctx context.Context) bool {
	t.Helper()
	titles, _ := visibleTitles(t, f.l, ctx, core.TaskFilter{})
	return slices.Contains(titles, f.hidden.Title)
}

func TestLevelsAreIgnoredWhileTheFlagIsOffAndKeptAcrossIt(t *testing.T) {
	f := newLevelFixture(t)
	if !f.sees(t, f.vi) || !f.sees(t, f.mo) {
		t.Fatal("with the flag off a stored level hid a task")
	}
	f.levels(t, true)
	if f.sees(t, f.mo) || f.sees(t, f.vi) {
		t.Fatal("with the flag on a restricted task reached a member or a viewer")
	}
	if !f.sees(t, f.admin) {
		t.Fatal("a tenant admin lost a restricted task")
	}
	f.levels(t, false)
	if !f.sees(t, f.mo) {
		t.Fatal("turning the flag off again left the task hidden")
	}
	f.levels(t, true)
	if f.sees(t, f.mo) {
		t.Fatal("turning the flag on again lost the stored level")
	}
}

func TestATaskAboveTheCeilingIsMissingEverywhere(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	comment, err := f.l.AddComment(f.admin, core.TaskRef{ID: f.hidden.ID}, "@mo please read the minutes")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.l.AddDependency(f.admin, core.TaskRef{ID: f.infraT.ID}, core.TaskRef{ID: f.hidden.ID}); err != nil {
		t.Fatal(err)
	}
	child := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "minutes appendix", ProjectRef: "infra",
		ParentRef: f.hidden.Ref})
	f.setLevel(t, child, core.LevelRestricted)
	gone := []string{f.hidden.ID, child.ID, comment.ID}
	shows := func(s string) bool {
		for _, id := range gone {
			if strings.Contains(s, id) {
				return true
			}
		}
		return strings.Contains(s, f.hidden.Title) || strings.Contains(s, "minutes")
	}

	t.Run("listings, search, counts and tallies", func(t *testing.T) {
		titles, total := visibleTitles(t, f.l, f.mo, core.TaskFilter{})
		if slices.Contains(titles, f.hidden.Title) || total != 2 {
			t.Errorf("ListTasks shows %v, total %d", titles, total)
		}
		if titles, total := visibleTitles(t, f.l, f.mo, core.TaskFilter{Query: "minutes"}); len(titles) != 0 || total != 0 {
			t.Errorf("a search finds %v, total %d", titles, total)
		}
		page, err := f.l.ListTasks(f.mo, core.TaskFilter{Tally: true})
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, s := range page.Tally.States {
			n += s.Count
		}
		if n != 2 {
			t.Errorf("the tally counts %d tasks, want 2", n)
		}
		if titles, _ := visibleTitles(t, f.l, f.mo, core.TaskFilter{ParentIsNull: true}); slices.Contains(titles, child.Title) {
			t.Error("a hidden task's hidden child is listed as a root")
		}
		if _, err := f.l.ListTasks(f.mo, core.TaskFilter{ParentID: f.hidden.Ref}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("listing the children of a hidden task: %v", err)
		}
	})

	t.Run("direct fetch answers like an unknown task", func(t *testing.T) {
		_, hiddenErr := f.l.GetTask(f.mo, core.MustParseTaskRef(f.hidden.Ref))
		_, unknownErr := f.l.GetTask(f.mo, core.MustParseTaskRef("infra-99"))
		if !core.IsKind(hiddenErr, core.KindNotFound) ||
			strings.ReplaceAll(hiddenErr.Error(), f.hidden.Ref, "infra-99") != unknownErr.Error() {
			t.Errorf("a hidden task answers %v, an unknown one %v", hiddenErr, unknownErr)
		}
		if _, err := f.l.GetTask(f.mo, core.TaskRef{ID: f.hidden.ID}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("GetTask by ID: %v", err)
		}
		if _, err := f.l.ListComments(f.mo, core.TaskRef{ID: f.hidden.ID}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("ListComments: %v", err)
		}
		if _, err := f.l.UpdateTask(f.mo, core.TaskRef{ID: f.hidden.ID}, core.UpdateTaskInput{Title: new("x")}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("UpdateTask: %v", err)
		}
	})

	t.Run("links", func(t *testing.T) {
		task, err := f.l.GetTask(f.mo, core.TaskRef{ID: f.infraT.ID})
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(task.DependsOn, f.hidden.ID) || slices.Contains(task.WaitingOn, f.hidden.Ref) {
			t.Errorf("the open task names its hidden dependency: %v %v", task.DependsOn, task.WaitingOn)
		}
		deps, err := f.l.ListDependencies(f.mo, core.TaskRef{ID: f.infraT.ID})
		if err != nil || len(deps) != 0 {
			t.Errorf("ListDependencies = %v (%v)", deps, err)
		}
	})

	t.Run("statistics and claim-next", func(t *testing.T) {
		stats, err := f.l.Stats(f.mo, core.StatsInput{})
		if err != nil || stats.Created != 2 {
			t.Errorf("Stats counts %d created, want the two visible tasks (%v)", stats.Created, err)
		}
		claimed := map[string]bool{}
		for range 3 {
			c, err := f.l.ClaimNext(f.mo, core.ClaimNextInput{ProjectRefs: []string{"infra"}})
			if err != nil {
				break
			}
			claimed[c.Task.ID] = true
		}
		if claimed[f.hidden.ID] || claimed[child.ID] {
			t.Error("claim-next handed out a hidden task")
		}
	})

	t.Run("inbox, events and audit", func(t *testing.T) {
		items, _, err := f.l.ListInbox(f.mo, core.InboxFilter{})
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			if it.TaskID == f.hidden.ID {
				t.Errorf("the mention of a hidden task reached the inbox: %+v", it)
			}
		}
		f.store(t, func(ctx context.Context, tx store.Tx) error {
			stored, err := tx.ListInbox(ctx, f.moA.ID, core.InboxFilter{Page: core.Page{Limit: 50}})
			for _, it := range stored {
				if it.TaskID == f.hidden.ID {
					t.Errorf("an inbox item about a hidden task was written for the member: %+v", it)
				}
			}
			return err
		})
		events, err := f.l.PollEvents(f.mo, core.EventPollInput{SinceSeq: 1, Limit: 200})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range events.Events {
			if slices.Contains(gone, e.SubjectID) || e.Payload["ref"] == f.hidden.Ref {
				t.Errorf("the event %s %s reaches a reader below its level", e.Type, e.SubjectID)
			}
		}
		audit, _, err := f.l.ListAudit(f.mo, core.AuditFilter{Page: core.Page{Limit: 200}, Display: true})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range audit {
			if a.TaskID == f.hidden.ID || a.TaskID == child.ID || slices.Contains(gone, a.SubjectID) {
				t.Errorf("the audit entry %s on %s reaches a reader below its level", a.Action, a.SubjectID)
			}
		}
		if _, _, err := f.l.ListAudit(f.mo, core.AuditFilter{TaskIDs: []string{f.hidden.Ref}}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("naming the hidden task in an audit filter: %v", err)
		}
	})

	t.Run("exports", func(t *testing.T) {
		var snap, csv strings.Builder
		if err := f.l.ExportTo(f.mo, core.ExportInput{IncludeComments: true}, &snap); err != nil {
			t.Fatal(err)
		}
		if shows(snap.String()) || !strings.Contains(snap.String(), "open work") {
			t.Errorf("the snapshot carries a hidden task or misses the open one:\n%s", snap.String())
		}
		if err := f.l.ExportTasks(f.mo, core.TaskExportInput{ProjectRef: "infra"}, &csv); err != nil {
			t.Fatal(err)
		}
		if shows(csv.String()) {
			t.Errorf("the task export carries a hidden task:\n%s", csv.String())
		}
	})

	t.Run("trash", func(t *testing.T) {
		if err := f.l.DeleteTask(f.admin, core.TaskRef{ID: child.ID}, core.DeleteTaskInput{}); err != nil {
			t.Fatal(err)
		}
		mine, err := f.l.TrashStatus(f.mo)
		if err != nil {
			t.Fatal(err)
		}
		all, err := f.l.TrashStatus(f.admin)
		if err != nil {
			t.Fatal(err)
		}
		if mine.Held != all.Held-1 {
			t.Errorf("the trash counts %d for the member and %d for the admin", mine.Held, all.Held)
		}
	})
}

func TestTheCeilingFollowsRolesMembersGrantsAndTokens(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	confidential := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "salary review", ProjectRef: "infra"})
	f.setLevel(t, confidential, core.LevelConfidential)
	mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "plain work", ProjectRef: "infra"})
	seeTitles := func(ctx context.Context) []string {
		titles, _ := visibleTitles(t, f.l, ctx, core.TaskFilter{ProjectKeys: []string{"infra"}})
		slices.Sort(titles)
		return titles
	}
	want := func(what string, ctx context.Context, titles ...string) {
		t.Helper()
		slices.Sort(titles)
		if got := seeTitles(ctx); !slices.Equal(got, titles) {
			t.Errorf("%s sees %v, want %v", what, got, titles)
		}
	}

	want("a viewer by default", f.vi, "open work", "plain work")
	want("a member by default", f.mo, "open work", "plain work", "salary review")

	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetRoleCeiling(ctx, core.RoleMember, core.LevelPublic, "test")
	})
	want("a member under a public role ceiling", f.mo, "open work")

	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetMemberCeiling(ctx, f.moA.ID, core.LevelRestricted)
	})
	want("a member with their own restricted ceiling", f.mo, "open work", "plain work", "salary review", "board minutes")

	f.grant(t, "infra", "mo", core.ProjectRoleMember)
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: f.infra.ID, ActorID: f.moA.ID, Subject: "mo",
			Role: core.ProjectRoleMember, Ceiling: core.LevelInternal})
	})
	want("a member whose grant caps the project at internal", f.mo, "open work", "plain work")
	if titles, _ := visibleTitles(t, f.l, f.mo, core.TaskFilter{ProjectKeys: []string{"secret"}}); len(titles) != 1 {
		t.Errorf("a grant's ceiling reached another project: %v", titles)
	}

	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.SetMemberCeiling(ctx, f.moA.ID, "") })
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetRoleCeiling(ctx, core.RoleMember, "", "test")
	})
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: f.infra.ID, ActorID: f.moA.ID, Subject: "mo",
			Role: core.ProjectRoleMember, Ceiling: core.LevelRestricted})
	})
	want("a member raised by a grant", f.mo, "open work", "plain work", "salary review", "board minutes")

	tok := ownToken(t, f.l, f.scope, f.moA.ID, "mo-cli", core.RoleMember.Scopes())
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetTokenCeiling(ctx, tok.TokenID, core.LevelInternal)
	})
	want("a token capped at internal", taskContext(tok), "open work", "plain work")
}

func TestAnAgentNeverReadsAboveItsOwner(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	agent := &core.Actor{Kind: core.ActorAgent, Handle: "bot"}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		if err := tx.CreateActor(ctx, agent); err != nil {
			return err
		}
		if err := tx.AddMember(ctx, &core.Membership{ActorID: agent.ID, Role: core.RoleMember}); err != nil {
			return err
		}
		if err := tx.SetActorOwner(ctx, agent.ID, f.viA.ID); err != nil {
			return err
		}
		return tx.SetMemberCeiling(ctx, agent.ID, core.LevelRestricted)
	})
	tok := ownToken(t, f.l, f.scope, agent.ID, "bot-token", core.RoleMember.Scopes())
	tok.Kind = core.ActorAgent
	titles, _ := visibleTitles(t, f.l, taskContext(tok), core.TaskFilter{})
	if slices.Contains(titles, f.hidden.Title) {
		t.Errorf("an agent read a restricted task its viewer owner cannot: %v", titles)
	}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetMemberCeiling(ctx, f.viA.ID, core.LevelRestricted)
	})
	titles, _ = visibleTitles(t, f.l, taskContext(tok), core.TaskFilter{})
	if !slices.Contains(titles, f.hidden.Title) {
		t.Errorf("an agent and its owner both reaching restricted still miss the task: %v", titles)
	}
}

func TestANewTaskTakesTheProjectDefaultUnderTheCreatorsCeiling(t *testing.T) {
	f := newLevelFixture(t)
	off := mustCreateTask(t, f.l, f.mo, core.CreateTaskInput{Title: "before", ProjectRef: "infra"})
	f.levels(t, true)
	on := mustCreateTask(t, f.l, f.mo, core.CreateTaskInput{Title: "after", ProjectRef: "infra"})
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.SetProjectDefaultLevel(ctx, f.infra.ID, core.LevelRestricted)
	})
	capped := mustCreateTask(t, f.l, f.mo, core.CreateTaskInput{Title: "capped", ProjectRef: "infra"})
	want := map[string]core.AccessLevel{off.ID: core.LevelPublic, on.ID: core.LevelInternal, capped.ID: core.LevelConfidential}
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		for id, level := range want {
			got, err := tx.GetTask(ctx, core.TaskRef{ID: id})
			if err != nil {
				return err
			}
			if got.Level != level {
				t.Errorf("%s was created at %s, want %s", got.Title, got.Level, level)
			}
		}
		return nil
	})
	if _, err := f.l.GetTask(f.mo, core.TaskRef{ID: capped.ID}); err != nil {
		t.Errorf("the creator cannot read back the task they made: %v", err)
	}
}

func TestRaisingALevelReachesBackIntoItsHistory(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	task := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "was public", ProjectRef: "infra"})
	f.setLevel(t, task, core.LevelPublic)
	if _, err := f.l.AddComment(f.admin, core.TaskRef{ID: task.ID}, "a note"); err != nil {
		t.Fatal(err)
	}
	count := func() (audits, events int) {
		entries, _, err := f.l.ListAudit(f.vi, core.AuditFilter{Page: core.Page{Limit: 200}})
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range entries {
			if a.TaskID == task.ID {
				audits++
			}
		}
		page, err := f.l.PollEvents(f.vi, core.EventPollInput{SinceSeq: 1, Limit: 200})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range page.Events {
			if e.SubjectID == task.ID || e.Payload["ref"] == task.Ref {
				events++
			}
		}
		return audits, events
	}
	if a, e := count(); a == 0 || e == 0 {
		t.Fatalf("a viewer reads %d entries and %d events of a public task, want some", a, e)
	}
	f.setLevel(t, task, core.LevelConfidential)
	if a, e := count(); a != 0 || e != 0 {
		t.Errorf("after raising the task a viewer still reads %d entries and %d events of it", a, e)
	}
}

func TestATaskDoesNotMoveOrCopyAboveTheCallersCeilingThere(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	task := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "sensitive", ProjectRef: "infra"})
	f.setLevel(t, task, core.LevelConfidential)
	f.store(t, func(ctx context.Context, tx store.Tx) error {
		return tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: f.secret.ID, ActorID: f.moA.ID, Subject: "mo",
			Role: core.ProjectRoleMember, Ceiling: core.LevelInternal})
	})
	if _, err := f.l.MoveTask(f.mo, core.TaskRef{ID: task.ID}, core.MoveTaskInput{ProjectRef: "secret"}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("moving a confidential task where the mover reaches internal: %v", err)
	}
	if _, err := f.l.CopyTask(f.mo, core.TaskRef{ID: task.ID}, core.CopyTaskInput{ProjectRef: "secret"}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("copying a confidential task where the copier reaches internal: %v", err)
	}
}

func TestAWebhookIsSentOnlyWhatItsCreatorSees(t *testing.T) {
	f := newLevelFixture(t)
	f.levels(t, true)
	endpoint := core.WebhookEndpoint{URL: "https://hooks.example.com/x", Secret: "s3cret-s3cret-s3cret",
		EventTypes: []string{"*"}, Active: true, CreatedBy: f.moA.ID}
	f.store(t, func(ctx context.Context, tx store.Tx) error { return tx.PutWebhook(ctx, &endpoint) })
	before := deliveriesTo(t, f, endpoint.ID)
	if _, err := f.l.UpdateTask(f.admin, core.TaskRef{ID: f.hidden.ID}, core.UpdateTaskInput{Title: new("minutes v2")}); err != nil {
		t.Fatal(err)
	}
	if n := deliveriesTo(t, f, endpoint.ID); n != before {
		t.Errorf("a change to a restricted task was queued for a member's endpoint (%d -> %d)", before, n)
	}
	if _, err := f.l.UpdateTask(f.admin, core.TaskRef{ID: f.infraT.ID}, core.UpdateTaskInput{Title: new("open work v2")}); err != nil {
		t.Fatal(err)
	}
	if n := deliveriesTo(t, f, endpoint.ID); n != before+1 {
		t.Errorf("a change to a visible task was not queued (%d -> %d)", before, n)
	}
}

func deliveriesTo(t *testing.T, f *levelFixture, endpointID string) int {
	t.Helper()
	out, _, err := f.l.ListDeliveries(f.admin, core.DeliveryFilter{EndpointID: endpointID, Page: core.Page{Limit: 200}})
	if err != nil {
		t.Fatal(err)
	}
	return len(out)
}

func TestALiveSubscriberIsNotSentEventsAboveItsCeiling(t *testing.T) {
	a := &core.Actor{TenantID: "t", Scopes: []core.Scope{core.ScopeEventSubscribe},
		Levels: &core.LevelCeilings{Default: core.LevelInternal}}
	e := core.Event{TenantID: "t", Type: core.EventTaskUpdated, SubjectType: "task", ProjectID: "p"}
	for level, want := range map[core.AccessLevel]bool{
		core.LevelPublic: true, core.LevelInternal: true, core.LevelConfidential: false, core.LevelRestricted: false,
	} {
		e.Level = level
		if got := MayReceiveEvent(a, e); got != want {
			t.Errorf("an internal subscriber receives a %s event: %v, want %v", level, got, want)
		}
	}
}

func TestGrantCeilingsCombineLikeGrantRoles(t *testing.T) {
	st := &store.ProjectStanding{
		Direct:         map[string]core.ProjectRole{"direct": core.ProjectRoleViewer, "bare": core.ProjectRoleViewer},
		DirectCeilings: map[string]core.AccessLevel{"direct": core.LevelRestricted},
		Groups: map[string]core.ProjectRole{"direct": core.ProjectRoleManager, "groups": core.ProjectRoleMember,
			"inherit": core.ProjectRoleMember},
		GroupCeilings: map[string]core.AccessLevel{"direct": core.LevelPublic, "groups": core.LevelPublic,
			"inherit": core.LevelPublic},
		GroupInherits: map[string]bool{"inherit": true},
	}
	got := grantCeilings(core.LevelInternal, st)
	for project, want := range map[string]core.AccessLevel{
		"direct": core.LevelRestricted, "bare": core.LevelInternal, "groups": core.LevelPublic,
		"inherit": core.LevelInternal, "elsewhere": core.LevelInternal,
	} {
		if l := got.For(project); l != want {
			t.Errorf("ceiling in %s = %s, want %s", project, l, want)
		}
	}
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// levelSeed is a tenant with a public and a confidential task in alpha, a
// confidential task in beta, and an audit entry, an event and an inbox item
// about the confidential alpha task.
type levelSeed struct {
	fixture
	beta                     core.Project
	low, high, betaHigh, sub core.Task
}

func seedLevels(t *testing.T) levelSeed {
	t.Helper()
	s, clk := newStore(t)
	f := levelSeed{fixture: seed(t, s, clk, "acme")}
	f.beta = f.secondProject(t, "beta", "done")
	f.low = f.newTask(t, "low", core.PriorityNormal)
	f.high = f.newTask(t, "high", core.PriorityNormal)
	f.betaHigh = f.newTaskIn(t, f.beta, "beta high", core.PriorityNormal)
	ctx := context.Background()
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		f.sub = core.Task{ProjectID: f.project.ID, ParentID: f.high.ID, Title: "sub", Status: "todo",
			CreatorActorID: f.actor.ID}
		if err := tx.CreateTask(ctx, &f.sub); err != nil {
			return err
		}
		if err := tx.AppendAudit(ctx, &core.AuditEntry{ActorID: f.actor.ID, Action: "task.update", SubjectType: "task",
			SubjectID: f.high.ID, TaskID: f.high.ID, ProjectID: f.project.ID, Source: core.SourceAPI}); err != nil {
			return err
		}
		if err := tx.AppendEvent(ctx, &core.Event{Type: core.EventTaskUpdated, SubjectType: "task", SubjectID: f.high.ID,
			TaskID: f.high.ID, ProjectID: f.project.ID}); err != nil {
			return err
		}
		if err := tx.CreateInboxItem(ctx, &core.InboxItem{RecipientID: f.actor.ID, Kind: core.InboxMention,
			TaskID: f.high.ID, ActorID: f.actor.ID}); err != nil {
			return err
		}
		for _, task := range []core.Task{f.high, f.betaHigh} {
			if err := tx.SetTaskLevel(ctx, task.ID, core.LevelConfidential); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

// internalHere reads internal tasks in alpha and every level in beta.
func (f levelSeed) internalHere() *core.LevelCeilings {
	return &core.LevelCeilings{Default: core.LevelInternal,
		Projects: map[string]core.AccessLevel{f.beta.ID: core.LevelRestricted}}
}

func TestLevelCeilingsHoldTaskReads(t *testing.T) {
	f := seedLevels(t)
	c := f.internalHere()
	ctx := context.Background()
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		tasks, err := tx.ListTasks(ctx, core.TaskFilter{Ceilings: c, Page: core.Page{Limit: 50}})
		if err != nil {
			return err
		}
		var titles []string
		for _, task := range tasks {
			titles = append(titles, task.Title)
		}
		slices.Sort(titles)
		if want := []string{"beta high", "low", "sub"}; !slices.Equal(titles, want) {
			t.Errorf("ListTasks = %v, want %v", titles, want)
		}
		if n, err := tx.CountTasks(ctx, core.TaskFilter{Ceilings: c}, 100); err != nil || n != 3 {
			t.Errorf("CountTasks = %d (%v), want 3", n, err)
		}
		states, err := tx.TallyTasks(ctx, core.TaskFilter{Ceilings: c})
		if err != nil {
			return err
		}
		total := 0
		for _, s := range states {
			total += s.Count
		}
		if total != 3 {
			t.Errorf("TallyTasks counts %d, want 3", total)
		}
		roots, err := tx.ListTasks(ctx, core.TaskFilter{Ceilings: c, ParentIsNull: true, Page: core.Page{Limit: 50}})
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(roots, func(t core.Task) bool { return t.ID == f.sub.ID }) {
			t.Error("a task under a parent above the ceiling is not listed as a root")
		}
		got, err := tx.GetTask(ctx, core.TaskRef{ID: f.high.ID})
		if err != nil || got.Level != core.LevelConfidential {
			t.Errorf("GetTask reads level %q (%v), want confidential", got.Level, err)
		}
		homes, err := tx.TaskHomes(ctx, []string{f.high.ID})
		if err != nil || homes[f.high.ID].Level != core.LevelConfidential {
			t.Errorf("TaskHomes reads %+v (%v)", homes, err)
		}
		rows, err := tx.TaskStats(ctx, store.StatsQuery{Ceilings: c, Since: f.clock.Now().Add(-time.Hour),
			Until: f.clock.Now().Add(time.Hour)})
		if err != nil || rows.Created != 3 {
			t.Errorf("TaskStats counts %d created (%v), want 3", rows.Created, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		id, ok, err := tx.ClaimNextTask(ctx, store.ClaimNextRow{
			ActorID: f.actor.ID, Now: f.clock.Now(), Until: f.clock.Now().Add(time.Hour), LeaseToken: "t1",
			Terminal: terminalOf(f.workflow.ID, "done"), ProjectIDs: []string{f.project.ID},
			Statuses: []string{"todo"}, Ceilings: &core.LevelCeilings{Default: core.LevelPublic},
		})
		if err != nil {
			return err
		}
		if ok && id == f.high.ID {
			t.Error("claim-next handed out a task above the ceiling")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLevelCeilingsHoldRecordsAboutATask(t *testing.T) {
	f := seedLevels(t)
	c := f.internalHere()
	ctx := context.Background()
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		entries, err := tx.ListAudit(ctx, core.AuditFilter{Ceilings: c, Page: core.Page{Limit: 50}})
		if err != nil {
			return err
		}
		if slices.ContainsFunc(entries, func(e core.AuditEntry) bool { return e.TaskID == f.high.ID }) {
			t.Error("ListAudit returns an entry about a task above the ceiling")
		}
		all, err := tx.ListAudit(ctx, core.AuditFilter{Page: core.Page{Limit: 50}})
		if err != nil || !slices.ContainsFunc(all, func(e core.AuditEntry) bool { return e.TaskID == f.high.ID }) {
			t.Errorf("without ceilings the entry is missing (%v)", err)
		}
		actors, err := tx.ListAuditValues(ctx, "actor_id", nil, &core.LevelCeilings{Default: core.LevelPublic}, nil, 10)
		if err != nil || len(actors) != 0 {
			t.Errorf("ListAuditValues names %v (%v) from entries above the ceiling", actors, err)
		}
		events, err := tx.ReadEvents(ctx, 0, 50)
		if err != nil {
			return err
		}
		for _, e := range events {
			if e.TaskID == f.high.ID && e.Level != core.LevelConfidential {
				t.Errorf("an event about the task kept level %q after the task was raised", e.Level)
			}
		}
		items, err := tx.ListInbox(ctx, f.actor.ID, core.InboxFilter{Ceilings: c, Page: core.Page{Limit: 10}})
		if err != nil || len(items) != 0 {
			t.Errorf("ListInbox = %v (%v) under the ceiling", items, err)
		}
		if n, err := tx.CountUnreadInbox(ctx, f.actor.ID, nil, c, nil); err != nil || n != 0 {
			t.Errorf("CountUnreadInbox = %d (%v) under the ceiling", n, err)
		}
		if n, err := tx.CountUnreadInbox(ctx, f.actor.ID, nil, nil, nil); err != nil || n != 1 {
			t.Errorf("CountUnreadInbox = %d (%v) without ceilings, want 1", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f.softDelete(t, f.high)
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		if n, err := tx.CountTrashed(ctx, "", nil, c, nil); err != nil || n != 0 {
			t.Errorf("CountTrashed = %d (%v) under the ceiling", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestCeilingsAreStoredAndCleared(t *testing.T) {
	f := seedLevels(t)
	ctx := context.Background()
	tok := core.APIToken{ActorID: f.actor.ID, Name: "cli", Scopes: []core.Scope{core.ScopeTaskRead}}
	hook := core.WebhookEndpoint{URL: "https://hooks.example.com/a", Secret: "s", EventTypes: []string{"*"},
		Active: true, CreatedBy: f.actor.ID}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.AddMember(ctx, &core.Membership{ActorID: f.actor.ID, Role: core.RoleMember}); err != nil {
			return err
		}
		if err := tx.CreateToken(ctx, &tok, "hash-of-cli"); err != nil {
			return err
		}
		if err := tx.PutWebhook(ctx, &hook); err != nil {
			return err
		}
		if err := tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: f.beta.ID, ActorID: f.actor.ID,
			Subject: f.actor.Handle, Role: core.ProjectRoleViewer, Ceiling: core.LevelPublic}); err != nil {
			return err
		}
		if err := tx.SetRoleCeiling(ctx, core.RoleViewer, core.LevelPublic, f.actor.ID); err != nil {
			return err
		}
		if err := tx.SetRoleCeiling(ctx, core.RoleViewer, core.LevelConfidential, f.actor.ID); err != nil {
			return err
		}
		if err := tx.SetMemberCeiling(ctx, f.actor.ID, core.LevelRestricted); err != nil {
			return err
		}
		if err := tx.SetTokenCeiling(ctx, tok.ID, core.LevelInternal); err != nil {
			return err
		}
		return tx.SetProjectDefaultLevel(ctx, f.project.ID, core.LevelConfidential)
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		roles, err := tx.RoleCeilings(ctx)
		if err != nil || roles[core.RoleViewer] != core.LevelConfidential || len(roles) != 1 {
			t.Errorf("RoleCeilings = %v (%v)", roles, err)
		}
		if l, err := tx.MemberCeiling(ctx, f.actor.ID); err != nil || l != core.LevelRestricted {
			t.Errorf("MemberCeiling = %q (%v)", l, err)
		}
		if l, err := tx.TokenCeiling(ctx, tok.ID); err != nil || l != core.LevelInternal {
			t.Errorf("TokenCeiling = %q (%v)", l, err)
		}
		if l, err := tx.ProjectDefaultLevel(ctx, f.project.ID); err != nil || l != core.LevelConfidential {
			t.Errorf("ProjectDefaultLevel = %q (%v)", l, err)
		}
		if l, err := tx.ProjectDefaultLevel(ctx, f.beta.ID); err != nil || l != core.DefaultProjectLevel {
			t.Errorf("a new project's default level = %q (%v)", l, err)
		}
		st, err := tx.ProjectStanding(ctx, f.actor.ID)
		if err != nil || st.DirectCeilings[f.beta.ID] != core.LevelPublic {
			t.Errorf("ProjectStanding ceilings = %+v (%v)", st, err)
		}
		grants, err := tx.ListProjectGrants(ctx, f.beta.ID)
		if err != nil || len(grants) != 1 || grants[0].Ceiling != core.LevelPublic {
			t.Errorf("ListProjectGrants = %+v (%v)", grants, err)
		}
		got, err := tx.GetWebhook(ctx, hook.ID)
		if err != nil || got.CreatedBy != f.actor.ID {
			t.Errorf("a webhook's creator reads %q (%v)", got.CreatedBy, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.SetRoleCeiling(ctx, core.RoleViewer, "", f.actor.ID); err != nil {
			return err
		}
		if err := tx.SetMemberCeiling(ctx, f.actor.ID, ""); err != nil {
			return err
		}
		return tx.SetTokenCeiling(ctx, tok.ID, "")
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		roles, _ := tx.RoleCeilings(ctx)
		member, _ := tx.MemberCeiling(ctx, f.actor.ID)
		token, _ := tx.TokenCeiling(ctx, tok.ID)
		if len(roles) != 0 || member != "" || token != "" {
			t.Errorf("cleared ceilings read %v %q %q", roles, member, token)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	err := f.store.Update(ctx, f.scope, func(tx store.Tx) error { return tx.SetTaskLevel(ctx, "missing", core.LevelPublic) })
	if !core.IsKind(err, core.KindNotFound) {
		t.Errorf("SetTaskLevel on no task: %v", err)
	}
}

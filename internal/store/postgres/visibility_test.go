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

// sightSeed is a tenant with an agent and a task in every state a sight
// decides by.
type sightSeed struct {
	fixture
	me    core.Actor
	tasks map[string]core.Task
}

func seedSight(t *testing.T) sightSeed {
	t.Helper()
	s, clk := newStore(t)
	f := sightSeed{fixture: seed(t, s, clk, "acme"), me: core.Actor{Kind: core.ActorAgent, Handle: "bot"},
		tasks: map[string]core.Task{}}
	now := clk.Now()
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	ctx := context.Background()
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.CreateActor(ctx, &f.me); err != nil {
			return err
		}
		other, me := f.actor.ID, f.me.ID
		rows := []core.Task{
			{Title: "open"},
			{Title: "assigned", AssigneeActorID: me},
			{Title: "assigned held by other", AssigneeActorID: me, ClaimedByActorID: other, LeaseExpiresAt: &future},
			{Title: "held by me", ClaimedByActorID: me, LeaseExpiresAt: &future},
			{Title: "held by other", ClaimedByActorID: other, LeaseExpiresAt: &future},
			{Title: "lapsed lease", ClaimedByActorID: other, LeaseExpiresAt: &past},
			{Title: "my lapsed lease", ClaimedByActorID: me, LeaseExpiresAt: &past, AssigneeActorID: other},
			{Title: "snoozed", SnoozedUntil: &future},
			{Title: "woke", SnoozedUntil: &past},
			{Title: "done", Status: "done", CompletedAt: &past},
			{Title: "trashed", DeletedAt: &past},
			{Title: "created by me", CreatorActorID: me, Status: "done", CompletedAt: &past},
			{Title: "blocked"},
			{Title: "waits on done"},
		}
		for _, row := range rows {
			row.ProjectID = f.project.ID
			if row.Status == "" {
				row.Status = "todo"
			}
			if row.CreatorActorID == "" {
				row.CreatorActorID = other
			}
			if err := tx.CreateTask(ctx, &row); err != nil {
				return err
			}
			f.tasks[row.Title] = row
		}
		for waits, on := range map[string]string{"blocked": "open", "waits on done": "done"} {
			if err := tx.AddDependency(ctx, &core.Dependency{TaskID: f.tasks[waits].ID,
				DependsOn: f.tasks[on].ID}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f sightSeed) sight(modes ...core.VisibilityMode) *core.Sight {
	return core.NewSight(f.tenant.ID, f.me.ID, modes...).At(f.clock.Now())
}

func (f sightSeed) ids() []string {
	var out []string
	for _, task := range f.tasks {
		out = append(out, task.ID)
	}
	return out
}

func TestTheSightPredicateAgreesWithTheFactsAndTheTask(t *testing.T) {
	f := seedSight(t)
	ctx := context.Background()
	cases := []struct {
		name  string
		sight *core.Sight
		want  []string
	}{
		{"claimable", f.sight(core.VisibilityClaimable), []string{"open", "assigned", "held by me", "lapsed lease",
			"my lapsed lease", "woke", "created by me", "waits on done"}},
		{"assigned", f.sight(core.VisibilityAssigned), []string{"assigned", "assigned held by other", "held by me",
			"created by me"}},
		{"both", f.sight(core.VisibilityClaimable, core.VisibilityAssigned), []string{"assigned", "held by me",
			"created by me"}},
		{"grant", f.sight(core.VisibilityGrant), nil},
	}
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		facts, err := tx.TaskFacts(ctx, f.ids())
		if err != nil {
			return err
		}
		for title, task := range f.tasks {
			got, err := tx.GetTask(ctx, core.TaskRef{ID: task.ID})
			if err != nil {
				return err
			}
			if read := core.FactsOf(got, f.clock.Now()); read != facts[task.ID] {
				t.Errorf("%s: the task reads %+v, the store's facts %+v", title, read, facts[task.ID])
			}
		}
		for _, tc := range cases {
			tasks, err := tx.ListTasks(ctx, core.TaskFilter{Sight: tc.sight, IncludeDeleted: true,
				Page: core.Page{Limit: 100}})
			if err != nil {
				return err
			}
			var listed, admitted []string
			for _, task := range tasks {
				listed = append(listed, task.Title)
			}
			for title, task := range f.tasks {
				if tc.sight.Admits(facts[task.ID]) {
					admitted = append(admitted, title)
				}
			}
			want := tc.want
			if want == nil {
				want = admitted
			}
			slices.Sort(listed)
			slices.Sort(admitted)
			slices.Sort(want)
			if !slices.Equal(listed, want) || !slices.Equal(admitted, want) {
				t.Errorf("%s: listed %v, admitted %v, want %v", tc.name, listed, admitted, want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestTheSightHoldsClaimNextCountsAuditAndInbox(t *testing.T) {
	f := seedSight(t)
	ctx := context.Background()
	sight := f.sight(core.VisibilityAssigned)
	assigned, open := f.tasks["assigned"], f.tasks["open"]
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		for _, task := range []core.Task{assigned, open} {
			if err := tx.AppendAudit(ctx, &core.AuditEntry{ActorID: f.actor.ID, Action: "task.update",
				SubjectType: "task", SubjectID: task.ID, TaskID: task.ID, ProjectID: f.project.ID,
				Source: core.SourceAPI}); err != nil {
				return err
			}
			if err := tx.CreateInboxItem(ctx, &core.InboxItem{RecipientID: f.me.ID, Kind: core.InboxMention,
				TaskID: task.ID, ActorID: f.actor.ID}); err != nil {
				return err
			}
		}
		return tx.AppendAudit(ctx, &core.AuditEntry{ActorID: f.actor.ID, Action: "project.update",
			SubjectType: "project", SubjectID: f.project.ID, ProjectID: f.project.ID, Source: core.SourceAPI})
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		entries, err := tx.ListAudit(ctx, core.AuditFilter{Sight: sight, Page: core.Page{Limit: 50}})
		if err != nil {
			return err
		}
		var about []string
		for _, e := range entries {
			about = append(about, e.SubjectID)
		}
		if slices.Contains(about, open.ID) || !slices.Contains(about, assigned.ID) || !slices.Contains(about, f.project.ID) {
			t.Errorf("the audit log under assigned is about %v", about)
		}
		if actors, err := tx.ListAuditValues(ctx, "actor_id", nil, nil, f.sight(core.VisibilityClaimable,
			core.VisibilityAssigned), 10); err != nil || len(actors) != 1 {
			t.Errorf("audit facets = %v (%v)", actors, err)
		}
		items, err := tx.ListInbox(ctx, f.me.ID, core.InboxFilter{Sight: sight, Page: core.Page{Limit: 50}})
		if err != nil || len(items) != 1 || items[0].TaskID != assigned.ID {
			t.Errorf("the inbox under assigned holds %+v (%v)", items, err)
		}
		if n, err := tx.CountUnreadInbox(ctx, f.me.ID, nil, nil, sight); err != nil || n != 1 {
			t.Errorf("CountUnreadInbox = %d (%v)", n, err)
		}
		if n, err := tx.CountTrashed(ctx, "", nil, nil, sight); err != nil || n != 0 {
			t.Errorf("CountTrashed under assigned = %d (%v), want 0", n, err)
		}
		if n, err := tx.CountTrashed(ctx, "", nil, nil, f.sight(core.VisibilityGrant)); err != nil || n != 1 {
			t.Errorf("CountTrashed under grant = %d (%v), want 1", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		now := f.clock.Now()
		for i := range 3 {
			id, ok, err := tx.ClaimNextTask(ctx, store.ClaimNextRow{Sight: sight, ActorID: f.me.ID, Now: now,
				Terminal: []store.WorkflowTerminal{{WorkflowID: f.workflow.ID, States: []string{"done"}}},
				Until:    now.Add(time.Hour), LeaseToken: "lease-" + string(rune('a'+i))})
			if err != nil {
				return err
			}
			if !ok {
				break
			}
			if id != assigned.ID {
				t.Errorf("claim-next under assigned handed out %s", id)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestVisibilityModesAndCeilingSourcesAreStored(t *testing.T) {
	f := seedSight(t)
	ctx := context.Background()
	tok := core.APIToken{ActorID: f.me.ID, Name: "cli", Scopes: []core.Scope{core.ScopeTaskRead}}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.AddMember(ctx, &core.Membership{ActorID: f.actor.ID, Role: core.RoleMember}); err != nil {
			return err
		}
		if err := tx.CreateToken(ctx, &tok, "hash-of-cli"); err != nil {
			return err
		}
		if err := tx.SetActorVisibility(ctx, f.me.ID, core.VisibilityAssigned); err != nil {
			return err
		}
		if err := tx.SetTokenVisibility(ctx, tok.ID, core.VisibilityClaimable); err != nil {
			return err
		}
		if err := tx.SetActorVisibility(ctx, "nobody", core.VisibilityAssigned); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("setting the mode of nobody: %v", err)
		}
		return tx.SetMappedCeiling(ctx, f.actor.ID, core.LevelConfidential, "scim")
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		if m, err := tx.ActorVisibility(ctx, f.me.ID); err != nil || m != core.VisibilityAssigned {
			t.Errorf("ActorVisibility = %q (%v)", m, err)
		}
		if m, err := tx.ActorVisibility(ctx, f.actor.ID); err != nil || m != core.VisibilityGrant {
			t.Errorf("an unset mode reads %q (%v)", m, err)
		}
		if m, err := tx.ActorVisibility(ctx, "nobody"); err != nil || m != core.VisibilityGrant {
			t.Errorf("an unknown actor reads %q (%v)", m, err)
		}
		if m, err := tx.TokenVisibility(ctx, "no-token"); err != nil || m != core.VisibilityGrant {
			t.Errorf("an unknown token reads %q (%v)", m, err)
		}
		if err := tx.SetTokenVisibility(ctx, "no-token", core.VisibilityAssigned); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("setting the mode of no token: %v", err)
		}
		if err := tx.SetMappedCeiling(ctx, "nobody", core.LevelPublic, "scim"); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("mapping a ceiling onto nobody: %v", err)
		}
		if l, src, err := tx.MemberCeilingSource(ctx, "nobody"); err != nil || l != "" || src != "" {
			t.Errorf("nobody's ceiling reads %q from %q (%v)", l, src, err)
		}
		if facts, err := tx.TaskFacts(ctx, nil); err != nil || len(facts) != 0 {
			t.Errorf("the facts of no task = %v (%v)", facts, err)
		}
		if m, err := tx.TokenVisibility(ctx, tok.ID); err != nil || m != core.VisibilityClaimable {
			t.Errorf("TokenVisibility = %q (%v)", m, err)
		}
		if l, src, err := tx.MemberCeilingSource(ctx, f.actor.ID); err != nil || l != core.LevelConfidential || src != "scim" {
			t.Errorf("a mapped ceiling reads %q from %q (%v)", l, src, err)
		}
		if err := tx.SetMemberCeiling(ctx, f.actor.ID, core.LevelInternal); err != nil {
			return err
		}
		if l, src, err := tx.MemberCeilingSource(ctx, f.actor.ID); err != nil || l != core.LevelInternal || src != "" {
			t.Errorf("a ceiling set by hand reads %q from %q (%v)", l, src, err)
		}
		if err := tx.SetMappedCeiling(ctx, f.actor.ID, "", "scim"); err != nil {
			return err
		}
		if l, src, err := tx.MemberCeilingSource(ctx, f.actor.ID); err != nil || l != "" || src != "" {
			t.Errorf("a cleared ceiling reads %q from %q (%v)", l, src, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

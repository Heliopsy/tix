// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// TestUpgradeGivesEachAuditEntryItsTask writes entries without a task, as
// every version before the column did, rewinds past the migration that adds
// it and migrates again, as an upgrade of an existing database does.
func TestUpgradeGivesEachAuditEntryItsTask(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	task := f.newTask(t, "t", core.PriorityNormal)
	snapshot, err := json.Marshal(map[string]string{"id": "c1", "task_id": task.ID, "body": "hi"})
	if err != nil {
		t.Fatal(err)
	}
	entries := map[string]*core.AuditEntry{
		"task":            {Action: "task.update", SubjectType: "task", SubjectID: task.ID},
		"comment":         {Action: "comment.add", SubjectType: "comment", SubjectID: "c1", After: snapshot},
		"deleted comment": {Action: "comment.delete", SubjectType: "comment", SubjectID: "c1", Before: snapshot},
		"project":         {Action: "project.update", SubjectType: "project", SubjectID: f.project.ID},
	}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		for _, e := range entries {
			e.OccurredAt, e.Source = clk.Now(), core.SourceCLI
			if err := tx.AppendAudit(ctx, e); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	rewindTo(t, s, 20261217094405)
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	want := map[string]string{"task": task.ID, "comment": task.ID, "deleted comment": task.ID, "project": ""}
	for name, e := range entries {
		var got sql.NullString
		if err := s.writer.QueryRowContext(ctx, `SELECT task_id FROM audit_entries WHERE seq = ?`, e.Seq).Scan(&got); err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		if got.String != want[name] {
			t.Errorf("the %s entry is about task %q, want %q", name, got.String, want[name])
		}
	}

	var listed []core.AuditEntry
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		listed, err = tx.ListAudit(ctx, core.AuditFilter{TaskIDs: []string{task.ID}, Page: core.Page{Limit: 50}})
		return err
	}); err != nil {
		t.Fatalf("listing by task: %v", err)
	}
	if len(listed) != 3 {
		t.Errorf("listing by task found %d entries, want the task's and both comment entries", len(listed))
	}
}

// The predicates the store builds from one filter: exclusions keep a
// system entry, action patterns select a prefix, and And narrows rather than
// widens.
func TestListAuditAnswersTheWholeFilter(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	seeded := []core.AuditEntry{
		{Action: "task.create", SubjectType: "task", SubjectID: "t1", TaskID: "t1", ActorID: f.actor.ID, ProjectID: f.project.ID},
		{Action: "task.update", SubjectType: "task", SubjectID: "t1", TaskID: "t1", ProjectID: f.project.ID},
		{Action: "comment.add", SubjectType: "comment", SubjectID: "c1", TaskID: "t1", ActorID: f.actor.ID},
		{Action: "webhook.put", SubjectType: "webhook", SubjectID: "w1", Via: core.Via{Kind: core.ViaAPI, TokenName: "ci"}},
	}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		for i := range seeded {
			seeded[i].OccurredAt, seeded[i].Source = clk.Now(), core.SourceCLI
			if err := tx.AppendAudit(ctx, &seeded[i]); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		actors, err := tx.ListAuditValues(ctx, "actor_id", nil, nil, nil, 10)
		if err != nil || len(actors) != 1 || actors[0] != f.actor.ID {
			t.Errorf("actor values = %v, %v; want only %s, never the empty system actor", actors, err, f.actor.ID)
		}
		tokens, err := tx.ListAuditValues(ctx, "via_token", nil, nil, nil, 10)
		if err != nil || len(tokens) != 1 || tokens[0] != "ci" {
			t.Errorf("token values = %v, %v; want ci", tokens, err)
		}
		hidden, err := tx.ListAuditValues(ctx, "actor_id", []string{f.project.ID}, nil, nil, 10)
		if err != nil || len(hidden) != 1 {
			t.Errorf("actor values outside the project = %v, %v; the comment entry is in none", hidden, err)
		}
		if _, err := tx.ListAuditValues(ctx, "after_state", nil, nil, nil, 10); err == nil {
			t.Error("ListAuditValues read a column it does not offer")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		filter core.AuditFilter
		want   []string
	}{
		{"prefix", core.AuditFilter{Actions: []string{"task.*"}}, []string{"task.create", "task.update"}},
		{"prefix and exact", core.AuditFilter{Actions: []string{"task.c*", "webhook.put"}}, []string{"task.create", "webhook.put"}},
		{"excluded actor keeps system entries", core.AuditFilter{Exclude: core.AuditExclusion{ActorIDs: []string{f.actor.ID}}},
			[]string{"task.update", "webhook.put"}},
		{"excluded prefix", core.AuditFilter{Exclude: core.AuditExclusion{Actions: []string{"task.*"}}},
			[]string{"comment.add", "webhook.put"}},
		{"kinds", core.AuditFilter{SubjectTypes: []string{"comment", "webhook"}}, []string{"comment.add", "webhook.put"}},
		{"project", core.AuditFilter{ProjectIDs: []string{f.project.ID}}, []string{"task.create", "task.update"}},
		{"excluded task keeps entries about none", core.AuditFilter{Exclude: core.AuditExclusion{TaskIDs: []string{"t1"}}},
			[]string{"webhook.put"}},
		{"excluded token", core.AuditFilter{Exclude: core.AuditExclusion{Tokens: []string{"ci"}}},
			[]string{"task.create", "task.update", "comment.add"}},
		{"word by actor", core.AuditFilter{Words: []core.AuditWord{{Text: "zzz", ActorIDs: []string{f.actor.ID}}}},
			[]string{"task.create", "comment.add"}},
		{"excluded word with null snapshots", core.AuditFilter{Exclude: core.AuditExclusion{Words: []core.AuditWord{{Text: "webhook"}}}},
			[]string{"task.create", "task.update", "comment.add"}},
		{"and narrows", core.AuditFilter{SubjectTypes: []string{"task"}, And: &core.AuditFilter{SubjectTypes: []string{"comment"}}},
			nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.filter.Page = core.Page{Limit: 50, Direction: core.Ascending}
			var got []string
			if err := s.View(ctx, f.scope, func(tx store.Tx) error {
				entries, err := tx.ListAudit(ctx, tc.filter)
				for _, e := range entries {
					got = append(got, e.Action)
				}
				return err
			}); err != nil {
				t.Fatalf("ListAudit: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

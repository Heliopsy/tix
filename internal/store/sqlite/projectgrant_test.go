// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// TestUpgradePlacesEachAuditEntryInItsProject writes audit entries the way
// every version before project grants did, rewinds past the grants
// migration and migrates again, as an upgrade of an existing database does.
func TestUpgradePlacesEachAuditEntryInItsProject(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	task := f.newTask(t, "t", core.PriorityNormal)
	entries := map[string]*core.AuditEntry{
		"project": {Action: "project.update", SubjectType: "project", SubjectID: f.project.ID},
		"task":    {Action: "task.update", SubjectType: "task"},
		"gone":    {Action: "task.delete", SubjectType: "task", SubjectID: "no-such-task"},
		"tenant":  {Action: "retention.update", SubjectType: "tenant", SubjectID: f.tenant.ID},
	}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		entries["task"].SubjectID = task.ID
		for _, e := range entries {
			e.OccurredAt = clk.Now()
			e.Source = core.SourceCLI
			if err := tx.AppendAudit(ctx, e); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	rewindTo(t, s, 20261204235126)
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	want := map[string]string{"project": f.project.ID, "task": f.project.ID, "gone": "?", "tenant": ""}
	for name, e := range entries {
		var got string
		if err := s.writer.QueryRowContext(ctx, `SELECT project_id FROM audit_entries WHERE seq = ?`, e.Seq).Scan(&got); err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		if got != want[name] {
			t.Errorf("the %s entry is placed in %q, want %q", name, got, want[name])
		}
	}

	var restricted int
	if err := s.writer.QueryRowContext(ctx, `SELECT restricted FROM projects WHERE id = ?`, f.project.ID).Scan(&restricted); err != nil || restricted != 0 {
		t.Errorf("an upgraded project is restricted=%d (%v), want open", restricted, err)
	}
}

func TestProjectStandingReadsGrantsRestrictionsAndGroups(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	f.project.Restricted = true
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.UpdateProject(ctx, &f.project); err != nil {
			return err
		}
		if err := tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: f.project.ID, Subject: f.actor.Handle,
			ActorID: f.actor.ID, Role: core.ProjectRoleViewer, UpdatedAt: clk.Now()}); err != nil {
			return err
		}
		return tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: f.project.ID, Subject: "group:eng",
			Group: "eng", Role: core.ProjectRoleMaintainer, UpdatedAt: clk.Now()})
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	var st *store.ProjectStanding
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		var err error
		st, err = tx.ProjectStanding(ctx, f.actor.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(st.Restricted) != 1 || st.Restricted[0] != f.project.ID {
		t.Errorf("restricted = %v", st.Restricted)
	}
	if st.Direct[f.project.ID] != core.ProjectRoleViewer {
		t.Errorf("direct = %v", st.Direct)
	}
	if len(st.Groups) != 0 {
		t.Errorf("groups of an actor in none = %v", st.Groups)
	}
}

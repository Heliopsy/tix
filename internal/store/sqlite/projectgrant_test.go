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

func TestProjectGrantsRoundTripAndSSOGroups(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	p := core.SSOProvider{Key: "kc", Kind: core.SSOKindOIDC, DisplayName: "Keycloak", Enabled: true,
		DefaultRole: core.RoleViewer, Issuer: "https://id.example.com", ClientID: "tix",
		SealedSecret: "sealed", SecretNonce: "nonce", SecretHint: "abcd"}
	actorSubject := store.GrantSubject{Kind: store.GrantActor, Key: f.actor.ID}
	groupSubject := store.GrantSubject{Kind: store.GrantGroup, Key: "eng"}
	err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.CreateSSOProvider(ctx, &p); err != nil {
			return err
		}
		for _, g := range []core.ProjectGrant{
			{ProjectID: f.project.ID, Subject: f.actor.Handle, ActorID: f.actor.ID, Role: core.ProjectRoleViewer},
			{ProjectID: f.project.ID, Subject: f.actor.Handle, ActorID: f.actor.ID, Role: core.ProjectRoleMember,
				CreatedBy: f.actor.ID},
			{ProjectID: f.project.ID, Subject: "group:Eng", Group: "Eng", Role: core.ProjectRoleMaintainer},
		} {
			g.UpdatedAt = clk.Now()
			if err := tx.PutProjectGrant(ctx, &g); err != nil {
				return err
			}
		}
		return tx.SetSSOGroups(ctx, f.actor.ID, p.ID, []string{"eng", "eng", "", "ops"})
	})
	if err != nil {
		t.Fatalf("seeding: %v", err)
	}
	err = s.View(ctx, f.scope, func(tx store.Tx) error {
		grants, err := tx.ListProjectGrants(ctx, f.project.ID)
		if err != nil {
			return err
		}
		if len(grants) != 2 {
			t.Errorf("grants = %+v, want the replaced actor grant and the group grant", grants)
		}
		mine, err := tx.GetProjectGrant(ctx, f.project.ID, actorSubject)
		if err != nil || mine.Role != core.ProjectRoleMember || mine.CreatedBy != f.actor.ID {
			t.Errorf("the actor grant reads %+v (%v)", mine, err)
		}
		group, err := tx.GetProjectGrant(ctx, f.project.ID, groupSubject)
		if err != nil || group.Group != "Eng" || group.ActorID != "" {
			t.Errorf("the group grant reads %+v (%v)", group, err)
		}
		if _, err := tx.GetProjectGrant(ctx, f.project.ID, store.GrantSubject{Kind: store.GrantGroup, Key: "x"}); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("a missing grant: %v", err)
		}
		st, err := tx.ProjectStanding(ctx, f.actor.ID)
		if err != nil {
			return err
		}
		if st.Direct[f.project.ID] != core.ProjectRoleMember || st.Groups[f.project.ID] != core.ProjectRoleMaintainer {
			t.Errorf("standing = %+v", st)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	err = s.Update(ctx, f.scope, func(tx store.Tx) error {
		gone, err := tx.DeleteProjectGrant(ctx, f.project.ID, groupSubject)
		if err != nil || !gone {
			t.Errorf("deleting the group grant: %v %v", gone, err)
		}
		again, err := tx.DeleteProjectGrant(ctx, f.project.ID, groupSubject)
		if err != nil || again {
			t.Errorf("deleting it again: %v %v", again, err)
		}
		if err := tx.SetSSOGroups(ctx, f.actor.ID, p.ID, nil); err != nil {
			return err
		}
		st, err := tx.ProjectStanding(ctx, f.actor.ID)
		if err != nil {
			return err
		}
		if len(st.Groups) != 0 || len(st.Restricted) != 0 {
			t.Errorf("standing after the group went = %+v", st)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGroupOriginsNameWhereEachGroupCameFrom(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	p := core.SSOProvider{Key: "kc", Kind: core.SSOKindOIDC, DisplayName: "Keycloak", Enabled: true,
		DefaultRole: core.RoleViewer, Issuer: "https://id.example.com", ClientID: "tix",
		SealedSecret: "sealed", SecretNonce: "nonce", SecretHint: "abcd"}
	err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.CreateSSOProvider(ctx, &p); err != nil {
			return err
		}
		if err := tx.CreateSCIMGroup(ctx, store.SCIMGroupRow{ID: "g1", DisplayName: "Platform",
			CreatedAt: clk.Now(), UpdatedAt: clk.Now()}); err != nil {
			return err
		}
		if err := tx.SetSCIMGroupMembers(ctx, "g1", []string{f.actor.ID}); err != nil {
			return err
		}
		return tx.SetSSOGroups(ctx, f.actor.ID, p.ID, []string{"platform", "eng"})
	})
	if err != nil {
		t.Fatal(err)
	}
	var got []store.GroupOrigin
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		got, err = tx.GroupOrigins(ctx, f.actor.ID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	want := []store.GroupOrigin{{Key: "platform", Source: "scim"}, {Key: "eng", Source: "sso:" + p.ID},
		{Key: "platform", Source: "sso:" + p.ID}}
	if len(got) != len(want) {
		t.Fatalf("origins = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("origin %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

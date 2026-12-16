// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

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

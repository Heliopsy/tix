// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func TestTaskHomesNamesEachTasksProjectInsideTheTenant(t *testing.T) {
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	other := seed(t, s, clk, "globex")
	here := f.newTask(t, "here", core.PriorityNormal)
	gone := f.newTask(t, "gone", core.PriorityNormal)
	f.softDelete(t, gone)
	elsewhere := other.newTask(t, "elsewhere", core.PriorityNormal)

	var homes map[string]store.TaskHome
	if err := s.View(context.Background(), f.scope, func(tx store.Tx) error {
		var err error
		homes, err = tx.TaskHomes(context.Background(), []string{here.ID, gone.ID, elsewhere.ID, "missing"})
		return err
	}); err != nil {
		t.Fatalf("TaskHomes: %v", err)
	}
	want := map[string]store.TaskHome{
		here.ID: {ProjectID: f.project.ID, Ref: here.Ref, Level: core.LevelPublic},
		gone.ID: {ProjectID: f.project.ID, Ref: gone.Ref, Level: core.LevelPublic},
	}
	if len(homes) != len(want) {
		t.Fatalf("homes = %v, want %v: another tenant's task or an unknown ID must not answer", homes, want)
	}
	for id, w := range want {
		if homes[id] != w {
			t.Errorf("home of %s = %+v, want %+v", id, homes[id], w)
		}
	}
}

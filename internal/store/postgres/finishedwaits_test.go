// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// A task that finished, or went to the trash, while one of its dependencies
// was still open waits on nothing: it is neither marked blocked nor selected
// by the blocked filter, and the unblocked filter takes it.
func TestAFinishedOrDeletedTaskWaitsOnNothing(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	open := f.newTask(t, "open blocker", core.PriorityNormal)
	waiting := f.newTask(t, "still waiting", core.PriorityNormal)
	finished := f.newTask(t, "finished anyway", core.PriorityNormal)
	trashed := f.newTask(t, "trashed", core.PriorityNormal)

	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		for _, task := range []core.Task{waiting, finished, trashed} {
			if err := tx.AddDependency(ctx, &core.Dependency{TaskID: task.ID, DependsOn: open.ID}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("adding dependencies: %v", err)
	}
	f.finishTask(t, finished, clk.Now(), f.actor.ID)
	f.softDelete(t, trashed)

	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		all, err := tx.ListTasks(ctx, core.TaskFilter{IncludeDeleted: true})
		if err != nil {
			return err
		}
		for _, task := range all {
			want := task.ID == waiting.ID
			if task.Blocked != want || (len(task.WaitingOn) > 0) != want {
				t.Errorf("%q: blocked = %v waiting on %v, want blocked %v", task.Title, task.Blocked, task.WaitingOn, want)
			}
		}
		blocked, err := tx.ListTasks(ctx, core.TaskFilter{Blocked: core.Yes, IncludeDeleted: true})
		if err != nil {
			return err
		}
		if len(blocked) != 1 || blocked[0].ID != waiting.ID {
			t.Errorf("blocked filter = %v, want only the open waiting task", titlesOf(blocked))
		}
		n, err := tx.CountTasks(ctx, core.TaskFilter{Blocked: core.Yes, IncludeDeleted: true}, 100)
		if err != nil {
			return err
		}
		if n != 1 {
			t.Errorf("blocked count = %d, want 1", n)
		}
		free, err := tx.ListTasks(ctx, core.TaskFilter{Blocked: core.No, IncludeDeleted: true})
		if err != nil {
			return err
		}
		if len(free) != 3 {
			t.Errorf("unblocked filter = %v, want the blocker, the finished task and the trashed one", titlesOf(free))
		}
		return nil
	}); err != nil {
		t.Fatalf("listing: %v", err)
	}
}

func titlesOf(tasks []core.Task) []string {
	out := make([]string, len(tasks))
	for i, task := range tasks {
		out[i] = task.Title
	}
	return out
}

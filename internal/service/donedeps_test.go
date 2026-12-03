// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// finishingWorkflow reaches done and a cancelled-category state straight from
// todo, so a move to either is one hop.
func finishingWorkflow() core.WorkflowDefinition {
	return core.WorkflowDefinition{
		Initial: "todo",
		States: []core.State{
			{Key: "todo", Label: "Todo", Category: core.CategoryTodo},
			{Key: "doing", Label: "Doing", Category: core.CategoryInProgress},
			{Key: "done", Label: "Done", Terminal: true, Category: core.CategoryDone},
			{Key: "dropped", Label: "Dropped", Terminal: true, Category: core.CategoryCancelled},
		},
		Transitions: []core.Transition{
			{From: "todo", To: "doing"},
			{From: "todo", To: "done"},
			{From: "todo", To: "dropped"},
			{From: "doing", To: "done"},
		},
	}
}

type doneDepsFixture struct {
	l   *Local
	ctx context.Context
}

func newDoneDepsFixture(t *testing.T) doneDepsFixture {
	t.Helper()
	l, _, scope, actor := newLocal(t)
	seedTaskProjectWith(t, l, scope, "fin", finishingWorkflow())
	return doneDepsFixture{l: l, ctx: taskContext(actor)}
}

func (f doneDepsFixture) task(t *testing.T, title string, dependsOn ...*core.Task) *core.Task {
	t.Helper()
	task := mustCreateTask(t, f.l, f.ctx, core.CreateTaskInput{Title: title})
	for _, dep := range dependsOn {
		if err := f.l.AddDependency(f.ctx, core.TaskRef{ID: task.ID}, core.TaskRef{ID: dep.ID}); err != nil {
			t.Fatalf("%s depends on %s: %v", task.Ref, dep.Ref, err)
		}
	}
	return task
}

func (f doneDepsFixture) move(t *testing.T, task *core.Task, to string) *core.Task {
	t.Helper()
	moved, err := f.l.TransitionTask(f.ctx, core.TaskRef{ID: task.ID}, core.TransitionInput{To: to})
	if err != nil {
		t.Fatalf("moving %s to %s: %v", task.Ref, to, err)
	}
	return moved
}

func TestFinishingATaskNamesItsOpenDependencies(t *testing.T) {
	f := newDoneDepsFixture(t)
	finished := f.task(t, "finished")
	f.move(t, finished, "done")
	trashed := f.task(t, "trashed")
	open := f.task(t, "still open")
	doing := f.task(t, "in flight")
	f.move(t, doing, "doing")
	waiter := f.task(t, "waiter", finished, trashed, open, doing)
	if err := f.l.DeleteTask(f.ctx, core.TaskRef{ID: trashed.ID}, core.DeleteTaskInput{}); err != nil {
		t.Fatalf("trashing %s: %v", trashed.Ref, err)
	}

	moved := f.move(t, waiter, "done")

	want := []core.OpenDependency{
		{Ref: open.Ref, Title: "still open", Status: "todo"},
		{Ref: doing.Ref, Title: "in flight", Status: "doing"},
	}
	got := slices.Clone(moved.OpenDependencies)
	slices.SortFunc(got, func(a, b core.OpenDependency) int { return strings.Compare(a.Ref, b.Ref) })
	if !slices.Equal(got, want) {
		t.Fatalf("open dependencies = %+v, want %+v", got, want)
	}
	if moved.Status != "done" {
		t.Errorf("status = %q, want the move to land", moved.Status)
	}
	sentence := moved.StillWaitsOn()
	for _, part := range []string{moved.Ref + " is done but still waits on ", open.Ref + " (todo)", doing.Ref + " (doing)"} {
		if !strings.Contains(sentence, part) {
			t.Errorf("sentence %q lacks %q", sentence, part)
		}
	}

	read, err := f.l.GetTask(f.ctx, core.TaskRef{ID: waiter.ID})
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if len(read.OpenDependencies) != 0 {
		t.Errorf("a plain read carries open dependencies %+v; only the move answers them", read.OpenDependencies)
	}
}

func TestOnlyAMoveThatCompletesWorkNamesOpenDependencies(t *testing.T) {
	cases := []struct {
		name string
		deps bool
		to   string
	}{
		{name: "cancelled category", deps: true, to: "dropped"},
		{name: "not finished", deps: true, to: "doing"},
		{name: "no dependencies", deps: false, to: "done"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoneDepsFixture(t)
			var deps []*core.Task
			if tc.deps {
				deps = append(deps, f.task(t, "open"))
			}
			waiter := f.task(t, "waiter", deps...)
			moved := f.move(t, waiter, tc.to)
			if len(moved.OpenDependencies) != 0 || moved.StillWaitsOn() != "" {
				t.Errorf("moving to %s answered open dependencies %+v", tc.to, moved.OpenDependencies)
			}
		})
	}
}

func TestADryRunToDoneNamesTheSameOpenDependencies(t *testing.T) {
	f := newDoneDepsFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	dry, err := f.l.TransitionTask(f.ctx, core.TaskRef{ID: waiter.ID}, core.TransitionInput{To: "done", DryRun: true})
	if err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if len(dry.OpenDependencies) != 1 || dry.OpenDependencies[0].Ref != open.Ref {
		t.Errorf("dry run open dependencies = %+v, want %s", dry.OpenDependencies, open.Ref)
	}
}

func TestARouteToDoneNamesOpenDependencies(t *testing.T) {
	f := newDoneDepsFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	result, err := f.l.TransitionRoute(f.ctx, core.TaskRef{ID: waiter.ID}, core.RouteInput{Route: []string{"doing", "done"}})
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	if len(result.Task.OpenDependencies) != 1 || result.Task.OpenDependencies[0].Ref != open.Ref {
		t.Errorf("route open dependencies = %+v, want %s", result.Task.OpenDependencies, open.Ref)
	}
}

func TestABulkMoveNamesOpenDependenciesPerTask(t *testing.T) {
	f := newDoneDepsFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	free := f.task(t, "free")

	result, err := f.l.BulkTasks(f.ctx, core.BulkTaskInput{
		Action: core.BulkMove, To: "done", Refs: []string{waiter.Ref, free.Ref},
	})
	if err != nil {
		t.Fatalf("BulkTasks: %v", err)
	}
	if result.Applied != 2 {
		t.Fatalf("applied = %d, want both: %+v", result.Applied, result.Outcomes)
	}
	want := []core.OpenDependency{{Ref: open.Ref, Title: "open", Status: "todo"}}
	if got := result.Outcomes[0].OpenDependencies; !slices.Equal(got, want) {
		t.Errorf("%s outcome open dependencies = %+v, want %+v", waiter.Ref, got, want)
	}
	if got := result.Outcomes[1].OpenDependencies; len(got) != 0 {
		t.Errorf("%s outcome open dependencies = %+v, want none", free.Ref, got)
	}
}

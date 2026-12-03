// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// depScopeFixture is a task in project fin that waits on one task in fin and
// one in project secret, read by a caller pinned to fin and by one who is not.
type depScopeFixture struct {
	l                   *Local
	ctx, pinned         context.Context
	waiter, seen, gated *core.Task
	hidden, closed      *core.Task
}

func newDepScopeFixture(t *testing.T) depScopeFixture {
	t.Helper()
	l, _, scope, actor := newLocal(t)
	fin := seedTaskProject(t, l, scope, "fin")
	seedTaskProject(t, l, scope, "secret")
	ctx := taskContext(actor)
	f := depScopeFixture{l: l, ctx: ctx}
	f.hidden = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "hush hush", ProjectRef: "secret"})
	f.closed = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "closed secret", ProjectRef: "secret"})
	f.seen = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "visible", ProjectRef: "fin"})
	f.waiter = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "waiter", ProjectRef: "fin"})
	f.gated = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "gated", ProjectRef: "fin"})
	link := func(task, dep *core.Task) {
		t.Helper()
		if err := l.AddDependency(ctx, core.TaskRef{ID: task.ID}, core.TaskRef{ID: dep.ID}); err != nil {
			t.Fatalf("AddDependency: %v", err)
		}
	}
	link(f.waiter, f.hidden)
	link(f.waiter, f.seen)
	link(f.gated, f.closed)
	if _, err := l.TransitionTask(ctx, core.TaskRef{ID: f.closed.ID}, core.TransitionInput{To: "cancelled"}); err != nil {
		t.Fatalf("finishing %s: %v", f.closed.Ref, err)
	}
	pinned := *actor
	pinned.ProjectID = fin.ID
	f.pinned = taskContext(&pinned)
	return f
}

// wantScoped fails unless task names only the dependency in the caller's
// project while still reporting that it waits.
func (f depScopeFixture) wantScoped(t *testing.T, what string, task *core.Task) {
	t.Helper()
	if task == nil {
		t.Fatalf("%s: no task", what)
	}
	if !task.Blocked {
		t.Errorf("%s: blocked = false, want true: an unreadable open dependency still holds the task", what)
	}
	if !slices.Equal(task.WaitingOn, []string{f.seen.Ref}) {
		t.Errorf("%s: waiting_on = %v, want only %s", what, task.WaitingOn, f.seen.Ref)
	}
	if !slices.Equal(task.DependsOn, []string{f.seen.ID}) {
		t.Errorf("%s: depends_on = %v, want only %s", what, task.DependsOn, f.seen.ID)
	}
}

func (f depScopeFixture) find(t *testing.T, tasks []core.Task, id string) *core.Task {
	t.Helper()
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	t.Fatalf("task %s is not in the answer", id)
	return nil
}

func TestAPinnedCallerSeesOnlyTheDependenciesItMayRead(t *testing.T) {
	f := newDepScopeFixture(t)
	ref := core.TaskRef{ID: f.waiter.ID}

	got, err := f.l.GetTask(f.pinned, ref)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	f.wantScoped(t, "get", got)

	page, err := f.l.ListTasks(f.pinned, core.TaskFilter{ProjectKeys: []string{"fin"}})
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	f.wantScoped(t, "list", f.find(t, page.Tasks, f.waiter.ID))

	blocked, err := f.l.ListTasks(f.pinned, core.TaskFilter{ProjectKeys: []string{"fin"}, Blocked: core.Yes})
	if err != nil {
		t.Fatalf("ListTasks blocked: %v", err)
	}
	f.wantScoped(t, "blocked filter", f.find(t, blocked.Tasks, f.waiter.ID))

	tree, err := f.l.TaskTree(f.pinned, ref, 0)
	if err != nil {
		t.Fatalf("TaskTree: %v", err)
	}
	f.wantScoped(t, "tree", f.find(t, tree, f.waiter.ID))

	title := "waiter, renamed"
	updated, err := f.l.UpdateTask(f.pinned, ref, core.UpdateTaskInput{Title: &title})
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	f.wantScoped(t, "update", updated)

	claim, err := f.l.ClaimTask(f.pinned, core.TaskRef{ID: f.gated.ID}, core.ClaimInput{})
	if err != nil {
		t.Fatalf("ClaimTask: %v", err)
	}
	if len(claim.Task.DependsOn) != 0 {
		t.Errorf("claim: depends_on = %v, want none of the finished task in secret", claim.Task.DependsOn)
	}
}

func TestAPinnedCallerWaitingOnlyOnUnreadableTasksIsBlockedWithoutNames(t *testing.T) {
	f := newDepScopeFixture(t)
	if err := f.l.RemoveDependency(f.ctx, core.TaskRef{ID: f.waiter.ID}, core.TaskRef{ID: f.seen.ID}); err != nil {
		t.Fatalf("RemoveDependency: %v", err)
	}
	got, err := f.l.GetTask(f.pinned, core.TaskRef{ID: f.waiter.ID})
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if !got.Blocked || len(got.WaitingOn) != 0 || len(got.DependsOn) != 0 {
		t.Errorf("blocked = %v, waiting_on = %v, depends_on = %v; want blocked with nothing named",
			got.Blocked, got.WaitingOn, got.DependsOn)
	}
}

func TestAnUnpinnedCallerSeesEveryDependency(t *testing.T) {
	f := newDepScopeFixture(t)
	got, err := f.l.GetTask(f.ctx, core.TaskRef{ID: f.waiter.ID})
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	want := []string{f.seen.Ref, f.hidden.Ref}
	slices.Sort(want)
	if !slices.Equal(got.WaitingOn, want) || len(got.DependsOn) != 2 {
		t.Errorf("waiting_on = %v, depends_on = %v; want both dependencies", got.WaitingOn, got.DependsOn)
	}
}

func TestAPinnedExportNamesOnlyReadableDependencies(t *testing.T) {
	f := newDepScopeFixture(t)
	var out bytes.Buffer
	err := f.l.ExportTasks(f.pinned, core.TaskExportInput{ProjectRef: "fin", Format: core.TaskFormatCSV,
		Columns: []string{core.TaskColumnRef, core.TaskColumnDependsOn}}, &out)
	if err != nil {
		t.Fatalf("ExportTasks: %v", err)
	}
	var waiterRow, gatedRow string
	for _, line := range strings.Split(out.String(), "\n") {
		switch {
		case strings.HasPrefix(line, f.waiter.Ref+","):
			waiterRow = line
		case strings.HasPrefix(line, f.gated.Ref+","):
			gatedRow = line
		}
	}
	if !strings.Contains(waiterRow, f.seen.Ref) {
		t.Errorf("waiter row %q does not name %s", waiterRow, f.seen.Ref)
	}
	for _, secret := range []string{f.hidden.Ref, f.closed.Ref, f.hidden.ID, f.closed.ID} {
		if strings.Contains(out.String(), secret) {
			t.Errorf("the export names %s:\n%s", secret, out.String())
		}
	}
	if gatedRow == "" {
		t.Errorf("no row for %s:\n%s", f.gated.Ref, out.String())
	}
}

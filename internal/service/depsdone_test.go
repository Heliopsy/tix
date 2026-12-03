// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// gatedWorkflow is finishingWorkflow with every edge into done requiring the
// task's dependencies to be done, and the edge into dropped left alone.
func gatedWorkflow() core.WorkflowDefinition {
	def := finishingWorkflow()
	for i, tr := range def.Transitions {
		if tr.To == "done" {
			def.Transitions[i].RequiresDependenciesDone = true
		}
	}
	return def
}

func newGatedFixture(t *testing.T) doneDepsFixture {
	t.Helper()
	l, _, scope, actor := newLocal(t)
	seedTaskProjectWith(t, l, scope, "fin", gatedWorkflow())
	return doneDepsFixture{l: l, ctx: taskContext(actor)}
}

func (f doneDepsFixture) status(t *testing.T, task *core.Task) string {
	t.Helper()
	read, err := f.l.GetTask(f.ctx, core.TaskRef{ID: task.ID})
	if err != nil {
		t.Fatalf("reading %s: %v", task.Ref, err)
	}
	return read.Status
}

func wantDepsRefusal(t *testing.T, err error, want string) {
	t.Helper()
	if !core.IsKind(err, core.KindPrecondition) {
		t.Fatalf("err = %v, want a precondition refusal", err)
	}
	var e *core.Error
	if !errors.As(err, &e) || e.Message != want {
		t.Fatalf("refusal = %q, want %q", err, want)
	}
}

func TestARuleRequiringDoneDependenciesRefusesTheMove(t *testing.T) {
	f := newGatedFixture(t)
	open := f.task(t, "still open")
	doing := f.task(t, "in flight")
	f.move(t, doing, "doing")
	waiter := f.task(t, "waiter", open, doing)
	f.move(t, waiter, "doing")

	_, err := f.l.TransitionTask(f.ctx, core.TaskRef{ID: waiter.ID}, core.TransitionInput{To: "done"})

	want := fmt.Sprintf(`cannot move %s to "done": it still waits on %s (todo), %s (doing)`, waiter.Ref, open.Ref, doing.Ref)
	wantDepsRefusal(t, err, want)
	if got := f.status(t, waiter); got != "doing" {
		t.Errorf("status = %q, want the refused move to leave it in doing", got)
	}
}

func TestWithoutTheRuleOrOnAnotherEdgeTheMoveStands(t *testing.T) {
	cases := []struct {
		name  string
		gated bool
		to    string
	}{
		{name: "no rule, done warns", gated: false, to: "done"},
		{name: "rule on done, cancelling is untouched", gated: true, to: "dropped"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newDoneDepsFixture(t)
			if tc.gated {
				f = newGatedFixture(t)
			}
			open := f.task(t, "open")
			waiter := f.task(t, "waiter", open)
			moved := f.move(t, waiter, tc.to)
			if moved.Status != tc.to {
				t.Errorf("status = %q, want %q", moved.Status, tc.to)
			}
			if tc.to == "done" && len(moved.OpenDependencies) != 1 {
				t.Errorf("open dependencies = %+v, want the warning #391 gives", moved.OpenDependencies)
			}
		})
	}
}

func TestFinishedAndDeletedDependenciesDoNotBlockTheRule(t *testing.T) {
	f := newGatedFixture(t)
	finished := f.task(t, "finished")
	f.move(t, finished, "done")
	dropped := f.task(t, "dropped")
	f.move(t, dropped, "dropped")
	trashed := f.task(t, "trashed")
	waiter := f.task(t, "waiter", finished, dropped, trashed)
	if err := f.l.DeleteTask(f.ctx, core.TaskRef{ID: trashed.ID}, core.DeleteTaskInput{}); err != nil {
		t.Fatalf("trashing %s: %v", trashed.Ref, err)
	}
	if moved := f.move(t, waiter, "done"); moved.Status != "done" {
		t.Errorf("status = %q, want done", moved.Status)
	}
}

func TestTheRuleCountsUnreadableDependenciesWithoutNamingThem(t *testing.T) {
	l, _, scope, actor := newLocal(t)
	fin := seedTaskProjectWith(t, l, scope, "fin", gatedWorkflow())
	seedTaskProject(t, l, scope, "secret")
	ctx := taskContext(actor)
	hidden := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "hush hush", ProjectRef: "secret"})
	seen := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "visible", ProjectRef: "fin"})
	waiter := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "waiter", ProjectRef: "fin"})
	for _, dep := range []*core.Task{hidden, seen} {
		if err := l.AddDependency(ctx, core.TaskRef{ID: waiter.ID}, core.TaskRef{ID: dep.ID}); err != nil {
			t.Fatalf("AddDependency: %v", err)
		}
	}
	pinned := *actor
	pinned.ProjectID = fin.ID
	pinnedCtx := taskContext(&pinned)

	_, err := l.TransitionTask(pinnedCtx, core.TaskRef{ID: waiter.ID}, core.TransitionInput{To: "done"})
	wantDepsRefusal(t, err, fmt.Sprintf(`cannot move %s to "done": it still waits on %s (todo) and 1 task you cannot see`,
		waiter.Ref, seen.Ref))
	for _, secret := range []string{hidden.Ref, hidden.ID, "hush hush", "secret"} {
		if strings.Contains(strings.ToLower(fmt.Sprintf("%v %+v", err, err)), strings.ToLower(secret)) {
			t.Errorf("the refusal discloses %q: %v", secret, err)
		}
	}

	if err := l.AddDependency(ctx, core.TaskRef{ID: seen.ID}, core.TaskRef{ID: hidden.ID}); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}
	if err := l.RemoveDependency(ctx, core.TaskRef{ID: waiter.ID}, core.TaskRef{ID: seen.ID}); err != nil {
		t.Fatalf("RemoveDependency: %v", err)
	}
	_, err = l.TransitionTask(pinnedCtx, core.TaskRef{ID: waiter.ID}, core.TransitionInput{To: "done"})
	wantDepsRefusal(t, err, fmt.Sprintf(`cannot move %s to "done": it still waits on 1 task you cannot see`, waiter.Ref))
}

func TestTheRefusalNamesFiveAndCountsTheRest(t *testing.T) {
	f := newGatedFixture(t)
	var deps []*core.Task
	for i := range 7 {
		deps = append(deps, f.task(t, fmt.Sprintf("dep %d", i)))
	}
	waiter := f.task(t, "waiter", deps...)
	_, err := f.l.TransitionTask(f.ctx, core.TaskRef{ID: waiter.ID}, core.TransitionInput{To: "done"})
	if !core.IsKind(err, core.KindPrecondition) {
		t.Fatalf("err = %v, want a precondition refusal", err)
	}
	msg := err.Error()
	if !strings.HasSuffix(msg, " and 2 more") || strings.Count(msg, "(todo)") != core.MaxNamedDependencies {
		t.Errorf("refusal = %q, want five named and 2 more", msg)
	}
}

func TestADryRunReportsTheRefusal(t *testing.T) {
	f := newGatedFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	_, err := f.l.TransitionTask(f.ctx, core.TaskRef{ID: waiter.ID}, core.TransitionInput{To: "done", DryRun: true})
	wantDepsRefusal(t, err, fmt.Sprintf(`cannot move %s to "done": it still waits on %s (todo)`, waiter.Ref, open.Ref))
	_, err = f.l.TransitionRoute(f.ctx, core.TaskRef{ID: waiter.ID}, core.RouteInput{Route: []string{"done"}, DryRun: true})
	wantDepsRefusal(t, err, fmt.Sprintf(`cannot move %s to "done": it still waits on %s (todo)`, waiter.Ref, open.Ref))
}

func TestARouteStopsAtTheRule(t *testing.T) {
	f := newGatedFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	result, err := f.l.TransitionRoute(f.ctx, core.TaskRef{ID: waiter.ID}, core.RouteInput{Route: []string{"doing", "done"}})
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	if result.Stopped != "done" || !strings.Contains(result.Reason, "still waits on "+open.Ref+" (todo)") {
		t.Errorf("route stopped at %q because %q, want done because of %s", result.Stopped, result.Reason, open.Ref)
	}
}

func TestABulkMoveFailsOnlyTheTaskThatStillWaits(t *testing.T) {
	f := newGatedFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	free := f.task(t, "free")

	result, err := f.l.BulkTasks(f.ctx, core.BulkTaskInput{
		Action: core.BulkMove, To: "done", Refs: []string{waiter.Ref, free.Ref},
	})
	if err != nil {
		t.Fatalf("BulkTasks: %v", err)
	}
	if result.Applied != 1 {
		t.Fatalf("applied = %d, want only %s: %+v", result.Applied, free.Ref, result.Outcomes)
	}
	got := result.Outcomes[0]
	if got.Applied || got.Code != string(core.KindPrecondition) || !strings.Contains(got.Error, "still waits on "+open.Ref+" (todo)") {
		t.Errorf("%s outcome = %+v, want failed naming %s", waiter.Ref, got, open.Ref)
	}
	if !result.Outcomes[1].Applied {
		t.Errorf("%s outcome = %+v, want applied", free.Ref, result.Outcomes[1])
	}
}

func TestReleasingIntoAGatedStateIsRefused(t *testing.T) {
	f := newGatedFixture(t)
	open := f.task(t, "open")
	waiter := f.task(t, "waiter", open)
	claimed, err := f.l.ClaimTask(f.ctx, core.TaskRef{ID: waiter.ID}, core.ClaimInput{})
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	err = f.l.ReleaseLease(f.ctx, core.TaskRef{ID: waiter.ID}, claimed.LeaseToken, core.ReleaseInput{Status: "done"})
	wantDepsRefusal(t, err, fmt.Sprintf(`cannot move %s to "done": it still waits on %s (todo)`, waiter.Ref, open.Ref))
	if got := f.status(t, waiter); got == "done" {
		t.Errorf("status = %q, want the refused release to leave it open", got)
	}
}

func TestACalendarClientCannotTickATaskThatStillWaits(t *testing.T) {
	f := newDAVFixture(t)
	def := core.WorkflowDefinition{Initial: "todo", States: []core.State{
		{Key: "todo", Category: core.CategoryTodo}, {Key: "done", Terminal: true, Category: core.CategoryDone},
	}, Transitions: []core.Transition{{From: "todo", To: "done", RequiresDependenciesDone: true}}}
	project := seedTaskProjectWith(t, f.l, f.scope, "flow", def)
	open := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "open", ProjectRef: project.Key})
	task := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "x", ProjectRef: project.Key,
		AssigneeActorID: f.actor.ID, DependsOn: []string{open.Ref}})

	_, err := f.put(t, f.writer(t), task, "SUMMARY:x", "STATUS:COMPLETED")

	if core.DAVReason(err) != core.ReasonDAVRefused || !strings.Contains(err.Error(), "still waits on "+open.Ref+" (todo)") {
		t.Fatalf("answered %v, want a refusal naming %s", err, open.Ref)
	}
	if got := f.reload(t, task); got.Status != "todo" {
		t.Errorf("status = %q, want the refused write to leave it in todo", got.Status)
	}
}

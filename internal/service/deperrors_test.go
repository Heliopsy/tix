// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// wantRefusal fails unless err is of kind and its message is exactly message.
func wantRefusal(t *testing.T, what string, err error, kind core.Kind, message string) {
	t.Helper()
	if !core.IsKind(err, kind) {
		t.Errorf("%s = %v, want %s", what, err, kind)
		return
	}
	if got := err.Error(); got != string(kind)+": "+message {
		t.Errorf("%s says %q, want %q", what, got, string(kind)+": "+message)
	}
}

func TestDependencyRefusalsNameTasksByReference(t *testing.T) {
	l, ctx, _, _, _ := newTaskFixture(t)
	one := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "one"})
	two := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "two"})
	three := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "three"})
	ref := func(task *core.Task) core.TaskRef { return core.TaskRef{ID: task.ID} }
	if err := l.AddDependency(ctx, ref(two), ref(one)); err != nil {
		t.Fatalf("two depends on one: %v", err)
	}
	if err := l.AddDependency(ctx, ref(three), ref(two)); err != nil {
		t.Fatalf("three depends on two: %v", err)
	}

	wantRefusal(t, "a repeated dependency", l.AddDependency(ctx, ref(two), ref(one)),
		core.KindConflict, `task "infra-2" already depends on "infra-1"`)
	wantRefusal(t, "a direct cycle", l.AddDependency(ctx, ref(one), ref(two)),
		core.KindInvalid, `task "infra-2" already depends on "infra-1" (infra-2 -> infra-1), so this edge would close a cycle`)
	wantRefusal(t, "a transitive cycle", l.AddDependency(ctx, ref(one), ref(three)),
		core.KindInvalid, `task "infra-3" already depends on "infra-1" (infra-3 -> infra-2 -> infra-1), so this edge would close a cycle`)
	wantRefusal(t, "removing an edge that is not there", l.RemoveDependency(ctx, ref(three), ref(one)),
		core.KindNotFound, `task "infra-3" does not depend on "infra-1"`)
}

func TestListDependenciesNamesTheTaskWaitedFor(t *testing.T) {
	l, ctx, _, _, _ := newTaskFixture(t)
	blocker := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "lay the cable"})
	waiter := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "light the room"})
	if err := l.AddDependency(ctx, core.TaskRef{ID: waiter.ID}, core.TaskRef{ID: blocker.ID}); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}
	want := core.Dependency{Ref: "infra-2", DependsOnRef: "infra-1", DependsOnTitle: "lay the cable",
		DependsOnStatus: "todo", DependsOnOpen: true}
	check := func(want core.Dependency) {
		t.Helper()
		deps, err := l.ListDependencies(ctx, core.TaskRef{ID: waiter.ID})
		if err != nil {
			t.Fatalf("ListDependencies: %v", err)
		}
		if len(deps) != 1 {
			t.Fatalf("dependencies = %+v, want one", deps)
		}
		got := deps[0]
		got.TenantID, got.TaskID, got.DependsOn, got.CreatedAt = "", "", "", want.CreatedAt
		if got != want {
			t.Errorf("dependency = %+v, want %+v", got, want)
		}
	}
	check(want)

	for _, to := range []string{"doing", "done"} {
		if _, err := l.TransitionTask(ctx, core.TaskRef{ID: blocker.ID}, core.TransitionInput{To: to}); err != nil {
			t.Fatalf("moving to %s: %v", to, err)
		}
	}
	want.DependsOnStatus, want.DependsOnOpen = "done", false
	check(want)
}

func TestDeletingATaskWithSubtasksSaysHowOnEverySurface(t *testing.T) {
	l, ctx, _, _, _ := newTaskFixture(t)
	parent := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "parent"})
	mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "child", ParentRef: parent.Ref})

	wantRefusal(t, "deleting a parent", l.DeleteTask(ctx, core.TaskRef{ID: parent.ID}, core.DeleteTaskInput{}),
		core.KindPrecondition,
		`task "infra-1" has 1 subtask(s); delete them first, or delete it together with its subtasks (cascade)`)
}

func TestTaskRelationsRefuseTrashedTasksAndRepeats(t *testing.T) {
	l, ctx, _, _, _ := newTaskFixture(t)
	live := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "live"})
	gone := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "gone"})
	child := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "child", ParentRef: live.Ref})
	if err := l.DeleteTask(ctx, core.TaskRef{ID: gone.ID}, core.DeleteTaskInput{}); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}

	twice, err := l.CreateTask(ctx, core.CreateTaskInput{Title: "twice", DependsOn: []string{live.Ref, " " + live.Ref}})
	if err != nil {
		t.Fatalf("naming one dependency twice: %v", err)
	}
	if len(twice.DependsOn) != 1 {
		t.Errorf("dependencies = %v, want the one edge", twice.DependsOn)
	}

	_, err = l.CreateTask(ctx, core.CreateTaskInput{Title: "waits on the trash", DependsOn: []string{gone.Ref}})
	wantRefusal(t, "depending on a trashed task", err, core.KindNotFound, `task "infra-2"`)
	_, err = l.CreateTask(ctx, core.CreateTaskInput{Title: "under the trash", ParentRef: gone.Ref})
	wantRefusal(t, "a trashed parent", err, core.KindNotFound, `task "infra-2"`)
	trashed := gone.Ref
	_, err = l.UpdateTask(ctx, core.TaskRef{ID: child.ID}, core.UpdateTaskInput{ParentRef: &trashed})
	wantRefusal(t, "moving under a trashed parent", err, core.KindNotFound, `task "infra-2"`)

	under := child.Ref
	_, err = l.UpdateTask(ctx, core.TaskRef{ID: live.ID}, core.UpdateTaskInput{ParentRef: &under})
	wantRefusal(t, "moving a task under its own subtask", err, core.KindInvalid,
		`task "infra-1" cannot go under "infra-3", which already sits under it`)
}

// task add --depends-on records the same edge dep add does, so it needs the
// same authority over the task waited for.
func TestCreatingWithADependencyAuthorisesTheTaskWaitedFor(t *testing.T) {
	l, ctx, scope, actor, project := newTaskFixture(t)
	other := seedTaskProject(t, l, scope, "other")
	theirs := mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "theirs", ProjectRef: other.Key})
	pinned := *actor
	pinned.ProjectID = project.ID
	pinnedCtx := taskContext(&pinned)

	if _, err := l.CreateTask(pinnedCtx, core.CreateTaskInput{Title: "mine", ProjectRef: project.Key}); err != nil {
		t.Fatalf("a pinned caller must create in its own project: %v", err)
	}
	_, err := l.CreateTask(pinnedCtx, core.CreateTaskInput{
		Title: "waits on theirs", ProjectRef: project.Key, DependsOn: []string{theirs.Ref},
	})
	if !core.IsKind(err, core.KindForbidden) && !core.IsKind(err, core.KindNotFound) {
		t.Errorf("a pinned caller linked a new task to one in another project: %v", err)
	}
}

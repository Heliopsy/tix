// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// refScopeFixture holds tasks in project fin that name tasks in project
// secret by parent, copy source and recurrence successor, and a tree in fin
// that runs through a subtask in secret, read by a caller pinned to fin and
// by one who is not.
type refScopeFixture struct {
	l           *Local
	ctx, pinned context.Context

	secretParent, child, finParent, finChild *core.Task
	source, copied                           *core.Task
	repeating, successor                     *core.Task
	root, secretKid, finGrandkid             *core.Task
}

func newRefScopeFixture(t *testing.T) refScopeFixture {
	t.Helper()
	l, _, scope, actor := newLocal(t)
	fin := seedTaskProject(t, l, scope, "fin")
	seedTaskProject(t, l, scope, "secret")
	ctx := taskContext(actor)
	f := refScopeFixture{l: l, ctx: ctx}
	create := func(title, project, parent string) *core.Task {
		t.Helper()
		return mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: title, ProjectRef: project, ParentRef: parent})
	}

	f.secretParent = create("secret epic", "secret", "")
	f.child = create("child of a secret", "fin", f.secretParent.Ref)
	f.finParent = create("fin epic", "fin", "")
	f.finChild = create("child of fin", "fin", f.finParent.Ref)

	f.source = create("secret original", "secret", "")
	copied, err := l.CopyTask(ctx, core.TaskRef{ID: f.source.ID}, core.CopyTaskInput{ProjectRef: "fin", Link: true})
	if err != nil {
		t.Fatalf("CopyTask: %v", err)
	}
	f.copied = copied

	f.repeating = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: "weekly", ProjectRef: "fin", Recurrence: "weekly"})
	var done *core.Task
	for _, to := range []string{"doing", "done"} {
		var err error
		if done, err = l.TransitionTask(ctx, core.TaskRef{ID: f.repeating.ID}, core.TransitionInput{To: to}); err != nil {
			t.Fatalf("moving %s to %s: %v", f.repeating.Ref, to, err)
		}
	}
	if done.RecurrenceNextID == "" {
		t.Fatalf("finishing %s spawned nothing", f.repeating.Ref)
	}
	moved, err := l.MoveTask(ctx, core.TaskRef{ID: done.RecurrenceNextID}, core.MoveTaskInput{ProjectRef: "secret"})
	if err != nil {
		t.Fatalf("MoveTask: %v", err)
	}
	f.successor = &moved.Task

	f.root = create("tree root", "fin", "")
	f.secretKid = create("secret subtask", "secret", f.root.Ref)
	f.finGrandkid = create("fin under secret", "fin", f.secretKid.Ref)

	pinned := *actor
	pinned.ProjectID = fin.ID
	f.pinned = taskContext(&pinned)
	return f
}

// secrets lists every identifier and reference of a task in secret.
func (f refScopeFixture) secrets() []string {
	var out []string
	for _, t := range []*core.Task{f.secretParent, f.source, f.successor, f.secretKid} {
		out = append(out, t.ID, t.Ref)
	}
	return out
}

// wantNoForeignNames fails when task names a task of secret in any field
// that names another task.
func (f refScopeFixture) wantNoForeignNames(t *testing.T, what string, task core.Task) {
	t.Helper()
	named := append([]string{task.ParentID, task.CopiedFromID, task.RecurrenceNextID}, task.DependsOn...)
	named = append(named, task.WaitingOn...)
	for _, secret := range f.secrets() {
		if slices.Contains(named, secret) {
			t.Errorf("%s: %s names %s: parent_id=%q copied_from_id=%q recurrence_next_id=%q",
				what, task.Ref, secret, task.ParentID, task.CopiedFromID, task.RecurrenceNextID)
		}
	}
}

func TestAPinnedCallerIsNotToldTheTasksOfOtherProjectsATaskNames(t *testing.T) {
	f := newRefScopeFixture(t)
	for _, task := range []*core.Task{f.child, f.copied, f.repeating, f.finGrandkid} {
		got, err := f.l.GetTask(f.pinned, core.TaskRef{ID: task.ID})
		if err != nil {
			t.Fatalf("GetTask %s: %v", task.Ref, err)
		}
		f.wantNoForeignNames(t, "get", *got)
	}

	page, err := f.l.ListTasks(f.pinned, core.TaskFilter{ProjectKeys: []string{"fin"}})
	if err != nil {
		t.Fatalf("ListTasks: %v", err)
	}
	if len(page.Tasks) == 0 {
		t.Fatal("ListTasks: no tasks")
	}
	for _, task := range page.Tasks {
		f.wantNoForeignNames(t, "list", task)
	}

	title := "child, renamed"
	updated, err := f.l.UpdateTask(f.pinned, core.TaskRef{ID: f.child.ID}, core.UpdateTaskInput{Title: &title})
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	f.wantNoForeignNames(t, "update", *updated)
}

func TestAPinnedCallerKeepsTheNamesItMayRead(t *testing.T) {
	f := newRefScopeFixture(t)
	got, err := f.l.GetTask(f.pinned, core.TaskRef{ID: f.finChild.ID})
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if got.ParentID != f.finParent.ID {
		t.Errorf("parent_id = %q, want %s in the caller's own project", got.ParentID, f.finParent.ID)
	}
}

func TestAPinnedTreeStopsAtATaskOfAnotherProject(t *testing.T) {
	f := newRefScopeFixture(t)
	tree, err := f.l.TaskTree(f.pinned, core.TaskRef{ID: f.root.ID}, 0)
	if err != nil {
		t.Fatalf("TaskTree: %v", err)
	}
	var ids []string
	for _, task := range tree {
		ids = append(ids, task.ID)
		f.wantNoForeignNames(t, "tree", task)
	}
	if !slices.Equal(ids, []string{f.root.ID}) {
		t.Errorf("tree = %v, want only the root %s: the subtask in secret and what hangs under it stay out",
			ids, f.root.ID)
	}
}

func TestAnUnpinnedCallerIsToldEveryTaskATaskNames(t *testing.T) {
	f := newRefScopeFixture(t)
	read := func(task *core.Task) *core.Task {
		t.Helper()
		got, err := f.l.GetTask(f.ctx, core.TaskRef{ID: task.ID})
		if err != nil {
			t.Fatalf("GetTask %s: %v", task.Ref, err)
		}
		return got
	}
	if got := read(f.child); got.ParentID != f.secretParent.ID {
		t.Errorf("parent_id = %q, want %s", got.ParentID, f.secretParent.ID)
	}
	if got := read(f.copied); got.CopiedFromID != f.source.ID {
		t.Errorf("copied_from_id = %q, want %s", got.CopiedFromID, f.source.ID)
	}
	if got := read(f.repeating); got.RecurrenceNextID != f.successor.ID {
		t.Errorf("recurrence_next_id = %q, want %s", got.RecurrenceNextID, f.successor.ID)
	}
	tree, err := f.l.TaskTree(f.ctx, core.TaskRef{ID: f.root.ID}, 0)
	if err != nil {
		t.Fatalf("TaskTree: %v", err)
	}
	if len(tree) != 3 {
		t.Errorf("tree has %d tasks, want 3", len(tree))
	}
}

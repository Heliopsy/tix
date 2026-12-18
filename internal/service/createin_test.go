// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// strictWorkflow is the shared task workflow with new tasks allowed to start
// only in todo or doing.
func strictWorkflow() core.WorkflowDefinition {
	def := taskWorkflow()
	def.CreateIn = []string{"todo", "doing"}
	return def
}

type createInFixture struct {
	l   *Local
	ctx context.Context
}

func newCreateInFixture(t *testing.T) createInFixture {
	t.Helper()
	l, _, scope, actor := newLocal(t)
	seedTaskProjectWith(t, l, scope, "strict", strictWorkflow())
	seedTaskProject(t, l, scope, "loose")
	return createInFixture{l: l, ctx: taskContext(actor)}
}

func TestCreateInRefusesAStateTheWorkflowDoesNotList(t *testing.T) {
	f := newCreateInFixture(t)
	tests := []struct {
		name, project, status, want string
	}{
		{"no status starts in the initial state", "strict", "", "todo"},
		{"a listed state", "strict", "doing", "doing"},
		{"a terminal state is refused", "strict", "done", ""},
		{"an open unlisted state is refused", "strict", "review", ""},
		{"a workflow without create_in allows any state", "loose", "done", "done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := f.l.CreateTask(f.ctx, core.CreateTaskInput{ProjectRef: tt.project, Title: tt.name, Status: tt.status})
			if tt.want != "" {
				if err != nil || task.Status != tt.want {
					t.Fatalf("task %+v err %v, want status %q", task, err, tt.want)
				}
				return
			}
			if !core.IsKind(err, core.KindInvalid) || core.FieldOf(err) != "status" {
				t.Fatalf("err = %v (field %q), want an invalid status", err, core.FieldOf(err))
			}
			for _, part := range []string{"todo, doing", "tix task mv REF " + tt.status + " --hops"} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("refusal lacks %q: %v", part, err)
				}
			}
		})
	}
	page, err := f.l.ListTasks(f.ctx, core.TaskFilter{ProjectKeys: []string{"strict"}, IncludeSnoozed: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Tasks) != 2 {
		t.Errorf("strict holds %d tasks, want only the two accepted", len(page.Tasks))
	}
}

func TestPuttingCreateInValidatesItAgainstTheStates(t *testing.T) {
	f := newCreateInFixture(t)
	def := taskWorkflow()
	def.CreateIn = []string{"todo", "ready"}
	_, err := f.l.PutWorkflow(f.ctx, core.WorkflowInput{Key: "wf-strict", Definition: def})
	if !core.IsKind(err, core.KindInvalid) || !strings.Contains(err.Error(), "todo, doing, review, done, cancelled") {
		t.Fatalf("err = %v, want a refusal listing the states", err)
	}
	def.CreateIn = []string{"todo", "review"}
	wf, err := f.l.PutWorkflow(f.ctx, core.WorkflowInput{Key: "wf-strict", Definition: def})
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.l.GetWorkflow(f.ctx, wf.Key)
	if err != nil || strings.Join(got.Definition.CreateIn, ",") != "todo,review" {
		t.Fatalf("read back %+v, %v", got, err)
	}
}

func TestMovingATaskIntoAStrictProjectKeepsItsState(t *testing.T) {
	f := newCreateInFixture(t)
	done := mustCreateTask(t, f.l, f.ctx, core.CreateTaskInput{ProjectRef: "loose", Title: "shipped", Status: "done"})
	moved, err := f.l.MoveTask(f.ctx, core.TaskRef{ID: done.ID}, core.MoveTaskInput{ProjectRef: "strict"})
	if err != nil {
		t.Fatal(err)
	}
	if moved.Task.Status != "done" {
		t.Errorf("moved task is %q, want it to keep done", moved.Task.Status)
	}
}

func TestACopyKeepingItsStatusStartsInTheInitialStateWhereCreateInRefusesIt(t *testing.T) {
	f := newCreateInFixture(t)
	done := mustCreateTask(t, f.l, f.ctx, core.CreateTaskInput{ProjectRef: "loose", Title: "shipped", Status: "done"})
	doing := mustCreateTask(t, f.l, f.ctx, core.CreateTaskInput{ProjectRef: "loose", Title: "busy", Status: "doing"})
	tests := []struct {
		src  *core.Task
		want string
	}{{done, "todo"}, {doing, "doing"}}
	for _, tt := range tests {
		got, err := f.l.CopyTask(f.ctx, core.TaskRef{ID: tt.src.ID}, core.CopyTaskInput{ProjectRef: "strict", KeepStatus: true})
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != tt.want {
			t.Errorf("copy of a %s task starts in %q, want %q", tt.src.Status, got.Status, tt.want)
		}
	}
}

func TestImportingTasksIsNotBoundByCreateIn(t *testing.T) {
	f := newCreateInFixture(t)
	res, err := f.l.ImportTasks(f.ctx, strings.NewReader("Title,Status\nold work,done\n"),
		core.TaskImportInput{ProjectRef: "strict"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Committed || res.Created != 1 || res.Failed != 0 {
		t.Fatalf("import = %+v", res)
	}
	page, err := f.l.ListTasks(f.ctx, core.TaskFilter{ProjectKeys: []string{"strict"}, IncludeSnoozed: true})
	if err != nil || len(page.Tasks) != 1 || page.Tasks[0].Status != "done" {
		t.Fatalf("imported %+v, %v", page.Tasks, err)
	}
}

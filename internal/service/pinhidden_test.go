// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
)

// pinHiddenFixture is a caller pinned to fin, an admin reading everything,
// and the task secret-1 in a project the pinned caller cannot see.
type pinHiddenFixture struct {
	l           *Local
	admin, pin  context.Context
	fin, secret *core.Project
	hidden      *core.Task
}

func newPinHiddenFixture(t *testing.T) pinHiddenFixture {
	t.Helper()
	l, _, scope, actor := newLocal(t)
	f := pinHiddenFixture{l: l, admin: taskContext(actor)}
	f.fin = seedTaskProject(t, l, scope, "fin")
	f.secret = seedTaskProject(t, l, scope, "secret")
	f.hidden = mustCreateTask(t, l, f.admin, core.CreateTaskInput{Title: "hush", ProjectRef: "secret"})
	pinned := *actor
	pinned.ProjectID = f.fin.ID
	f.pin = taskContext(&pinned)
	return f
}

// wantUnseen fails unless err is the not-found a missing reference gets,
// carrying no project identifier.
func wantUnseen(t *testing.T, what string, err error) {
	t.Helper()
	var e *core.Error
	if !errors.As(err, &e) || e.Kind != core.KindNotFound {
		t.Fatalf("%s: error = %v, want not found", what, err)
	}
	if _, ok := e.Details["project_id"]; ok {
		t.Fatalf("%s: answer names project %v", what, e.Details["project_id"])
	}
}

func TestAPinnedTokenIsToldAnotherProjectIsNotFound(t *testing.T) {
	f := newPinHiddenFixture(t)
	l, pin := f.l, f.pin
	mine := mustCreateTask(t, l, f.admin, core.CreateTaskInput{Title: "mine", ProjectRef: "fin"})
	calls := map[string]func(ref string) error{
		"get project":  func(r string) error { _, err := l.GetProject(pin, r); return err },
		"project icon": func(r string) error { _, err := l.GetProjectIcon(pin, r); return err },
		"update project": func(r string) error {
			_, err := l.UpdateProject(pin, r, core.UpdateProjectInput{})
			return err
		},
		"archive project": func(r string) error { return l.ArchiveProject(pin, r) },
		"plan deletion": func(r string) error {
			_, err := l.PlanProjectDeletion(pin, r, core.DeleteProjectInput{})
			return err
		},
		"star project":   func(r string) error { return l.StarProject(pin, r) },
		"unstar project": func(r string) error { return l.UnstarProject(pin, r) },
		"list fields":    func(r string) error { _, err := l.ListFieldDefs(pin, r); return err },
		"create task": func(r string) error {
			_, err := l.CreateTask(pin, core.CreateTaskInput{Title: "c", ProjectRef: r})
			return err
		},
		"move task": func(r string) error {
			_, err := l.MoveTask(pin, core.TaskRef{ID: mine.ID}, core.MoveTaskInput{ProjectRef: r})
			return err
		},
		"project filter": func(r string) error {
			_, err := l.ListTasks(pin, core.TaskFilter{ProjectKeys: []string{r}})
			return err
		},
		"parent filter": func(r string) error {
			ref := "secret-1"
			if r == "nosuch" {
				ref = "secret-999"
			}
			_, err := l.ListTasks(pin, core.TaskFilter{ParentID: ref})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			wantUnseen(t, "missing", call("nosuch"))
			wantUnseen(t, "hidden", call("secret"))
		})
	}
	for what, call := range map[string]func(context.Context){
		"project": func(ctx context.Context) { _, _ = l.GetProject(ctx, "secret") },
		"parent filter": func(ctx context.Context) {
			_, _ = l.ListTasks(ctx, core.TaskFilter{ParentID: f.hidden.Ref})
		},
	} {
		if got := noted(pin, call); got.Reason != auth.RefusedProjectDenied {
			t.Errorf("a hidden %s noted %q, want %q", what, got.Reason, auth.RefusedProjectDenied)
		}
	}
	if _, err := l.GetProject(f.admin, "secret"); err != nil {
		t.Fatalf("an unpinned caller reading secret: %v", err)
	}
	if _, err := l.ListTasks(f.admin, core.TaskFilter{ParentID: f.hidden.Ref}); err != nil {
		t.Fatalf("an unpinned caller filtering by parent %s: %v", f.hidden.Ref, err)
	}
}

func TestATaskUnderAHiddenParentIsARootToItsReader(t *testing.T) {
	f := newPinHiddenFixture(t)
	orphan := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "orphan", ProjectRef: "fin",
		ParentRef: f.hidden.Ref})
	child := mustCreateTask(t, f.l, f.admin, core.CreateTaskInput{Title: "child", ProjectRef: "fin",
		ParentRef: orphan.Ref})
	roots := func(ctx context.Context) map[string]core.Task {
		t.Helper()
		page, err := f.l.ListTasks(ctx, core.TaskFilter{ParentIsNull: true, Tally: true})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]core.Task{}
		for _, task := range page.Tasks {
			out[task.ID] = task
		}
		if page.Total != len(out) {
			t.Fatalf("total = %d, listed %d", page.Total, len(out))
		}
		return out
	}
	pinned := roots(f.pin)
	got, ok := pinned[orphan.ID]
	if !ok {
		t.Fatalf("pinned root listing left out %s, whose parent it cannot see", orphan.Ref)
	}
	if got.ParentID != "" {
		t.Fatalf("pinned reader sees %s's parent as %q", orphan.Ref, got.ParentID)
	}
	if _, ok := pinned[child.ID]; ok {
		t.Fatalf("pinned root listing holds %s, whose parent it can see", child.Ref)
	}
	everything := roots(f.admin)
	if _, ok := everything[orphan.ID]; ok {
		t.Fatalf("unpinned root listing holds %s, which has a parent", orphan.Ref)
	}
	if _, ok := everything[f.hidden.ID]; !ok {
		t.Fatalf("unpinned root listing left out %s", f.hidden.Ref)
	}
}

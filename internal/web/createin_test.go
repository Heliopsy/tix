// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// startOnlyInTodo limits where infra's new tasks may start to todo.
func startOnlyInTodo(t *testing.T, f *fixture) core.Workflow {
	t.Helper()
	project, err := f.svc.GetProject(f.ctx(), "infra")
	if err != nil {
		t.Fatal(err)
	}
	wf, err := f.svc.GetWorkflow(f.ctx(), project.WorkflowID)
	if err != nil {
		t.Fatal(err)
	}
	def := wf.Definition
	def.CreateIn = []string{def.Initial}
	put, err := f.svc.PutWorkflow(f.ctx(), core.WorkflowInput{Key: wf.Key, Name: wf.Name, Definition: def})
	if err != nil {
		t.Fatal(err)
	}
	return *put
}

func TestTheWorkflowEditorEditsWhereNewTasksStart(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	wf := startOnlyInTodo(t, f)
	page := b.page("/workflows/" + wf.Key)
	if !strings.Contains(page, `id="create_in" name="create_in" value="todo"`) {
		t.Fatalf("the editor does not show create_in:\n%s", between(t, page, `<form method="post" action="/workflows">`, "</form>"))
	}
	form := url.Values{
		"key": {wf.Key}, "name": {wf.Name}, "initial": {wf.Definition.Initial},
		"states": {textareaValue(t, page, "states")}, "transitions": {textareaValue(t, page, "transitions")},
	}
	tests := []struct {
		name string
		set  []string
		want []string
	}{
		{"a list", []string{"todo, doing"}, []string{"todo", "doing"}},
		{"left out of the form keeps it", nil, []string{"todo", "doing"}},
		{"emptied", []string{""}, nil},
	}
	for _, tt := range tests {
		form.Del("create_in")
		if tt.set != nil {
			form["create_in"] = tt.set
		}
		resp := b.post("/workflows", form)
		_ = resp.Body.Close()
		wantStatus(t, resp, http.StatusSeeOther)
		got, err := f.svc.GetWorkflow(f.ctx(), wf.Key)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.Definition.CreateIn, tt.want) {
			t.Errorf("%s: create_in = %v, want %v", tt.name, got.Definition.CreateIn, tt.want)
		}
	}
}

func TestAColumnANewTaskCannotStartInOffersNoAdd(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	startOnlyInTodo(t, f)
	page := b.page("/projects/infra")
	todo := between(t, groupSection(t, page, `data-state="todo"`), `id="gm-status-todo"`, `popovertargetaction="hide"`)
	if !strings.Contains(todo, `class="groupmenu-add"`) {
		t.Errorf("the todo column lost its add field:\n%s", todo)
	}
	doing := between(t, groupSection(t, page, `data-state="doing"`), `id="gm-status-doing"`, `popovertargetaction="hide"`)
	if strings.Contains(doing, `class="groupmenu-add"`) {
		t.Errorf("the doing column offers an add the service refuses:\n%s", doing)
	}
}

func TestAddingATaskInAStateTheWorkflowDoesNotStartInIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	startOnlyInTodo(t, f)
	resp := b.post("/tasks", url.Values{"quick": {"1"}, "project_ref": {"infra"}, "title": {"Ship it status:done"}})
	page := body(t, resp)
	wantStatus(t, resp, http.StatusBadRequest)
	if !strings.Contains(page, "--hops") {
		t.Errorf("the refusal does not say how to reach done")
	}
	if list, err := f.svc.ListTasks(f.ctx(), core.TaskFilter{}); err != nil || len(list.Tasks) != 0 {
		t.Fatalf("the refused add created %+v, %v", list.Tasks, err)
	}

	preview := b.page("/tasks/quickadd?title=" + url.QueryEscape("Ship it status:done") + "&project_ref=infra")
	if !strings.Contains(preview, `qchip is-unknown`) || !strings.Contains(preview, "new tasks start in todo") {
		t.Errorf("the preview does not flag the status:\n%s", preview)
	}
	fine := b.page("/tasks/quickadd?title=" + url.QueryEscape("Ship it status:todo") + "&project_ref=infra")
	if strings.Contains(fine, "is-unknown") {
		t.Errorf("the preview flags a state new tasks start in:\n%s", fine)
	}
}

func TestQuickAddCompletesOnlyTheStatesANewTaskMayStartIn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	startOnlyInTodo(t, f)
	data := between(t, b.page("/projects/infra"), `<script type="application/json" id="quickadd-suggest">`, "</script>")
	_, status, ok := strings.Cut(data, `"status":`)
	if !ok {
		t.Fatalf("the quick-add data carries no states: %s", data)
	}
	if !strings.Contains(status, `"k":"todo"`) || strings.Contains(status, `"k":"doing"`) || strings.Contains(status, `"k":"done"`) {
		t.Errorf("the quick-add box completes the wrong states: %s", status)
	}
}

// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/wire"
)

// A token pinned to one project reads a task there that waits on a task in
// another project: the answer says the task waits, and names nothing outside.
func TestAPinnedTokenIsNotToldTheRefsOfOtherProjectsDependencies(t *testing.T) {
	f := newFixture(t)
	seedProject(t, f.store, f.tenantA.ID, "secret")
	waiter := f.createTask("waiter")
	resp := f.call(http.MethodPost, wire.RouteTasks, core.CreateTaskInput{ProjectRef: "secret", Title: "hush hush"})
	mustStatus(t, resp, http.StatusCreated)
	var hidden core.Task
	decodeBody(t, resp, &hidden)
	resp = f.call(http.MethodPost, strings.Replace(wire.RouteTaskDeps, "{ref}", waiter.Ref, 1),
		httpapi.DependencyRequest{DependsOn: hidden.Ref})
	mustStatus(t, resp, http.StatusNoContent)
	_ = resp.Body.Close()
	pinned := f.mintPinned(f.projectA.ID, core.ScopeTaskRead)

	for _, path := range []string{
		strings.Replace(wire.RouteTask, "{ref}", waiter.Ref, 1),
		wire.RouteTasks + "?project=infra",
		strings.Replace(wire.RouteTaskTree, "{ref}", waiter.Ref, 1),
	} {
		body := readBody(t, mustOK(t, f.do(http.MethodGet, path, f.hostA, pinned, nil)))
		for _, secret := range []string{hidden.Ref, hidden.ID} {
			if strings.Contains(body, secret) {
				t.Errorf("GET %s names %s: %s", path, secret, body)
			}
		}
		if !strings.Contains(body, `"blocked":true`) {
			t.Errorf("GET %s does not say the task waits: %s", path, body)
		}
	}

	body := readBody(t, mustOK(t, f.call(http.MethodGet, strings.Replace(wire.RouteTask, "{ref}", waiter.Ref, 1), nil)))
	if !strings.Contains(body, hidden.Ref) {
		t.Errorf("an unpinned token is not told %s: %s", hidden.Ref, body)
	}
}

// A token pinned to one project reads tasks there whose parent, copy source
// or subtask lives in another project: no answer names that task.
func TestAPinnedTokenIsNotToldTheRefsOfOtherProjectsParentsCopiesOrSubtasks(t *testing.T) {
	f := newFixture(t)
	seedProject(t, f.store, f.tenantA.ID, "secret")
	create := func(in core.CreateTaskInput) core.Task {
		t.Helper()
		resp := f.call(http.MethodPost, wire.RouteTasks, in)
		mustStatus(t, resp, http.StatusCreated)
		var task core.Task
		decodeBody(t, resp, &task)
		return task
	}
	parent := create(core.CreateTaskInput{ProjectRef: "secret", Title: "secret epic"})
	child := create(core.CreateTaskInput{ProjectRef: "infra", Title: "child", ParentRef: parent.Ref})
	source := create(core.CreateTaskInput{ProjectRef: "secret", Title: "secret original"})
	resp := f.call(http.MethodPost, strings.Replace(wire.RouteTaskCopy, "{ref}", source.Ref, 1),
		core.CopyTaskInput{ProjectRef: "infra", Link: true})
	mustStatus(t, resp, http.StatusCreated)
	var copied core.Task
	decodeBody(t, resp, &copied)
	root := create(core.CreateTaskInput{ProjectRef: "infra", Title: "root"})
	kid := create(core.CreateTaskInput{ProjectRef: "secret", Title: "secret subtask", ParentRef: root.Ref})
	pinned := f.mintPinned(f.projectA.ID, core.ScopeTaskRead)

	secrets := []string{parent.Ref, parent.ID, source.Ref, source.ID, kid.Ref, kid.ID}
	for _, path := range []string{
		strings.Replace(wire.RouteTask, "{ref}", child.Ref, 1),
		strings.Replace(wire.RouteTask, "{ref}", copied.Ref, 1),
		wire.RouteTasks + "?project=infra",
		strings.Replace(wire.RouteTaskTree, "{ref}", root.Ref, 1),
	} {
		body := readBody(t, mustOK(t, f.do(http.MethodGet, path, f.hostA, pinned, nil)))
		for _, secret := range secrets {
			if strings.Contains(body, secret) {
				t.Errorf("GET %s names %s: %s", path, secret, body)
			}
		}
	}

	body := readBody(t, mustOK(t, f.call(http.MethodGet, strings.Replace(wire.RouteTask, "{ref}", child.Ref, 1), nil)))
	if !strings.Contains(body, parent.ID) {
		t.Errorf("an unpinned token is not told the parent %s: %s", parent.ID, body)
	}
}

func mustOK(t *testing.T, resp *http.Response) *http.Response {
	t.Helper()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d: %s", resp.StatusCode, readBody(t, resp))
	}
	return resp
}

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

func mustOK(t *testing.T, resp *http.Response) *http.Response {
	t.Helper()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d: %s", resp.StatusCode, readBody(t, resp))
	}
	return resp
}

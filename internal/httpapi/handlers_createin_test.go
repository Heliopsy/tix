// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
	"github.com/heliopsy/tix/internal/wire"
)

func TestCreatingATaskOverTheAPIHonoursCreateIn(t *testing.T) {
	f := newFixture(t)
	def := service.BuiltinWorkflow()
	def.CreateIn = []string{def.Initial}
	put := f.call(http.MethodPut, "/api/v1/workflows/default", core.WorkflowInput{Key: "default", Name: "Default", Definition: def})
	mustStatus(t, put, http.StatusOK)
	var wf core.Workflow
	decodeBody(t, put, &wf)
	if len(wf.Definition.CreateIn) != 1 || wf.Definition.CreateIn[0] != def.Initial {
		t.Fatalf("create_in read back as %v", wf.Definition.CreateIn)
	}

	resp := f.call(http.MethodPost, wire.RouteTasks, core.CreateTaskInput{ProjectRef: "infra", Title: "straight to done", Status: "done"})
	defer func() { _ = resp.Body.Close() }()
	mustStatus(t, resp, http.StatusBadRequest)
	var body wire.ErrorEnvelope
	decodeBody(t, resp, &body)
	if body.Error.Code != core.KindInvalid || body.Error.Details[core.DetailField] != "status" {
		t.Fatalf("error = %+v, want invalid on status", body.Error)
	}
	if !strings.Contains(body.Error.Message, "--hops") {
		t.Errorf("message does not say how to get there: %q", body.Error.Message)
	}
	allowed, _ := body.Error.Details["create_in"].([]any)
	if len(allowed) != 1 || allowed[0] != def.Initial {
		t.Errorf("details.create_in = %#v", body.Error.Details["create_in"])
	}

	if task := f.createTask("through the flow"); task.Status != def.Initial {
		t.Errorf("a create without a status landed in %q", task.Status)
	}
}

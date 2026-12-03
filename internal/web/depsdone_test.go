// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
)

// gateDone makes doing to done in the default workflow require the task's
// dependencies to be done.
func gateDone(t *testing.T, f *fixture) {
	t.Helper()
	def := service.BuiltinWorkflow()
	for i, tr := range def.Transitions {
		if tr.To == "done" {
			def.Transitions[i].RequiresDependenciesDone = true
		}
	}
	if _, err := f.svc.PutWorkflow(f.ctx(), core.WorkflowInput{Key: "default", Name: "Default", Definition: def}); err != nil {
		t.Fatalf("gating done: %v", err)
	}
}

func TestMovingAcrossTheRuleShowsTheRefusal(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	waiter, open := waitingOnOpenWork(t, b)
	gateDone(t, f)

	resp := b.post("/tasks/"+waiter+"/transition", url.Values{"to": {"done"}})
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusUnprocessableEntity)
	notice := between(t, string(body), `class="failure-message" role="alert">`, "</p>")
	want := `cannot move ` + waiter + ` to &#34;done&#34;: it still waits on ` + open + ` (todo)`
	if notice != want {
		t.Errorf("error notice = %q, want %q", notice, want)
	}
	task, err := f.svc.GetTask(f.ctx(), core.MustParseTaskRef(waiter))
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if task.Status != "doing" {
		t.Errorf("status = %q, want the refused move to leave it in doing", task.Status)
	}
}

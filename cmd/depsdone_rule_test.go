// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// gatedDefault is the built-in workflow with doing to done requiring the
// task's dependencies to be done.
const gatedDefault = `key: default
name: Default
definition:
  initial: todo
  states:
    - {key: todo, label: To do, category: todo}
    - {key: doing, label: Doing, category: in_progress}
    - {key: done, label: Done, category: done, terminal: true}
    - {key: cancelled, label: Cancelled, category: cancelled, terminal: true}
  transitions:
    - {from: todo, to: doing}
    - {from: doing, to: done, requires_dependencies_done: true}
    - {from: doing, to: cancelled}
`

func TestARuleRequiringDoneDependenciesRoundTrips(t *testing.T) {
	c := newCLI(t)
	if put := c.runIn(gatedDefault, "workflow", "put", "-f", "-"); put.code != 0 {
		t.Fatalf("workflow put exited %d: %s", put.code, put.err)
	}
	got := c.mustRun("workflow", "get", "default", "-o", "yaml")
	if strings.Count(got.out, "requires_dependencies_done: true") != 1 {
		t.Fatalf("the rule did not survive put and get, or spread to other edges:\n%s", got.out)
	}
}

func TestMovingAcrossTheRuleExitsSixNamingOpenDependencies(t *testing.T) {
	c := waitingOnOpenWork(t)
	c.mustRun("task", "mv", "default-1", "doing")
	if put := c.runIn(gatedDefault, "workflow", "put", "-f", "-"); put.code != 0 {
		t.Fatalf("workflow put exited %d: %s", put.code, put.err)
	}
	c.mustRun("dep", "add", "default-3", "default-1")

	got := c.run("task", "mv", "default-3", "done")

	if got.code != core.ExitPrecondtion {
		t.Fatalf("exit = %d, want %d\nstderr: %s", got.code, core.ExitPrecondtion, got.err)
	}
	for _, want := range []string{`cannot move default-3 to "done": it still waits on `, "default-2 (todo)", "default-1 (doing)"} {
		if !strings.Contains(got.err, want) {
			t.Errorf("stderr lacks %q:\n%s", want, got.err)
		}
	}
	if status := c.mustRun("task", "show", "default-3", "-o", "json").out; !strings.Contains(status, `"status": "doing"`) {
		t.Errorf("the refused move changed the task:\n%s", status)
	}
}

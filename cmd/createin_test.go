// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// triagedDefault is the built-in workflow with new tasks starting only in todo.
const triagedDefault = `key: default
name: Default
definition:
  initial: todo
  create_in: [todo]
  states:
    - {key: todo, label: To do, category: todo}
    - {key: doing, label: Doing, category: in_progress}
    - {key: done, label: Done, category: done, terminal: true}
    - {key: cancelled, label: Cancelled, category: cancelled, terminal: true}
  transitions:
    - {from: todo, to: doing}
    - {from: doing, to: done}
    - {from: doing, to: cancelled}
`

func TestAddingATaskStraightToDoneIsRefusedWhenTheWorkflowListsCreateIn(t *testing.T) {
	c := newCLI(t)
	if put := c.runIn(triagedDefault, "workflow", "put", "-f", "-"); put.code != 0 {
		t.Fatalf("workflow put exited %d: %s", put.code, put.err)
	}
	if got := c.mustRun("workflow", "get", "default"); !strings.Contains(got.out, "CREATE IN") {
		t.Errorf("workflow get does not show create_in:\n%s", got.out)
	}

	got := c.run("task", "add", "already shipped", "--status", "done")
	if got.code != core.ExitUsage {
		t.Fatalf("exit = %d, want %d\nstderr: %s", got.code, core.ExitUsage, got.err)
	}
	if !strings.Contains(got.err, "tix task mv REF done --hops") {
		t.Errorf("stderr does not say how to get there:\n%s", got.err)
	}
	if list := c.mustRun("task", "ls", "-o", "json"); strings.Contains(list.out, "already shipped") {
		t.Errorf("the refused task was created:\n%s", list.out)
	}
	c.mustRun("task", "add", "through the flow")
}
